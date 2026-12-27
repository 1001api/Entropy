package store

import (
	"crypto/sha256"
	"encoding/json"
	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/simulation"
	"fmt"
	"time"
)

type Step struct {
	User       simulation.User
	Event      metrics.Event
	Due, Retry time.Time
	Uncertain  bool
}

// Only replay a stable request definition against the same backend.
func fingerprint(c *config.Config, name string, step int) string {
	a := simulation.RequestAction(c, name, step)
	if !a.CanReplay() {
		return ""
	}

	data, err := json.Marshal([]any{c.BaseURL, a.Method, a.Path, a.Body, a.Headers, a.Auth})
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (s *Step) Choose(c *config.Config, due time.Time) {
	e := &s.Event
	e.Lag = max(0, time.Since(due))
	e.Activity = c.RoutineAt(e.Virtual, s.User.Persona, s.User.Seed).Name
	e.Action = simulation.Choose(c, &s.User, e.Virtual)
	e.Step, e.Iteration = s.User.Position(c, e.Action)
	a := simulation.RequestAction(c, e.Action, e.Step)
	e.Method, e.Endpoint = a.Method, a.Path
	if s.User.Sequence != nil && e.Step > 0 {
		e.ActionDuration = s.User.Sequence.Duration
	}
}
