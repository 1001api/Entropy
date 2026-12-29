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

func TestDepartureIndependentOfMenu(t *testing.T) {
	one, four := visitMenu(t, 1), visitMenu(t, 4)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	u, err := NewUser(one, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	u.Active = true
	u.Frustration = .5
	weights := func(c *config.Config) map[string]float64 { return u.Explain(c, now)["weights"].(map[string]float64) }
	leave := weights(one)["leave"]
	if w := weights(four); w["leave"] != leave || math.Abs(4*w["menu.a"]+leave-1) > 1e-12 {
		t.Fatal(w, leave)
	}
	other := u
	exits := 0
	for range 2000 {
		a, b := Choose(one, &u, now), Choose(four, &other, now)
		if (a == "leave") != (b == "leave") {
			t.Fatal(a, b)
		}
		if a == "leave" {
			exits++
		}
	}
	if math.Abs(float64(exits)/2000-leave) > .04 {
		t.Fatal(exits, leave)
	}
	clear(one.Actions)
	if weights(one)["leave"] != 1 {
		t.Fatal("empty menu")
	}
}

func TestConditionalShares(t *testing.T) {
	c := visitMenu(t, 4)
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	u.Active = true
	u.Blocked["menu.c"] = true
	a := c.Actions["menu.a"]
	a.Modifiers = []config.Modifier{{When: map[string]any{"user.id": map[string]any{"gte": 1}}, Multiply: 0}}
	c.Actions["menu.d"] = a
	traits := u.Vars["traits"].(map[string]any)
	traits["engagement"], traits["curiosity"] = .5, 0.0
	for _, scale := range []float64{1, 5e307} {
		for name, w := range map[string]float64{"menu.a": 1, "menu.b": 3} {
			a := c.Actions[name]
			a.Weight = w * scale
			c.Actions[name] = a
		}
		for goal, want := range map[string]float64{"": .25, "menu.a": .5, "menu.d": .25} {
			u.Goal = goal
			info := u.Explain(c, now)
			w := info["weights"].(map[string]float64)
			if len(w) != 3 || len(info["unavailable"].(map[string]string)) != 2 || !(math.Abs(w["menu.a"]/(1-w["leave"])-want) < 1e-12) {
				t.Fatal(goal, info)
			}
		}
	}
	u.Goal = ""
	// A shared positive reward must also cancel when raw scores are near MaxFloat64.
	u.learn("consumption", true, .3)
	var chosen, stayed int
	for range 3000 {
		switch name := Choose(c, &u, now); name {
		case "menu.a":
			chosen++
			stayed++
		case "menu.b":
			stayed++
		case "leave":
		default:
			t.Fatal(name)
		}
	}
	if stayed == 0 || math.Abs(float64(chosen)/float64(stayed)-.25) > .03 {
		t.Fatal(chosen, stayed)
	}
}

func TestCategoryUtility(t *testing.T) {
	c := visitMenu(t, 4)
	a := c.Actions["menu.c"]
	a.Category = "general"
	c.Actions["menu.c"] = a
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	u.Active = true
	u.Goal = "menu.a"
	u.Blocked["menu.d"] = true
	u.learn("consumption", false, .3)
	info := u.Explain(c, now)
	w := info["weights"].(map[string]float64)
	if math.Abs(w["menu.a"]/w["menu.b"]-3) > 1e-12 || math.Abs(w["menu.b"]/w["menu.c"]-math.Exp(-.3)) > 1e-12 || w["menu.d"] != 0 || info["rewards"].(map[string]float64)["consumption"] != -.3 {
		t.Fatal(info)
	}
	var chosen int
	for range 3000 {
		if Choose(c, &u, now) == "menu.a" {
			chosen++
		}
	}
	if math.Abs(float64(chosen)/3000-w["menu.a"]) > .03 {
		t.Fatal(chosen, w)
	}
	for _, success := range []bool{false, true} {
		for range 100 {
			u.learn("consumption", success, .3)
		}
		q := u.Rewards["consumption"]
		if math.Abs(q) > 1 || math.Abs(q) < .999 || (q > 0) != success {
			t.Fatal(q)
		}
	}
}
