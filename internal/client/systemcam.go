package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// System camera (CAM1, CAM3). Zooming out past planetEnterZoom body radii
// detaches the camera from the focused body into a free camera, with orbit
// rings and no unit commands. Middle-drag pans it, right-drag rotates it, and
// zooming in on a body until the camera is within planetExitZoom of its radius
// focuses that body (no Tab needed).
const (
	planetMaxZoom   = 8.0   // planet camera max distance, in body radii
	planetEnterZoom = 7.0   // planet distance (radii) that enters system view
	planetExitZoom  = 5.25  // planet distance (radii) restored when leaving: below the enter threshold
	sysStartZoom    = 1.6   // system camera distance (home orbit radii) when entering
	sysMinZoom      = 0.005 // free camera can get close to any body
	sysMaxZoom      = 3.0
	sysBlendRate    = 3.0 // blend speed, 1/s
)

// systemCam is the free camera state. mix is 0 on the planet camera, 1 on
// the system camera, and eases between them.
type systemCam struct {
	on  bool
	mix float64
	cam OrbitCamera
}

// nextSystemMode applies the zoom threshold for entering system view. Once on,
// the view stays on until scroll-to-focus leaves it (see focusedBody).
func nextSystemMode(on bool, planetDist, radius, sysDist, homeR float64) bool {
	if homeR <= 0 || radius <= 0 {
		return false
	}
	if !on {
		return planetDist >= planetEnterZoom*radius
	}
	return true
}

// stepMix moves mix toward its goal at sysBlendRate.
func stepMix(mix float64, on bool, dt float64) float64 {
	goal := 0.0
	if on {
		goal = 1
	}
	d := sysBlendRate * dt
	return mix + math.Max(-d, math.Min(d, goal-mix))
}

func ease(t float64) float64 { return t * t * (3 - 2*t) }

// blendCamera interpolates two cameras by t (0 = a, 1 = b).
func blendCamera(a, b rl.Camera3D, t float64) rl.Camera3D {
	k := float32(ease(math.Max(0, math.Min(1, t))))
	lerp := func(p, q rl.Vector3) rl.Vector3 { return rl.Vector3Add(rl.Vector3Scale(p, 1-k), rl.Vector3Scale(q, k)) }
	out := a
	out.Position, out.Target = lerp(a.Position, b.Position), lerp(a.Target, b.Target)
	// The up vector must blend too: keeping a's up made the system camera
	// render with the planet camera's up, so the view flipped against its own
	// controls (CAM4).
	if up := lerp(a.Up, b.Up); rl.Vector3Length(up) > 1e-4 {
		out.Up = rl.Vector3Normalize(up)
	} else {
		out.Up = b.Up
	}
	return out
}

// rightDragPx is how far (pixels) the mouse may move during a right-press in
// the system view and still count as a click; further than this it is a camera
// rotation. In the planet view it is formationDragPx, and a drag draws a line.
const rightDragPx = 5.0

// rightHold tracks one right-button press: a click (orders) or a drag (rotate,
// or a formation line).
type rightHold struct {
	active, dragged bool
	start           screenPt
	slack           float64 // pixels it may move and stay a click
}

// press starts a hold; a press over UI never rotates or orders.
func (h *rightHold) press(p screenPt, overUI bool, slack float64) {
	*h = rightHold{active: !overUI, start: p, slack: slack}
}

// moved reports whether the hold is now a drag.
func (h *rightHold) moved(p screenPt) bool {
	if h.active && !h.dragged && p.dist(h.start) > h.slack {
		h.dragged = true
	}
	return h.active && h.dragged
}

// release ends the hold and reports whether it was a click (no drag).
func (h *rightHold) release() bool {
	click := h.active && !h.dragged
	*h = rightHold{}
	return click
}

// zoomBody is a body as seen by the scroll-to-focus pick.
type zoomBody struct {
	ID     protocol.BodyID
	Pos    mathx.Vec3
	Radius float64
}

// pickZoomBody returns the body nearest the ray (origin, dir), within a
// tolerance of a few radii or a few percent of its range, so that zooming on
// a distant moon still counts.
func pickZoomBody(origin, dir mathx.Vec3, bodies []zoomBody) (protocol.BodyID, bool) {
	best, bestScore, found := protocol.BodyID(0), math.Inf(1), false
	for _, b := range bodies {
		rel := b.Pos.Sub(origin)
		along := rel.Dot(dir)
		if along <= 0 {
			continue
		}
		perp := rel.Sub(dir.Scale(along)).Len()
		tol := math.Max(2*b.Radius, 0.08*along)
		if score := perp / tol; score <= 1 && score < bestScore {
			best, bestScore, found = b.ID, score, true
		}
	}
	return best, found
}

// focusedBody returns the body whose radius-relative distance to the eye is
// within planetExitZoom, nearest first: the camera is close enough to orbit it.
func focusedBody(eye mathx.Vec3, bodies []zoomBody) (protocol.BodyID, bool) {
	best, bestRatio, found := protocol.BodyID(0), math.Inf(1), false
	for _, b := range bodies {
		if b.Radius <= 0 {
			continue
		}
		if r := b.Pos.Sub(eye).Len() / b.Radius; r <= planetExitZoom && r < bestRatio {
			best, bestRatio, found = b.ID, r, true
		}
	}
	return best, found
}

// zoomBodies lists the snapshot's bodies at their interpolated positions.
func (a *App) zoomBodies(alpha float64) []zoomBody {
	out := make([]zoomBody, 0, len(a.curr.Bodies))
	for _, b := range a.curr.Bodies {
		out = append(out, zoomBody{b.ID, a.bodyPos(b.ID, alpha), b.Radius})
	}
	return out
}

// camera3D is the camera for this frame, blended between the planet and
// the system camera. Everything that projects or picks must use it.
func (a *App) camera3D() rl.Camera3D {
	if a.lookCam != nil { // staged look shots (lookstage.go)
		return *a.lookCam
	}
	c := a.overGround(a.cam.Camera3D())
	if a.menu.top() == mmDesign {
		c = besidePanel(c, designPanelRight, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())) // designerdraw.go
	}
	if a.sys.mix > 0 {
		c = blendCamera(c, a.sys.cam.Camera3D(), a.sys.mix)
	}
	return c
}

// updateSystemCam runs the camera for one frame: the planet camera follows
// the focused body, the system camera is free (CAM3: it keeps wherever it was
// panned), and zooming switches between them.
func (a *App) updateSystemCam(frame, alpha float64, ctl camControls) {
	homeR := a.homeOrbitRadius()
	radius := a.bodyRadius(a.focus)
	a.cam.Target = vec(a.bodyPos(a.focus, alpha))
	if a.sys.on {
		ctl.pan, ctl.northUp = true, false
		sc := &a.sys.cam
		// The camera's own speeds scale with its distance to the target.
		wheel := sc.Update(frame, sc.Dist/2, ctl)
		bodies := a.zoomBodies(alpha)
		if wheel > 0 {
			a.zoomTowardBody(wheel*ctl.zoom, bodies)
		}
		if id, ok := focusedBody(mvec(sc.Position()), bodies); ok {
			a.focusFromSystem(id, alpha)
		}
	} else {
		a.cam.Update(frame, radius, ctl)
		if ctl.northUp {
			a.cam.Level(frame)
		}
		if nextSystemMode(false, a.cam.Dist, radius, 0, homeR) {
			a.setSystemView(true)
		}
	}
	td, _ := a.terrainOf(a.focus)
	a.cam.TiltFar = tiltFarDist(td, radius) // AT1
	far := a.cam.MaxDist                    // I1, AT1: icon curve on the pre-CAM6 tilt far distance (half the CAM6 altitude)
	if a.cam.TiltFar > a.cam.MinDist {
		far = math.Min(radius+(a.cam.TiltFar-radius)/2, a.cam.MaxDist)
	}
	trig := 0.0
	if a.cam.TiltFar > 0 {
		trig = scaleIconTrigger(iconTriggerDist(a.cam.MinDist, far), radius) // AT2
		trig = reachIconTrigger(trig, a.cam.MinDist)                         // I3
	}
	a.iconMode = nextIconMode(a.iconMode, a.cam.Dist, radius, trig, float64(iconBandFrac*(far-a.cam.MinDist)))
	prev := a.sys.mix
	a.sys.mix = stepMix(a.sys.mix, a.sys.on, frame)
	if (prev == 0) != (a.sys.mix == 0) {
		a.setClipPlanes()
	}
}

// setClipPlanes widens the planes whenever the system camera is in play.
func (a *App) setClipPlanes() {
	if r := a.homeOrbitRadius(); a.sys.mix > 0 && r > 0 {
		rl.SetClipPlanes(systemViewNear, systemViewFar*r)
		return
	}
	rl.SetClipPlanes(1, 20000)
}

// setSystemView switches modes, resetting distances to the far side of the
// thresholds so the camera does not bounce back.
func (a *App) setSystemView(on bool) {
	homeR := a.homeOrbitRadius()
	if on && homeR <= 0 {
		return
	}
	a.sys.on = on
	if on {
		a.sys.cam = systemOrbitCam(homeR)
		if a.sys.mix == 0 { // CAM4: keep the eye and look direction of the planet camera
			a.sys.cam = enterSystemCam(a.cam.Camera3D(), vec(a.bodyPos(a.focus, 1)), homeR)
		} else {
			a.sys.cam.Target = vec(sunPosition(a.curr))
		}
		a.input.dragging, a.input.rightHold, a.input.line, a.input.placing = false, rightHold{}, formationDrag{}, ""
		a.input.setMode(modeNone)
		a.input.del.cancel()
	} else {
		a.cam.Dist = planetExitZoom * a.bodyRadius(a.focus)
	}
}

// systemOrbitCam is the free camera, framing the whole home orbit.
func systemOrbitCam(homeR float64) OrbitCamera {
	c := OrbitCamera{Dist: sysStartZoom * homeR, MinDist: sysMinZoom * homeR, MaxDist: sysMaxZoom * homeR}
	c.SetYawPitch(0.6, 0.75)
	return c
}

// enterSystemCam builds the system camera that sits exactly where the planet
// camera pc is and looks the same way, so zooming out is a pull-back along
// the view ray. Its pivot is the point on that ray at the planet's depth: it
// is in front of the camera (so rotation turns the view about what you were
// looking at, with no jump) and sits at the planet you just left, without the
// sun-ward recentering a fixed pivot would cause.
func enterSystemCam(pc rl.Camera3D, planet rl.Vector3, homeR float64) OrbitCamera {
	fwd := rl.Vector3Normalize(rl.Vector3Subtract(pc.Target, pc.Position))
	depth := float64(rl.Vector3DotProduct(rl.Vector3Subtract(planet, pc.Position), fwd))
	c := systemOrbitCam(homeR)
	depth = math.Max(depth, c.MinDist)
	c.Dir, c.Up = rl.Vector3Scale(fwd, -1), pc.Up
	c.orthonormalize()
	c.Target = rl.Vector3Add(pc.Position, rl.Vector3Scale(fwd, float32(depth)))
	c.Dist = math.Min(depth, c.MaxDist)
	return c
}

// camAction is what a right-button gesture does in a given view.
type camAction int

const (
	rightNothing camAction = iota
	rightOrder             // a click: orders
	rightRotate            // a drag moving the camera
)

// rightGesture routes a right-button gesture. The camera only moves with it in
// the system view; in the planet view a drag draws a formation line (G15).
func rightGesture(systemView, dragged bool) camAction {
	switch {
	case !dragged:
		return rightOrder
	case systemView:
		return rightRotate
	}
	return rightNothing
}

// dragCamera applies one frame of mouse drag (dx, dy pixels) to c, in c's own
// screen-space right/up vectors, so it never inverts. pan moves the target
// (middle-drag, system view); otherwise the camera turns about the target.
func dragCamera(c *OrbitCamera, dx, dy, rate float64, pan bool) {
	if pan {
		c.Pan(-dx*rate, dy*rate)
		return
	}
	c.Orbit(dx*rate, dy*rate)
}

// zoomTowardBody (CAM3) pulls the free camera's target toward the body under
// the cursor (else the one nearest the screen center) as the wheel zooms in,
// so the body grows and eventually takes focus.
func (a *App) zoomTowardBody(wheel float64, bodies []zoomBody) {
	cam := a.camera3D()
	rays := []rl.Vector2{rl.GetMousePosition(), rl.NewVector2(float32(rl.GetScreenWidth())/2, float32(rl.GetScreenHeight())/2)}
	for _, p := range rays {
		ray := rl.GetScreenToWorldRay(p, cam)
		if id, ok := pickZoomBody(mvec(ray.Position), mvec(ray.Direction), bodies); ok {
			for _, b := range bodies {
				if b.ID == id {
					k := float32(math.Min(0.5, 0.3*wheel))
					a.sys.cam.Target = rl.Vector3Add(a.sys.cam.Target, rl.Vector3Scale(rl.Vector3Subtract(vec(b.Pos), a.sys.cam.Target), k))
					a.sys.cam.Dist *= 1 - 0.12*wheel
				}
			}
			return
		}
	}
}

// focusFromSystem leaves system view and orbits body id, starting from the
// free camera's position and orientation so the hand-over does not jump.
func (a *App) focusFromSystem(id protocol.BodyID, alpha float64) {
	sc := a.sys.cam
	pb := vec(a.bodyPos(id, alpha))
	off := rl.Vector3Subtract(sc.Position(), pb)
	a.setFocus(id)
	a.setSystemView(false)
	a.cam.Target = pb
	a.cam.Dir, a.cam.Up = sc.Dir, sc.Up
	if l := rl.Vector3Length(off); l > 0 {
		a.cam.Dir = rl.Vector3Scale(off, 1/l)
		a.cam.orthonormalize()
	}
	a.cam.Dist = math.Max(a.cam.MinDist, math.Min(a.cam.MaxDist, float64(rl.Vector3Length(off))))
}

// rightDragInput (CAM3, CAM4): in the system view a right-press that moves
// more than rightDragPx rotates the camera (trackball, no pole limit); in the
// planet view that drag draws a formation line (G15, formationdraw.go). A press
// released without moving is a click (in.rightClick), which handleInput turns
// into orders.
func (a *App) rightDragInput(paused bool) {
	in := &a.input
	in.rightClick = false
	if paused {
		in.rightHold, in.line = rightHold{}, formationDrag{}
		return
	}
	mouse := mousePt()
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		overUI := hitRow(in.buildRows, mouse) >= 0 || hitRow(in.factoryRows, mouse) >= 0 ||
			hitRow(in.tabRows, mouse) >= 0 || hitRow(in.selRows, mouse) >= 0 || hitRow(in.cmdRows, mouse) >= 0
		slack := formationDragPx
		if a.sys.on {
			slack = rightDragPx
		}
		in.rightHold.press(mouse, overUI, slack)
	}
	if rl.IsMouseButtonDown(rl.MouseButtonRight) && in.rightHold.moved(mouse) && rightGesture(a.sys.on, true) == rightRotate {
		d := rl.GetMouseDelta()
		c := &a.sys.cam
		dragCamera(c, float64(d.X), float64(d.Y), rotDragRate, false)
	}
	if rl.IsMouseButtonReleased(rl.MouseButtonRight) {
		in.rightClick = in.rightHold.release()
	}
}
