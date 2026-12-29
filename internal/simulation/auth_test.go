package simulation

import (
	"context"
	"entropy/internal/config"
	"net/http"
	"testing"
	"time"
)

func TestAuthDecision(t *testing.T) {
	if AuthDecision(false, false, false, "orders.buy") != "register" || AuthDecision(true, false, false, "orders.buy") != "login" || AuthDecision(true, false, true, "orders.buy") != "refresh" {
		t.Fatal("onboarding")
	}
	c := &config.Config{BaseURL: "http://localhost", Zone: time.UTC, Imported: []map[string]any{{"email": "imported"}}, Auth: map[string]config.Action{
		"login": {Method: "POST", Path: "/login"}, "refresh": {Method: "POST", Path: "/refresh"}, "register": {Method: "POST", Path: "/register"}},
		Actions: map[string]config.Action{"x.buy": {Category: "transaction", Auth: true, Weight: 100, Method: "GET", Path: "/buy"}}}
	a, _ := NewUser(c, 1, 9)
	b, _ := NewUser(c, 2, 9)
	if !a.Registered || b.Registered {
		t.Fatal("import")
	}
	a.Active = true
	a.Pending = "x.buy"
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	calls := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			resp := response(200, `{"token":"A","refresh_token":"refresh"}`)
			resp.Header.Set("Set-Cookie", "sid=A; Path=/; Max-Age=30")
			return resp, nil
		case 2:
			if r.Header.Get("Authorization") != "Bearer A" || r.Header.Get("Cookie") != "sid=A" {
				t.Error("credentials")
			}
			return response(401, "{}"), nil
		case 3:
			return response(403, "{}"), nil
		default:
			if r.Header.Get("Authorization")+r.Header.Get("Cookie") != "" {
				t.Fatal("shared credentials")
			}
			return response(201, "{}"), nil
		}
	})}
	for i, name := range []string{"login", "x.buy", "refresh", "login"} {
		if got := Choose(c, &a, now); got != name {
			t.Fatalf("want %s got %s", name, got)
		}
		if i < 3 {
			Step(context.Background(), c, &a, name, client)
		}
	}
	Step(context.Background(), c, &b, "register", client)
	if len(a.Rewards) != 0 || len(b.Rewards) != 0 {
		t.Fatal(a.Rewards, b.Rewards)
	}
	if calls != 4 || !b.Registered {
		t.Fatal(calls)
	}
	delete(c.Actions, "x.buy")
	if Choose(c, &a, now) != "leave" || a.Pending != "" {
		t.Fatal("invalid pending")
	}
}

func TestExpiry(t *testing.T) {
	c := &config.Config{BaseURL: "https://localhost", Zone: time.UTC, Auth: map[string]config.Action{"refresh": {Method: "POST", Path: "/refresh"}}}
	u, _ := NewUser(c, 1, 11)
	now := time.Now()
	u.Cookies = []*http.Cookie{{Name: "k", Value: "v", Expires: now}}
	u.Token, u.Refresh, u.Expires = "old", "r", now
	u.expire(now)
	if len(u.Cookies) != 0 || u.Token != "" {
		t.Fatal("expiry")
	}
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer r" {
			t.Error("refresh token")
		}
		return response(200, `{"token":"new","refresh_token":"next","expires_in":60}`), nil
	})}
	Step(context.Background(), c, &u, "refresh", client)
	if u.Token != "new" || u.Refresh != "next" || !u.Expires.After(now) {
		t.Fatal("rotation")
	}
}

func TestShop(t *testing.T) {
	c, err := config.Load("../../examples/shop/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewUser(c, 4, 91)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		switch r.URL.Path {
		case "/products":
			return response(200, `{"data":[{"id":7}]}`), nil
		case "/products/7":
			return response(200, `{"data":{"id":7,"cart":{"id":4,"count":1,"total":10},"address":{"id":5},"balance":12}}`), nil
		case "/register":
			return response(201, `{}`), nil
		case "/login":
			return response(200, `{"token":"shop"}`), nil
		case "/orders":
			if r.Header.Get("Authorization") != "Bearer shop" {
				t.Fatal("unauthenticated order")
			}
			return response(201, `{"data":{"id":3,"total":10}}`), nil
		}
		t.Fatal(r.URL.Path)
		return nil, nil
	})}
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, c.Zone)
	for range 30 {
		name := Choose(c, &u, now)
		before := calls
		res, err := Step(context.Background(), c, &u, name, client)
		if err != nil || !res.Success || calls-before > 1 {
			t.Fatal(name, res.Outcome, err)
		}
		now = now.Add(res.Delay)
		if name == "orders.checkout" {
			if res.Metrics["orders"] != 1 || res.Metrics["revenue"] != 10 {
				t.Fatal("order metrics")
			}
			if !u.Registered {
				t.Fatal("unregistered")
			}
			if _, err := config.Resolve("$memory.last_order", u.Vars); err != nil {
				t.Fatal(err)
			}
			Step(context.Background(), c, &u, "leave", client)
			if len(u.Vars["session"].(map[string]any)) != 0 || !u.Registered {
				t.Fatal("session cleanup")
			}
			return
		}
	}
	t.Fatal("no checkout")
}
