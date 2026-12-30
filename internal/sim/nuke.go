package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Missiles (R8), as in Planetary Annihilation. A launcher (Def.Magazine) is a
// factory whose product stays inside: each finished missile adds one to
// Unit.Ammo, and production waits while the magazine is full. The silo makes two
// kinds and holds one of either (Unit.Loaded): the ICBM for its own planet, and
// the IPBM for all others (across.go). A nuke is a shot
// of the launcher's special weapon (CmdSpecial, special.go). The ICBM lands anywhere on its
// planet: it climbs, comes down on the spot it was sent to and hurts everybody
// there, friends too. Everybody sees it coming. A launcher with Intercept fires
// one missile of its own at each enemy nuke that comes within that distance
// over the ground, by itself, and never misses.

// interceptSpeed is how fast interceptors fly, units per second (PA's).
const interceptSpeed = 1500

// interceptTicks is the least time an interceptor takes, so that it is seen.
const interceptTicks = 4

// missile is what launcher u has ready, or would have if it has none.
func (u *Unit) missile() *defs.Def {
	if u.Loaded != "" {
		return u.tech.get(u.Loaded)
	}
	return u.tech.get(u.Def.Builds[0])
}

// load puts a finished missile into u's magazine.
func (u *Unit) load(d *defs.Def) { u.Ammo, u.Loaded = u.Ammo+1, d.ID }

// spend takes one out.
func (u *Unit) spend() {
	if u.Ammo--; u.Ammo == 0 {
		u.Loaded = ""
	}
}

// nuke reports whether p is a missile launched on orders.
func (p *Projectile) nuke() bool { return p.Special && p.From != nil && p.From.Magazine > 0 }

// dest is where missile p comes down, on the body it is for.
func (p *Projectile) dest() mathx.Vec3 {
	if p.To != 0 {
		return p.Dest
	}
	return p.Aim
}

// landsIn is how many ticks missile p still flies. On its way to another body that is an
// estimate: the way through space is as long as it is now.
func (w *World) landsIn(p *Projectile) int {
	left := max(0, int(p.ToAim-p.Age))
	if p.Leg != legRise && p.Leg != legSpace {
		return left
	}
	to := w.Body(p.To)
	if to == nil {
		return left
	}
	at := p.Pos
	if p.Leg == legRise {
		at = w.Body(p.Body).Pos.Add(p.Aim)
	} else {
		left = 0
	}
	high := overhead(to)
	way := to.Pos.Add(p.Dest.Norm().Scale(high)).Sub(at).Len()
	fall := (high - p.Dest.Len()) / p.Speed
	return left + int((way/cruise(acrossSpeed, way)+fall)*TickRate)
}

// updateIntercepts fires the launchers that have an enemy nuke in reach.
func (w *World) updateIntercepts() {
	for i := range w.Projectiles {
		if p := &w.Projectiles[i]; p.nuke() && p.Doom == 0 {
			if u := w.interceptor(p); u != nil {
				w.intercept(u, p)
			}
		}
	}
}

// interceptor is the closest launcher with a missile that can reach p, nil if none.
func (w *World) interceptor(p *Projectile) *Unit {
	var best *Unit
	least := math.Inf(1)
	for _, u := range w.Units {
		if u.Ammo == 0 || w.allied(u.Owner, p.Owner) || u.Body != p.Body || u.Health <= 0 {
			continue
		}
		if d := float64(p.Pos.AngleTo(u.Pos) * u.Pos.Len()); d <= u.Def.Intercept && d < least {
			best, least = u, d
		}
	}
	return best
}

// intercept fires one of u's missiles at p, to meet it on its way.
func (w *World) intercept(u *Unit, p *Projectile) {
	from := u.Pos.Add(u.Pos.Norm().Scale(u.Def.Radius))
	n := int32(math.Ceil(p.Pos.Sub(from).Len() / (interceptSpeed * TickDT)))
	n = min(max(n, interceptTicks), p.ToAim-p.Age-1)
	if n < 1 {
		return // too late
	}
	q := *p
	for range n {
		q.Age++
		q.Pos = q.advance()
	}
	p.Doom = n
	u.spend()
	w.nextProjID++
	s := Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Body: u.Body,
		Pos: from, Aim: q.Pos, Speed: interceptSpeed, Cell: u.Cell, From: u.Def,
	}
	s.plan(0)
	s.stretch(n)
	w.Projectiles = append(w.Projectiles, s) // p is dangling from here on
}

// stretch slows p down to reach its aim point in n ticks.
func (p *Projectile) stretch(n int32) {
	if p.Flight <= 0 {
		return
	}
	k := p.Flight / float64(n)
	a := float64(k * mathx.Atan2(p.SinStep, p.CosStep))
	p.CosStep, p.SinStep = mathx.Cos(a), mathx.Sin(a)
	p.RadStep = float64(k * p.RadStep)
	p.Speed = float64(k * p.Speed)
	p.Flight, p.ToAim, p.Life = float64(n), n, n+1
}
