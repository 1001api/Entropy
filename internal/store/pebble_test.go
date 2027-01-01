package store

import (
	"context"
	"os"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
)

func TestLocalResume(t *testing.T) {
	root := t.TempDir()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func() *Local {
		db, err := OpenLocal(root, "../shop", true, false)
		check(err)
		return db
	}
	db := open()
	if other, err := OpenLocal(root, "../shop", false, false); err == nil {
		other.Close()
		t.Fatal("second owner")
	}
	c := &config.Config{Size: 2, Zone: time.UTC, Scale: 10, BaseURL: "http://localhost", Actions: map[string]config.Action{"shop.buy": {Method: "POST", Path: "/buy", Idempotent: true}}}
	now := time.Now()
	noon := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	var visitor *LocalUser
	var intent *Intent
	prepare := func() {
		count := 0
		w, err := db.Prepare(t.Context(), c, World{Seed: 94, Wall: now, Virtual: noon}, func(u *LocalUser, i *Intent) {
			count++
			if u.User.ID == 1 {
				visitor, intent = u, i
			}
		})
		check(err)
		if count != c.Size || w.Seed != 94 {
			t.Fatal("incorrect population or seed")
		}
	}
	prepare()
	visitor.User.Active = true
	visitor.User.LastStep = noon
	visitor.User.Rewards = map[string]float64{"transaction": -.3}
	visitor.Generation++
	check(db.Save(LocalResult{User: visitor, Event: metrics.Event{UserID: 1, Generation: 1, Action: "wake", Wall: now, Virtual: noon}}))
	step := Step{User: visitor.User, Event: metrics.Event{UserID: 1, Action: "shop.buy", Generation: 2}}
	check(db.BeginWrite(c, &step))
	check(db.Close())
	db = open()
	defer db.Close()
	c.Size = 1
	prepare()
	if visitor.User.Rewards["transaction"] != -.3 {
		t.Fatal("lost category reward on resume")
	}
	if intent == nil || !intent.Matches(c, "shop.buy") || intent.Key != step.User.IdempotencyKey || db.OpenSessions.Load() != 1 {
		t.Fatal("missing replay key or session")
	}
	dormant, err := db.User(2)
	check(err)
	if dormant.Enabled {
		t.Fatal("visitor still enabled")
	}
	c.Size = 2
	c.BaseURL = "http://other"
	prepare()
	if intent != nil || !visitor.User.Blocked["shop.buy"] {
		t.Fatal("replayed after host change")
	}
	restored, err := db.User(2)
	check(err)
	if !restored.Enabled || restored.User.Seed != dormant.User.Seed {
		t.Fatal("identity changed")
	}
	activity, err := db.Activity()
	check(err)
	if activity.Total != 2 || activity.Actions["wake"] != 1 || activity.Actions["shop.buy"] != 1 {
		t.Fatal(activity)
	}
	check(db.Reconcile(t.Context()))
	u, err := db.User(1)
	check(err)
	if u.Session != 0 || u.User.Active || len(u.User.Blocked) > 0 || len(u.User.Rewards) > 0 {
		t.Fatal("incomplete reset")
	}
	check(db.Prune(t.Context(), now.Add(7*time.Hour)))
	it, err := db.DB.NewIter(nil)
	check(err)
	defer it.Close()
	for ok := it.First(); ok; ok = it.Next() {
		if it.Key()[0] == 'e' || it.Key()[0] == 's' {
			t.Fatal("expired record")
		}
	}
	check(it.Error())
}

func TestFreezeResumeClockAndDue(t *testing.T) {
	db, err := OpenLocal(t.TempDir(), "pause", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 1, Zone: time.UTC, Scale: 2, BaseURL: "http://localhost", Actions: map[string]config.Action{"p.get": {Method: "GET", Path: "/"}}}
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	if _, err = db.Prepare(t.Context(), c, World{Seed: 1, Wall: start, Virtual: start}, func(*LocalUser, *Intent) {}); err != nil {
		t.Fatal(err)
	}
	freeze := start.Add(10 * time.Second)
	user, err := db.User(1)
	if err != nil {
		t.Fatal(err)
	}
	user.Due = freeze.Add(30 * time.Second)
	b := db.DB.NewBatch()
	if err = put(b, userKey("u", 1), &user); err == nil {
		err = b.Commit(nil)
	}
	b.Close()
	if err != nil {
		t.Fatal(err)
	}
	db.Freeze(freeze)
	w, _, _ := db.DashboardState()
	if w.Scale != 0 || !w.At(freeze.Add(time.Hour)).Equal(w.Virtual) {
		t.Fatal("dashboard clock did not freeze", w)
	}
	resume := freeze.Add(time.Hour)
	db.ResumeAt(resume)
	got, err := db.Prepare(t.Context(), c, w, func(*LocalUser, *Intent) {})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Virtual.Equal(w.Virtual) {
		t.Fatalf("virtual clock advanced during pause: %v != %v", got.Virtual, w.Virtual)
	}
	user, err = db.User(1)
	if err != nil || !user.Due.Equal(resume.Add(30*time.Second)) {
		t.Fatalf("due time did not shift by pause: %v %v", user.Due, err)
	}
	db.Freeze(resume)
	db.SkipAt(resume.Add(time.Minute))
	next, err := db.Prepare(t.Context(), c, World{}, func(*LocalUser, *Intent) {})
	if err != nil {
		t.Fatal(err)
	}
	due, err := db.User(1)
	if err != nil || !next.Virtual.Equal(got.Virtual.Add(time.Minute)) || !due.Due.Equal(next.Wall) || due.User.Draw != user.User.Draw {
		t.Fatalf("skip advanced past decision or consumed a draw: %v %v %v", next, due.Due, err)
	}
}

func TestLocalTemporary(t *testing.T) {
	root := t.TempDir()
	db, err := OpenLocal(root, "demo", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}

func TestHistoryUpgrade(t *testing.T) {
	db, err := OpenLocal(t.TempDir(), "old", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	b := db.DB.NewBatch()
	defer b.Close()
	now := time.Now()
	if err = put(b, []byte("meta"), localMeta{World: World{Wall: now, Virtual: now, Scale: 1}, Version: 1}); err != nil {
		t.Fatal(err)
	}
	event := metrics.Event{UserID: 1, Generation: 1, Action: "visit.read", Wall: now}
	if err = put(b, []byte("e/00000000000000000001/1/1"), event); err != nil {
		t.Fatal(err)
	}
	if err = b.Commit(nil); err != nil {
		t.Fatal(err)
	}
	_, err = db.Prepare(t.Context(), &config.Config{Zone: time.UTC, Scale: 1}, World{}, func(*LocalUser, *Intent) {})
	if err != nil {
		t.Fatal(err)
	}
	a, err := db.Activity()
	if err != nil || a.Total != 1 || a.Actions[event.Action] != 1 {
		t.Fatal(err, a)
	}
	var got metrics.Event
	if err = db.get(historyKey(event), &got); err != nil || got.Action != event.Action {
		t.Fatal(err, got)
	}
}

func TestAtomicReset(t *testing.T) {
	db, err := OpenLocal(t.TempDir(), "reset", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 1, Zone: time.UTC, Scale: 1}
	var visitor *LocalUser
	schedule := func(u *LocalUser, _ *Intent) { visitor = u }
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err != nil {
		t.Fatal(err)
	}
	visitor.User.Active = true
	e := metrics.Event{UserID: 1, Generation: 1, Action: "wake", Wall: time.Now()}
	if err := db.Save(LocalResult{User: visitor, Event: e}); err != nil {
		t.Fatal(err)
	}
	db.Runtime.samples = []Sample{{At: e.Wall}}
	db.ResetOnStart()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := db.Prepare(ctx, c, World{}, schedule); err == nil {
		t.Fatal("canceled reset succeeded")
	}
	if a, err := db.Activity(); err != nil || a.Total != 1 {
		t.Fatal("canceled reset lost activity", err)
	}
	db.ResetOnStart()
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err != nil {
		t.Fatal(err)
	}
	if a, err := db.Activity(); err != nil || a.Total != 0 || db.OpenSessions.Load() != 0 || len(db.Runtime.samples) != 0 {
		t.Fatal("reset retained activity", err)
	}
	it, err := db.DB.NewIter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()
	for ok := it.First(); ok; ok = it.Next() {
		switch string(it.Key()) {
		case "meta", "activity", string(userKey("u", 1)):
		default:
			t.Fatalf("reset retained %q", it.Key())
		}
	}
	if err := it.Error(); err != nil {
		t.Fatal(err)
	}
}

func TestInterruptedPopulation(t *testing.T) {
	root := t.TempDir()
	db, err := OpenLocal(root, "staging", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	c := &config.Config{Size: 2, Zone: time.UTC, Scale: 1}
	schedule := func(*LocalUser, *Intent) {}
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err != nil {
		t.Fatal(err)
	}
	first, err := db.User(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []int64{3, 4100, 1} {
		c.Size = 4101
		ctx, cancel := context.WithCancel(t.Context())
		_, err := db.Prepare(ctx, c, World{}, func(u *LocalUser, _ *Intent) {
			if u.User.ID == at {
				cancel()
			}
		})
		cancel()
		if err != context.Canceled {
			t.Fatal(err)
		}
		if _, err := db.User(3); err == nil {
			t.Fatal("published partial growth")
		}
		u, err := db.User(1)
		if err != nil || u.Generation != first.Generation {
			t.Fatal("changed committed visitor", err)
		}
	}
	// Simulate a crash after closing a staged SST but before ingestion.
	staged := population{dir: db.staging}
	first.Generation++
	if err := staged.user(&first); err != nil {
		t.Fatal(err)
	}
	if err := staged.finish(); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenLocal(root, "staging", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(staged.dir); !os.IsNotExist(err) {
		t.Fatal("orphan staging files", err)
	}
	c.Size = 4
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err != nil {
		t.Fatal(err)
	}
	if u, err := db.User(1); err != nil || u.Generation != first.Generation {
		t.Fatal("unexpected generation", err)
	}
	if err := db.Reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
	if u, err := db.User(4); err != nil || u.Generation != 2 {
		t.Fatal("incomplete reconcile", err)
	}
}

func TestPopulationStorageFailure(t *testing.T) {
	db, err := OpenLocal(t.TempDir(), "failure", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 1, Scale: 1, Zone: time.UTC}
	schedule := func(*LocalUser, *Intent) {}
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err != nil {
		t.Fatal(err)
	}
	// A regular file in the staging path forces a real filesystem error.
	if err := os.WriteFile(db.staging, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err == nil {
		t.Fatal("ignored storage failure")
	}
	if u, err := db.User(1); err != nil || u.Generation != 1 {
		t.Fatal("changed visitor after failure", err)
	}
	if err := db.DB.Delete(userKey("u", 1), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Prepare(t.Context(), c, World{}, schedule); err == nil {
		t.Fatal("accepted missing visitor")
	}
}

func TestScheduleRelease(t *testing.T) {
	db := Local{schedule: newSchedule(2 * pageSize), shared: make([]bool, 2)}
	_, _, a, _ := db.Schedule()
	_, _, b, _ := db.Schedule()
	a.Release()
	db.Processing(1)
	if b.At(0).Processing {
		t.Fatal("changed shared page")
	}
	b.Release()
	page := &db.schedule.pages[1][0]
	db.Processing(pageSize + 1)
	if page != &db.schedule.pages[1][0] || !page.Processing {
		t.Fatal("copied unshared page")
	}
}
