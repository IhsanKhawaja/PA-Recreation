package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Follow tuning (P1 minimal follow; G5 may refine spacing and formation).
const (
	// FollowGap is how far apart (surface distance between edges) a follower
	// stops from the unit it follows.
	FollowGap = 12.0

	// FollowSlack: a holding follower starts moving again only once the
	// target is this many times FollowGap-distance away, so it does not
	// twitch after every small step of the target.
	FollowSlack = 1.6

	// FollowRepath: a chasing follower re-plans its path once the target has
	// moved this far from where the current chase leg was heading.
	FollowRepath = 20.0
)

// followDist is the surface distance (center to center) at which follower u
// stops near target t.
func followDist(u, t *Unit) float64 { return u.Def.Radius + t.Def.Radius + FollowGap }

// isFollowChase reports whether u's current order is a chase move that
// updateFollow inserted in front of an OrderFollow on the same target.
func (u *Unit) isFollowChase() bool {
	if len(u.Orders) < 2 {
		return false
	}
	o, next := u.Orders[0], u.Orders[1]
	return o.Kind == OrderMove && o.Target != 0 && next.Kind == OrderFollow && next.Target == o.Target
}

// updateFollow executes follow orders (CmdFollow) for one tick, in unit-ID
// order. A follower holds while within followDist of its target. When the
// target gets further than FollowSlack × that, the follower inserts a chase
// move toward it (re-planned as the target moves on) and drops it again once
// close. The follow order ends (and the follower stops where it is) when the
// target is gone, left the follower's body, or is in transit.
//
// This is the minimal P1 version: followers do not spread out around the
// target beyond what separation does. G5 refines it.
func (w *World) updateFollow() {
	for _, u := range w.Units {
		if len(u.Orders) == 0 || u.InTransit() {
			continue
		}
		chase := u.isFollowChase()
		i := 0
		if chase {
			i = 1
		}
		o := u.Orders[i]
		if o.Kind != OrderFollow {
			continue
		}
		t := w.Unit(o.Target)
		b := w.Body(u.Body)
		if t == nil || t.Body != u.Body || t.InTransit() || b == nil {
			u.Orders = slices.Delete(u.Orders, 0, i+1) // the chase leg and the follow
			if len(u.Orders) == 0 {
				u.Orders = nil
			}
			u.move = moveState{}
			continue
		}
		d := surfaceDist(b, u.Pos, t.Pos)
		near := followDist(u, t)
		switch {
		case chase && d <= near:
			u.popOrder() // close enough: hold here
		case chase && u.Orders[0].Pos.Sub(t.Pos).Len() > FollowRepath:
			u.Orders[0].Pos = t.Pos
			u.move = moveState{}
		case !chase && d > float64(FollowSlack*near) && (o.Pos == mathx.Vec3{} || o.Pos.Sub(t.Pos).Len() >= FollowGap):
			// The follow order's Pos remembers where the target was when the
			// last chase started (zero = no chase yet): a target that has
			// not moved since (the chase ended short, so it is unreachable
			// for u) costs no new path search every tick.
			u.Orders[0].Pos = t.Pos
			u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: t.Pos, Target: t.ID, Group: 1})
			u.move = moveState{}
		}
	}
}
