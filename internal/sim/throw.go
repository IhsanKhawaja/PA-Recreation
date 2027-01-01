package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Units that arrive as shots, as in Planetary Annihilation.
//
// The unit cannon (Def.Holds) is a factory that keeps what it makes and throws
// it to its rally point, which may be on another planet or moon: the last one
// made waits in it until there is a rally point, the barrel points that way and
// it has reloaded. Without one it stops making more once it is full.
//
// The Lob (Weapon.Throws) is a turret whose shells are units.
//
// Either way the unit is no unit in flight: a projectile with a Cargo, which
// hits nothing and which nobody can stop, and a new unit where it lands.

const (
	// throwEvery is how many ticks the cannon needs between two units (PA: 0.33 s).
	throwEvery = 7
	// throwSpread is how far from the rally point they land.
	throwSpread = 22.0
	// throwArc is how high one climbs, as a share of the way it goes.
	throwArc = 0.35
	// landWithin is how far from where a unit would have come down in the sea or
	// on a cliff it still finds ground to stand on.
	landWithin = 40.0
	// barrelTurn and barrelTilt are how fast the cannon's barrel comes round and
	// up, radians per tick (PA: 30 and 15 degrees a second).
	barrelTurn = 30 * math.Pi / 180 / TickRate
	barrelTilt = 15 * math.Pi / 180 / TickRate
	// barrelRest is how far up it points before it is first used, and barrelUp
	// for a throw to another body, and barrelLow the least.
	barrelRest = defs.CannonRaised
	barrelLow  = 30 * math.Pi / 180
	barrelUp   = 86 * math.Pi / 180
)

// barrel is where a unit cannon points.
type barrel struct {
	dir mathx.Vec3 // along the ground, unit length; zero = as it was built
	up  float64    // radians above that
}

// muzzle is the way the barrel of u points, unit length, and where its muzzle is.
func (u *Unit) muzzle() (dir, at mathx.Vec3) {
	up := u.Pos.Norm()
	b := u.barrel
	if b.dir == (mathx.Vec3{}) {
		b = barrel{u.bodyFacing(up), barrelRest}
	}
	dir = b.dir.Scale(mathx.Cos(b.up)).Add(up.Scale(mathx.Sin(b.up)))
	return dir, u.Pos.Add(up.Scale(defs.CannonPivot)).Add(dir.Scale(defs.CannonBarrel))
}

// lay turns the barrel of u one tick toward where its throws leave for its rally
// point, and reports whether it is there.
func (w *World) lay(u *Unit) bool {
	up := u.Pos.Norm()
	if u.barrel.dir == (mathx.Vec3{}) {
		u.barrel = barrel{u.bodyFacing(up), barrelRest}
	}
	want := barrel{u.barrel.dir, barrelUp}
	if u.rallyBody == u.Body {
		if to := u.Rally.Sub(u.Pos).ProjectOnPlane(up).Norm(); to != (mathx.Vec3{}) {
			want.dir = to
		}
		// The slope at which the throw begins: up its arc (Projectile.climb), less
		// what the muzzle is higher than the ground it comes down on.
		const high, ahead = defs.CannonPivot + 0.8*defs.CannonBarrel, 0.6 * defs.CannonBarrel
		rise := float64(4*throwArc*u.Rally.Sub(u.Pos).Len()) - high
		over := float64(u.Pos.AngleTo(u.Rally)*u.Pos.Len()) - ahead
		want.up = mathx.Clamp(mathx.Atan2(rise, math.Max(over, 1)), barrelLow, barrelUp)
	}
	u.barrel.dir = turnToward(up, u.barrel.dir, want.dir, barrelTurn)
	u.barrel.up = approach(u.barrel.up, want.up, barrelTilt)
	return u.barrel == want
}

// orderThrow handles CmdSetRally for unit cannon u.
func (w *World) orderThrow(u *Unit, c protocol.Command) {
	b := w.Body(c.Body)
	if c.Pos == (mathx.Vec3{}) {
		u.Rally, u.rallyBody = mathx.Vec3{}, 0
		return
	}
	if b == nil || b.Terrain == nil || b.Terrain.WaterAt(c.Pos.Norm()) {
		return
	}
	u.Rally, u.RallyRadius, u.rallyBody = c.Pos.Norm().Scale(b.Radius), 0, c.Body
}

// updateThrows has every cannon with something aboard and somewhere to send it
// throw one.
func (w *World) updateThrows() {
	for _, u := range w.Units {
		if u.Def.Holds == 0 {
			continue
		}
		if u.reload > 0 {
			u.reload--
		}
		if u.off || u.Built < 1 || u.Health <= 0 || u.Rally == (mathx.Vec3{}) || w.Body(u.rallyBody) == nil {
			continue
		}
		if u.rallyBody != u.Body && w.Body(u.rallyBody).ram != nil { // ram.go
			continue
		}
		if !w.lay(u) || len(u.stock) == 0 || u.reload > 0 {
			continue
		}
		w.throw(u, u.stock[0])
		u.stock, u.reload = u.stock[1:], throwEvery
	}
}

// throw sends a unit of def cargo from cannon u to its rally point.
func (w *World) throw(u *Unit, cargo protocol.DefID) {
	up := u.Pos.Norm()
	w.nextProjID++
	from := w.Body(u.Body)
	_, mouth := u.muzzle()
	at := w.groundAt(u.rallyBody, scatter(u.Rally, throwSpread, w.nextProjID))
	p := Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Body: u.Body, Cargo: cargo,
		Pos: mouth, Aim: at, Speed: throwSpeed, Cell: u.Cell, From: u.Def,
	}
	if u.rallyBody != u.Body {
		p.To, p.Leg, p.Dest, p.Drift = u.rallyBody, legRise, at, w.rootBody(from).Vel
		p.Aim = up.Scale(overhead(from))
	}
	p.plan(0)
	if p.To == 0 {
		p.Arc = float64(throwArc * at.Sub(p.Pos).Len())
	}
	w.Projectiles = append(w.Projectiles, p)
}

// throwSpeed is how fast the cannon's units fly over their own planet (PA's).
const throwSpeed = 250

// thrown is a unit that has come down this tick.
type thrown struct {
	def   protocol.DefID
	owner protocol.PlayerID
	body  protocol.BodyID
	dir   mathx.Vec3
	at    *Unit // a drone's target; it takes off from dir
}

// landThrown makes units of what has come down this tick, on the ground nearest
// to where it did. In the open sea it is lost.
func (w *World) landThrown() {
	for _, t := range w.thrown {
		b, d := w.Body(t.body), defs.Get(t.def)
		if b == nil || b.Terrain == nil || d == nil {
			continue
		}
		dir := t.dir
		if t.at != nil {
			if u := w.SpawnUnit(d, t.owner, t.body, dir); u != nil {
				w.takeOff(u, b)
				if to := t.at.Pos.Sub(u.Pos).ProjectOnPlane(dir).Norm(); to != (mathx.Vec3{}) {
					u.Forward = to
				}
				if t.at.Health > 0 {
					u.Orders = append(u.Orders, Order{Kind: OrderAttack, Target: t.at.ID})
				}
				u.Orders = append(u.Orders, Order{Kind: OrderAttackMove, Body: t.body, Pos: t.at.rangePos(), Group: 1})
			}
			continue
		}
		if !setDownAt(b, dir) {
			best := mathx.Cos(landWithin / b.Radius)
			at := dir
			dir = mathx.Vec3{}
			for i, c := range b.Terrain.Cells {
				if near := c.Dot(at); near > best && (b.Nav == nil && !b.Terrain.Water[i] || b.Nav != nil && b.Nav.Passable(protocol.LayerLand, int32(i))) {
					best, dir = near, c
				}
			}
			if dir == (mathx.Vec3{}) {
				continue
			}
		}
		w.SpawnUnit(d, t.owner, t.body, dir)
	}
	w.thrown = w.thrown[:0]
}

// updateLifetimes ends the drones whose time is up, without a wreck.
func (w *World) updateLifetimes() {
	for _, u := range w.Units {
		if u.Def.Lifetime <= 0 || u.Health <= 0 {
			continue
		}
		if u.age++; float64(u.age) >= float64(u.Def.Lifetime*TickRate) {
			u.Health = -u.Def.MaxHealth
		}
	}
}

// Mines (Def.Hidden), as in Planetary Annihilation: nobody else sees one, on
// radar neither, except close to a unit that looks for them (Def.MineVision).
// Units walk over them and shots pass them.

// Submarines (Def.Sub) hide the same way from everybody without sonar
// (Def.SonarRadius), but torpedoes hit them unseen.

// sweeper is a unit that finds mines, or submarines.
type sweeper struct {
	owner protocol.PlayerID
	sonar bool
	radarEye
}

// sweepView is the units that find mines as of a tick (plus one, so that 0 is never).
type sweepView struct {
	tick uint64
	list []sweeper
}

// findsMine reports whether viewer knows of t, a mine or a submarine.
func (w *World) findsMine(viewer protocol.PlayerID, t *Unit) bool {
	v := &w.sweepers
	if v.tick != w.tick+1 {
		v.tick, v.list = w.tick+1, v.list[:0]
		for _, u := range w.Units {
			b := w.Body(u.Body)
			if u.Built < 1 || u.Health <= 0 || b == nil || b.Radius <= 0 {
				continue
			}
			for i, r := range [2]float64{u.Def.MineVision, u.Def.SonarRadius()} {
				if r > 0 {
					k := r / b.Radius
					v.list = append(v.list, sweeper{u.Owner, i == 1, radarEye{u.Body, u.Pos.Norm(), 1 - float64(k*k)/2, false}})
				}
			}
		}
	}
	dir := t.Pos.Norm()
	for _, s := range v.list {
		if s.sonar == t.Def.Sub && w.allied(s.owner, viewer) && s.body == t.Body && s.dir.Dot(dir) >= math.Min(s.minDot, 1) {
			return true
		}
	}
	return false
}
