package simulation

import (
	"entropy/internal/config"
	"math"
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

func BenchmarkNewUser(b *testing.B) {
	c := &config.Config{}
	var id int64
	for b.Loop() {
		id++
		if _, err := NewUser(c, id, 94); err != nil {
			b.Fatal(err)
		}
	}
}

func TestDefaultTraits(t *testing.T) {
	const n = 4096
	sums, squares := map[string]float64{}, map[string]float64{}
	for id := int64(1); id <= n; id++ {
		u, err := NewUser(&config.Config{}, id, 94)
		if err != nil {
			t.Fatal(err)
		}
		for k := range u.Vars["traits"].(map[string]any) {
			x := u.trait(k)
			if !(x >= 0 && x <= 1) {
				t.Fatal(k, x)
			}
			sums[k] += x
			squares[k] += x * x
		}
	}
	for k, sum := range sums {
		mean := sum / n
		variance := squares[k]/n - mean*mean
		t.Logf("%s mean %.4f variance %.4f", k, mean, variance)
		if math.Abs(mean-.5) > .02 || math.Abs(variance-.05) > .005 {
			t.Error(k, mean, variance)
		}
	}
}
