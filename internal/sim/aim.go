package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Where guns point. A shot leaves its gun along its own path: ahead of a target
// that moves, up for a shell that is lobbed, and level with the ground there
// for one that follows the planet's curve. launch works that direction out,
// and combatState.aim is where the gun points: a unit without a turret turns its
// whole body to shoot (face), and its gun follows at once; a turret takes its
// time (TurretRate) and only fires once it is there. The client draws the guns
// along it (UnitState.Aim).
const (
	// TurretRate is how fast a turret turns, and its guns rise, in rad/s; one
	// that can shoot at aircraft is twice as fast.
	TurretRate = 3.0
	// aimedCos is the cosine of how far off its shot's direction a turret may
	// point when it fires (5 degrees).
	aimedCos = 0.9961946980917455
	// aimKept is for how many ticks a turret stays as it is when it has nothing
	// to shoot at any more, before it goes back to rest.
	aimKept = TickRate
)

// launch is the direction (planet-local, unit length) in which a shot of u's
// weapon wp leaves it when fired now at unit t, or at the point at when t is nil.
func (w *World) launch(u *Unit, wp *defs.Weapon, t *Unit, at mathx.Vec3) mathx.Vec3 {
	from := muzzlePos(u, wp, at)
	if wp.ProjectileSpeed <= 0 {
		return at.Sub(from).Norm() // hitscan: a straight line
	}
	if t != nil {
		at = leadPoint(from, t, wp.ProjectileSpeed)
	}
	if wp.Torpedo { // along the water
		at = at.Norm().Scale(from.Len())
	}
	return pathStart(from, at, wp.Arc)
}

// pathStart is the direction in which a shot sets off on its way from one point
// to another (Projectile.plan, and climb for one with an arc).
func pathStart(from, to mathx.Vec3, arc float64) mathx.Vec3 {
	up := from.Norm()
	r0, r1 := from.Len(), to.Len()
	flat := to.ProjectOnPlane(up)
	rise := r1 - r0 + float64(float64(4*arc)*to.Sub(from).Len())
	d := flat.Len()
	if d < 1e-6 {
		return up.Scale(math.Copysign(1, rise))
	}
	ground := float64(mathx.Atan2(d, to.Dot(up)) * float64(0.5*(r0+r1)))
	return flat.Scale(ground / d).Add(up.Scale(rise)).Norm()
}

// slews reports whether d's main weapon sits on a turret that takes time to turn.
// The others that fire all round have none: what goes off under its own unit,
// missiles out of upright tubes, drones, and guns that look straight down.
func slews(d *defs.Def) bool {
	wp := &d.Weapon
	return d.Turreted && !wp.Stomp && (wp.Muzzle.Forward > 0 || wp.Torpedo && d.Kind == protocol.DefStructure)
}

// track turns u's gun toward where a shot at t has to go and reports whether it
// points there.
func (w *World) track(u, t *Unit) bool {
	c := &u.combat
	c.unaimed = 0
	want := w.launch(u, &u.Def.Weapon, t, hitCenter(t))
	if !slews(u.Def) {
		c.aim = want
		return true
	}
	step := float64(TurretRate * TickDT)
	if u.Def.Weapon.TargetLayers.Has(protocol.LayerAir) {
		step = float64(2 * step)
	}
	up := u.Pos.Norm()
	flat := want.ProjectOnPlane(up)
	level := flat.Len()
	head := flat.Norm()
	from, tilt := c.aim.ProjectOnPlane(up).Norm(), 0.0
	if c.aim != (mathx.Vec3{}) {
		tilt = mathx.Asin(mathx.Clamp(c.aim.Dot(up), -1, 1))
	}
	if from == (mathx.Vec3{}) { // it was at rest
		from = u.bodyFacing(up)
	}
	if u.Def.Weapon.Muzzle.Aft && level > 0 { // the guns that look that way take over
		if body := u.bodyFacing(up); (from.Dot(body) < 0) != (head.Dot(body) < 0) {
			from, tilt = body, 0
			if head.Dot(body) < 0 {
				from = body.Neg()
			}
		}
	}
	if level > 1e-3 {
		from = turnToward(up, from, head, step)
	}
	tilt = approach(tilt, mathx.Atan2(want.Dot(up), level), step)
	c.aim = from.Scale(mathx.Cos(tilt)).Add(up.Scale(mathx.Sin(tilt)))
	return c.aim.Dot(want) >= aimedCos
}

// restAim lets go of u's aim once it has had no target for a while.
func (u *Unit) restAim() {
	c := &u.combat
	if c.aim == (mathx.Vec3{}) {
		return
	}
	if c.unaimed++; c.unaimed > aimKept {
		c.aim, c.unaimed = mathx.Vec3{}, 0
	}
}
