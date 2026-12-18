package main

import "testing"

func TestVersionString(t *testing.T) {
	if got := versionString(); got != "release-train-lab dev" {
		t.Fatalf("unexpected version string: %q", got)
	}
}
