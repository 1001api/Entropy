package config

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Calibration uses aggregate observations only. Both periods describe neutral
// decisions, before personality, routine, response and failure adjustments.
type Observations struct {
	P50       time.Duration
	P95       time.Duration
	LeaveRate *float64 `yaml:"leave_rate"`
}

func ReadObservations(path string) (Observations, Observations, error) {
	var periods struct{ Training, Validation Observations }
	err := read(path, &periods)
	if err != nil {
		return Observations{}, Observations{}, err
	}
	t, v := periods.Training, periods.Validation
	for _, p := range []Observations{t, v} {
		if p.P50 <= 250*time.Millisecond || p.P95 < p.P50 || p.P95 >= time.Minute {
			return t, v, errors.New("training and validation require uncensored durations 250ms < p50 <= p95 < 1m")
		}
		if r := p.LeaveRate; r != nil && !(*r >= 0 && *r < 1) {
			return t, v, errors.New("leave_rate must be in [0, 1)")
		}
	}
	if (t.LeaveRate == nil) != (v.LeaveRate == nil) {
		return t, v, fmt.Errorf("%s: provide leave_rate in both periods or neither", path)
	}
	return t, v, nil
}

const normal95 = 1.6448536269514722

// The log-normal quantile at z is median × exp(spread × z).
func (p Observations) Fit() Behavior {
	b := defaults
	b.ThinkMedian = p.P50
	b.ThinkSpread = math.Log(float64(p.P95)/float64(p.P50)) / normal95
	if r := p.LeaveRate; r != nil {
		b.LeaveOdds = *r / (1 - *r)
	}
	return b
}

func (p Observations) TimingError(b Behavior) float64 {
	median := b.ThinkMedian.Seconds()
	tail := min(60, median*math.Exp(b.ThinkSpread*normal95))
	return (math.Abs(math.Log(median/p.P50.Seconds())) + math.Abs(math.Log(tail/p.P95.Seconds()))) / 2
}
