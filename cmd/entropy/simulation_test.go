package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"entropy/internal/store"
)

func TestSimulationLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	writeConfig := func(size int) {
		t.Helper()
		data := []byte(fmt.Sprintf(`base_url: http://127.0.0.1:18080
database: {path: .entropy}
population: {size: %d}
simulation: {timezone: UTC, time_scale: 60}
features: {test: {actions: {idle: {method: GET, path: /, weight: 0}}}}
`, size))
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeConfig(1)
	s := simulationHandler(t.Context(), options{path: path, world: "lifecycle"})
	if s.failure != nil {
		t.Fatal(s.failure)
	}
	db := s.db
	defer db.Close()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stop()
	}()
	request := requests(t, s)
	state := func(want string) {
		t.Helper()
		body := request("GET", "/api/simulation", 200)
		var got struct{ State, World string }
		if err := json.Unmarshal(body, &got); err != nil || got.State != want || got.World != "lifecycle" {
			t.Fatalf("simulation state = %s, want %s", body, want)
		}
	}
	population := func(want int) {
		t.Helper()
		body := request("GET", "/api/overview", 200)
		var got struct{ Population int }
		if err := json.Unmarshal(body, &got); err != nil || got.Population != want {
			t.Fatalf("dashboard population = %d, want %d (decode error %v)", got.Population, want, err)
		}
	}
	command := func(name string, wantStatus int, wantState string) {
		t.Helper()
		request("POST", "/api/simulation/"+name, wantStatus)
		state(wantState)
	}

	state("stopped")
	if _, err := db.User(1); err == nil {
		t.Fatal("visitor created before Start")
	}
	population(1)
	command("pause", http.StatusConflict, "stopped")
	command("start", http.StatusOK, "running")
	command("select?path="+path, http.StatusConflict, "running")
	current := "?current=" + url.QueryEscape(path)
	command("speed"+current+"&scale=0", http.StatusConflict, "running")
	command("speed"+current+"&scale=10", http.StatusOK, "running")
	if db.World.Scale != 10 {
		t.Fatal("speed unchanged")
	}
	command("skip"+current, http.StatusOK, "running")
	writeConfig(2)
	command("pause", http.StatusOK, "paused")
	command("select?path="+path, http.StatusConflict, "paused")
	command("resume", http.StatusOK, "running")
	population(1) // Resume keeps the configuration already loaded by start.
	command("stop", http.StatusOK, "stopped")
	command("start", http.StatusOK, "running")
	population(2) // Start reloads the edited configuration.
	seed := db.World.Seed
	writeConfig(3)
	command("restart", http.StatusOK, "running")
	population(3) // Restart also reloads valid configuration.
	if err := os.WriteFile(path, []byte("population: [invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	command("restart", http.StatusConflict, "running")
	reset := "reset?current=" + url.QueryEscape(path) + "&confirm=true"
	command(reset, http.StatusConflict, "running")
	writeConfig(1)
	command("reset?current="+url.QueryEscape(path), http.StatusConflict, "running")
	command("reset?confirm=true", http.StatusConflict, "running")
	command("reset?current=other&confirm=true", http.StatusConflict, "running")
	if db.World.Seed != seed {
		t.Fatal("restart or rejected reset regenerated visitors")
	}
	checkReset := func() {
		t.Helper()
		command(reset, http.StatusOK, "paused")
		if s.worker != nil || db.World.Scale != 0 || s.runs[len(s.runs)-1].State != "paused" {
			t.Fatal("reset must freeze the new world without launching workers")
		}
		population(1)
		request("GET", "/api/users/3", http.StatusNotFound)
		if db.World.Seed == seed || !db.World.Virtual.Equal(db.World.Wall) {
			t.Fatal("reset did not create a fresh world")
		}
		seed = db.World.Seed
	}
	checkReset()
	checkReset()
	command("stop", http.StatusOK, "stopped")
	checkReset()
	command("resume", http.StatusOK, "running")
	command("stop", http.StatusOK, "stopped")
	population(1) // Stopping the worker leaves dashboard HTTP available.
	var runs []runHistory
	if err := json.Unmarshal(request("GET", "/api/runs", 200), &runs); err != nil {
		t.Fatal(err)
	}
	if len(runs) != 6 || runs[0].EndedAt == nil || runs[0].Events[0].Label != "Started" || len(runs[0].Events) != 6 ||
		runs[0].Events[1].Label != "Speed 10×" || runs[0].Events[2].Label != "Skipped to next decision" ||
		runs[0].Events[3].Label != "Paused" || runs[0].Events[4].Label != "Resumed" || runs[1].Events[1].Label != "Restarted" {
		t.Fatalf("run history missing lifecycle transitions: %#v", runs)
	}
}

func requests(t *testing.T, s *simulation) func(string, string, int) []byte {
	return func(method, endpoint string, status int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(method, endpoint, nil))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, endpoint, w.Code, status, w.Body)
		}
		return w.Body.Bytes()
	}
}

func TestDashboardSelection(t *testing.T) {
	t.Chdir(t.TempDir())
	o := options{path: "entropy.yaml", world: "default"}
	s := simulationHandler(t.Context(), o)
	defer func() {
		if s.db != nil {
			s.db.Close()
		}
	}()
	request := requests(t, s)
	request("GET", "/", 200)
	request("GET", "/api/overview", 409)
	request("POST", "/api/simulation/start", 409)
	request("POST", "/api/simulation/create", 200)
	request("POST", "/api/simulation/create", 409)
	if err := os.MkdirAll("examples/demo", 0700); err != nil {
		t.Fatal(err)
	}
	const next = "examples/demo/entropy.yaml"
	const selectNext = "/api/simulation/select?path=" + next
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(next, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("invalid: [")
	request("POST", selectNext, 409)
	request("POST", "/api/simulation/select?path=../entropy.yaml", 409)
	if s.path != "entropy.yaml" {
		t.Fatal("failed selection replaced the current world")
	}
	write(strings.Replace(starter, "size: 1", "size: 7", 1))
	server := httptest.NewServer(s)
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second
	stream, err := client.Get(server.URL + "/api/events/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	request("POST", selectNext, 200)
	if _, err := io.ReadAll(stream.Body); err != nil {
		t.Fatal(err)
	}
	request("PUT", "/api/config?current=entropy.yaml", 409)
	request("POST", "/api/simulation/start?current=entropy.yaml", 409)
	if s.path != next || s.db.Population != 7 || !strings.Contains(string(request("GET", "/api/config", 200)), "size: 7") {
		t.Fatal("wrong configuration after switch")
	}
	db, err := store.OpenLocal(".entropy", o.world, false, false)
	if err != nil {
		t.Fatal("old world still locked", err)
	}
	db.Close()
	request("POST", "/api/simulation/select?path=entropy.yaml", 200)
	if s.db.Population != 1 {
		t.Fatal("did not restore original population")
	}
}

func TestInvalidDefault(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("entropy.yaml", []byte("invalid: ["), 0600); err != nil {
		t.Fatal(err)
	}
	s := simulationHandler(t.Context(), options{path: "entropy.yaml", world: "default"})
	request := requests(t, s)
	request("GET", "/", 200)
	if s.failure == nil || s.db != nil {
		t.Fatal("expected validation error without a world")
	}
	request("POST", "/api/simulation/create", 409)
}

func TestManualWorldEvent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	if err := os.WriteFile(path, []byte(`base_url: http://localhost
database: {path: .entropy}
population: {size: 10}
simulation:
  timezone: Asia/Jakarta
  events:
    - {name: alert, between: ["07:00","08:00"], chance: 0, return_spread: 5m, ramp_up: 2m, decay: 3m}
features: {test: {actions: {idle: {method: GET, path: /, weight: 0}}}}
`), 0600); err != nil {
		t.Fatal(err)
	}
	s := simulationHandler(t.Context(), options{path: path, world: "event"})
	if s.failure != nil {
		t.Fatal(s.failure)
	}
	defer s.db.Close()
	defer func() { s.mu.Lock(); defer s.mu.Unlock(); s.stop() }()
	request := requests(t, s)
	post := func(action string, status int) { request("POST", "/api/simulation/"+action, status) }
	query := "?current=" + url.QueryEscape(path) + "&name=alert"
	trigger := "trigger-event" + query
	post(trigger, 409)
	post("start", 200)
	post("trigger-event?name=alert", 409)
	post("trigger-event?current=wrong&name=alert", 409)
	post("trigger-event"+query+"2", 409)
	post(trigger+"&duration=1m", 409)
	post(trigger+"&duration=30m", 200)
	post(trigger, 409)
	var data struct {
		World struct {
			Events []struct {
				Start, End time.Time
				Manual     bool
				PausedAt   time.Time `json:"paused_at"`
			}
		}
	}
	snapshot := func() {
		data.World.Events = nil
		if err := json.Unmarshal(request("GET", "/api/overview", 200), &data); err != nil {
			t.Fatal(err)
		}
	}
	snapshot()
	if len(data.World.Events) != 1 || !data.World.Events[0].Manual {
		t.Fatal(data)
	}
	first := data.World.Events[0]
	if first.End.Sub(first.Start) != 30*time.Minute {
		t.Fatal(first)
	}
	target := query + "&start=" + url.QueryEscape(first.Start.Format(time.RFC3339Nano))
	end := "end-event" + target
	post("pause", 200)
	post(end, 409)
	post("resume", 200)
	post("speed"+query+"&scale=10", 200)
	post("restart", 200)
	snapshot()
	if len(data.World.Events) != 1 || !data.World.Events[0].Start.Equal(first.Start) {
		t.Fatal("lost manual occurrence", data)
	}
	post("resume-event"+target, 409)
	post("pause-event"+target, 200)
	post("pause-event"+target, 409)
	post(trigger, 409)
	post("restart", 200)
	snapshot()
	if len(data.World.Events) != 1 || data.World.Events[0].PausedAt.IsZero() {
		t.Fatal(data)
	}
	post("resume-event"+target, 200)
	snapshot()
	if len(data.World.Events) != 1 || !data.World.Events[0].PausedAt.IsZero() {
		t.Fatal(data)
	}
	end = "end-event" + query + "&start=" + url.QueryEscape(data.World.Events[0].Start.Format(time.RFC3339Nano))
	post("end-event"+query+"&start=stale", 409)
	post(end, 200)
	post(end, 409)
	snapshot()
	if len(data.World.Events) != 0 {
		t.Fatal(data)
	}
	post(trigger, 200)
	post(end, 409)
	post("reset"+query+"&confirm=true", 200)
	snapshot()
	if len(data.World.Events) != 0 {
		t.Fatal("reset retained event")
	}
}
