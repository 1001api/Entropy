package simulation

import (
	"entropy/internal/config"
	"testing"
	"time"
)

func TestRetention(t *testing.T) {
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, churn := range []float64{0, .02} {
		c := &config.Config{Zone: time.UTC, Size: 100, Personas: []config.Persona{{Name: "regular", Share: 1, Awake: []int{6, 22}, Churn: churn}}}
		neutralLoss := 0
		for _, frustration := range []float64{0, 1} {
			var active [7]int
			var hourly [24]int
			lost := 0
			for _, seed := range []int64{94, 2026, 7103} {
				for id := int64(1); id <= 100; id++ {
					u, err := NewUser(c, id, seed)
					if err != nil {
						t.Fatal(err)
					}
					last := -1
					for now := start; now.Before(start.Add(7 * 24 * time.Hour)); {
						day := int(now.Sub(start) / (24 * time.Hour))
						if day != last {
							active[day]++
							last = day
						}
						if !u.awake(now) {
							t.Fatal(now)
						}
						if now != start {
							hourly[now.Hour()]++
						}
						u.recoverAt(now)
						u.Active = true
						u.Frustration = frustration
						result, err := Step(t.Context(), c, &u, "leave", nil)
						if err != nil || u.Active {
							t.Fatal(err)
						}
						if u.Churned {
							lost++
							break
						}
						if result.Delay <= 0 {
							t.Fatal(result)
						}
						now = now.Add(result.Delay)
					}
				}
			}
			t.Logf("churn=%g frustration=%g daily=%v lost=%d returns=%v", churn, frustration, active, lost, hourly)
			if frustration == 0 {
				neutralLoss = lost
			}
			if active[0] != 300 || churn == 0 && lost != 0 || churn > 0 && (lost == 0 || active[6] >= active[0] || frustration > 0 && lost <= 2*neutralLoss) {
				t.Fatal(active, lost)
			}
		}
	}
}

func TestHabit(t *testing.T) {
	c := &config.Config{Zone: time.UTC}
	u, _ := NewUser(c, 1, 94)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	u.Active = true
	u.LastStep = now
	u.nextVisit(c, false, now)
	if u.Habit != .2 {
		t.Fatal(u.Habit)
	}
	u.recoverAt(now.Add(7 * 24 * time.Hour))
	if u.Habit != .1 {
		t.Fatal(u.Habit)
	}
	u.nextVisit(c, false, u.LastStep)
	if u.Habit != .1 {
		t.Fatal("reinforced inactive visitor")
	}
}

func BenchmarkReturn(b *testing.B) {
	c := &config.Config{Zone: time.UTC}
	u, _ := NewUser(c, 1, 94)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		u.Active = true
		u.nextVisit(c, false, now)
	}
}
