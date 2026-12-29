package simulation

import (
	"net/http"
	"testing"
	"time"

	"entropy/internal/config"
)

func TestSequencePartialFailure(t *testing.T) {
	c, err := config.Load("../../examples/sequence/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := NewUser(c, 1, 42)
	u.Active = true
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	calls := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(201, `{"id":5}`), nil
		}
		return response(503, "{}"), nil
	})}
	for range 2 {
		name := Choose(c, &u, now)
		if name != "reports.publish" {
			t.Fatal(name)
		}
		Step(t.Context(), c, &u, name, client)
	}
	if u.Rewards["general"] != -.3 {
		t.Fatal(u.Rewards)
	}
	if calls != 2 || !u.Blocked["reports.publish"] || u.Sequence != nil || Choose(c, &u, now) != "leave" {
		t.Fatal("partial write was not blocked")
	}
}

func TestStandaloneRepeat(t *testing.T) {
	n := 3
	c := &config.Config{Zone: time.UTC, BaseURL: "http://localhost", Actions: map[string]config.Action{"feed.read": {Method: "GET", Path: "/feed", Category: "consumption", Repeat: &n, Weight: 1, Once: "day"}}}
	u, _ := NewUser(c, 1, 42)
	u.Active = true
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) { return response(200, "{}"), nil })}
	for i := 1; i <= n; i++ {
		name := Choose(c, &u, now)
		if _, iteration := u.Position(c, name); iteration != i {
			t.Fatal(name, iteration)
		}
		res, _ := Step(t.Context(), c, &u, name, client)
		if !res.Success {
			t.Fatal(res)
		}
	}
	if u.Rewards["consumption"] != .3 {
		t.Fatal(u.Rewards)
	}
	if u.Sequence != nil || Choose(c, &u, now) != "leave" {
		t.Fatal("repeat continued past limit")
	}
}
