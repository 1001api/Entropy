package store

import (
	"entropy/internal/config"
	"entropy/internal/simulation"
	"testing"
	"time"
)

func TestEventAppointments(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/rain.yaml")
	if err != nil {
		t.Fatal(err)
	}
	e := &c.Events[0]
	*e.Chance = 1
	c.Scale = 120
	now := time.Now()
	w := World{Wall: now, Virtual: time.Date(2026, 3, 2, 16, 29, 0, 0, c.Zone), Scale: c.Scale, Seed: 94}
	due := now.Add(90 * time.Second)
	count := 0
	for id := int64(1); id <= 1000; id++ {
		u, err := simulation.NewUser(c, id, w.Seed)
		if err != nil {
			t.Fatal(err)
		}
		draw := u.Draw
		at := w.EventDue(c, &u, now, due, time.Time{})
		vars := c.DecisionVars(u.Vars, w.Virtual.Add(time.Hour), u.Persona, u.Seed, u.WorldSeed())
		reached, err := config.Resolve("$time.events.heavy_rain", vars)
		if err != nil || reached != at.Before(due) || u.Draw != draw {
			t.Fatal(id, reached, at, err)
		}
		if at == due {
			continue
		}
		count++
		if id > 700 || at.Sub(now) < 500*time.Millisecond || at.Sub(now) >= 10500*time.Millisecond {
			t.Fatal(id, at)
		}
		if w.EventDue(c, &u, at, due, time.Time{}) != due || w.EventDue(c, &u, now, due, at.Add(time.Second)) != due || w.EventDue(c, &u, now, now.Add(time.Millisecond), time.Time{}) != now.Add(time.Millisecond) {
			t.Fatal("replayed, delayed or ignored retry", id)
		}
		u.Active = true
		if w.EventDue(c, &u, now, due, time.Time{}) != due {
			t.Fatal("active")
		}
		u.Active = false
		u.BedHour = 16
		if w.EventDue(c, &u, now, due, time.Time{}) != due {
			t.Fatal("asleep")
		}
	}
	if count < 350 || count > 490 {
		t.Fatal(count)
	}
	t.Logf("%d riders with earlier visits", count)
}

func TestEventSavedSchedule(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/rain.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c.Size = 1
	c.Personas[0].Share = 1
	c.Personas[0].ArrivalSpread = 24 * time.Hour
	*c.Events[0].Chance = 1
	*c.Events[0].Reach = 1
	db, err := OpenLocal(t.TempDir(), "events", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	start := time.Date(2026, 3, 2, 16, 30, 0, 0, c.Zone)
	var due time.Time
	prepare := func() time.Time {
		w, err := db.Prepare(t.Context(), c, World{Wall: now, Virtual: start, Seed: 94}, func(u *LocalUser, _ *Intent) { due = u.Due })
		if err != nil {
			t.Fatal(err)
		}
		return w.At(due)
	}
	events := c.Events
	c.Events = nil
	original := prepare()
	c.Events = events
	at := prepare()
	if !at.Before(original) || at.Before(start) || !at.Before(start.Add(20*time.Minute)) {
		t.Fatal(original, at)
	}
	db.Freeze(now)
	now = now.Add(time.Hour)
	db.ResumeAt(now)
	c.Scale = 10
	if delta := prepare().Sub(at); delta > 10 || delta < -10 {
		t.Fatal(delta)
	}
	c.Events[0].End(start.Add(time.Second))
	if delta := prepare().Sub(original); delta > 10 || delta < -10 {
		t.Fatal("ending did not restore original appointment", delta)
	}
	c.Events[0].Trigger(start, 30*time.Minute)
	if manual := prepare(); !manual.Before(start.Add(20 * time.Minute)) {
		t.Fatal("manual response missed", manual)
	}
	c.Events[0].End(start.Add(time.Second))
	if delta := prepare().Sub(original); delta > 10 || delta < -10 {
		t.Fatal("manual cancellation lost original appointment", delta)
	}
}
