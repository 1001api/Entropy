package config

import (
	"reflect"
	"testing"
)

func TestMatch(t *testing.T) {
	v := map[string]any{"memory": map[string]any{"balance": 10, "tags": []any{"a"}}}
	for op, r := range map[string]any{"gte": 10.0, "eq": 10.0, "ne": 9, "gt": 9, "lt": 11, "lte": 10, "exists": true, "in": []any{10}} {
		ok, e := Match(map[string]any{"memory.balance": map[string]any{op: r}}, v)
		if !ok || e != nil {
			t.Error(op, e)
		}
	}
	r := map[string]any{"memory.tags": map[string]any{"contains": "a"}, "any": []any{map[string]any{"memory.x": map[string]any{"eq": 1}}, map[string]any{"session.x": map[string]any{"exists": false}}}}
	if ok, e := Match(r, v); !ok || e != nil {
		t.Fatal(e)
	}
	r["memory.balance"] = map[string]any{"lte": 1}
	if ok, _ := Match(r, v); ok {
		t.Fatal("AND")
	}
	if _, e := Match(map[string]any{"memory.x": map[string]any{"typo": true}}, v); e == nil {
		t.Fatal("operator")
	}
}

func TestApply(t *testing.T) {
	v := map[string]any{}
	resp := map[string]any{"data": []any{map[string]any{"id": 1}, map[string]any{"id": 2}}}
	a := Action{Capture: map[string]string{"session.ids": "$.data[*].id"}, Append: map[string]Append{"memory.ids": {Value: "$.id", Unique: true, Limit: 2}}}
	for _, n := range []int{1, 2, 2, 3} {
		resp["id"] = n
		if changed, e := Apply(a, "success", v, resp); e != nil || !changed {
			t.Fatal(e)
		}
	}
	for k, w := range map[string]any{"$session.ids": []any{1, 2}, "$memory.ids": []any{2, 3}} {
		if x, _ := Resolve(k, v); !reflect.DeepEqual(x, w) {
			t.Fatal(k, x)
		}
	}
	a = Action{Remove: map[string]string{"memory.ids": "$.id"}, Clear: []string{"session.ids"}}
	if changed, e := Apply(a, "success", v, resp); e != nil || !changed {
		t.Fatal(e)
	}
	if x, _ := Resolve("$memory.ids.count", v); x != 1 {
		t.Fatal(x)
	}
	if _, e := Resolve("$session.ids", v); e != ErrMissing {
		t.Fatal(e)
	}
	a = Action{Capture: map[string]string{"memory.x": "$.id", "session.x": "$.missing"}}
	if changed, e := Apply(a, "success", v, resp); e == nil || changed {
		t.Fatal("partial")
	}
	if _, e := Resolve("$memory.x", v); e != ErrMissing {
		t.Fatal(e)
	}
	if _, e := Response("$.foo[", resp); e == nil {
		t.Fatal("path")
	}
	if _, e := Resolve("$session.empty.random", map[string]any{"session": map[string]any{"empty": []any{}}}); e != ErrMissing {
		t.Fatal(e)
	}
}
