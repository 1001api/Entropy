package metrics

import (
	"encoding/json"
	"errors"
	"math"
	"time"
)

type Request struct {
	Method, Endpoint, Outcome string
	Status                    int
	Rejected                  bool
	Duration                  time.Duration
	Counters                  map[string]float64 `json:",omitempty"`
}

type Event struct {
	Requests       []Request     `json:",omitempty"`
	Activity       string        `json:",omitempty"`
	Step           int           `json:",omitempty"`
	Iteration      int           `json:",omitempty"`
	More           bool          `json:",omitempty"`
	ActionDuration time.Duration `json:",omitempty"`

	UserID, SessionID, Generation int64
	// Labels and path template come from configuration, never a resolved request.
	Action, Method, Endpoint, Outcome string
	Rejected                          bool
	Status                            int
	Virtual, Wall                     time.Time
	Duration, Lag                     time.Duration
	Counters                          map[string]float64
}

func Delta(op string, value any) (float64, error) {
	if op != "add" && op != "increment" {
		return 0, errors.New("unknown metric operation")
	}
	switch n := value.(type) {
	case json.Number:
		if v, err := n.Float64(); err == nil {
			return Delta(op, v)
		}
	case float64:
		if !math.IsNaN(n) && !math.IsInf(n, 0) {
			return n, nil
		}
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	}
	return 0, errors.New("metric requires a finite number")
}

func (e Event) Failed() bool { return e.Endpoint != "" && e.Outcome != "success" && !e.Rejected }

// Expand a page only for reports that count individual HTTP requests.
func PerRequest(visit func(Event) bool) func(Event) bool {
	return func(e Event) bool {
		if len(e.Requests) == 0 {
			return visit(e)
		}
		children := e.Requests
		e.Requests = nil
		for _, r := range children {
			e.Method, e.Endpoint, e.Outcome, e.Status, e.Rejected, e.Duration, e.Counters = r.Method, r.Endpoint, r.Outcome, r.Status, r.Rejected, r.Duration, r.Counters
			if !visit(e) {
				return false
			}
		}
		return true
	}
}
