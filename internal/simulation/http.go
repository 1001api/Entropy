package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
)

type Result struct {
	Requests                       []metrics.Request
	Outcome                        string
	Status                         int
	Elapsed, Delay, RetryAfter     time.Duration
	Metrics                        map[string]float64
	Success, Rejected, VarsChanged bool
}

func IsWrite(a config.Action) bool {
	switch a.Method {
	case "POST", "PUT", "PATCH", "DELETE":
		return true
	}
	return false
}

func Classify(status int, matched string) string {
	if matched != "" {
		return matched
	}
	if status >= 200 && status < 300 {
		return "success"
	}
	return "application_error"
}

func request(ctx context.Context, c *config.Config, u *User, name string, a config.Action) (*http.Request, error) {
	vars := u.inputs(c)
	defer draws.Put(vars["rng"])
	p, e := config.Resolve(a.Path, vars)
	if e != nil {
		return nil, e
	}
	path, ok := p.(string)
	if !ok || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || origin(c) != u.Origin {
		return nil, config.ErrMissing
	}
	var body io.Reader
	if a.Body != nil {
		obj, e := config.ResolveValue(a.Body, vars)
		if e != nil {
			return nil, e
		}
		b, e := json.Marshal(obj)
		if e != nil {
			return nil, e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, a.Method, strings.TrimRight(c.BaseURL, "/")+path, body)
	if e != nil {
		return nil, e
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, k := range slices.Sorted(maps.Keys(a.Headers)) {
		v, e := config.Resolve(a.Headers[k], vars)
		text, ok := v.(string)
		if e != nil || !ok {
			return nil, config.ErrMissing
		}
		req.Header.Set(k, text)
	}
	if u.IdempotencyKey != "" && a.Idempotent {
		req.Header.Set("Idempotency-Key", u.IdempotencyKey)
	}
	u.authorize(req, name)
	return req, nil
}

func evaluate(c *config.Config, a config.Action, u *User, data map[string]any, result *Result) error {
	vars := c.WithTime(u.Vars, u.LastStep, u.Persona, u.Seed, u.WorldSeed())
	vars["$"] = data
	matched := ""
	for _, key := range slices.Sorted(maps.Keys(a.Outcomes)) {
		o := a.Outcomes[key]
		if o.Status != 0 && o.Status != result.Status {
			continue
		}
		ok, e := config.Match(o.When, vars)
		if e != nil {
			return e
		}
		if !ok {
			continue
		}
		if matched != "" {
			return config.ErrMissing
		}
		matched = key
	}
	outcome := Classify(result.Status, matched)
	if _, explicit := a.Outcomes["success"]; explicit && matched == "" {
		outcome = "application_error"
	}
	if matched == "" && outcome != "success" {
		result.Outcome = outcome
		return nil
	}
	counters := map[string]float64{}
	for key, operations := range a.Outcomes[outcome].Metrics {
		for op, v := range operations {
			if s, ok := v.(string); ok {
				var e error
				v, e = config.Response(s, data)
				if e != nil {
					return e
				}
			}
			delta, e := metrics.Delta(op, v)
			if e != nil {
				return e
			}
			counters[key] += delta
		}
	}
	changed, err := config.Apply(a, outcome, u.Vars, data)
	if err != nil {
		return err
	}
	result.VarsChanged = changed
	result.Success = outcome == "success"
	result.Rejected = !result.Success
	result.Outcome, result.Metrics = outcome, counters
	return nil
}

func retryAfter(s string) time.Duration {
	if n, e := strconv.ParseUint(s, 10, 33); e == nil {
		return time.Duration(n) * time.Second
	}
	if d, e := http.ParseTime(s); e == nil {
		return max(0, time.Until(d))
	}
	return 0
}

type reply struct {
	result Result
	resp   *http.Response
	data   map[string]any
}

type InFlightKey struct{}

// RequestObserverKey lets the bundled demo correlate parallel requests independently.
type RequestObserverKey struct{}
type RequestObserver func(*http.Request, *User, string) func()

// Only the network and JSON decoding run concurrently. The visitor has one owner.
func fetch(client *http.Client, req *http.Request, u *User, name string) reply {
	observe, _ := req.Context().Value(RequestObserverKey{}).(RequestObserver)
	if observe != nil {
		defer observe(req, u, name)()
	}
	if n, ok := req.Context().Value(InFlightKey{}).(*atomic.Int64); ok {
		n.Add(1)
		defer n.Add(-1)
	}
	start := time.Now()
	resp, err := client.Do(req)
	r := reply{resp: resp, result: Result{Outcome: "network_error", Elapsed: time.Since(start)}}
	if err != nil {
		return r
	}
	defer resp.Body.Close()
	resp.Request = req
	r.result.Status = resp.StatusCode
	r.result.RetryAfter = retryAfter(resp.Header.Get("Retry-After"))
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	// Keep the API result separate from the bundled demo's HTML page.
	if observe != nil && resp.StatusCode == http.StatusSeeOther && resp.Header.Get("Location") == "/maintenance" {
		page, e := http.NewRequestWithContext(req.Context(), http.MethodGet, req.URL.Scheme+"://"+req.URL.Host+"/maintenance", nil)
		if e == nil {
			defer observe(page, u, name)()
			if notice, e := client.Do(page); e == nil {
				io.Copy(io.Discard, io.LimitReader(notice.Body, limit))
				notice.Body.Close()
			}
		}
	}
	r.result.Elapsed = time.Since(start)
	if err == nil {
		r.result.Outcome = "invalid_response"
		if len(body) <= limit && (len(body) == 0 || config.DecodeJSON(body, &r.data) == nil && r.data != nil) {
			r.result.Outcome = ""
		}
	}
	return r
}

func (r reply) apply(c *config.Config, u *User, name string, a config.Action) Result {
	result := r.result
	if result.Outcome == "" && evaluate(c, a, u, r.data, &result) != nil {
		result.Outcome = "invalid_response"
	}
	u.updateAuth(a, name, result, r.data, r.resp)
	return result
}

func page(c *config.Config, u *User, name string, actions []config.Action, requests []*http.Request, client *http.Client) Result {
	replies := make([]reply, len(requests))
	start := time.Now()
	var wg sync.WaitGroup
	// Bound the concurrent connections opened by a single visitor.
	for worker := range min(8, len(requests)) {
		wg.Go(func() {
			for i := worker; i < len(requests); i += 8 {
				replies[i] = fetch(client, requests[i], u, name)
			}
		})
	}
	wg.Wait()
	result := Result{Success: true, Outcome: "success", Elapsed: time.Since(start), Metrics: map[string]float64{}}
	for i, r := range replies {
		child := r.apply(c, u, name, actions[i])
		path, _, _ := strings.Cut(actions[i].Path, "?")
		result.Requests = append(result.Requests, metrics.Request{Method: actions[i].Method, Endpoint: path, Duration: child.Elapsed, Outcome: child.Outcome, Status: child.Status, Rejected: child.Rejected, Counters: child.Metrics})
		result.RetryAfter = max(result.RetryAfter, child.RetryAfter)
		result.VarsChanged = result.VarsChanged || child.VarsChanged
		for key, value := range child.Metrics {
			result.Metrics[key] += value
		}
		if !child.Success && (result.Success || result.Rejected && !child.Rejected) {
			result.Success, result.Rejected, result.Outcome, result.Status = false, child.Rejected, child.Outcome, child.Status
		}
	}
	return result
}

func thinkTime(z, impulsiveness, attention float64, b *config.Behavior, t *config.ThinkTime) time.Duration {
	median, spread := b.ThinkMedian, b.ThinkSpread
	if t != nil {
		if t.Median != nil {
			median = *t.Median
		}
		if t.Spread != nil {
			spread = *t.Spread
		}
	}
	seconds := median.Seconds() * math.Exp(spread*z) * (1.5 - impulsiveness) * (2 - attention)
	return time.Duration(min(60, max(.25, seconds)) * float64(time.Second))
}

func Step(ctx context.Context, c *config.Config, u *User, name string, client *http.Client) (Result, error) {
	if u.LastStep.IsZero() {
		u.LastStep = time.Now().In(c.Zone)
	}
	if name == "wait" {
		return Result{Outcome: "wait", Success: true, Delay: 5*time.Minute + u.jitter(10*time.Minute)}, nil
	}
	if name == "wake" {
		u.VisitStart = u.LastStep
		u.Active = true
		return Result{Outcome: name, Success: true, Delay: time.Second}, nil
	}
	if name == "leave" {
		return Result{Outcome: name, Success: true, Delay: u.nextVisit(c, false, u.LastStep)}, nil
	}
	step, _ := u.Position(c, name)
	a := RequestAction(c, name, step)
	u.expire(time.Now())
	result := Result{Outcome: "invalid_request", Delay: time.Second}
	if step > 0 {
		defer func() {
			if !result.Success {
				u.stopSequence()
				u.Last, u.History[name] = name, u.LastStep
			}
		}()
	}
	if a.Method == "" && len(a.Parallel) == 0 || u.Blocked[name] || a.Auth && u.Token == "" && len(u.Cookies) == 0 {
		return result, nil
	}
	actions := a.Parallel
	if len(actions) == 0 {
		actions = []config.Action{a}
	}
	requests := make([]*http.Request, len(actions))
	for i, child := range actions {
		req, err := request(ctx, c, u, name, child)
		if err != nil {
			u.Pending = ""
			u.Frustration += .5
			return result, nil
		}
		if a.Auth && u.Token == "" && req.Header.Get("Cookie") == "" {
			u.Cookies = nil
			u.Pending = name
			return result, nil
		}
		requests[i] = req
	}
	if client == nil {
		client = http.DefaultClient
	}
	local := *client
	local.Jar = nil
	if local.Timeout <= 0 {
		local.Timeout = 15 * time.Second
	}
	local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if u.Pending == name {
		u.Pending = ""
	}
	var data map[string]any
	if len(a.Parallel) > 0 {
		result = page(c, u, name, actions, requests, &local)
	} else {
		r := fetch(&local, requests[0], u, name)
		data = r.data
		result = r.apply(c, u, name, a)
	}
	if !result.Success && !result.Rejected && IsWrite(a) && (result.Outcome == "network_error" || result.Outcome == "invalid_response" && result.Status/100 == 2) {
		u.Block(name)
	}
	if result.Success && u.advance(c, name, a, result.Elapsed) {
		result.Delay = 0
		return result, nil
	}
	// Auth requests and a pending authentication retry have no final action outcome.
	category := c.Actions[name].Category
	if category != "" && u.Pending != name {
		u.learn(category, result.Success, c.Model().LearningRate)
	}
	if result.Success && name == u.Goal {
		u.Goal = ""
	}
	u.Last = name
	u.History[name] = u.LastStep
	u.Fatigue += .03
	attention := 1.0
	if v := c.RoutineAt(u.LastStep, u.Persona, u.Seed).Attention; v != nil {
		attention = *v
	}
	timing := a.ThinkTime
	if step > 0 {
		timing = c.Actions[name].ThinkTime
	}
	rng := u.rng()
	defer draws.Put(rng)
	result.Delay = thinkTime(rng.NormFloat64(), u.trait("impulsiveness"), attention, c.Model(), timing)
	if result.Success && timing != nil && timing.From != "" {
		result.Delay += timing.Extra(data)
	}
	patience := u.trait("patience")
	expected := 1 + 5*patience
	u.Frustration += .2 * math.Log1p(result.Elapsed.Seconds()/expected)
	if !result.Success {
		u.Frustration += .6 - .4*patience
	}
	if !result.Success || result.Elapsed > time.Duration(expected*float64(time.Second)) {
		result.Delay += time.Duration(u.Frustration * 10 * float64(time.Second))
		if a.OnError == "leave" {
			u.Reason = "Left after a slow or failed action"
			result.Delay = u.nextVisit(c, false, u.LastStep)
		}
		if a.OnError == "wait" {
			result.Delay += time.Minute
		}
	}
	return result, nil
}
