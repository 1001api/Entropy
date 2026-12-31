package jobs

import (
	"context"
	"entropy/internal/config"
	"entropy/internal/simulation"
	"entropy/internal/store"
	"errors"
	"net/http"
	"time"
)

type Engine struct {
	Config  *config.Config
	World   store.World
	HTTP    *http.Client
	observe observeDispatch
}

func (w *Engine) execute(ctx context.Context, s *store.Step) error {
	e := &s.Event
	var err error
	r := simulation.Result{Outcome: "uncertain", Delay: time.Minute}
	if !s.Uncertain {
		r, err = simulation.Step(ctx, w.Config, &s.User, e.Action, w.HTTP)
		if err != nil {
			return errors.New("step execution failed")
		}
	}
	if e.Step > 0 {
		e.More = s.User.Sequence != nil
		e.ActionDuration += r.Elapsed
	}
	e.Requests = r.Requests
	e.Wall = time.Now()
	e.Outcome, e.Duration, e.Status, e.Counters, e.Rejected = r.Outcome, r.Elapsed, r.Status, r.Metrics, r.Rejected
	if s.User.Active && s.User.Sequence == nil && !s.User.VisitStart.IsZero() {
		if budget := w.Config.RoutineAt(e.Virtual, s.User.Persona, s.User.Seed).Budget; budget > 0 {
			r.Delay = min(r.Delay, max(0, s.User.VisitStart.Add(budget).Sub(e.Virtual)))
		}
	}
	s.Due = e.Wall.Add(max(simulation.Delay(r.Delay, w.Config.Scale), r.RetryAfter))
	s.Retry = e.Wall.Add(r.RetryAfter)
	if s.User.Churned {
		s.Due, s.Retry = time.Time{}, time.Time{}
	}
	return nil
}
