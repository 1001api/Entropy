package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

func TestCrashRecovery(t *testing.T) {
	if name := os.Getenv("ENTROPY_CRASH_TEST_CHILD"); name != "" {
		if err := run(t.Context(), []string{"--config", os.Getenv("ENTROPY_CRASH_TEST_PATH"), "--world", name, "--duration", "2m"}); err != nil {
			t.Fatal(err)
		}
		return
	}
	name := "local"
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	accepted := make(chan struct{}, 1)
	release := make(chan struct{})
	var calls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/buy" {
			t.Error("unexpected request")
			return
		}
		if calls.Add(1) == 1 {
			accepted <- struct{}{}
		}
		<-release
		w.WriteHeader(http.StatusCreated)
	}))
	defer target.Close()
	defer close(release)
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	check(os.WriteFile(path, []byte(fmt.Sprintf(`base_url: %s
database: {path: .entropy}
population: {size: 1}
simulation: {timezone: Asia/Jakarta, time_scale: 60}
features: {shop: {actions: {buy: {method: POST, path: /buy, weight: 1000000}}}}
`, target.URL)), 0600))
	c, err := config.Load(path)
	check(err)
	local, err := store.OpenLocal(c.Database.Path, name, true, false)
	check(err)
	now := time.Now()
	noon := time.Date(2026, 3, 1, 12, 0, 0, 0, c.Zone)
	var user *store.LocalUser
	_, err = local.Prepare(ctx, c, store.World{Wall: now, Virtual: noon, Seed: 94}, func(u *store.LocalUser, _ *store.Intent) { user = u })
	check(err)
	user.User.Active = true
	user.User.LastStep = noon
	user.Generation++
	user.Due = now.Add(time.Second)
	check(local.Save(store.LocalResult{User: user, Event: metrics.Event{UserID: 1, Generation: 1, Wall: now, Virtual: noon, Action: "wake"}}))
	check(local.Close())
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCrashRecovery$")
	child.Env = append(os.Environ(), "ENTROPY_CRASH_TEST_CHILD="+name, "ENTROPY_CRASH_TEST_PATH="+path)
	check(child.Start())
	stop := sync.OnceFunc(func() { _ = child.Process.Kill(); _ = child.Wait() })
	defer stop()
	select {
	case <-accepted:
		stop()
	case <-ctx.Done():
		t.Fatal("purchase not received")
	}
	args := []string{"--config", path, "--world", name}
	check(run(ctx, append(args, "--duration", "500ms")))
	local, err = store.OpenLocal(c.Database.Path, name, false, false)
	check(err)
	saved, err := local.User(1)
	check(err)
	pending, err := local.Pending(1)
	check(err)
	check(local.Close())
	if calls.Load() != 1 || pending != nil || !saved.User.Blocked["shop.buy"] {
		t.Fatal("unsafe purchase recovery")
	}
	unblockArgs := append(args, "--user", "1", "--action", "shop.buy")
	check(unblock(ctx, unblockArgs))
	if unblock(ctx, unblockArgs) == nil {
		t.Fatal("action still blocked")
	}
	check(reconcile(ctx, args))
}
