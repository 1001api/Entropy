package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	c, e := Load("../../examples/shop/entropy.yaml")
	if e != nil || len(c.Warnings) != 0 || c.Actions["products.list"].Path != "/products" || c.Actions["orders.checkout"].Cooldown.Minutes() != 5 {
		t.Fatal(e)
	}
}

const prefix = "base_url: http://localhost\npopulation: {size: 1}\ndatabase: {path: ./state}\n"
const inline = "features: {p: {actions: {list: {method: GET, path: /items}}}}"

func loadText(t *testing.T, s string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "entropy.yaml")
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestValidation(t *testing.T) {
	c, e := loadText(t, prefix+inline)
	if e != nil || c.Scale != 1 || c.Actions["p.list"].Category != "general" {
		t.Fatal(e)
	}
	for _, s := range []string{"features: {p: entropy.yaml}", "features: {p: missing.yaml}", inline + "\nunknown: secret", inline + "\n" + inline, "simulation: {time_scale: 0}\n" + inline, "simulation: {timezone: Bad}\n" + inline, strings.Replace(inline, "method", "mthod", 1)} {
		if _, e := loadText(t, prefix+s); e == nil || strings.Contains(e.Error(), "secret") {
			t.Error(s, e)
		}
	}
	if _, e := loadText(t, strings.Replace(prefix+inline, "http://localhost", "/relative", 1)); e == nil {
		t.Error("relative URL")
	}
}

func TestData(t *testing.T) {
	for path, body := range map[string]string{"a.csv": "email,password\na@b,p\n", "a.json": "[{\"email\":\"a@b\"}]", "a.yaml": "- email: a@b", "bad.csv": "a,b\nx\n", "dup.csv": "a,a\nx,y", "bad.json": "[]", "bad.yaml": "[123]"} {
		f := filepath.Join(t.TempDir(), path)
		if e := os.WriteFile(f, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
		rows, e := LoadData(f)
		if path[0] == 'a' {
			if e != nil || len(rows) != 1 || rows[0]["email"] != "a@b" {
				t.Error(path, e)
			}
		} else if e == nil {
			t.Error(path)
		}
	}
}

func TestRelativeData(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "entropy.yaml")
	for p, body := range map[string]string{
		"users.csv":    "email,password\nuser@example.invalid,secret",
		"items.yaml":   "- id: 5",
		"entropy.yaml": strings.Replace(prefix, "size: 1", "size: 1, accounts: users.csv", 1) + "datasets: {products: items.yaml}\n" + strings.Replace(inline, "path: /items", "path: /items, body: $dataset.products.random.id", 1),
	} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Load(f)
	if err != nil || len(c.Imported) != 1 || len(c.Data["products"]) != 1 || c.Data["products"][0]["id"] != 5 {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "users.csv"), []byte("email,password\nuser@example.invalid,secret\nuser@example.invalid,secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e := Load(f); e == nil || strings.Contains(e.Error(), "secret") {
		t.Fatal("expected safe error for duplicate account")
	}
}

func TestFeatureDiagnostics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "entropy.yaml")
	feature := filepath.Join(dir, "products.yaml")
	if err := os.WriteFile(path, []byte(prefix+"features: {products: products.yaml}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ body, want string }{
		{"actions:\n  list:\n    method: GET\n    path: /products\n    weight: -1", "products.yaml:3: products.list: weight"},
		{"actions:\n  list: {method: GET, path: /products, once: weekly}", "products.yaml:2: products.list: once"},
		{"actions:\n  list: {method: GET, path: /products, wight: secret}", "products.yaml:2: products.list: unknown field wight"},
		{"actons: secret", "unknown field actons"},
	} {
		if err := os.WriteFile(feature, []byte(tt.body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "secret") {
			t.Errorf("want %s got %v", tt.want, err)
		}
	}
}

func TestDatabasePath(t *testing.T) {
	withStorage := func(value string) (*Config, error) {
		return loadText(t, strings.Replace(prefix, "path: ./state", value, 1)+inline)
	}
	c, err := withStorage("path: .entropy")
	if err != nil || !filepath.IsAbs(c.Database.Path) || filepath.Base(c.Database.Path) != ".entropy" {
		t.Fatal(c, err)
	}
	for _, s := range []string{"", "path: ' '", "unknown: value"} {
		if _, err := withStorage(s); err == nil {
			t.Error("accepted storage", s)
		}
	}
}

func TestTimeValidation(t *testing.T) {
	for _, window := range []string{
		"between: ['24:00','06:00']", "between: ['01:00','01:00']",
		"between: ['10:00']", "between: ['10:00','11:00'], days: [holiday]",
	} {
		if _, err := loadText(t, prefix+"simulation: {periods: [{name: late, "+window+"}]}\n"+inline); err == nil {
			t.Error(window)
		}
	}
	for _, rule := range []string{"time.hours", "time.periods.missing"} {
		if _, err := loadText(t, prefix+strings.Replace(inline, "method:", "requires: {"+rule+": {eq: true}}, method:", 1)); err == nil {
			t.Error(rule)
		}
	}
	if _, err := loadText(t, strings.Replace(prefix, "size: 1", "size: 1, personas: [{name: test, share: 1, awake: [25, 9]}]", 1)+inline); err == nil {
		t.Error("invalid waking hours")
	}
}

func TestClockWithoutPeriods(t *testing.T) {
	for _, field := range []string{"requires: {time.hour: {gte: 0}}", "body: $time.now", "modifiers: [{when: {time.day: {eq: 1}}, multiply: 2}]"} {
		c, err := loadText(t, prefix+strings.Replace(inline, "method:", field+", method:", 1))
		if err != nil || c.timeUnused {
			t.Fatal(field, err)
		}
	}
}

func TestInvalidRoutine(t *testing.T) {
	for _, field := range []string{"routine: [{name: work, attention: 1.5, between: ['01:00','02:00']}]", "routine: [{name: work, availability: -1, between: ['01:00','02:00']}]", "routine: [{name: work, budget: -1m, between: ['01:00','02:00']}]", "variation: 30m", "routine: [{name: work, between: ['07:00','07:00']}]", "variation: 30s, routine: [{name: work, between: ['07:00','08:00']}]"} {
		if _, err := loadText(t, strings.Replace(prefix, "size: 1", "size: 1, personas: [{name: office, share: 1, "+field+"}]", 1)+inline); err == nil {
			t.Error(field)
		}
	}
}

func TestSequenceValidation(t *testing.T) {
	for _, body := range []string{"steps: []", "steps: [{method: GET, path: /a}], path: /a", "steps: [{method: GET, path: /a, repeat: 0}]", "steps: [{method: GET, path: /a, body: $dataset.unknown}]", "steps: [{method: POST, path: //bad}]", "method: POST, path: /a, repeat: -1"} {
		if _, err := loadText(t, prefix+strings.Replace(inline, "method: GET, path: /items", body, 1)); err == nil {
			t.Error(body)
		}
	}
}

func TestParallelRequests(t *testing.T) {
	for _, body := range []string{"parallel: []", "parallel: [{method: POST, path: /write}]", "parallel: [{method: GET, path: /a, repeat: 3}]", "parallel: [{method: GET, path: /a}], steps: []", "parallel: [{method: GET, path: /a, body: $dataset.unknown}]"} {
		if _, err := loadText(t, prefix+strings.Replace(inline, "method: GET, path: /items", body, 1)); err == nil {
			t.Error(body)
		}
	}
	c, err := loadText(t, prefix+strings.Replace(inline, "method: GET, path: /items", "steps: [{method: GET, path: /a}, {parallel: [{method: GET, path: /b}, {method: GET, path: /c}]}]", 1))
	if err != nil || len(c.Actions["p.list"].Steps[1].Parallel) != 2 {
		t.Fatal(err)
	}
}

func TestVisitSettings(t *testing.T) {
	for _, setting := range []string{"churn: .nan", "churn: -0.1", "churn: 1.1", "arrival_spread: -1s", "return_interval: 25h", "return_action: p.missing"} {
		text := strings.Replace(prefix, "size: 1", "size: 1, personas: [{name: rider, share: 1, "+setting+"}]", 1)
		if _, err := loadText(t, text+inline); err == nil {
			t.Errorf("accepted %s", setting)
		}
	}
}

func TestBehavior(t *testing.T) {
	load := func(model, timing string) (*Config, error) {
		return loadText(t, prefix+"simulation: {behavior: {"+model+"}}\n"+strings.Replace(inline, "method:", "think_time: {"+timing+"}, method:", 1))
	}
	c, err := load("learning_rate: 0, think_spread: 0", "median: 1s, spread: 0, from: $.duration, multiplier: 0.8, cap: 10m")
	if err != nil || c.Model().LearningRate != 0 || c.Model().ThinkSpread != 0 || c.Model().HabitRate != .2 || *c.Actions["p.list"].ThinkTime.Spread != 0 {
		t.Fatal(c, err)
	}
	for _, model := range []string{"think_median: 0s", "think_spread: .nan", "learning_rate: 2", "habit_rate: -1", "fatigue_half_life: 0s", "leave_odds: .inf", "zipf_exponent: 1", "unknown: 1"} {
		if _, err := load(model, "median: 1s"); err == nil {
			t.Error(model)
		}
	}
	for _, timing := range []string{"", "median: 61s", "spread: -1", "from: $.duration", "multiplier: 1", "from: $.a[*], multiplier: 1, cap: 1m", "from: $.x, multiplier: .inf, cap: 1m", "from: $.x, multiplier: 1, cap: 25h"} {
		if _, err := load("", timing); err == nil {
			t.Error(timing)
		}
	}
}
