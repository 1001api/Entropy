package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"

	"entropy/internal/metrics"
)

type behaviorStep struct {
	virtual, wall   time.Time
	action, outcome string
}
type behaviorSession struct {
	user, id     int64
	persona      string
	start, end   time.Time
	events       []behaviorStep
	actions      []string
	goal, exited bool
}

// behavior builds the shared source for journey, funnel, persona, and activity views.
func (d *dashboard) behavior(ctx context.Context, q url.Values) (json.RawMessage, error) {
	var personas map[int64]string
	var err error
	preview := q.Get("preview") == "1"
	if !preview && (q.Get("page") == "" || q.Get("page") == "personas") && q.Get("persona") == "" {
		personas, err = d.personaNames(ctx)
		if err != nil {
			return nil, err
		}
	}
	_, cfg, _ := d.local.DashboardState()
	zone := wib
	if cfg != nil && cfg.Zone != nil {
		zone = cfg.Zone
	}
	sessions := map[sessionKey]*behaviorSession{}
	type hourStat struct {
		count    int
		latency  float64
		requests int
	}
	var heat [7][24]hourStat
	actions := map[string]int{}
	err = d.filteredEvents(ctx, q, false, func(e metrics.Event) bool {
		persona := cmp.Or(q.Get("persona"), personas[e.UserID])
		if e.Action == "" {
			return true
		}
		matchRequest := func(method, endpoint, outcome string) bool {
			return (q.Get("endpoint") == "" || q.Get("endpoint") == cmp.Or(method, "?")+" "+endpoint) && (q.Get("outcome") == "" || q.Get("outcome") == outcome)
		}
		key := sessionKey{e.UserID, e.SessionID}
		s := sessions[key]
		if s == nil {
			s = &behaviorSession{user: e.UserID, id: e.SessionID, persona: persona, start: e.Virtual, end: e.Virtual}
			sessions[key] = s
		}
		if s.start.IsZero() || (!e.Virtual.IsZero() && e.Virtual.Before(s.start)) {
			s.start = e.Virtual
		}
		if s.end.IsZero() || e.Virtual.After(s.end) {
			s.end = e.Virtual
		}
		switch e.Action {
		case "leave":
			s.exited = true
			return true
		case "wake", "wait":
			return true
		}
		if !e.More {
			s.events = append(s.events, behaviorStep{e.Virtual, e.Wall, e.Action, e.Outcome})
			actions[e.Action]++
		}
		if !preview && !e.Virtual.IsZero() {
			t := e.Virtual.In(zone)
			h := &heat[(int(t.Weekday())+6)%7][t.Hour()]
			if !e.More {
				h.count++
			}
			metrics.PerRequest(func(r metrics.Event) bool {
				if r.Endpoint != "" && matchRequest(r.Method, r.Endpoint, r.Outcome) {
					h.latency += r.Duration.Seconds() * 1000
					h.requests++
				}
				return true
			})(e)
		}
		return true
	})
	if err != nil {
		return nil, err
	}
	rows := make([]*behaviorSession, 0, len(sessions))
	for _, s := range sessions {
		if len(s.events) > 0 {
			rows = append(rows, s)
		}
	}
	slices.SortFunc(rows, func(a, b *behaviorSession) int {
		if n := a.start.Compare(b.start); n != 0 {
			return n
		}
		return cmp.Or(cmp.Compare(a.user, b.user), cmp.Compare(a.id, b.id))
	})
	activity := make([][]row, 7)
	for day := range heat {
		activity[day] = make([]row, 24)
		for hour, v := range heat[day] {
			avg := any(nil)
			if v.requests > 0 {
				avg = v.latency / float64(v.requests)
			}
			activity[day][hour] = row{"count": v.count, "requests": v.requests, "avg_ms": avg}
		}
	}
	var durations, actionCounts []int
	personaStats := map[string]row{}
	journeys := []row{}
	steps := q["step"]
	for _, s := range rows {
		slices.SortStableFunc(s.events, func(a, b behaviorStep) int { return cmp.Or(a.virtual.Compare(b.virtual), a.wall.Compare(b.wall)) })
		for _, e := range s.events {
			s.actions = append(s.actions, e.action)
		}
		if !q.Has("step") && len(steps) < 3 && len(s.actions) > len(steps) {
			steps = s.actions[:min(3, len(s.actions))]
		}
	}
	if len(steps) == 1 && steps[0] == "" {
		steps = nil
	}
	counts := make([]int, len(steps))
	missed := make([][]row, len(steps))
	for i, s := range rows {
		n := 0
		reason := "No later matching action"
		for _, e := range s.events {
			if n == len(steps) {
				break
			}
			if e.action == steps[n] {
				if e.outcome != "" && e.outcome != "success" {
					reason = e.outcome
					continue
				}
				counts[n]++
				n++
				reason = "No later matching action"
			}
		}
		s.goal = n > 0 && n == len(steps)
		if n < len(steps) && len(missed[n]) < 10 {
			missed[n] = append(missed[n], row{"user_id": s.user, "session_id": s.id, "reason": reason})
		}
		if preview {
			continue
		}
		durations = append(durations, int(s.end.Sub(s.start).Minutes()))
		actionCounts = append(actionCounts, len(s.actions))
		r := personaStats[s.persona]
		if r == nil {
			r = row{"persona": s.persona, "sessions": 0, "goals": 0, "actions": 0}
			personaStats[s.persona] = r
		}
		r["sessions"] = r["sessions"].(int) + 1
		r["actions"] = r["actions"].(int) + len(s.actions)
		if s.goal {
			r["goals"] = r["goals"].(int) + 1
		}
		if i >= len(rows)-5000 && (q.Get("page") == "" || q.Get("page") == "journeys") {
			journeys = append(journeys, row{"user_id": s.user, "session_id": s.id, "persona": s.persona, "actions": s.actions[:min(5, len(s.actions))], "exited": s.exited, "goal": s.goal})
		}
	}
	funnel := row{"steps": steps, "counts": counts, "missed": missed}
	if preview {
		return json.Marshal(row{"funnel": funnel})
	}
	personRows := []row{}
	for _, r := range personaStats {
		personRows = append(personRows, r)
	}
	slices.SortFunc(personRows, func(a, b row) int { return strings.Compare(a["persona"].(string), b["persona"].(string)) })
	keys := func(m map[string]int) []row {
		out := []row{}
		for k, n := range m {
			out = append(out, row{"name": k, "count": n})
		}
		slices.SortFunc(out, func(a, b row) int {
			if c := cmp.Compare(b["count"].(int), a["count"].(int)); c != 0 {
				return c
			}
			return strings.Compare(a["name"].(string), b["name"].(string))
		})
		return out
	}
	actionRows := keys(actions)
	return json.Marshal(row{"activity": activity, "sessions": journeys, "sessions_truncated": len(rows) > 5000, "session_count": len(rows), "session_minutes": durations, "actions_per_session": actionCounts, "personas": personRows, "actions": actionRows, "funnel": funnel})
}
