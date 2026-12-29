package config

import (
	"errors"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	v := map[string]any{"session": map[string]any{"id": 7, "name": "x/y", "null": nil, "items": []any{1, 2}}}
	for k, w := range map[string]any{"$session.id": 7, "/a/${session.name}": "/a/x%2Fy", "$session.null": nil, "$session.items.last": 2} {
		if x, e := Resolve(k, v); e != nil || x != w {
			t.Error(k, x, e)
		}
	}
	if _, e := Resolve("$session.none", v); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	for _, k := range []string{"$sesion.a", "$session..a", "$session.x + 1", "${session.items}", "${session.id"} {
		if _, e := Resolve(k, v); e == nil {
			t.Error(k)
		}
	}
	x, e := ResolveValue([]any{map[string]any{"id": "$session.id"}}, v)
	if e != nil || x.([]any)[0].(map[string]any)["id"] != 7 {
		t.Fatal(x, e)
	}
}

func TestDependencies(t *testing.T) {
	s := prefix + `features:
  p:
    actions:
      list: {method: GET, path: /items, capture: {session.items: $.items}}
  q:
    actions:
      add: {method: POST, path: /add, body: {item: $session.items.random}}
`
	c, e := loadText(t, s)
	if e != nil || len(c.Warnings) != 0 || len(Dependencies(c.Actions["q.add"])) != 1 {
		t.Fatal(e)
	}
	c, e = loadText(t, strings.Replace(s, "items.random", "itms.random", 1))
	if e != nil || len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "items") {
		t.Fatal(c, e)
	}
}

func TestBranchWarnings(t *testing.T) {
	c, e := loadText(t, prefix+`features:
  p:
    actions:
      a:
        method: GET
        path: /items
        requires:
          any:
            - session.skip: {exists: false}
            - user.emali: {eq: $memory.name}
`)
	if e != nil || len(c.Warnings) != 2 || !strings.Contains(strings.Join(c.Warnings, " "), "user.email") || len(Dependencies(c.Actions["p.a"])) != 0 {
		t.Fatal(c, e)
	}
}

func TestPrivateFields(t *testing.T) {
	t.Setenv("SECRET", "TOPSECRET")
	for _, bad := range []string{"body: '$random.int(9, 1)'", "body: $seesion.id", "requires: {memory.x: {typo: true}}", "capture: {user.password: $.id}", "capture: {memory.test: $.bad[}", "outcomes: {success: {metrics: {count: {increment: nope}}}}"} {
		_, e := loadText(t, prefix+strings.Replace(inline, "path: /items", "path: /items, headers: {X: $env.SECRET}, "+bad, 1))
		if e == nil || strings.Contains(e.Error(), "TOPSECRET") {
			t.Error(bad, e)
		}
	}
}

func TestIdempotencyWarnings(t *testing.T) {
	t.Setenv("API_KEY", "never-print-me")
	for _, body := range []string{"$env.API_KEY", "$uuid()", "$time.now", "$user.items.random", "$user.items.preferred.id", "$random.int(1, 3)", "$user.id", "$user.random_id"} {
		s := strings.Replace(inline, "method: GET", "method: POST, idempotent: true, body: '"+body+"'", 1)
		c, err := loadText(t, prefix+s)
		if err != nil {
			t.Fatal(err)
		}
		warnings := strings.Join(c.Warnings, " ")
		stable := body == "$user.id" || body == "$user.random_id"
		if strings.Contains(warnings, "never-print-me") || strings.Contains(warnings, "p.list: Idempotency-Key") == stable || c.Actions["p.list"].CanReplay() != stable {
			t.Errorf("%s: %s", body, warnings)
		}
	}
}

func TestDatasetSelectors(t *testing.T) {
	for _, ref := range []string{"$dataset.terms.unknown.id", "$dataset.terms.count.id"} {
		if _, err := refs(ref); err == nil {
			t.Errorf("invalid selector %s", ref)
		}
	}
}
