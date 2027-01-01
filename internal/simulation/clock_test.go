package simulation

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"entropy/internal/config"
)

func TestVirtualPeriods(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	if err := os.WriteFile(path, []byte(`base_url: http://localhost
database: {path: ./state}
population:
  size: 1
  personas: [{name: night, share: 1, awake: [17, 5]}]
simulation:
  timezone: Asia/Jakarta
  periods:
    - {name: rush, days: [fri], between: ["07:00", "09:00"]}
    - {name: rush, days: [fri], between: ["17:30", "19:00"]}
    - {name: late, days: [fri], between: ["23:00", "02:00"]}
features:
  feed:
    actions:
      read:
        method: GET
        path: /feed/${time.weekday}/${time.hour}
        requires: {time.periods.late: {eq: true}}
        modifiers:
          - when: {time.weekend: {eq: true}}
            multiply: 2
        outcomes:
          success: {when: {time.minute: {eq: 15}}}
`), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewUser(c, 1, 91)
	if err != nil {
		t.Fatal(err)
	}
	friday := time.Date(2026, 3, 6, 0, 0, 0, 0, c.Zone)
	for _, tc := range []struct {
		at         time.Duration
		rush, late bool
	}{
		{7 * time.Hour, true, false}, {9 * time.Hour, false, false}, {17*time.Hour + 30*time.Minute, true, false},
		{23 * time.Hour, false, true}, {25 * time.Hour, false, true}, {26 * time.Hour, false, false},
		{31 * time.Hour, false, false}, {47 * time.Hour, false, false},
	} {
		vars := c.WithTime(u.Vars, friday.Add(tc.at).UTC(), u.Persona, u.Seed, u.WorldSeed())
		for key, want := range map[string]bool{"rush": tc.rush, "late": tc.late} {
			if v, e := config.Resolve("$time.periods."+key, vars); e != nil || v != want {
				t.Error(tc, key, v, e)
			}
		}
	}
	a := c.Actions["feed.read"]
	score := func(now time.Time) float64 {
		return Score(a, &u, "feed.read", now, c.WithTime(u.Vars, now, u.Persona, u.Seed, u.WorldSeed()))
	}
	before := friday.Add(23 * time.Hour)
	after := before.Add(75 * time.Minute)
	if score(before) == 0 || score(after) != 2*score(before) || score(friday) != 0 {
		t.Fatal("period gate or weekend modifier")
	}
	if Choose(c, &u, before) != "wake" {
		t.Fatal("asleep")
	}
	u.Active = true
	if u.Resume(c, after) || !u.Active {
		t.Fatal("session split at midnight")
	}
	if name := Choose(c, &u, after.UTC()); name != "feed.read" {
		t.Fatal(name)
	}
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/feed/sat/0" {
			t.Error(r.URL.Path)
		}
		return response(200, "{}"), nil
	})}
	if result, e := Step(t.Context(), c, &u, "feed.read", client); e != nil || !result.Success || u.Vars["time"] != nil {
		t.Fatal(result, e)
	}
	bedtime := friday.Add(29 * time.Hour)
	if !u.Resume(c, bedtime) || u.Active {
		t.Fatal("still awake")
	}
	if d := u.Arrival(c, bedtime); d < 12*time.Hour || d >= 12*time.Hour+10*time.Minute {
		t.Fatal(d)
	}
}

func TestIndividualRoutines(t *testing.T) {
	c, err := config.Load("../../examples/time/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 3, 2, 9, 30, 0, 0, c.Zone)
	seen := map[any]bool{}
	for id := int64(16); id <= 65; id++ {
		u, err := NewUser(c, id, 94)
		if err != nil {
			t.Fatal(err)
		}
		at := func(now time.Time) map[string]any {
			return c.DecisionVars(u.Vars, now, u.Persona, u.Seed, u.WorldSeed())
		}
		activity := func(now time.Time) any { return at(now)["time"].(map[string]any)["activity"] }
		boundary := monday.Add(-time.Hour)
		seen[activity(boundary)] = true
		if activity(boundary) != activity(boundary.AddDate(0, 0, 7)) || activity(monday) != "work" || activity(monday.AddDate(0, 0, 5)) != "free" {
			t.Fatal(id)
		}
		a := c.Actions["news.long_read"]
		working := Score(a, &u, "news.long_read", monday, at(monday))
		a.Modifiers = nil
		if working <= 0 || working != 0.3*Score(a, &u, "news.long_read", monday, at(monday)) {
			t.Fatal("expected soft modifier")
		}
	}
	if !seen["work"] || !seen["commute"] {
		t.Fatal(seen)
	}
}

func TestAvailabilityAndAttention(t *testing.T) {
	c, err := config.Load("../../examples/time/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 2, 10, 0, 0, 0, c.Zone)
	u, _ := NewUser(c, 20, 42)
	work := &c.Personas[1].Routine[1]
	*work.Availability = 0
	if Choose(c, &u, now) != "wait" {
		t.Fatal("unavailable visitor woke")
	}
	r, _ := Step(t.Context(), c, &u, "wait", nil)
	if u.Active || r.Delay < 5*time.Minute || r.Delay >= 15*time.Minute {
		t.Fatal(r)
	}
	*work.Availability = 1
	if Choose(c, &u, now) != "wake" {
		t.Fatal("visitor didn't wake")
	}
	Step(t.Context(), c, &u, "wake", nil)
	if Choose(c, &u, now.Add(5*time.Minute)) != "leave" {
		t.Fatal("budget exceeded")
	}
	*work.Attention = 0
	if Choose(c, &u, now.Add(time.Minute)) != "leave" {
		t.Fatal("interruption ignored")
	}
}

func TestReturnWindowAndGoal(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 3, 2, 16, 20, 0, 0, c.Zone)
	start := c.Personas[0].NextReturnWindow(monday, monday.Add(2*time.Hour), u.Seed)
	if c.RoutineAt(start, u.Persona, u.Seed).Name != "commute" {
		t.Fatal("missed shifted commute", start)
	}
	u.LastStep = start.Add(-time.Minute)
	delay := u.nextVisit(c, false, u.LastStep)
	if delay < time.Minute || delay > 11*time.Minute || u.Goal != "transit.vehicles" {
		t.Fatal(delay, u.Goal)
	}
	if d := u.nextVisit(c, false, start); d < 6*time.Minute || d > 18*time.Minute {
		t.Fatal("commute interval", d)
	}
	draw := u.Draw
	info := u.Explain(c, start)
	if u.Draw != draw || info["unavailable"].(map[string]string)[u.Goal] == "" {
		t.Fatal("inspection consumed randomness or bypassed requirements")
	}
	u.Vars["session"] = map[string]any{"route_id": "1", "origin": "blok-m"}
	name := u.Goal
	score := func() float64 {
		return Score(c.Actions[name], &u, name, start, c.DecisionVars(u.Vars, start, u.Persona, u.Seed, u.WorldSeed()))
	}
	boosted := score()
	u.Goal = ""
	if boosted == 0 || boosted != 3*score() {
		t.Fatal("goal weight", boosted, score())
	}
}

func TestRecoveryAfterReload(t *testing.T) {
	c := &config.Config{Zone: time.UTC}
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	u.LastStep = start
	u.Fatigue, u.Frustration = .4, .8
	now := start.Add(15 * time.Minute)
	info := u.Explain(c, now)
	if info["fatigue"] != .2 || info["frustration"] != .1 || u.Fatigue != .4 || u.Frustration != .8 || u.LastStep != start {
		t.Fatal("incorrect projection", info)
	}
	data, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	var saved User
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	saved.Resume(c, now)
	if name := Choose(c, &saved, now); name != "wake" {
		t.Fatal(name)
	}
	if _, err = Step(t.Context(), c, &saved, "wake", nil); err != nil {
		t.Fatal(err)
	}
	Choose(c, &saved, now)
	if saved.Fatigue != .2 || saved.Frustration != .1 {
		t.Fatal(saved.Fatigue, saved.Frustration)
	}
}

func TestOvernightReturns(t *testing.T) {
	zone, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Zone: zone}
	now := time.Date(2026, 3, 1, 4, 50, 0, 0, zone)
	var spread bool
	for id := int64(1); id <= 100; id++ {
		u, _ := NewUser(c, id, 94)
		u.WakeHour, u.BedHour = 17, 5
		due := now.Add(u.nextVisit(c, false, now.UTC()))
		if !due.After(now) || !u.awake(due) {
			t.Fatal(due)
		}
		if due.Hour() >= 18 {
			spread = true
		}
	}
	if !spread {
		t.Fatal("all deferred returns clustered at wake")
	}
}

func TestRainModifier(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/rain.yaml")
	if err != nil {
		t.Fatal(err)
	}
	*c.Events[0].Chance = 1
	*c.Events[0].Reach = 1
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	draw := u.Draw
	start := time.Date(2026, 3, 2, 16, 30, 0, 0, c.Zone)
	const action = "transit.route_status"
	weights := func(at time.Time) map[string]float64 { return u.Explain(c, at)["weights"].(map[string]float64) }
	before, during, after := weights(start.Add(-time.Second)), weights(start), weights(start.Add(90*time.Minute))
	if before[action] != after[action] || during[action] <= before[action] || during[action]/during["transit.network"] < 2.9999 || u.Draw != draw {
		t.Fatal(before, during, after)
	}
	u.History[action] = start
	if weights(start.Add(time.Minute))[action] != 0 {
		t.Fatal("rain bypassed cooldown")
	}
}

func TestPaydayAdvanceTopUp(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range c.Events {
		if e.Name == "payday" {
			*e.Reach = 1
		}
	}
	for _, tc := range []struct {
		day, balance int
		want         bool
	}{
		{24, 5000, false}, {25, 5000, true}, {25, 15000, false}, {25, 25000, false},
	} {
		now := time.Date(2027, 1, tc.day, 12, 0, 0, 0, c.Zone)
		vars := c.DecisionVars(map[string]any{"memory": map[string]any{"balance": tc.balance}}, now, "office_commuters", 95, 94)
		ok, err := config.Match(c.Actions["account.top_up"].Requires, vars)
		if err != nil || ok != tc.want {
			t.Fatal(tc, ok, err)
		}
	}
}
