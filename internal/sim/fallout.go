package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Fallout: some explosions leave the ground radiating (Def.Fallout, the Drone Burner's). It is
// a column over a circle, from the ground up through the sky, and whoever is in it is hurt twice
// a second, friends too: "no, death blasts should damage friendly units". Nothing falls off toward
// the edge, so the line that is drawn is the line that counts. It opens with the explosion's
// wave (shockwave.go), which has hurt everybody there by then, and lasts Def.Fallout.Seconds from
// the moment it is fully open. What is in orbit is out of it.
//
// The bomb that leaves it goes off on orders (Def.Trigger, protocol.CmdDetonate).

// falloutEvery is the ticks between two hits: half a second.
const falloutEvery = 10

// fallout is one circle that radiates.
type fallout struct {
	id      protocol.WaveID // its wave's
	from    *defs.Def
	body    protocol.BodyID
	at      mathx.Vec3 // planet-local
	owner   protocol.PlayerID
	shooter protocol.EntityID
	age     int32 // ticks since the explosion
	opens   int32
	ends    int32
}

func (f *fallout) hashInto(u64 func(uint64), vec func(mathx.Vec3)) {
	u64(uint64(f.id)<<32 | uint64(f.owner)<<16 | uint64(f.body))
	u64(uint64(f.shooter)<<32 | uint64(f.age))
	vec(f.at)
}

// radiate leaves what u's explosion leaves, right after it started its wave.
func (w *World) radiate(u *Unit) {
	d := &u.Def.Fallout
	b := w.Body(u.Body)
	if d.Damage <= 0 || b == nil || b.Terrain == nil || u.Layer == protocol.LayerOrbital {
		return
	}
	opens := int32(math.Ceil(d.Radius / float64(waveSpeed*TickDT)))
	w.fallouts = append(w.fallouts, fallout{id: w.nextWaveID, from: u.Def, body: u.Body, at: u.Pos, owner: u.Owner, shooter: u.ID,
		opens: opens, ends: opens + int32(math.Round(float64(d.Seconds*TickRate)))})
}

// updateFallouts hurts whoever is on radiating ground. The combat grid has to be up to date.
func (w *World) updateFallouts() {
	w.fallouts = slices.DeleteFunc(w.fallouts, func(f fallout) bool { return f.age >= f.ends })
	for i := range w.fallouts {
		f := &w.fallouts[i]
		f.age++
		if f.age <= f.opens || (f.age-f.opens)%falloutEvery != 0 {
			continue
		}
		d := &f.from.Fallout
		dmg := float64(d.Damage * falloutEvery * TickDT)
		// Up in the air the circle is as wide as on the ground, seen from the middle of the body.
		w.around(f.body, f.at, float64(d.Radius*1.25), groundWave, 0, func(t *Unit) {
			if f.covers(t) {
				w.hit(t, dmg, f.owner, 0) // no shooter: there is nobody left to go after
			}
		})
	}
}

// covers reports whether t is in the column: its hit sphere touches it, over the ground.
func (f *fallout) covers(t *Unit) bool {
	r := f.at.Len()
	arc := float64(r * mathx.Atan2(f.at.Cross(t.Pos).Len(), f.at.Dot(t.Pos)))
	return arc <= f.from.Fallout.Radius+t.Def.Radius
}

// falloutStates is what everybody sees of them.
func (w *World) falloutStates() []protocol.FalloutState {
	var out []protocol.FalloutState
	for i := range w.fallouts {
		f := &w.fallouts[i]
		out = append(out, protocol.FalloutState{ID: f.id, From: f.from.ID, Owner: f.owner, Body: f.body, Pos: f.at, Radius: f.from.Fallout.Radius,
			Damage: f.from.Fallout.Damage, Age: int(f.age), Opens: int(f.opens), Ends: int(f.ends)})
	}
	return out
}

// detonate sets u off at the end of this Step (updateBlasts), if it can be.
func (u *Unit) detonate() {
	if !u.Def.Trigger || u.Built < 1 || u.Body == 0 || u.taken || u.Health <= 0 {
		return
	}
	u.combat.killedBy = 0
	u.Health = -u.Def.MaxHealth // in too many pieces for a wreck
}

// worthIt reports whether u, a bomb on an attack-move, should go off here: a commander is among the enemies
// its side can see around it, or what they cost comes to more than u itself and everything it would take
// from its own side. It never takes its own commander along by itself.
func (w *World) worthIt(u *Unit) bool {
	if (w.tick+uint64(u.ID))%ScanInterval != 0 || len(u.Orders) == 0 || u.Orders[0].Kind != OrderAttackMove {
		return false
	}
	worth, prize, mine := -u.Def.Cost.Metal, false, false
	reach := float64(0.8 * u.Def.Blast.Radius) // where nearly all of its damage gets to
	w.around(u.Body, u.Pos, reach, groundWave, 0, func(t *Unit) {
		if t == u || t.Owner == 0 || waveDist(hitCenter(u), t) > reach {
			return
		}
		switch friend, boss := w.allied(t.Owner, u.Owner), t.Def.ID == defs.Commander; {
		case friend:
			worth -= t.Def.Cost.Metal
			mine = mine || boss
		case !t.Def.Wall && w.unitVisibleTo(u.Owner, t):
			worth += float64(t.Def.Cost.Metal * t.Built)
			prize = prize || boss
		}
	})
	return !mine && (worth >= 0 || prize)
}
