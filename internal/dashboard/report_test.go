package dashboard

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

func TestRollingReport(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "window", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var user *store.LocalUser
	c := &config.Config{Size: 1, Scale: 1, Zone: time.UTC, Actions: map[string]config.Action{
		"shop.view": {Parallel: []config.Action{{Method: "GET", Path: "/item?token=CANARY"}, {Method: "POST", Path: "/item"}}},
		"shop.skip": {Method: "GET", Path: "/other"},
	}}
	_, err = db.Prepare(t.Context(), c, store.World{}, func(u *store.LocalUser, _ *store.Intent) { user = u })
	if err != nil {
		t.Fatal(err)
	}
	end := time.Now()
	for _, e := range []metrics.Event{
		{Wall: end.Add(-70 * time.Second), Method: "GET", Endpoint: "/item", Outcome: "success"},
		{Wall: end.Add(-60 * time.Second), Method: "GET", Endpoint: "/item", Outcome: "denied", Status: 403, Rejected: true, More: true},
		{Wall: end.Add(-time.Second), Step: 2, Outcome: "application_error", ActionDuration: time.Second, Requests: []metrics.Request{
			{Method: "GET", Endpoint: "/item", Status: 200, Outcome: "success", Duration: 10 * time.Millisecond, Counters: map[string]float64{"views": 1}},
			{Method: "POST", Endpoint: "/item", Status: 503, Outcome: "application_error", Duration: 900 * time.Millisecond}}},
		{Wall: end, Method: "POST", Endpoint: "/excluded"},
	} {
		e.UserID, e.Generation, e.Action = 1, user.Generation, "shop.view"
		user.Generation++
		if err = db.Save(store.LocalResult{User: user, Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	h := LocalHandler(db, "")
	read := func(query string) map[string]any {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/report?minutes="+query, nil))
		var r map[string]any
		if w.Code != 200 || strings.Contains(w.Body.String(), "CANARY") || json.Unmarshal(w.Body.Bytes(), &r) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return r
	}
	q := "1&end=" + url.QueryEscape(end.Format(time.RFC3339Nano))
	r := read(q)
	resources := r["runtime"].(map[string]any)
	if resources["population"] != 1. || resources["open_sessions"] != 0. || resources["heap_mb"].(float64) <= 0 || resources["go_memory_mb"].(float64) <= 0 || resources["database_mb"].(float64) <= 0 {
		t.Fatal(resources)
	}
	if rss, ok := resources["rss_mb"].(float64); ok && (rss <= 0 || resources["peak_rss_mb"].(float64) < rss) {
		t.Fatal(resources)
	}
	curr := r["current"].(map[string]any)
	if curr["requests"] != 3. || curr["errors"] != 1. || curr["rejected"] != 1. || curr["p95_ms"] != 900. || len(curr["endpoints"].([]any)) != 2 || r["previous"].(map[string]any)["requests"] != 1. || r["coverage"].(map[string]any)["endpoints"] != 2. {
		t.Fatal(curr)
	}
	if curr["actions"].([]any)[0].(map[string]any)["p95_ms"] != 1000. || curr["counters"].(map[string]any)["views"] != 1. {
		t.Fatal(curr)
	}
	series := r["series"].([]any)
	if len(series) != 30 || series[0].(map[string]any)["requests"] != 1. || series[29].(map[string]any)["requests"] != 2. {
		t.Fatal(series)
	}
	for _, filter := range []string{"bucket=29&endpoint=POST+%2Fitem", "outcome=denied", "failed=1", "status=200", "status=5xx", "bucket=0"} {
		if len(read(q + "&" + filter)["attempts"].([]any)) != 1 {
			t.Error(filter)
		}
	}
	since := url.QueryEscape(end.Add(-2 * time.Second).Format(time.RFC3339Nano))
	if got := read(q + "&since=" + since)["current"].(map[string]any)["requests"]; got != 2. {
		t.Fatalf("run includes earlier traffic: %v", got)
	}
	if read("360")["previous"] != nil {
		t.Fatal("previous outside retention")
	}
	for _, bad := range []string{"0", "1&bucket=30", "1&bucket=-1", "1&end=oops", "1&since=oops"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/report?minutes="+bad, nil))
		if w.Code != 400 {
			t.Error(bad, w.Code)
		}
	}
}

func TestReportAnomaliesRequireRepeatedLatencySpike(t *testing.T) {
	rows := []row{
		{"p95_ms": float64(80), "requests": 8},
		{"p95_ms": float64(100), "requests": 8},
		{"p95_ms": float64(90), "requests": 8},
		{"p95_ms": float64(250), "requests": 2},
		{"p95_ms": float64(250), "requests": 4, "time": time.Unix(5, 0)},
	}
	got := reportAnomalies(rows)
	if len(got) != 1 || got[0]["bucket"] != 4 || got[0]["signal"] != "latency" || got[0]["requests"] != 4 {
		t.Fatal(got)
	}
	if got := reportAnomalies(rows[:3]); len(got) != 0 {
		t.Fatal(got)
	}
}
