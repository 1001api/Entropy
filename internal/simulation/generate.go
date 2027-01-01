package simulation

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand"
	"strings"

	"entropy/internal/config"
)

func fake(locale string, r *mathrand.Rand) map[string]any {
	names, cities := []string{"Alex Blake", "Jamie Miles", "Avery Mason", "Sam Lane"}, []string{"Seattle", "Denver", "Boston"}
	if strings.HasPrefix(locale, "id") {
		names, cities = []string{"Ayu Putri", "Dewi Lestari", "Budi Santoso", "Agus Wijaya"}, []string{"Jakarta", "Bandung", "Surabaya"}
	}
	return map[string]any{"name": names[r.Intn(len(names))], "city": cities[r.Intn(len(cities))], "email": "entropy-" + strings.ToLower(rand.Text()) + "@example.invalid"}
}

func (u *User) inputs(c *config.Config) map[string]any {
	vars := c.WithTime(u.Vars, u.LastStep, u.Persona, u.Seed, u.WorldSeed())
	r := u.rng()
	vars["rng"] = r
	vars["seed"] = u.Seed
	vars["behavior"] = c.Model()
	vars["generate"] = func(name string) (any, error) {
		switch {
		case name == "uuid()":
			var b [16]byte
			rand.Read(b[:])
			b[6] = b[6]&15 | 64
			b[8] = b[8]&63 | 128
			return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
		case strings.HasPrefix(name, "random.int("):
			var lo, hi int
			if n, err := fmt.Sscanf(strings.ReplaceAll(name, " ", ""), "random.int(%d,%d)", &lo, &hi); n == 2 && err == nil && hi >= lo && hi-lo+1 > 0 {
				return lo + r.Intn(hi-lo+1), nil
			}
		case strings.HasPrefix(name, "fake."):
			if v, ok := fake(c.Locale, r)[strings.TrimPrefix(name, "fake.")]; ok {
				return v, nil
			}
		case strings.HasPrefix(name, "dataset."):
			key, selector, _ := strings.Cut(strings.TrimPrefix(name, "dataset."), ".")
			rows := c.Data[key]
			if len(rows) == 0 {
				return nil, config.ErrMissing
			}
			mode, field, _ := strings.Cut(selector, ".")
			row := rows[0]
			switch mode {
			case "count":
				return len(rows), nil
			case "last":
				row = rows[len(rows)-1]
			case "first":
			case "", "random":
				row = rows[r.Intn(len(rows))]
			case "preferred":
				row = config.Preferred(r, u.Seed, c.Model().ZipfExponent, rows)
			default:
				return nil, config.ErrMissing
			}
			if field == "" {
				return row, nil
			}
			return config.Resolve("$session."+field, map[string]any{"session": row, "rng": r, "seed": u.Seed, "behavior": c.Model()})
		}
		return nil, config.ErrMissing
	}
	return vars
}
