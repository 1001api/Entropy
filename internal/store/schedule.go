package store

import (
	"entropy/internal/config"
	"entropy/internal/simulation"
	"slices"
	"time"
)

// Appointment holds only immutable fields needed to read the committed schedule.
type Appointment struct {
	ID                                           int64
	Due                                          time.Time
	Persona, Reason                              string
	Wake, Bed                                    int
	Active, Sequence, Retry, Processing, Churned bool
}

func (u *LocalUser) Appointment() Appointment {
	v := u.User
	return Appointment{
		ID: v.ID, Due: u.Due, Persona: v.Persona, Reason: v.Reason, Wake: v.WakeHour, Bed: v.BedHour,
		Churned: v.Churned, Active: v.Active, Sequence: v.Sequence != nil, Retry: !u.Retry.IsZero() && u.Retry.Equal(u.Due),
	}
}

func (l *Local) Processing(id int64) {
	l.stateMu.Lock()
	l.schedule[id-1].Processing = true
	l.stateMu.Unlock()
}

func (a Appointment) Check() string {
	switch {
	case a.Churned:
		return "No further visits"
	case a.Processing:
		return "Decision in progress"
	case !a.Active:
		return "Check availability to start a visit"
	case a.Sequence:
		return "Continue sequence"
	default:
		return "Choose an action or leave"
	}
}

func (a Appointment) State(now time.Time) string {
	if a.Churned {
		return "Churned"
	}
	if a.Processing {
		return "Browsing"
	}
	if !simulation.AwakeAt(now.Hour(), a.Wake, a.Bed) {
		return "Sleeping"
	}
	if a.Retry {
		return "Waiting for retry"
	}
	if a.Sequence {
		return "In sequence"
	}
	if a.Active {
		return "Between actions"
	}
	switch a.Reason {
	case "Busy with routine", "First visit", "No eligible actions", "Waiting for cooldown":
		return a.Reason
	default:
		return "Away"
	}
}

const HistorySeconds = 6 * 3600

type DecisionCount struct {
	Second int64
	Count  int
}

func (l *Local) Schedule() (World, *config.Config, []Appointment, []DecisionCount) {
	l.stateMu.RLock()
	defer l.stateMu.RUnlock()
	return l.World, l.Config, slices.Clone(l.schedule), slices.Clone(l.decisions)
}
