package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// inputState is the client's selection and in-progress mouse gestures.
type inputState struct {
	sel        selection
	projected  []projectedUnit // this frame's units in screen space
	dragging   bool            // left button is down
	dragStart  screenPt
	attackMode bool // A was pressed: the next right-click is an attack-move
}

// dragRect returns the box being dragged, and whether it is past the threshold.
func (in *inputState) dragRect(mouse screenPt) (screenRect, bool) {
	if !in.dragging || in.dragStart.dist(mouse) < dragThreshold {
		return screenRect{}, false
	}
	return rectFrom(in.dragStart, mouse), true
}

func mousePt() screenPt {
	m := rl.GetMousePosition()
	return screenPt{float64(m.X), float64(m.Y)}
}

func shiftDown() bool { return rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) }

// camView returns the current camera in sim vector types.
func (a *App) camView() camView {
	c := a.cam.Camera3D()
	pos, target := mvec(c.Position), mvec(c.Target)
	fwd := target.Sub(pos).Norm()
	right := fwd.Cross(mvec(c.Up)).Norm()
	return camView{Pos: pos, Forward: fwd, Up: right.Cross(fwd)}
}

// handleInput reads mouse and keyboard for selection and orders. It must run
// after interpolateUnits and updateHover for this frame. Orders go out only
// through a.pending.
func (a *App) handleInput(alpha float64) {
	in := &a.input
	if a.cfg.ScreenshotPath != "" && len(in.sel) == 0 {
		// No mouse in a capture: preselect our units so the rings show up.
		for _, u := range a.curr.Units {
			if u.Owner == localPlayer {
				in.sel = append(in.sel, u.ID)
			}
		}
	}
	in.sel = in.sel.prune(a.curr.Units, localPlayer)

	cam := a.cam.Camera3D()
	project := func(p mathx.Vec3) screenPt {
		s := rl.GetWorldToScreen(vec(p), cam)
		return screenPt{float64(s.X), float64(s.Y)}
	}
	center := func(id protocol.BodyID) mathx.Vec3 { return a.bodyPos(id, alpha) }
	in.projected = projectUnits(a.units, a.camView(), project, center, in.projected[:0])

	mouse, shift := mousePt(), shiftDown()

	// Left button: click select or box select. In attack mode it cancels instead.
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		if in.attackMode {
			in.attackMode = false
		} else {
			in.dragging, in.dragStart = true, mouse
		}
	}
	if in.dragging && rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		in.dragging = false
		in.sel = leftRelease(in.sel, in.projected, in.dragStart, mouse, shift, localPlayer)
	}

	// Right button: move (or attack-move) to the terrain under the cursor.
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) && a.hover.ok {
		if cmd, ok := moveCommand(localPlayer, in.sel, a.hover.planet.body, a.hover.local, in.attackMode, shift); ok {
			a.pending = append(a.pending, cmd)
		}
		in.attackMode = false
	}

	// Hotkeys (letters only; the camera owns the arrow keys).
	if rl.IsKeyPressed(rl.KeyS) {
		if cmd, ok := stopCommand(localPlayer, in.sel); ok {
			a.pending = append(a.pending, cmd)
		}
		in.attackMode = false
	}
	if rl.IsKeyPressed(rl.KeyA) && len(in.sel) > 0 {
		in.attackMode = true
	}
	if len(in.sel) == 0 {
		in.attackMode = false
	}
}

var (
	selectColor = rl.NewColor(120, 255, 140, 255)
	attackColor = rl.NewColor(255, 110, 90, 255)
)

// drawSelection draws a ring on the surface under each selected unit (3D pass).
func (a *App) drawSelection(alpha float64) {
	if len(a.input.sel) == 0 {
		return
	}
	for i := range a.units {
		v := &a.units[i]
		if !a.input.sel.has(v.state.ID) {
			continue
		}
		up := v.center.Sub(a.bodyPos(v.state.Body, alpha)).Norm()
		ground := v.center.Sub(up.Scale(v.radius - 1.5)) // just above the surface
		for _, r := range []float64{v.radius * 1.35, v.radius * 1.45} {
			pts := ringPoints(ground, up, r, 32)
			for k := range pts {
				rl.DrawLine3D(vec(pts[k]), vec(pts[(k+1)%len(pts)]), selectColor)
			}
		}
	}
}

// drawSelectionOverlay draws the drag box and mode text (2D pass).
func (a *App) drawSelectionOverlay() {
	mouse := mousePt()
	if r, ok := a.input.dragRect(mouse); ok {
		x, y := int32(r.Min.X), int32(r.Min.Y)
		w, h := int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
		rl.DrawRectangle(x, y, w, h, rl.NewColor(120, 255, 140, 40))
		rl.DrawRectangleLines(x, y, w, h, selectColor)
	}
	if n := len(a.input.sel); n > 0 {
		rl.DrawText(selectionText(n), 12, 124, 18, selectColor)
	}
	if a.input.attackMode {
		rl.DrawText("ATTACK-MOVE: right-click a target point (left-click cancels)",
			int32(mouse.X)+16, int32(mouse.Y)+16, 16, attackColor)
	}
}

func selectionText(n int) string {
	if n == 1 {
		return "selected: 1 unit"
	}
	return fmt.Sprintf("selected: %d units", n)
}
