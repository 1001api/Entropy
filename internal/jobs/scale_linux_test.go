package jobs

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	_ "time/tzdata"

	"entropy/internal/config"
	"entropy/internal/dashboard"
	"entropy/internal/store"
	"entropy/internal/transit"
)

var (
	population = flag.Int("population", 10000, "visitor count")
	scenario   = flag.String("scenario", "../../examples/transjakarta/entropy.yaml", "scenario file")
	speed      = flag.Float64("speed", 1, "virtual seconds per second")
	seed       = flag.Int64("seed", 94, "world seed")
	duration   = flag.Duration("duration", 30*time.Second, "measurement duration")
	warmup     = flag.Duration("warmup", 5*time.Second, "warmup after publication")
	hour       = flag.Int("hour", 7, "Monday local hour")
	workers    = flag.Int("workers", Workers, "decision workers")
	readers    = flag.Int("readers", 2, "concurrent dashboard readers")
	reconcile  = flag.Bool("reconcile", false, "reconcile after shutdown")
)

// Logarithmic upper bounds, within 1% above 100 ns. Threshold counts are exact.
type histogram struct {
	bins              [4500]int64
	n, slow, verySlow int64
	peak              time.Duration
}

func (h *histogram) add(d time.Duration) {
	h.n++
	if d > 20*time.Millisecond {
		h.slow++
	}
	if d > 100*time.Millisecond {
		h.verySlow++
	}
	h.peak = max(d, h.peak)
	if d <= 0 {
		h.bins[0]++
		return
	}
	h.bins[1+int(math.Log(float64(d))/math.Log(1.01))]++
}

func (h *histogram) merge(other *histogram) {
	for i, n := range other.bins {
		h.bins[i] += n
	}
	h.n += other.n
	h.slow += other.slow
	h.verySlow += other.verySlow
	h.peak = max(h.peak, other.peak)
}

func (h *histogram) percentile(p float64) time.Duration {
	left := int64(math.Ceil(float64(h.n) * p))
	for i, n := range h.bins {
		left -= n
		if left <= 0 {
			if i == 0 {
				return 0
			}
			return min(h.peak, time.Duration(math.Ceil(math.Pow(1.01, float64(i)))))
		}
	}
	return h.peak
}

func (h *histogram) String() string {
	return fmt.Sprintf("n=%d p50=%v p95=%v p99=%v p999=%v max=%v >20ms=%.4f%% >100ms=%.4f%%", h.n, h.percentile(.5), h.percentile(.95), h.percentile(.99), h.percentile(.999), h.peak, 100*float64(h.slow)/float64(max(1, h.n)), 100*float64(h.verySlow)/float64(max(1, h.n)))
}

func TestLagHistogram(t *testing.T) {
	var h histogram
	for range 990 {
		h.add(20 * time.Millisecond)
	}
	for range 10 {
		h.add(time.Hour)
	}
	if h.slow != 10 || h.verySlow != 10 || h.percentile(.99) < 20*time.Millisecond || h.percentile(.99) > 20201*time.Microsecond || h.percentile(.999) != time.Hour {
		t.Fatal(&h)
	}
}

// Run the unchanged handler in a separate process on an OS-assigned loopback port.
func TestScaleTarget(t *testing.T) {
	dir := os.Getenv("ENTROPY_SCALE_TARGET")
	if dir == "" {
		t.SkipNow()
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	handler := transit.Handler(dir)
	var mu sync.Mutex
	var latency histogram
	server := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		handler.ServeHTTP(w, r)
		d := time.Since(start)
		mu.Lock()
		latency.add(d)
		mu.Unlock()
	})}
	fmt.Println(l.Addr())
	go func() { _, _ = bufio.NewReader(os.Stdin).ReadByte(); server.Close() }()
	if err := server.Serve(l); err != http.ErrServerClosed {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	fmt.Println("target", &latency, resources())
}

func resources() string {
	var usage syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	out := fmt.Sprintf("cpu_s=%.4f", float64(usage.Utime.Nano()+usage.Stime.Nano())/1e9)
	cg := "/sys/fs/cgroup"
	if data, err := os.ReadFile("/proc/self/cgroup"); err == nil {
		if name, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "0::"); ok {
			if _, err := os.Stat(cg + name + "/memory.current"); err == nil {
				cg += name
			}
		}
	}
	for _, path := range []string{"/proc/self/status", "/proc/self/io", cg + "/memory.current", cg + "/memory.peak", cg + "/memory.swap.current", cg + "/memory.max", cg + "/memory.swap.max"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if strings.HasPrefix(path, "/sys/") {
			out += " " + path + "=" + strings.TrimSpace(string(data))
			continue
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			key, value, _ := strings.Cut(line, ":")
			switch key {
			case "VmRSS", "VmHWM", "VmSwap", "read_bytes", "write_bytes", "syscr", "syscw":
				out += " " + key + "=" + strings.TrimSpace(value)
			}
		}
	}
	return out
}

type deadlineKey struct{}
type measurements struct {
	mu          sync.Mutex
	all, window [3]histogram
	recent      [6]histogram
	cursor      int
	steady      histogram
}

func (m *measurements) add(i int, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.all[i].add(d)
	m.window[i].add(d)
}

func (m *measurements) dispatch(ctx context.Context, due time.Time, lag time.Duration) context.Context {
	m.add(0, lag)
	return context.WithValue(ctx, deadlineKey{}, due)
}

func (m *measurements) RoundTrip(r *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := http.DefaultTransport.RoundTrip(r)
	elapsed := time.Since(start)
	m.add(1, start.Sub(r.Context().Value(deadlineKey{}).(time.Time)))
	m.add(2, elapsed)
	return resp, err
}

func (m *measurements) report(interval time.Duration, allocations uint64) {
	m.mu.Lock()
	data := m.window
	clear(m.window[:])
	m.mu.Unlock()
	for i, name := range []string{"dispatch", "toHTTP", "headers"} {
		fmt.Println(name, &data[i])
	}
	if interval == 0 {
		return
	}
	fmt.Printf("decisions/s=%.2f requests/s=%.2f", float64(data[0].n)/interval.Seconds(), float64(data[2].n)/interval.Seconds())
	if data[0].n > 0 {
		fmt.Printf(" allocs/decision=%.2f", float64(allocations)/float64(data[0].n))
	}
	if data[2].n > 0 {
		fmt.Printf(" allocs/request=%.2f", float64(allocations)/float64(data[2].n))
	}
	fmt.Println()
	m.recent[m.cursor%len(m.recent)] = data[0]
	m.cursor++
	m.steady.merge(&data[0])
	var rolling histogram
	for i := range m.recent {
		rolling.merge(&m.recent[i])
	}
	fmt.Println("dispatch last six intervals", &rolling)
}

func BenchmarkTransit(b *testing.B) {
	if b.N != 1 || *workers < 1 || *readers < 0 || *population < 1 || math.IsNaN(*speed) || math.IsInf(*speed, 0) || *speed <= 0 || *duration <= 0 || *warmup < 0 || *hour < 0 || *hour > 23 {
		b.Fatal("use -benchtime=1x and valid workload parameters")
	}
	check := func(err error) {
		if err != nil {
			b.Fatal(err)
		}
	}
	c, err := config.Load(*scenario)
	check(err)
	cmd := exec.CommandContext(b.Context(), os.Args[0], "-test.run=^TestScaleTarget$")
	cmd.Env = append(os.Environ(), "ENTROPY_SCALE_TARGET="+b.TempDir())
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	check(err)
	out, err := cmd.StdoutPipe()
	check(err)
	check(cmd.Start())
	lines := bufio.NewScanner(out)
	defer func() {
		in.Close()
		for lines.Scan() {
			fmt.Println(lines.Text())
		}
		check(cmd.Wait())
	}()
	if !lines.Scan() || !strings.HasPrefix(lines.Text(), "127.0.0.1:") {
		b.Fatal("target failed")
	}
	c.BaseURL = "http://" + lines.Text()
	c.Size, c.Scale = *population, *speed
	root := b.TempDir()
	fmt.Println("initial", resources())
	start := time.Now()
	db, err := store.OpenLocal(root, "scale", true, false)
	check(err)
	ctx, stop := context.WithCancel(b.Context())
	defer stop()
	m := new(measurements)
	w, err := startLocal(ctx, db, c, store.World{Wall: start, Virtual: time.Date(2026, 3, 2, *hour, 0, 0, 0, c.Zone), Seed: *seed}, *workers, &http.Client{Transport: m}, m.dispatch)
	check(err)
	fmt.Println("startup", time.Since(start), resources())
	h := dashboard.LocalHandler(db, "")
	var group sync.WaitGroup
	for i := range *readers {
		group.Go(func() {
			tick := time.NewTicker(5 * time.Second)
			defer tick.Stop()
			for ctx.Err() == nil {
				path := "/api/schedule?minutes=60"
				if i%2 == 1 {
					path = "/api/report?minutes=15"
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", path, nil))
				if rec.Code != 200 && ctx.Err() == nil {
					b.Errorf("%s: %d", path, rec.Code)
					return
				}
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
				}
			}
		})
	}
	var previous runtime.MemStats
	runtime.ReadMemStats(&previous)
	last := time.Now()
	sample := func(measure bool) {
		now := time.Now()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		stats := db.DB.Metrics()
		total := stats.Total()
		samples := db.Runtime.Samples(last)
		queue := 0
		for _, s := range samples {
			queue = max(queue, s.Queue)
		}
		_, _, appointments, _ := db.Schedule()
		var oldest time.Duration
		var overdue, scheduled int
		for i := range appointments.Len() {
			a := appointments.At(i)
			if !a.Churned && !a.Processing {
				scheduled++
				if !a.Due.After(now) {
					overdue++
					oldest = max(oldest, now.Sub(a.Due))
				}
			}
		}
		appointments.Release()
		var pauses histogram
		for i := previous.NumGC; i < mem.NumGC; i++ {
			if mem.NumGC-i <= 256 {
				pauses.add(time.Duration(mem.PauseNs[i%256]))
			}
		}
		fmt.Printf("elapsed=%s interval=%s scheduled=%d overdue=%d oldest=%s busy=%d sessions=%d max_save_sample=%d db=%d write_amp=%.2f heap=%d inuse=%d sys=%d allocated=%d mallocs_delta=%d gc_cpu=%.5f pauses=(%s) %s\n", now.Sub(start), now.Sub(last), scheduled, overdue, oldest, db.Runtime.Busy.Load(), db.OpenSessions.Load(), queue, stats.DiskSpaceUsage(), total.WriteAmp(), mem.HeapAlloc, mem.HeapInuse, mem.HeapSys, mem.TotalAlloc, mem.Mallocs-previous.Mallocs, mem.GCCPUFraction, &pauses, resources())
		var interval time.Duration
		if measure {
			interval = now.Sub(last)
		}
		m.report(interval, mem.Mallocs-previous.Mallocs)
		previous, last = mem, now
	}
	fmt.Println("warmup")
	run := func(d time.Duration, measure bool) {
		until := time.Now().Add(d)
		for {
			select {
			case <-w.Done:
				check(w.Err)
				b.Fatal("worker exited early")
			case <-time.After(min(10*time.Second, time.Until(until))):
			}
			sample(measure)
			if !last.Before(until) {
				return
			}
		}
	}
	run(*warmup, false)
	fmt.Println("measurement")
	run(*duration, true)
	fmt.Println("dispatch after warmup", &m.steady)
	stop()
	group.Wait()
	<-w.Done
	check(w.Err)
	fmt.Println("whole run including startup and drain")
	for i, name := range []string{"dispatch", "toHTTP", "headers"} {
		fmt.Println(name, &m.all[i])
	}
	activity, err := db.Activity()
	check(err)
	fmt.Printf("committed decisions=%d requests=%d errors=%d\n", activity.Total, activity.Requests, activity.Errors)
	if activity.Total != m.all[0].n {
		b.Fatal("dispatched decisions did not drain")
	}
	if *reconcile {
		at := time.Now()
		check(db.Reconcile(b.Context()))
		fmt.Println("reconcile", time.Since(at), resources())
	}
	check(db.Close())
	start = time.Now()
	db, err = store.OpenLocal(root, "scale", false, false)
	check(err)
	resume, cancel := context.WithCancel(b.Context())
	worker, err := StartLocal(resume, db, c, store.World{})
	cancel()
	check(err)
	fmt.Println("resume", time.Since(start), resources())
	<-worker.Done
	check(worker.Err)
	check(db.Close())
}
