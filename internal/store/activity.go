package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"entropy/internal/metrics"
	"github.com/cockroachdb/pebble/v2"
)

type RecentVisitor struct {
	UserID int64     `json:"user_id"`
	Action string    `json:"action"`
	Wall   time.Time `json:"wall"`
}

type Activity struct {
	Total      int64            `json:"total"`
	Actions    map[string]int64 `json:"actions"`
	Visitors   []RecentVisitor  `json:"visitors"`
	Requests   int64            `json:"requests"`
	Errors     int64            `json:"errors"`
	DurationMS float64          `json:"duration_ms"`
}

func (a *Activity) add(e metrics.Event) {
	a.Total++
	a.Actions[e.Action]++
	metrics.PerRequest(func(r metrics.Event) bool {
		if r.Endpoint != "" {
			a.Requests++
			a.DurationMS += r.Duration.Seconds() * 1000
			if r.Failed() {
				a.Errors++
			}
		}
		return true
	})(e)

	// Batches may commit out of wall-clock order. Keep one latest entry per visitor.
	for i, v := range a.Visitors {
		if v.UserID == e.UserID {
			if v.Wall.After(e.Wall) {
				return
			}
			a.Visitors = slices.Delete(a.Visitors, i, i+1)
			break
		}
	}
	i := 0
	for i < len(a.Visitors) && a.Visitors[i].Wall.After(e.Wall) {
		i++
	}
	if i < 10 {
		a.Visitors = slices.Insert(a.Visitors, i, RecentVisitor{e.UserID, e.Action, e.Wall})
		if len(a.Visitors) > 10 {
			a.Visitors = a.Visitors[:10]
		}
	}
}

func (l *Local) Activity() (Activity, error) {
	var a Activity
	err := l.get([]byte("activity"), &a)
	return a, err
}

// Only worlds created before the aggregate existed need a history scan.
func (l *Local) loadActivity(ctx context.Context) (Activity, error) {
	a, err := l.Activity()
	if !errors.Is(err, pebble.ErrNotFound) {
		return a, err
	}
	a.Actions = map[string]int64{}
	a.Visitors = []RecentVisitor{}
	it, err := l.DB.NewIter(&pebble.IterOptions{LowerBound: []byte("h/"), UpperBound: []byte("h0")})
	if err != nil {
		return a, err
	}
	defer it.Close()
	for ok := it.First(); ok; ok = it.Next() {
		if err := ctx.Err(); err != nil {
			return a, err
		}
		var e metrics.Event
		if err := json.Unmarshal(it.Value(), &e); err != nil {
			return a, err
		}
		a.add(e)
	}
	return a, it.Error()
}
