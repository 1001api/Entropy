package config

import (
	"strings"
	"testing"
	"time"
)

func TestEventValidation(t *testing.T) {
	const event = `name: rain, between: ["16:30", "18:00"]`
	for _, bad := range []string{"chance: .nan", "reach: -1", "chance: 1.01", "personas: []", "personas: [unknown]", "return_spread: 0s", "return_spread: 91m", "expected_outcome: ' '", "days: [never]", "unknown: true", "chance: 1}, {" + event} {
		if _, err := loadText(t, prefix+"simulation: {events: [{"+event+", "+bad+"}]}\n"+inline); err == nil {
			t.Error("accepted", bad)
		}
	}
	if _, err := loadText(t, prefix+strings.Replace(inline, "method:", "requires: {time.events.missing: {eq: true}}, method:", 1)); err == nil || !strings.Contains(err.Error(), "unknown world event") {
		t.Fatal(err)
	}
}

func TestOvernightEvent(t *testing.T) {
	c, err := loadText(t, prefix+`simulation:
  timezone: Asia/Jakarta
  events:
    - {name: rain, days: [fri], between: ["23:00","02:00"]}
    - {name: dry, between: ["23:00","02:00"], chance: 0}
    - {name: remote, between: ["23:00","02:00"], reach: 0}
`+inline)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 3, 6, 23, 0, 0, 0, c.Zone)
	for _, d := range []time.Duration{-1, 0, time.Hour, 3*time.Hour - 1, 3 * time.Hour, 24 * time.Hour} {
		vars := c.DecisionVars(map[string]any{}, start.Add(d).UTC(), "", 23, 42)
		for name, want := range map[string]bool{"rain": d >= 0 && d < 3*time.Hour, "dry": false, "remote": false} {
			if got, err := Resolve("$time.events."+name, vars); err != nil || got != want {
				t.Error(d, name, got, err)
			}
		}
	}
}

func TestEventClockChanges(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	e := WorldEvent{Period: Period{Name: "rain", Between: []string{"01:00", "02:30"}}}
	if err := e.validate(nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		month  time.Month
		day    int
		length time.Duration
	}{{3, 8, time.Hour}, {11, 1, 150 * time.Minute}} {
		at := time.Date(2026, tc.month, tc.day, 1, 0, 0, 0, zone)
		o, active := e.ActiveAt(at, 100)
		if !active || o.End.Sub(o.Start) != tc.length {
			t.Error(o)
		}
		if _, active := e.ActiveAt(o.End, 100); active {
			t.Error("still active", o)
		}
	}
}

func TestSharedEventDraw(t *testing.T) {
	c, err := loadText(t, prefix+`simulation:
  events:
    - {name: rain, between: ["10:00","11:00"], chance: 0.5}
    - {name: wind, between: ["10:00","11:00"]}
`+inline)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[bool]bool{}
	for day := 1; day <= 30; day++ {
		at := time.Date(2026, 3, day, 10, 0, 0, 0, c.Zone)
		_, active := c.Events[0].ActiveAt(at, 94)
		seen[active] = true
		c.Events[0], c.Events[1] = c.Events[1], c.Events[0]
		for id := int64(1); id <= 10; id++ {
			vars := c.DecisionVars(map[string]any{}, at.Add(time.Duration(id)*time.Minute), "", 94^id, 94)
			got, err := Resolve("$time.events.rain", vars)
			if err != nil || got != active {
				t.Fatal(day, id, got, active, err)
			}
		}
		c.Events[0], c.Events[1] = c.Events[1], c.Events[0]
	}
	if len(seen) != 2 {
		t.Fatal("expected rainy and dry days")
	}
}

func TestRandomEventCurve(t *testing.T) {
	const defs = `simulation:
  events:
    - {name: rain, between: ["23:00","03:00"], duration: [30m, 1h], ramp_up: 10m, decay: 5m}
`
	c, err := loadText(t, prefix+defs+inline)
	if err != nil {
		t.Fatal(err)
	}
	e := &c.Events[0]
	day := time.Date(2026, 3, 6, 23, 0, 0, 0, c.Zone)
	o, ok := e.on(day, 94)
	if !ok || o.Start.Before(day) || o.End.After(day.Add(4*time.Hour)) || o.End.Sub(o.Start) < 30*time.Minute || o.End.Sub(o.Start) > time.Hour {
		t.Fatal(o)
	}
	next, _ := e.on(day.AddDate(0, 0, 1), 94)
	if next.Start.Sub(o.Start) == 24*time.Hour || next.End.Sub(next.Start) == o.End.Sub(o.Start) {
		t.Fatal("no variation")
	}
	m := Modifier{When: map[string]any{"time.events.rain": map[string]any{"eq": true}}, Multiply: 3}
	for at, level := range map[time.Time]float64{o.Start: 0, o.Start.Add(5 * time.Minute): .5, o.Start.Add(12 * time.Minute): 1, o.End.Add(-150 * time.Second): .5, o.End: 0} {
		got, active := e.ActiveAt(at, 94)
		if active != at.Before(o.End) || active && got != o {
			t.Fatalf("unstable occurrence at %v", at)
		}
		vars := c.DecisionVars(map[string]any{}, at, "", 95, 94)
		v, err := Resolve("$time.intensity.rain", vars)
		if err != nil || v != level || m.Multiplier(vars) != 1+level*2 {
			t.Fatal(at, v, err)
		}
	}
	paused := o.Start.Add(5 * time.Minute)
	e.Pause(o, paused)
	if _, ok := e.ActiveAt(next.Start, 94); ok {
		t.Fatal("paused event reopened")
	}
	e.Resume(paused.Add(time.Hour))
	resumed, ok := e.ActiveAt(paused.Add(time.Hour), 94)
	if !ok || resumed.Manual || resumed.key != o.key || e.Intensity(resumed, paused.Add(time.Hour)) != .5 {
		t.Fatal(resumed)
	}
	e.End(o.Start.Add(time.Minute))
	if _, active := e.ActiveAt(o.Start.Add(2*time.Minute), 94); active {
		t.Fatal("ended event returned")
	}
	if _, active := e.ActiveAt(next.Start, 94); !active {
		t.Fatal("next day suppressed")
	}
	for _, bad := range []string{"duration: [30m]", "duration: [0s, 1h]", "duration: [30m, 5h]", "duration: [1h, 30m]", "duration: [10m, 1h]", "duration: [30m, 1h], return_spread: 31m"} {
		if _, err := loadText(t, prefix+strings.Replace(defs, "duration: [30m, 1h]", bad, 1)+inline); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestAnnualEvent(t *testing.T) {
	const defs = `simulation:
  timezone: Asia/Jakarta
  events:
    - {name: birthday, annual: "06-22", between: ["00:00", "24:00"]}
`
	c, err := loadText(t, prefix+defs+inline)
	if err != nil {
		t.Fatal(err)
	}
	event := &c.Events[0]
	if event.MaxDuration() != 24*time.Hour {
		t.Fatal(event.MaxDuration())
	}
	for _, year := range []int{2027, 2028} {
		start := time.Date(year, 6, 22, 0, 0, 0, 0, c.Zone)
		for _, d := range []time.Duration{-1, 0, 24*time.Hour - 1, 24 * time.Hour} {
			_, ok := event.ActiveAt(start.Add(d), 94)
			if ok != (d >= 0 && d < 24*time.Hour) {
				t.Fatal(start, d, ok)
			}
		}
	}
	for _, bad := range []string{`"06-31"`, `"2027-06-22"`, `"06-22", days: [sat]`} {
		if _, err := loadText(t, prefix+strings.Replace(defs, `"06-22"`, bad, 1)+inline); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestEventCalendar(t *testing.T) {
	loadEvent := func(rule string) (*Config, error) {
		return loadText(t, prefix+"simulation:\n  events:\n    - {name: special, "+rule+", between: [\"23:30\", \"01:00\"]}\n"+inline)
	}
	for rule, days := range map[string]map[string]bool{
		"monthly: 31":                         {"2027-02-01": true, "2027-03-01": false},
		`dates: ["2027-02-08", "2027-03-09"]`: {"2027-02-08": false, "2027-02-09": true, "2027-03-10": true, "2027-03-11": false},
		`annual: "12-31"`:                     {"2028-01-01": true, "2028-01-02": false},
	} {
		c, err := loadEvent(rule)
		if err != nil {
			t.Fatal(err)
		}
		for date, want := range days {
			midnight, err := time.ParseInLocation(time.DateOnly, date, c.Zone)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := c.Events[0].ActiveAt(midnight, 94); ok != want {
				t.Error(rule, date, ok)
			}
		}
	}
	for _, bad := range []string{"monthly: 0", "monthly: 32", "monthly: 2, days: [sun]", `dates: ["2027-03-01", "2027-02-28"]`, `dates: ["2027-02-30", "2027-03-01"]`, "dates: []"} {
		if _, err := loadEvent(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}
