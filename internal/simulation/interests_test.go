package simulation

import (
	"encoding/json"
	"testing"
	"time"

	"entropy/internal/config"
)

func TestInterests(t *testing.T) {
	c := &config.Config{Zone: time.UTC, Data: map[string][]map[string]any{}}
	items := make([]any, 64)
	for i := range items {
		row := map[string]any{"id": i, "category": i % 8}
		items[i] = row
		c.Data["items"] = append(c.Data["items"], row)
	}
	for _, selector := range []string{"random", "preferred"} {
		var head, tail, repeated, unrelated int
		for _, seed := range []int64{94, 2026, 7103} {
			for id := int64(1); id <= 100; id++ {
				u, _ := NewUser(c, id, seed)
				u.Vars["memory"] = map[string]any{"items": items}
				saved, err := json.Marshal(u)
				if err != nil {
					t.Fatal(err)
				}
				var loaded User
				if err = json.Unmarshal(saved, &loaded); err != nil {
					t.Fatal(err)
				}
				other, _ := NewUser(c, id+100, seed)
				before, after, independent := u.inputs(c), loaded.inputs(c), other.inputs(c)
				pick := func(vars map[string]any, source string) int {
					v, err := config.Resolve("$"+source+".items."+selector+".id", vars)
					if err != nil {
						t.Fatal(err)
					}
					return v.(int)
				}
				for range 100 {
					i := pick(before, "memory")
					if i < 8 {
						head++
					}
					if i >= 56 {
						tail++
					}
					if pick(after, "dataset") != i {
						t.Fatal("seed or category changed on reload")
					}
					next := pick(after, "dataset")
					if next != pick(before, "memory") {
						t.Fatal("draws diverged")
					}
					if next%8 == i%8 {
						repeated++
					}
					if pick(independent, "dataset")%8 == i%8 {
						unrelated++
					}
				}
			}
		}
		t.Logf("%s / 30000: top eight %d bottom eight %d same category within visitor %d across visitors %d", selector, head, tail, repeated, unrelated)
		if selector == "preferred" && (head < 5*tail || repeated < unrelated+1000) {
			t.Fatal("missing popularity or individual preference")
		}
		if selector == "random" && (head > 4300 || tail < 3200 || repeated > 4300) {
			t.Fatal("uniform selector changed")
		}
	}
}

func BenchmarkCatalogSelection(b *testing.B) {
	c := &config.Config{Zone: time.UTC}
	u, _ := NewUser(c, 1, 94)
	ids := make([]any, 100000)
	for i := range ids {
		ids[i] = i
	}
	u.Vars["session"] = map[string]any{"ids": ids}
	for _, selector := range []string{"random", "preferred"} {
		b.Run(selector, func(b *testing.B) {
			vars := u.inputs(c)
			ref := "$session.ids." + selector
			for b.Loop() {
				if _, err := config.Resolve(ref, vars); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
