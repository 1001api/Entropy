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
	if len(routes) != 15 || headway(now) != 5 || headway(now.Add(-6*time.Hour)) != 20 || headway(now.AddDate(0, 0, 5)) != 12 {
		t.Fatal("service levels")
	}
	for _, v := range routes {
		for b := range regular.runs(v, now) {
			if b.start.After(now) {
				continue
			}
			for i := 1; i < len(b.stops)-1; i++ {
				if b.at(i).Before(now) {
					continue
				}
				board := regular.arrivals(b.stops[i], now)
				if !slices.ContainsFunc(board, func(a arrival) bool {
					return a.Vehicle == b.id() && a.At.Equal(b.at(i)) && a.Destination == b.Destination
				}) {
					t.Fatal("missing bus", b.id())
				}
				break
			}
		}
	}
	if len(regular.arrivals("unknown", now)) != 0 {
		t.Fatal("phantom stop")
	}
	for _, a := range regular.arrivals("blok-m", now) {
		if a.Route != "1" || a.Destination != "kota" {
			t.Fatal(a)
		}
	}
	if ids := serving("swadarma"); !slices.Equal(ids, []string{"13", "13B"}) {
		t.Fatal("shared corridor 13 stop", ids)
	}
	for id, endpoints := range map[string][2]string{"13": {"ciledug", "tegal-mampang"}, "13B": {"puri-beta", "pancoran"}} {
		if !slices.ContainsFunc(regular.arrivals(endpoints[0], now), func(a arrival) bool {
			return a.Route == id && a.Destination == endpoints[1]
		}) {
			t.Fatal("missing direct service", id, endpoints)
		}
	}
	path := regular.plan("blok-m", "jis", now)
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

	u.Leave()
	step("transit.network")
	u.Vars["memory"].(map[string]any)["favorite"] = "13B"
	now = now.Add(14 * time.Hour)
	res, err = simulation.Step(t.Context(), c, &u, "transit.favorite", server.Client())
	if err != nil || !res.Rejected || res.Outcome != "route_closed" {
		t.Fatal(res, err)
	}
	if _, err := config.Resolve("$session.routes", u.Vars); err == nil {
		t.Fatal("stale daytime routes")
	}
	step("transit.network")
	ids, _ := config.Resolve("$session.routes", u.Vars)
	favorite, _ := config.Resolve("$memory.favorite", u.Vars)
	if favorite != "13B" || slices.Contains(ids.([]any), "13B") {
		t.Fatal(favorite, ids)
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
		regular.plan("blok-m", "jis", now)
	}
}

func TestAmari(t *testing.T) {
	night := time.Date(2026, 3, 2, 2, 0, 0, 0, jakarta)
	lines := regular.network(night)
	if len(lines) != 14 || len(regular.arrivals("ciledug", night)) != 0 || len(regular.plan("ciledug", "asean", night)) != 0 {
		t.Fatal("unexpected night service")
	}
	for _, line := range lines {
		if line["id"] == "13B" || slices.Contains(line["stops"].([]string), "ciledug") {
			t.Fatal(line)
		}
	}
	for _, pair := range [][2]string{{"puri-beta", "tegal-mampang"}, {"tegal-mampang", "puri-beta"}} {
		legs := regular.plan(pair[0], pair[1], night)
		if len(legs) != 1 || legs[0].Route != "13" || legs[0].Departure != night {
			t.Fatal(legs)
		}
	}
	if board := regular.arrivals("blok-m", night); len(board) < 2 || board[1].Minutes != 15 {
		t.Fatal(board)
	}
	for _, hour := range []int{22, 5} {
		now := time.Date(2026, 3, 2, hour, 0, 0, 0, jakarta)
		for _, id := range []string{"13", "13B"} {
			v, _ := find(id)
			previous, departing := 0, 0
			for b := range regular.runs(v, now) {
				if b.start.After(now) {
					continue
				}
				if b.start.Before(now) {
					previous++
				} else {
					departing++
				}
				if id == "13B" && overnight(b.start) || id == "13" && slices.Contains(b.stops, "ciledug") == overnight(b.start) {
					t.Fatal(b)
				}
			}
			wantDepartures := 2
			if id == "13B" && hour == 22 {
				wantDepartures = 0
			}
			wantPrevious := id == "13" || hour == 22
			if (previous > 0) != wantPrevious || departing != wantDepartures {
				t.Fatal(hour, id, previous, departing)
			}
		}
		if len(regular.network(now)) != 15 {
			t.Fatal("missing transition trips", hour)
		}
	}
}

func TestNightAPI(t *testing.T) {
	now := time.Date(2026, 3, 2, 2, 0, 0, 0, jakarta)
	h := handler(t.TempDir(), func() time.Time { return now })
	for _, tc := range []struct {
		path   string
		status int
		want   string
	}{
		{"/routes/13", 200, `"from":"Puri Beta"`},
		{"/routes/13B", 422, "ROUTE_CLOSED"},
		{"/routes/13B/vehicles", 200, `"active_buses":0`},
		{"/stops/swadarma", 200, `"routes":["13"]`},
		{"/stops/ciledug/arrivals", 200, `"arrivals":[]`},
		{"/plan?from=ciledug&to=asean", 422, "NO_CONNECTION"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatal(tc.path, w.Code, w.Body.String())
		}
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
		u, err := simulation.NewUser(c, int64(c.Size), 94)
		if err != nil {
			t.Fatal(err)
		}
		if u.Persona != "weekend_explorers" {
			t.Fatalf("expected weekend explorer, got %q", u.Persona)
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
			legs := regular.plan(tc.from, tc.to, now)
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
	if fare(httptest.NewRequest("GET", "/service", nil), now.AddDate(0, 0, 1)) != 2000 {
		t.Fatal("promotion outlived anniversary")
	}
}

func TestTrafficDisruptions(t *testing.T) {
	now := time.Date(2027, 1, 4, 12, 20, 0, 0, jakarta)
	h := handler(t.TempDir(), func() time.Time { return now })
	var traffic Traffic = func(at time.Time) Conditions {
		return Conditions{Demonstration: !at.Before(now) && at.Before(now.Add(time.Hour))}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, WithTraffic(httptest.NewRequest("GET", "/service", nil), traffic))
	var service struct {
		Status  string
		Headway int `json:"headway_minutes"`
		Alerts  []object
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &service); err != nil || service.Status != "disrupted" || service.Headway != 20 || len(service.Alerts) != len(routes) {
		t.Fatal(err, service)
	}
	for _, v := range routes {
		var slots []int
		for b := range traffic.runs(v, now) {
			if b.Direction != "outbound" || b.start.Before(now) {
				continue
			}
			slot := int(b.start.Sub(now).Minutes())
			slots = append(slots, slot)
			want := 0
			if disrupted(v, b.start) {
				want += 12
			}
			if slot < 60 {
				want += 24
			}
			if b.Delay != want || slot < 60 && b.Crowding != "crowded" {
				t.Fatal(b)
			}
		}
		if !slices.Equal(slots, []int{0, 20, 40, 60}) {
			t.Fatal(v.ID, slots)
		}
	}
	for stop, cond := range map[string]Conditions{"grogol": {Flood: true}, "bundaran-hi": {CarFree: true}} {
		var closure Traffic = func(time.Time) Conditions { return cond }
		if len(closure.arrivals(stop, now)) != 0 || len(closure.plan(stop, "blok-m", now)) != 0 {
			t.Fatal("closed stop in service", stop)
		}
		for _, id := range serving(stop) {
			v, _ := find(id)
			line, _ := cond.service(v, now)
			if slices.Contains(line.Stops, stop) || line.Minutes <= v.Minutes {
				t.Fatal(line)
			}
		}
		if len(regular.arrivals(stop, now)) == 0 {
			t.Fatal("stop failed to reopen", stop)
		}
	}
}
