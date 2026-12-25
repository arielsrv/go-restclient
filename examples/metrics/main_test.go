package main

import (
	"context"
	"testing"
	"time"
)

// TestRun runs the example for a short while on a free port and fails if any
// simulated request fails.
func TestRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	if err := run(ctx, "127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
}
