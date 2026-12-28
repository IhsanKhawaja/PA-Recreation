package client

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestEveryDefHasIconSpec(t *testing.T) {
	for i := range defs.All {
		info := defs.Info(&defs.All[i])
		spec, ok := iconSpecs[info.ID]
		if !ok {
			t.Errorf("def %s has no icon spec", info.ID)
			continue
		}
		var want []iconShape
		switch {
		case defs.All[i].Becomes != "": // shows as the titan (TestIconSpecsAreUnique)
			continue
		case info.Kind == protocol.DefStructure:
			want = []iconShape{shapeHexagon, shapePlate}
		case info.Layer == protocol.LayerAir:
			want = []iconShape{shapeTriangle}
		case info.Layer == protocol.LayerNaval:
			want = []iconShape{shapeHull}
		case info.Layer == protocol.LayerOrbital:
			want = []iconShape{shapeRing}
		default:
			want = []iconShape{shapeCircle, shapeSquare}
		}
		found := false
		for _, s := range want {
			found = found || s == spec.Shape
		}
		if !found {
			t.Errorf("def %s: shape %d does not match its class", info.ID, spec.Shape)
		}
		if spec.Glyph == glyphDot && info.ID != defs.OrbitalLander {
			t.Errorf("def %s has only the placeholder glyph", info.ID)
		}
	}
	if len(iconSpecs) != len(defs.All) {
		t.Errorf("%d icon specs for %d defs", len(iconSpecs), len(defs.All))
	}
}

func TestIconModeHysteresisAndOrder(t *testing.T) {
	if !(iconEnterZoom < planetEnterZoom && iconExitZoom < iconEnterZoom) {
		t.Fatalf("icon thresholds (%v/%v) must come before system view (%v)", iconEnterZoom, iconExitZoom, planetEnterZoom)
	}
	const r = 100.0
	on := false
	on = nextIconMode(on, 4.0*r, r, 0, 0)
	if on {
		t.Error("below the enter threshold must stay off")
	}
	on = nextIconMode(on, iconEnterZoom*r, r, 0, 0)
	if !on {
		t.Error("at the enter threshold must switch on")
	}
	if !nextIconMode(on, 4.2*r, r, 0, 0) {
		t.Error("between exit and enter must stay on (hysteresis)")
	}
	if nextIconMode(on, iconExitZoom*r, r, 0, 0) {
		t.Error("at the exit threshold must switch off")
	}
	if nextIconMode(false, 4.2*r, r, 0, 0) {
		t.Error("between exit and enter must stay off (hysteresis)")
	}
}

func TestIconSizeScalesWithDistanceAndClamps(t *testing.T) {
	u := protocol.DefInfo{}
	st := protocol.DefInfo{Kind: protocol.DefStructure}
	if got := iconScreenPx(u, 1); got != iconMaxPx {
		t.Errorf("very near unit icon = %v, want max %v", got, iconMaxPx)
	}
	if got := iconScreenPx(u, 1e6); got != iconMinPx {
		t.Errorf("very far unit icon = %v, want min %v", got, iconMinPx)
	}
	// Between the clamps the size is inversely proportional to distance.
	d := iconSizeNumer / 20
	if a, b := iconScreenPx(u, d), iconScreenPx(u, 1.2*d); !(a > b && b > iconMinPx) {
		t.Errorf("nearer must be bigger: %v vs %v", a, b)
	}
	if iconScreenPx(st, d*1.1) <= iconScreenPx(u, d*1.1) {
		t.Error("structures should draw larger than units")
	}
	for i := range defs.All {
		info := defs.Info(&defs.All[i])
		for _, dist := range []float64{100, 1000, 3000} {
			if p := iconScreenPx(info, dist); p < iconMinPx || p > iconMaxPx {
				t.Errorf("%s at %v: %v px outside [%v, %v]", info.ID, dist, p, iconMinPx, iconMaxPx)
			}
		}
	}
}

// AT1: the icon view trigger is the camera distance where the zoom tilt is 9 degrees.
func TestIconTriggerIsNineDegreeTilt(t *testing.T) {
	const minD, farD = 560.0, 1500.0
	trig := iconTriggerDist(minD, farD)
	zz := (farD - trig) / (farD - minD)
	got := (defaultTilt + (iconCurveMaxTilt-defaultTilt)*zz*zz) * 180 / math.Pi
	if math.Abs(got-iconTiltDeg) > 1e-6 {
		t.Errorf("tilt at trigger = %v deg, want %v", got, iconTiltDeg)
	}
	if mid := (minD + farD) / 2; !(trig > mid-1 && trig < farD) {
		t.Errorf("trigger %v should be a little before the far distance %v and past the midpoint %v", trig, farD, mid)
	}
	const band = 20.0
	if nextIconMode(false, trig-1, 500, trig, band) || !nextIconMode(false, trig, 500, trig, band) {
		t.Error("must switch on at the trigger")
	}
	if !nextIconMode(true, trig-band/2, 500, trig, band) || nextIconMode(true, trig-band-1, 500, trig, band) {
		t.Error("hysteresis band wrong")
	}
}

// AT1: the 2D icon overlay is drawn after the 3D models and outside 3D mode.
func TestIconOverlayDrawnAfterModels(t *testing.T) {
	b, err := os.ReadFile("app.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	units, end, icons := strings.Index(s, "a.drawUnits()"), strings.Index(s, "rl.EndMode3D()"), strings.Index(s, "a.drawStrategicIcons(alpha)")
	if units < 0 || end < 0 || icons < 0 || !(units < end && end < icons) {
		t.Errorf("order wrong: drawUnits %d, EndMode3D %d, icons %d", units, end, icons)
	}
}

// AT2: the icon trigger altitude is 1.35 x the 9-degree tilt altitude.
func TestIconTriggerScaledOut(t *testing.T) {
	const radius = 500.0
	old := iconTriggerDist(560, 1500)
	got := scaleIconTrigger(old, radius)
	if want := radius + 1.35*(old-radius); math.Abs(got-want) > 1e-9 {
		t.Errorf("scaled trigger %v, want %v", got, want)
	}
	if scaleIconTrigger(0, radius) != 0 {
		t.Error("0 trigger must stay 0")
	}
}

// I3: icons appear 2.3x as far from the closest zoom as before.
func TestReachIconTrigger(t *testing.T) {
	if got := reachIconTrigger(1000, 560); math.Abs(got-(560+2.3*440)) > 1e-9 {
		t.Errorf("got %v", got)
	}
	if reachIconTrigger(0, 560) != 0 {
		t.Error("0 must stay 0")
	}
}

func TestIconBarVisible(t *testing.T) {
	u := protocol.UnitState{Health: 100, MaxHealth: 100, Built: 1}
	if iconBarVisible(u) {
		t.Error("full health shows a bar")
	}
	u.Health = 99
	if !iconBarVisible(u) {
		t.Error("damaged unit hides its bar")
	}
	if iconBarVisible(protocol.UnitState{Built: 1}) {
		t.Error("no max health shows a bar")
	}
	site := protocol.UnitState{Health: 50, MaxHealth: 100, Built: 0.5}
	if iconBarVisible(site) {
		t.Error("construction site at its progress health shows a bar")
	}
	site.Health = 30
	if !iconBarVisible(site) {
		t.Error("damaged construction site hides its bar")
	}
}

func TestIconBarSize(t *testing.T) {
	w, h := iconBarSize(iconMinPx)
	if w != 9 || h != 2 {
		t.Errorf("min size bar = %vx%v, want 9x2", w, h)
	}
	w, h = iconBarSize(iconMaxPx)
	if w != iconMaxPx || h != iconBarMaxH {
		t.Errorf("max size bar = %vx%v", w, h)
	}
	for _, f := range []float64{0.01, 0.1, 0.5, 1} {
		if got := iconBarFill(9, f); got < 1 || got > 9 {
			t.Errorf("fill(9,%v) = %v", f, got)
		}
	}
	if iconBarFill(9, 0) != 0 || iconBarFill(9, 0.5) != 5 {
		t.Error("fill at 0 or half wrong")
	}
}
