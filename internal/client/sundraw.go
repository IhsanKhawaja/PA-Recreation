package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Drawing the sun and the scene lighting (S1). The math is in sun.go.

const (
	sunSkyFraction = 0.8 // a sun beyond the far plane is drawn at this fraction of it (sunPlacement)
	ringSegments   = 160
	systemViewFar  = 4.0 // far clip plane in system view, in home orbit radii
	systemViewNear = 2.0 // near clip plane in system view (world units)
)

var (
	sunCore      = rl.NewColor(255, 236, 190, 255)
	sunGlowColor = rl.NewColor(255, 170, 80, 16) // per shell; additive, so stacked shells fade out smoothly
	ringColor    = rl.NewColor(120, 150, 210, 110)
)

// sunGlowShells and sunGlowMax: that many additive shells, evenly spaced from
// the core out to sunGlowMax sun radii.
const (
	sunGlowShells = 10
	sunGlowMax    = 2.6
)

// beginScene sets this frame's sun and shadow casters on the lit shaders.
// Call it at the start of the world pass; endScene restores the studio
// light for the 3D previews drawn later in the frame.
func (a *App) beginScene(alpha float64) {
	pos := func(id protocol.BodyID) mathx.Vec3 { return a.bodyPos(id, alpha) }
	sun := sunPosition(a.curr)
	a.light.setScene(sun, sunRadius(a.curr), sceneOccluders(a.curr, a.focus, sun, pos), a.openingLight(), pos(a.focus))
}

func (a *App) endScene() { a.light.useStudio() }

// drawSun draws the sun as an unlit sphere with additive glow shells. It is
// drawn first and writes no depth, so everything else covers it; a sun past
// the far plane is pulled in along the view ray at its apparent size.
func (a *App) drawSun(cam rl.Camera3D) {
	far := rl.GetCullDistanceFar()
	pos, r := sunPlacement(mvec(cam.Position), sunPosition(a.curr), sunRadius(a.curr), sunSkyFraction*far)
	if a.lookOn() {
		high := a.look.q == QualityHigh
		a.look.sun.draw(cam, pos, r, a.look.clock, high) // looksun.go
		if high {
			rl.BeginShaderMode(a.look.overlay) // as App.draw had it
		}
		return
	}
	rl.DisableDepthMask()
	rl.DrawSphereEx(vec(pos), float32(r), 32, 32, sunCore)
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := 1; i <= sunGlowShells; i++ {
		k := 1 + (sunGlowMax-1)*float64(i)/sunGlowShells
		rl.DrawSphereEx(vec(pos), float32(r*k), 24, 24, sunGlowColor)
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

// drawOrbitRings traces each moving body's orbit (system view only), around
// the sun or around the body it circles.
func (a *App) drawOrbitRings(alpha float64) {
	sun := sunPosition(a.curr)
	for _, b := range a.curr.Bodies {
		if a.onBelt(&b) || b.Moving() || b.Gone(a.curr.Tick) { // the belt shows it, or there is nothing to show
			continue
		}
		center, vel := sun, b.Vel
		if p, ok := findBody(a.curr, b.Parent); ok {
			center, vel = a.bodyPos(p.ID, alpha), b.Vel.Sub(p.Vel)
		}
		pts := orbitRing(center, a.bodyPos(b.ID, alpha).Sub(center), vel, ringSegments)
		for j := 1; j < len(pts); j++ {
			rl.DrawLine3D(vec(pts[j-1]), vec(pts[j]), ringColor)
		}
	}
}

// homeOrbitRadius is the size of the system: how far from the sun the farthest
// body is that circles it, usually the home planet (0 if none does).
func (a *App) homeOrbitRadius() float64 {
	far := 0.0
	for _, b := range a.curr.Bodies {
		if b.Parent == 0 {
			far = max(far, b.Pos.Sub(sunPosition(a.curr)).Len())
		}
	}
	return far
}

// setupSystemView (-demo-system) starts in the free system camera (CAM1).
func (a *App) setupSystemView() {
	if a.homeOrbitRadius() == 0 {
		return
	}
	a.setSystemView(true)
	a.sys.mix = 1
	a.sys.cam = systemOrbitCam(a.homeOrbitRadius()) // the sun in the middle, not the planet
	a.sys.cam.Target = vec(sunPosition(a.curr))
	a.setClipPlanes()
	if a.cfg.CamYaw != 0 || a.cfg.CamPitch != 0 {
		a.sys.cam.SetYawPitch(a.cfg.CamYaw, a.cfg.CamPitch)
	}
	if a.cfg.CamDist != 0 {
		a.sys.cam.Dist = mathx.Clamp(a.cfg.CamDist*a.homeOrbitRadius(), a.sys.cam.MinDist, a.sys.cam.MaxDist)
	}
}
