package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Config.Income is what somebody makes, times the usual: metal and energy, but
// not what is reclaimed, and nobody else's.
func TestIncome(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Income = []float64{1, 1.5}
	w := New(cfg)
	usual := defs.Get(defs.Commander).Production
	for range 5 {
		w.Players[1].reclaimed = 7
		w.refreshIncome()
	}
	a, b := &w.Players[0], &w.Players[1]
	if a.Metal.Income != usual.Metal || a.Energy.Income != usual.Energy {
		t.Errorf("player 1 makes %v and %v, want %v", a.Metal.Income, a.Energy.Income, usual)
	}
	if math.Abs(b.Metal.Income-usual.Metal*1.5-7) > 1e-9 || b.Energy.Income != usual.Energy*1.5 {
		t.Errorf("player 2 makes %v and %v", b.Metal.Income, b.Energy.Income)
	}
	cfg.Income[1] = 99 // the world has its own
	if w.Config().Income[1] != 1.5 {
		t.Error("the caller can change it")
	}
}
