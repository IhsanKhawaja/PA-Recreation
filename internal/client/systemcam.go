package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// System camera (CAM1). Zooming out past planetEnterZoom body radii detaches
// the camera from the focused body into a free camera around the sun, with
// orbit rings and no unit commands. Zooming back in past sysExitZoom home
// orbit radii re-attaches it to the last focused body.
const (
	planetMaxZoom   = 8.0  // planet camera max distance, in body radii
	planetEnterZoom = 7.0  // planet distance (radii) that enters system view
	planetExitZoom  = 5.25 // planet distance (radii) restored when leaving: below the enter threshold
	sysStartZoom    = 1.6  // system camera distance (home orbit radii) when entering
	sysExitZoom     = 1.0  // system distance at or below which we leave
	sysMinZoom      = 0.9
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

// nextSystemMode applies the zoom thresholds (with hysteresis: entering and
// leaving use different distances, and each transition resets the distance
// to the safe side of the other threshold).
func nextSystemMode(on bool, planetDist, radius, sysDist, homeR float64) bool {
	if homeR <= 0 || radius <= 0 {
		return false
	}
	if !on {
		return planetDist >= planetEnterZoom*radius
	}
	return sysDist > sysExitZoom*homeR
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
	return out
}

// rightRoute says what a right-button press does.
type rightRoute int

const (
	routeOrder rightRoute = iota // selection (or a mode that uses right-click): orders
	routeTilt                    // nothing selected: the drag tilts the camera
	routeNone                    // system view: commands disabled
)

// routeRightPress picks the meaning of a right press.
func routeRightPress(selected int, placing, overUI, systemView bool) rightRoute {
	switch {
	case systemView:
		return routeNone
	case selected > 0 || placing || overUI:
		return routeOrder
	}
	return routeTilt
}

// camera3D is the camera for this frame, blended between the planet and
// the system camera. Everything that projects or picks must use it.
func (a *App) camera3D() rl.Camera3D {
	c := a.cam.Camera3D()
	if a.sys.mix > 0 {
		c = blendCamera(c, a.sys.cam.Camera3D(), a.sys.mix)
	}
	return c
}

// updateSystemCam runs the camera for one frame: the planet camera follows
// the focused body, the system camera stays on the sun (it never follows a
// planet), and the zoom thresholds switch between them.
func (a *App) updateSystemCam(frame, alpha float64, ctl camControls) {
	homeR := a.homeOrbitRadius()
	radius := a.bodyRadius(a.focus)
	a.cam.Target = vec(a.bodyPos(a.focus, alpha))
	if a.sys.on {
		a.sys.cam.Target = vec(sunPosition(a.curr))
		a.sys.cam.Update(frame, homeR, ctl)
	} else {
		a.cam.Update(frame, radius, ctl)
	}
	if on := nextSystemMode(a.sys.on, a.cam.Dist, radius, a.sys.cam.Dist, homeR); on != a.sys.on {
		a.setSystemView(on)
	}
	a.iconMode = nextIconMode(a.iconMode, a.cam.Dist, radius) // I1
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
		a.input.dragging, a.input.tilting, a.input.attackMode, a.input.placing = false, false, false, ""
	} else {
		a.cam.Dist = planetExitZoom * a.bodyRadius(a.focus)
	}
}

// systemOrbitCam is the free camera, framing the whole home orbit.
func systemOrbitCam(homeR float64) OrbitCamera {
	return OrbitCamera{Yaw: 0.6, Pitch: 0.75, Dist: sysStartZoom * homeR,
		MinDist: sysMinZoom * homeR, MaxDist: sysMaxZoom * homeR}
}

// tiltInput (CAM2): a right-press with nothing selected starts a tilt drag;
// moving the mouse while it is held changes the camera's tilt. With a
// selection the press gives orders instead (handleInput).
func (a *App) tiltInput(paused bool) {
	in := &a.input
	if paused || a.sys.on {
		in.tilting = false
		return
	}
	mouse := mousePt()
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		overUI := hitRow(in.buildRows, mouse) >= 0 || hitRow(in.factoryRows, mouse) >= 0 ||
			hitRow(in.tabRows, mouse) >= 0 || hitRow(in.selRows, mouse) >= 0
		in.tilting = routeRightPress(len(in.sel), in.placing != "", overUI, false) == routeTilt
	}
	if !rl.IsMouseButtonDown(rl.MouseButtonRight) {
		in.tilting = false
	}
	if in.tilting {
		a.cam.Tilt = clampTilt(a.cam.Tilt + float64(rl.GetMouseDelta().Y)*tiltDragRate)
	}
}
