package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Patrol (G14). A unit with an OrderPatrol wanders inside the circle
// (Pos, Radius) on its body: whenever the patrol is its current order, it
// picks a random waypoint inside the circle and inserts an attack-move leg
// to it in front of the patrol. The leg is an ordinary OrderAttackMove, so
// the unit engages enemies on the way exactly like attack-move (combat.go:
// hold while it has a target, sight engagements, leash). When the leg ends
// (arrived, gave up, or unreachable) the patrol is current again and picks
// the next waypoint. The patrol itself never completes.
//
// Several patrols in a row are a route, as in Titans: with each leg the one it is
// for goes behind the others, so a unit visits their circles in turn, from the
// last back to the first.
//
// Waypoints are deterministic and independent of the shared world RNG: the
// k-th waypoint of a patrol is a hash of the world seed, the unit's ID and
// k (Order.Leg), so nothing else's random draws shift when units patrol.
//
// Factories accept CmdPatrol as a patrol rally point (Unit.RallyRadius):
// each new unit gets the patrol order (build.go, spawnFromFactory).

const (
	// PatrolPickInterval: a unit whose patrol is current picks its next
	// waypoint on ticks where (tick + ID) % PatrolPickInterval == 0, so a
	// leg that ends at once (unreachable) can't plan a path every tick. It
	// is also a short natural pause between legs (at most 0.2 s).
	PatrolPickInterval = 4
	// PatrolMaxRadiusFactor caps a patrol radius at this × the body radius: the
	// whole planet. From patrolFlat × it on waypoints are spread over the circle as
	// the cap of a sphere that it is, and not as over a disc.
	PatrolMaxRadiusFactor = math.Pi
	patrolFlat            = 1.0
	// patrolTries is how many candidate waypoints a pick tries before it
	// settles for the center: land and naval units skip points they can't
	// stand on or reach (another nav component).
	patrolTries = 6
)

// applyPatrol handles CmdPatrol for u: a patrol order for a mobile unit, or
// a patrol rally point for a factory. Radius <= 0 is rejected (a factory
// with Pos zero clears its rally point, as with CmdSetRally).
func (w *World) applyPatrol(u *Unit, c protocol.Command, mobile bool) {
	b := w.Body(c.Body)
	if b == nil {
		return
	}
	if u.Def.Kind == protocol.DefStructure && len(u.Def.Builds) > 0 {
		if c.Body != u.Body || u.Def.Holds > 0 {
			return
		}
		if c.Radius > 0 || c.Pos == (mathx.Vec3{}) {
			u.addStop(Order{Kind: OrderPatrol, Body: u.Body, Pos: c.Pos, Radius: clampPatrolRadius(b, c.Radius), Group: 1}, c.Append) // stops.go
		}
		return
	}
	if !mobile || c.Radius <= 0 || c.Pos == (mathx.Vec3{}) || !w.reach(u, c.Body, &c.Append, 1) {
		return
	}
	o := Order{Kind: OrderPatrol, Body: c.Body, Pos: c.Pos, Radius: clampPatrolRadius(b, c.Radius), Group: 1}
	if c.Append && len(u.Orders) < maxOrders && u.lengthenRoute(o) {
		return
	}
	u.addOrder(o, c.Append)
}

// lengthenRoute makes o the last stop of the route that u's orders end with. The
// unit may be halfway round: that is behind the stop which was the last one, and
// not behind the one it has just been to.
func (u *Unit) lengthenRoute(o Order) bool {
	last := -1
	for i := len(u.Orders) - 1; i >= 0 && u.Orders[i].Kind == OrderPatrol && u.Orders[i].Body == o.Body; i-- {
		if last < 0 || u.Orders[i].Stop > u.Orders[last].Stop {
			last = i
		}
	}
	if last < 0 {
		return false
	}
	o.Stop = u.Orders[last].Stop + 1
	u.Orders = slices.Insert(u.Orders, last+1, o)
	return true
}

func clampPatrolRadius(b *Body, r float64) float64 {
	return math.Min(r, float64(PatrolMaxRadiusFactor*b.Radius))
}

// patrolLeg reports whether o is an attack-move leg a patrol inserted.
func (o Order) patrolLeg() bool { return o.Kind == OrderAttackMove && o.Radius > 0 }

// updatePatrol inserts the next attack-move leg for every unit whose current
// order is a patrol, in unit-ID order.
func (w *World) updatePatrol() {
	for _, u := range w.Units {
		if len(u.Orders) == 0 || u.Orders[0].Kind != OrderPatrol || u.Def.Speed <= 0 || u.InTransit() {
			continue
		}
		if (w.tick+uint64(u.ID))%PatrolPickInterval != 0 {
			continue
		}
		p := &u.Orders[0]
		b := w.Body(p.Body)
		if b == nil || b.Terrain == nil || p.Body != u.Body {
			u.popOrder()
			continue
		}
		dest := w.patrolWaypoint(u, b, p)
		leg := Order{Kind: OrderAttackMove, Body: p.Body, Pos: dest, Group: 1, Radius: p.Radius}
		if n := u.route(); n > 1 {
			here := u.Orders[0]
			copy(u.Orders, u.Orders[1:n])
			u.Orders[n-1] = here
		}
		u.Orders = append([]Order{leg}, u.Orders...)
		u.move = moveState{} // the current order changed
	}
}

// route is how many patrols on one planet u's orders begin with.
func (u *Unit) route() int {
	n := 0
	for n < len(u.Orders) && u.Orders[n].Kind == OrderPatrol && u.Orders[n].Body == u.Body {
		n++
	}
	return n
}

// patrolWaypoint picks the next waypoint of patrol p for u (advancing p.Leg):
// the first of up to patrolTries hashed points inside the circle that u's
// layer can stand on and reach, else the circle's center. Points are uniform
// over the circle's area.
func (w *World) patrolWaypoint(u *Unit, b *Body, p *Order) mathx.Vec3 {
	center := p.Pos.Norm()
	for range patrolTries {
		pt := patrolPoint(w.cfg.Seed, u.ID, p.Leg, center, p.Radius, b.Radius)
		p.Leg++
		if w.patrolReachable(u, b, pt) {
			return pt.Scale(b.Radius)
		}
	}
	return p.Pos
}

// patrolReachable reports whether u's layer can stand at direction dir and
// reach it from u's cell (same nav component). Air and orbital always can.
func (w *World) patrolReachable(u *Unit, b *Body, dir mathx.Vec3) bool {
	if !passableFor(b, moves(u.Def), dir) {
		return false
	}
	if b.Nav == nil {
		return true
	}
	cell := b.Terrain.CellAt(dir)
	if !b.Nav.Passable(moves(u.Def), cell) {
		return false
	}
	return b.Nav.Component(moves(u.Def), cell) == b.Nav.Component(moves(u.Def), u.Cell)
}

// patrolPoint returns the leg-th waypoint direction (unit length) for unit
// id patrolling the circle of surface radius radius around the unit
// direction center on a body of radius bodyR. Pure: a hash of seed, id and
// leg. The point is uniform over the circle's area (distance = radius ×
// sqrt(u)).
func patrolPoint(seed uint64, id protocol.EntityID, leg uint32, center mathx.Vec3, radius, bodyR float64) mathx.Vec3 {
	h := splitmix64(seed ^ uint64(id)<<32 ^ uint64(leg) ^ 0x9A7801C0FFEE)
	u1 := float64(h>>11) / (1 << 53)
	u2 := float64(splitmix64(h)>>11) / (1 << 53)
	theta := float64(2 * math.Pi * u1)
	dist := float64(radius * math.Sqrt(u2))
	if radius > patrolFlat*bodyR {
		dist = float64(mathx.Acos(mathx.Clamp(1-float64(u2*(1-mathx.Cos(radius/bodyR))), -1, 1)) * bodyR)
	}
	e1 := center.AnyPerp()
	e2 := center.Cross(e1)
	heading := e1.Scale(mathx.Cos(theta)).Add(e2.Scale(mathx.Sin(theta)))
	dir, _ := advance(center, heading, dist/bodyR)
	return dir
}
