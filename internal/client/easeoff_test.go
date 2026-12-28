package client

import "testing"

// easeRig is a computer whose frames take cpu ms, or gpu ms for one scene
// pixel per window pixel, whichever is longer, and which never shows them
// faster than cap ms.
type easeRig struct {
	cpu, gpu, cap float64
	e             easeOff
	changes       int
	slow          float64 // seconds spent above the limit
}

func (r *easeRig) run(seconds float64) {
	for t := 0.0; t < seconds; {
		s := r.e.next(0, 2, r.cap > 0, 0)
		ms := max(r.cpu, r.gpu*(0.3+0.7*s*s), r.cap)
		if was := r.e.scale; r.e.next(ms, 2, r.cap > 0, 0) != was {
			r.changes++
		}
		if ms > easeLimit {
			r.slow += ms / 1000
		}
		t += ms / 1000
	}
}

func TestEaseOff(t *testing.T) {
	for _, c := range []struct {
		name          string
		cpu, gpu, cap float64
		lo, hi        float64 // where the scale should end up
		slow          float64 // most seconds of 120 above the limit
	}{
		{"fast", 5, 3, 0, 2, 2, 0},
		{"fast, capped", 5, 3, 1000.0 / 60, 2, 2, 0},
		{"battle", 5, 9, 0, 1.25, 1.5, 2},
		{"battle, capped", 5, 9, 1000.0 / 60, 1, 1.75, 5},
		{"weak card", 5, 30, 0, 1, 1, 121},
		{"slow processor", 25, 3, 0, 1, 2, 121},
	} {
		r := easeRig{cpu: c.cpu, gpu: c.gpu, cap: c.cap}
		r.run(120)
		if r.e.scale < c.lo || r.e.scale > c.hi || r.slow > c.slow+0.01 {
			t.Errorf("%s: scale %.2f after %d changes, %.1f s too slow", c.name, r.e.scale, r.changes, r.slow)
		}
		if r.changes > 30 {
			t.Errorf("%s: %d changes in two minutes", c.name, r.changes)
		}
		// The battle ends.
		r.cpu, r.gpu = 4, 2
		r.run(130)
		if r.e.scale != 2 {
			t.Errorf("%s: scale %.2f two minutes after the battle, want 2 again", c.name, r.e.scale)
		}
	}
}
