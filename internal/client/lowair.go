package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Low air. The closer the camera, the more it looks along the ground, and
// aircraft at their real height would hang above the top of the screen while
// they fight what is in the middle of it. So they are drawn lower as the camera
// comes in, just low enough to stay in the picture over what they attack, and
// everything that is up there with them: their shots, shots at them, their
// blasts. Only the picture changes: the sim knows nothing of it, and from
// farther away they fly at their real height.

const (
	// airInView is the highest an aircraft over the middle of the screen shows,
	// as the tangent of its angle above the line of sight: 0.17 is two fifths
	// of the way to the top.
	airInView = 0.17
	// airLeast is the least height aircraft are drawn at, over most buildings.
	airLeast = 14.0
	// airKeep is up to which height nothing is lowered: muzzles, and aircraft
	// on their way out of the factory.
	airKeep = 5.0
)

// lowAir says how aircraft over one body are drawn this frame: those that fly
// at real appear at shown.
type lowAir struct {
	body        protocol.BodyID
	real, shown float64
}

// airShown is how high aircraft that fly at real are drawn for a camera that
// is dist from the ground it looks at, tilt radians off straight down.
func airShown(real, dist, tilt float64) float64 {
	// An aircraft a above the middle of the screen is a·sin(tilt) up the
	// picture and dist − a·cos(tilt) deep in it.
	most := airInView * dist / (math.Sin(tilt) + airInView*math.Cos(tilt))
	return math.Min(real, math.Max(most, airLeast))
}

// height is where something real units above the ground is drawn.
func (l lowAir) height(h float64) float64 {
	switch {
	case l.shown >= l.real || h <= airKeep:
		return h
	case h >= l.real:
		return h - l.real + l.shown
	}
	return airKeep + (h-airKeep)*(l.shown-airKeep)/(l.real-airKeep)
}

// updateLowAir reads this frame's camera.
func (a *App) updateLowAir() {
	a.low = lowAir{}
	td, ok := a.terrainOf(a.focus)
	if !ok || a.sys.mix > 0 {
		return
	}
	cam := a.camera3D()
	center := a.bodyPos(a.focus, a.acc*float64(max(a.cfg.TickRate, 1)))
	eye := mvec(cam.Position).Sub(center)
	look := mvec(rl.Vector3Subtract(cam.Target, cam.Position)).Norm()
	dist, hit := geo.RaySphere(eye, look, mathx.Vec3{}, td.Radius)
	if !hit {
		return
	}
	tilt := eye.Add(look.Scale(dist)).Norm().AngleTo(look.Scale(-1))
	real := td.AirAltitude
	if real <= 0 { // no air
		real = defs.AirCruise
	}
	a.low = lowAir{body: a.focus, real: real, shown: airShown(real, dist, tilt)}
}

// lowered is where something in the air at local is drawn.
func (a *App) lowered(body protocol.BodyID, local mathx.Vec3) mathx.Vec3 {
	if body == 0 || body != a.low.body || a.low.shown >= a.low.real {
		return local
	}
	r := local.Len()
	g, ok := a.ground(body, local)
	if !ok || r == 0 {
		return local
	}
	return local.Scale((g + a.low.height(r-g)) / r)
}

// unitAt is where unit u is drawn: at its position, unless it flies.
func (a *App) unitAt(u *protocol.UnitState) mathx.Vec3 {
	if u.Layer != protocol.LayerAir {
		return u.Pos
	}
	return a.lowered(u.Body, u.Pos)
}

// shotInAir reports whether p comes from an aircraft or is meant for one.
func (a *App) shotInAir(p *protocol.ProjectileState) bool {
	from := a.catalog[p.From]
	if from.Layer == protocol.LayerAir {
		return true
	}
	hits := from.TargetLayers
	if p.Second {
		hits = from.SecondLayers
	}
	if p.Special || !hits.Has(protocol.LayerAir) {
		return false
	}
	if !hits.Has(protocol.LayerLand) {
		return true
	}
	if i, ok := a.viewOf(p.Target); ok {
		return a.units[i].state.Layer == protocol.LayerAir
	}
	g, ok := a.ground(p.Body, p.Pos) // its target is gone: it was up there if the shot is
	return ok && p.Pos.Len()-g > 2*airKeep
}

// shotAt is where p is drawn between two ticks' positions.
func (a *App) shotAt(p *protocol.ProjectileState) mathx.Vec3 {
	if !a.shotInAir(p) {
		return p.Pos
	}
	return a.lowered(p.Body, p.Pos)
}

// lowerShots moves this frame's shots among aircraft to where those are drawn.
// shots are the current snapshot's, in its order.
func (a *App) lowerShots(shots []projectileView) {
	if a.low.shown >= a.low.real {
		return
	}
	for i := range shots {
		if a.shotInAir(&a.curr.Projectiles[i]) {
			shots[i].local = a.lowered(shots[i].body, shots[i].local)
		}
	}
}
