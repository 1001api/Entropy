package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/pebble/v2"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

type row map[string]any

var wib = time.FixedZone("WIB", 7*60*60)

func visitor(u store.LocalUser) row {
	blocked := []string{}
	for k, v := range u.User.Blocked {
		if v {
			blocked = append(blocked, k)
		}
	}
	slices.Sort(blocked)
	state := "Idle"
	switch {
	case !u.Enabled:
		state = "Disabled"
	case u.User.Churned:
		state = "Churned"
	case len(blocked) > 0:
		state = "Restricted"
	case u.User.Active:
		state = "Active"
	}
	out := row{"persona": u.User.Persona, "state": state, "blocked": blocked, "session_id": u.Session, "last": u.User.Last, "pending": u.User.Pending, "user_id": u.User.ID, "active": u.Enabled, "generation": u.Generation, "due": u.Due.In(wib)}
	if u.User.Churned {
		delete(out, "due")
	}
	return out
}

func (d *dashboard) localUser(id int64) (json.RawMessage, error) {
	u, err := d.local.User(id)
	if err != nil {
		return nil, err
	}
	out := visitor(u)
	world, c, _ := d.local.DashboardState()
	if c != nil && !world.Wall.IsZero() && u.Enabled && !u.User.Churned {
		now := world.At(time.Now()).In(c.Zone)
		out["decision"] = u.User.Explain(c, now)
		out["reason"] = u.User.Reason
		out["phase"] = u.Appointment().State(now)
		if world.Scale > 0 {
			out["virtual_due"] = world.At(u.Due).In(c.Zone)
			out["timezone"] = c.Zone.String()
			out["next_check"] = u.Appointment().Check()
			out["next_routine"] = c.RoutineAt(world.At(u.Due), u.User.Persona, u.User.Seed).Name
		}
	}
	return json.Marshal(out)
}

func historyRow(e metrics.Event) row {
	var requests []row
	for _, r := range e.Requests {
		requests = append(requests, row{"failed": r.Endpoint != "" && r.Outcome != "success" && !r.Rejected, "rejected": r.Rejected, "method": r.Method, "endpoint": r.Endpoint, "status": r.Status, "outcome": r.Outcome, "duration_ms": r.Duration.Seconds() * 1000})
	}
	return row{"failed": e.Failed(), "rejected": e.Rejected, "requests": requests, "activity": e.Activity, "step": e.Step, "iteration": e.Iteration, "more": e.More, "user_id": e.UserID, "session_id": e.SessionID, "generation": e.Generation, "wall": e.Wall.In(wib), "virtual": e.Virtual.In(wib), "action": e.Action, "method": e.Method, "endpoint": e.Endpoint, "outcome": e.Outcome, "status": e.Status, "duration_ms": e.Duration.Seconds() * 1000, "lag_ms": e.Lag.Seconds() * 1000}
}

// The iterator pins one view for the duration of a scan. A false return ends a page early.
func scan[T any](ctx context.Context, db *store.Local, prefix string, visit func(T) bool) error {
	return scanFrom(ctx, db, prefix, "", prefix == "u", visit)
}

func scanFrom[T any](ctx context.Context, db *store.Local, prefix, start string, forward bool, visit func(T) bool) error {
	it, err := db.DB.NewIter(&pebble.IterOptions{LowerBound: []byte(prefix + "/" + start), UpperBound: []byte(prefix + "0")})
	if err != nil {
		return err
	}
	first, next := it.Last, it.Prev
	if forward {
		first, next = it.First, it.Next
	}
	for ok := first(); ok; ok = next() {
		if err = ctx.Err(); err != nil {
			break
		}
		var v T
		if err = json.Unmarshal(it.Value(), &v); err != nil || !visit(v) {
			break
		}
	}
	return errors.Join(err, it.Error(), it.Close())
}

func worldEvents(c *config.Config, now time.Time, seed int64) (templates, active []row) {
	active = []row{}
	names := slices.Sorted(maps.Keys(c.Actions))
	for i := range c.Events {
		e := &c.Events[i]
		effects := []row{}
		for _, name := range names {
			for _, m := range c.Actions[name].Modifiers {
				if direct, found := m.EventEffect(e.Name); found {
					effects = append(effects, row{"action": name, "multiply": m.Multiply, "conditional": !direct})
				}
			}
		}
		item := row{"name": e.Name, "reach": e.Reach, "personas": e.Personas, "expected_outcome": e.ExpectedOutcome, "effects": effects,
			"ramp_up": e.RampUp.Seconds(), "decay": e.Decay.Seconds()}
		template := maps.Clone(item)
		template["between"], template["days"], template["chance"] = e.Between, e.Days, e.Chance
		template["duration"] = e.MaxDuration().Seconds()
		if e.Monthly != nil {
			template["monthly"] = *e.Monthly
		}
		if e.Dates != nil {
			template["dates"] = e.Dates
		}
		if e.Annual != "" {
			template["annual"] = e.Annual
		}
		if len(e.Duration) > 0 {
			template["min_duration"] = e.Duration[0].Seconds()
		}
		if e.ReturnSpread != nil {
			template["spread"] = e.ReturnSpread.Seconds()
		}
		templates = append(templates, template)
		if now.IsZero() {
			continue
		}
		o, ok := e.CurrentAt(now, seed)
		if !ok {
			continue
		}
		item["start"], item["end"], item["manual"] = o.Start, o.End, o.Manual
		clock := now
		if !e.Override.PausedAt.IsZero() {
			clock = e.Override.PausedAt.In(c.Zone)
			item["paused_at"] = clock
		}
		item["intensity"] = e.Intensity(o, clock)
		if e.ReturnSpread != nil {
			item["response_end"] = e.ResponseEnd(o)
		}
		active = append(active, item)
	}
	return templates, active
}

func (d *dashboard) getOverview(ctx context.Context) (json.RawMessage, error) {
	now := time.Now()
	world := row{}
	dbWorld, c, population := d.local.DashboardState()
	if c != nil && len(c.Events) > 0 {
		var at time.Time
		if !dbWorld.Wall.IsZero() {
			at = dbWorld.At(now).In(c.Zone)
		}
		world["event_templates"], world["events"] = worldEvents(c, at, dbWorld.Seed)
		world["timezone"] = c.Zone.String()
	}
	if c != nil && !dbWorld.Wall.IsZero() {
		virtual := dbWorld.At(now).In(c.Zone)
		activities := []row{}
		for _, persona := range c.Personas {
			activities = append(activities, row{"persona": persona.Name, "routine": c.RoutineAt(virtual, persona.Name, 0).Name})
		}
		if target, err := url.Parse(c.BaseURL); err == nil {
			world["target"] = target.Host
		}
		maps.Copy(world, row{"wall_time": now.In(c.Zone), "simulation_time": virtual, "timezone": c.Zone.String(), "scale": dbWorld.Scale, "activities": activities})
	}
	var bins [60]traffic
	cutoff := now.Add(-time.Minute)
	activity := []row{}
	visitors := []row{}
	seen := map[int64]bool{}
	actions := map[string]int{}
	var requests, failures int
	var total time.Duration
	count := metrics.PerRequest(func(e metrics.Event) bool {
		if e.Endpoint != "" {
			requests++
			bins[max(0, min(59, 59-int(now.Sub(e.Wall)/time.Second)))].count(e)
			total += e.Duration
		}
		if e.Failed() {
			failures++
		}
		return true
	})
	err := scan(ctx, d.local, "e", func(e metrics.Event) bool {
		if len(activity) < 10 {
			activity = append(activity, historyRow(e))
		}
		if e.Wall.Before(cutoff) {
			return len(activity) < 10
		}
		// Events arrive newest first. Count each visitor once before expanding parallel requests.
		if !seen[e.UserID] {
			seen[e.UserID] = true
			actions[e.Action]++
			if len(visitors) < 10 {
				visitors = append(visitors, row{"user_id": e.UserID, "action": e.Action, "activity": e.Activity, "wall": e.Wall.In(wib)})
			}
		}
		return count(e)
	})
	if err != nil {
		return nil, err
	}
	lifetime, err := d.local.Activity()
	if errors.Is(err, pebble.ErrNotFound) && dbWorld.Wall.IsZero() {
		lifetime = store.Activity{Actions: map[string]int64{}, Visitors: []store.RecentVisitor{}}
	} else if err != nil {
		return nil, err
	}
	for i := range lifetime.Visitors {
		v := &lifetime.Visitors[i]
		v.Wall = v.Wall.In(wib)
	}
	labels := slices.Collect(maps.Keys(actions))
	slices.SortFunc(labels, func(a, b string) int {
		return cmp.Or(cmp.Compare(actions[b], actions[a]), cmp.Compare(a, b))
	})
	breakdown := make([]row, len(labels))
	for i, action := range labels {
		breakdown[i] = row{"action": action, "users": actions[action]}
	}
	return json.Marshal(row{
		"bins": bins, "end": now, "population": population, "open_sessions": d.local.OpenSessions.Load(),
		"world":           world,
		"active_visitors": len(seen), "visitor_actions": breakdown, "visitors": visitors,
		"requests": requests, "errors": failures, "mean_ms": total.Seconds() * 1000 / float64(max(1, requests)),
		"activity": activity, "lifetime": lifetime,
	})
}

func (d *dashboard) localPage(ctx context.Context, path string, id int64, grain string, limit, offset int, q url.Values) (json.RawMessage, error) {
	if q.Get("explore") == "1" {
		return d.explore(ctx, path, id, limit, offset, q)
	}
	rows := []any{}
	add := func(value any) bool {
		if offset > 0 {
			offset--
			return true
		}
		rows = append(rows, value)
		return len(rows) < limit
	}
	var err error
	switch path {
	case "users", "blocked", "health":
		now := time.Now()
		running := d.local.Runtime.Workers.Load() > 0
		var overdue, blocked, active, inactive, restricted, churned int
		var oldest, lag, p99 any
		var delay time.Duration
		err = scan(ctx, d.local, "u", func(u store.LocalUser) bool {
			switch path {
			case "users":
				return add(visitor(u))
			case "blocked":
				for _, action := range slices.Sorted(maps.Keys(u.User.Blocked)) {
					if u.User.Blocked[action] && !add(row{"user_id": u.User.ID, "action": action}) {
						return false
					}
				}
			case "health":
				before := blocked
				for _, v := range u.User.Blocked {
					if v {
						blocked++
					}
				}
				if u.Enabled {
					switch {
					case u.User.Churned:
						churned++
					case blocked > before:
						restricted++
					case u.User.Active:
						active++
					default:
						inactive++
					}
				}
				if running && u.Enabled && !u.User.Churned && !u.Due.After(now) {
					overdue++
					delay = max(delay, now.Sub(u.Due))
					oldest = delay.String()
				}
			}
			return true
		})
		if path == "health" && err == nil {
			var lags []time.Duration
			err = scan(ctx, d.local, "e", func(e metrics.Event) bool {
				if e.Wall.Before(now.Add(-time.Minute)) {
					return false
				}
				lags = append(lags, e.Lag)
				return true
			})
			if n := len(lags); n > 0 {
				slices.Sort(lags)
				p99 = lags[(99*n-1)/100].Seconds() * 1000
				lag = lags[n-1].Seconds() * 1000
			}
			add(row{"p99_lag_ms": p99, "active": active, "inactive": inactive, "churned": churned, "restricted": restricted, "blocked": blocked, "overdue": overdue, "oldest_delay": oldest, "max_lag_ms": lag})
		}
	case "sessions":
		err = scan(ctx, d.local, "s", func(s store.LocalSession) bool {
			s.Started = s.Started.In(wib)
			if s.Ended != nil {
				*s.Ended = s.Ended.In(wib)
			}
			return add(s)
		})
	case "users/{id}/events":
		err = scan(ctx, d.local, historyPrefix(id), func(e metrics.Event) bool { return add(historyRow(e)) })
	case "events":
		err = d.filteredEvents(ctx, q, false, func(e metrics.Event) bool { return add(historyRow(e)) })
	case "errors":
		err = d.filteredEvents(ctx, q, true, func(e metrics.Event) bool { return !e.Failed() || add(historyRow(e)) })
	default:
		err = d.localSummary(ctx, path, grain, add, q)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(rows)
}

type sessionKey struct{ user, session int64 }
type totals struct {
	users             map[int64]bool
	sessions          map[sessionKey]bool
	durations         []time.Duration
	success, rejected int
	counters          map[string]float64
}

func (d *dashboard) localSummary(ctx context.Context, path, grain string, add func(any) bool, q url.Values) error {
	interval := time.Minute
	if grain == "hour" {
		interval = time.Hour
	}
	groups := map[string]*totals{}
	sessions := map[sessionKey]bool{}
	visit := func(e metrics.Event) bool {
		if e.Endpoint == "" && len(e.Requests) == 0 {
			return true
		}
		label := e.Action
		switch path {
		case "features":
			label, _, _ = strings.Cut(label, ".")
		case "endpoints":
			label = strings.TrimSpace(e.Method + " " + e.Endpoint)
		case "metrics":
			bucket := e.Wall.In(wib).Truncate(interval)
			if grain == "day" {
				bucket = time.Date(bucket.Year(), bucket.Month(), bucket.Day(), 0, 0, 0, 0, wib)
			}
			label = bucket.Format(time.RFC3339)
		}
		g := groups[label]
		if g == nil {
			g = &totals{users: map[int64]bool{}, sessions: map[sessionKey]bool{}, counters: map[string]float64{}}
			groups[label] = g
		}
		key := sessionKey{e.UserID, e.SessionID}
		g.users[e.UserID], g.sessions[key], sessions[key] = true, true, true
		for k, v := range e.Counters {
			g.counters[k] += v
		}
		if path == "actions" && e.More {
			return true
		}
		if path == "actions" && e.Step > 0 {
			e.Duration = e.ActionDuration
		}
		g.durations = append(g.durations, e.Duration)
		if e.Outcome == "success" {
			g.success++
		}
		if e.Rejected {
			g.rejected++
		}
		return true
	}

	if err := d.filteredEvents(ctx, q, path != "actions", visit); err != nil {
		return err
	}
	labels := slices.Sorted(maps.Keys(groups))
	for _, label := range slices.Backward(labels) {
		g := groups[label]
		if len(g.durations) == 0 {
			continue
		}
		slices.Sort(g.durations)
		n := float64(len(g.durations))
		percentile := func(p int) float64 { return g.durations[(len(g.durations)*p-1)/100].Seconds() * 1000 }
		if !add(row{"label": label, "executions": len(g.durations), "users": len(g.users), "sessions": len(g.sessions), "frequency": n / float64(len(g.users)), "participation": float64(len(g.sessions)) / float64(len(sessions)), "success_rate": float64(g.success) / n, "rejection_rate": float64(g.rejected) / n, "p50_ms": percentile(50), "p95_ms": percentile(95), "p99_ms": percentile(99), "counters": g.counters}) {
			break
		}
	}
	return nil
}

func (d *dashboard) personaNames(ctx context.Context) (map[int64]string, error) {
	names := map[int64]string{}
	type identity struct {
		User struct {
			ID      int64
			Persona string
		}
	}
	err := scan(ctx, d.local, "u", func(u identity) bool {
		names[u.User.ID] = u.User.Persona
		return true
	})
	return names, err
}

func (d *dashboard) filteredEvents(ctx context.Context, q url.Values, requests bool, visit func(metrics.Event) bool) error {
	minutes, _ := strconv.Atoi(q.Get("minutes"))
	cutoff := time.Now().Add(-time.Duration(minutes) * time.Minute)
	persona, action, endpoint, outcome := q.Get("persona"), q.Get("action"), q.Get("endpoint"), q.Get("outcome")
	var names map[int64]string
	if persona != "" {
		var err error
		names, err = d.personaNames(ctx)
		if err != nil {
			return err
		}
	}
	matches := func(e metrics.Event) bool {
		return (endpoint == "" || endpoint == cmp.Or(e.Method, "?")+" "+e.Endpoint) && (outcome == "" || outcome == e.Outcome)
	}
	attempt := metrics.PerRequest(func(e metrics.Event) bool { return !matches(e) || visit(e) })
	return scan(ctx, d.local, "e", func(e metrics.Event) bool {
		if minutes > 0 && e.Wall.Before(cutoff) {
			return false
		}
		if persona != "" && names[e.UserID] != persona || action != "" && action != e.Action {
			return true
		}
		if requests {
			return attempt(e)
		}
		if endpoint != "" || outcome != "" {
			// Keep a parallel action once when any panel matches both filters.
			if metrics.PerRequest(func(r metrics.Event) bool { return !matches(r) })(e) {
				return true
			}
		}
		return visit(e)
	})
}
