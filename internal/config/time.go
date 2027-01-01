package config

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"time"
)

type Period struct {
	Name       string
	Between    []string
	Days       []string
	start, end int
	days       [7]bool
}

var weekdays = [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

func (p *Period) validate() error {
	if !namePattern.MatchString(p.Name) || len(p.Between) != 2 {
		return fmt.Errorf("expected a name and two HH:MM boundaries")
	}
	for i, dest := range []*int{&p.start, &p.end} {
		if i == 1 && p.Between[i] == "24:00" {
			*dest = 1440
			continue
		}
		t, err := time.Parse("15:04", p.Between[i])
		if err != nil || len(p.Between[i]) != 5 {
			return fmt.Errorf("expected HH:MM between 00:00 and 23:59")
		}
		*dest = t.Hour()*60 + t.Minute()
	}
	if p.start == p.end {
		return fmt.Errorf("boundaries must differ")
	}
	if p.Days != nil && len(p.Days) == 0 {
		return fmt.Errorf("days cannot be empty")
	}
	for _, d := range p.Days {
		i := slices.Index(weekdays[:], d)
		if i < 0 {
			return fmt.Errorf("expected days from mon through sun")
		}
		p.days[i] = true
	}
	if p.Days == nil {
		for i := range p.days {
			p.days[i] = true
		}
	}
	return nil
}

func (p Period) active(day time.Weekday, minute int) bool {
	if p.start < p.end {
		return p.days[day] && minute >= p.start && minute < p.end
	}
	// The after-midnight portion belongs to the day the window opened.
	return minute >= p.start && p.days[day] || minute < p.end && p.days[(day+6)%7]
}

// DecisionVars is read-only. Reuse visitor state when no rules or templates need time.
func (c *Config) DecisionVars(vars map[string]any, now time.Time, persona string, seed, worldSeed int64) map[string]any {
	if c.timeUnused {
		return vars
	}
	return c.WithTime(vars, now, persona, seed, worldSeed)
}

// WithTime returns a private map for request inputs and outcome evaluation.
func (c *Config) WithTime(vars map[string]any, now time.Time, persona string, seed, worldSeed int64) map[string]any {
	out := maps.Clone(vars)
	if c.timeUnused {
		return out
	}
	now = now.In(c.Zone)
	day := now.Weekday()
	periods := map[string]any{}
	for _, p := range c.Periods {
		if periods[p.Name] != true {
			periods[p.Name] = p.active(day, now.Hour()*60+now.Minute())
		}
	}
	clock := map[string]any{
		"now": now.Format(time.RFC3339), "hour": now.Hour(), "minute": now.Minute(),
		"day": now.Day(), "weekday": weekdays[day], "weekend": day == time.Saturday || day == time.Sunday,
		"periods": periods, "activity": c.RoutineAt(now, persona, seed).Name,
	}
	if len(c.Events) > 0 {
		flags := map[string]any{}
		levels := map[string]any{}
		for i := range c.Events {
			e := &c.Events[i]
			o, active := e.ActiveAt(now, worldSeed)
			reached := active && e.Reached(o, persona, seed)
			flags[e.Name] = reached
			levels[e.Name] = 0.0
			if reached {
				levels[e.Name] = e.Intensity(o, now)
			}
		}
		clock["events"] = flags
		clock["intensity"] = levels
	}
	out["time"] = clock
	return out
}

type Routine struct {
	Period         `yaml:",inline"`
	Availability   *float64
	Attention      *float64
	Budget         time.Duration
	ReturnInterval time.Duration `yaml:"return_interval"`
}

func (r *Routine) validate() error {
	for _, v := range []*float64{r.Availability, r.Attention} {
		if v != nil && (!finite(*v) || *v < 0 || *v > 1) {
			return errors.New("availability and attention must be between 0 and 1")
		}
	}
	if r.ReturnInterval < 0 || r.ReturnInterval > 24*time.Hour {
		return errors.New("return_interval must be between 0 and 24h")
	}
	if r.Budget < 0 {
		return errors.New("budget must be nonnegative")
	}
	return r.Period.validate()
}

func (p Persona) shift(seed int64) int {
	width := int(p.Variation / time.Minute)
	if width == 0 {
		return 0
	}
	return rand.New(rand.NewPCG(uint64(seed), 0)).IntN(2*width+1) - width
}

// NextReturnWindow includes the same per-visitor shift as RoutineAt.
func (p Persona) NextReturnWindow(now, before time.Time, seed int64) time.Time {
	for _, r := range p.Routine {
		if r.ReturnInterval == 0 {
			continue
		}
		for d := -1; d <= int(before.Sub(now).Hours()/24)+2; d++ {
			day := now.AddDate(0, 0, d)
			if !r.days[day.Weekday()] {
				continue
			}
			start := time.Date(day.Year(), day.Month(), day.Day(), 0, r.start+p.shift(seed), 0, 0, now.Location())
			if start.After(now) && start.Before(before) {
				before = start
			}
		}
	}
	return before
}

func (c *Config) RoutineAt(now time.Time, persona string, seed int64) Routine {
	now = now.In(c.Zone)
	for _, p := range c.Personas {
		if p.Name != persona || len(p.Routine) == 0 {
			continue
		}
		day, minute := now.Weekday(), now.Hour()*60+now.Minute()
		if width := int(p.Variation / time.Minute); width > 0 {
			// Shift the entire routine consistently without consuming action draws.
			offset := p.shift(seed)
			minute -= offset
			if minute < 0 {
				day = (day + 6) % 7
				minute += 1440
			}
			if minute >= 1440 {
				day = (day + 1) % 7
				minute -= 1440
			}
		}
		for _, window := range p.Routine {
			if window.active(day, minute) {
				return window
			}
		}
		break
	}
	return Routine{Period: Period{Name: "free"}}
}
