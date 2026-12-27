package jobs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/dashboard"
	"entropy/internal/store"
)

func TestReportPage(t *testing.T) {
	c, err := config.Load("../../examples/report/entropy.yaml")
	if err != nil || len(c.Warnings) > 0 {
		t.Fatal(err, c)
	}
	// Hold all three responses until every panel has requested its data.
	var mu sync.Mutex
	seen := map[string]bool{}
	ready := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = true
		if len(seen) == 3 {
			close(ready)
		}
		mu.Unlock()
		select {
		case <-ready:
		case <-r.Context().Done():
			return
		}
		if r.URL.Path == "/reports/42/chart" {
			w.WriteHeader(503)
		}
		w.Write([]byte(`{"title":"Weekly"}`))
	}))
	defer server.Close()
	c.BaseURL = server.URL
	db, err := store.OpenLocal(t.TempDir(), "page", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var visitor localVisitor
	world, err := db.Prepare(t.Context(), c, store.World{Wall: time.Now(), Virtual: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC), Seed: 94}, func(u *store.LocalUser, i *store.Intent) { visitor = localVisitor{u, i} })
	if err != nil {
		t.Fatal(err)
	}
	u := &visitor.user.User
	u.Active = true
	u.Vars["session"].(map[string]any)["report_id"] = 42
	engine := Engine{Config: c, World: world, HTTP: server.Client()}
	engine.HTTP.Timeout = 2 * time.Second
	result, err := engine.localStep(t.Context(), db, &visitor, event{userID: 1, generation: 1, due: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Save(result); err != nil {
		t.Fatal(err)
	}
	e := result.Event
	if e.Action != "reports.view" || len(e.Requests) != 3 || e.Requests[0].Status != 200 || e.Requests[1].Status != 503 || e.Requests[2].Status != 200 || e.Outcome != "application_error" || u.Fatigue != .03 || u.Vars["memory"].(map[string]any)["title"] != "Weekly" {
		t.Fatal(e)
	}
	h := dashboard.LocalHandler(db, "")
	for path, want := range map[string]string{"overview": `"requests":3`, "actions": `"executions":1`, "users/1/events": `"requests":[`, "errors": `"status":503`, "endpoints": "/comments"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), "/42/") {
			t.Error(path, w.Body.String())
		}
	}
}
