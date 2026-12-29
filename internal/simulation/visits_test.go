package simulation

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"entropy/internal/config"
)

func visitMenu(t testing.TB, n int) *config.Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	const scenario = `base_url: http://localhost
database: {path: ./.entropy}
population:
  size: 100
  personas:
    - name: regular
      share: 1
      routine:
        - {name: lunch, between: ["11:00", "13:00"], budget: 45s}
simulation: {timezone: UTC}
features:
  menu:
    actions:
      a: {method: GET, path: /, category: consumption, repeatable: true}
`
	if err := os.WriteFile(path, []byte(scenario), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range "bcd"[:n-1] {
		c.Actions["menu."+string(k)] = c.Actions["menu.a"]
	}
	return c
}

func TestVisits(t *testing.T) {
	for _, n := range []int{1, 4} {
		c := visitMenu(t, n)
		for _, script := range []struct {
			name    string
			status  int
			latency time.Duration
		}{
			{"healthy", 200, 100 * time.Millisecond}, {"slow", 200, 7 * time.Second}, {"failed", 503, 100 * time.Millisecond},
		} {
			synctest.Test(t, func(t *testing.T) {
				client := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
					time.Sleep(script.latency)
					return response(script.status, "{}"), nil
				})}
				start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
				var elapsed time.Duration
				var delays []time.Duration
				shares := map[string]float64{}
				var visits, abandoned, budget, empty int
				for _, seed := range []int64{94, 2026, 7103} {
					for id := int64(1); id <= 100; id++ {
						u, err := NewUser(c, id, seed)
						if err != nil {
							t.Fatal(err)
						}
						visits++
						now := start
						for {
							name := Choose(c, &u, now)
							if name == "leave" {
								elapsed += now.Sub(start)
								switch u.Reason {
								case "Visit budget reached":
									budget++
								case "Chose to leave":
									if u.Last == "" {
										empty++
									} else {
										abandoned++
									}
								default:
									t.Fatal(u.Reason)
								}
								break
							}
							result, err := Step(t.Context(), c, &u, name, client)
							if err != nil {
								t.Fatal(err)
							}
							if name != "wake" {
								if result.Status != script.status || result.Elapsed != script.latency || result.Success != (script.status == 200) {
									t.Fatal(result)
								}
								shares[name]++
								delays = append(delays, result.Delay)
							}
							now = now.Add(result.Delay + result.Elapsed)
						}
					}
				}
				if budget == 0 || len(shares) != n {
					t.Fatal(budget, shares)
				}
				slices.Sort(delays)
				count := len(delays)
				for name := range shares {
					shares[name] /= float64(count)
				}
				t.Logf("%s/%d mean %.2fs %.2f actions delay p50/p95 %.2f/%.2fs abandon %d/%d post-action decisions, empty %d budget %d of %d shares %v", script.name, n, elapsed.Seconds()/float64(visits), float64(count)/float64(visits), delays[(count-1)/2].Seconds(), delays[(95*count-1)/100].Seconds(), abandoned, count-budget, empty, budget, visits, shares)
			})
		}
	}
}

func BenchmarkVisitChoice(b *testing.B) {
	c := visitMenu(b, 4)
	u, err := NewUser(c, 1, 94)
	if err != nil {
		b.Fatal(err)
	}
	u.Active = true
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		Choose(c, &u, now)
	}
}
