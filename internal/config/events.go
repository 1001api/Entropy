package config

import (
	"cmp"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

type WorldEvent struct {
	Period              `yaml:",inline"`
	Annual              string
	Monthly             *int
	Dates               []string
	firstDate, lastDate int
	month               time.Month
	day                 int
	Chance, Reach       *float64
	Personas            []string
	ReturnSpread        *time.Duration `yaml:"return_spread"`
	ExpectedOutcome     *string        `yaml:"expected_outcome"`
	Duration            []time.Duration
	RampUp              time.Duration `yaml:"ramp_up"`
	Decay               time.Duration
	Override            EventOverride `yaml:"-"`
	key                 uint64
}

func (e *WorldEvent) validate(personas []Persona) error {
	if err := e.Period.validate(); err != nil {
		return err
	}
	if e.Monthly != nil && (*e.Monthly < 1 || *e.Monthly > 31 || e.Days != nil || e.Annual != "" || e.Dates != nil) {
		return errors.New("monthly requires a day from 1 to 31 without days, dates or annual")
	}
	if e.Dates != nil {
		if len(e.Dates) != 2 || e.Annual != "" {
			return errors.New("dates requires two YYYY-MM-DD dates without annual")
		}
		for i, dest := range []*int{&e.firstDate, &e.lastDate} {
			date, err := time.Parse(time.DateOnly, e.Dates[i])
			if err != nil {
				return errors.New("dates must use YYYY-MM-DD")
			}
			*dest = calendarDate(date)
		}
		if e.firstDate > e.lastDate {
			return errors.New("dates must be in chronological order")
		}
	}
	if e.Annual != "" {
		date, err := time.Parse("01-02", e.Annual)
		if err != nil || e.Days != nil {
			return errors.New("annual requires an MM-DD date without days")
		}
		e.month, e.day = date.Month(), date.Day()
	}
	e.Chance = cmp.Or(e.Chance, new(1.0))
	e.Reach = cmp.Or(e.Reach, new(1.0))
	if !(*e.Chance >= 0 && *e.Chance <= 1 && *e.Reach >= 0 && *e.Reach <= 1) {
		return errors.New("chance and reach must be between 0 and 1")
	}
	if e.Personas != nil && len(e.Personas) == 0 {
		return errors.New("personas cannot be empty")
	}
	for _, name := range e.Personas {
		if !slices.ContainsFunc(personas, func(p Persona) bool { return p.Name == name }) {
			return fmt.Errorf("unknown persona %s", name)
		}
	}
	window := e.window()
	if e.Duration != nil {
		if len(e.Duration) != 2 || e.Duration[0] <= 0 || e.Duration[0] > e.Duration[1] || e.Duration[1] > window {
			return errors.New("duration requires [minimum, maximum] within the window")
		}
		window = e.Duration[0]
	}
	if e.RampUp < 0 || e.Decay < 0 || e.RampUp > window || e.Decay > window-e.RampUp {
		return errors.New("ramp_up and decay must fit the shortest duration")
	}
	if d := e.ReturnSpread; d != nil && (*d <= 0 || *d > window) {
		return errors.New("return_spread must be positive and fit the event window")
	}
	if e.ExpectedOutcome != nil && strings.TrimSpace(*e.ExpectedOutcome) == "" {
		return errors.New("expected_outcome cannot be blank")
	}
	h := fnv.New64a()
	h.Write([]byte(e.Name))
	e.key = h.Sum64()
	return nil
}

// EventOverride belongs to a saved world. Ignore scheduled openings covered by a manual run.
type EventOverride struct {
	Start, End, SkipBefore time.Time
	PausedAt               time.Time
	Scheduled              bool
	Key                    *uint64
}

func (e *WorldEvent) MaxDuration() time.Duration {
	if len(e.Duration) > 0 {
		return e.Duration[1]
	}
	return e.window()
}

func (e *WorldEvent) window() time.Duration {
	minutes := e.end - e.start
	if minutes < 0 {
		minutes += 1440
	}
	return time.Duration(minutes) * time.Minute
}

func (e *WorldEvent) ValidateDuration(duration time.Duration) error {
	if duration <= 0 || duration > 24*time.Hour || duration < e.RampUp+e.Decay || e.ReturnSpread != nil && duration < *e.ReturnSpread {
		return errors.New("duration must fit the response spread and ramps and be at most 24h")
	}
	return nil
}

func (e *WorldEvent) Trigger(at time.Time, duration time.Duration) {
	e.Override = EventOverride{Start: at, End: at.Add(duration), SkipBefore: at.Add(duration)}
}

func (e *WorldEvent) End(at time.Time) {
	e.Override = EventOverride{SkipBefore: at.Add(time.Nanosecond)}
}

// Preserve the opening's random draws while shifting its clock on resume.
func (e *WorldEvent) Pause(o Occurrence, at time.Time) {
	e.Override = EventOverride{Start: o.Start, End: o.End, SkipBefore: o.End, PausedAt: at, Scheduled: !o.Manual, Key: &o.key}
}

func (e *WorldEvent) Resume(at time.Time) {
	v := &e.Override
	shift := at.Sub(v.PausedAt)
	v.Start, v.End = v.Start.Add(shift), v.End.Add(shift)
	v.SkipBefore = v.End
	v.PausedAt = time.Time{}
}

func (e *WorldEvent) CurrentAt(now time.Time, worldSeed int64) (Occurrence, bool) {
	if !e.Override.PausedAt.IsZero() {
		return e.overridden(now.Location(), worldSeed), true
	}
	return e.ActiveAt(now, worldSeed)
}

func (e *WorldEvent) overridden(zone *time.Location, worldSeed int64) Occurrence {
	start := e.Override.Start.In(zone)
	key := rand.NewPCG(uint64(worldSeed), e.key^uint64(start.UnixNano())).Uint64()
	if e.Override.Key != nil {
		key = *e.Override.Key
	}
	return Occurrence{Start: start, End: e.Override.End.In(zone), Manual: !e.Override.Scheduled, key: key}
}

func (e *WorldEvent) Intensity(o Occurrence, now time.Time) float64 {
	if now.Before(o.Start) || !now.Before(o.End) {
		return 0
	}
	if age := now.Sub(o.Start); age < e.RampUp {
		return float64(age) / float64(e.RampUp)
	}
	if left := o.End.Sub(now); left < e.Decay {
		return float64(left) / float64(e.Decay)
	}
	return 1
}

type Occurrence struct {
	Manual     bool
	Start, End time.Time
	key        uint64
}

// Clamp a missing local boundary to the clock change instead of opening early.
func boundary(day time.Time, minute int) time.Time {
	if minute == 1440 {
		day = day.AddDate(0, 0, 1)
		minute = 0
	}
	y, m, d := day.Date()
	at := time.Date(y, m, d, 0, minute, 0, 0, day.Location())
	if actual := at.Hour()*60 + at.Minute(); actual != minute {
		start, end := at.ZoneBounds()
		if actual < minute {
			return end
		}
		return start
	}
	return at
}

func calendarDate(t time.Time) int { return t.Year()*1000 + t.YearDay() }

func (e *WorldEvent) on(day time.Time, worldSeed int64) (Occurrence, bool) {
	if !e.days[day.Weekday()] || *e.Chance == 0 || e.month != 0 && (day.Month() != e.month || day.Day() != e.day) {
		return Occurrence{}, false
	}
	if e.Monthly != nil && day.Day() != *e.Monthly {
		return Occurrence{}, false
	}
	keyDate := calendarDate(day)
	if e.Dates != nil && (keyDate < e.firstDate || keyDate > e.lastDate) {
		return Occurrence{}, false
	}
	date := uint64(keyDate)
	r := rand.New(rand.NewPCG(uint64(worldSeed), e.key^date))
	if r.Float64() >= *e.Chance {
		return Occurrence{}, false
	}
	start := boundary(day, e.start)
	if e.end < e.start {
		day = day.AddDate(0, 0, 1)
	}
	end := boundary(day, e.end)
	if !start.Before(end) {
		return Occurrence{}, false
	}
	key := r.Uint64()
	if len(e.Duration) > 0 {
		length := min(end.Sub(start), e.Duration[0]+time.Duration(r.Int64N(int64(e.Duration[1]-e.Duration[0])+1)))
		start = start.Add(time.Duration(r.Int64N(int64(end.Sub(start)-length) + 1)))
		end = start.Add(length)
	}
	return Occurrence{Start: start, End: end, key: key}, !start.Before(e.Override.SkipBefore)
}

func (e *WorldEvent) ActiveAt(now time.Time, worldSeed int64) (Occurrence, bool) {
	if !e.Override.PausedAt.IsZero() {
		return Occurrence{}, false
	}
	if !now.Before(e.Override.Start) && now.Before(e.Override.End) {
		return e.overridden(now.Location(), worldSeed), true
	}
	day := now
	if e.end < e.start && now.Hour()*60+now.Minute() < e.start {
		day = now.AddDate(0, 0, -1)
	}
	o, ok := e.on(day, worldSeed)
	return o, ok && !now.Before(o.Start) && now.Before(o.End)
}

func (e *WorldEvent) Reached(o Occurrence, persona string, seed int64) bool {
	return (e.Personas == nil || slices.Contains(e.Personas, persona)) &&
		rand.New(rand.NewPCG(o.key, uint64(seed))).Float64() < *e.Reach
}

func (e *WorldEvent) ResponseEnd(o Occurrence) time.Time {
	return o.Start.Add(min(*e.ReturnSpread, o.End.Sub(o.Start)))
}

// Each visitor has one fixed reaction time per opening, independent of action draws.
func (e *WorldEvent) EarlierReturn(after, before time.Time, worldSeed, seed int64, persona string, awake func(time.Time) bool) time.Time {
	if !e.Override.PausedAt.IsZero() || e.ReturnSpread == nil || *e.Reach == 0 {
		return before
	}
	consider := func(o Occurrence) {
		if !o.Start.Before(before) || !e.ResponseEnd(o).After(after) || !e.Reached(o, persona, seed) {
			return
		}
		r := rand.New(rand.NewPCG(^o.key, uint64(seed)))
		at := o.Start.Add(time.Duration(r.Int64N(int64(e.ResponseEnd(o).Sub(o.Start)))))
		if at.After(after) && at.Before(before) && awake(at) {
			before = at
		}
	}
	if e.Override.End.After(after) {
		consider(e.overridden(after.Location(), worldSeed))
	}
	if *e.Chance == 0 {
		return before
	}
	y, m, d := after.Date()
	day := time.Date(y, m, d, 12, 0, 0, 0, after.Location())
	if e.end < e.start {
		day = day.AddDate(0, 0, -1)
	}
	last := time.Date(before.Year(), before.Month(), before.Day(), 12, 0, 0, 0, before.Location())
	for ; !day.After(last); day = day.AddDate(0, 0, 1) {
		if o, ok := e.on(day, worldSeed); ok {
			consider(o)
		}
	}
	return before
}

func (m Modifier) directEvent() string {
	if len(m.When) != 1 {
		return ""
	}
	for field, raw := range m.When {
		name, ok := strings.CutPrefix(field, "time.events.")
		ops, _ := raw.(map[string]any)
		if ok && len(ops) == 1 && (ops["eq"] == true || ops["ne"] == false) {
			return name
		}
	}
	return ""
}

func (m Modifier) EventEffect(name string) (direct, referenced bool) {
	if m.directEvent() == name {
		return true, true
	}
	refs := ruleRefs(m.When)
	return false, slices.Contains(refs, "$time.events."+name) || slices.Contains(refs, "$time.intensity."+name)
}

// Compound rules keep their explicit thresholds instead of applying a second curve.
func (m Modifier) Multiplier(vars map[string]any) float64 {
	if name := m.directEvent(); name != "" {
		clock, _ := vars["time"].(map[string]any)
		levels, _ := clock["intensity"].(map[string]any)
		if level, ok := levels[name].(float64); ok && level < 1 {
			return 1 + level*(m.Multiply-1)
		}
	}
	return m.Multiply
}
