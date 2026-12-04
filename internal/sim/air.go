package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Air altitude (G4). An air unit flies Unit.Alt above max(ground, sea level),
// following the terrain. Alt moves toward the cruise altitude (the def's
// CruiseAltitude, scaled by the body's atmosphere: cruiseAltitude, AT1) by at most
// ClimbRate per second, so a unit leaving the air factory climbs smoothly
// instead of appearing at altitude, and one that is above its cruise
// altitude descends the same way.

// ClimbRate is how fast air units change altitude, world units per second
// (1.5 per tick: takeoff from the ground to a 70 cruise takes about 2.2 s).
const ClimbRate = 30.0

// climbStep is the most Alt changes in one tick.
const climbStep = float64(ClimbRate * TickDT)

// takeOff puts a freshly built air unit on the ground (its radius up, so the
// cone isn't sunk into the terrain) to climb from there.
func (w *World) takeOff(u *Unit, b *Body) {
	u.Alt = math.Min(u.Def.Radius, cruiseAltitude(u.Def, b))
	w.place(u, b, u.Pos.Norm(), u.Forward)
}

// updateAltitude moves every air unit's Alt one tick toward its cruise
// altitude and re-snaps it. Runs before movement, which also snaps moving
// units to the new altitude.
func (w *World) updateAltitude() {
	for _, u := range w.Units {
		if u.Layer != protocol.LayerAir || u.InTransit() {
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
