package config

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	timeUnused       bool
	Behavior         *Behavior
	BaseURL          string
	Database         Database
	Size             int
	Scale            float64
	Zone             *time.Location
	Periods          []Period
	Events           []WorldEvent
	Locale, Accounts string
	Personas         []Persona
	Data             map[string][]map[string]any
	Imported         []map[string]any
	Actions, Auth    map[string]Action
	Warnings         []string
}
type Database struct{ Path string }
type Persona struct {
	Name           string
	Share          float64
	Awake          []int
	Routine        []Routine
	Variation      time.Duration
	Churn          float64
	ArrivalSpread  time.Duration `yaml:"arrival_spread"`
	ReturnInterval time.Duration `yaml:"return_interval"`
	ReturnAction   string        `yaml:"return_action"`
	Traits         map[string]float64
}
type Action struct {
	Steps    []Action
	Parallel []Action
	Repeat   *int
	Version  string `yaml:"-"`

	dependencies                 []string
	Source                       string `yaml:"-"`
	Method, Path, Category, Once string
	Auth, Idempotent             bool
	Weight                       float64
	Repeatable                   *bool
	Cooldown                     time.Duration
	ThinkTime                    *ThinkTime `yaml:"think_time"`
	Affinity                     map[string]float64
	Headers                      map[string]string
	Body                         any
	Requires                     map[string]any
	Modifiers                    []Modifier
	Outcomes                     map[string]Outcome
	Capture                      map[string]string
	Append                       map[string]Append
	Remove                       map[string]string
	Clear                        []string
	OnError                      string `yaml:"on_error"`
}
type Modifier struct {
	When     map[string]any
	Multiply float64
}
type Append struct {
	Value  string
	Unique bool
	Limit  int
}
type Outcome struct {
	Status  int
	When    map[string]any
	Metrics map[string]map[string]any
	Capture map[string]string
	Append  map[string]Append
	Remove  map[string]string
	Clear   []string
}
type document struct {
	BaseURL    string `yaml:"base_url"`
	Database   Database
	Population struct {
		Size             int
		Locale, Accounts string
		Personas         []Persona
	}
	Simulation struct {
		Behavior Behavior
		Timezone string
		Periods  []Period
		Events   []WorldEvent
		Scale    float64 `yaml:"time_scale"`
	}
	Features, Auth map[string]yaml.Node
	Datasets       map[string]string
}

var namePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)
var unknownField = regexp.MustCompile(`field ([a-zA-Z0-9_-]+) not found`)

func decode(b []byte, v any) error {
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if e := d.Decode(v); e != nil {
		if m := unknownField.FindStringSubmatch(e.Error()); m != nil {
			return fmt.Errorf("unknown field %s", m[1])
		}
		return errors.New("invalid YAML, duplicate key or incorrect field type")
	}
	if d.Decode(new(yaml.Node)) != io.EOF {
		return errors.New("expected one YAML document")
	}
	return nil
}

func read(path string, v any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if e = decode(b, v); e != nil {
		return fmt.Errorf("%s: %w", path, e)
	}
	return nil
}

func relative(file, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(file), path)
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return loadBytes(path, b)
}

func loadBytes(path string, b []byte) (*Config, error) {
	var d document
	d.Simulation.Behavior = defaults
	d.Simulation.Scale = 1
	d.Simulation.Timezone = "UTC"
	if err := decode(b, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p := d.Population
	zone, e := time.LoadLocation(d.Simulation.Timezone)
	if e != nil || d.Simulation.Timezone == "" {
		return nil, fmt.Errorf("%s: invalid simulation.timezone", path)
	}
	c := &Config{BaseURL: d.BaseURL, Database: d.Database, Size: p.Size, Scale: d.Simulation.Scale, Zone: zone, Locale: p.Locale, Personas: p.Personas, Actions: map[string]Action{}, Auth: map[string]Action{}, Data: map[string][]map[string]any{}}
	behavior := d.Simulation.Behavior
	if err := behavior.validate(); err != nil {
		return nil, fmt.Errorf("%s: simulation.behavior: %w", path, err)
	}
	c.Behavior = &behavior
	c.Periods = d.Simulation.Periods
	for i := range c.Periods {
		if err := c.Periods[i].validate(); err != nil {
			return nil, fmt.Errorf("%s: simulation.periods[%d]: %w", path, i, err)
		}
	}
	c.Events = d.Simulation.Events
	for i := range c.Events {
		event := &c.Events[i]
		if err := event.validate(c.Personas); err != nil {
			return nil, fmt.Errorf("%s: simulation.events[%d]: %w", path, i, err)
		}
		if slices.ContainsFunc(c.Events[:i], func(other WorldEvent) bool { return other.Name == event.Name }) {
			return nil, fmt.Errorf("%s: duplicate event %s", path, event.Name)
		}
	}
	u, e := url.Parse(c.BaseURL)
	if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("%s: invalid base_url", path)
	}
	if c.Size <= 0 || !finite(c.Scale) || c.Scale <= 0 {
		return nil, fmt.Errorf("%s: population.size and simulation.time_scale must be positive", path)
	}
	if strings.TrimSpace(c.Database.Path) == "" {
		return nil, fmt.Errorf("%s: missing database.path", path)
	}
	c.Database.Path = relative(path, c.Database.Path)
	share := 0.
	for i, per := range p.Personas {
		if !(per.Churn >= 0 && per.Churn <= 1) {
			return nil, fmt.Errorf("%s: persona %s: churn must be between 0 and 1", path, per.Name)
		}
		if per.ArrivalSpread < 0 || per.ArrivalSpread > 24*time.Hour || per.ReturnInterval < 0 || per.ReturnInterval > 24*time.Hour {
			return nil, fmt.Errorf("%s: persona %s: arrival_spread and return_interval must be between 0 and 24h", path, per.Name)
		}
		if per.Variation < 0 || per.Variation >= 24*time.Hour || per.Variation%time.Minute != 0 || per.Variation > 0 && len(per.Routine) == 0 {
			return nil, fmt.Errorf("%s: persona %s: variation needs a routine and whole minutes from 0 to 1439", path, per.Name)
		}
		if len(per.Routine) > 0 {
			for j, other := range p.Personas {
				if i != j && other.Name == per.Name {
					return nil, fmt.Errorf("%s: duplicate routine persona %s", path, per.Name)
				}
			}
		}
		for j := range per.Routine {
			if err := per.Routine[j].validate(); err != nil {
				return nil, fmt.Errorf("%s: persona %s routine[%d]: %w", path, per.Name, j, err)
			}
		}
		share += per.Share
		if h := per.Awake; h != nil && (len(h) != 2 || h[0] < 0 || h[0] > 23 || h[1] < 0 || h[1] > 23 || h[0] == h[1]) {
			return nil, fmt.Errorf("%s: population.personas.awake requires two distinct hours (0-23)", path)
		}
		if per.Name == "" || !finite(share) || share > 1+1e-12 || per.Share < 0 || !traitsOK(per.Traits, true) {
			return nil, fmt.Errorf("%s: invalid population.personas", path)
		}
	}
	if len(d.Features) == 0 {
		return nil, fmt.Errorf("%s: missing features", path)
	}
	var problems []string
	add := func(file, feature string, nodes map[string]yaml.Node, auth bool) {
		for n, node := range nodes {
			name := feature + "." + n
			a := Action{Source: file, Category: "general", Weight: 1}
			b, e := yaml.Marshal(&node)
			if e == nil {
				e = decode(b, &a)
			}
			if e == nil {
				e = a.prepare(auth)
				if len(a.Steps) > 0 || a.Repeat != nil {
					a.Version = fmt.Sprintf("%x", sha256.Sum256(b))
				}
			}
			if !namePattern.MatchString(n) || !namePattern.MatchString(feature) || auth && !slices.Contains([]string{"login", "register", "refresh"}, n) {
				e = errors.New("invalid action name")
			}
			if e != nil {
				problems = append(problems, fmt.Sprintf("%s:%d: %s: %v", file, node.Line, name, e))
				continue
			}
			if auth {
				c.Auth[n] = a
			} else {
				c.Actions[name] = a
			}
		}
	}
	add(path, "auth", d.Auth, true)
	for feature, node := range d.Features {
		file := path
		var f struct{ Actions map[string]yaml.Node }
		var e error
		if node.Kind == yaml.ScalarNode {
			file = relative(path, node.Value)
			e = read(file, &f)
		} else if node.Kind == yaml.MappingNode && len(node.Content) == 2 && node.Content[0].Value == "actions" {
			// Decode the original nodes so inline action diagnostics retain their source lines.
			if err := node.Decode(&f); err != nil {
				e = errors.New("invalid actions mapping")
			}
		} else {
			e = errors.New("expected a feature file or an actions mapping")
		}
		if e != nil {
			problems = append(problems, fmt.Sprintf("%s:%d: feature %s: %v", path, node.Line, feature, e))
			continue
		}
		if len(f.Actions) == 0 {
			problems = append(problems, fmt.Sprintf("%s: %s: missing feature actions", file, feature))
			continue
		}
		add(file, feature, f.Actions, false)
	}
	if len(problems) > 0 {
		slices.Sort(problems)
		return nil, errors.New(strings.Join(problems, "\n"))
	}
	if e := c.loadData(path, d); e != nil {
		return nil, e
	}
	if e := c.checkReferences(); e != nil {
		return nil, e
	}
	for _, per := range c.Personas {
		if _, ok := c.Actions[per.ReturnAction]; per.ReturnAction != "" && !ok {
			return nil, fmt.Errorf("%s: persona %s: unknown return_action", path, per.Name)
		}
	}
	return c, nil
}

func traitsOK(m map[string]float64, bounded bool) bool {
	for k, v := range m {
		if !slices.Contains([]string{"curiosity", "patience", "impulsiveness", "engagement", "sociability", "consistency"}, k) || !finite(v) || bounded && (v < 0 || v > 1) {
			return false
		}
	}
	return true
}

func (a *Action) prepare(auth bool) error {
	if a.ThinkTime != nil {
		if err := a.ThinkTime.validate(*a); err != nil {
			return fmt.Errorf("think_time: %w", err)
		}
	}
	if auth && (a.Steps != nil || a.Parallel != nil || a.Repeat != nil) {
		return errors.New("auth requires a single request")
	}
	if a.Repeat != nil && *a.Repeat < 1 {
		return errors.New("repeat must be positive")
	}
	if a.Steps == nil && a.Parallel == nil {
		return a.validate()
	}
	kind, children := "steps", a.Steps
	if a.Parallel != nil {
		if a.Steps != nil {
			return errors.New("choose steps or parallel")
		}
		kind, children = "parallel", a.Parallel
	}
	if len(children) == 0 || a.Method != "" || a.Path != "" || a.Headers != nil || a.Body != nil || a.Idempotent || a.Repeat != nil || a.Outcomes != nil || a.Capture != nil || a.Append != nil || a.Remove != nil || a.Clear != nil {
		return fmt.Errorf("%s must be nonempty and contain all request fields and effects", kind)
	}
	for i := range children {
		s := &children[i]
		if a.Parallel != nil && (s.Parallel != nil || s.Repeat != nil || s.Idempotent || (s.Method != "GET" && s.Method != "HEAD")) {
			return fmt.Errorf("parallel[%d]: expected an independent GET or HEAD request", i)
		}
		if s.Steps != nil || s.Category != "" || s.Weight != 0 || s.Once != "" || s.Auth || s.Repeatable != nil || s.Cooldown != 0 || s.ThinkTime != nil || s.Affinity != nil || s.Requires != nil || s.Modifiers != nil || s.OnError != "" {
			return fmt.Errorf("%s[%d]: put behavior and auth on the parent action", kind, i)
		}
		s.Category, s.Source, s.Auth, s.OnError = a.Category, a.Source, a.Auth, a.OnError
		if err := s.prepare(false); err != nil {
			return fmt.Errorf("%s[%d]: %w", kind, i, err)
		}
	}
	return a.validate()
}

func (a *Action) validate() error {
	if _, e := Match(a.Requires, nil); e != nil {
		return fmt.Errorf("requires: %w", e)
	}
	if e := a.effects().validate(); e != nil {
		return e
	}
	for _, n := range slices.Sorted(maps.Keys(a.Outcomes)) {
		o := a.Outcomes[n]
		if !namePattern.MatchString(n) {
			return errors.New("invalid outcome name")
		}
		if e := o.validate(); e != nil {
			return fmt.Errorf("outcomes.%s: %w", n, e)
		}
	}
	request := requests(*a)
	a.dependencies = []string{}
	for _, key := range []string{"path", "headers", "body"} {
		names, e := refs(request[key])
		if e != nil {
			return fmt.Errorf("%s: %w", key, e)
		}
		a.dependencies = append(a.dependencies, names...)
	}
	slices.Sort(a.dependencies)
	a.dependencies = slices.Compact(a.dependencies)
	if a.Steps == nil && a.Parallel == nil && !slices.Contains([]string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}, a.Method) {
		return errors.New("method must be GET, HEAD, POST, PUT, PATCH, DELETE or OPTIONS")
	}
	if a.Steps == nil && a.Parallel == nil && (!strings.HasPrefix(a.Path, "/") || strings.HasPrefix(a.Path, "//")) {
		return errors.New("path must start with a single slash")
	}
	if !slices.Contains([]string{"general", "discovery", "consumption", "creation", "social", "transaction", "management", "destructive"}, a.Category) {
		return errors.New("invalid category")
	}
	switch {
	case a.Cooldown < 0:
		return errors.New("cooldown must be nonnegative")
	case a.Weight < 0 || !finite(a.Weight):
		return errors.New("weight must be finite and nonnegative")
	case !traitsOK(a.Affinity, false):
		return errors.New("affinity requires known traits and finite coefficients")
	case !slices.Contains([]string{"", "day", "lifetime"}, a.Once):
		return errors.New("once must be day or lifetime")
	case !slices.Contains([]string{"", "leave", "wait"}, a.OnError):
		return errors.New("on_error must be leave or wait")
	}
	for _, m := range a.Modifiers {
		if _, e := Match(m.When, nil); e != nil {
			return fmt.Errorf("modifiers.when: %w", e)
		}
		if m.Multiply < 0 || !finite(m.Multiply) {
			return errors.New("invalid modifiers.multiply")
		}
	}
	return nil
}
