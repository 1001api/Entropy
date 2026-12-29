package jobs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/dashboard"
	"entropy/internal/store"
)

func TestSequenceResume(t *testing.T) {
	c, err := config.Load("../../examples/sequence/entropy.yaml")
	if err != nil || len(c.Warnings) > 0 {
		t.Fatal(err, c)
	}
	// Use a stable request so an interrupted sample can reuse its key.
	c.Actions["reports.publish"].Steps[1] = config.Action{Method: "POST", Path: "/reports/${session.report}/samples", Repeat: c.Actions["reports.publish"].Steps[1].Repeat, Idempotent: true}
	var paths, keys []string
	var interrupted string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.WriteHeader(201)
		w.Write([]byte(`{"id":42}`))
	}))
	defer server.Close()
	c.BaseURL = server.URL
	db, err := store.OpenLocal(t.TempDir(), "reports", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v localVisitor
	engine := Engine{Config: c, HTTP: server.Client()}
	prepare := func() {
		engine.World, err = db.Prepare(t.Context(), c, store.World{Seed: 94, Wall: time.Now(), Virtual: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}, func(u *store.LocalUser, i *store.Intent) { v = localVisitor{u, i} })
		if err != nil {
			t.Fatal(err)
		}
	}
	prepare()
	for i, step := range []int{0, 1, 2, 2, 2, 3, 0} {
		if i == 3 {
			s := store.Step{User: v.user.User}
			s.Event.UserID, s.Event.Generation, s.Event.Virtual = 1, v.user.Generation, engine.World.At(time.Now())
			s.Choose(c, time.Now())
			if err := db.BeginWrite(c, &s); err != nil {
				t.Fatal(err)
			}
			interrupted = s.User.IdempotencyKey
			prepare()
		}
		result, err := engine.localStep(t.Context(), db, &v, event{userID: 1, generation: v.user.Generation, due: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		e := result.Event
		if e.Step != step || step == 2 && e.Iteration != i-1 || e.More != (i >= 1 && i < 5) || i == 6 && e.Action != "leave" {
			t.Fatal(i, e)
		}
		if step == 3 && v.user.User.Fatigue != 0.03 {
			t.Fatal("fatigue on completion", v.user.User.Fatigue)
		}
		if err = db.Save(result); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(paths, []string{"/reports", "/reports/42/samples", "/reports/42/samples", "/reports/42/samples", "/reports/42/publish"}) {
		t.Fatal(paths)
	}
	if interrupted == "" || keys[2] != interrupted || keys[1] == keys[2] || keys[2] == keys[3] {
		t.Fatal("unexpected repeated write keys")
	}
	h := dashboard.LocalHandler(db, "")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/actions", nil))
	var rows []struct {
		Executions int
		Counters   map[string]float64
	}
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != 1 || rows[0].Executions != 1 || rows[0].Counters["published"] != 1 {
		t.Fatal(w.Body.String())
	}
}
