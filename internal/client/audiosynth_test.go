package client

import (
	"math"
	"testing"
)

func TestSynthSane(t *testing.T) {
	cases := map[string]struct {
		s   []float64
		sec float64
	}{
		"tone":  {synthTone(0.2, 900, 300, 20, 0.2, 1), 0.2},
		"boom":  {synthExplosion(0.8, 2), 0.8},
		"chime": {synthChime(0.4, 660, 880), 0.4},
		"pad":   {synthPad(2), 2},
	}
	for name, c := range cases {
		if len(c.s) != samplesFor(c.sec) {
			t.Errorf("%s: len %d, want %d", name, len(c.s), samplesFor(c.sec))
		}
		peak := 0.0
		for _, v := range c.s {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("%s: NaN/Inf sample", name)
			}
			peak = math.Max(peak, math.Abs(v))
		}
		if peak > 1 || peak == 0 {
			t.Errorf("%s: peak %v", name, peak)
		}
	}
	if b := pcm16([]float64{1, -1, 0}); len(b) != 6 {
		t.Errorf("pcm16 len %d", len(b))
	}
}

func TestRateLimiter(t *testing.T) {
	r := rateLimiter{max: 3, window: 0.1}
	n := 0
	for i := 0; i < 10; i++ {
		if r.allow(0.001 * float64(i)) {
			n++
		}
	}
	if n != 3 {
		t.Errorf("allowed %d in one window, want 3", n)
	}
	if !r.allow(0.2) {
		t.Error("should allow after the window passes")
	}
}

func TestDistanceGain(t *testing.T) {
	if g := distanceGain(0, 100); g != 1 {
		t.Errorf("near gain %v", g)
	}
	if distanceGain(1000, 100) >= distanceGain(100, 100) {
		t.Error("gain must fall with distance")
	}
}
