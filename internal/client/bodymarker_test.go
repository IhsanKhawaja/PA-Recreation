package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestEdgeMarker(t *testing.T) {
	const w, h, m = 800.0, 600.0, 20.0
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

	// On screen: no marker.
	if _, _, off := edgeMarker(testCam, testProject, mathx.V3(100, 50, 0), w, h, m); off {
		t.Error("on-screen body got a marker")
	}
	// Off the right edge: marker on the right inset edge, pointing right.
	pt, ang, off := edgeMarker(testCam, testProject, mathx.V3(1000, 0, 0), w, h, m)
	if !off || !near(pt.X, w-m) || !near(pt.Y, h/2) || !near(ang, 0) {
		t.Errorf("right: %v %v %v", pt, ang, off)
	}
	// Above and far left: clamped to whichever inset edge comes first, pointing up-left.
	pt, ang, off = edgeMarker(testCam, testProject, mathx.V3(-2000, 2000, 0), w, h, m)
	if !off || !near(pt.Y, m) || pt.X < m-1e-6 || ang > -math.Pi/2 {
		t.Errorf("up-left: %v %v %v", pt, ang, off)
	}
	// Behind the camera, to its left: direction from the camera frame, not a mirrored projection.
	pt, ang, off = edgeMarker(testCam, testProject, mathx.V3(-500, 0, 2000), w, h, m)
	if !off || !near(pt.X, m) || !near(math.Abs(ang), math.Pi) {
		t.Errorf("behind-left: %v %v %v", pt, ang, off)
	}
	// Straight behind: points down.
	pt, _, off = edgeMarker(testCam, testProject, mathx.V3(0, 0, 3000), w, h, m)
	if !off || !near(pt.Y, h-m) || !near(pt.X, w/2) {
		t.Errorf("straight behind: %v %v", pt, off)
	}
	// Every marker stays inside the inset rectangle.
	for _, p := range []mathx.Vec3{{X: 5000, Y: 3000}, {X: -1, Y: -9000}, {X: 7, Y: 7, Z: 9000}} {
		pt, _, _ := edgeMarker(testCam, testProject, p, w, h, m)
		if pt.X < m-1e-6 || pt.X > w-m+1e-6 || pt.Y < m-1e-6 || pt.Y > h-m+1e-6 {
			t.Errorf("%v: marker %v outside the inset screen", p, pt)
		}
	}
}

func TestBodyMarkerText(t *testing.T) {
	if got := bodyMarkerText("moon 2", 2600, 250); got != "moon 2  2350" {
		t.Errorf("got %q", got)
	}
	if got := bodyMarkerText("planet 1", 100, 500); got != "planet 1  0" {
		t.Errorf("inside the radius: %q", got)
	}
}

// Markers cover neither the panels nor each other.
func TestMarkersKeepClear(t *testing.T) {
	const w, h, tw, size = 1280, 770, 90, 16
	build := screenRect{Min: screenPt{12, 540}, Max: screenPt{330, 760}}
	taken := []screenRect{build}
	for i, m := range []struct {
		pt  screenPt
		ang float64
	}{
		{screenPt{36, 560}, 2.8}, {screenPt{200, 734}, 1.9}, // on the build panel
		{screenPt{1244, 700}, 0.4}, {screenPt{1230, 710}, 0.5}, // two in one corner
		{screenPt{1244, 40}, -0.4},
	} {
		pt, label := placeMarker(m.pt, m.ang, tw, size, w, h, taken)
		for _, r := range taken {
			if r.overlaps(label) || r.overlaps(squareAt(pt, 14)) {
				t.Errorf("marker %d at %v, label %v covers %v", i, pt, label, r)
			}
		}
		taken = append(taken, label, squareAt(pt, 14))
	}
	if pt, _ := placeMarker(screenPt{1244, 300}, 0, tw, size, w, h, nil); pt != (screenPt{1244, 300}) {
		t.Errorf("moved to %v without need", pt)
	}
	// They don't jump: not from rounding at the edge, nor while sliding into a panel.
	if pt, _ := placeMarker(screenPt{600, math.Nextafter(bodyMarkerMargin, 0)}, -1.5, tw, size, w, h, nil); math.Abs(pt.Y-bodyMarkerMargin) > 1 {
		t.Errorf("on the top edge it jumps to %v", pt.Y)
	}
	last := 0.0
	for y := 500.0; y < 600; y += 3 {
		pt, _ := placeMarker(screenPt{36, y}, 3, tw, size, w, h, []screenRect{build})
		if pt.Y < last-1 {
			t.Errorf("sliding down it jumps up from %v to %v", last, pt.Y)
		}
		last = pt.Y
	}
}

// The text at the cursor is read whole: not cut off at the edge, nor behind a panel.
func TestBesideCursor(t *testing.T) {
	const w, bottom, tw, size = 1280, 690, 480, 16
	build := screenRect{Min: screenPt{0, 400}, Max: screenPt{270, 720}}
	bar := screenRect{Min: screenPt{270, 640}, Max: screenPt{940, 720}}
	panels := []screenRect{build, bar}
	for _, p := range []screenPt{{600, 300}, {1270, 300}, {150, 520}, {150, 390}, {260, 500}, {1000, 710}} {
		at := besideCursor(p, tw, size, w, bottom, panels)
		l := screenRect{Min: at, Max: screenPt{at.X + tw, at.Y + size}}
		if l.Min.X < 0 || l.Max.X > w || l.Max.Y > bottom || l.overlaps(build) {
			t.Errorf("cursor %v: the text is at %v", p, l)
		}
	}
	if at := besideCursor(screenPt{600, 300}, tw, size, w, bottom, panels); at != (screenPt{616, 316}) {
		t.Errorf("moved to %v without need", at)
	}
}
