package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"math"
	"net/url"
	"os"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"time"

	"entropy/internal/config"
	m "entropy/internal/metrics"
)

type distribution struct {
	durations        []time.Duration
	errors, rejected int
}

func (g *distribution) add(e m.Event) {
	g.durations = append(g.durations, e.Duration)
	if e.Rejected {
		g.rejected++
	} else if e.Outcome != "success" {
		g.errors++
	}
}

func (g *distribution) stats() row {
	n := len(g.durations)
	out := row{"count": n, "errors": g.errors, "rejected": g.rejected}
	if n > 0 {
		slices.Sort(g.durations)
		out["error_rate"] = float64(g.errors) / float64(n)
		out["success_rate"] = float64(n-g.errors-g.rejected) / float64(n)
		out["rejection_rate"] = float64(g.rejected) / float64(n)
		for _, p := range []int{50, 95, 99} {
			out["p"+strconv.Itoa(p)+"_ms"] = g.durations[(n*p-1)/100].Seconds() * 1000
		}
	}
	return out
}

type groups map[string]*distribution

func (g groups) add(key string, e m.Event) {
	if g[key] == nil {
		g[key] = &distribution{}
	}
	g[key].add(e)
}
func (g groups) rows() []row {
	rows := []row{}
	for _, name := range slices.Sorted(maps.Keys(g)) {
		r := g[name].stats()
		r["name"] = name
		rows = append(rows, r)
	}
	slices.SortStableFunc(rows, func(a, b row) int { return cmp.Compare(b["count"].(int), a["count"].(int)) })
	return rows
}

func reportAnomalies(series []row) []row {
	values := make([]float64, 0, len(series))
	for _, r := range series {
		if n, ok := r["p95_ms"].(float64); ok && n > 0 {
			values = append(values, n)
		}
	}
	if len(values) < 4 {
		return []row{}
	}
	slices.Sort(values)
	median := (values[(len(values)-1)/2] + values[len(values)/2]) / 2
	threshold := math.Max(median*2, median+100)
	out := []row{}
	for i, r := range series {
		p95, _ := r["p95_ms"].(float64)
		requests, _ := r["requests"].(int)
		if requests >= 3 && p95 >= threshold {
			out = append(out, row{"bucket": i, "time": r["time"], "signal": "latency", "p95_ms": p95, "baseline_p95_ms": median, "requests": requests})
		}
	}
	return out
}

type bucket struct {
	distribution
	visitors map[int64]bool
}

func (b *bucket) seen(id int64) {
	if b.visitors == nil {
		b.visitors = map[int64]bool{}
	}
	b.visitors[id] = true
}
func (b *bucket) summary(span time.Duration) row {
	r := b.stats()
	r["requests"] = len(b.durations)
	r["rps"] = float64(len(b.durations)) / span.Seconds()
	r["visitors"] = len(b.visitors)
	return r
}

type window struct {
	bucket
	endpoints groups
}

func stateName(e m.Event) string { return cmp.Or(e.Activity, e.Action, "Unknown") }

func reportEventMatches(e m.Event, q url.Values) bool {
	if q.Get("feature") != "" {
		feature, _, _ := strings.Cut(e.Action, ".")
		if q.Get("feature") != feature {
			return false
		}
	}
	if !q.Has("endpoint") && !q.Has("outcome") && !q.Has("status") && q.Get("failed") != "1" {
		return true
	}
	matched := false
	m.PerRequest(func(r m.Event) bool {
		endpoint := cmp.Or(r.Method, "?") + " " + r.Endpoint
		code, class := strconv.Itoa(r.Status), strconv.Itoa(r.Status/100)+"xx"
		if r.Status == 0 {
			class = "No response"
		}
		if q.Get("endpoint") != "" && q.Get("endpoint") != endpoint {
			return true
		}
		if q.Get("outcome") != "" && q.Get("outcome") != r.Outcome {
			return true
		}
		if q.Get("status") != "" && q.Get("status") != code && q.Get("status") != class {
			return true
		}
		if q.Get("failed") == "1" && !r.Failed() {
			return true
		}
		matched = true
		return true
	})(e)
	return matched
}

func (w *window) summary(span time.Duration) row {
	r := w.bucket.summary(span)
	endpoints := w.endpoints.rows()
	for _, v := range endpoints {
		name := v["name"].(string)
		method, path, _ := strings.Cut(name, " ")
		v["method"], v["path"] = method, path
	}
	r["endpoints"] = endpoints
	return r
}

type breakdown map[string]map[string]int

func (b breakdown) add(key, label string) {
	if b[key] == nil {
		b[key] = map[string]int{}
	}
	b[key][label]++
}
func (b breakdown) rows(key string) []row {
	rows := []row{}
	for _, name := range slices.Sorted(maps.Keys(b)) {
		counts := b[name]
		total, top := 0, ""
		for _, k := range slices.Sorted(maps.Keys(counts)) {
			total += counts[k]
			if counts[k] > counts[top] {
				top = k
			}
		}
		rows = append(rows, row{key: name, "count": total, "top": top, "counts": counts})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return cmp.Compare(b["count"].(int), a["count"].(int)) })
	return rows
}

func coverage(c *config.Config, endpoints groups, seen map[string]bool) row {
	all := map[string]bool{}
	missingActions := []string{}
	var collect func(config.Action)
	collect = func(a config.Action) {
		if a.Path != "" {
			path, _, _ := strings.Cut(a.Path, "?")
			all[a.Method+" "+path] = true
		}
		for _, s := range a.Steps {
			collect(s)
		}
		for _, s := range a.Parallel {
			collect(s)
		}
	}
	if c != nil {
		for _, actions := range []map[string]config.Action{c.Actions, c.Auth} {
			for name, a := range actions {
				collect(a)
				if !seen[name] {
					missingActions = append(missingActions, name)
				}
			}
		}
	}
	missing := []string{}
	for name := range all {
		if endpoints[name] == nil {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	slices.Sort(missingActions)
	return row{"endpoints": len(all) - len(missing), "total": len(all), "missing": missing, "missing_actions": missingActions}
}

const bucketCount = 30

type cachedReport struct {
	data  json.RawMessage
	until time.Time
}

// RSS is optional on systems without Linux process accounting.
func memoryStats() row {
	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/gc/heap/live:bytes"},
	}
	metrics.Read(samples)
	const mib = 1 << 20
	out := row{
		"heap_mb":      float64(samples[0].Value.Uint64()) / mib,
		"go_memory_mb": float64(samples[1].Value.Uint64()-samples[2].Value.Uint64()) / mib,
	}
	if live := samples[3].Value.Uint64(); live > 0 {
		out["live_heap_mb"] = float64(live) / mib
	}
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return out
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, _ := strings.Cut(line, ":")
		if key != "VmRSS" && key != "VmHWM" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) != 2 || fields[1] != "kB" {
			continue
		}
		if kb, err := strconv.ParseUint(fields[0], 10, 64); err == nil {
			name := "rss_mb"
			if key == "VmHWM" {
				name = "peak_rss_mb"
			}
			out[name] = float64(kb) / 1024
		}
	}
	return out
}

func (d *dashboard) report(ctx context.Context, minutes int, q url.Values) (json.RawMessage, error) {
	end := time.Now()
	if len(q) == 1 {
		d.reportMu.Lock()
		defer d.reportMu.Unlock()
		if cached := d.reports[minutes]; end.Before(cached.until) {
			return cached.data, nil
		}
	} else if q.Has("end") {
		end, _ = time.Parse(time.RFC3339Nano, q.Get("end"))
	}
	span := time.Duration(minutes) * time.Minute
	width := span / bucketCount
	start := end.Add(-span)
	selected := -1
	if q.Has("bucket") {
		selected, _ = strconv.Atoi(q.Get("bucket"))
		start = start.Add(time.Duration(selected) * width)
		span = width
		end = start.Add(width)
	}
	compare := minutes < 360 && selected < 0 && time.Since(start.Add(-span)) <= 6*time.Hour
	cutoff := start
	if compare {
		cutoff = start.Add(-span)
	}
	if q.Has("since") {
		since, _ := time.Parse(time.RFC3339Nano, q.Get("since"))
		if since.After(cutoff) {
			cutoff = since
		}
	}
	current, previous := window{endpoints: groups{}}, window{endpoints: groups{}}
	var buckets [bucketCount]bucket
	actions, features := groups{}, groups{}
	outcomes, rejections, statuses := breakdown{}, breakdown{}, breakdown{}
	counters := map[string]float64{}
	requesting, seen := map[int64]bool{}, map[string]bool{}
	personaNames := map[int64]string{}
	var err error
	if q.Get("persona") != "" {
		personaNames, err = d.personaNames(ctx)
		if err != nil {
			return nil, err
		}
	}
	latestStates := map[int64]string{}
	stateHistory := make([]map[int64]string, bucketCount)
	for i := range stateHistory {
		stateHistory[i] = map[int64]string{}
	}
	actionOutcomes := map[string]map[string]int{}
	heat := make([][]*distribution, 7)
	for i := range heat {
		heat[i] = make([]*distribution, 24)
	}
	attempts := []row{}
	var b *bucket
	var prior bool
	visit := m.PerRequest(func(e m.Event) bool {
		if persona := q.Get("persona"); persona != "" && personaNames[e.UserID] != persona {
			return true
		}
		if e.Endpoint == "" {
			return true
		}
		endpoint := cmp.Or(e.Method, "?") + " " + e.Endpoint
		feature, _, _ := strings.Cut(e.Action, ".")
		code := strconv.Itoa(e.Status)
		class := strconv.Itoa(e.Status/100) + "xx"
		if e.Status == 0 {
			class = "No response"
		}
		if s := q.Get("status"); s != "" && s != code && s != class {
			return true
		}
		if s := q.Get("endpoint"); s != "" && s != endpoint {
			return true
		}
		if s := q.Get("outcome"); s != "" && s != e.Outcome {
			return true
		}
		if s := q.Get("feature"); s != "" && s != feature {
			return true
		}
		if q.Get("failed") == "1" && !e.Failed() {
			return true
		}
		if prior {
			previous.add(e)
			previous.endpoints.add(endpoint, e)
			return true
		}
		current.add(e)
		current.endpoints.add(endpoint, e)
		b.add(e)
		requesting[e.UserID] = true
		seen[e.Action] = true
		features.add(feature, e)
		statuses.add(class, code)
		if e.Rejected {
			rejections.add(e.Outcome, endpoint)
		} else if e.Failed() {
			outcomes.add(e.Outcome, endpoint)
		}
		for k, v := range e.Counters {
			counters[k] += v
		}
		localWall := e.Wall.In(wib)
		wd, hour := int(localWall.Weekday()), localWall.Hour()
		if heat[wd][hour] == nil {
			heat[wd][hour] = &distribution{}
		}
		heat[wd][hour].add(e)
		if len(attempts) < 30 && len(q) > 1 {
			attempts = append(attempts, historyRow(e))
		}
		return true
	})
	err = scan(ctx, d.local, "e", func(e m.Event) bool {
		if e.Wall.Before(cutoff) {
			return false
		}
		if !e.Wall.Before(end) {
			return true
		}
		localWall := e.Wall.In(wib)
		if q.Has("weekday") && q.Get("weekday") != strconv.Itoa(int(localWall.Weekday())) {
			return true
		}
		if q.Has("hour") && q.Get("hour") != strconv.Itoa(localWall.Hour()) {
			return true
		}
		if s := q.Get("action"); s != "" && s != e.Action {
			return true
		}
		if persona := q.Get("persona"); persona != "" && personaNames[e.UserID] != persona {
			return true
		}
		if !reportEventMatches(e, q) {
			return true
		}
		prior = e.Wall.Before(start)
		if prior {
			previous.seen(e.UserID)
		} else {
			current.seen(e.UserID)
			b = &buckets[e.Wall.Sub(start)/width]
			b.seen(e.UserID)
			state := stateName(e)
			if _, exists := latestStates[e.UserID]; !exists {
				latestStates[e.UserID] = state
			}
			bucketIndex := e.Wall.Sub(start) / width
			if _, exists := stateHistory[bucketIndex][e.UserID]; !exists {
				stateHistory[bucketIndex][e.UserID] = state
			}
			if !e.More && (e.Endpoint != "" || len(e.Requests) > 0) {
				outcome := "success"
				m.PerRequest(func(r m.Event) bool {
					if r.Rejected && outcome != "error" {
						outcome = "rejected"
					}
					if r.Failed() {
						outcome = "error"
					}
					return true
				})(e)
				if actionOutcomes[e.Action] == nil {
					actionOutcomes[e.Action] = map[string]int{}
				}
				actionOutcomes[e.Action][outcome]++
			}
			if !e.More && (e.Endpoint != "" || len(e.Requests) > 0) && !q.Has("endpoint") && !q.Has("status") && !q.Has("outcome") && !q.Has("failed") {
				feature, _, _ := strings.Cut(e.Action, ".")
				if q.Get("feature") == "" || q.Get("feature") == feature {
					a := e
					if a.Step > 0 {
						a.Duration = a.ActionDuration
					}
					actions.add(a.Action, a)
				}
			}
		}
		return visit(e)
	})
	if err != nil {
		return nil, err
	}
	now := current.summary(span)
	now["requesting"], now["features"], now["actions"], now["counters"] = len(requesting), features.rows(), actions.rows(), counters
	now["status_classes"], now["reasons"], now["rejections"] = statuses.rows("status"), outcomes.rows("reason"), rejections.rows("reason")
	series := []row{}
	stateCounts := map[string]int{}
	for _, name := range latestStates {
		stateCounts[name]++
	}
	stateRows := []row{}
	for _, name := range slices.Sorted(maps.Keys(stateCounts)) {
		stateRows = append(stateRows, row{"name": name, "visitors": stateCounts[name]})
	}
	stateSeries := make([]row, 0, len(stateHistory))
	for i := 0; i < int(span/width); i++ {
		r := buckets[i].summary(width)
		r["time"] = start.Add(time.Duration(i) * width)
		series = append(series, r)
		counts := map[string]int{}
		for _, name := range stateHistory[i] {
			counts[name]++
		}
		stateSeries = append(stateSeries, row{"time": start.Add(time.Duration(i) * width), "states": counts})
	}
	outcomeRows := []row{}
	for _, name := range slices.Sorted(maps.Keys(actionOutcomes)) {
		c := actionOutcomes[name]
		outcomeRows = append(outcomeRows, row{"name": name, "success": c["success"], "error": c["error"], "rejected": c["rejected"]})
	}
	heatRows := []row{}
	for day := range heat {
		for hour, g := range heat[day] {
			if g != nil {
				s := g.stats()
				heatRows = append(heatRows, row{"weekday": day, "hour": hour, "count": s["count"], "p50_ms": s["p50_ms"], "p95_ms": s["p95_ms"]})
			}
		}
	}
	anomalies := reportAnomalies(series)
	_, cfg, population := d.local.DashboardState()
	rt := &d.local.Runtime
	samples := rt.Samples(start)
	for _, s := range samples {
		if s.At.Before(end) {
			v := series[s.At.Sub(start)/width]
			v["open_sessions"], v["in_flight"] = s.Open, s.Flight
		}
	}
	runtime := memoryStats()
	runtime["population"] = population
	runtime["open_sessions"] = d.local.OpenSessions.Load()
	runtime["database_mb"] = float64(d.local.DB.Metrics().DiskSpaceUsage()) / (1 << 20)
	if workers := rt.Workers.Load(); workers > 0 {
		runtime["workers"], runtime["busy"], runtime["in_flight"] = workers, rt.Busy.Load(), rt.InFlight.Load()
		if len(samples) > 0 {
			s := samples[len(samples)-1]
			runtime["queue"], runtime["speed"], runtime["cpu_percent"] = s.Queue, s.Speed, s.CPU
		}
	}
	load := []row{}
	for _, sample := range samples {
		if !sample.At.Before(start) && sample.At.Before(end) {
			index := int(sample.At.Sub(start) / width)
			var latency any
			if index >= 0 && index < len(series) {
				latency = series[index]["p95_ms"]
			}
			load = append(load, row{"bucket": index, "time": sample.At, "in_flight": sample.Flight, "queue": sample.Queue, "cpu_percent": sample.CPU, "speed": sample.Speed, "p95_ms": latency})
		}
	}
	filters := row{}
	for _, key := range []string{"persona", "action", "endpoint", "outcome", "status", "failed", "feature"} {
		if q.Has(key) {
			filters[key] = q.Get(key)
		}
	}
	result := row{"minutes": minutes, "end": end, "start": start, "comparison_available": compare, "filters": filters, "current": now, "series": series, "attempts": attempts, "coverage": coverage(cfg, current.endpoints, seen), "runtime": runtime, "states": stateRows, "state_history": stateSeries, "action_outcomes": outcomeRows, "heatmap": heatRows, "load": load, "anomalies": anomalies}
	if compare {
		result["previous"] = previous.summary(span)
	}
	data, err := json.Marshal(result)
	if err == nil && len(q) == 1 {
		if d.reports == nil {
			d.reports = map[int]cachedReport{}
		}
		d.reports[minutes] = cachedReport{data, time.Now().Add(4 * time.Second)}
	}
	return data, err
}
