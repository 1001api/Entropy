package transit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/simulation"
)

func TestTimetable(t *testing.T) {
	now := time.Date(2026, 3, 2, 8, 2, 30, 0, jakarta)
	if len(routes) != 14 || headway(now) != 5 || headway(now.Add(-6*time.Hour)) != 20 || headway(now.AddDate(0, 0, 5)) != 12 {
		t.Fatal("service levels")
	}
	for _, v := range routes {
		for b := range runs(v, now) {
			if b.start.After(now) {
				continue
			}
			for i := 1; i < len(b.stops)-1; i++ {
				if b.at(i).Before(now) {
					continue
				}
				board := arrivals(b.stops[i], now)
				if !slices.ContainsFunc(board, func(a arrival) bool {
					return a.Vehicle == b.id() && a.At.Equal(b.at(i)) && a.Destination == b.Destination
				}) {
					t.Fatal("missing bus", b.id())
				}
				break
			}
		}
	}
	if len(arrivals("unknown", now)) != 0 {
		t.Fatal("phantom stop")
	}
	for _, a := range arrivals("blok-m", now) {
		if a.Route != "1" || a.Destination != "kota" {
			t.Fatal(a)
		}
	}
	path := plan("blok-m", "jis", now)
	if len(path) < 2 || path[0].From != "blok-m" || path[len(path)-1].To != "jis" {
		t.Fatal(path)
	}
	for i, l := range path {
		if l.Departure.Before(now) || !l.Arrival.After(l.Departure) || i > 0 && (l.From != path[i-1].To || l.Departure.Sub(path[i-1].Arrival) < 5*time.Minute) {
			t.Fatal(path)
		}
	}
}

func TestRiderJourney(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 2, 10, 5, 0, 0, jakarta)
	server := httptest.NewServer(handler(t.TempDir(), func() time.Time { return now }))
	defer server.Close()
	c.BaseURL = server.URL
	u, err := simulation.NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	step := func(name string) simulation.Result {
		t.Helper()
		res, err := simulation.Step(t.Context(), c, &u, name, server.Client())
		if err != nil || !res.Success {
			t.Fatalf("%s: %s %d %v", name, res.Outcome, res.Status, err)
		}
		return res
	}
	step("transit.route_status")
	step("transit.inspect_delay")
	step("transit.network")
	step("transit.choose_route")
	step("transit.vehicles")
	if len(step("transit.stop_arrivals").Requests) != 2 {
		t.Fatal("parallel stop board")
	}
	for range 3 {
		step("transit.compare_stops")
	}
	if n, _ := config.Resolve("$session.alternatives.count", u.Vars); n != 2 || u.Sequence != nil {
		t.Fatal("stop comparison", n)
	}
	step("journeys.plan")
	step("journeys.plan")
	step("register")
	step("account.wallet")
	step("account.save")
	u.IdempotencyKey = "one"
	trip := step("journeys.buy")
	if trip.Metrics["fares_idr"] != 3500 || trip.Delay < time.Minute {
		t.Fatal(trip)
	}
	u.Leave()
	step("refresh")
	step("transit.favorite")
	step("journeys.history")
	step("journeys.rate")
	u.Leave()
	if step("journeys.return_trip").Metrics["return_plans"] != 1 {
		t.Fatal("missing return plan")
	}
	last, _ := config.Resolve("$memory.last_to", u.Vars)
	origin, _ := config.Resolve("$session.origin", u.Vars)
	if last == nil || last != origin {
		t.Fatal("incorrect return origin")
	}
	u.IdempotencyKey = "two"
	res, err := simulation.Step(t.Context(), c, &u, "journeys.buy", server.Client())
	if err != nil || !res.Rejected || res.Metrics["declined_taps"] != 1 {
		t.Fatal(res, err)
	}
	if simulation.Score(c.Actions["account.top_up"], &u, "account.top_up", now, u.Vars) == 0 {
		t.Fatal("top-up unavailable")
	}
	u.IdempotencyKey = "three"
	step("account.top_up")
	u.IdempotencyKey = "four"
	step("journeys.buy")
	step("account.forget")
	u.Leave()
	step("login")
	step("transit.recent")
	if _, err := config.Resolve("$memory.favorite", u.Vars); err == nil {
		t.Fatal("retained favorite")
	}
}

func TestAccountRecovery(t *testing.T) {
	now := time.Date(2026, 3, 2, 6, 0, 0, 0, jakarta)
	dir := t.TempDir()
	clock := func() time.Time { return now }
	h := handler(dir, clock)
	token := ""
	call := func(method, path, body string, status int) object {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Idempotency-Key", "replay")
		h.ServeHTTP(w, r)
		var data object
		if w.Code != status || json.Unmarshal(w.Body.Bytes(), &data) != nil {
			t.Fatalf("%s: %d, want %d", path, w.Code, status)
		}
		return data
	}
	call("GET", "/me", "", 401)
	call("GET", "/stops/nonexistent/arrivals", "", 404)
	call("GET", "/plan?from=kota&to=kota", "", 400)
	call("GET", "/routes/4/vehicles", "", 503)
	credentials := `{"email":"example@example.invalid","password":"synthetic-disposable-secret"}`
	auth := call("POST", "/register", credentials, 200)
	token = auth["access_token"].(string)
	body := `{"from":"blok-m","to":"kota"}`
	first := call("POST", "/me/tickets", body, 201)
	h = handler(dir, clock)
	second := call("POST", "/me/tickets", body, 201)
	if first["ticket"].(object)["id"] != second["ticket"].(object)["id"] || call("GET", "/me", "", 200)["balance"] != float64(3000) {
		t.Fatal("duplicate charge")
	}
	call("POST", "/me/topups", `{"amount":20000}`, 409)
	now = now.Add(time.Hour)
	call("GET", "/me", "", http.StatusUnauthorized)
	token = auth["refresh_token"].(string)
	call("POST", "/refresh", "", 200)
	call("POST", "/refresh", "", 401)
}

func BenchmarkPlan(b *testing.B) {
	now := time.Date(2026, 3, 2, 8, 2, 30, 0, jakarta)
	for b.Loop() {
		plan("blok-m", "jis", now)
	}
}

func TestVenuePlans(t *testing.T) {
	c, err := config.Load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var now time.Time
	server := httptest.NewServer(handler(t.TempDir(), func() time.Time { return now }))
	defer server.Close()
	c.BaseURL = server.URL
	for _, e := range c.Events {
		*e.Reach = 1
		*e.Chance = 1
	}
	for _, tc := range []struct {
		name, from, to, route string
		day, hour             int
	}{
		{"gbk_concert_arrivals", "blok-m", "senayan", "1", 6, 17},
		{"gbk_concert_exit", "senayan", "pluit", "1", 6, 21},
		{"jis_match", "senen", "jis", "14", 5, 17},
		{"ancol_outing", "pluit", "ancol", "12", 7, 10},
	} {
		now = time.Date(2027, 3, tc.day, tc.hour, 35, 0, 0, c.Zone)
		for i := range c.Events {
			event := &c.Events[i]
			if event.Name == tc.name && len(event.Duration) > 0 {
				o, _ := event.ActiveAt(now, 94)
				now = o.Start.Add(20 * time.Minute)
			}
		}
		u, err := simulation.NewUser(c, 800, 94)
		if err != nil {
			t.Fatal(err)
		}
		name := "journeys." + tc.name
		weights := func(at time.Time) float64 { return u.Explain(c, at)["weights"].(map[string]float64)[name] }
		if weights(now) <= 0 || weights(now.AddDate(0, 0, 1)) != 0 {
			t.Fatal(name, now)
		}
		u.LastStep = now
		res, err := simulation.Step(t.Context(), c, &u, name, server.Client())
		if err != nil || !res.Success || res.Metrics[tc.name+"_plans"] != 1 || res.Metrics["planned_trips"] != 1 {
			t.Fatal(name, res, err)
		}
		for field, want := range map[string]string{"route_id": tc.route, "origin": tc.from, "destination": tc.to} {
			got, err := config.Resolve("$session."+field, u.Vars)
			if err != nil || got != want {
				t.Error(name, field, got, want, err)
			}
		}
		if tc.name == "gbk_concert_exit" {
			legs := plan(tc.from, tc.to, now)
			if len(legs) != 2 || legs[1].Route != "9" || legs[1].From != "semanggi" {
				t.Error(legs)
			}
		}
		after := u.Explain(c, now)["weights"].(map[string]float64)
		if after[name] != 0 || after["account.wallet"] == 0 {
			t.Fatal("venue trip did not unlock wallet", name)
		}
	}
}

func TestAnniversaryTicket(t *testing.T) {
	now := time.Date(2027, 6, 22, 6, 10, 0, 0, jakarta)
	server := httptest.NewServer(handler(t.TempDir(), func() time.Time { return now }))
	defer server.Close()
	c, err := config.Load("../../examples/transjakarta/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c.BaseURL = server.URL
	u, err := simulation.NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	u.LastStep = now
	step := func(name string) simulation.Result {
		t.Helper()
		res, err := simulation.Step(t.Context(), c, &u, name, server.Client())
		if err != nil || !res.Success {
			t.Fatal(name, res, err)
		}
		return res
	}
	step("register")
	step("transit.network")
	step("transit.choose_route")
	step("journeys.plan")
	step("journeys.plan")
	if price, err := config.Resolve("$session.fare", u.Vars); err != nil || price != json.Number("1") {
		t.Fatal("wrong quote", price, err)
	}
	step("account.wallet")
	u.IdempotencyKey = "anniversary"
	if result := step("journeys.buy"); result.Metrics["fares_idr"] != 1 {
		t.Fatal(result)
	}
	step("account.wallet")
	if balance, err := config.Resolve("$memory.balance", u.Vars); err != nil || balance != json.Number("4999") {
		t.Fatal("wrong charge", balance, err)
	}
	if fare(now.AddDate(0, 0, 1)) != 2000 {
		t.Fatal("promotion outlived anniversary")
	}
}
