package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sim "entropy/internal/simulation"
	"entropy/internal/transit"
)

func TestDemo(t *testing.T) {
	t.Setenv("DEMO_POPULATION", "")
	t.Setenv("DEMO_TIME_SCALE", "")
	const template = "../../examples/transjakarta/entropy.yaml"
	path := filepath.Join(t.TempDir(), "demo.yaml")
	check := func(target string, size int, scale float64) {
		t.Helper()
		content, err := demoConfig(template, target)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := load(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Events) != 3 || *c.Events[2].Chance != 1 || len(c.Events[2].Duration) != 2 {
			t.Fatal("missing automatic demo events")
		}
		if c.Size != size || c.Scale != scale || c.BaseURL != target {
			t.Fatalf("unexpected demo config %d %g %s", c.Size, c.Scale, c.BaseURL)
		}
	}
	check(localTransit, 10_000, 1)
	t.Setenv("DEMO_POPULATION", "100")
	t.Setenv("DEMO_TIME_SCALE", "2")
	check("https://example.test", 100, 2)
	s := simulationHandler(t.Context(), options{demo: true, path: path, world: "demo"})
	if s.failure != nil {
		t.Fatal(s.failure)
	}
	defer s.db.Close()
	request := requests(t, s)
	var status struct {
		Demo    int
		Locked  bool
		Configs []string
	}
	if err := json.Unmarshal(request("GET", "/api/simulation", 200), &status); err != nil || status.Demo != 100 || !status.Locked || len(status.Configs) != 1 || status.Configs[0] != path {
		t.Fatalf("unexpected status %+v %v", status, err)
	}
	request("GET", "/api/config", 200)
	request("PUT", "/api/config", 405)
	request("POST", "/api/config/validate", 405)
	for _, action := range []string{"reset", "stop", "speed", "select", "create", "skip", "trigger-event", "end-event"} {
		request("POST", "/api/simulation/"+action, 405)
	}
	if _, err := demoConfig(template, "file:///tmp"); err == nil {
		t.Fatal("accepted invalid URL")
	}
	t.Setenv("DEMO_POPULATION", "0")
	if _, err := demoConfig(template, localTransit); err == nil {
		t.Fatal("accepted zero population")
	}
}

func TestTargetFeed(t *testing.T) {
	var feed targetFeed
	h := feed.wrap(transit.Handler(t.TempDir()))
	r := httptest.NewRequest("GET", "/stops/monas/arrivals?token=secret", nil)
	r.Header.Set("Authorization", "secret")
	done := feed.observe(r, &sim.User{ID: 17, Persona: "students"}, "transit.stop_arrivals")
	defer done()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	h.ServeHTTP(httptest.NewRecorder(), r)
	events, total := feed.batch(0)
	if total != 1 || len(events) != 1 {
		t.Fatal(events)
	}
	e := events[0]
	if e.ID != r.Header.Get(traceHeader) || e.Visitor != 17 || e.Path != "/stops/monas/arrivals" || e.Status != 200 || e.Response["wait_minutes"] == nil || e.Bytes != w.Body.Len() || e.MS <= 0 {
		t.Fatal(e)
	}
	data, _ := json.Marshal(events)
	if strings.Contains(string(data), "secret") {
		t.Fatal("private request data exposed")
	}
	if delta, _ := feed.batch(total); len(delta) != 0 {
		t.Fatal("duplicate event")
	}
	feed.total = len(feed.recent) + 1
	if rows, _ := feed.batch(0); len(rows) != len(feed.recent) || rows[len(rows)-1].ID != e.ID {
		t.Fatal("ring ordering")
	}
}
