package dashboard

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"

	"entropy/internal/store"
)

func heartbeat(now, last, next time.Time, busy int64) string {
	switch {
	case next.IsZero():
		return "Exhausted"
	case now.Sub(next) >= 30*time.Second && now.Sub(last) >= 30*time.Second:
		return "Stalled"
	case now.Sub(next) >= time.Second:
		return "Delayed"
	case busy > 0 || now.Sub(last) < 10*time.Second || !next.After(now):
		return "Active"
	default:
		return "Quiet"
	}
}

func (d *dashboard) schedule(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	minutes, err := strconv.Atoi(q.Get("minutes"))
	offset, e := number(r, "offset", 0, 1<<31-1)
	if err != nil || !slices.Contains([]int{15, 60, 360, 1440}, minutes) || e != nil {
		http.Error(w, "invalid schedule range", 400)
		return
	}
	world, c, visitors, history := d.local.Schedule()
	defer visitors.Release()
	now := time.Now()
	var last, local time.Time
	if !world.Wall.IsZero() {
		if world.Scale == 0 {
			now = world.Wall
		}
		local = world.At(now).In(c.Zone)
		activity, err := d.local.Activity()
		if err != nil {
			respond(w, nil, err)
			return
		}
		if len(activity.Visitors) > 0 {
			last = activity.Visitors[0].Wall
		}
	}
	var past, future [15]int
	pastWidth := time.Duration(min(minutes, 360)) * time.Minute / 15
	width := time.Duration(minutes) * time.Minute / 15
	for _, b := range history {
		if b.Count == 0 {
			continue
		}
		age := now.Sub(time.Unix(b.Second, 0))
		if age >= 0 && age < 15*pastWidth {
			past[14-age/pastWidth] += b.Count
		}
	}
	states, personas := map[string]int{}, map[string]int{}
	var next store.Appointment
	overdue := 0
	compare := func(i, j int) int {
		a, b := visitors.At(i), visitors.At(j)
		if a.Churned != b.Churned {
			if a.Churned {
				return 1
			}
			return -1
		}
		if a.Due.Equal(b.Due) {
			return int(a.ID - b.ID)
		}
		return a.Due.Compare(b.Due)
	}

	var matches []int
	count := 0
	persona, filterPersona, filterState := q.Get("persona"), q.Has("persona"), q.Get("state")
	for i := range visitors.Len() {
		a := visitors.At(i)
		if !a.Churned {
			if next.ID == 0 || a.Due.Before(next.Due) {
				next = a
			}
			wait := a.Due.Sub(now)
			if world.Scale > 0 && wait <= 0 {
				overdue++
			}
			if wait >= 0 && wait < width*15 {
				future[wait/width]++
			}
		}
		personas[a.Persona]++
		if filterPersona && persona != a.Persona {
			continue
		}
		state := a.State(local)
		states[state]++
		if filterState == "" || state == filterState {
			count++
			// Keep just the earliest rows for the common shallow pages.
			if offset > 100 {
				matches = append(matches, i)
				continue
			}
			limit := offset + 10
			if len(matches) == limit && compare(i, matches[limit-1]) >= 0 {
				continue
			}
			pos, _ := slices.BinarySearchFunc(matches, i, compare)
			matches = slices.Insert(matches, pos, i)
			if len(matches) > limit {
				matches = matches[:limit]
			}
		}
	}
	if offset > 100 {
		slices.SortFunc(matches, compare)
	}
	rows := []row{}
	start := min(offset, len(matches))
	for _, i := range matches[start : start+min(10, len(matches)-start)] {
		a := visitors.At(i)
		item := row{"id": a.ID, "persona": a.Persona, "state": a.State(local), "due": a.Due, "reason": a.Reason, "check": a.Check()}
		if a.Churned {
			delete(item, "due")
		}
		rows = append(rows, item)
	}
	status := "Frozen"
	if world.Wall.IsZero() {
		status = "Unstarted"
	} else if world.Scale > 0 {
		status = heartbeat(now, last, next.Due, d.local.Runtime.Busy.Load())
	}
	out := row{"status": status, "now": now, "total": visitors.Len(), "overdue": overdue, "states": states, "personas": personas, "matches": count, "rows": rows, "past": past, "future": future}
	if next.ID != 0 {
		out["next"] = row{"id": next.ID, "due": next.Due, "persona": next.Persona, "state": next.State(local), "check": next.Check()}
	}
	if !last.IsZero() {
		out["last"] = last
	}
	data, err := json.Marshal(out)
	respond(w, data, err)
}
