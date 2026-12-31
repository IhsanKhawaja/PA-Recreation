package sim

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Movement tuning. Turn rate and arrive distance are per unit type
// (defs.Def.TurnRate, defs.Def.ArriveDist); these defaults apply only to defs
// that leave them zero (test defs; the real table sets both, Validate checks).
const (
	// DefaultTurnRate is how fast a unit's heading turns, in radians per
	// second. A full reversal takes π/rate seconds, so turns are never instant.
	DefaultTurnRate = 2 * math.Pi

	// DefaultArriveDist is the surface distance at which a move order counts
	// as done: the unit is placed on the target and the order is popped.
	DefaultArriveDist = 0.5

	// BlockedGiveUp is how many consecutive ticks a unit may be blocked by
	// impassable terrain before it drops its move order (it stops at the boundary).
	BlockedGiveUp = 2 * TickRate

	// ReplanAfter: a unit blocked this many consecutive ticks plans a fresh
	// path from where it actually is (separation can push it off the planned
	// line into a coastline). At most MaxReplans times per order, so path
	// requests stay bounded; after that it gives up at BlockedGiveUp.
	ReplanAfter = TickRate / 2
	MaxReplans  = 3

	// ReplanGain: having come this much closer (world units along the way)
	// since the first of them, a unit may plan as many again.
	ReplanGain = 40.0

	// Lookahead is how far ahead along the planned segment a unit aims (pure
	// pursuit). Following the segment, not just heading for its end, keeps the
	// unit on the line the path planner proved passable.
	Lookahead = 10.0

	// PressGiveUp: a unit that has made no progress toward its current
	// target (the stall counter) for this many ticks while pressed against a
	// structure drops its move order, and on its final leg while touching
	// settled units it counts as arrived. Long enough to walk around the
	// largest structure; it catches units walled in by structures (paths only
	// avoid them when they can) or by a parked crowd (T18).
	PressGiveUp = 10 * TickRate
)

// turnRate is d's heading turn rate in radians per second.
func turnRate(d *defs.Def) float64 {
	if d.TurnRate > 0 {
		return d.TurnRate
	}
	return DefaultTurnRate
}

// arriveDist is how close to its final target a unit of d must get.
func arriveDist(d *defs.Def) float64 {
	if d.ArriveDist > 0 {
		return d.ArriveDist
	}
	return DefaultArriveDist
}

// slideAngles are the heading offsets (radians, from the desired heading) a
// blocked unit tries, in order, to slide along a coastline.
var slideAngles = [...]float64{0.35, -0.35, 0.8, -0.8, 1.25, -1.25, math.Pi / 2, -math.Pi / 2}

// moveState is per-unit movement bookkeeping for Orders[0]. Not part of the
// protocol. Reset whenever the current order changes.
type moveState struct {
	blocked int          // consecutive ticks blocked by impassable terrain
	pressed int          // ticks spent pressing into structures on this path
	replans int          // fresh paths planned for this order after getting blocked
	planned bool         // path computed for the current order
	path    []mathx.Vec3 // waypoint directions (unit vectors); the last is the destination
	next    int          // index of the waypoint being steered to
	from    mathx.Vec3   // start of the current segment (previous waypoint, or where the order began)
	crowded bool         // touching a unit that is not moving (set by separate each tick)
	best    float64      // closest distance to the final target so far (0 = not on the final leg yet)
	stall   int          // ticks on the final leg without real progress
	start   float64      // way left at the first of these replans, world units
	waited  int          // ticks it has waited for its army (march.go)

	after float64  // length of path from waypoint next on, radians: follows from path and next, so not hashed
	way   *nav.Way // path for planPath, from findPaths; nil between ticks
}

// hashInto feeds the movement state to World.Hash, so a desync in it is
// caught the tick it happens rather than when positions diverge later.
func (m *moveState) hashInto(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3)) {
	flags := uint64(0)
	if m.planned {
		flags |= 1
	}
	if m.crowded {
		flags |= 2
	}
	u64(flags)
	u64(uint64(m.blocked)<<32 | uint64(m.replans)<<16 | uint64(m.stall))
	u64(uint64(m.waited)<<32 | uint64(m.next))
	u64(uint64(m.pressed))
	f64(m.best)
	f64(m.start)
	vec(m.from)
	u64(uint64(len(m.path)))
	for _, p := range m.path {
		vec(p)
	}
}

// steerResult is the outcome of one tick of steering toward a point.
type steerResult uint8

const (
	steerMoving  steerResult = iota
	steerArrived             // reached the point
	steerGaveUp              // blocked by terrain for BlockedGiveUp ticks
)

// updateMovement executes movement orders for one tick.
//
// Owned by Lane A (#2, #3, #4). On the first tick of a Move or AttackMove
// order, land and naval units plan an A* path (once per order, via Body.Nav);
// air flies straight. Units then steer along the great circle to each
// waypoint in turn: the heading turns at the def's TurnRate, the unit advances at up to
// Def.Speed (slower while facing away), and it is snapped to its layer's
// surface every tick. Land units never enter water cells and naval units never
// enter land cells. An unreachable target sends the unit to the closest
// reachable cell instead.
func (w *World) updateMovement() {
	w.updateGates()
	w.indexSolids()
	w.updateMarch()
	w.findPaths() // the searches this tick's planPath calls need, all at once
	// What rides a rocket or takes off, and bombers on a pass, go one after the other: a
	// bomber follows its target. All others move themselves only, by what stands still, so
	// they can share the processor's cores. When a rocket is let go, everybody goes one by
	// one: it falls where nobody is (rocketfall.go), and that is asked in the middle of it all.
	w.solo = w.solo[:0]
	oneByOne := w.oneByOne
	for _, u := range w.Units {
		if u.goesAlone() {
			w.solo = append(w.solo, soloist{u: u, prey: w.preyOf(u)})
			oneByOne = oneByOne || u.launch.tick == protocol.LiftTicks
		}
	}
	if oneByOne {
		for _, u := range w.Units {
			u.motion.rest()
			if u.goesAlone() {
				w.goAlone(u, mathx.Vec3{})
			} else {
				w.walk(u)
			}
		}
	} else {
		inChunks(len(w.Units), func(i int) {
			u := w.Units[i]
			u.motion.rest()
			if !u.goesAlone() {
				w.walk(u)
			}
		})
		for _, s := range w.solo {
			w.goAlone(s.u, s.prey)
		}
	}
	w.separate()
}

// goesAlone reports whether u takes off, rides a rocket or is on an attack pass.
func (u *Unit) goesAlone() bool { return u.takeoff.tick > 0 || u.launching() || u.passing() }

// goAlone moves such a unit one tick. prey is preyOf.
func (w *World) goAlone(u *Unit, prey mathx.Vec3) {
	switch {
	case u.takeoff.tick > 0:
		w.flyOut(u)
	case u.launching():
		w.ride(u) // liftoff.go
	default:
		w.flyPass(u, prey)
	}
}

// soloist is a unit that updateMovement moves on its own.
type soloist struct {
	u    *Unit
	prey mathx.Vec3 // preyOf
}

// preyOf is where the target of bomber u is before anybody has moved, if it moves after u;
// else zero, and it is where it has got to by then.
func (w *World) preyOf(u *Unit) mathx.Vec3 {
	if u.takeoff.tick == 0 && !u.launching() && u.combat.target > u.ID {
		if t := w.Unit(u.combat.target); t != nil {
			return t.Pos
		}
	}
	return mathx.Vec3{}
}

// walk moves u one tick along its orders. It writes nothing but u.
func (w *World) walk(u *Unit) {
	if !u.steers() {
		w.roll(u)
		return
	}
	o := u.Orders[0]
	b := w.Body(u.Body)
	if b == nil || b.Terrain == nil || o.Body != u.Body {
		u.popOrder()
		return
	}
	if !u.move.planned {
		w.planPath(u, b, o.Pos)
	} else if u.replans() {
		u.move.replans++
		u.move.blocked = 0
		w.planPath(u, b, o.Pos)
		u.move.gotOn(b.Radius)
	}
	if len(u.move.path) == 0 {
		u.popOrder() // nowhere reachable to go
		return
	}
	for {
		final := u.move.next == len(u.move.path)-1
		group := o.Group
		if o.Kind == OrderTeleport {
			group = 1 // that is for the other side
		}
		r := w.steer(u, b, u.move.from, u.move.path[u.move.next], final, group)
		if r == steerArrived && !final {
			// Passed an intermediate waypoint: the next segment starts at the
			// waypoint itself (the planned line), and we steer on this tick.
			u.move.from = u.move.path[u.move.next]
			u.move.next++
			u.move.after -= u.move.from.AngleTo(u.move.path[u.move.next])
			u.move.best, u.move.stall = 0, 0 // new target: restart progress tracking
			continue
		}
		switch {
		case r == steerMoving:
		case o.Kind != OrderTeleport && o.Kind != OrderLoad && o.Kind != OrderUnload:
			u.popOrder()
		case r == steerGaveUp:
			u.move = moveState{} // try another way
		default: // in line, or the teleporter is closed: press on
			u.move.best, u.move.stall = 0, 0
		}
		return
	}
}

// gotOn starts the count of fresh paths over if the way left is clearly shorter
// than when the count began: on a long way an army's crowd can push a unit
// off its path at every ramp.
func (m *moveState) gotOn(radius float64) {
	if len(m.path) == 0 {
		return
	}
	left := float64((m.from.AngleTo(m.path[0]) + m.after) * radius)
	if m.start == 0 || left < m.start-ReplanGain {
		m.start, m.replans = left, 1
	}
}

// steers reports whether u follows a movement order this tick.
func (u *Unit) steers() bool {
	if u.Def.Speed <= 0 || len(u.Orders) == 0 {
		return false
	}
	switch u.Orders[0].Kind {
	case OrderMove, OrderEngage, OrderTeleport, OrderLoad, OrderUnload:
		return true
	case OrderAttackMove:
		return !u.holds()
	}
	return false
}

// holds reports whether u, on an attack-move, stays where it is to shoot at its
// target (combat.go).
func (u *Unit) holds() bool {
	return u.combat.target != 0 && !u.combat.dry
}

// replans reports whether u, on a planned path, needs a fresh one.
func (u *Unit) replans() bool {
	return max(u.move.blocked, u.move.pressed) >= ReplanAfter && u.move.replans < MaxReplans
}

// pathKey is what a path search depends on, besides the body's nav mesh and where the units stand.
type pathKey struct {
	body  protocol.BodyID
	layer protocol.Layer
	goal  mathx.Vec3
	reach float64 // Order.reach
	size  float64 // roomFor
}

// pathJob is one search of findPaths: all units that go to one place.
type pathJob struct {
	goal   nav.Goal
	mesh   *nav.Mesh
	starts []nav.Start
	plan   *nav.Plan
}

// wayJob is one unit's way on the plan of a search.
type wayJob struct {
	u          *Unit
	job, start int
}

// pathScratch is findPaths' reusable state. found is only ever looked up,
// never ranged over.
type pathScratch struct {
	jobs  []pathJob
	ways  []wayJob
	found map[pathKey]int
}

// findPaths runs every path search this tick's movement will ask planPath for,
// before any unit moves. The searches only read
// the nav mesh and where the units stand, and a unit's own step cannot change
// another's search, so they can share the processor's cores: each writes its
// own slot, and the result is the same in whatever order they finish. An army given
// one order shares one search for each size of unit in it, from its goal outward, as
// Titans' flow fields do.
func (w *World) findPaths() {
	s := &w.paths
	s.jobs, s.ways = s.jobs[:0], s.ways[:0]
	clear(s.found)
	for _, u := range w.Units {
		if !u.steers() || u.move.planned && !u.replans() || !nav.Paths(moves(u.Def)) {
			continue
		}
		o := &u.Orders[0]
		b := w.Body(u.Body)
		if b == nil || b.Terrain == nil || b.Nav == nil || o.Body != u.Body {
			continue
		}
		g, ok := w.goalOf(u, b)
		if !ok {
			continue
		}
		k := pathKey{u.Body, g.Layer, g.At, g.Reach, g.Size}
		i, ok := s.found[k]
		if !ok {
			if s.found == nil {
				s.found = map[pathKey]int{}
			}
			i = len(s.jobs)
			s.found[k] = i
			s.jobs = append(s.jobs, pathJob{goal: g, mesh: b.Nav})
		}
		j := &s.jobs[i]
		s.ways = append(s.ways, wayJob{u, i, len(j.starts)})
		j.starts = append(j.starts, nav.Start{At: u.Pos.Norm(), Cell: u.Cell})
	}
	parallel(len(s.jobs), func(i int) {
		j := &s.jobs[i]
		j.plan = j.mesh.Plan(j.goal, j.starts)
	})
	parallel(len(s.ways), func(i int) {
		u, p := s.ways[i].u, s.jobs[s.ways[i].job].plan
		o := &u.Orders[0]
		way := p.Lane(s.ways[i].start, o.Side, o.Lanes)
		u.move.way = &way
	})
	for i := range s.jobs {
		s.jobs[i].plan.Release()
	}
}

// goalOf is where u's order sends it, ok = false if nowhere. Told to go onto a structure, or
// so close to one that it would stand in it, a unit stops next to it.
func (w *World) goalOf(u *Unit, b *Body) (g nav.Goal, ok bool) {
	o := &u.Orders[0]
	goal := o.Pos.Norm()
	if goal == (mathx.Vec3{}) {
		return g, false
	}
	cell := b.Terrain.CellAt(goal)
	if o.Within <= 0 && (o.Kind == OrderMove || o.Kind == OrderAttackMove) {
		for range 3 { // stepping away from one can lead to the next
			c := w.standsIn(u, b, goal)
			if c == nil {
				break
			}
			at := c.Pos.Norm()
			out := goal.ProjectOnPlane(at).Norm()
			if out == (mathx.Vec3{}) {
				if out = u.Pos.ProjectOnPlane(at).Norm(); out == (mathx.Vec3{}) {
					break
				}
			}
			next, _ := advance(at, out, (c.Def.Radius+u.Def.Radius+0.2)/b.Radius)
			to := b.Terrain.CellAt(next)
			if !b.Nav.Reachable(moves(u.Def), cell, to) {
				break
			}
			goal, cell = next, to
		}
	}
	return nav.Goal{Layer: moves(u.Def), At: goal, Cell: cell, Reach: o.reach(b, goal, cell), Size: roomFor(u, o.Group)}, true
}

// standsIn is the structure that u would stand in at dir, nil if none.
func (w *World) standsIn(u *Unit, b *Body, dir mathx.Vec3) *Unit {
	var buf [16]*Unit
	for _, s := range w.solidsNear(buf[:0], u, b, dir) {
		if inFootprint(u, s, b, dir) && !u.entering(s) {
			return s
		}
	}
	return nil
}

// roomFor is the room to each side, world units, that u looks for on its way between
// structures with group units going there: a crowd takes a wide street
// rather than a short one. In steps, so that units of about one size share a search.
func roomFor(u *Unit, group int) float64 {
	r := u.Def.Radius
	if wide := math.Sqrt(float64(group)) - crowdSmall; wide > 0 {
		r = max(r, min(crowdRoom, float64(r*(1+float64(crowdWidth*wide)))))
	}
	return float64(roomStep * math.Ceil(r/roomStep))
}

const (
	crowdSmall = 3.0  // a squad of its square walks in single file where it must
	crowdWidth = 0.15 // and each more of the root adds this share of a unit's radius
	crowdRoom  = 18.0 // to this at most
	roomStep   = 1.5
)

// reach is how close, as an angle, o has to get to cell to, the one goal is in: Within of
// goal itself. 0 = all the way.
func (o *Order) reach(b *Body, goal mathx.Vec3, to int32) float64 {
	if o.Within <= 0 {
		return 0
	}
	return max(0, o.Within/b.Radius-goal.AngleTo(b.Terrain.Cells[to]))
}

// parallel calls f(0) to f(n-1), spread over the processor's cores. f must not
// write anything another call reads. A panic in f comes out of parallel, as in
// a plain loop.
func parallel(n int, f func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		for i := range n {
			f(i)
		}
		return
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	var failed atomic.Value
	run := func() {
		defer func() {
			if v := recover(); v != nil {
				failed.CompareAndSwap(nil, fmt.Sprint(v))
			}
		}()
		for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
			f(i)
		}
	}
	for range workers - 1 {
		wg.Go(run)
	}
	run()
	wg.Wait()
	if v := failed.Load(); v != nil {
		panic(v)
	}
}

// planPath computes u's waypoints toward target for the current order. Called
// once per order. Land and naval units path over the body's nav mesh; if the
// target is reachable the final waypoint is the exact ordered point, otherwise
// the closest reachable cell. Air (and bodies without a nav mesh) go straight.
func (w *World) planPath(u *Unit, b *Body, target mathx.Vec3) {
	u.move.planned = true
	u.move.next = 0
	u.move.from = u.Pos.Norm()
	u.move.best, u.move.stall, u.move.after, u.move.pressed = 0, 0, 0, 0
	goal := target.Norm()
	if goal == (mathx.Vec3{}) {
		u.move.path = nil
		return
	}
	if b.Nav == nil || !nav.Paths(moves(u.Def)) {
		u.move.path = []mathx.Vec3{goal}
		return
	}
	atomic.AddUint64(&w.pathRequests, 1)
	way := u.move.way
	if u.move.way = nil; way == nil {
		g, _ := w.goalOf(u, b)
		p := b.Nav.Plan(g, []nav.Start{{At: u.Pos.Norm(), Cell: u.Cell}})
		one := p.Lane(0, u.Orders[0].Side, u.Orders[0].Lanes)
		p.Release()
		way = &one
	}
	path := way.Points
	u.move.path = path
	for i := 1; i < len(path); i++ {
		u.move.after += path[i-1].AngleTo(path[i])
	}
}

// popOrder removes the current order and resets movement state.
func (u *Unit) popOrder() {
	u.Orders = u.Orders[1:]
	u.dropStranded()
	u.move = moveState{}
}

// dropStranded drops the orders at the front that are for a body u is not on:
// it never got through the teleporter to them (teleport.go). A flight there is no
// such order.
func (u *Unit) dropStranded() {
	for len(u.Orders) > 0 && u.Orders[0].Body != 0 && u.Orders[0].Body != u.Body && u.Orders[0].Kind != OrderTransfer {
		u.Orders, u.move = u.Orders[1:], moveState{}
	}
	if len(u.Orders) == 0 {
		u.Orders = nil
	}
}

// short reports whether u walks to within reach of something (Order.Within) and
// isn't there yet. Next to a crowd is near enough for a move; for a builder it is
// one step too far from its site, and it would give the job up.
func (u *Unit) short(b *Body) bool {
	o := &u.Orders[0]
	return o.Within > 0 && surfaceDist(b, u.Pos, o.Pos) > o.Within+withinSlack
}

// steer moves u one tick along the segment from → target on body b (both
// planet-local directions), aiming Lookahead ahead on the segment.
// A final target must be reached within the def's ArriveDist (and the unit is placed on
// it); an intermediate waypoint counts as passed within waypointDist, without
// moving, so the caller can steer on to the next waypoint in the same tick.
func (w *World) steer(u *Unit, b *Body, from, target mathx.Vec3, final bool, group int) steerResult {
	cur := u.Pos.Norm()
	goal := target.Norm()
	if goal == (mathx.Vec3{}) {
		return steerArrived
	}
	radius := u.Pos.Len()
	remaining := float64(cur.AngleTo(goal) * radius) // surface distance
	// Progress toward the current target, for crowd handling: a unit pressed
	// against a crowd stops getting closer.
	if u.move.best == 0 || remaining < u.move.best-StallProgress {
		u.move.best, u.move.stall = remaining, 0
	} else if !u.turning() && u.ahead == 0 {
		u.move.stall++
	}
	stalled := u.move.stall >= StallTicks
	if !final {
		// Pass a waypoint when close, or when a crowd at it has stalled us
		// nearby (the next segment starts at the waypoint, so pure pursuit
		// pulls the unit back onto the planned line).
		if remaining <= cornerDist || remaining <= looksAhead && (remaining <= waypointDist(u) || (w.tick+uint64(u.ID))%lookEvery == 0) && u.cuts(b) ||
			stalled && remaining <= 3*waypointDist(u) {
			return steerArrived
		}
	} else if remaining <= arriveDist(u.Def) {
		w.place(u, b, goal, u.Forward)
		return steerArrived
	} else if u.turning() && remaining <= arriveDist(u.Def)+float64(circling*u.Def.Radius) {
		return steerArrived // a hull that slow to turn would circle the spot forever
	} else if u.Orders[0].Kind != OrderTeleport && remaining <= groupArriveDist(u, group) && (u.move.crowded && !flies(u.Layer) || stalled) && !u.short(b) {
		// The target is crowded: stop if touching a settled unit, or if the
		// crowd has stopped us making progress. Those that fly make way: one of them
		// goes on to the place it was given (flock.go).
		return steerArrived
	} else if u.move.crowded && u.move.stall >= PressGiveUp {
		// Pressed against settled units for a long time without getting
		// closer: the target is walled off by them (seen: a destroyer whose
		// target was ringed by parked ships just beyond its arrival radius).
		return steerArrived
	}

	// Desired heading: the great-circle direction toward the aim point on the
	// segment. Exactly antipodal, every direction is a great circle; keep the
	// current heading.
	fwd := u.Forward.ProjectOnPlane(cur).Norm()
	if fwd == (mathx.Vec3{}) {
		fwd = defaultForward(cur)
	}
	aim := pursuit(cur, from, goal, Lookahead/radius)
	want := aim.ProjectOnPlane(cur).Norm()
	if want == (mathx.Vec3{}) {
		want = fwd
	}
	fwd = u.turnHull(cur, fwd, want)

	// Speed falls off with heading error: full speed when facing the goal,
	// zero when facing more than 90° away (turn first, then go). A strafing
	// unit (A3, combat.go) is slower again when its body does not face where
	// it walks.
	top := u.Def.Speed
	if p := u.Orders[0].Pace; p > 0 {
		top = min(top, p)
	}
	if u.ahead > 0 && u.Orders[0].Kind == OrderAttackMove {
		k := u.waits()
		if top = float64(top * k); k < 0.5 {
			u.move.waited++
		}
	}
	speed := float64(top * math.Max(0, fwd.Dot(want)))
	if u.combat.facing != (mathx.Vec3{}) {
		speed = float64(speed * strafeSpeed(u.bodyFacing(cur), fwd))
	}
	left := -1.0
	if final && len(u.Orders) == 1 && u.Orders[0].Kind != OrderTeleport {
		left = remaining
	}
	speed = u.drive(speed, left)
	dist := math.Min(float64(speed*TickDT), remaining)
	if dist <= 0 {
		u.Forward = fwd
		return steerMoving
	}

	angle := dist / radius
	next, nextFwd := advance(cur, fwd, angle)
	if !w.passableStep(u, b, next) {
		return w.slideBlocked(u, b, cur, want, fwd, angle)
	}
	if o := w.solidHit(u, b, cur, next); o != nil {
		// Pressing into a structure (T18: structures are solid). A target
		// inside it (the final one, or a waypoint planned before the
		// structure was placed) is as reached as it gets; otherwise slide
		// along the footprint (solidSlide), keeping the heading turning
		// toward the target.
		u.move.pressed++
		if inFootprint(u, o, b, goal) {
			u.Forward = fwd
			return steerArrived
		}
		if u.move.stall >= PressGiveUp {
			u.Forward = fwd
			return steerGaveUp // walled in: paths only avoid structures when they can
		}
		if h := solidSlide(cur, o.Pos.Norm(), goal); h != (mathx.Vec3{}) {
			if n, _ := advance(cur, h, angle); w.passableStep(u, b, n) && w.solidHit(u, b, cur, n) == nil {
				u.move.blocked = 0
				w.place(u, b, n, fwd)
				return steerMoving
			}
		}
		// The slide is blocked too (another structure, a coastline): treat it
		// like terrain.
		return w.slideBlocked(u, b, cur, want, fwd, angle)
	}
	u.move.blocked = 0
	w.place(u, b, next, nextFwd)
	return steerMoving
}

// solidSlide is the tangent direction (at cur) in which a unit pressing into
// the structure at direction obst slides around it toward goal: along the
// footprint, on the side of the unit→structure axis that goal lies on (left
// when goal is dead ahead). Choosing by the goal, not by the heading, keeps the
// choice stable: sliding moves the unit further to that side, so the goal stays
// there until the unit is past. (Choosing by heading flipped every few ticks,
// because pure pursuit aims back at the planned line through the structure.)
// Zero if the unit is at the structure's center.
func solidSlide(cur, obst, goal mathx.Vec3) mathx.Vec3 {
	in := obst.ProjectOnPlane(cur).Norm()
	if in == (mathx.Vec3{}) {
		return in
	}
	left := cur.Cross(in) // in rotated +90° about up
	if cur.Dot(in.Cross(goal)) < 0 {
		return left.Neg()
	}
	return left
}

// slideBlocked handles a step blocked by impassable terrain (or by structures
// on every simpler way): slide along the boundary by trying headings
// increasingly far from the desired one (deterministic order), each of which
// must also keep out of structures. A slide moves the full step along the
// slide heading but keeps the unit's own heading turning toward the goal.
// Sliding still counts as blocked, so a unit stuck against a wall replans and
// eventually gives up instead of sliding forever.
func (w *World) slideBlocked(u *Unit, b *Body, cur, want, fwd mathx.Vec3, angle float64) steerResult {
	u.move.blocked++
	if u.move.blocked >= BlockedGiveUp {
		u.Forward = fwd
		return steerGaveUp
	}
	left := cur.Cross(want)
	coast, squeeze := false, mathx.Vec3{}
	for _, a := range slideAngles {
		h := want.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a)))
		next, _ := advance(cur, h, angle)
		if !w.passableStep(u, b, next) {
			coast = true
			continue
		}
		if w.solidHit(u, b, cur, next) == nil {
			w.place(u, b, next, fwd)
			return steerMoving
		}
		if squeeze == (mathx.Vec3{}) {
			squeeze = next
		}
	}
	if coast && squeeze != (mathx.Vec3{}) {
		// Pinned between a coastline and a structure: squeeze past the
		// structure (soft, as before T18). The AI builds against the coast,
		// and paths don't model unit size, so a hard footprint here could seal
		// a unit in for good (seen at factory exits in the sweep).
		w.place(u, b, squeeze, fwd)
		return steerMoving
	}
	u.Forward = fwd
	return steerMoving
}

// pursuit returns the point look radians ahead of cur's progress along the
// great-circle segment a → b, or b once that passes the end. If the segment is
// degenerate (a == b or antipodal) it returns b.
func pursuit(cur, a, b mathx.Vec3, look float64) mathx.Vec3 {
	// Tangent at a toward b. Its length is sin(angle a→b); near 0 (a ≈ b or
	// a ≈ −b) the direction is floating-point noise, so aim straight at b.
	t := b.ProjectOnPlane(a)
	if t.Len() < 1e-6 {
		return b
	}
	t = t.Norm()
	theta := a.AngleTo(b)
	s := mathx.Atan2(cur.Dot(t), cur.Dot(a)) // cur's progress angle along the segment
	s = mathx.Clamp(s, 0, theta) + look
	if s >= theta {
		return b
	}
	return a.Scale(mathx.Cos(s)).Add(t.Scale(mathx.Sin(s)))
}

// waypointDist is how close a unit must get to an intermediate waypoint before it looks every
// tick whether it can go on to the next: its own radius (at least its arrive distance), so it
// rounds corners instead of stopping on every waypoint.
func waypointDist(u *Unit) float64 { return math.Max(arriveDist(u.Def), u.Def.Radius) }

const (
	// cornerDist is how close to a waypoint a unit may turn off to the next one unseen. The
	// radius of a titan is far more than that: turning off so far out, it walked into the cliff
	// that its path led around, and dropped its order there.
	cornerDist = 3.0

	// looksAhead: this close to a waypoint a unit looks every lookEvery ticks whether it can go
	// straight to the one after it, so a crowd doesn't press for one point.
	looksAhead = 60.0
	lookEvery  = 8

	// circling is how close to its goal, in radii, a unit has to be to stop there while it is still turning hard.
	circling = 0.15
)

// cuts reports whether u can go straight to the waypoint after the one it steers to.
func (u *Unit) cuts(b *Body) bool {
	m := &u.move
	if b.Nav == nil || m.next+1 >= len(m.path) {
		return true
	}
	on := func(dir mathx.Vec3) nav.Start { return nav.Start{At: dir, Cell: b.Terrain.CellAt(dir)} }
	return b.Nav.Clear(moves(u.Def), nav.Start{At: u.Pos.Norm(), Cell: u.Cell}, on(m.path[m.next]), on(m.path[m.next+1]), u.Def.Radius)
}

// passableStep reports whether u may move into direction next. Air ignores
// terrain. A unit already on an impassable cell (e.g. spawned on the shore) may
// move anywhere, so it can walk out.
func (w *World) passableStep(u *Unit, b *Body, next mathx.Vec3) bool {
	if !nav.Paths(moves(u.Def)) || b.Nav == nil {
		return true
	}
	// Per-layer passability from the nav mesh: land units also stop at cliffs (T2).
	if !b.Nav.Passable(moves(u.Def), u.Cell) {
		return true
	}
	return b.Nav.Passable(moves(u.Def), b.Terrain.CellAtFrom(next, u.Cell))
}

// place puts u at direction dir on b, snapped to its layer's surface, with
// heading fwd (re-projected onto the tangent plane).
func (w *World) place(u *Unit, b *Body, dir, fwd mathx.Vec3) {
	u.settle(b, dir, u.Cell)
	if f := fwd.ProjectOnPlane(dir).Norm(); f != (mathx.Vec3{}) {
		u.Forward = f
	}
}

// turnToward rotates the tangent heading fwd toward want about the surface
// normal up by at most maxAngle radians. Both inputs are unit tangents at up.
// When want is exactly behind, it turns in a fixed direction (deterministic).
func turnToward(up, fwd, want mathx.Vec3, maxAngle float64) mathx.Vec3 {
	angle := fwd.AngleTo(want)
	if angle <= maxAngle {
		return want
	}
	// Signed rotation about up: positive when want is counter-clockwise of fwd.
	side := up.Dot(fwd.Cross(want))
	sign := 1.0
	if side < 0 {
		sign = -1
	}
	left := up.Cross(fwd) // fwd rotated +90° about up
	a := float64(sign * maxAngle)
	return fwd.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a))).Norm()
}

// advance moves the unit direction cur along the great circle with tangent
// fwd by angle radians, returning the new direction and the parallel-
// transported heading there.
func advance(cur, fwd mathx.Vec3, angle float64) (mathx.Vec3, mathx.Vec3) {
	c, s := mathx.Cos(angle), mathx.Sin(angle)
	next := cur.Scale(c).Add(fwd.Scale(s)).Norm()
	nextFwd := fwd.Scale(c).Sub(cur.Scale(s)).Norm()
	return next, nextFwd
}
