package client

import (
	"math"
	"runtime"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// System camera (CAM1, CAM3). Zooming out past planetEnterZoom body radii
// detaches the camera from the focused body into a free camera, with orbit
// rings and no unit commands. Middle-drag pans it, right-drag rotates it, and
// zooming in goes to the body under the cursor, else to the one nearest the
// middle of the view, until the camera is within planetExitZoom of its radius:
// then it orbits that body (no Tab needed). Scrolling in on another body in the
// planet view flies there the same way.
const (
	planetMaxZoom   = 8.0   // planet camera max distance, in body radii
	planetEnterZoom = 7.0   // planet distance (radii) that enters system view
	planetExitZoom  = 5.25  // planet distance (radii) restored when leaving: below the enter threshold
	sysStartZoom    = 1.6   // system camera distance (home orbit radii) when entering
	sysMinZoom      = 0.005 // free camera can get close to any body
	sysMaxZoom      = 3.0
	sysBlendRate    = 3.0                 // blend speed, 1/s
	planetTooClose  = 1.6                 // radii: a free camera that is moved this close to a body orbits it from then on
	zoomSlackPx     = 40.0                // the cursor is still on a body this far beside it
	zoomLeastPx     = 8.0                 // and far bodies are at least this large to the cursor
	menuLean        = 4.5 * math.Pi / 180 // the main menu's planet is seen a little from the side
	zoomHoldPx      = 12.0                // while the cursor stays within this, scrolling goes on to the same body
)

// systemCam is the free camera state. mix is 0 on the planet camera, 1 on
// the system camera, and eases between them.
type systemCam struct {
	on   bool
	mix  float64
	cam  OrbitCamera
	hold zoomHold
	over bool // the planet camera took over where this one was: there is no way back to show
}

// zoomHold is the body that scrolling in is on the way to. On the way the body
// moves toward the middle of the screen and others may come under the cursor.
type zoomHold struct {
	on bool
	id protocol.BodyID
	at screenPt // the cursor when it was chosen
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

// pickZoomBody returns the body that zooming in goes to: the one under the
// cursor (on is true; the front one, if there are several), else one just beside
// it, else the one nearest the middle of the view. ok is false only without bodies.
func pickZoomBody(l lens, cursor screenPt, bodies []zoomBody) (id protocol.BodyID, on, ok bool) {
	// gap is how far off a body's rim dir points, in pixels at the middle of the screen.
	gap := func(b zoomBody, dir mathx.Vec3) float64 {
		rel := b.Pos.Sub(l.eye)
		size := math.Asin(math.Min(1, b.Radius/math.Max(rel.Len(), 1e-9)))
		return rel.AngleTo(dir)/l.px - math.Max(size/l.px, zoomLeastPx)
	}
	best := math.Inf(1)
	ray := l.ray(cursor)
	for _, b := range bodies {
		if far := b.Pos.Dist(l.eye); gap(b, ray) <= 0 && far < best {
			best, id, on = far, b.ID, true
		}
	}
	if on {
		return id, true, true
	}
	for _, b := range bodies {
		if g := gap(b, ray); g <= zoomSlackPx && g < best {
			best, id, ok = g, b.ID, true
		}
	}
	if ok {
		return id, false, true
	}
	for _, b := range bodies { // by its center: a small moon in the middle comes before a planet that begins beside it
		if off := b.Pos.Sub(l.eye).AngleTo(l.front); off < best {
			best, id, ok = off, b.ID, true
		}
	}
	return id, false, ok
}

// bodyWithin returns the body nearest to eye, in its own radii, if it is within
// reach of them.
func bodyWithin(eye mathx.Vec3, bodies []zoomBody, reach float64) (protocol.BodyID, bool) {
	best, found := protocol.BodyID(0), false
	for _, b := range bodies {
		if b.Radius <= 0 {
			continue
		}
		if r := b.Pos.Dist(eye) / b.Radius; r <= reach {
			best, reach, found = b.ID, r, true
		}
	}
	return best, found
}

// zoomBodies lists the snapshot's bodies at their interpolated positions.
func (a *App) zoomBodies(alpha float64) []zoomBody {
	out := make([]zoomBody, 0, len(a.curr.Bodies))
	for _, b := range a.curr.Bodies {
		if b.Gone(a.curr.Tick) {
			continue
		}
		out = append(out, zoomBody{b.ID, a.bodyPos(b.ID, alpha), b.Radius})
	}
	return out
}

// camera3D is the camera for this frame, blended between the planet and
// the system camera. Everything that projects or picks must use it.
func (a *App) camera3D() rl.Camera3D {
	if a.lookCam != nil { // staged look shots (lookstage.go)
		return a.home.camera(*a.lookCam, a.frame)
	}
	own := a.cam
	if a.menuOn() {
		own.Tilt = math.Max(own.Tilt, menuLean)
	}
	c := a.overGround(own.Camera3D())
	if up := a.podGaze(mvec(c.Position), mvec(c.Target)); up > 0 { // drop.go
		to := rl.Vector3Subtract(c.Target, c.Position)
		right := rl.Vector3Normalize(rl.Vector3CrossProduct(to, c.Up))
		c.Target, c.Up = rl.Vector3Add(c.Position, rotateAbout3(to, right, up)), rotateAbout3(c.Up, right, up)
	}
	if a.jolt != (mathx.Vec3{}) { // planetbreak.go
		c.Position, c.Target = rl.Vector3Add(c.Position, vec(a.jolt)), rl.Vector3Add(c.Target, vec(a.jolt.Scale(0.6)))
	}
	if sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()); a.menu.top() == mmDesign {
		c = besidePanel(c, designPanelRight*float32(zoomFor(float64(sw), float64(sh))), sw, sh) // designerdraw.go
	} else if a.menuOn() {
		c = besidePanel(c, menuSide(sw, sh), sw, sh) // projection.go
	}
	switch { // on the way in and out by the wheel it is one long zoom: both have the same view where one takes over
	case a.sys.on:
		c = a.sys.cam.Camera3D()
	case a.sys.mix > 0 && !a.sys.over:
		c = blendCamera(c, bodyFrame{}.camera(a.sys.cam.Camera3D(), a.home), a.sys.mix)
	}
	return a.home.camera(c, a.frame) // bodyturn.go
}

// updateSystemCam runs the camera for one frame: the planet camera follows
// the focused body, the system camera is free (CAM3: it keeps wherever it was
// panned), and zooming switches between them.
func (a *App) updateSystemCam(frame, alpha float64, ctl camControls) {
	radius := a.bodyRadius(a.focus)
	a.cam.Target = vec(a.bodyPos(a.focus, alpha))
	turned, dx, dy := 0.0, 0, 0
	if ctl.mouse {
		turned = a.wheel.notches(wheelMove(), frame, runtime.GOOS == "darwin")
		if ctl.edgePan && rl.IsWindowFocused() {
			dx, dy = edgeDirs(mousePt(), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
		}
	}
	if turned != 0 || ctl.left || ctl.right || ctl.up || ctl.down || ctl.mouse && middleDown() {
		a.flight.land(&a.cam)
	}
	a.flight.frame(&a.cam, frame)
	if !a.sys.on {
		wheel := a.glide.frame(&a.cam, frame, radius, ctl, turned, dx, dy)
		if wheel > 0 && ctl.mouse && a.overOtherBody(alpha) {
			a.setSystemView(true) // and there, below
			a.zoomToBody(wheel, alpha)
		} else {
			a.zoomPlanet(wheel, ctl.mouse)
			if nextSystemMode(false, a.cam.Dist, radius, 0, a.homeOrbitRadius()) {
				a.setSystemView(true)
			}
		}
		a.middleDrag(frame, alpha, ctl)
	} else {
		sc := &a.sys.cam
		before := *sc
		// The camera's own speeds scale with its distance to the target.
		wheel := a.glide.frame(sc, frame, sc.Dist/2, ctl, turned, dx, dy)
		if wheel < 0 {
			sc.zoomBy(wheel, 0)
		}
		if wheel != 0 {
			a.slide = 0 // hold on to it at its new distance
		}
		a.middleDrag(frame, alpha, ctl)
		if wheel > 0 {
			a.zoomToBody(wheel, alpha)
		} else if *sc != before {
			a.sys.hold.on = false
			a.orbitIfClose(alpha)
		}
	}
	prev := a.sys.mix
	a.sys.mix = stepMix(a.sys.mix, a.sys.on, frame)
	if prev > 0 || a.sys.mix > 0 {
		a.setClipPlanes()
	}
}

// setClipPlanes widens the planes whenever the system camera is in play.
//
// Seen from far away the sea bed is close under the sea, too close for a depth
// buffer that begins right before the camera: the near plane moves out with the
// distance to the nearest body.
func (a *App) setClipPlanes() {
	r := a.homeOrbitRadius()
	if a.sys.mix <= 0 || r <= 0 {
		rl.SetClipPlanes(1, 20000)
		return
	}
	solid := append(a.zoomBodies(1), zoomBody{Pos: a.sunAt(), Radius: sunGlowMax * sunRadius(a.curr)})
	rl.SetClipPlanes(systemNear(mvec(a.camera3D().Position), solid), systemViewFar*r)
}

// systemNear is the near clip plane of the system view for a camera at eye.
func systemNear(eye mathx.Vec3, bodies []zoomBody) float64 {
	room := math.Inf(1)
	for _, b := range bodies {
		room = math.Min(room, b.Pos.Dist(eye)-1.5*b.Radius) // with its air and what flies there
	}
	if math.IsInf(room, 1) {
		return systemViewNear
	}
	return math.Max(systemViewNear, 0.2*room)
}

// setSystemView switches modes, resetting distances to the far side of the
// thresholds so the camera does not bounce back.
func (a *App) setSystemView(on bool) {
	homeR := a.homeOrbitRadius()
	if on && homeR <= 0 {
		return
	}
	from := a.camera3D() // still of the view as it is
	was := a.home
	a.sys.on, a.sys.hold, a.sys.over = on, zoomHold{}, false
	a.setFrame(a.frameAlpha)
	from = was.camera(from, a.home)
	if on {
		// CAM4: keep the eye and look direction of the view as it is, also in the
		// middle of the change back from the system view.
		a.sys.cam = enterSystemCam(from, vec(a.bodyPos(a.focus, 1)), homeR)
		if a.sys.mix > 0 {
			a.sys.mix = 1
		}
		a.input.dragging, a.input.rightHold, a.input.line, a.input.placing, a.input.build = false, rightHold{}, formationDrag{}, "", buildDrag{}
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

// overOtherBody reports whether the cursor is on a body beside, before or over
// the horizon of the one in view.
func (a *App) overOtherBody(alpha float64) bool {
	if a.homeOrbitRadius() <= 0 {
		return false // no system view to go there with
	}
	id, on, _ := pickZoomBody(a.lens(), mousePt(), a.zoomBodies(alpha))
	return on && id != a.focus
}

// zoomPlanet zooms the planet camera: in on the ground under the mouse, which stays
// there for as long as the wheel turns and the mouse doesn't move. With the mouse on a
// panel's buttons that is the middle of the view.
func (a *App) zoomPlanet(wheel float64, mouse bool) {
	p := mousePt()
	if wheel <= 0 || !mouse || a.input.onButton(p) {
		a.cam.zoomBy(wheel, a.cam.Radius)
		a.zoomOn = planetGrab{}
		return
	}
	if p != a.zoomAt {
		a.zoomOn, a.zoomAt = planetGrab{}, p
	}
	a.zoomOn.zoomIn(&a.cam, wheel, p, float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()), a.camLifted, a.pickGround)
}

// lens is the camera of this frame.
func (a *App) lens() lens {
	return lensOf(a.camera3D(), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
}

// zoomToBody runs zoomIn with this frame's cursor.
func (a *App) zoomToBody(wheel, alpha float64) {
	w, h := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	if id, near := a.sys.zoomIn(mousePt(), w, h, wheel, a.zoomBodies(alpha)); near {
		a.focusFromSystem(id, alpha)
	}
}

// zoomIn flies the free camera wheel notches toward the body that pickZoomBody
// names for the cursor at p on a w x h screen, and says which one that is once it
// is near enough to orbit.
func (s *systemCam) zoomIn(p screenPt, w, h, wheel float64, bodies []zoomBody) (id protocol.BodyID, near bool) {
	if !s.hold.on || s.hold.at.dist(p) > zoomHoldPx {
		id, _, ok := pickZoomBody(lensOf(s.cam.Camera3D(), w, h), p, bodies)
		s.hold = zoomHold{on: ok, id: id, at: p}
	}
	for _, b := range bodies {
		if s.hold.on && b.ID == s.hold.id {
			s.cam.approach(b, wheel)
			return b.ID, mvec(s.cam.Position()).Dist(b.Pos) <= planetExitZoom*b.Radius
		}
	}
	return 0, false
}

// approach moves the free camera wheel notches closer to b, which comes toward
// the middle of the view on the way.
func (c *OrbitCamera) approach(b zoomBody, wheel float64) {
	if depth := b.Pos.Sub(mvec(c.Position())).Dot(mvec(c.Dir).Neg()); depth > 0.1*b.Pos.Dist(mvec(c.Position())) {
		// Turn about the point beside b from here on, instead of the body left
		// behind: the same view, and coming closer to that point is coming closer to b.
		eye := c.Position()
		c.Dist = depth
		c.Target = rl.Vector3Subtract(eye, rl.Vector3Scale(c.Dir, float32(depth)))
	}
	c.Target = rl.Vector3Lerp(c.Target, vec(b.Pos), float32(1-math.Pow(0.7, wheel)))
	c.Dist = math.Max(c.Dist*math.Exp(-zoomNotch*wheel), math.Min(c.Dist, planetTooClose*b.Radius))
}

// orbitIfClose keeps a free camera that is moved right up to a body from going
// into it: from there on it orbits that body.
func (a *App) orbitIfClose(alpha float64) {
	if id, ok := bodyWithin(mvec(a.sys.cam.Position()), a.zoomBodies(alpha), planetTooClose); ok {
		a.focusFromSystem(id, alpha)
	}
}

// focusFromSystem leaves system view and orbits body id, starting from the
// free camera's position and orientation so the hand-over does not jump.
func (a *App) focusFromSystem(id protocol.BodyID, alpha float64) {
	sc := a.sys.cam
	a.setFocus(id)
	a.setSystemView(false)
	pb := vec(a.bodyPos(id, alpha))
	m := bodyFrame{}.to(a.home)
	off := rl.Vector3Subtract(vec(m.apply(mvec(sc.Position()))), pb)
	a.sys.over = true
	a.cam.Target = pb
	a.cam.Dir, a.cam.Up = vec(m.applyDir(mvec(sc.Dir))), vec(m.applyDir(mvec(sc.Up)))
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
		in.rightHold, in.line, in.build = rightHold{}, formationDrag{}, buildDrag{}
		return
	}
	mouse := mousePt()
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		overUI := in.onButton(mouse) && !a.mini.over
		slack := formationDragPx
		if a.mini.over {
			slack = math.Inf(1) // an order given on the map: no line, no turning
		} else if a.sys.on {
			slack = rightDragPx
		}
		in.rightHold.press(mouse, overUI, slack)
	}
	if rl.IsMouseButtonDown(rl.MouseButtonRight) && in.rightHold.moved(mouse) && rightGesture(a.sys.on, true) == rightRotate {
		d := rl.GetMouseDelta()
		a.sys.cam.Orbit(float64(d.X)*rotDragRate, float64(d.Y)*rotDragRate)
		a.sys.hold.on = false
	}
	if rl.IsMouseButtonReleased(rl.MouseButtonRight) {
		in.rightClick = in.rightHold.release()
	}
}
