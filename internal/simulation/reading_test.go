package simulation

import (
	"net/http"
	"os"
	"testing"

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
