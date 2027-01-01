package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"entropy/internal/config"
	"entropy/internal/dashboard"
	"entropy/internal/jobs"
	"entropy/internal/store"
)

type runMark struct {
	Time  time.Time `json:"time"`
	Label string    `json:"label"`
}
type runHistory struct {
	ConfigPath string     `json:"-"`
	ID         int        `json:"id"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	State      string     `json:"state"`
	Events     []runMark  `json:"events"`
}

type simulation struct {
	http.Handler
	ctx        context.Context
	opts       options
	dashboard  http.Handler
	view       context.Context
	disconnect context.CancelFunc
	readers    sync.WaitGroup
	db         *store.Local
	path       string
	mu         sync.Mutex
	state      string
	worker     *jobs.Worker
	cancel     context.CancelFunc
	failure    error
	fatal      chan error
	runs       []runHistory
	runID      int
}

func simulationHandler(ctx context.Context, o options) *simulation {
	mux := http.NewServeMux()
	s := &simulation{Handler: http.NewCrossOriginProtection().Handler(mux), ctx: ctx, opts: o, state: "stopped", dashboard: dashboard.LocalHandler(nil, "")}
	s.view, s.disconnect = context.WithCancel(ctx)
	mux.HandleFunc("GET /api/simulation", s.control)
	mux.HandleFunc("GET /api/runs", s.runHistory)
	if o.target != nil {
		mux.Handle("GET /api/target", o.target)
	}
	if o.demo {
		mux.HandleFunc("GET /", s.page)
		for _, action := range []string{"trigger-event", "pause-event", "resume-event", "end-event"} {
			mux.HandleFunc("POST /api/simulation/"+action, func(w http.ResponseWriter, r *http.Request) {
				r.SetPathValue("action", action)
				s.control(w, r)
			})
		}
	} else {
		mux.HandleFunc("/", s.page)
		mux.HandleFunc("POST /api/simulation/{action}", s.control)
	}
	if _, err := os.Stat(o.path); o.limit > 0 || o.path != "entropy.yaml" || !errors.Is(err, os.ErrNotExist) {
		s.failure = s.selectConfig(o.path)
	}
	return s
}

func (s *simulation) control(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.mu.Lock()
	paths := s.configs()
	var err error
	switch action := r.PathValue("action"); {
	case s.stale(r):
		err = errors.New("configuration changed in another tab")
	case action == "reset" && (!r.URL.Query().Has("current") || r.URL.Query().Get("confirm") != "true"):
		err = errors.New("reset requires the current configuration and confirmation")
	case action == "select" || action == "create":
		err = s.change(action, r.URL.Query().Get("path"), paths)
		if action == "create" {
			paths = s.configs()
		}
	case action == "trigger-event", action == "end-event", action == "pause-event", action == "resume-event":
		err = s.eventControl(r, action)
	case action == "speed" || action == "skip":
		scale, e := strconv.Atoi(r.URL.Query().Get("scale"))
		if action == "speed" && (e != nil || !slices.Contains([]int{1, 5, 10, 30, 60, 120}, scale)) {
			err = errors.New("invalid speed")
			break
		}
		if s.state != "running" || !r.URL.Query().Has("current") {
			err = errors.New("select a running simulation")
			break
		}
		if err = s.stop(); err != nil {
			break
		}
		c := *s.db.Config
		label := "Skipped to next decision"
		if action == "speed" {
			c.Scale = float64(scale)
			label = "Speed " + strconv.Itoa(scale) + "×"
			s.db.ResumeAt(time.Now())
		} else {
			s.db.SkipAt(time.Now())
		}
		err = s.launch(&c, "resume", label)
		if err != nil {
			s.state = "paused"
			s.markRun("Paused", "paused")
		}
	case action != "":
		err = s.transition(action)
	}
	if s.path != "" && !slices.Contains(paths, s.path) {
		paths = append(paths, s.path)
	}
	status := map[string]any{"state": s.state, "world": s.opts.world, "path": s.path, "configs": paths, "locked": s.locked()}
	if s.opts.demo && s.db != nil {
		status["demo"] = s.db.Population
		status["target"] = s.opts.target != nil
	}
	if s.failure != nil {
		status["error"] = s.failure.Error()
	}
	s.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// Serialize transitions so a replacement worker never overlaps a draining one.
func (s *simulation) transition(action string) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if s.db == nil {
		return errors.New("select a configuration first")
	}
	c := s.db.Config
	switch action {
	case "pause":
		if s.state != "running" {
			return errors.New("only a running simulation can be paused")
		}
		if err := s.stop(); err != nil {
			return err
		}
		s.state = "paused"
		s.markRun("Paused", "paused")
		return nil
	case "stop":
		if err := s.stop(); err != nil {
			return err
		}
		s.endRun("Stopped")
		return nil
	case "resume":
		if s.state != "paused" {
			return errors.New("only a paused simulation can be resumed")
		}
		s.db.ResumeAt(time.Now())
	case "start", "restart", "reset":
		if action == "start" && s.state != "stopped" {
			return errors.New("simulation already started")
		}
		next, err := load(s.path)
		if err != nil {
			return err
		}
		if next.Database.Path != c.Database.Path {
			return errors.New("database.path changed. Stop and reopen the configuration to switch databases")
		}
		if err := s.stop(); err != nil {
			return err
		}
		if action == "reset" {
			s.drainReaders()
			s.db.ResetOnStart()
			s.dashboard = dashboard.LocalHandler(s.db, s.path)
		}
		c = next
	default:
		return errors.New("unknown simulation action")
	}
	label := map[string]string{"start": "Started", "restart": "Restarted", "resume": "Resumed", "reset": "Reset"}[action]
	if action == "restart" || action == "reset" {
		s.endRun(label)
	}
	if action == "reset" {
		// Prepare without starting a dispatcher, even for immediately due visitors.
		world, err := s.db.Prepare(s.ctx, c, store.World{}, func(*store.LocalUser, *store.Intent) {})
		if err != nil {
			return err
		}
		s.db.Freeze(world.Wall)
		s.state, s.failure = "paused", nil
		s.startRun(label, world.Wall)
		return nil
	}
	return s.launch(c, action, label)
}

func (s *simulation) launch(c *config.Config, action, label string) error {
	started := time.Now()
	ctx, cancel := context.WithCancel(s.ctx)
	worker, err := jobs.StartLocal(ctx, s.db, c, store.World{})
	if err != nil {
		cancel()
		return err
	}
	s.worker, s.cancel, s.state, s.failure = worker, cancel, "running", nil
	if action == "resume" {
		s.markRun(label, "running")
	} else {
		s.startRun(label, started)
	}
	go func() {
		<-worker.Done
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.worker == worker {
			if err := s.stop(); err != nil && s.fatal != nil {
				s.fatal <- err
			}
			s.endRun("Stopped")
		}
	}()
	return nil
}

func (s *simulation) stop() error {
	s.state = "stopped"
	if s.worker == nil {
		return nil
	}
	s.cancel()
	select {
	case <-s.worker.Done:
	case <-time.After(18 * time.Second):
		s.worker.Cancel()
		<-s.worker.Done
	}
	s.db.Freeze(time.Now())
	s.failure = s.worker.Err
	s.worker, s.cancel = nil, nil
	return s.failure
}

func (s *simulation) startRun(label string, now time.Time) {
	s.runID++
	s.runs = append(s.runs, runHistory{ConfigPath: s.path, ID: s.runID, StartedAt: now, State: s.state, Events: []runMark{{Time: now, Label: label}}})
}

func (s *simulation) markRun(label, state string) {
	if len(s.runs) == 0 {
		return
	}
	run := &s.runs[len(s.runs)-1]
	if run.EndedAt == nil {
		run.State = state
		run.Events = append(run.Events, runMark{Time: time.Now(), Label: label})
	}
}

func (s *simulation) endRun(label string) {
	if len(s.runs) == 0 {
		return
	}
	run := &s.runs[len(s.runs)-1]
	if run.EndedAt != nil {
		return
	}
	now := time.Now()
	run.EndedAt, run.State = &now, "stopped"
	run.Events = append(run.Events, runMark{Time: now, Label: label})
}

func (s *simulation) runHistory(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	runs := make([]runHistory, 0, len(s.runs))
	for _, run := range s.runs {
		if run.ConfigPath == s.path {
			runs = append(runs, run)
		}
	}
	_ = json.NewEncoder(w).Encode(runs)
}

// Use the same drain and virtual-clock handoff as a speed change.
func (s *simulation) eventControl(r *http.Request, action string) error {
	q := r.URL.Query()
	if s.state != "running" || !q.Has("current") {
		return errors.New("select a running simulation")
	}
	c := *s.db.Config
	c.Events = slices.Clone(c.Events)
	i := slices.IndexFunc(c.Events, func(e config.WorldEvent) bool { return e.Name == q.Get("name") })
	if i < 0 {
		return errors.New("unknown world event")
	}
	event := &c.Events[i]
	world := s.db.World
	at := world.At(time.Now()).In(c.Zone)
	occurrence, active := event.CurrentAt(at, world.Seed)
	trigger := action == "trigger-event"
	paused := !event.Override.PausedAt.IsZero()
	if trigger == active || action == "pause-event" && paused || action == "resume-event" && !paused {
		return errors.New("event state changed, refresh and retry")
	}
	duration := event.MaxDuration()
	if trigger {
		if q.Has("duration") {
			var err error
			duration, err = time.ParseDuration(q.Get("duration"))
			if err != nil {
				return errors.New("invalid event duration")
			}
		}
		if err := event.ValidateDuration(duration); err != nil {
			return err
		}
	} else if q.Get("start") != occurrence.Start.Format(time.RFC3339Nano) {
		return errors.New("event occurrence changed, refresh and retry")
	}
	if err := s.stop(); err != nil {
		return err
	}
	at = s.db.World.Virtual.In(c.Zone)
	latest, stillActive := event.CurrentAt(at, world.Seed)
	changed := stillActive != active || active && !latest.Start.Equal(occurrence.Start)
	label := "Ended " + event.Name
	if changed {
		label = "Resumed after event changed"
	} else if action == "pause-event" {
		event.Pause(latest, at)
		label = "Paused " + event.Name
	} else if action == "resume-event" {
		event.Resume(at)
		label = "Resumed " + event.Name
	} else if trigger {
		event.Trigger(at, duration)
		label = "Triggered " + event.Name
	} else {
		event.End(at)
	}
	s.db.ResumeAt(time.Now())
	if err := s.launch(&c, "resume", label); err != nil {
		s.state = "paused"
		s.markRun("Paused", "paused")
		return err
	}
	if changed {
		return errors.New("event changed while draining requests, refresh and retry")
	}
	return nil
}
