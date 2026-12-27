package main

import (
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	d, err := duration([]string{"--duration", "1h"})
	if d != time.Hour || err != nil {
		t.Fatal(d, err)
	}
	for _, s := range []string{"-1s", "invalid"} {
		if _, err := duration([]string{"--duration", s}); err == nil {
			t.Fatal(s)
		}
	}
}
