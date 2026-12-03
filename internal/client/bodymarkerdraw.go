package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

var bodyMarkerCol = rl.NewColor(200, 215, 255, 230)

// drawBodyMarkers draws a screen-edge arrow with name and distance for each
// body other than the focus whose center is off screen (2D pass; the logic
// is edgeMarker in bodymarker.go).
func (a *App) drawBodyMarkers(alpha float64) {
	cam3 := a.cam.Camera3D()
	cam := a.camView()
	project := func(p mathx.Vec3) screenPt {
		s := rl.GetWorldToScreen(vec(p), cam3)
		return screenPt{float64(s.X), float64(s.Y)}
	}
	w, h := float64(rl.GetScreenWidth()), hudBottom() // keep clear of the help line
	for _, b := range a.curr.Bodies {
		if b.ID == a.focus {
			continue
		}
		pos := a.bodyPos(b.ID, alpha)
		pt, ang, off := edgeMarker(cam, project, pos, w, h, bodyMarkerMargin)
		if !off {
			continue
		}
		d := mathx.V3(math.Cos(ang), math.Sin(ang), 0)
		at := func(along, across float64) rl.Vector2 {
			return rl.NewVector2(float32(pt.X+d.X*along-d.Y*across), float32(pt.Y+d.Y*along+d.X*across))
		}
		tip, l, r := at(14, 0), at(-6, 9), at(-6, -9)
		rl.DrawTriangle(tip, l, r, bodyMarkerCol) // one winding is culled; draw both
		rl.DrawTriangle(tip, r, l, bodyMarkerCol)

		text := bodyMarkerText(bodyLabel(b.ID, a.curr), cam.Pos.Dist(pos), b.Radius)
		const size = 16
		tw := float64(rl.MeasureText(text, size))
		back := 16 + math.Abs(d.X)*tw/2 + math.Abs(d.Y)*size // toward the screen center, clear of the arrow
		anchor := screenPt{pt.X - d.X*back, pt.Y - d.Y*back}
		x := mathx.Clamp(anchor.X-tw/2, 4, w-tw-4)
		y := mathx.Clamp(anchor.Y-size/2, 4, h-size-4)
		rl.DrawText(text, int32(x), int32(y), size, bodyMarkerCol)
	}
}
