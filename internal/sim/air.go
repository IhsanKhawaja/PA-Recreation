package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Air altitude (G4). An air unit flies Unit.Alt above max(ground, sea level),
// following the terrain. Alt moves toward the cruise altitude (the def's
// CruiseAltitude, scaled by the body's atmosphere: cruiseAltitude, AT1) by at most
// ClimbRate per second, so one that is above or below it gets there smoothly.
// New aircraft take off first (takeoff).

// ClimbRate is how fast air units change altitude, world units per second
// (1.5 per tick).
const ClimbRate = 30.0

// climbStep is the most Alt changes in one tick.
const climbStep = float64(ClimbRate * TickDT)

// Taking off: a fast run low over the ground, straight ahead, and then a climb
// on which the aircraft slows down, turns toward where it was sent, and picks
// up its own speed again as it levels out. Orders wait until it is up.
const (
	runTicks  = TickRate / 2 // how long the run lasts
	runFactor = 1.25         // its speed: this times the def's own ...
	runExtra  = 25.0         // ... and this much on top, world units per second
	climbSlow = 0.5          // the slowest it gets on the climb, as a share of the def's speed
	climbTurn = 2.5          // how fast it turns on the climb at most, rad/s
)

// takeoff is where a unit is in its takeoff.
type takeoff struct {
	tick int32   // ticks since it began, from 1 on; 0 = it isn't taking off
	from float64 // the Alt it began at
}

// takeOff has an air unit that stands on the ground take off, from its radius
// up so that it isn't sunk into the terrain.
func (w *World) takeOff(u *Unit, b *Body) {
	u.Alt = math.Min(u.Def.Radius, cruiseAltitude(u.Def, b))
	u.takeoff = takeoff{tick: 1, from: u.Alt}
	w.place(u, b, u.Pos.Norm(), u.Forward)
}

// climbTicks is how long the climb of an aircraft takes that has rise to go: at
// ClimbRate on average. It is an S-curve, half as fast again in the middle.
func climbTicks(rise float64) int32 {
	return int32(math.Ceil(rise / climbStep))
}

// ease goes from 0 to 1 as x does, slowly at both ends.
func ease(x float64) float64 {
	x = mathx.Clamp(x, 0, 1)
	return float64(float64(x*x) * (3 - float64(2*x)))
}

// flyOut moves u one tick along its takeoff.
func (w *World) flyOut(u *Unit) {
	b, t := w.Body(u.Body), &u.takeoff
	if b == nil || b.Terrain == nil || u.InTransit() || u.Layer != protocol.LayerAir {
		*t = takeoff{}
		return
	}
	cruise := cruiseAltitude(u.Def, b)
	up := u.Pos.Norm()
	fwd := u.Forward.ProjectOnPlane(up).Norm()
	if fwd == (mathx.Vec3{}) {
		fwd = defaultForward(up)
	}
	own := u.Def.Speed
	run := float64(runFactor*own) + float64(runExtra)
	speed := run
	if n := t.tick - runTicks; n > 0 {
		all := climbTicks(cruise - t.from)
		k := float64(n) / float64(max(all, 1))
		slow := float64(climbSlow * own)
		if k < 0.5 { // the speed of the run is spent on the climb
			speed = run + float64((slow-run)*ease(float64(2*k)))
		} else {
			speed = slow + float64((own-slow)*ease(float64(2*k)-1))
		}
		if len(u.Orders) > 0 && u.Orders[0].Body == u.Body {
			if to := u.Orders[0].Pos.ProjectOnPlane(up).Norm(); to != (mathx.Vec3{}) {
				fwd = turnToward(up, fwd, to, float64(math.Min(climbTurn, turnRate(u.Def))*TickDT))
			}
		}
		if u.Alt = t.from + float64((cruise-t.from)*ease(k)); n >= all {
			u.Alt = cruise
		}
	}
	next, nextFwd := advance(up, fwd, float64(speed*TickDT)/u.Pos.Len())
	w.place(u, b, next, nextFwd)
	if t.tick++; u.Alt == cruise {
		*t = takeoff{}
	}
}

// updateAltitude moves every air unit's Alt one tick toward its cruise
// altitude and re-snaps it. Runs before movement, which also snaps moving
// units to the new altitude.
func (w *World) updateAltitude() {
	for _, u := range w.Units {
		if u.Layer != protocol.LayerAir || u.InTransit() || u.takeoff.tick > 0 {
			continue
		}
		b := w.Body(u.Body)
		if b == nil || b.Terrain == nil {
			continue
		}
		cruise := cruiseAltitude(u.Def, b) // AT1: set by the body's atmosphere
		if u.Alt == cruise {
			continue
		}
		u.Alt = approach(u.Alt, cruise, climbStep)
		w.place(u, b, u.Pos.Norm(), u.Forward)
	}
}

// approach moves v toward target by at most step.
func approach(v, target, step float64) float64 {
	if d := target - v; math.Abs(d) <= step {
		return target
	} else if d > 0 {
		return v + step
	}
	return v - step
}

// rangePos is where u counts as being for weapon range and sight: its
// position, except that an air unit counts as the ground point under it, so
// altitude never changes who can hit whom (G4). Bombers hit what is below
// them; AA reach does not depend on CruiseAltitude. Orbital units are the
// same (Alt = OrbitAltitude): range is measured from the ground point below.
func (u *Unit) rangePos() mathx.Vec3 {
	if u.Alt == 0 {
		return u.Pos
	}
	r := u.Pos.Len()
	if r == 0 {
		return u.Pos
	}
	return u.Pos.Scale((r - u.Alt) / r)
}

// Attack passes (defs.Passes). An aircraft that would hold position to shoot at
// its target keeps flying instead: over the target, on until passOut of its
// weapon's range away, then round and back.
const (
	passOut  = 0.6     // share of the weapon range at which it turns back
	passTurn = math.Pi // how fast it turns on a pass, rad/s
)

// passing reports whether u is on an attack pass this tick. Without the energy
// for its bombs it makes none.
func (u *Unit) passing() bool {
	if !u.Def.Passes || u.combat.dry || u.combat.target == 0 || u.Built < 1 || u.InTransit() {
		return false
	}
	if len(u.Orders) == 0 {
		return true
	}
	switch u.Orders[0].Kind {
	case OrderAttack:
		return true
	case OrderAttackMove:
		return u.holds()
	}
	return false
}

// flyPass moves u one tick along its attack pass over prey, or if that is zero over where its target is.
func (w *World) flyPass(u *Unit, prey mathx.Vec3) {
	b, t := w.Body(u.Body), w.Unit(u.combat.target)
	if b == nil || b.Terrain == nil || t == nil {
		return
	}
	if prey == (mathx.Vec3{}) {
		prey = t.Pos
	}
	up := u.Pos.Norm()
	fwd := u.Forward.ProjectOnPlane(up).Norm()
	if fwd == (mathx.Vec3{}) {
		fwd = defaultForward(up)
	}
	to := prey.Sub(u.Pos).ProjectOnPlane(up)
	if d := to.Len(); d > 1e-6 && (fwd.Dot(to) > 0 || d > float64(passOut*u.Def.Weapon.Range)) {
		fwd = turnToward(up, fwd, to.Scale(1/d), float64(passTurn*TickDT))
	}
	next, nextFwd := advance(up, fwd, float64(u.Def.Speed*TickDT)/u.Pos.Len())
	w.place(u, b, next, nextFwd)
}
