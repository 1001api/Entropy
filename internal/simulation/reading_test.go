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
	if thinkTime(-100, .5, 1, -1) != 250*time.Millisecond || thinkTime(100, .5, 1, 0) != time.Minute || thinkTime(0, .5, 1, 1e300) != 30*time.Minute+3*time.Second {
		t.Fatal("delay bounds")
	}
	if thinkTime(0, .5, 1, 1000) != 195*time.Second || thinkTime(0, 0, .5, 0) != 6750*time.Millisecond {
		t.Fatal("reading or attention adjustment")
	}
	r := rand.New(rand.NewSource(94))
	samples := make([]time.Duration, 10000)
	for i := range samples {
		samples[i] = thinkTime(r.NormFloat64(), .5, 1, 0)
	}
	slices.Sort(samples)
	median, p95 := samples[4999], samples[9499]
	if median < 2900*time.Millisecond || median > 3100*time.Millisecond || p95 < 9*time.Second || p95 > 10*time.Second {
		t.Fatal(median, p95)
	}
}
