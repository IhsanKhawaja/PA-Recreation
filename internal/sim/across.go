package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Missiles for other planets: the silo's IPBM (defs.Def.Interplanetary), which
// can't be sent to a spot on the planet it stands on. It flies in three legs:
//
//   - legRise: straight up from the silo to its orbit or higher, as a shot on its body;
//   - legSpace: Body 0 and system coordinates, toward a point high above its spot,
//     the way units in transit fly (transfer.go): it aims anew every tick,
//     because bodies move, and goes around the ones in its way;
//   - legFall: straight down on the spot, as a shot on that body, where it goes
//     off like any other nuke.
//
// Batteries stop it on the first and the last leg, where it is over their planet
// (updateIntercepts). Everybody sees it all the way.
const (
	legRise uint8 = iota + 1
	legSpace
	legFall
)

// acrossSpeed is how fast it flies between planets, units per second: as fast as
// landers and transports.
const acrossSpeed = 150

// acrossDrop is the least height it rises to and comes down from: two seconds,
// for the batteries there. Orbits around small moons are far lower than that.
const acrossDrop = 150

// overhead is how far from b's middle an IPBM leaves b for space, or space for b.
func overhead(b *Body) float64 { return math.Max(OrbitRadius(b), b.Radius+acrossDrop) }

// launchAcross fires u's IPBM at the enemy or the spot c names on another body.
func (w *World) launchAcross(u *Unit, c protocol.Command) {
	to, at := c.Body, c.Pos
	if c.Target != 0 {
		t := w.Unit(c.Target)
		if t == nil || !u.foe(t) || !w.unitVisibleTo(u.Owner, t) {
			return
		}
		to, at = t.Body, t.Pos
	}
	from, b := w.Body(u.Body), w.Body(to)
	wp := &u.Def.Special
	if from == nil || b == nil || b.Terrain == nil || b.ram != nil || to == u.Body || at.LenSq() < 1 || !w.pay(u.Owner, wp) {
		return
	}
	at = w.groundAt(to, at)
	muzzle := muzzlePos(u, wp, u.Pos)
	w.nextProjID++
	p := Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Body: u.Body,
		Pos: muzzle, Aim: muzzle.Norm().Scale(overhead(from)), Speed: wp.ProjectileSpeed, Damage: wp.Damage,
		Cell: u.Cell, From: u.Def, Special: true,
		To: to, Left: u.Body, Leg: legRise, Dest: at, Drift: w.rootBody(from).Vel,
	}
	p.plan(0)
	w.Projectiles = append(w.Projectiles, p)
	u.spend()
}

// fly moves p through space for one tick, out of the sky it has risen into and
// into the sky over its spot.
func (w *World) fly(p *Projectile) {
	if p.Leg == legRise {
		p.Leg, p.Pos, p.Body = legSpace, w.Body(p.Body).Pos.Add(p.Aim), 0
	}
	to := w.Body(p.To)
	p.Pos = p.Pos.Add(p.Drift.Scale(TickDT))
	up := p.Dest.Norm()
	off := to.Pos.Add(up.Scale(overhead(to))).Sub(p.Pos)
	step := float64(cruise(acrossSpeed, off.Len()) * TickDT)
	if off.Len() > step {
		spheres := w.spheres(nil, w.placeBodies(nil, w.tick+1, true))
		p.Pos = flight.Outside(p.Pos.Add(flight.Around(p.Pos, off.Norm(), spheres).Scale(step)), spheres)
		return
	}
	p.Leg, p.Body, p.Age, p.Cell = legFall, to.ID, 0, to.Terrain.CellAt(up)
	p.Pos, p.Aim = up.Scale(overhead(to)), p.Dest
	p.plan(0)
}
