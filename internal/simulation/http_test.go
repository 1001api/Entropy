package simulation

import (
	"context"
	"encoding/json"
	"entropy/internal/config"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestClassify(t *testing.T) {
	if Classify(422, "insufficient_balance") != "insufficient_balance" || Classify(500, "") != "application_error" || Classify(302, "") != "application_error" {
		t.Fatal("classification")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}

func TestJourney(t *testing.T) {
	c := &config.Config{BaseURL: "http://localhost", Zone: time.UTC, Actions: map[string]config.Action{
		"p.list":   {Path: "/products", Method: "GET", Capture: map[string]string{"session.products": "$.data[*].id"}},
		"p.detail": {Path: "/products/${session.products.random}", Method: "GET", Capture: map[string]string{"session.cart": "$.data"}},
		"p.buy":    {Path: "/orders", Method: "POST", Body: map[string]any{"id": "$session.cart.id"}, Outcomes: map[string]config.Outcome{"success": {Status: 201, Clear: []string{"session.cart"}}, "rejected": {Status: 422, When: map[string]any{"$.code": map[string]any{"eq": "empty"}}}}},
	}}
	u, _ := NewUser(c, 1, 9)
	for _, s := range []struct {
		name, path string
		status     int
		body, want string
	}{
		{"p.list", "/products", 200, `{"data":[{"id":7}]}`, "success"},
		{"p.detail", "/products/7", 200, `{"data":{"id":7}}`, "success"},
		{"p.buy", "/orders", 422, `{"code":"empty"}`, "rejected"},
		{"p.buy", "/orders", 422, `{`, "invalid_response"},
		{"p.buy", "/orders", 201, `{}`, "success"},
	} {
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != s.path {
				t.Error(r.URL.Path)
			}
			if r.Method == "POST" {
				b, _ := io.ReadAll(r.Body)
				if string(b) != `{"id":7}` {
					t.Error("cart lost")
				}
			}
			return response(s.status, s.body), nil
		})}
		result, e := Step(context.Background(), c, &u, s.name, client)
		if e != nil || result.Outcome != s.want || result.VarsChanged != (s.want == "success") {
			t.Fatal(s.name, result, e)
		}
	}
	if _, e := config.Resolve("$session.cart", u.Vars); e == nil {
		t.Fatal("cart retained")
	}
}

func TestTransport(t *testing.T) {
	c := &config.Config{BaseURL: "http://localhost", Zone: time.UTC, Actions: map[string]config.Action{"x": {Path: "/x", Method: "GET"}}}
	u, _ := NewUser(c, 1, 11)
	for _, code := range []int{0, 1, 302, 429, 503} {
		calls := 0
		client := &http.Client{Timeout: 20 * time.Millisecond, Transport: transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if code == 0 {
				return nil, io.EOF
			}
			if code == 1 {
				<-r.Context().Done()
				return nil, r.Context().Err()
			}
			resp := response(code, "{}")
			resp.Header.Set("Retry-After", "12")
			resp.Header.Set("Location", "https://example.invalid")
			return resp, nil
		})}
		res, err := Step(context.Background(), c, &u, "x", client)
		if calls != 1 || err != nil || res.Success || code <= 1 && res.Outcome != "network_error" || code > 1 && (res.RetryAfter != 12*time.Second || res.Outcome != "application_error") {
			t.Error(code, res, err, calls)
		}
	}
}

func TestUncertain(t *testing.T) {
	c := &config.Config{BaseURL: "http://localhost", Zone: time.UTC, Actions: map[string]config.Action{"x": {Path: "/x", Method: "POST"}}}
	u, _ := NewUser(c, 1, 11)
	calls := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) { calls++; return nil, io.EOF })}
	for range 2 {
		Step(context.Background(), c, &u, "x", client)
	}
	if calls != 1 || !u.Blocked["x"] {
		t.Fatal("repeated write")
	}
	u.Reconcile()
	c.BaseURL = "https://example.invalid"
	Step(context.Background(), c, &u, "x", client)
	if calls != 1 || u.Blocked["x"] {
		t.Fatal("origin or reconcile")
	}
}

func TestLargeID(t *testing.T) {
	c := &config.Config{BaseURL: "http://localhost", Zone: time.UTC, Actions: map[string]config.Action{"item.get": {Method: "GET", Path: "/item", Capture: map[string]string{"session.id": "$.id"}}}}
	u, _ := NewUser(c, 1, 1)
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(200, `{"id":9007199254740993}`), nil })}
	res, err := Step(t.Context(), c, &u, "item.get", client)
	if err != nil || !res.Success {
		t.Fatal(res, err)
	}
	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	var saved User
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	path, err := config.Resolve("/items/${session.id}", saved.Vars)
	if err != nil || path != "/items/9007199254740993" {
		t.Fatal(path, err)
	}
}

func TestLatencyFeedback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := visitMenu(t, 1)
		a := c.Actions["menu.a"]
		a.OnError = "wait"
		c.Actions["menu.a"] = a
		feedback := func(d time.Duration, status int, patience float64) float64 {
			u, err := NewUser(c, 1, 94)
			if err != nil {
				t.Fatal(err)
			}
			u.Vars["traits"].(map[string]any)["patience"] = patience
			client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
				time.Sleep(d)
				return response(status, "{}"), nil
			})}
			r, err := Step(t.Context(), c, &u, "menu.a", client)
			if err != nil || (r.Delay >= time.Minute) != (status != 200 || d.Seconds() > 1+5*patience) {
				t.Fatal(r, err)
			}
			return u.Frustration
		}
		const threshold = 3500 * time.Millisecond
		at := feedback(threshold, 200, .5)
		above := feedback(threshold+time.Millisecond, 200, .5)
		if math.Abs(at-.2*math.Ln2) > 1e-12 || above <= at || above-at > .0001 {
			t.Fatal(at, above)
		}
		if math.Abs(feedback(threshold, 503, .5)-at-.4) > 1e-12 || feedback(threshold, 503, 1) >= feedback(threshold, 503, 0) {
			t.Fatal("failure or patience adjustment")
		}
	})
}

func TestRejectedGoal(t *testing.T) {
	c := visitMenu(t, 1)
	a := c.Actions["menu.a"]
	a.Outcomes = map[string]config.Outcome{"empty": {Status: 200}}
	c.Actions["menu.a"] = a
	u, err := NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	u.Goal = "menu.a"
	client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return response(200, "{}"), nil })}
	r, err := Step(t.Context(), c, &u, "menu.a", client)
	if err != nil || !r.Rejected || u.Goal != "menu.a" || u.Rewards["consumption"] != -.3 {
		t.Fatal(r, err, u.Goal, u.Rewards)
	}
	delete(a.Outcomes, "empty")
	r, err = Step(t.Context(), c, &u, "menu.a", client)
	if err != nil || !r.Success || u.Goal != "" || math.Abs(u.Rewards["consumption"]-.09) > 1e-12 {
		t.Fatal(r, err, u.Goal, u.Rewards)
	}
}
