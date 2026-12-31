package client

import (
	"fmt"
	"math"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Model lineup (-demo-lineup): every unit and structure in the catalog drawn
// side by side at true scale on a flat ground plane, with its name under it,
// through the same renderer as the game. No planet and no sim: it is for
// judging silhouettes (V5). Arrows / middle-drag orbit, the wheel zooms, Esc quits.

// lineupSlot is one model's place in the lineup: (X, Z) on the ground plane.
type lineupSlot struct {
	info protocol.DefInfo
	x, z float64
	col  int // position in its row (labels alternate height by it)
}

// Lineup spacing, in world units.
const (
	lineupFootprint = 2.6 // a model's slot width, in radii (models reach about 1.2 radii out)
	lineupGap       = 9   // between neighbors in a row
	lineupRowGap    = 18  // between rows (room for two label lines)
)

// lineupRow groups the catalog into rows, front (0) to back: land units;
// air and naval units; orbital units and simple structures; factories.
func lineupRow(d protocol.DefInfo) int {
	if d.Kind == protocol.DefStructure {
		if len(d.Builds) > 0 {
			return 3
		}
		return 2
	}
	switch d.Layer {
	case protocol.LayerLand:
		return 0
	case protocol.LayerOrbital:
		return 2
	}
	return 1
}

// lineupLayout places every def: rows run along X, centered on X = 0, in
// catalog order; the front row is at Z = 0 and later rows go back (-Z).
// Pure and deterministic.
func lineupLayout(defs []protocol.DefInfo) []lineupSlot {
	const rows = 4
	var byRow [rows][]protocol.DefInfo
	for _, d := range defs {
		r := lineupRow(d)
		byRow[r] = append(byRow[r], d)
	}
	width := func(d protocol.DefInfo) float64 { return lineupFootprint * lineupRadius(d) }
	var out []lineupSlot
	z, prevDepth := 0.0, 0.0
	for _, row := range byRow {
		if len(row) == 0 {
			continue
		}
		total, depth := 0.0, 0.0
		for i, d := range row {
			if i > 0 {
				total += lineupGap
			}
			total += width(d)
			depth = math.Max(depth, width(d))
		}
		if len(out) > 0 {
			z -= prevDepth/2 + lineupRowGap + depth/2
		}
		prevDepth = depth
		x := -total / 2
		for i, d := range row {
			w := width(d)
			out = append(out, lineupSlot{info: d, x: x + w/2, z: z, col: i})
			x += w + lineupGap
		}
	}
	return out
}

// lineupRadius is the radius a def is drawn at (as in makeView).
func lineupRadius(d protocol.DefInfo) float64 {
	if d.Radius <= 0 {
		return 5
	}
	return d.Radius
}

// lineupFacing is the heading every lineup model faces: toward the camera
// and a little to its right, so both the front and a side show.
var lineupFacing = mathx.V3(0.5, 0, 0.87)

// lineupViews turns the layout into unit views owned by player 1.
func lineupViews(slots []lineupSlot) []unitView {
	views := make([]unitView, 0, len(slots))
	for i, s := range slots {
		u := protocol.UnitState{
			ID: protocol.EntityID(i + 1), Def: s.info.ID, Owner: 1, Layer: s.info.Layer,
			Health: 1, MaxHealth: 1, Built: 1,
		}
		ground := mathx.V3(s.x, 0, s.z)
		views = append(views, makeView(u, s.info, ground, mathx.V3(0, 1, 0), lineupFacing))
	}
	return views
}

// lineupPose animates a lineup view in place for -demo-anim (A4), with
// made-up motion: land and naval units move at 4 radii/s with a speed
// surge, aircraft weave left and right, every builder builds, and armed
// models fire every 1.5 s.
func lineupPose(v *unitView, clock float64) {
	if v.model == nil {
		return
	}
	r := lineupRadius(v.info)
	phase := unitPhase(v.state.ID)
	in := animInput{
		motion: motionOf(v.info, v.model), radius: r, clock: clock, phase: phase,
		fired: math.Mod(clock+phase*1.5, 1.5),
	}
	if in.motion != motionNone {
		surge := math.Sin(2 * math.Pi * clock / 3)
		in.speed = r * (4 + surge)
		in.accel = r * 2 * math.Pi / 3 * math.Cos(2*math.Pi*clock/3) // d(speed)/dt
		in.walk = math.Mod(clock*math.Min(4/strideRadii, maxWalkHz), 1)
		in.turn = 1.2 * math.Sin(2*math.Pi*clock/4)
	}
	if len(v.info.Builds) > 0 {
		in.work = 1
	}
	if v.pose == nil {
		v.pose = new(animPose)
	}
	computePose(v.model, in, v.pose)
	v.animated = true
}

// runLineup is Run's frame loop in lineup mode. The window, lighting and
// unit renderer are already set up.
func (a *App) runLineup() {
	slots := lineupLayout(a.defOrder)
	views := lineupViews(slots)
	if a.cfg.LineupSheet != "" {
		a.lineupSheet(slots)
		return
	}
	lo, hi := mathx.V3(math.Inf(1), 0, math.Inf(1)), mathx.V3(math.Inf(-1), 0, math.Inf(-1))
	for _, s := range slots {
		r := lineupFootprint * lineupRadius(s.info) / 2
		lo = mathx.V3(math.Min(lo.X, s.x-r), 0, math.Min(lo.Z, s.z-r))
		hi = mathx.V3(math.Max(hi.X, s.x+r), 0, math.Max(hi.Z, s.z+r))
	}
	center := lo.Add(hi).Scale(0.5)
	span := math.Max(hi.X-lo.X, hi.Z-lo.Z)
	cam := OrbitCamera{Dist: span * 0.95, MinDist: span * 0.1, MaxDist: span * 4}
	cam.SetYawPitch(math.Pi/2-0.3, 0.55)
	if a.cfg.CamDist != 0 { // -dist: a fraction of the lineup's span
		cam.Dist = a.cfg.CamDist * span
	}
	if a.cfg.CamYaw != 0 || a.cfg.CamPitch != 0 {
		cam.SetYawPitch(a.cfg.CamYaw, a.cfg.CamPitch)
	}
	cam.Target = vec(center)
	camRadius := span * 0.3 // only scales orbit/zoom speed

	ground := rl.NewColor(70, 84, 70, 255)
	clock := 0.0
	for frameNo := 1; !rl.WindowShouldClose(); frameNo++ {
		if a.cfg.DemoAnim {
			if a.cfg.ScreenshotPath != "" {
				clock = float64(frameNo) / 60
			} else {
				clock += float64(rl.GetFrameTime())
			}
			for i := range views {
				lineupPose(&views[i], clock)
			}
		}
		if a.cfg.ScreenshotPath == "" && rl.IsKeyPressed(rl.KeyEscape) {
			return
		}
		ctl := a.camControls(false) // the player's key bindings and camera speeds (U1 settings)
		ctl.edgePan = false         // a cursor resting at the edge would spin the lineup
		a.glide.frame(&cam, float64(rl.GetFrameTime()), camRadius, ctl, 0, 0, 0)
		c3 := cam.Camera3D()

		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(24, 28, 40, 255))
		rl.BeginMode3D(c3)
		rl.DrawPlane(vec(center.Add(mathx.V3(0, -0.05, 0))), rl.NewVector2(float32(span*1.6), float32(span*1.6)), ground)
		if a.lookOn() {
			a.look.drawPreview(a, views, c3)
		} else {
			a.unitR.draw(views)
		}
		rl.EndMode3D()
		for _, s := range slots {
			r := lineupRadius(s.info)
			p := rl.GetWorldToScreen(vec(mathx.V3(s.x, 0, s.z+r*1.25)), c3)
			name := s.info.Name
			w := measureText(name, 14)
			y := int32(p.Y) + 4 + int32(s.col%2)*16 // alternate heights so neighbors' names don't overlap
			drawText(name, int32(p.X)-w/2+1, y+1, 14, rl.Black)
			drawText(name, int32(p.X)-w/2, y, 14, rl.RayWhite)
		}
		drawText(fmt.Sprintf("model lineup: %d defs   arrows / middle-drag: orbit   scroll: zoom   esc: quit", len(slots)), 12, 12, 18, rl.RayWhite)
		rl.EndDrawing()

		if a.cfg.ScreenshotPath != "" && frameNo >= max(a.cfg.ScreenshotFrames, 2) {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, a.cfg.ScreenshotPath)
			rl.UnloadImage(img)
			return
		}
	}
}

// lineupSheet saves a close-up of every model as DIR/<def>.png, for judging
// them one by one.
func (a *App) lineupSheet(slots []lineupSlot) {
	clock := 0.4
	for _, s := range slots {
		s.x, s.z = 0, 0
		view := lineupViews([]lineupSlot{s})
		if a.cfg.DemoAnim {
			lineupPose(&view[0], clock)
		}
		v := &view[0]
		cam := OrbitCamera{Dist: v.radius * 2.9, MinDist: 1, MaxDist: 1000}
		cam.SetYawPitch(math.Pi/2+0.3, 0.42)
		cam.Target = vec(v.center)
		c3 := cam.Camera3D()
		for range 2 {
			rl.BeginDrawing()
			rl.ClearBackground(rl.NewColor(96, 108, 124, 255))
			rl.BeginMode3D(c3)
			rl.DrawPlane(vec(mathx.V3(0, -0.05, 0)), rl.NewVector2(400, 400), rl.NewColor(92, 98, 88, 255))
			if a.lookOn() {
				a.look.drawPreview(a, view, c3)
			} else {
				a.unitR.draw(view)
			}
			rl.EndMode3D()
			rl.EndDrawing()
		}
		img := rl.LoadImageFromScreen()
		rl.ExportImage(*img, filepath.Join(a.cfg.LineupSheet, string(s.info.ID)+".png"))
		rl.UnloadImage(img)
	}
}
