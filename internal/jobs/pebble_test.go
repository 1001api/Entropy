package jobs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
	"entropy/internal/testshop"
	"github.com/cockroachdb/pebble/v2"
)

func BenchmarkPebbleShop100K(b *testing.B) {
	d := testshop.Duration(b)
	c, err := config.Load(testshop.Population100K(b, "10"))
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		start := time.Now()
		db, err := store.OpenLocal(b.TempDir(), "bench", true, false)
		if err != nil {
			b.Fatal(err)
		}
		ctx, stop := context.WithDeadline(b.Context(), start.Add(d))
		worker, err := StartLocal(ctx, db, c, store.World{Seed: 94, Wall: start, Virtual: time.Date(2026, 3, 1, 12, 0, 0, 0, c.Zone)})
		if err != nil {
			stop()
			b.Fatal(err)
		}
		startup := time.Since(start)
		<-worker.Done
		stop()
		if worker.Err != nil {
			b.Fatal(worker.Err)
		}
		elapsed := time.Since(start)
		b.StopTimer()
		it, err := db.DB.NewIter(&pebble.IterOptions{LowerBound: []byte("e/"), UpperBound: []byte("e0")})
		if err != nil {
			b.Fatal(err)
		}
		var stats shopStats
		for ok := it.First(); ok; ok = it.Next() {
			var e metrics.Event
			if err := json.Unmarshal(it.Value(), &e); err != nil {
				b.Fatal(err)
			}
			stats.add(e, start)
		}
		if err := it.Close(); err != nil {
			b.Fatal(err)
		}
		var steps int64
		for id := int64(1); id <= int64(c.Size); id++ {
			u, err := db.User(id)
			if err != nil {
				b.Fatal(err)
			}
			steps += u.Generation - 1
			pending, err := db.Pending(id)
			if err != nil || pending != nil {
				b.Fatalf("visitor %d has unresolved intent or read error: %v", id, err)
			}
		}
		if int64(stats.steps) != steps {
			b.Fatalf("%d events for %d committed steps", stats.steps, steps)
		}
		if err := db.Close(); err != nil {
			b.Fatal(err)
		}
		reportShop(b, []shopStats{stats}, elapsed)
		b.ReportMetric(startup.Seconds(), "startup-s")
		b.StartTimer()
	}
}

func TestLocalReplay(t *testing.T) {
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	keys := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys <- r.Header.Get("Idempotency-Key")
		stop()
		w.Write([]byte("{}"))
	}))
	defer server.Close()
	c := &config.Config{Size: 1, Scale: 10, Zone: time.UTC, BaseURL: server.URL, Actions: map[string]config.Action{"shop.buy": {Method: "POST", Path: "/buy", Idempotent: true, Weight: 1000000}}}
	db, err := store.OpenLocal(t.TempDir(), "shop", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := store.World{Wall: time.Now(), Seed: 94, Virtual: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)}
	var u *store.LocalUser
	_, err = db.Prepare(ctx, c, start, func(user *store.LocalUser, _ *store.Intent) { u = user })
	if err != nil {
		t.Fatal(err)
	}
	u.User.Active = true
	u.User.LastStep = start.Virtual
	u.Generation++
	u.Due = start.Wall
	if err := db.Save(store.LocalResult{User: u, Event: metrics.Event{Action: "wake", Generation: 1, UserID: 1, Wall: start.Wall, Virtual: start.Virtual}}); err != nil {
		t.Fatal(err)
	}
	s := store.Step{User: u.User, Event: metrics.Event{Action: "shop.buy", UserID: 1, Generation: 2}}
	if err := db.BeginWrite(c, &s); err != nil {
		t.Fatal(err)
	}
	worker, err := StartLocal(ctx, db, c, store.World{})
	if err != nil {
		t.Fatal(err)
	}
	<-worker.Done
	if worker.Err != nil {
		t.Fatal(worker.Err)
	}
	select {
	case key := <-keys:
		if key == "" || key != s.User.IdempotencyKey {
			t.Fatal("wrong replay key")
		}
	default:
		t.Fatal("missing replay")
	}
	if i, err := db.Pending(1); err != nil || i != nil {
		t.Fatal("intent not cleared", err)
	}
}

func TestLocalBatchDrain(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "burst", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	// All first arrivals are due. Keep return visits outside the assertion window.
	c := &config.Config{Size: 600, Scale: 10, Zone: time.UTC, Personas: []config.Persona{{Name: "burst", Share: 1, ReturnInterval: time.Hour}}}
	w, err := StartLocal(ctx, db, c, store.World{Wall: time.Now().Add(-6 * time.Minute), Seed: 94, Virtual: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		stop()
		<-w.Done
		if w.Err != nil {
			t.Error(w.Err)
		}
	}()
	for id := int64(1); id <= int64(c.Size); id++ {
		for {
			u, err := db.User(id)
			if err != nil {
				t.Fatal(err)
			}
			if u.Generation >= 3 {
				if u.Generation != 3 || u.Session != 0 || u.User.Active {
					t.Fatalf("bad checkpoint for %d generation=%d session=%d active=%v", id, u.Generation, u.Session, u.User.Active)
				}
				break
			}
			select {
			case <-ctx.Done():
				t.Fatal("missing committed leave", id)
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
}
