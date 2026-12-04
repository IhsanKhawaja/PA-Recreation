package client

import (
	"math"
	"testing"
)

func TestDefaultTiltIsAbout6Point7Degrees(t *testing.T) {
	c := NewOrbitCamera(100)
	if deg := c.Tilt * 180 / math.Pi; math.Abs(deg-6.7) > 1e-9 {
		t.Fatalf("default tilt = %v degrees, want 6.7", deg)
	}
}

func TestClampTilt(t *testing.T) {
	if clampTilt(-1) != 0 || clampTilt(10) != maxTilt || clampTilt(0.3) != 0.3 {
		t.Fatal("tilt not clamped to [0, maxTilt]")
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
	if nextSystemMode(true, 0, R, sysExitZoom*home, home) {
		t.Fatal("did not leave at the exit zoom")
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

func TestRouteRightPress(t *testing.T) {
	cases := []struct {
		sel               int
		placing, ui, sysv bool
		want              rightRoute
	}{
		{3, false, false, false, routeOrder},
		{0, false, false, false, routeTilt},
		{0, true, false, false, routeOrder},
		{0, false, true, false, routeOrder},
		{2, false, false, true, routeNone},
		{0, false, false, true, routeNone},
	}
	for _, c := range cases {
		if got := routeRightPress(c.sel, c.placing, c.ui, c.sysv); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
