package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Taking apart what still stands, with Planetary Annihilation's rules.
//
// A builder told to reclaim (CmdReclaim) one of its owner's own units or
// buildings, or an enemy's, takes the metal out of it like out of a wreck: at
// its build rate, for the same energy, and WreckShare of the cost in all. The
// thing loses health along with it, so that one that is damaged gives less, and
// when nothing is left it is gone, without a wreck and without a bang. It goes on
// while the storage is full, and the metal is lost then: a wreck can wait for room,
// but this was to go.
//
// Titans doesn't let players take apart commanders. An ally's things stay whole,
// and a circle still means the wrecks in it, so nobody takes down their own base
// with one.

// dismantles reports whether u may take t apart.
func (w *World) dismantles(u, t *Unit) bool {
	return t != nil && t != u && t.Health > 0 && t.Def.ID != defs.Commander && t.Def.Cost.Metal > 0 && t.Def.Lifetime == 0 &&
		t.Body == u.Body && !t.InTransit() && t.Layer != protocol.LayerAir && (t.Layer == protocol.LayerOrbital) == (u.Layer == protocol.LayerOrbital) &&
		(t.Owner == u.Owner || !w.allied(t.Owner, u.Owner))
}

// metalLeft is what u standing there still holds for who takes it apart.
func (u *Unit) metalLeft() float64 {
	return float64(float64(WreckShare*u.Def.Cost.Metal) * mathx.Clamp(u.Health/u.Def.MaxHealth, 0, 1))
}

// orderDismantle handles a CmdReclaim whose target is t.
func (w *World) orderDismantle(u, t *Unit, c protocol.Command) {
	if t.Owner != u.Owner && !w.CellVisible(u.Owner, t.Body, t.Cell) || !w.dismantles(u, t) && t.Body == u.Body {
		return
	}
	o := Order{Kind: OrderReclaim, Body: t.Body, Pos: t.Pos, Target: t.ID}
	if w.reach(u, o.Body, &c.Append, len(c.Units)) {
		u.addOrder(o, c.Append)
	}
}

// dismantle is one tick of the reclaim order o, at the front of u's orders or
// behind the walk there (walking), at t. It reports false when u can't go on
// with it. An enemy that moves out of sight gets away.
func (w *World) dismantle(u *Unit, o *Order, walking bool, t *Unit) bool {
	near := surfaceDist(w.Body(u.Body), u.Pos, t.Pos) <= float64(u.Def.BuildRange+t.Def.Radius)
	if !w.dismantles(u, t) || !near && t.Owner != u.Owner && t.Def.Speed > 0 && !w.CellVisible(u.Owner, t.Body, t.Cell) {
		if walking {
			u.popOrder()
		}
		u.popOrder()
		return false
	}
	if near {
		o.Leg, o.Pos = 0, t.Pos
		if walking {
			u.popOrder()
		}
		if w.player(u.Owner) != nil {
			u.reclaiming = t.ID
			w.reclaims = append(w.reclaims, reclaimJob{u, t.ID, true})
		}
		return true
	}
	if walking {
		if mv := &u.Orders[0]; u.combat.repath == 0 && mv.Pos.Sub(t.Pos).Len() > repairRepath {
			mv.Pos, u.move, u.combat.repath = t.Pos, moveState{}, ChaseRepath
		}
		return true
	}
	if o.Leg >= maxReclaimTries && !t.moving() { // can't get to it
		u.popOrder()
		return false
	}
	o.Leg++
	o.Pos = t.Pos
	u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: t.Pos, Group: 1, Approach: true, Within: within(float64(u.Def.BuildRange + t.Def.Radius))})
	u.move, u.combat.repath = moveState{}, ChaseRepath
	return true
}

// takeFrom takes up to want metal out of t, for player by, and returns what it got.
func (w *World) takeFrom(t *Unit, want float64, by protocol.PlayerID) float64 {
	left := t.metalLeft()
	if t.Health <= 0 || want <= 0 {
		return 0
	}
	if want < left-0.01 {
		t.Health -= float64(want / float64(WreckShare*t.Def.Cost.Metal) * t.Def.MaxHealth)
		return want
	}
	t.Health, t.taken, t.combat.killedBy = 0, true, by
	if by == t.Owner {
		t.combat.killedBy = 0
	}
	return math.Min(want, left)
}
