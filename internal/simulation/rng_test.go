package simulation

import (
	"math/rand"
	v2 "math/rand/v2"
	"testing"
)

func TestPooledDraws(t *testing.T) {
	for seed := int64(-512); seed < 512; seed++ {
		u := User{Seed: seed}
		for i := int64(1); i <= 8; i++ {
			ref := rand.New(rand.NewSource(int64(v2.NewPCG(uint64(seed), uint64(i)).Uint64())))
			got := u.rng()
			if u.Draw != i || ref.Intn(4) != got.Intn(4) || ref.Float64() != got.Float64() || ref.NormFloat64() != got.NormFloat64() || ref.ExpFloat64() != got.ExpFloat64() {
				t.Fatal(seed, i)
			}
			draws.Put(got)
		}
	}
}
