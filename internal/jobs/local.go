package jobs

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"entropy/internal/config"
	"entropy/internal/simulation"
	"entropy/internal/store"
)

const Workers = 100

type Worker struct {
	World  store.World
	Done   chan struct{}
	Cancel context.CancelFunc
	Err    error // Read after Done closes.
}

type localVisitor struct {
	user    *store.LocalUser
	pending *store.Intent
}

func StartLocal(ctx context.Context, db *store.Local, c *config.Config, initial store.World) (*Worker, error) {
	return startLocal(ctx, db, c, initial, Workers, &http.Client{}, nil)
}

type observeDispatch func(context.Context, time.Time, time.Duration) context.Context

func startLocal(ctx context.Context, db *store.Local, c *config.Config, initial store.World, count int, client *http.Client, observe observeDispatch) (*Worker, error) {
	users := make([]resident, c.Size)
	q := make(deadlines, 0, c.Size)
	world, err := db.Prepare(ctx, c, initial, func(u *store.LocalUser, i *store.Intent) {
		v := &users[u.User.ID-1]
		v.pending = i
		v.store(u)
		// A single active visitor must not pin the preparation chunk.
		if v.user != nil {
			copy := *u
			v.user = &copy
		}
		q = append(q, event{userID: u.User.ID, generation: u.Generation, due: u.Due})
	})
	if err != nil {
		return nil, err
	}
	engine := Engine{Config: db.Config, World: world, HTTP: client, observe: observe}
	dispatch, stop := context.WithCancel(ctx)
	work, cancel := context.WithCancel(context.WithoutCancel(ctx))
	w := &Worker{World: world, Done: make(chan struct{}), Cancel: cancel}
	ready, completed := make(chan event), make(chan event)
	var group sync.WaitGroup
	var first sync.Once
	fail := func(err error) { first.Do(func() { w.Err = err; stop() }) }
	group.Go(func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for dispatch.Err() == nil {
			if err := db.Prune(dispatch, time.Now()); err != nil {
				if dispatch.Err() == nil {
					fail(err)
				}
				return
			}
			select {
			case <-tick.C:
			case <-dispatch.Done():
				return
			}
		}
	})
	group.Go(func() { q.dispatch(dispatch, ready, completed) })
	// Bound the backlog and drain already executed requests even after dispatch stops.
	saves := make(chan store.LocalResult, 512)
	db.Runtime.Workers.Store(int64(count))
	work = context.WithValue(work, simulation.InFlightKey{}, &db.Runtime.InFlight)
	group.Go(func() { db.SampleRuntime(dispatch, saves) })
	var workers sync.WaitGroup
	for range count {
		workers.Go(func() {
			for job := range ready {
				if dispatch.Err() != nil {
					return
				}
				db.Processing(job.userID)
				db.Runtime.Busy.Add(1)
				result, err := engine.localStep(work, db, users[job.userID-1].load(), job)
				db.Runtime.Busy.Add(-1)
				if err != nil {
					fail(err)
					return
				}
				saves <- result
			}
		})
	}
	group.Go(func() { workers.Wait(); close(saves) })
	group.Go(func() {
		batch := make([]store.LocalResult, 0, cap(saves))
		for first := range saves {
			batch = append(batch[:0], first)
			for range min(len(saves), cap(batch)-1) {
				batch = append(batch, <-saves)
			}
			if err := db.Save(batch...); err != nil {
				// Discard unsaved results on failure. Persisted write intents protect recovery.
				fail(err)
				for range saves {
				}
				return
			}
			for _, r := range batch {
				u := r.User
				users[u.User.ID-1].store(u)
				if u.User.Churned {
					continue
				}
				select {
				case completed <- event{userID: u.User.ID, generation: u.Generation, due: u.Due}:
				case <-dispatch.Done():
				}
			}
			clear(batch)
		}
	})
	go func() { group.Wait(); stop(); cancel(); db.Runtime.Workers.Store(0); close(w.Done) }()
	return w, nil
}

func (w *Engine) localStep(ctx context.Context, db *store.Local, v *localVisitor, job event) (store.LocalResult, error) {
	u := v.user
	if u.Generation != job.generation {
		return store.LocalResult{}, errors.New("stale Pebble generation")
	}
	s := store.Step{User: u.User}
	e := &s.Event
	e.UserID, e.Generation, e.SessionID = job.userID, job.generation, u.Session
	e.Virtual = w.World.At(time.Now()).In(w.Config.Zone)
	s.Choose(w.Config, job.due)
	if w.observe != nil {
		ctx = w.observe(ctx, job.due, e.Lag)
	}
	a := simulation.RequestAction(w.Config, e.Action, e.Step)
	writing := simulation.IsWrite(a)
	if v.pending != nil {
		if v.pending.Matches(w.Config, e.Action) && e.Step == v.pending.Step && e.Iteration == v.pending.Iteration {
			s.User.IdempotencyKey = v.pending.Key
		} else {
			s.Uncertain = true
			s.User.Block(v.pending.Action)
			e.Action = v.pending.Action
			e.Step, e.Iteration = v.pending.Step, v.pending.Iteration
			pending := simulation.RequestAction(w.Config, e.Action, e.Step)
			e.Method, e.Endpoint = pending.Method, pending.Path
		}
	} else if writing || a.CanReplay() {
		if err := db.BeginWrite(w.Config, &s); err != nil {
			return store.LocalResult{}, err
		}
		writing = true
	}
	if err := w.execute(ctx, &s); err != nil {
		return store.LocalResult{}, err
	}
	s.User.IdempotencyKey = ""
	u.User, u.Due, u.Retry = s.User, s.Due, s.Retry
	if !s.Uncertain {
		u.ScheduleEvent(w.World, w.Config, e.Wall)
	}
	u.Generation++
	result := store.LocalResult{User: u, Event: *e, ClearIntent: writing || v.pending != nil}
	v.pending = nil
	return result, nil
}
