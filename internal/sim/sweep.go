package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Area attack (CmdAttack with a Radius), as in Planetary Annihilation: the units
// attack what they know of in a circle, each starting with what is closest to
// it, until nothing is left there. Without anything in sight they go
// and look first.

// sweepTries is how many targets a unit gives up on, because it can't get to
// them, before it gives up on the circle.
const sweepTries = 6

// applySweep handles CmdAttack for u without a Target.
func (w *World) applySweep(u *Unit, c protocol.Command) {
	b := w.Body(c.Body)
	if b == nil || !(c.Radius > 0) || c.Pos == (mathx.Vec3{}) || u.Def.Weapon.Range <= 0 {
		return
	}
	if w.reach(u, c.Body, &c.Append, len(c.Units)) {
		u.addOrder(Order{Kind: OrderSweep, Body: c.Body, Pos: c.Pos.Norm().Scale(b.Radius), Radius: clampPatrolRadius(b, c.Radius), Group: len(c.Units)}, c.Append)
	}
}

// updateSweep puts the next target in front of u's sweep, if that is what it is
// on now, or ends it.
func (w *World) updateSweep(u *Unit) {
	if len(u.Orders) == 0 || u.Orders[0].Kind != OrderSweep || u.Built < 1 {
		return
	}
	o := &u.Orders[0]
	b := w.Body(u.Body)
	if b == nil || o.Body != u.Body {
		u.popOrder()
		return
	}
	last := o.Target
	if w.Unit(last) != nil {
		o.Leg++ // it is still there: u couldn't get to it
	}
	center, least := o.Pos.Norm(), mathx.Cos(o.Radius/b.Radius)
	best := math.Inf(1)
	o.Target = 0
	for _, t := range w.Units {
		if t.ID == last || !validTarget(u, t) || center.Dot(t.Pos.Norm()) < least || u.Def.Speed <= 0 && !inRange(u, t) {
			continue
		}
		if d := u.Pos.Sub(t.Pos).LenSq(); d < best && w.spotted(u, t) {
			o.Target, best = t.ID, d
		}
	}
	switch {
	case o.Target != 0 && o.Leg < sweepTries:
		u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderAttack, Target: o.Target})
		u.move = moveState{}
	case last == 0 && !o.Auto && u.Def.Speed > 0: // nothing to see from here
		o.Auto = true
		u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderAttackMove, Body: o.Body, Pos: o.Pos, Group: max(o.Group, 1)})
		u.move = moveState{}
	default:
		u.popOrder()
	}
}
