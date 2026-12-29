package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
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
		if c.Size != size || c.Scale != scale || c.BaseURL != target {
			t.Fatalf("unexpected demo config %d %g %s", c.Size, c.Scale, c.BaseURL)
		}
	}
	check(localTransit, 5000, 1)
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
	for _, action := range []string{"reset", "stop", "speed", "select", "create", "skip"} {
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
