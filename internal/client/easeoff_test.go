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
	grow          float64 // how much gpu goes up every second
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
		r.gpu += r.grow * ms / 1000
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
		if r.changes > 16 {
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

// A battle that grows while the scale comes down is still the graphics card's.
func TestEaseOffGrowingBattle(t *testing.T) {
	for _, over := range []float64{2, 5, 10, 20} {
		for _, frames := range []float64{0, 1000.0 / 60} {
			r := easeRig{cpu: 5, gpu: 3, cap: frames, grow: 17 / over}
			r.run(over)
			r.grow = 0
			r.run(4) // to notice
			r.slow = 0
			at1 := 0.0
			for range 20 {
				r.run(1)
				if r.e.scale == 1 {
					at1++
				}
			}
			if at1 < 16 {
				t.Errorf("growing over %.0f s, cap %.1f ms: at one for one only %.0f of 20 s", over, frames, at1)
			}
		}
	}
}

// Frames that cannot come faster than a slow display shows them are on time.
func TestEaseOffSlowDisplay(t *testing.T) {
	var e easeOff
	for range 3000 {
		if s := e.next(20, 2, true, 20); s != 2 {
			t.Fatalf("scale %.2f with nothing to do at 50 Hz", s)
		}
	}
}
