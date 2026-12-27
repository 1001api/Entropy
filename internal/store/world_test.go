package store

import (
	"entropy/internal/config"
	"testing"
	"time"
)

func TestAnchors(t *testing.T) {
	w := World{Wall: time.Unix(100, 0), Virtual: time.Unix(1000, 0), Scale: 10}
	if got := w.At(w.Wall.Add(time.Hour)); !got.Equal(w.Virtual.Add(10 * time.Hour)) {
		t.Fatal(got)
	}
}

func TestReplaySafety(t *testing.T) {
	a := config.Action{Method: "POST", Path: "/buy", Idempotent: true, Body: "$session.item"}
	c := &config.Config{BaseURL: "http://localhost", Actions: map[string]config.Action{"buy": a}}
	hash := fingerprint(c, "buy", 0)
	if hash == "" {
		t.Fatal("stable request")
	}
	c.BaseURL = "http://localhost:1234"
	if fingerprint(c, "buy", 0) == hash {
		t.Fatal("changed origin")
	}
	for _, body := range []string{"$uuid()", "$env.SECRET", "$session.items.random", "$time.now"} {
		a.Body = body
		c.Actions["buy"] = a
		if fingerprint(c, "buy", 0) != "" {
			t.Fatal("unsafe replay", body)
		}
	}
}
