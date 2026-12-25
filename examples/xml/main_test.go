package main

import "testing"

// TestRun runs the example end to end, so it doubles as an integration test.
func TestRun(t *testing.T) {
	if err := run(); err != nil {
		t.Fatal(err)
	}
}
