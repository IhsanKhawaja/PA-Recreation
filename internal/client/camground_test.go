package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// TestHeightOver flies over a cliff 14 units high: the camera stays clear of
// the ground and never jumps.
func TestHeightOver(t *testing.T) {
	const low, high = 500.0, 514.0
	ground := func(dir mathx.Vec3) float64 {
		if dir.X > 0 {
			return high
		}
		return low
	}
	last := low + camClear
	for x := -40.0; x <= 40; x += 0.25 {
		pos := mathx.V3(x, 505, 0)
		h := heightOver(pos, ground)
		if g := ground(pos.Norm()); h < g+camClear-1e-9 {
			t.Fatalf("at %v: %.1f, only %.1f over the ground", x, h, h-g)
		}
		if math.Abs(h-last) > camSlope*0.25+camSlope*camReach/8+1e-9 {
			t.Fatalf("at %v: jumps from %.1f to %.1f", x, last, h)
		}
		if x < -camReach-1 && h != low+camClear {
			t.Fatalf("at %v: %.1f, far from the cliff", x, h)
		}
		last = h
	}
}
