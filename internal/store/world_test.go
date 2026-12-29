package store

import (
	"entropy/internal/config"
	"math"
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

func TestRecoveryUsesVirtualTime(t *testing.T) {
	c := &config.Config{Zone: time.UTC}
	for _, scale := range []float64{0, 1, 10} {
		w := World{Wall: time.Unix(100, 0), Virtual: time.Unix(1000, 0), Scale: scale}
		s := Step{}
		s.User.LastStep = w.Virtual
		s.User.Frustration = .8
		s.Event.Virtual = w.At(w.Wall.Add(30 * time.Second))
		s.Choose(c, time.Now())
		want := .8 * math.Exp2(-scale/10)
		if s.User.Frustration != want {
			t.Fatal(scale, s.User.Frustration, want)
		}
	}
}
