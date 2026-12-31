package store

import (
	"entropy/internal/config"
	"entropy/internal/simulation"
	"slices"
	"sync"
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
	l.writable(int(id - 1)).Processing = true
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

const pageSize = 256

// Schedule snapshots share immutable pages. Writers copy only the first time
// they touch a page after a snapshot, without waiting for readers to finish.
type Schedule struct {
	pages   [][]Appointment
	count   int
	Release func()
}

func newSchedule(n int) Schedule {
	s := Schedule{count: n}
	for i := 0; i < n; i += pageSize {
		s.pages = append(s.pages, make([]Appointment, min(pageSize, n-i)))
	}
	return s
}

func (s Schedule) Len() int                 { return s.count }
func (s Schedule) At(i int) Appointment     { return s.pages[i/pageSize][i%pageSize] }
func (s Schedule) set(i int, a Appointment) { s.pages[i/pageSize][i%pageSize] = a }

func (l *Local) writable(i int) *Appointment {
	page := i / pageSize
	if l.readers > 0 && l.shared[page] {
		l.schedule.pages[page] = slices.Clone(l.schedule.pages[page])
		l.shared[page] = false
	}
	return &l.schedule.pages[page][i%pageSize]
}

// Call Release once the snapshot is no longer in use.
func (l *Local) Schedule() (World, *config.Config, Schedule, []DecisionCount) {
	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	view := l.schedule
	l.readers++
	view.Release = sync.OnceFunc(func() {
		l.stateMu.Lock()
		l.readers--
		l.stateMu.Unlock()
	})
	view.pages = slices.Clone(view.pages)
	for i := range l.shared {
		l.shared[i] = true
	}
	return l.World, l.Config, view, slices.Clone(l.decisions)
}
