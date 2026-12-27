package metrics

import (
	"math"
	"testing"
)

func TestDelta(t *testing.T) {
	for _, v := range []any{42.5, 1, int64(3)} {
		if n, err := Delta("add", v); err != nil || n <= 0 {
			t.Fatal(n, err)
		}
	}
	for _, v := range []any{"token", nil, math.NaN(), math.Inf(1)} {
		if _, err := Delta("add", v); err == nil {
			t.Fatal(v)
		}
	}
	if n, err := Delta("increment", 1); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := Delta("invalid", 1); err == nil {
		t.Fatal("bad operation")
	}
}
