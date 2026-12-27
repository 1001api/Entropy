package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/pebble/v2"

	"entropy/internal/metrics"
	"entropy/internal/store"
)

type traffic struct{ Total, Errors, Rejected int }

func (b *traffic) count(e metrics.Event) {
	b.Total++
	if e.Failed() {
		b.Errors++
	} else if e.Rejected {
		b.Rejected++
	}
}

type activityStats struct {
	Events, Sessions, Requests, Errors, Rejected int
	Preview                                      []string
	FirstFailure                                 string
}

func (a *activityStats) record(e metrics.Event) {
	a.Events++
	if e.Action == "wake" {
		a.Sessions++
	}
	if len(a.Preview) < 4 {
		a.Preview = append(a.Preview, e.Action)
	}
	metrics.PerRequest(func(r metrics.Event) bool {
		if r.Endpoint != "" {
			a.Requests++
		}
		if r.Failed() {
			a.Errors++
			if a.FirstFailure == "" {
				a.FirstFailure = e.Action
			}
		}
		if r.Rejected {
			a.Rejected++
		}
		return true
	})(e)
}

func historyPrefix(id int64) string { return fmt.Sprintf("h/%020d", id) }

// Session IDs are the generation of the wake event, scoped to a visitor.
func (d *dashboard) journey(ctx context.Context, user, session int64, visit func(metrics.Event) bool) error {
	return scanFrom(ctx, d.local, historyPrefix(user), fmt.Sprintf("%020d", session), true, func(e metrics.Event) bool {
		return e.SessionID == session && visit(e)
	})
}

func (d *dashboard) explore(ctx context.Context, path string, id int64, limit, offset int, q url.Values) (json.RawMessage, error) {
	rows := []row{}
	add := func(r row) bool {
		if offset > 0 {
			offset--
			return true
		}
		rows = append(rows, r)
		return len(rows) <= limit
	}
	now := time.Now()
	result := row{"end": now}
	search := strings.ToLower(strings.TrimSpace(q.Get("search")))
	state := q.Get("state")
	var err, inner error
	switch path {
	case "users":
		order := q.Get("sort")
		type ranked struct {
			id    int64
			score int
		}
		var ranks []ranked
		// Sorting needs lifetime totals for the entire population. Read history once,
		// avoiding a separate iterator per visitor. Ordinary pages only read visible IDs.
		scores := map[int64]int{}
		if (order == "Activity" || order == "Failures" || order == "Sessions") && search == "" {
			err = scan(ctx, d.local, "h", func(e metrics.Event) bool {
				switch order {
				case "Sessions":
					if e.Action == "wake" {
						scores[e.UserID]++
					}
				case "Failures":
					metrics.PerRequest(func(r metrics.Event) bool {
						if r.Failed() {
							scores[e.UserID]++
						}
						return true
					})(e)
				default:
					scores[e.UserID]++
				}
				return true
			})
			if err != nil {
				return nil, err
			}
		} else {
			order = ""
		}
		visit := func(u store.LocalUser) bool {
			v := visitor(u)
			if state != "" && v["state"] != state || q.Get("persona") != "" && u.User.Persona != q.Get("persona") {
				return true
			}
			var a activityStats
			if order != "" {
				ranks = append(ranks, ranked{u.User.ID, scores[u.User.ID]})
				return true
			}
			if offset > 0 {
				offset--
				return true
			}
			inner = scan(ctx, d.local, historyPrefix(u.User.ID), func(e metrics.Event) bool { a.record(e); return true })
			if inner != nil {
				return false
			}
			v["stats"] = a
			return add(v)
		}
		if search != "" {
			n, parseErr := strconv.ParseInt(search, 10, 64)
			if parseErr == nil && n > 0 {
				u, e := d.local.User(n)
				if e == nil {
					visit(u)
				} else if !errors.Is(e, pebble.ErrNotFound) {
					err = e
				}
			}
		} else {
			err = scan(ctx, d.local, "u", visit)
		}
		if order != "" && err == nil && inner == nil {
			slices.SortStableFunc(ranks, func(a, b ranked) int { return cmp.Compare(b.score, a.score) })
			order = ""
			for _, rank := range ranks[min(offset, len(ranks)):] {
				offset = 0
				u, e := d.local.User(rank.id)
				if e != nil {
					return nil, e
				}
				if !visit(u) {
					break
				}
			}
		}
	case "sessions":
		err = scan(ctx, d.local, "s", func(s store.LocalSession) bool {
			if search != "" && search != strconv.FormatInt(s.UserID, 10) {
				return true
			}
			end := now
			status := "Active"
			if s.Ended != nil {
				end = *s.Ended
				status = "Completed"
			}
			elapsed := end.Sub(s.Started)
			if state == "Short" && elapsed >= time.Minute || state == "Long" && elapsed < 5*time.Minute || state == "Active" && s.Ended != nil {
				return true
			}
			var a activityStats
			var last metrics.Event
			inner = d.journey(ctx, s.UserID, s.ID, func(e metrics.Event) bool { a.record(e); last = e; return true })
			if inner != nil {
				return false
			}
			if s.Ended != nil && (!last.Wall.Equal(*s.Ended) || last.Outcome == "uncertain" || last.Outcome == "interrupted") {
				status = "Interrupted"
			}
			if state == "Failed" && a.Errors == 0 || (state == "Completed" || state == "Interrupted") && status != state {
				return true
			}
			return add(row{"session_id": s.ID, "user_id": s.UserID, "started_at": s.Started, "ended_at": s.Ended, "elapsed": elapsed.Milliseconds(), "state": status, "stats": a})
		})
	case "users/{id}/events":
		if q.Has("session") {
			session, parseErr := strconv.ParseInt(q.Get("session"), 10, 64)
			if parseErr == nil && session > 0 {
				err = d.journey(ctx, id, session, func(e metrics.Event) bool { return add(historyRow(e)) })
			}
		} else {
			err = scan(ctx, d.local, historyPrefix(id), func(e metrics.Event) bool { return add(historyRow(e)) })
		}
	case "events":
		minutes, _ := strconv.Atoi(q.Get("minutes"))
		var bins [60]traffic
		if minutes > 0 {
			result["bins"] = &bins
		}
		err = d.filteredEvents(ctx, q, false, func(e metrics.Event) bool {
			if search != "" {
				unmatched := metrics.PerRequest(func(r metrics.Event) bool {
					return !strings.Contains(strings.ToLower(fmt.Sprint(r.UserID, " ", r.Action, " ", r.Method, " ", r.Endpoint, " ", r.Status, " ", r.Outcome)), search)
				})(e)
				if unmatched {
					return true
				}
			}
			if minutes > 0 {
				i := max(0, min(59, 59-int(now.Sub(e.Wall)/(time.Duration(minutes)*time.Second))))
				bins[i].Total++
				var failed, rejected bool
				metrics.PerRequest(func(r metrics.Event) bool {
					failed = failed || r.Failed()
					rejected = rejected || r.Rejected
					return true
				})(e)
				if failed {
					bins[i].Errors++
				} else if rejected {
					bins[i].Rejected++
				}
			}
			if offset > 0 {
				offset--
			} else if len(rows) <= limit {
				add(historyRow(e))
			}
			return minutes > 0 || len(rows) <= limit
		})
	}
	if err != nil {
		return nil, err
	}
	if inner != nil {
		return nil, inner
	}
	result["rows"] = rows[:min(limit, len(rows))]
	result["more"] = len(rows) > limit
	return json.Marshal(result)
}
