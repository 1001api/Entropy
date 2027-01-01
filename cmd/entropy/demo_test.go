package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sim "entropy/internal/simulation"
	"entropy/internal/store"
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
		events := map[string]bool{}
		for _, e := range c.Events {
			events[e.Name] = *e.Chance > 0
		}
		for _, name := range []string{"overnight_connections", "maintenance", "morning_rain", "service_alert", "gbk_concert_arrivals", "gbk_concert_exit", "jis_match", "ancol_outing", "jakarta_anniversary", "car_free_day", "flash_flood", "ramadan_commute", "new_year_eve", "payday", "mass_demonstration"} {
			if !events[name] {
				t.Errorf("missing automatic demo event %s", name)
			}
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
	for _, action := range []string{"reset", "stop", "speed", "select", "create", "skip", "pause", "resume", "restart", "start"} {
		request("POST", "/api/simulation/"+action, 405)
	}
	for _, action := range []string{"trigger-event", "pause-event", "resume-event", "end-event"} {
		request("POST", "/api/simulation/"+action, 409)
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

func TestDemoAnniversaryFare(t *testing.T) {
	var feed targetFeed
	h := feed.wrap(transit.Handler(t.TempDir()))
	rider := sim.User{ID: 1}
	rider.LastStep = time.Date(2027, 6, 21, 17, 0, 0, 0, time.UTC)
	for _, path := range []string{"/service", "/plan?from=blok-m&to=senayan"} {
		r := httptest.NewRequest("GET", path, nil)
		done := feed.observe(r, &rider, "test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		done()
		var reply struct {
			Fare int `json:"fare_idr"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Fare != 1 {
			t.Fatal(path, w.Body.String())
		}
	}
}

func TestDemoTraffic(t *testing.T) {
	c, err := load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	w := store.World{Wall: time.Now(), Virtual: time.Date(2027, 1, 2, 3, 0, 0, 0, c.Zone), Scale: 2, Seed: 94}
	for i := range c.Events {
		switch c.Events[i].Name {
		case "mass_demonstration", "car_free_day", "flash_flood":
			c.Events[i].Trigger(w.Virtual, time.Hour)
		}
	}
	var feed targetFeed
	feed.db.Store(&store.Local{World: w, Config: c})
	traffic := feed.traffic()
	if got := traffic(w.Wall); !got.Demonstration || !got.CarFree || !got.Flood {
		t.Fatal(got)
	}
	if got := traffic(w.Wall.Add(30 * time.Minute)); got != (transit.Conditions{}) {
		t.Fatal(got)
	}
}

func TestDemoMaintenance(t *testing.T) {
	c, err := load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var feed targetFeed
	h := feed.wrap(transit.Handler(t.TempDir()))
	for _, tc := range []struct {
		minute       int
		method, path string
		status       int
	}{
		{0, "GET", "/routes", 303},
		{10, "POST", "/login", 303},
		{10, "GET", "/maintenance", 200},
		{10, "GET", "/health", 200},
		{15, "GET", "/routes", 200},
	} {
		world := store.World{Wall: time.Now(), Virtual: time.Date(2027, 1, 2, 2, tc.minute, 0, 0, c.Zone), Scale: 1}
		feed.db.Store(&store.Local{World: world, Config: c})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || tc.status == 303 && w.Header().Get("Location") != "/maintenance" {
			t.Fatalf("%+v got %d %v", tc, w.Code, w.Header())
		}
		if tc.path == "/maintenance" && (!strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(w.Body.String(), "Under maintenance")) {
			t.Fatal(w.Header(), w.Body.String())
		}
	}
}

func TestDemoFollowsMaintenance(t *testing.T) {
	c, err := load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var feed targetFeed
	world := store.World{Wall: time.Now(), Virtual: time.Date(2027, 1, 2, 2, 5, 0, 0, c.Zone), Scale: 1}
	feed.db.Store(&store.Local{World: world, Config: c})
	server := httptest.NewServer(feed.wrap(transit.Handler(t.TempDir())))
	defer server.Close()
	c.BaseURL = server.URL
	u, err := sim.NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), sim.RequestObserverKey{}, sim.RequestObserver(feed.observe))
	result, err := sim.Step(ctx, c, &u, "register", server.Client())
	if err != nil || result.Success || result.Status != 303 || u.Blocked["register"] {
		t.Fatal(result, err)
	}
	rows, total := feed.batch(0)
	if total != 2 || rows[0].Method != "POST" || rows[0].Path != "/register" || rows[0].Status != 303 ||
		rows[1].Method != "GET" || rows[1].Path != "/maintenance" || rows[1].Status != 200 || rows[1].Bytes == 0 ||
		rows[1].Visitor != u.ID || rows[1].Action != "register" || rows[0].ID == rows[1].ID {
		t.Fatal(rows)
	}
}
