package store

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type Runtime struct {
	Busy, InFlight atomic.Int64
	Workers        atomic.Int64
	mu             sync.Mutex
	samples        []Sample
}

type Sample struct {
	At           time.Time
	Open, Flight int64
	Queue        int
	Speed        float64
	CPU          *float64
}

// Keep one sample per wall second for the current process only.
func (l *Local) SampleRuntime(ctx context.Context, saves <-chan LocalResult) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last, cpu := time.Now(), processCPU()
	r := &l.Runtime
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			next := processCPU()
			world, _, _ := l.DashboardState()
			s := Sample{At: now, Open: l.OpenSessions.Load(), Flight: r.InFlight.Load(), Queue: len(saves), Speed: world.At(now).Sub(world.At(last)).Seconds() / now.Sub(last).Seconds()}
			if cpu >= 0 && next >= cpu {
				pct := 100 * (next - cpu) / now.Sub(last).Seconds()
				s.CPU = &pct
			}
			last, cpu = now, next
			r.mu.Lock()
			if len(r.samples) >= 6*3600 {
				r.samples = r.samples[1:]
			}
			r.samples = append(r.samples, s)
			r.mu.Unlock()
		}
	}
}

func (r *Runtime) Samples(since time.Time) []Sample {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := len(r.samples)
	for i > 0 && !r.samples[i-1].At.Before(since) {
		i--
	}
	return append([]Sample(nil), r.samples[i:]...)
}
