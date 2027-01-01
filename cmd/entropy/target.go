package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	sim "entropy/internal/simulation"
	"entropy/internal/store"
	"entropy/internal/transit"
)

const traceHeader = "X-Entropy-Request-ID"

type exchange struct {
	rideTime                      time.Time
	ID                            string
	Visitor                       int64
	Persona, Action, Method, Path string
	At                            time.Time
	Status, Bytes                 int
	MS                            float64
	Response                      map[string]any `json:",omitempty"`
}

type targetFeed struct {
	db      atomic.Pointer[store.Local]
	pending sync.Map
	mu      sync.Mutex
	recent  [200]exchange
	total   int
}

func (f *targetFeed) observe(r *http.Request, u *sim.User, action string) func() {
	id := rand.Text()
	r.Header.Set(traceHeader, id)
	f.pending.Store(id, exchange{rideTime: u.LastStep, ID: id, Visitor: u.ID, Persona: u.Persona, Action: action, Method: r.Method})
	return func() { f.pending.Delete(id) }
}

type measuredResponse struct {
	http.ResponseWriter
	status, bytes int
	fields        map[string]any
}

func (w *measuredResponse) PublicResponse(fields map[string]any) { w.fields = fields }

func (w *measuredResponse) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *measuredResponse) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	n, err := w.ResponseWriter.Write(data)
	w.bytes += n
	return n, err
}

// A plan visits many of the same departures. Cache only within this request.
func (f *targetFeed) traffic() transit.Traffic {
	db := f.db.Load()
	if db == nil {
		return func(time.Time) transit.Conditions { return transit.Conditions{} }
	}
	world, c, _ := db.DashboardState()
	cache := map[time.Time]transit.Conditions{}
	return func(at time.Time) transit.Conditions {
		if cond, ok := cache[at]; ok {
			return cond
		}
		now := world.At(at).In(c.Zone)
		var cond transit.Conditions
		for i := range c.Events {
			e := &c.Events[i]
			switch e.Name {
			case "maintenance":
				_, cond.Maintenance = e.ActiveAt(now, world.Seed)
			case "mass_demonstration":
				_, cond.Demonstration = e.ActiveAt(now, world.Seed)
			case "flash_flood":
				_, cond.Flood = e.ActiveAt(now, world.Seed)
			case "car_free_day":
				_, cond.CarFree = e.ActiveAt(now, world.Seed)
			}
		}
		cache[at] = cond
		return cond
	}
}

func (f *targetFeed) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = transit.WithTraffic(r, f.traffic())
		value, ok := f.pending.LoadAndDelete(r.Header.Get(traceHeader))
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		e := value.(exchange)
		e.At = time.Now()
		out := &measuredResponse{ResponseWriter: w}
		if !e.rideTime.IsZero() {
			r = transit.WithRideTime(r, e.rideTime)
		}
		next.ServeHTTP(out, r)
		e.MS = float64(time.Since(e.At).Microseconds()) / 1000
		e.Path = transit.PublicPath(r)
		e.Response = out.fields
		e.Status, e.Bytes = out.status, out.bytes
		f.mu.Lock()
		f.recent[f.total%len(f.recent)] = e
		f.total++
		f.mu.Unlock()
	})
}

func (f *targetFeed) batch(after int) ([]exchange, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var events []exchange
	for i := max(after, f.total-len(f.recent)); i < f.total; i++ {
		events = append(events, f.recent[i%len(f.recent)])
	}
	return events, f.total
}

func (f *targetFeed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	if r.Method == "HEAD" {
		return
	}
	rc := http.NewResponseController(w)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	cursor := 0
	for i := 0; ; i++ {
		events, total := f.batch(cursor)
		payload := map[string]any{"events": events, "total": total}
		if i%10 == 0 {
			payload["lines"] = f.traffic().Network()
		}
		data, err := json.Marshal(payload)
		if err != nil {
			return
		}
		rc.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err = fmt.Fprintf(w, "data: %s\n\n", data); err != nil || rc.Flush() != nil {
			return
		}
		cursor = total
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
	}
}
