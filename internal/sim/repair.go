package sim

import (
	"math"

	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Repair, with Planetary Annihilation's rules.
//
// A builder told to repair (CmdRepair) one of its owner's or an ally's units
// or structures, or every damaged one in a circle, walks into build range and heals it. That
// is a build like any other (BuildJob.Repair): a full repair takes as long and
// costs as much metal and energy as building the thing anew, and an economy
// that is short slows it down.
//
// Two ways to have it done without an order for each: a builder that follows
// a unit (the assist order) heals it, and helps it heal others; and a builder
// on patrol takes on what it passes: it heals what is damaged, helps with what
// is being built, and takes the metal out of wrecks while there is room for it.

const (
	// patrolLookout is how far a builder on patrol leaves its way for work, as
	// a multiple of its build range.
	patrolLookout = 1.5
	// patrolLookEvery is how often it looks, in ticks.
	patrolLookEvery = 10
	// patrolFull is the share of the metal storage from which on it leaves wrecks alone.
	patrolFull = 0.9
	// repairRepath is how far a unit may get from where a builder is heading
	// for it before the builder plans a new way.
	repairRepath = 15.0
)

// canRepair reports whether u is a builder that can heal others.
func (u *Unit) canRepair() bool {
	return u.Def.Speed > 0 && u.Def.BuildRate > 0 && u.Def.BuildRange > 0
}

// hurt reports whether t is something u could heal: finished, damaged, its
// owner's or an ally's, on its body, not itself, and in orbit only for builders there.
func (w *World) hurt(u, t *Unit) bool {
	return t != nil && t != u && w.allied(t.Owner, u.Owner) && t.Built >= 1 && t.Health > 0 && t.Health < t.Def.MaxHealth &&
		t.Body == u.Body && !t.InTransit() && (t.Layer == protocol.LayerOrbital) == (u.Layer == protocol.LayerOrbital)
}

// applyRepair handles CmdRepair for u: Target names one unit or structure, else
// everything damaged in the circle (Pos, Radius) is meant.
func (w *World) applyRepair(u *Unit, c protocol.Command) {
	if !u.canRepair() {
		return
	}
	o := Order{Kind: OrderRepair, Body: c.Body}
	if c.Target != 0 {
		t := w.Unit(c.Target)
		if t == nil || t == u || !w.allied(t.Owner, u.Owner) || t.InTransit() || t.Built < 1 {
			return
		}
		o.Target, o.Pos, o.Body = t.ID, t.Pos, t.Body
	} else {
		b := w.Body(c.Body)
		if b == nil || !(c.Radius > 0) || c.Pos == (mathx.Vec3{}) {
			return
		}
		o.Pos, o.Radius = c.Pos, clampPatrolRadius(b, c.Radius)
	}
	if w.reach(u, o.Body, &c.Append, len(c.Units)) {
		u.addOrder(o, c.Append)
	}
}

// updateRepair gives builders on patrol something to do, and runs every repair
// order: picking the next patient, walking there, and noting who heals whom
// this tick (Unit.mending) for collectBuilds.
func (w *World) updateRepair() {
	for _, u := range w.Units {
		was := u.mending
		u.mending = 0
		if u.Built < 1 || u.off || u.InTransit() || u.launching() || u.Def.BuildRate <= 0 {
			continue
		}
		if len(u.Orders) == 0 {
			w.tend(u, was)
			continue
		}
		if (u.Orders[0].Kind == OrderPatrol || u.Orders[0].patrolLeg()) && (w.tick+uint64(u.ID))%patrolLookEvery == 0 {
			w.patrolWork(u)
		}
		if walking := u.Orders[0].Approach && len(u.Orders) > 1 && u.Orders[1].Kind == OrderRepair; walking || u.Orders[0].Kind == OrderRepair {
			w.runRepair(u, walking)
		}
		w.tend(u, was)
	}
}

// tend gives a unit that heals by itself (Def.Tends) and has no work of its own
// this tick the damaged friend closest to it within reach, wherever it is
// going. It stays with the one it had (was) until that is whole or out of
// reach, and looks around every patrolLookEvery ticks.
func (w *World) tend(u *Unit, was protocol.EntityID) {
	if !u.Def.Tends || u.mending != 0 || len(u.Orders) > 0 && (u.Orders[0].Kind == OrderBuild || u.Orders[0].Kind == OrderAssist) {
		return
	}
	if was != 0 {
		if t := w.Unit(was); w.hurt(u, t) && w.mends(u, t, 0) {
			u.mending = was
			return
		}
	} else if (w.tick+uint64(u.ID))%patrolLookEvery != 0 {
		return
	}
	best := math.Inf(1)
	for _, t := range w.Units {
		if t.Owner != u.Owner || t.Health >= t.Def.MaxHealth || !w.hurt(u, t) || !w.mends(u, t, 0) {
			continue
		}
		if d := u.Pos.Sub(t.Pos).LenSq(); d < best {
			u.mending, best = t.ID, d
		}
	}
}

// runRepair is one tick of the repair order at the front of u's orders, or
// behind the walk there (walking).
func (w *World) runRepair(u *Unit, walking bool) {
	o := &u.Orders[0]
	if walking {
		o = &u.Orders[1]
	}
	t := w.Unit(o.Target)
	if !w.hurt(u, t) { // healed or gone: the next one, if this is a circle
		if walking {
			u.popOrder()
			o, walking = &u.Orders[0], false
		}
		o.Leg = 0
		if o.Radius <= 0 || !w.nextPatient(u, o) {
			u.popOrder()
			return
		}
		t = w.Unit(o.Target)
	}
	if o.Radius <= 0 {
		o.Pos = t.Pos
	}
	slack := u.Def.Radius // standing there it may be pushed a little; walking it goes all the way (canWork)
	if walking {
		slack = 0
	}
	if w.mends(u, t, slack) {
		o.Leg = 0
		if walking {
			u.popOrder()
		}
		u.mending = t.ID
		return
	}
	switch {
	case o.Auto && t.moving():
		if walking {
			u.popOrder()
		}
		u.popOrder() // whatever it was passing has left: on with the patrol
	case walking:
		if mv := &u.Orders[0]; u.combat.repath == 0 && mv.Pos.Sub(t.Pos).Len() > repairRepath {
			mv.Pos, u.move, u.combat.repath = t.Pos, moveState{}, ChaseRepath
		}
	default:
		if o.Leg > 0 && o.Leg%maxReclaimTries == 0 { // can't get to it
			if o.Radius <= 0 || o.Leg >= maxReclaimTries*maxReclaimSkips || !w.nextPatient(u, o) {
				u.popOrder()
				return
			}
			t = w.Unit(o.Target)
		}
		o.Leg++
		u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: t.Pos, Group: 1, Approach: true, Within: within(u.Def.BuildRange + t.Def.Radius)})
		u.move, u.combat.repath = moveState{}, ChaseRepath
	}
}

// mends reports whether u is close enough to heal t from where it is.
func (w *World) mends(u, t *Unit, slack float64) bool {
	return surfaceDist(w.Body(u.Body), u.Pos, t.Pos) <= u.Def.BuildRange+t.Def.Radius+slack
}

// nextPatient points circle order o at the damaged thing in it nearest to u,
// other than the one it is at. It reports false when none is left.
func (w *World) nextPatient(u *Unit, o *Order) bool {
	b := w.Body(u.Body)
	center, least := o.Pos.Norm(), mathx.Cos(o.Radius/b.Radius)
	at, best := u.Pos.Norm(), -2.0
	for _, t := range w.Units {
		if t.ID == o.Target || !w.hurt(u, t) {
			continue
		}
		dir := t.Pos.Norm()
		near := at.Dot(dir)
		if near <= best || center.Dot(dir) < least || !w.mends(u, t, 0) && !w.patrolReachable(u, b, dir) {
			continue
		}
		o.Target, best = t.ID, near
	}
	return best > -2
}

// patrolWork puts the nearest thing to do in front of the patrol of builder u:
// something of its owner's to heal, else to build, else a wreck.
func (w *World) patrolWork(u *Unit) {
	if !u.canRepair() {
		return
	}
	b := w.Body(u.Body)
	at := u.Pos.Norm()
	near := func(pos mathx.Vec3, r float64) float64 {
		d := surfaceDist(b, u.Pos, pos) - r
		if d > u.Def.BuildRange && (d > float64(patrolLookout*u.Def.BuildRange) || !w.patrolReachable(u, b, pos.Norm())) {
			return -1
		}
		return max(d, 0)
	}
	far := mathx.Cos((float64(patrolLookout*u.Def.BuildRange) + 40) / b.Radius) // nothing is wider than that: cheap to rule out
	var job Order
	best, rank := 0.0, 0
	for _, t := range w.Units {
		if t.Owner != u.Owner || t.Body != u.Body || at.Dot(t.Pos.Norm()) < far {
			continue
		}
		o, r := Order{Kind: OrderRepair, Body: t.Body, Pos: t.Pos, Target: t.ID, Auto: true}, 2
		if t.Built < 1 {
			if !u.helps(t) {
				continue
			}
			o, r = Order{Kind: OrderBuild, Body: t.Body, Pos: t.Pos.Norm(), Def: t.Def.ID, Target: t.ID}, 1
		} else if !w.hurt(u, t) {
			continue
		}
		if d := near(t.Pos, t.Def.Radius); d >= 0 && r >= rank && !(o.Auto && d > u.Def.BuildRange && t.moving()) && (r > rank || d < best) {
			job, best, rank = o, d, r
		}
	}
	p := w.player(u.Owner)
	if rank == 0 && p != nil && p.reclaimRoom > 0 && p.Metal.Stored < float64(patrolFull*p.Metal.Capacity) {
		for i := range w.Wrecks {
			k := &w.Wrecks[i]
			if k.Metal <= 0 || k.Body != u.Body || at.Dot(k.Pos.Norm()) < far || !w.knowsWreck(u.Owner, k) {
				continue
			}
			if d := near(k.Pos, k.Def.Radius); d >= 0 && (rank == 0 || d < best) {
				job, best, rank = Order{Kind: OrderReclaim, Body: k.Body, Pos: k.Pos, Target: k.ID, Auto: true}, d, 1
			}
		}
	}
	if rank > 0 {
		u.Orders = slices.Insert(u.Orders, 0, job)
		u.move = moveState{}
		u.build.forgetOrder()
	}
}

// repairBuild is u's job for this tick if it heals something: the patient of
// its repair order, or the unit it follows, or whatever that one heals.
func (w *World) repairBuild(u *Unit) (BuildJob, bool) {
	id := u.mending
	if id == 0 {
		if len(u.Orders) == 0 || u.Orders[0].Kind != OrderFollow && !u.isFollowChase() || !u.canRepair() {
			return BuildJob{}, false
		}
		t := w.Unit(u.Orders[0].Target)
		if t == nil {
			return BuildJob{}, false
		}
		if id = t.ID; !w.hurt(u, t) || !w.mends(u, t, u.Def.Radius) {
			if id = t.mending; id == 0 {
				return BuildJob{}, false
			}
		}
	}
	t := w.Unit(id)
	if !w.hurt(u, t) || !w.mends(u, t, u.Def.Radius) {
		return BuildJob{}, false
	}
	r := econ.RequestFor(protocol.Cost{Metal: t.Def.RepairCost()}, u.Def.BuildRate)
	r.Energy = defs.EnergyRate(u.Def, t.Def, r.Metal, 0)
	return BuildJob{Builder: u.ID, Target: t.ID, Owner: u.Owner, Repair: true, Req: r}, true
}
