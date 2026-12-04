package main

import "testing"

func TestSetupFreqs(t *testing.T) {
	if setupFreqs != [3]int{45, 64, 80} {
		t.Fatalf("setupFreqs = %v, want [45 64 80] (W1)", setupFreqs)
	}
}
