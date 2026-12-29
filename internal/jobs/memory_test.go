package jobs

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/simulation"
	"entropy/internal/store"
	"entropy/internal/testshop"
)

type shopSample struct {
	lag, http, elapsed time.Duration
}

type shopStats struct {
	samples                                                      []shopSample
	steps, visits, returns, logins, orders, rejections, failures int
}

func (r *shopStats) add(e metrics.Event, start time.Time) {
	r.steps++
	if e.Action == "wake" {
		r.visits++
		if e.Generation > 1 {
			r.returns++
		}
	}
	if e.Endpoint != "" {
		r.samples = append(r.samples, shopSample{e.Lag, e.Duration, e.Wall.Sub(start)})
		switch {
		case e.Rejected:
			r.rejections++
		case e.Outcome != "success":
			r.failures++
		case e.Action == "login":
			r.logins++
		case e.Action == "orders.checkout":
			r.orders++
		}
	}
}

// No claims, checkpoints, event storage, dashboard or maintenance run here.
func memoryShop(t testing.TB, c *config.Config, duration time.Duration) ([]shopStats, time.Duration) {
	t.Helper()
	start := time.Now()
	ctx, stop := context.WithTimeout(t.Context(), duration)
	defer stop()
	world := store.World{Seed: 94, Wall: start, Virtual: time.Date(2026, 3, 1, 12, 0, 0, 0, c.Zone), Scale: c.Scale}
	engine := Engine{Config: c, World: world, HTTP: &http.Client{}}
	q := make(deadlines, c.Size)
	for i := range q {
		id := int64(i + 1)
		u, err := simulation.NewUser(c, id, world.Seed)
		if err != nil {
			t.Fatal(err)
		}
		due := start.Add(simulation.Delay(u.FirstVisit(c, world.Virtual), c.Scale))
		q[i] = event{userID: id, generation: 1, due: due, live: &session{user: u}}
	}
	startup := time.Since(start)
	ready, completed := make(chan event), make(chan event)
	stats := make([]shopStats, Workers)
	var group sync.WaitGroup
	group.Go(func() { q.dispatch(ctx, ready, completed) })
	for i := range stats {
		group.Go(func() {
			r := &stats[i]
			for job := range ready {
				if ctx.Err() != nil {
					return
				}
				s := store.Step{User: job.live.user}
				e := &s.Event
				e.UserID, e.Generation, e.SessionID = job.userID, job.generation, job.live.id
				e.Virtual = world.At(time.Now()).In(c.Zone)
				s.Choose(c, job.due)
				if err := engine.execute(t.Context(), &s); err != nil {
					t.Error(err)
					stop()
					return
				}
				r.add(*e, start)
				if s.User.Churned {
					continue
				}
				if e.Action == "wake" {
					job.live.id = job.generation
				}
				job.live.user = s.User
				job.generation++
				job.due = s.Due
				select {
				case completed <- job:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	group.Wait()
	return stats, startup
}

func TestMemoryReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// No eligible requests. Visitors wake, leave and return within eight simulated hours.
		c := &config.Config{Size: 20, Scale: 10, Zone: time.UTC}
		stats, _ := memoryShop(t, c, 8*time.Hour/10)
		var visits, returns int
		for _, r := range stats {
			visits += r.visits
			returns += r.returns
			if len(r.samples) != 0 {
				t.Fatal("unexpected HTTP request")
			}
		}
		if visits-returns != c.Size || returns < c.Size {
			t.Fatalf("first visits=%d returns=%d", visits-returns, returns)
		}
	})
}

func BenchmarkMemoryShop100K(b *testing.B) {
	d := testshop.Duration(b)
	c, err := config.Load(testshop.Population100K(b, "10"))
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		start := time.Now()
		stats, startup := memoryShop(b, c, d)
		elapsed := time.Since(start)
		b.StopTimer()
		reportShop(b, stats, elapsed)
		b.ReportMetric(startup.Seconds(), "startup-s")
		b.StartTimer()
	}
}

func reportShop(b *testing.B, stats []shopStats, elapsed time.Duration) {
	var lag, httpTime []time.Duration
	buckets := map[time.Duration]int{}
	var total shopStats
	for _, r := range stats {
		total.steps += r.steps
		total.visits += r.visits
		total.returns += r.returns
		total.logins += r.logins
		total.orders += r.orders
		total.rejections += r.rejections
		total.failures += r.failures
		for _, sample := range r.samples {
			lag = append(lag, sample.lag)
			httpTime = append(httpTime, sample.http)
			buckets[sample.elapsed/(5*time.Second)]++
		}
	}
	if total.failures != 0 || total.logins == 0 || total.orders == 0 || total.rejections != (total.orders+total.rejections)/10 {
		b.Fatalf("invalid shop journey: %+v", total)
	}
	peak := 0
	for bucket, n := range buckets {
		if (bucket+1)*5*time.Second <= elapsed {
			peak = max(peak, n)
		}
	}
	slices.Sort(lag)
	slices.Sort(httpTime)
	p95 := int(.95 * float64(len(lag)-1))
	b.ReportMetric(float64(len(lag)), "requests")
	b.ReportMetric(float64(len(lag))/elapsed.Seconds(), "requests/s")
	b.ReportMetric(float64(peak)/5, "peak-5s-requests/s")
	b.ReportMetric(float64(lag[p95])/1e6, "p95-lag-ms")
	b.ReportMetric(float64(httpTime[p95])/1e6, "p95-http-ms")
	b.ReportMetric(float64(total.orders), "orders")
	b.ReportMetric(float64(total.rejections), "rejections")
	b.ReportMetric(float64(total.logins), "logins")
	b.ReportMetric(float64(total.visits-total.returns), "visitors")
	b.ReportMetric(float64(total.returns), "return-visits")
	b.ReportMetric(float64(total.steps)/elapsed.Seconds(), "steps/s")
}

func TestPermanentChurn(t *testing.T) {
	c := &config.Config{Size: 1, Scale: 10, Zone: time.UTC, Personas: []config.Persona{{Name: "once", Share: 1, Churn: 1}}}
	u, err := simulation.NewUser(c, 1, 94)
	if err != nil {
		t.Fatal(err)
	}
	u.Active = true
	s := store.Step{User: u, Event: metrics.Event{Action: "leave"}}
	engine := Engine{Config: c}
	if err = engine.execute(t.Context(), &s); err != nil {
		t.Fatal(err)
	}
	if !s.User.Churned || s.User.Active || !s.Due.IsZero() || !s.Retry.IsZero() {
		t.Fatal("churned visitor still scheduled")
	}
}
