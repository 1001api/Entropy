package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
)

var ErrMissing = errors.New("missing input")
var stateRef = regexp.MustCompile(`^((user|session|memory|traits|dataset)(\.[a-zA-Z_][a-zA-Z0-9_-]*)+|time\.(now|activity|hour|minute|day|weekday|weekend|(periods|events|intensity)\.[a-zA-Z_][a-zA-Z0-9_-]*))$`)
var generated = regexp.MustCompile(`^(uuid\(\)|random\.int\(-?[0-9]+, *-?[0-9]+\)|fake\.(name|email|city)|env\.[a-zA-Z_][a-zA-Z0-9_]*)$`)

type token struct{ literal, ref string }

var templates sync.Map

func parse(s string) ([]token, error) {
	if cached, ok := templates.Load(s); ok {
		return cached.([]token), nil
	}
	var tokens []token
	if strings.HasPrefix(s, "$") && !strings.HasPrefix(s, "${") {
		tokens = []token{{ref: s[1:]}}
	} else {
		for {
			pre, rest, found := strings.Cut(s, "${")
			if !found {
				tokens = append(tokens, token{literal: s})
				break
			}
			name, tail, ok := strings.Cut(rest, "}")
			if !ok || name == "" {
				return nil, errors.New("invalid interpolation")
			}
			tokens = append(tokens, token{pre, name})
			s = tail
		}
	}
	for _, t := range tokens {
		if dataset, ok := strings.CutPrefix(t.ref, "dataset."); ok {
			_, selector, _ := strings.Cut(dataset, ".")
			mode, _, nested := strings.Cut(selector, ".")
			if !slices.Contains([]string{"", "first", "last", "random", "preferred", "count"}, mode) || mode == "count" && nested {
				return nil, errors.New("invalid dataset selector")
			}
		}
		if strings.HasPrefix(t.ref, "random.int(") {
			var lo, hi int
			if n, e := fmt.Sscanf(strings.ReplaceAll(t.ref, " ", ""), "random.int(%d,%d)", &lo, &hi); e != nil || n != 2 || hi < lo || hi-lo+1 <= 0 {
				return nil, errors.New("invalid random.int bounds")
			}
		}
		if t.ref != "" && !stateRef.MatchString(t.ref) && !generated.MatchString(t.ref) {
			return nil, errors.New("invalid reference, expected user, session, memory, traits, time, env or a supported generator")
		}
	}
	return tokens, nil
}

func lookup(ref string, vars map[string]any, probe bool) (any, error) {
	ns, key, _ := strings.Cut(ref, ".")
	if ns == "env" {
		if x, ok := os.LookupEnv(key); ok {
			return x, nil
		}
		return nil, ErrMissing
	}
	if !slices.Contains([]string{"traits", "memory", "session", "user", "time"}, ns) {
		if f, ok := vars["generate"].(func(string) (any, error)); ok {
			return f(ref)
		}
		return nil, ErrMissing
	}
	var x any = vars
	for _, key := range strings.Split(ref, ".") {
		switch v := x.(type) {
		case map[string]any:
			var ok bool
			x, ok = v[key]
			if !ok {
				return nil, ErrMissing
			}
		case []any:
			if key == "count" {
				x = len(v)
				continue
			}
			if len(v) == 0 {
				return nil, ErrMissing
			}
			switch key {
			case "first":
				x = v[0]
			case "last":
				x = v[len(v)-1]
			case "random", "preferred":
				if probe {
					x = v[0]
					continue
				}
				r, _ := vars["rng"].(*rand.Rand)
				if key == "preferred" {
					seed, ok := vars["seed"].(int64)
					if !ok || r == nil {
						return nil, ErrMissing
					}
					model, ok := vars["behavior"].(*Behavior)
					if !ok {
						model = &defaults
					}
					x = Preferred(r, seed, model.ZipfExponent, v)
					continue
				}
				i := 0
				if r != nil {
					i = r.Intn(len(v))
				} else {
					i = rand.Intn(len(v))
				}
				x = v[i]
			default:
				return nil, ErrMissing
			}
		default:
			return nil, ErrMissing
		}
	}
	return x, nil
}

func Resolve(s string, vars map[string]any) (any, error) {
	if !strings.Contains(s, "$") {
		return s, nil
	}
	tokens, e := parse(s)
	if e != nil || s == "$" {
		return nil, errors.New("invalid template reference")
	}
	if len(tokens) == 1 && tokens[0].ref != "" {
		return lookup(tokens[0].ref, vars, false)
	}
	var b strings.Builder
	for _, t := range tokens {
		b.WriteString(t.literal)
		if t.ref == "" {
			continue
		}
		v, e := lookup(t.ref, vars, false)
		if e != nil {
			return nil, e
		}
		switch v.(type) {
		case string, int, int64, float64, bool, uint64, json.Number:
		default:
			return nil, errors.New("expected scalar for interpolation")
		}
		part := fmt.Sprint(v)
		if strings.HasPrefix(s, "/") {
			part = url.PathEscape(part)
		}
		b.WriteString(part)
	}
	return b.String(), nil
}

func ResolveValue(v any, vars map[string]any) (any, error) {
	return walk(v, func(s string) (any, error) { return Resolve(s, vars) })
}

func walk(v any, f func(string) (any, error)) (any, error) {
	switch x := v.(type) {
	case string:
		return f(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			y, e := walk(item, f)
			if e != nil {
				return nil, e
			}
			out[i] = y
		}
		return out, nil
	case map[any]any:
		return nil, errors.New("object keys must be strings")
	case map[string]any:
		out := map[string]any{}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			y, e := walk(x[k], f)
			if e != nil {
				return nil, e
			}
			out[k] = y
		}
		return out, nil
	}
	return v, nil
}

func requests(a Action) map[string]any {
	h := map[string]any{}
	for k, v := range a.Headers {
		h[k] = v
	}
	return map[string]any{"path": a.Path, "body": a.Body, "headers": h}
}

func refs(v any) ([]string, error) {
	var out []string
	_, e := walk(v, func(s string) (any, error) {
		if !strings.Contains(s, "$") {
			return nil, nil
		}
		ts, e := parse(s)
		if e != nil {
			return nil, e
		}
		if s == "$" {
			return nil, errors.New("invalid template reference")
		}
		templates.Store(s, ts)
		for _, t := range ts {
			if t.ref != "" {
				out = append(out, "$"+t.ref)
			}
		}
		return nil, nil
	})
	slices.Sort(out)
	return slices.Compact(out), e
}

// Dependencies lists required request inputs. Match evaluates conditional inputs per branch.
func Dependencies(a Action) []string {
	if a.dependencies != nil {
		return a.dependencies
	}
	r, _ := refs(requests(a))
	return r
}

// MissingInput reports the first unavailable request reference without generating values.
func (a Action) MissingInput(vars map[string]any) string {
	if len(a.Steps) > 0 {
		a = a.Steps[0]
	}
	for _, child := range a.Parallel {
		if ref := child.MissingInput(vars); ref != "" {
			return ref
		}
	}
	for _, ref := range Dependencies(a) {
		root, _, _ := strings.Cut(ref, ".")
		switch root {
		case "$user", "$traits", "$session", "$memory", "$env":
			if v, err := lookup(ref[1:], vars, true); err != nil || v == nil {
				return ref
			}
		}
	}
	return ""
}

// CanReplay requires a stable request template and explicit backend support.
func (a Action) CanReplay() bool {
	if !a.Idempotent {
		return false
	}
	for _, ref := range Dependencies(a) {
		root, _, _ := strings.Cut(ref, ".")
		if !slices.Contains([]string{"$user", "$traits", "$memory", "$session"}, root) ||
			strings.HasSuffix(ref, ".random") || strings.Contains(ref, ".random.") ||
			strings.HasSuffix(ref, ".preferred") || strings.Contains(ref, ".preferred.") {
			return false
		}
	}
	return true
}

func ruleRefs(rule map[string]any) []string {
	out, _ := refs(rule)
	for k, v := range rule {
		if k == "any" {
			for _, b := range v.([]any) {
				out = append(out, ruleRefs(b.(map[string]any))...)
			}
		} else if !strings.HasPrefix(k, "$.") && (strings.HasPrefix(k, "time.") || v.(map[string]any)["exists"] != false) {
			out = append(out, "$"+k)
		}
	}
	return out
}

func near(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	for len(a) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if len(a) == 0 {
		return true
	}
	if len(a) < len(b) {
		return a == b[1:]
	}
	return a[1:] == b[1:] || len(a) > 1 && a[0] == b[1] && a[1] == b[0] && a[2:] == b[2:]
}

func (c *Config) checkReferences() error {
	c.timeUnused = len(c.Events) == 0 && len(c.Periods) == 0 && !slices.ContainsFunc(c.Personas, func(p Persona) bool { return len(p.Routine) > 0 })
	all := maps.Clone(c.Actions)
	for name, a := range c.Actions {
		for i, s := range a.Steps {
			all[fmt.Sprintf("%s.steps[%d]", name, i)] = s
		}
	}
	for name, a := range maps.Clone(all) {
		for i, s := range a.Parallel {
			all[fmt.Sprintf("%s.parallel[%d]", name, i)] = s
		}
	}
	for name, a := range c.Auth {
		all["auth."+name] = a
	}
	known := map[string]bool{}
	for _, k := range []string{"user.id", "user.email", "user.password", "user.name", "user.city", "traits.curiosity", "traits.patience", "traits.impulsiveness", "traits.engagement", "traits.sociability", "traits.consistency"} {
		known[k] = true
	}
	for _, row := range c.Imported {
		for k := range row {
			known["user."+k] = true
		}
	}
	for _, a := range all {
		for k := range a.Capture {
			known[k] = true
		}
		for k := range a.Append {
			known[k] = true
		}
		for _, o := range a.Outcomes {
			for k := range o.Capture {
				known[k] = true
			}
			for k := range o.Append {
				known[k] = true
			}
		}
	}
	for n, a := range all {
		if a.Idempotent && !a.CanReplay() {
			c.Warnings = append(c.Warnings, fmt.Sprintf("%s: %s: Idempotency-Key disabled because request inputs can change on replay", a.Source, n))
		}
		inputs := append(ruleRefs(a.Requires), Dependencies(a)...)
		for _, m := range a.Modifiers {
			inputs = append(inputs, ruleRefs(m.When)...)
		}
		for _, o := range a.Outcomes {
			inputs = append(inputs, ruleRefs(o.When)...)
		}
		for _, r := range inputs {
			if key, ok := strings.CutPrefix(r, "$dataset."); ok {
				dataset, _, _ := strings.Cut(key, ".")
				if c.Data[dataset] == nil {
					return fmt.Errorf("%s: %s: unknown dataset %s", a.Source, n, dataset)
				}
			}
			if strings.HasPrefix(r, "$time.") {
				c.timeUnused = false
			}
			if strings.HasPrefix(r, "$time.events.") || strings.HasPrefix(r, "$time.intensity.") {
				_, event, _ := strings.Cut(r[len("$time."):], ".")
				if !slices.ContainsFunc(c.Events, func(e WorldEvent) bool { return e.Name == event }) {
					return fmt.Errorf("%s: %s: unknown world event %s", a.Source, n, event)
				}
			}
			if period, ok := strings.CutPrefix(r, "$time.periods."); ok && !slices.ContainsFunc(c.Periods, func(p Period) bool { return p.Name == period }) {
				return fmt.Errorf("%s: %s: unknown time period %s", a.Source, n, period)
			}
			parts := strings.Split(r[1:], ".")
			if !slices.Contains([]string{"user", "traits", "memory", "session"}, parts[0]) {
				continue
			}
			key := strings.Join(parts[:2], ".")
			if known[key] {
				continue
			}
			msg := fmt.Sprintf("%s: %s: no known producer for %s", a.Source, n, key)
			for _, k := range slices.Sorted(maps.Keys(known)) {
				if near(k, key) {
					msg += " (did you mean " + k + "?)"
					break
				}
			}
			c.Warnings = append(c.Warnings, msg)
		}
	}
	slices.Sort(c.Warnings)
	c.Warnings = slices.Compact(c.Warnings)
	return nil
}
