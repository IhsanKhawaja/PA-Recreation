package client

import (
	"math"
	"testing"
)

// The lean as it was measured in footage of Titans, on planets of two sizes: nothing
// from 400 up, little below, and never the horizon.
func TestLeanAsInTitans(t *testing.T) {
	deg := func(rad float64) float64 { return rad * 180 / math.Pi }
	for _, m := range [][3]float64{ // radius, height, degrees
		{733, 2000, 0}, {733, 475, 0}, {733, 361, 2}, {733, 287, 8}, {733, 260, 11}, {733, 253, 11.7}, {733, 136, 24}, {733, 80, 32},
		{450, 450, 0}, {450, 415, 0}, {450, 385, 2}, {450, 331, 4}, {450, 302, 6}, {450, 274, 8}, {450, 260, 9.5}, {450, 244, 12.7},
	} {
		c := NewOrbitCamera(m[0])
		c.Dist = m[0] + m[1]
		if got := deg(c.EffectiveTilt()); math.Abs(got-m[2]) > 1.6 {
			t.Errorf("%.0f up over a planet of %.0f: %.1f degrees, in Titans %.1f", m[1], m[0], got, m[2])
		}
	}
	for _, r := range []float64{100, 300, 500, 900} {
		c := NewOrbitCamera(r)
		last := math.Inf(1)
		for c.Dist = c.MinDist; c.Dist < c.MaxDist; c.Dist += r / 50 {
			tilt := c.EffectiveTilt()
			if tilt > last || last-tilt > 0.1 && !math.IsInf(last, 1) {
				t.Fatalf("radius %.0f, %.0f up: %.1f degrees after %.1f", r, c.Dist-r, deg(tilt), deg(last))
			}
			last = tilt
			cam := c.Camera3D()
			l := lensOf(cam, testW, testH)
			if top := l.ray(screenPt{testW / 2, 0}); r >= 300 && c.Dist < 1.5*r { // a small moon is in view as a whole
				if _, ok := onBall(l.eye, top, r); !ok {
					t.Errorf("radius %.0f, %.0f up: the horizon is in view", r, c.Dist-r)
				}
			}
		}
	}
	c := NewOrbitCamera(500)
	if c.TiltOff = 9; c.EffectiveTilt() != maxTilt {
		t.Error("leans past the horizon")
	}
	if c.TiltOff = -9; c.EffectiveTilt() != 0 {
		t.Error("leans the other way")
	}
}

func TestSystemModeHysteresis(t *testing.T) {
	const R, home = 100.0, 10000.0
	if nextSystemMode(false, 6*R, R, 0, home) {
		t.Fatal("entered system view too early")
	}
	if !nextSystemMode(false, planetEnterZoom*R, R, 0, home) {
		t.Fatal("did not enter at the threshold")
	}
	// Right after entering, and after leaving, the distances sit between the thresholds.
	if !nextSystemMode(true, 0, R, sysStartZoom*home, home) {
		t.Fatal("left system view right after entering")
	}
	if nextSystemMode(false, planetExitZoom*R, R, 0, home) {
		t.Fatal("re-entered right after leaving")
	}
	if nextSystemMode(false, 100*R, R, 0, 0) {
		t.Fatal("system view without a sun")
	}
}

func TestStepMixEases(t *testing.T) {
	m := 0.0
	for range 100 {
		m = stepMix(m, true, 0.016)
	}
	if m != 1 {
		t.Fatalf("mix = %v, want 1", m)
	}
	if stepMix(1, false, 0.1) >= 1 {
		t.Fatal("mix did not fall")
	}
}
