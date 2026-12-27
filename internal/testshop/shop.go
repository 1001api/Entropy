// Package testshop provides the loopback shop for journey tests and benchmarks.
package testshop

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func Duration(b *testing.B) time.Duration {
	duration := os.Getenv("ENTROPY_BENCH_DURATION")
	if duration == "" {
		duration = os.Getenv("SIM_BENCH_DURATION")
	}
	if duration == "" {
		duration = "2m"
	}
	d, err := time.ParseDuration(duration)
	if err != nil || d <= 0 {
		b.Fatal("ENTROPY_BENCH_DURATION must be a positive duration")
	}
	return d
}

func Population100K(b *testing.B, scale string) string {
	return New(b, func(n int64) bool { return n%10 == 0 }, "size: 10", "size: 100000", "time_scale: 1", "time_scale: "+scale)
}

func New(t testing.TB, reject func(int64) bool, changes ...string) string {
	var orders atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/products":
			fmt.Fprint(w, `{"data":[{"id":7}]}`)
		case "/products/7":
			fmt.Fprint(w, `{"data":{"id":7,"cart":{"id":1,"total":10,"count":1},"address":{"id":2},"balance":100}}`)
		case "/register":
			w.WriteHeader(201)
			fmt.Fprint(w, "{}")
		case "/login":
			fmt.Fprint(w, `{"token":"test-canary"}`)
		case "/orders":
			if r.Header.Get("Authorization") != "Bearer test-canary" {
				t.Error("missing authorization")
				w.WriteHeader(401)
				return
			}
			if reject(orders.Add(1)) {
				w.WriteHeader(422)
				fmt.Fprint(w, `{"code":"INSUFFICIENT_BALANCE"}`)
				return
			}
			w.WriteHeader(201)
			fmt.Fprint(w, `{"data":{"id":3,"total":10}}`)
		default:
			t.Error("unexpected request")
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	changes = append(changes, "http://127.0.0.1:18080", server.URL)
	replace := strings.NewReplacer(changes...)
	dir := t.TempDir()
	for _, file := range []string{"entropy.yaml", "products.yaml", "orders.yaml"} {
		data, err := os.ReadFile("../../examples/shop/" + file)
		if err != nil {
			t.Fatal(err)
		}
		contents := replace.Replace(string(data))
		if err = os.WriteFile(filepath.Join(dir, file), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "entropy.yaml")
}
