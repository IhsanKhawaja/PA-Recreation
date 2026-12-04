package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Follow tuning (P1 minimal follow, G5 formation slots).
const (
	// FollowGap is the surface gap between the edges of a followed unit and
	// the followers in the first ring of slots behind it.
	FollowGap = 12.0

	// FollowSpacing is the gap between the edges of two neighboring follow
	// slots (and between rings of slots).
	FollowSpacing = 4.0

	// FollowArc is how far (radians) the slots of one ring spread to each
	// side of straight behind the target. About 100°: followers stay behind
	// or beside the target, out of its way, never in front of it.
	FollowArc = 1.75

	// FollowResume: a holding follower starts moving again once its slot is
	// this far from it, so it does not twitch after every small step of the
	// target.
	FollowResume = 8.0

	// FollowRetarget: a chasing follower within FollowRepath of its slot, on
	// the last leg of its path, aims straight at the slot's new position once
	// the slot has moved this far.
	FollowRetarget = 1.0

	// FollowRepath: further away (or on an earlier leg), a chasing follower
	// plans a fresh path once its slot has moved this far from where the
	// current path was aimed.
	FollowRepath = 20.0
)

// isFollowChase reports whether u's current order is a chase move that
// updateFollow inserted in front of an OrderFollow on the same target.
func (u *Unit) isFollowChase() bool {
	if len(u.Orders) < 2 {
		return false
	}
	o, next := u.Orders[0], u.Orders[1]
	return o.Kind == OrderMove && o.Target != 0 && next.Kind == OrderFollow && next.Target == o.Target
}

// follows reports whether u is currently following the unit id (holding or
// chasing). Separation uses it so followers make way for their leader.
func (u *Unit) follows(id protocol.EntityID) bool {
	if len(u.Orders) == 0 || u.Orders[0].Target != id {
		return false
	}
	return u.Orders[0].Kind == OrderFollow || u.isFollowChase()
}

// follower is one unit executing a follow order this tick.
type follower struct {
	u, t   *Unit
	chase  bool    // u.Orders[0] is the chase move, Orders[1] the follow
	slot   int     // index among the target's followers, by unit ID
	radius float64 // largest radius among the target's followers (slot spacing)
}

// followSlot is the planet-local position of slot k behind target t on body
// b, for followers of radius r. Slots sit on rings around t: ring 0 at
// FollowGap from t's edge, each further ring one slot spacing out. Each ring
// is filled from straight behind t (opposite its Forward) outward,
// alternating sides, up to FollowArc to each side. Neighboring slots are
// 2r + FollowSpacing apart (arc length), so followers in their slots don't
// touch each other, and none stands in front of a moving target.
func followSlot(b *Body, t *Unit, k int, r float64) mathx.Vec3 {
	up := t.Pos.Norm()
	f := t.Forward.ProjectOnPlane(up).Norm()
	if f == (mathx.Vec3{}) {
		f = defaultForward(up)
	}
	back, left := f.Neg(), up.Cross(f)
	step := float64(2*r) + FollowSpacing
	ring := t.Def.Radius + r + FollowGap
	for {
		per := 1 + 2*int(math.Floor(float64(FollowArc*ring)/step))
		if k >= per {
			k -= per
			ring += step
			continue
		}
		theta := float64(float64((k+1)/2)*step) / ring
		if k%2 == 0 {
			theta = -theta
		}
		dir := back.Scale(mathx.Cos(theta)).Add(left.Scale(mathx.Sin(theta)))
		p, _ := advance(up, dir, ring/b.Radius)
		return p.Scale(t.Pos.Len())
	}
}

// aroundLeader: when the straight way from follower u to its slot s passes
// through (or close to) its leader t, as after the leader turns around and
// the slots behind it swing to the other side, it returns a point beside the
// leader to head for instead, on u's side of the line, so the follower goes
// around the leader rather than into it. Chord geometry: the distances
// involved are tiny next to the body radius.
func aroundLeader(u, t *Unit, s mathx.Vec3, extra float64) (mathx.Vec3, bool) {
	clear := u.Def.Radius + t.Def.Radius + FollowSpacing
	a, l := u.Pos, t.Pos
	seg := s.Sub(a)
	n2 := seg.Dot(seg)
	if n2 < 1e-9 {
		return mathx.Vec3{}, false
	}
	tau := l.Sub(a).Dot(seg) / n2
	if tau <= 0 || tau >= 1 {
		return mathx.Vec3{}, false // the leader is not between u and the slot
	}
	off := a.Add(seg.Scale(tau)).Sub(l) // from the leader to the closest point of the way
	if off.Len() >= clear {
		return mathx.Vec3{}, false
	}
	side := off.ProjectOnPlane(l.Norm())
	if side.Len() < 1e-6 {
		side = l.Norm().Cross(seg) // dead ahead: pass on the left of the way
	}
	p := l.Add(side.Norm().Scale(float64(1.5*clear) + extra))
	return p.Norm().Scale(l.Len()), true
}

// updateFollow executes follow orders (CmdFollow) for one tick.
//
// Each target's followers (units whose current order is a follow of it),
// sorted by unit ID, get one slot each (followSlot), so they spread out
// behind the target instead of piling onto it or standing in its way. A
// follower holds while within FollowResume of its slot. Further away it
// inserts a chase move to the slot (FollowRetarget/FollowRepath say when it
// is re-aimed or re-planned as the slot moves); when the leader stands in
// the way it heads for a point beside the leader first (aroundLeader).
// Movement pops the chase on arrival. Separation makes followers give way to
// their leader, so they never slow it down. The follow order ends (and the
// follower stops where it is) when the target is gone, left the follower's
// body, or is in transit.
//
// The follow order's Pos remembers the point the chase last aimed at (zero =
// never chased): a holding follower whose slot has not moved since (the chase
// ended short, so the slot is unreachable for it) costs no new path search
// every tick.
func (w *World) updateFollow() {
	var fs []follower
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
		if t == nil || t.Body != u.Body || t.InTransit() || w.Body(u.Body) == nil {
			u.Orders = slices.Delete(u.Orders, 0, i+1) // the chase leg and the follow
			if len(u.Orders) == 0 {
				u.Orders = nil
			}
			u.move = moveState{}
			continue
		}
		fs = append(fs, follower{u: u, t: t, chase: chase})
	}
	// Units are in ID order, so a stable sort by target gives (target, ID).
	slices.SortStableFunc(fs, func(a, b follower) int { return cmp.Compare(a.t.ID, b.t.ID) })
	for lo := 0; lo < len(fs); {
		hi := lo
		r := 0.0
		for hi < len(fs) && fs[hi].t == fs[lo].t {
			r = math.Max(r, fs[hi].u.Def.Radius)
			hi++
		}
		for k := lo; k < hi; k++ {
			fs[k].slot, fs[k].radius = k-lo, r
		}
		lo = hi
	}
	for i := range fs {
		w.followTick(&fs[i])
	}
}

// followTick moves one follower toward its slot, or holds it there. A
// follower helping its leader build (G6, followAssist) instead holds while it
// is in reach of the site, and otherwise heads for a point in reach on the
// slot's side of the site (assistPoint).
func (w *World) followTick(f *follower) {
	u, t := f.u, f.t
	b := w.Body(u.Body)
	s := followSlot(b, t, f.slot, f.radius)
	if site, _ := w.followAssist(u, t); site != nil {
		if w.inBuildRange(u, site.Def, site.Pos) || (!f.chase && w.inHoldRange(u, site.Def, site.Pos)) {
			if f.chase {
				u.popOrder() // in reach: stop here and build
			}
			return
		}
		s = assistPoint(b, u, site, s)
	} else if a, ok := aroundLeader(u, t, s, float64(float64(f.slot)*float64(0.75*(float64(2*f.radius)+FollowSpacing)))); ok && surfaceDist(b, u.Pos, s) > FollowResume {
		s = a
	}
	if f.chase {
		c, fo := &u.Orders[0], &u.Orders[1]
		moved := c.Pos.Sub(s).Len()
		if moved <= FollowRetarget {
			return
		}
		m := &u.move
		last := len(m.path) - 1
		if m.planned && last >= 0 && m.next == last && surfaceDist(b, u.Pos, s) <= FollowRepath {
			// Close, on the final leg: aim straight at where the slot is now
			// (a short hop; steering slides around what is in the way).
			c.Pos, fo.Pos = s, s
			m.path[last] = s.Norm()
			m.best, m.stall = 0, 0
			return
		}
		if moved > FollowRepath {
			c.Pos, fo.Pos = s, s
			*m = moveState{} // movement plans a fresh path to the slot
		}
		return
	}
	o := &u.Orders[0]
	if surfaceDist(b, u.Pos, s) <= FollowResume {
		return
	}
	if o.Pos != (mathx.Vec3{}) && o.Pos.Sub(s).Len() < FollowResume {
		return // the last chase to (about) here ended short: unreachable
	}
	o.Pos = s
	u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: s, Target: t.ID, Group: 1})
	u.move = moveState{}
}

// assistReachMargin is how far inside its build range a follower walking up
// to help build (assistPoint) aims, so that it is in reach once it gets
// within FollowResume of the point.
const assistReachMargin = FollowResume + 2

// followAssist (G6) returns what follower u helps its leader t build this
// tick: the entity t put build progress into last tick (t.building, a
// one-tick lag like B1's facing; the same value as the hashed
// combat.buildFace). It is either an unfinished structure (factory false) or
// a finished factory whose queue t was helping with (factory true). u helps
// only if it is a finished builder that could build that structure itself
// (its def is in u's Builds; for a factory, the factory's def), and the
// target is its owner's, on its body. Otherwise nil: u just follows.
//
// Nothing about the assist is stored: the follow order stays as given, and
// the follower goes back to its slot as soon as t stops building.
func (w *World) followAssist(u, t *Unit) (site *Unit, factory bool) {
	if t.building == 0 || u.Built < 1 || u.Def.BuildRate <= 0 {
		return nil, false
	}
	s := w.Unit(t.building)
	if s == nil || s.Owner != u.Owner || s.Body != u.Body || s.Def.Kind != protocol.DefStructure ||
		!slices.Contains(u.Def.Builds, s.Def.ID) {
		return nil, false
	}
	switch {
	case s.Built < 1:
		return s, false
	case s.producing() != nil:
		return s, true
	}
	return nil, false
}

// followBuild returns u's build job for this tick if it is following a leader
// that is building (followAssist) and is within hold range of the site
// (updateFollow walked it there). collectBuilds adds it like any other
// builder's job, so the economy throttles it the same way.
func (w *World) followBuild(u *Unit) (BuildJob, bool) {
	if len(u.Orders) == 0 || u.Orders[0].Kind != OrderFollow || u.InTransit() {
		return BuildJob{}, false
	}
	t := w.Unit(u.Orders[0].Target)
	if t == nil || t.Body != u.Body || t.InTransit() {
		return BuildJob{}, false
	}
	s, factory := w.followAssist(u, t)
	if s == nil || !w.inHoldRange(u, s.Def, s.Pos) {
		return BuildJob{}, false
	}
	d := s.Def
	if factory {
		d = s.producing()
	}
	return BuildJob{Builder: u.ID, Target: s.ID, Owner: u.Owner, Assist: factory,
		Req: econ.RequestFor(d.Cost, u.Def.BuildRate)}, true
}

// assistPoint is where follower u walks to help build site: assistReachMargin
// inside its build range of the site, on the side of slot (u's slot behind
// its leader, which faces the site), so the walk there and back is short.
// Never closer than touching distance plus FollowSpacing.
func assistPoint(b *Body, u, site *Unit, slot mathx.Vec3) mathx.Vec3 {
	up := site.Pos.Norm()
	dir := slot.Sub(site.Pos).ProjectOnPlane(up)
	if dir.Len() < 1e-6 {
		dir = u.Pos.Sub(site.Pos).ProjectOnPlane(up)
	}
	if dir.Len() < 1e-6 {
		dir = defaultForward(up)
	}
	d := math.Max(site.Def.Radius+u.Def.Radius+FollowSpacing, u.Def.BuildRange+site.Def.Radius-assistReachMargin)
	p, _ := advance(up, dir.Norm(), d/b.Radius)
	return p.Scale(site.Pos.Len())
}
