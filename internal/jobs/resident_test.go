package jobs

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/simulation"
	"entropy/internal/store"
)

func TestResidentRoundTrip(t *testing.T) {
	c := &config.Config{Size: 100, Zone: time.UTC, BaseURL: "http://localhost"}
	for id := int64(1); id <= 100; id++ {
		u, err := simulation.NewUser(c, id, 94)
		if err != nil {
			t.Fatal(err)
		}
		u.History["read"] = time.Now()
		u.Vars["memory"] = map[string]any{"items": []any{nil, json.Number("9007199254740993"), []any{}}}
		if id%2 == 0 {
			data, err := json.Marshal(u)
			if err != nil {
				t.Fatal(err)
			}
			u = simulation.User{}
			if err := json.Unmarshal(data, &u); err != nil {
				t.Fatal(err)
			}
		}
		original := store.LocalUser{User: u, Generation: 5, Due: time.Now()}
		var v resident
		v.store(&original)
		if v.sleeping == nil || v.user != nil {
			t.Fatal("not packed")
		}
		got := v.load().user
		if !reflect.DeepEqual(original, *got) {
			t.Fatal("state changed", id)
		}
		if u.FirstVisit(c, original.Due) != got.User.FirstVisit(c, original.Due) {
			t.Fatal("draw changed")
		}
		for _, key := range []string{"traits", "user", "session"} {
			got.User.Vars[key].(map[string]any)["custom"] = nil
			v.store(got)
			if v.user != got {
				t.Fatalf("lost %s extension", key)
			}
			delete(got.User.Vars[key].(map[string]any), "custom")
		}
	}
}
