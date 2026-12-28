package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A vanished shot bursts at its target only if it was about to reach it, and
// otherwise where its flight was taking it.
func TestShotLanding(t *testing.T) {
	s := shotInfo{step: mathx.V3(4, -2, 0)}
	from := mathx.V3(0, 100, 0)
	if got := s.landing(from, mathx.V3(3, 98, 0), 3, true); got.Dist(mathx.V3(3, 98, 0)) > 3.001 {
		t.Errorf("a hit burst at %v", got)
	}
	for _, seen := range []bool{true, false} {
		if got := s.landing(from, mathx.V3(20, 98, 0), 3, seen); got != mathx.V3(4, 98, 0) {
			t.Errorf("a miss burst at %v, want the end of its flight", got)
		}
	}
}
