package main

import (
	"context"
	"testing"
)

func TestReconcile(t *testing.T) {
	if reconcile(context.Background(), nil) == nil {
		t.Fatal("missing world")
	}
}
