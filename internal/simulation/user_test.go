package simulation

import (
	"entropy/internal/config"
	"reflect"
	"testing"
	"time"
)

func TestNewUser(t *testing.T) {
	c := &config.Config{Size: 10, Locale: "id_ID", Personas: []config.Persona{{Name: "early", Share: .1, Traits: map[string]float64{"engagement": 1}}}}
	a, err := NewUser(c, 1, 91)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewUser(c, 1, 91)
	if err != nil || !reflect.DeepEqual(a.Vars["traits"], b.Vars["traits"]) {
		t.Fatal("traits not reproducible")
	}
	d, _ := NewUser(c, 2, 91)
	if a.Persona != "early" || a.trait("engagement") != 1 || d.Persona != "" {
		t.Fatal("share")
	}
	traits := a.Vars["traits"].(map[string]any)
	if len(traits) != 6 {
		t.Fatal("traits")
	}
	for k := range traits {
		if a.trait(k) < 0 || a.trait(k) > 1 {
			t.Fatal(k)
		}
	}
	a.Vars["memory"].(map[string]any)["x"] = true
	if len(b.Vars["memory"].(map[string]any)) != 0 {
		t.Fatal("shared memory")
	}
	x, y := a.Vars["user"].(map[string]any), d.Vars["user"].(map[string]any)
	if x["email"] == y["email"] || x["password"] == y["password"] || x["city"] == nil {
		t.Fatal("identity")
	}
}

func TestGenerators(t *testing.T) {
	c := &config.Config{Zone: time.UTC, Data: map[string][]map[string]any{"items": {{"name": "foo"}}}}
	u, _ := NewUser(c, 1, 3)
	u.LastStep = time.Now()
	vars := u.inputs(c)
	t.Setenv("ENTROPY_TEST_VAL", "ok")
	for _, s := range []string{"$dataset.items.random.name", "$time.now", "$uuid()", "$fake.email", "$random.int(2, 2)", "$env.ENTROPY_TEST_VAL"} {
		if v, e := config.Resolve(s, vars); e != nil || v == nil {
			t.Error(s, e)
		}
	}
	if _, e := config.Resolve("$dataset.empty.random", vars); e == nil {
		t.Fatal("empty selection")
	}
}
