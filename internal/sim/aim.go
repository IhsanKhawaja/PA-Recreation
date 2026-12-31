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
// and combatState.aim is where the gun points: it takes its time to get there
// (gunRate), and the weapon only fires once it is there. A unit without a
// turret turns its whole body as well (face). The client draws the guns along
// the aim (UnitState.Aim).
const (
	// TurretRate is how fast a turret turns, and its guns rise, in rad/s.
	TurretRate = 3.0
	// ArmRate is the same for one that can shoot at aircraft, and for guns that
	// are no turret but arms and shoulders, or tilt in the nose of an aircraft.
	ArmRate = 2.5 * TurretRate
	// aimedCos is the cosine of how far off its shot's direction a gun may point
	// when it fires (4 degrees).
	aimedCos = 0.9975640502598242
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
		if chases(wp, t) { // homing.go: straight there
			return at.Sub(from).Norm()
		}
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

// gunRate is how fast d's main gun turns, in rad/s, and 0 where there is none to
// turn: what goes off under its own unit, missiles out of upright tubes,
// drones, bombs, and guns that look straight down.
func gunRate(d *defs.Def) float64 {
	wp := &d.Weapon
	switch {
	case wp.Stomp || wp.Muzzle.Forward <= 0 && !(wp.Torpedo && d.Kind == protocol.DefStructure):
		return 0
	case d.Turreted && !wp.TargetLayers.Has(protocol.LayerAir):
		return TurretRate
	}
	return ArmRate
}

// track turns u's gun toward where a shot at t has to go and reports whether it
// already pointed there.
func (w *World) track(u, t *Unit) bool {
	c := &u.combat
	c.unaimed = 0
	want := w.launch(u, &u.Def.Weapon, t, hitCenter(t))
	step := float64(gunRate(u.Def) * TickDT)
	if step <= 0 {
		c.aim = want
		return true
	}
	there := c.aim.Dot(want) >= aimedCos
	up := u.Pos.Norm()
	flat := want.ProjectOnPlane(up)
	level := flat.Len()
	head := flat.Norm()
	rest := u.Def.Weapon.Muzzle.Raised
	from, tilt := c.aim.ProjectOnPlane(up).Norm(), rest
	if c.aim != (mathx.Vec3{}) {
		tilt = mathx.Asin(mathx.Clamp(c.aim.Dot(up), -1, 1))
	}
	if from == (mathx.Vec3{}) { // it was at rest
		from = u.bodyFacing(up)
	}
	if u.Def.Weapon.Muzzle.Aft && level > 0 { // the guns that look that way take over
		if body := u.bodyFacing(up); (from.Dot(body) < 0) != (head.Dot(body) < 0) {
			from, tilt = body, rest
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
	return there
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
