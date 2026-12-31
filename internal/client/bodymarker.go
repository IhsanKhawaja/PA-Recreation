package client

import (
	"fmt"
	"math"
	"slices"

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

// squareAt is the square of half-size r around p.
func squareAt(p screenPt, r float64) screenRect {
	return screenRect{Min: screenPt{p.X - r, p.Y - r}, Max: screenPt{p.X + r, p.Y + r}}
}

func (r screenRect) overlaps(o screenRect) bool {
	return r.Min.X < o.Max.X && o.Min.X < r.Max.X && r.Min.Y < o.Max.Y && o.Min.Y < r.Max.Y
}

// placeMarker moves the marker at pt up or down until neither its arrow nor its
// label (tw wide, size high, on the side of the screen's center) covers
// anything in taken, and returns its place and the label's. Where the whole edge
// is taken, it goes as far inward as it must. It stays where it is when there is
// no such place on the w by h screen.
func placeMarker(pt screenPt, angle, tw, size, w, h float64, taken []screenRect) (screenPt, screenRect) {
	dx, dy := math.Cos(angle), math.Sin(angle)
	back := 16 + float64(math.Abs(dx)*tw/2) + float64(math.Abs(dy)*size) // clear of the arrow
	label := func(p screenPt) screenRect {
		x := mathx.Clamp(p.X-float64(dx*back)-tw/2, 4, w-tw-4)
		y := mathx.Clamp(p.Y-float64(dy*back)-size/2, 4, h-size-4)
		return screenRect{Min: screenPt{x, y}, Max: screenPt{x + tw, y + size}}
	}
	inward := 1.0
	if pt.X > w/2 {
		inward = -1
	}
	for x := 0.0; x < w/2; x += 8 {
		for step := 0.0; step < h; step++ {
			for _, y := range [2]float64{pt.Y - step, pt.Y + step} {
				p := screenPt{pt.X + inward*x, y}
				if y < bodyMarkerMargin-0.5 || y > h-bodyMarkerMargin+0.5 {
					continue
				}
				l := label(p)
				if !slices.ContainsFunc(taken, func(r screenRect) bool { return r.overlaps(l) || r.overlaps(squareAt(p, 14)) }) {
					return p, l
				}
			}
		}
	}
	return pt, label(pt)
}

// panels is where the build, factory, selection and order panels are, with
// their tabs.
func (in *inputState) panels() []screenRect {
	return append(append([]screenRect{}, in.pods...), in.tabRows...)
}

// bodyMarkerText is the label next to an off-screen body's arrow: its name
// and the distance from the camera to its surface.
func bodyMarkerText(name string, camDist, radius float64) string {
	return fmt.Sprintf("%s  %.0f", name, math.Max(camDist-radius, 0))
}

// besideCursor is where a line of text tw wide and size high goes that belongs to the
// cursor at p: below and to the right of it, on the screen (w wide, bottom is where the
// help line begins), and clear of the panels, which are drawn over it.
func besideCursor(p screenPt, tw, size, w, bottom float64, panels []screenRect) screenPt {
	const gap = 16
	at := screenPt{p.X + gap, min(p.Y+gap, bottom-size-gap/2)}
	for range panels { // clear of one it may be on the next
		moved := false
		for _, r := range panels {
			l := screenRect{Min: at, Max: screenPt{at.X + tw, at.Y + size}}
			if r.overlaps(l) && r.Max.X+gap/2+tw < w {
				at.X, moved = r.Max.X+gap/2, true
			}
		}
		if !moved {
			break
		}
	}
	return screenPt{max(min(at.X, w-tw-gap/2), gap/2), at.Y}
}
