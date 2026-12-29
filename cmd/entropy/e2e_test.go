package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/dashboard"
	"entropy/internal/jobs"
	"entropy/internal/store"
	"entropy/internal/testshop"
)

func TestJourney(t *testing.T) {
	path := testshop.New(t, func(n int64) bool { return n == 1 },
		"size: 10", "size: 1", "time_scale: 1", "time_scale: 60",
		"cooldown: 5m", "cooldown: 0s",
		"population:", "population:\n  personas: [{name: shopper, share: 1, arrival_spread: 1s, return_interval: 1m}]")
	o := options{path: path, world: "shop"}
	args := []string{"--config", path, "--world", o.world}
	var identity string
	var generation int64
	for round := range 2 {
		if round == 1 {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(path, []byte(strings.Replace(string(data), "size: 1", "size: 2", 1)), 0600); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		err := withWorld(o, true, func(c *config.Config, db *store.Local) error {
			worker, err := jobs.StartLocal(ctx, db, c, store.World{Seed: 94, Wall: time.Now(), Virtual: time.Date(2026, 3, 1, 12, 0, 0, 0, c.Zone)})
			if err != nil {
				return err
			}
			defer func() { cancel(); <-worker.Done }()
			if reconcile(ctx, args) == nil {
				t.Error("active world was not locked")
			}
			h := dashboard.LocalHandler(db, path)
			for round == 0 {
				select {
				case <-worker.Done:
					if worker.Err != nil {
						return worker.Err
					}
					return ctx.Err()
				case <-time.After(100 * time.Millisecond):
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest("GET", "/api/events", nil))
				var events []struct{ Action, Outcome string }
				if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
					return err
				}
				var bought, rejected, left bool
				for _, e := range events {
					bought = bought || e.Action == "orders.checkout" && e.Outcome == "success"
					rejected = rejected || e.Outcome == "insufficient_balance"
					left = left || e.Action == "leave"
				}
				if bought && rejected && left {
					break
				}
			}
			cancel()
			<-worker.Done
			if worker.Err != nil {
				return worker.Err
			}
			u, err := db.User(1)
			if err != nil {
				return err
			}
			email := u.User.Vars["user"].(map[string]any)["email"].(string)
			if db.Population != round+1 || u.Generation <= generation || round > 0 && identity != email {
				t.Error("incorrect population or restored identity")
			}
			identity, generation = email, u.Generation
			return nil
		})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := reconcile(t.Context(), args); err != nil {
			t.Fatal(err)
		}
	}
	err := withWorld(o, false, func(_ *config.Config, db *store.Local) error {
		saved, err := db.User(1)
		if err != nil {
			return err
		}
		u := saved.User
		if u.Registered || u.Token != "" || len(u.History) == 0 || u.Vars["user"].(map[string]any)["email"] != identity || len(u.Vars["memory"].(map[string]any)) != 0 {
			t.Error("bad reconciliation")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEphemeral(t *testing.T) {
	path := testshop.New(t, func(int64) bool { return false })
	if err := run(t.Context(), []string{"--config", path, "--ephemeral", "--duration", "300ms"}); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(c.Database.Path)
	if err != nil || len(entries) != 0 {
		t.Fatal("ephemeral cleanup", err)
	}
}
