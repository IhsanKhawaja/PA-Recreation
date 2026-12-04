package main

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// -demo-eclipse finds an eclipse within a year for the default seed, and
// none when the home planet does not orbit the sun.
func TestEclipseTick(t *testing.T) {
	w, _, _ := newGame(1, false, true, true)
	tick, ok := eclipseTick(w)
	if !ok || tick == 0 || tick > sim.HomePeriodTicks {
		t.Fatalf("eclipse tick %d ok %v", tick, ok)
	}
	t.Logf("eclipse at tick %d", tick)
	still, _, _ := newGame(1, false, true, false)
	if _, ok := eclipseTick(still); ok {
		t.Fatal("eclipse without a sun orbit")
	}
}
