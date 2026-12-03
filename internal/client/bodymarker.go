package client

import (
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Off-screen body markers (T13). When another body's center is off screen
// (or behind the camera), the HUD draws an arrow at the screen edge pointing
// toward it, with its name and distance. Pure logic, no raylib calls;
// hudraw.go draws the marker.

// bodyMarkerMargin keeps markers this many pixels inside the screen edge.
const bodyMarkerMargin = 36.0

// edgeMarker finds where to put the marker for a world point: off is false
// when the point projects onto the screen (inset by margin) in front of the
// camera, so no marker is needed. Otherwise pt is on the inset screen
// rectangle in the point's direction from the screen center, and angle is
// that direction in screen space (radians, x right, y down).
//
// Points behind the camera can't be projected (raylib mirrors them), so
// their direction comes from the camera frame instead: right and up
// components, with straight behind treated as "down".
func edgeMarker(cam camView, project projectFunc, target mathx.Vec3, w, h, margin float64) (pt screenPt, angle float64, off bool) {
	c := screenPt{w / 2, h / 2}
	rel := target.Sub(cam.Pos)
	var dx, dy float64
	if rel.Dot(cam.Forward) > 0 {
		p := project(target)
		if p.X >= margin && p.X <= w-margin && p.Y >= margin && p.Y <= h-margin {
			return p, 0, false
		}
		dx, dy = p.X-c.X, p.Y-c.Y
	} else {
		right := cam.Forward.Cross(cam.Up)
		dx, dy = rel.Dot(right), -rel.Dot(cam.Up)
	}
	if math.Hypot(dx, dy) < 1e-9 {
		dx, dy = 0, 1
	}
	ex, ey := math.Max(w/2-margin, 1), math.Max(h/2-margin, 1)
	s := math.Inf(1)
	if dx != 0 {
		s = ex / math.Abs(dx)
	}
	if dy != 0 {
		s = math.Min(s, ey/math.Abs(dy))
	}
	return screenPt{c.X + dx*s, c.Y + dy*s}, math.Atan2(dy, dx), true
}

// bodyMarkerText is the label next to an off-screen body's arrow: its name
// and the distance from the camera to its surface.
func bodyMarkerText(name string, camDist, radius float64) string {
	return fmt.Sprintf("%s  %.0f", name, math.Max(camDist-radius, 0))
}
