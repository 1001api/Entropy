package simulation

import (
	"entropy/internal/config"
	"math"
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	if got := Delay(30*time.Second, 60); got != 500*time.Millisecond {
		t.Fatal(got)
	}
}

func TestChoose(t *testing.T) {
	c := &config.Config{Zone: time.UTC, Actions: map[string]config.Action{}}
	u, _ := NewUser(c, 1, 14)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if Choose(c, &u, now) != "wake" {
		t.Fatal("wake")
	}
	u.Active = true
	if Choose(c, &u, now) != "leave" {
		t.Fatal("no candidates")
	}
	a := config.Action{Weight: 1, Path: "/x/${session.id}"}
	if eligible(a, &u, "x", now, u.Vars) {
		t.Fatal("missing")
	}
	a.Path = "/x"
	for _, cat := range []string{"consumption", "discovery", "social", "transaction", "management", "creation", "destructive", "general"} {
		a.Category = cat
		if Score(a, &u, "x", now, u.Vars) <= 0 {
			t.Error(cat)
		}
	}
	a.Modifiers = []config.Modifier{{When: map[string]any{"user.id": map[string]any{"gte": 1}}, Multiply: 0}}
	if Score(a, &u, "x", now, u.Vars) != 0 {
		t.Fatal("modifier")
	}
	a.Modifiers = nil
	u.History["x"] = now
	u.Last = "x"
	repeat := false
	a.Repeatable = &repeat
	if eligible(a, &u, "x", now, u.Vars) {
		t.Fatal("repeat disabled")
	}
	repeat = true
	a.Affinity = map[string]float64{"patience": 2}
	if math.Abs(Score(a, &u, "x", now, u.Vars)-2*u.trait("patience")) > 1e-12 {
		t.Fatal("affinity")
	}
	a.Once = "day"
	if eligible(a, &u, "x", now, u.Vars) || !eligible(a, &u, "x", now.AddDate(0, 0, 1), u.Vars) {
		t.Fatal("daily")
	}
	a.Once = "lifetime"
	if eligible(a, &u, "x", now.AddDate(0, 0, 1), u.Vars) {
		t.Fatal("lifetime")
	}
	a.Once = ""
	a.Cooldown = time.Minute
	if eligible(a, &u, "x", now, u.Vars) || !eligible(a, &u, "x", now.Add(time.Minute), u.Vars) {
		t.Fatal("cooldown")
	}
	if Choose(c, &u, now.Add(11*time.Hour)) != "leave" {
		t.Fatal("bedtime")
	}
}

func TestRandomFieldEligibility(t *testing.T) {
	u, _ := NewUser(&config.Config{}, 1, 42)
	u.Vars["session"] = map[string]any{"random_id": 7, "random": "field", "items": []any{3}}
	for _, ref := range []string{"$session.random_id", "$session.random", "$session.items.random"} {
		if !eligible(config.Action{Weight: 1, Body: ref}, &u, "read", time.Now(), u.Vars) {
			t.Error(ref)
		}
	}
}
