package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Anti-air. Aircraft are quick enough to be somewhere else than where a shot was
// aimed, so what is made against them doesn't rely on that, as in PA:
//
//   - Missiles home in (defs.Weapon.Homing): each tick they turn toward where they
//     will meet their target, as fast as they can. One whose target is gone flies
//     straight on for a moment and may still hit somebody else.
//   - Flak goes off beside its target (defs.Weapon.Fuse), where it was nearest to it,
//     and hurts everybody around.

const (
	// homingLife is how long a missile chases its target, in ticks (3 s in PA).
	homingLife = 3 * TickRate
	// homingLost is for how many ticks it flies on once its target is gone.
	homingLost = TickRate / 2
)

// homes reports whether p steers.
func (p *Projectile) homes() bool { return p.Dir != (mathx.Vec3{}) }

// chases reports whether wp's shots at t steer. Only aircraft are chased: shots at
// anything else fly as they were aimed.
func chases(wp *defs.Weapon, t *Unit) bool {
	return wp.Homing > 0 && t.Layer == protocol.LayerAir
}

// seek makes p, a shot of wp just fired at t, a missile that steers, if wp's do.
func (p *Projectile) seek(wp *defs.Weapon, t *Unit) {
	if chases(wp, t) {
		p.Dir, p.Life = p.Aim.Sub(p.Pos).Norm(), homingLife
	}
}

// quarry is the unit p is after, or nil once it is dead or has left the planet.
func (w *World) quarry(p *Projectile) *Unit {
	if t := w.Unit(p.Target); t != nil && t.Health > 0 && t.Body == p.Body {
		return t
	}
	return nil
}

// guide turns p, a missile, one tick toward its target and returns where that
// takes it.
func (w *World) guide(p *Projectile) mathx.Vec3 {
	if t := w.quarry(p); t != nil {
		p.Aim = leadPoint(p.Pos, t, p.Speed)
		p.Dir = turnDir(p.Dir, p.Aim.Sub(p.Pos).Norm(), float64(p.weapon().Homing*TickDT))
		p.ToAim = p.Age + 1 // the ground doesn't stop it yet
	} else {
		p.ToAim, p.Life = min(p.ToAim, p.Age), min(p.Life, homingLost)
	}
	return p.Pos.Add(p.Dir.Scale(float64(p.Speed * TickDT)))
}

// turnDir turns the unit vector from toward the unit vector to by at most step radians.
func turnDir(from, to mathx.Vec3, step float64) mathx.Vec3 {
	if to == (mathx.Vec3{}) || from.Dot(to) >= mathx.Cos(min(step, 3)) {
		if to == (mathx.Vec3{}) {
			return from
		}
		return to
	}
	side := to.Sub(from.Scale(from.Dot(to))).Norm()
	if side == (mathx.Vec3{}) { // straight behind it
		side = from.AnyPerp().Norm()
	}
	return from.Scale(mathx.Cos(step)).Add(side.Scale(mathx.Sin(step))).Norm()
}

// fused reports whether flak p goes off on its way to next, and where: at the
// point nearest to its target if that is within its fuse, or where it was aimed
// at once it is there, target or not.
func (w *World) fused(p *Projectile, next mathx.Vec3) (mathx.Vec3, bool) {
	t := w.quarry(p)
	if t == nil && p.homes() {
		return p.Pos, true
	}
	if t != nil {
		d := next.Sub(p.Pos)
		if dd := d.LenSq(); dd > 0 {
			c := hitCenter(t)
			if s := c.Sub(p.Pos).Dot(d) / dd; s < 1 { // it won't get any nearer
				at := p.Pos.Lerp(next, max(s, 0))
				if r := p.weapon().Fuse + t.Def.Radius; at.Sub(c).LenSq() <= r*r {
					return at, true
				}
			}
		}
	}
	if !p.homes() && p.Age >= p.ToAim {
		return next, true
	}
	return next, false
}
