package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Missiles (R8), as in Planetary Annihilation. A launcher (Def.Magazine) is a
// factory whose product stays inside: each finished missile adds one to
// Unit.Ammo, and production waits while the magazine is full. A nuke is a shot
// of the launcher's special weapon (CmdSpecial, special.go), anywhere on its
// planet: it climbs, comes down on the spot it was sent to and hurts everybody
// there, friends too. Everybody sees it coming. A launcher with Intercept fires
// one missile of its own at each enemy nuke that comes within that distance
// over the ground, by itself, and never misses.

// interceptSpeed is how fast interceptors fly, units per second (PA's).
const interceptSpeed = 1500

// interceptTicks is the least time an interceptor takes, so that it is seen.
const interceptTicks = 4

// nuke reports whether p is a missile launched on orders.
func (p *Projectile) nuke() bool { return p.Special && p.From != nil && p.From.Magazine > 0 }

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
		if u.Ammo == 0 || u.Owner == p.Owner || u.Body != p.Body || u.Health <= 0 {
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
	u.Ammo--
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
