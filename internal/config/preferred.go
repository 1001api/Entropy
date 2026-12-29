package config

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	randv2 "math/rand/v2"
)

// Preferred samples a nonempty ranked list without scanning it or storing per-item weights.
func Preferred[T any](r *rand.Rand, seed int64, exponent float64, rows []T) T {
	if len(rows) == 1 {
		return rows[0]
	}
	ranks := rand.NewZipf(r, exponent, 2, uint64(len(rows)-1))
	for {
		i := ranks.Uint64()
		row := rows[i]
		// Accept one in four proposals unconditionally. Favored items get four times the weight.
		if r.Intn(4) == 0 || favored(seed, i, row) {
			return row
		}
	}
}

func favored(seed int64, rank uint64, value any) bool {
	if row, ok := value.(map[string]any); ok {
		value = row["category"]
		if value == nil {
			value = row["id"]
		}
	}
	key := rank
	switch value.(type) {
	case string, int, int64, uint64, float64, json.Number:
		h := fnv.New64a()
		fmt.Fprint(h, value)
		key = h.Sum64()
	}
	// Derive stable interests from the saved seed, independent of the request draw.
	return randv2.NewPCG(uint64(seed), key).Uint64()%4 == 0
}
