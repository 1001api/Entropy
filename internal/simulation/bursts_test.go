package simulation

import (
	"math/rand"
	"testing"
)

// Offline Poisson cluster experiment. No descendants are dispatched to a target.
func TestSocialBursts(t *testing.T) {
	const seconds = 3600
	for _, seed := range []int64{94, 2026, 7103} {
		r := rand.New(rand.NewSource(seed))
		var events []float64
		for at := r.ExpFloat64() / 5; at < seconds; at += r.ExpFloat64() / 5 {
			events = append(events, at)
		}
		independent := len(events)
		// Each event spawns Poisson(0.45) children with mean delay two seconds.
		for i := 0; i < len(events) && len(events) < 2*independent; i++ {
			for x := r.ExpFloat64(); x < .45 && len(events) < 2*independent; x += r.ExpFloat64() {
				if at := events[i] + 2*r.ExpFloat64(); at < seconds {
					events = append(events, at)
				}
			}
		}
		gain := float64(len(events)) / float64(independent)
		if gain <= 1 || gain >= 2 {
			t.Fatal("unexpected amplification or cap reached", gain)
		}
		for _, width := range []int{1, 10, 60} {
			dispersion := func(times []float64) float64 {
				counts := make([]int, seconds/width)
				for _, at := range times {
					counts[int(at)/width]++
				}
				mean := float64(len(times)) / float64(len(counts))
				var sum float64
				for _, n := range counts {
					d := float64(n) - mean
					sum += d * d
				}
				return sum / float64(len(times))
			}
			base, burst := dispersion(events[:independent]), dispersion(events)
			t.Logf("seed=%d gain=%.3f window=%ds variance/mean %.2f -> %.2f", seed, gain, width, base, burst)
			if burst <= base {
				t.Fatal("no clustering", width)
			}
		}
	}
}
