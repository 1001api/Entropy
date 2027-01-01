package dashboard

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

func TestLocalDashboard(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "test", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var u *store.LocalUser
	_, err = db.Prepare(t.Context(), &config.Config{Size: 1, Scale: 1, Zone: time.UTC}, store.World{}, func(user *store.LocalUser, _ *store.Intent) { u = user })
	if err != nil {
		t.Fatal(err)
	}
	u.User.Token = "CANARY"
	u.User.Active = true
	u.User.Block("shop.buy")
	for i, action := range []string{"wake", "shop.buy", "shop.buy"} {
		e := metrics.Event{UserID: 1, Action: action, SessionID: u.Session, Generation: u.Generation, Wall: time.Date(2025, 12, 31, 17, i, 0, 0, time.UTC), Outcome: "success"}
		if i > 0 {
			e.Endpoint = "/buy?secret=CANARY"
			e.Duration = time.Millisecond * time.Duration(i)
			e.Counters = map[string]float64{"orders": 1}
		}
		if i == 2 {
			e.Outcome = "rejected"
			e.Rejected = true
		}
		u.Generation++
		if err := db.Save(store.LocalResult{User: u, Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	h := LocalHandler(db, "")
	for path, want := range map[string]string{
		"users?explore=1&state=Restricted&sort=Sessions": `"Sessions":1`,
		"users?explore=1&state=Idle":                     `"rows":[]`,
		"sessions?explore=1&state=Active":                `"Preview":["wake","shop.buy","shop.buy"]`,
		"sessions?explore=1&state=Failed":                `"rows":[]`,
		"users/1/events?explore=1&session=1&limit=1":     `"generation":1`,
		"users/1/events?explore=1&session=2":             `"rows":[]`,
		"events?explore=1&search=buy&limit=1":            `"more":true`,
		"overview":                                       `"requests":2`, "users/1": `"generation":4`, "users?offset=1": "[]", "blocked": `"action":"shop.buy"`, "sessions": `"session_id":1`,
		"events?limit=1": `"generation":3`, "users/1/events": `"action":"wake"`, "errors": "[]", "features": `"p95_ms":2`, "actions": `"rejection_rate":0.5`, "endpoints": `"label":"/buy"`, "metrics?grain=day": `"label":"2026-01-01T00:00:00+07:00"`, "metrics?grain=day&limit=1": `"orders":2`, "health": `"overdue":`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "CANARY") || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	if err := db.Prune(t.Context(), time.Now().Add(7*time.Hour)); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"overview": `"total":3`, "events": "[]", "users/1/events?offset=1&limit=1": `"generation":2`, "users/2/events": "[]"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), "CANARY") {
			t.Fatal(path, w.Body.String())
		}
	}
}

func TestLatestActionPerVisitor(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "visitors", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var users []*store.LocalUser
	_, err = db.Prepare(t.Context(), &config.Config{Size: 4, Scale: 1, Zone: time.UTC}, store.World{}, func(u *store.LocalUser, _ *store.Intent) { users = append(users, u) })
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	events := []struct {
		user   int
		action string
	}{{0, "leave"}, {1, "wake"}, {2, "wait"}, {3, "browse"}, {1, "browse"}}
	for i, event := range events {
		u := users[event.user]
		e := metrics.Event{UserID: u.User.ID, Generation: u.Generation, Action: event.action, Wall: now.Add(time.Duration(i-4) * 16 * time.Second)}
		if i == 4 {
			e.Requests = []metrics.Request{{Endpoint: "/a", Rejected: true, Duration: time.Millisecond}, {Endpoint: "/b", Outcome: "network_error", Duration: 2 * time.Millisecond}}
		}
		u.Generation++
		if err := db.Save(store.LocalResult{User: u, Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	data, err := (&dashboard{local: db}).getOverview(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Visitors []row
		Actions  json.RawMessage `json:"visitor_actions"`
		Requests int
		Lifetime store.Activity
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	a := got.Lifetime
	if a.Total != 5 || a.Actions["browse"] != 2 || len(a.Visitors) != 4 || a.Visitors[0].Action != "browse" || a.Requests != 2 || a.Errors != 1 || a.DurationMS != 3 {
		t.Fatal(a)
	}
	if len(got.Visitors) != 3 || got.Visitors[0]["action"] != "browse" || got.Requests != 2 || string(got.Actions) != `[{"action":"browse","users":2},{"action":"wait","users":1}]` {
		t.Fatal(string(data))
	}
}

func TestDashboardFilterScope(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "scope", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var u *store.LocalUser
	_, err = db.Prepare(t.Context(), &config.Config{Size: 1, Scale: 1, Zone: time.UTC}, store.World{}, func(v *store.LocalUser, _ *store.Intent) { u = v })
	if err != nil {
		t.Fatal(err)
	}
	u.User.Persona = "reader"
	u.User.Block("post")
	for _, age := range []time.Duration{2 * time.Minute, time.Second} {
		e := metrics.Event{UserID: 1, Generation: u.Generation, Wall: time.Now().Add(-age), Action: "read", Outcome: "error", Requests: []metrics.Request{
			{Method: "GET", Endpoint: "/a", Outcome: "success"}, {Method: "GET", Endpoint: "/b", Outcome: "error"},
		}}
		u.Generation++
		if err = db.Save(store.LocalResult{User: u, Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	h := LocalHandler(db, "")
	for path, want := range map[string]string{
		"users?explore=1&persona=reader&search=1":                          `"Requests":4,"Errors":2`,
		"events?explore=1&minutes=1&search=/B":                             `"Total":1,"Errors":1`,
		"events?explore=1&minutes=1&search=/c":                             `"rows":[]`,
		"actions?minutes=1&persona=reader&endpoint=GET+%2Fb&outcome=error": `"executions":1`,
		"actions?minutes=1&endpoint=GET+%2Fa&outcome=error":                "[]",
		"events?minutes=1&persona=other":                                   "[]",
		"errors?minutes=1&action=read":                                     `"endpoint":"/b"`,
		"endpoints?minutes=1&outcome=success":                              `"label":"GET /a"`,
		"health":                                                           `"restricted":1`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

func TestSchedule(t *testing.T) {
	now := time.Now().Add(-2 * time.Hour)
	for _, tc := range []struct {
		last, due time.Time
		want      string
	}{
		{now, now.Add(time.Minute), "Active"},
		{time.Time{}, now.Add(time.Hour), "Quiet"},
		{now, now.Add(-2 * time.Second), "Delayed"},
		{time.Time{}, now.Add(-time.Minute), "Stalled"},
		{now, time.Time{}, "Exhausted"},
	} {
		if got := heartbeat(now, tc.last, tc.due, 0); got != tc.want {
			t.Errorf("heartbeat %s want %s", got, tc.want)
		}
	}
	db, err := store.OpenLocal(t.TempDir(), "schedule", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 2, Zone: time.UTC, Scale: 1, Personas: []config.Persona{{Name: "commuter", Share: .5}}}
	_, err = db.Prepare(t.Context(), c, store.World{Wall: now, Virtual: time.Date(2026, 3, 2, 12, 0, 0, 0, c.Zone)}, func(*store.LocalUser, *store.Intent) {})
	if err != nil {
		t.Fatal(err)
	}
	db.Freeze(now)
	h := LocalHandler(db, "")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/schedule?minutes=60&persona=commuter&state=First+visit", nil))
	var body struct {
		Status                  string
		Now                     time.Time
		Total, Matches, Overdue int
		Future                  []int
		Rows                    []struct{ ID int }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, n := range body.Future {
		count += n
	}
	if body.Status != "Frozen" || !body.Now.Equal(now) || body.Overdue != 0 {
		t.Fatal("frozen deadlines aged while idle", w.Body.String())
	}
	if count != 2 || body.Total != 2 || body.Matches != 1 || len(body.Rows) != 1 || body.Rows[0].ID != 1 {
		t.Fatal(w.Body.String())
	}
}

func TestChurnedSchedule(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "test", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 1, Scale: 1, Zone: time.UTC}
	var u *store.LocalUser
	prepare := func() {
		_, err = db.Prepare(t.Context(), c, store.World{}, func(user *store.LocalUser, _ *store.Intent) { u = user })
		if err != nil {
			t.Fatal(err)
		}
	}
	prepare()
	u.User.Churned = true
	u.Due = time.Time{}
	u.Generation++
	if err = db.Save(store.LocalResult{User: u, Event: metrics.Event{UserID: 1, Generation: 1, Action: "leave", Wall: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	u = nil
	prepare()
	if u != nil {
		t.Fatal("rescheduled churned visitor")
	}
	h := LocalHandler(db, "")
	for path, want := range map[string]string{"users/1": `"state":"Churned"`, "health": `"churned":1`, "schedule?minutes=60": `"status":"Exhausted"`} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), `"due":`) {
			t.Fatal(path, w.Body.String())
		}
	}
	if err = db.Reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
	prepare()
	if u == nil || u.User.Churned {
		t.Fatal("still churned after reconciliation")
	}
}

func TestSchedulePages(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "pages", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 513, Zone: time.UTC, Scale: 1}
	_, err = db.Prepare(t.Context(), c, store.World{}, func(*store.LocalUser, *store.Intent) {})
	if err != nil {
		t.Fatal(err)
	}
	_, _, snapshot, _ := db.Schedule()
	defer snapshot.Release()
	db.Processing(257)
	_, _, current, _ := db.Schedule()
	defer current.Release()
	if snapshot.At(256).Processing || !current.At(256).Processing {
		t.Fatal("unstable snapshot")
	}
	ids := make([]int, snapshot.Len())
	for i := range ids {
		ids[i] = i
	}
	slices.SortStableFunc(ids, func(i, j int) int { return snapshot.At(i).Due.Compare(snapshot.At(j).Due) })
	h := LocalHandler(db, "")
	for _, offset := range []int{0, 10, 100, 110, 510, 513, 2147483647} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/schedule?minutes=60&offset="+strconv.Itoa(offset), nil))
		var body struct {
			Matches int
			Rows    []struct{ ID int }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Matches != c.Size || len(body.Rows) != max(0, min(10, c.Size-offset)) {
			t.Fatal(offset, body)
		}
		for i, r := range body.Rows {
			if r.ID != ids[offset+i]+1 {
				t.Fatal(offset, i, r.ID)
			}
		}
	}
}

func TestDispatchLagWindow(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "lag", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var u *store.LocalUser
	_, err = db.Prepare(t.Context(), &config.Config{Size: 1, Zone: time.UTC, Scale: 1}, store.World{}, func(user *store.LocalUser, _ *store.Intent) { u = user })
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	var batch []store.LocalResult
	for i := 1; i <= 101; i++ {
		e := metrics.Event{UserID: 1, Generation: int64(i), Wall: now, Lag: time.Duration(i) * time.Millisecond}
		if i == 101 {
			e.Wall = now.Add(-2 * time.Minute)
		}
		batch = append(batch, store.LocalResult{User: u, Event: e})
	}
	if err := db.Save(batch...); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	LocalHandler(db, "").ServeHTTP(w, httptest.NewRequest("GET", "/api/health", nil))
	var health []row
	if err := json.Unmarshal(w.Body.Bytes(), &health); err != nil || len(health) != 1 || health[0]["p99_lag_ms"] != 99. || health[0]["max_lag_ms"] != 100. {
		t.Fatal(w.Body.String(), err)
	}
}

func TestWorldEventsOverview(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/rain.yaml")
	if err != nil {
		t.Fatal(err)
	}
	*c.Events[0].Chance = 1
	other := c.Events[0]
	other.Name = "wind"
	other.ExpectedOutcome = nil
	other.ReturnSpread = nil
	c.Events = append(c.Events, other)
	db, err := store.OpenLocal(t.TempDir(), "rain", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c.Size = 1
	start := time.Date(2026, 3, 2, 16, 30, 0, 0, c.Zone)
	wall := time.Now()
	if _, err := db.Prepare(t.Context(), c, store.World{Seed: 94, Wall: wall, Virtual: start}, func(*store.LocalUser, *store.Intent) {}); err != nil {
		t.Fatal(err)
	}
	db.Freeze(wall)
	h := LocalHandler(db, "")
	overview := func() string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/overview", nil))
		return rec.Body.String()
	}
	body := overview()
	for _, want := range []string{`"name":"heavy_rain"`, `"name":"wind"`, `"response_end":"2026-03-02T16:50:00+07:00"`, `"reach":0.6`, `"action":"transit.route_status","conditional":false,"multiply":3`, *c.Events[0].ExpectedOutcome} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %.1500s", want, body)
		}
	}
	db.World.Virtual = start.Add(90 * time.Minute)
	if !strings.Contains(overview(), `"events":[]`) {
		t.Fatal("expired events")
	}
	c.Events = nil
	if strings.Contains(overview(), `"events":[]`) {
		t.Fatal("unexpected events")
	}
}
