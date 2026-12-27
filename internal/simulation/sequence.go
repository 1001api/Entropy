package simulation

import (
	"entropy/internal/config"
	"time"
)

// Sequence points to the next request. Step and iteration are one-based.
type Sequence struct {
	Name, Version   string
	Step, Iteration int
	Wrote           bool
	Duration        time.Duration
}

func RequestAction(c *config.Config, name string, step int) config.Action {
	if a, ok := c.Auth[name]; ok {
		return a
	}
	a := c.Actions[name]
	if len(a.Steps) == 0 {
		return a
	}
	if step < 1 || step > len(a.Steps) {
		return config.Action{}
	}
	return a.Steps[step-1]
}

func (u *User) Position(c *config.Config, name string) (int, int) {
	if s := u.Sequence; s != nil && s.Name == name {
		return s.Step, s.Iteration
	}
	if a := c.Actions[name]; len(a.Steps) > 0 || a.Repeat != nil {
		return 1, 1
	}
	return 0, 0
}

func (u *User) stopSequence() {
	if s := u.Sequence; s != nil {
		u.Sequence = nil
		if s.Wrote {
			u.Block(s.Name)
		}
	}
}

func (u *User) advance(c *config.Config, name string, a config.Action, elapsed time.Duration) bool {
	step, iteration := u.Position(c, name)
	if step == 0 {
		return false
	}
	parent := c.Actions[name]
	if a.Repeat != nil && iteration < *a.Repeat {
		iteration++
	} else {
		if step >= len(parent.Steps) {
			u.Sequence = nil
			return false
		}
		step++
		iteration = 1
	}
	if u.Sequence == nil {
		u.Sequence = &Sequence{Name: name, Version: parent.Version}
	}
	s := u.Sequence
	s.Step, s.Iteration = step, iteration
	s.Wrote = s.Wrote || IsWrite(a)
	s.Duration += elapsed
	return true
}
