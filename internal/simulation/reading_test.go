package simulation

import (
	"math/rand"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"entropy/internal/config"
)

func TestReading(t *testing.T) {
	const dir = "../../examples/reading/"
	c, err := config.Load(dir + "entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: http.NewFileTransportFS(os.DirFS(dir + "public"))}
	var words float64
	for _, name := range []string{"articles.discover", "articles.read", "articles.read"} {
		if c.Actions[name].MissingInput(u.Vars) != "" {
			t.Fatal(name)
		}
		result, err := Step(t.Context(), c, &u, name, client)
		if err != nil || !result.Success {
			t.Fatal(name, result, err)
		}
		if name == "articles.read" && result.Delay < time.Duration(result.Metrics["words"]*192)*time.Millisecond {
			t.Fatal("missing reading time", result)
		}
		words += result.Metrics["words"]
	}
	if words != 730 || c.Actions["articles.read"].MissingInput(u.Vars) == "" {
		t.Fatal("expected both articles exactly once")
	}
	u.Leave()
	if n, err := config.Resolve("$memory.recent.count", u.Vars); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}

func TestThinkTime(t *testing.T) {
	b := (&config.Config{}).Model()
	if thinkTime(-100, .5, 1, b, nil) != 250*time.Millisecond || thinkTime(100, .5, 1, b, nil) != time.Minute {
		t.Fatal("delay bounds")
	}
	if thinkTime(0, 0, .5, b, nil) != 6750*time.Millisecond {
		t.Fatal("attention adjustment")
	}
	r := rand.New(rand.NewSource(94))
	samples := make([]time.Duration, 10000)
	for i := range samples {
		samples[i] = thinkTime(r.NormFloat64(), .5, 1, b, nil)
	}
	slices.Sort(samples)
	median, p95 := samples[4999], samples[9499]
	if median < 2900*time.Millisecond || median > 3100*time.Millisecond || p95 < 9*time.Second || p95 > 10*time.Second {
		t.Fatal(median, p95)
	}
}

func TestResponseTimingIsExplicit(t *testing.T) {
	c, err := config.Load("../../examples/reading/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c.Behavior.ThinkMedian = 4 * time.Second
	c.Behavior.ThinkSpread = 0
	c.Behavior.LearningRate = .7
	a := c.Actions["articles.read"]
	a.Path = "/"
	a.Outcomes = map[string]config.Outcome{"success": {Metrics: map[string]map[string]any{"words": {"add": "$.words"}}}}
	a.ThinkTime = nil
	run := func(body string, want time.Duration) {
		t.Helper()
		c.Actions["articles.read"] = a
		u, _ := NewUser(c, 1, 94)
		u.Vars["traits"].(map[string]any)["impulsiveness"] = .5
		client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(200, body), nil })}
		result, err := Step(t.Context(), c, &u, "articles.read", client)
		if err != nil || !result.Success || result.Delay != want || result.Metrics["words"] != 1000 || u.Rewards[a.Category] != .7 {
			t.Fatal(result, err)
		}
	}
	run(`{"words":1000}`, 4*time.Second)
	a.Category = "general"
	a.ThinkTime = &config.ThinkTime{Median: new(2 * time.Second), From: "$.data.seconds", Multiplier: .5, Cap: time.Minute}
	run(`{"words":1000,"data":{"seconds":10}}`, 7*time.Second)
	run(`{"words":1000,"data":{"seconds":1e300}}`, 62*time.Second)
	for _, body := range []string{`{"words":1000}`, `{"words":1000,"data":{"seconds":"x"}}`, `{"words":1000,"data":{"seconds":-2}}`} {
		run(body, 2*time.Second)
	}
}
