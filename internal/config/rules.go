package config

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

var responsePath = regexp.MustCompile(`^\$(\.[\w-]+(\[\*\])?)+$`)
var targetPath = regexp.MustCompile(`^(session|memory)\.[a-zA-Z_][\w-]*$`)

func Response(path string, response map[string]any) (any, error) {
	if !responsePath.MatchString(path) {
		return nil, errors.New("invalid response path")
	}
	return descend(response, strings.Split(path[2:], "."))
}

func descend(v any, parts []string) (any, error) {
	if len(parts) == 0 {
		return v, nil
	}
	key, array := strings.CutSuffix(parts[0], "[*]")
	m, _ := v.(map[string]any)
	item, ok := m[key]
	if !ok {
		return nil, ErrMissing
	}
	if !array {
		return descend(item, parts[1:])
	}
	list, ok := item.([]any)
	if !ok {
		return nil, ErrMissing
	}
	out := make([]any, len(list))
	for i, x := range list {
		y, e := descend(x, parts[1:])
		if e != nil {
			return nil, e
		}
		out[i] = y
	}
	return out, nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		x, e := n.Float64()
		return x, e == nil
	case uint64:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, finite(n)
	}
	return 0, false
}

func equal(a, b any) bool {
	x, ok := number(a)
	if ok {
		y, num := number(b)
		return num && x == y
	}
	return reflect.DeepEqual(a, b)
}

func contains(a, b any) bool {
	switch x := a.(type) {
	case []any:
		return slices.ContainsFunc(x, func(y any) bool { return equal(y, b) })
	case string:
		y, ok := b.(string)
		return ok && strings.Contains(x, y)
	}
	return false
}

func compare(op string, a, b any) bool {
	switch op {
	case "eq":
		return equal(a, b)
	case "ne":
		return !equal(a, b)
	case "in":
		return contains(b, a)
	case "contains":
		return contains(a, b)
	}
	x, ok := number(a)
	y, num := number(b)
	if !ok || !num {
		return false
	}
	switch op {
	case "gt":
		return x > y
	case "gte":
		return x >= y
	case "lt":
		return x < y
	case "lte":
		return x <= y
	}
	return false
}

var badRule = errors.New("invalid condition path, operator or value")

func Match(rule, vars map[string]any) (bool, error) {
	matched := true
	for _, key := range slices.Sorted(maps.Keys(rule)) {
		if key == "any" {
			branches, ok := rule[key].([]any)
			if !ok || len(branches) == 0 {
				return false, badRule
			}
			found := false
			for _, branch := range branches {
				m, ok := branch.(map[string]any)
				if !ok || len(m) == 0 {
					return false, badRule
				}
				yes, e := Match(m, vars)
				if e != nil {
					return false, e
				}
				found = found || yes
			}
			matched = matched && found
			continue
		}
		var value any
		var e error
		if strings.HasPrefix(key, "$.") {
			resp, _ := vars["$"].(map[string]any)
			value, e = Response(key, resp)
		} else if stateRef.MatchString(key) {
			value, e = lookup(key, vars, false)
		} else {
			return false, badRule
		}
		if e != nil && e != ErrMissing {
			return false, e
		}
		ops, ok := rule[key].(map[string]any)
		if !ok || len(ops) == 0 {
			return false, badRule
		}
		for op, operand := range ops {
			if op == "exists" {
				want, ok := operand.(bool)
				if !ok {
					return false, badRule
				}
				matched = matched && (e == nil) == want
				continue
			}
			if !slices.Contains([]string{"eq", "ne", "lt", "lte", "gt", "gte", "contains", "in"}, op) {
				return false, badRule
			}
			rhs, err := ResolveValue(operand, vars)
			if err != nil && err != ErrMissing {
				return false, err
			}
			matched = matched && e == nil && err == nil && compare(op, value, rhs)
		}
	}
	return matched, nil
}

func (a Action) effects() Outcome {
	return Outcome{Capture: a.Capture, Clear: a.Clear, Append: a.Append, Remove: a.Remove}
}

var badEffect = errors.New("invalid capture, append, remove or clear")

func (o Outcome) validate() error {
	for k, p := range o.Capture {
		if !targetPath.MatchString(k) || !responsePath.MatchString(p) {
			return badEffect
		}
	}
	for k, p := range o.Append {
		if !targetPath.MatchString(k) || !responsePath.MatchString(p.Value) || p.Limit < 0 {
			return badEffect
		}
	}
	for k, p := range o.Remove {
		if !targetPath.MatchString(k) || !responsePath.MatchString(p) {
			return badEffect
		}
	}
	for _, k := range o.Clear {
		if !targetPath.MatchString(k) {
			return badEffect
		}
	}
	if o.Status != 0 && (o.Status < 100 || o.Status > 599) {
		return errors.New("invalid outcome status")
	}
	for name, m := range o.Metrics {
		if !namePattern.MatchString(name) || len(m) != 1 {
			return errors.New("invalid metric")
		}
		if _, ok := number(m["increment"]); ok {
			continue
		}
		path, _ := m["add"].(string)
		if !responsePath.MatchString(path) {
			return errors.New("invalid metric operation")
		}
	}
	_, e := Match(o.When, nil)
	return e
}

// Apply reports whether any session or memory scope was replaced.
func Apply(a Action, outcome string, vars, response map[string]any) (bool, error) {
	effects := []Outcome{a.Outcomes[outcome]}
	if outcome == "success" {
		effects = append([]Outcome{a.effects()}, effects...)
	}
	staged := map[string]map[string]any{}
	scope := func(path string) (map[string]any, string) {
		ns, k, _ := strings.Cut(path, ".")
		if staged[ns] == nil {
			old, _ := vars[ns].(map[string]any)
			staged[ns] = map[string]any{}
			maps.Copy(staged[ns], old)
		}
		return staged[ns], k
	}
	for _, o := range effects {
		if e := o.validate(); e != nil {
			return false, e
		}
		for dst, path := range o.Capture {
			x, e := Response(path, response)
			if e != nil {
				return false, e
			}
			m, k := scope(dst)
			m[k] = x
		}
		for dst, p := range o.Append {
			x, e := Response(p.Value, response)
			if e != nil {
				return false, e
			}
			m, k := scope(dst)
			items, ok := m[k].([]any)
			if !ok && m[k] != nil {
				return false, badEffect
			}
			if !p.Unique || !contains(items, x) {
				items = append(slices.Clip(items), x)
			}
			if p.Limit > 0 && len(items) > p.Limit {
				items = items[len(items)-p.Limit:]
			}
			m[k] = items
		}
		for dst, path := range o.Remove {
			x, e := Response(path, response)
			if e != nil {
				return false, e
			}
			m, k := scope(dst)
			items, ok := m[k].([]any)
			if !ok && m[k] != nil {
				return false, badEffect
			}
			m[k] = slices.DeleteFunc(slices.Clone(items), func(v any) bool { return equal(x, v) })
		}
		for _, dst := range o.Clear {
			m, k := scope(dst)
			delete(m, k)
		}
	}
	for ns, m := range staged {
		vars[ns] = m
	}
	return len(staged) > 0, nil
}
