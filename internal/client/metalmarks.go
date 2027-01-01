package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Marks on free metal, from so far away that the deposits themselves are too small to find: as in
// Titans always, only while somebody who builds is selected, or never. What is being placed on
// metal shows them from everywhere.

const (
	metalMarkPx   = 19.0 // the least a mark is across, in pixels of a window 1200 high
	metalMarkMost = 5.0  // and how many times its own size it gets for that, or clusters run into one
)

// metalMarked reports whether free metal has its marks at any distance (near), and far away.
func (a *App) metalMarked() (near, far bool) {
	near = a.catalog[a.input.placing].NeedsMetalSpot || a.curr.Landing.On && a.curr.Landing.Stage != protocol.LandingDrop
	switch a.settings.Gameplay.MetalMarks {
	case showNever:
		return near, near
	case showSelected:
		return near, near || len(a.input.roles.builders) > 0
	}
	return near, true
}

// growMetal sets how large pm's marks are in this frame, for a camera at eye and the body at center.
func (a *App) growMetal(pm *planetMesh, eye, center mathx.Vec3) {
	dist := max(eye.Dist(center)-pm.terrain.Radius, 1)
	px := dist * math.Tan(float64(a.camera3D().Fovy)*math.Pi/360) * 2 / float64(max(rl.GetScreenHeight(), 1)) // world units
	pm.grow = metalGrow(px, a.iconScale())
}

// metalGrow is how many times its own size a mark is where a pixel is px world units. k is the icons' scale.
func metalGrow(px, k float64) float64 {
	return mathx.Clamp(metalMarkPx*k*px/(2*metalPadRadius), 1, metalMarkMost)
}
