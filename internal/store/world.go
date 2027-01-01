package store

import (
	"entropy/internal/config"
	"entropy/internal/simulation"
	"math"
	"time"
)

type World struct {
	Seed          int64
	Wall, Virtual time.Time
	Scale         float64
}

func (w World) At(now time.Time) time.Time {
	return w.Virtual.Add(time.Duration(float64(now.Sub(w.Wall)) * w.Scale))
}

// EventDue keeps one appointment and never moves a response ahead of Retry-After.
func (w World) EventDue(c *config.Config, u *simulation.User, now, due, retry time.Time) time.Time {
	if len(c.Events) == 0 || u.Active || u.Churned || !due.After(now) || !retry.Before(due) {
		return due
	}
	if retry.After(now) {
		now = retry
	}
	after := w.At(now).In(c.Zone)
	before := w.At(due).In(c.Zone)
	target := before
	awake := func(at time.Time) bool { return simulation.AwakeAt(at.Hour(), u.WakeHour, u.BedHour) }
	for i := range c.Events {
		target = c.Events[i].EarlierReturn(after, target, w.Seed, u.Seed, u.Persona, awake)
	}
	if target.Equal(before) {
		return due
	}
	// Round up so a fast clock cannot dispatch just before the same response twice.
	return w.Wall.Add(time.Duration(math.Ceil(float64(target.Sub(w.Virtual)) / w.Scale)))
}

func (u *LocalUser) ScheduleEvent(w World, c *config.Config, now time.Time) {
	u.NaturalDue = time.Time{}
	if earlier := w.EventDue(c, &u.User, now, u.Due, u.Retry); earlier.Before(u.Due) {
		u.NaturalDue, u.Due = u.Due, earlier
	}
}
