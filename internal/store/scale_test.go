package store_test

import (
	"context"
	"flag"
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/jobs"
	"entropy/internal/store"
	_ "time/tzdata"
)

var population = flag.Int("population", 10000, "visitor count")
var scenario = flag.String("scenario", "../../examples/transjakarta/entropy.yaml", "scenario path")
var seed = flag.Int64("seed", 94, "world seed")
var speed = flag.Float64("speed", 1, "time scale")

var profile = flag.String("resident-profile", "", "live heap profile after cold start")

// BenchmarkResident isolates startup, including visitors already due at publication.
func BenchmarkResident(b *testing.B) {
	c, err := config.Load(*scenario)
	if err != nil {
		b.Fatal(err)
	}
	c.Size, c.Scale = *population, *speed
	c.BaseURL = "http://127.0.0.1:0"
	b.ReportAllocs()
	for range b.N {
		root := b.TempDir()
		for _, phase := range []string{"cold", "resume"} {
			db, err := store.OpenLocal(root, "scale", true, false)
			if err != nil {
				b.Fatal(err)
			}
			start := time.Now()
			ctx, stop := context.WithCancel(b.Context())
			worker, err := jobs.StartLocal(ctx, db, c, store.World{Seed: *seed, Wall: start, Virtual: time.Date(2026, 3, 2, 1, 0, 0, 0, c.Zone)})
			if err != nil {
				stop()
				b.Fatal(err)
			}
			b.ReportMetric(time.Since(start).Seconds(), phase+"-s")
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			b.ReportMetric(float64(m.HeapAlloc), phase+"-heap-B")
			runtime.GC()
			if phase == "cold" && *profile != "" {
				f, err := os.Create(*profile)
				if err != nil {
					b.Fatal(err)
				}
				if err := pprof.WriteHeapProfile(f); err != nil {
					b.Fatal(err)
				}
				if err := f.Close(); err != nil {
					b.Fatal(err)
				}
			}
			runtime.ReadMemStats(&m)
			b.ReportMetric(float64(m.HeapAlloc), phase+"-live-B")
			b.ReportMetric(float64(m.HeapInuse), phase+"-inuse-B")
			stop()
			<-worker.Done
			if worker.Err != nil {
				b.Fatal(worker.Err)
			}
			if err := db.Close(); err != nil {
				b.Fatal(err)
			}
		}
	}
}
