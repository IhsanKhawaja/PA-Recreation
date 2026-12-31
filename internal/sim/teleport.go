package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Teleporters, as in Planetary Annihilation. CmdLink pairs two of a player's
// teleporters, on the same body or on two. Land units walk into one and come
// out of the other. Each has one link at a time.
//
// A pair uses EnergyUse at both ends from the moment both are finished. It is
// open while the owner's energy covers all of its demand; units wait in front
// of it otherwise. One that the owner's income couldn't run on its own stays
// off and takes nothing, like a radar.
//
// Units use it with CmdTeleport, or by themselves: a move, attack-move, patrol,
// attack or build order on another body goes through the nearest pairs that lead
// there, their own and their allies' (reach). Who walks into a teleporter
// comes out at the other end, whoever built it: an enemy's takes them too, but
// only on an order of its own. An end in orbit (the Corona) is a way out only: what goes in at
// the other end comes out on the ground below it. Either way it is an OrderTeleport with the orders for the other
// side behind it.

const (
	// TeleportSupply is the share of the owner's energy demand that has to be
	// covered for its teleporters to work (PA's energy_efficiency_requirement
	// is 1; this leaves room for rounding).
	TeleportSupply = 0.999

	// gateReach is how close to the middle of a teleporter a unit has to get,
	// as a share of the teleporter's radius. Half its own radius comes on top.
	gateReach = 0.7

	// gateGap is how many ticks a teleporter needs after a unit, per unit of
	// its radius: small units go through faster than big ones.
	gateGap = 0.5

	// gateClear is how far from the pad units without further orders stop, so
	// that the next ones get out.
	gateClear = 12.0
)

// gateState is a teleporter's state.
type gateState struct {
	link protocol.EntityID // the other end, 0 = none; its link is always this one
	busy int32             // ticks until the next unit can go in
	out  uint32            // units that came out here, to spread them
	open bool              // units can go in; worked out every tick (updateGates), so not hashed
}

func (g *gateState) hashInto(u64 func(uint64)) {
	if *g == (gateState{}) {
		return
	}
	u64(uint64(g.link)<<32 | uint64(uint32(g.busy)))
	u64(uint64(g.out))
}

// linkGate handles CmdLink for teleporter u.
func (w *World) linkGate(u *Unit, target protocol.EntityID) {
	if !u.Def.Teleporter {
		return
	}
	t := w.Unit(target)
	if target != 0 && t != u && (t == nil || t.Owner != u.Owner || !t.Def.Teleporter || t.Health <= 0) {
		return
	}
	if t != nil && t != u && t.Layer == protocol.LayerOrbital && u.Layer == protocol.LayerOrbital {
		return // nobody could go in
	}
	if target != 0 && u.gate.link == target {
		return
	}
	w.gatesKnown = false
	w.unlinkGate(u)
	if t == nil || t == u {
		return
	}
	w.unlinkGate(t)
	u.gate.link, t.gate.link = t.ID, u.ID
}

func (w *World) unlinkGate(u *Unit) {
	if o := w.Unit(u.gate.link); o != nil {
		o.gate.link, o.gate.open = 0, false
	}
	u.gate.link, u.gate.open = 0, false
}

// paired reports whether u is one end of a finished pair of teleporters, both switched on.
func (w *World) paired(u *Unit) bool {
	o := w.Unit(u.gate.link)
	return o != nil && u.Built >= 1 && o.Built >= 1 && !u.off && !o.off
}

// updateGates works out which teleporters are open this tick, before anybody
// moves.
func (w *World) updateGates() {
	for _, u := range w.Units {
		if !u.Def.Teleporter {
			continue
		}
		if u.gate.busy > 0 {
			u.gate.busy--
		}
		p := w.player(u.Owner)
		u.gate.open = w.paired(u) && w.outFrom(u) && w.outFrom(w.Unit(u.gate.link)) && p != nil && p.powers(u.Def) && (!p.effSet || p.Eff.EnergyEff >= TeleportSupply)
	}
}

// outFrom reports whether units can come out at teleporter u: one in orbit has
// to be over land and not on its way to another planet.
func (w *World) outFrom(u *Unit) bool {
	b := w.Body(u.Body)
	return u.Layer != protocol.LayerOrbital || b != nil && b.Terrain != nil && !u.InTransit() && setDownAt(b, u.Pos.Norm())
}

// entrance reports whether units can go in at g.
func (g *Unit) entrance() bool { return g.gate.link != 0 && g.Layer != protocol.LayerOrbital }

// entering reports whether u is on its way into teleporter g and can walk in:
// g is no obstacle to it.
func (u *Unit) entering(g *Unit) bool {
	return g.gate.open && len(u.Orders) > 0 && u.Orders[0].Kind == OrderTeleport && u.Orders[0].Target == g.ID
}

// updateTeleports sends the units that have reached an open teleporter through
// it, in unit-ID order. It runs after movement.
func (w *World) updateTeleports() {
	for _, u := range w.Units {
		if len(u.Orders) == 0 || u.Orders[0].Kind != OrderTeleport || u.Health <= 0 {
			continue
		}
		g := w.Unit(u.Orders[0].Target)
		if g == nil || g.Body != u.Body || !g.entrance() {
			u.cutOrders(0)
			continue
		}
		if !g.gate.open || g.gate.busy > 0 || surfaceDist(w.Body(g.Body), u.Pos, g.Pos) > float64(gateReach*g.Def.Radius)+u.Def.Radius/2 {
			continue
		}
		w.pass(u, g, w.Unit(g.gate.link))
	}
}

// pass moves u from teleporter g to its other end to. It comes out facing its
// next order, on the side of the gate that is closer to it, and without one
// walks clear of the pad.
func (w *World) pass(u, g, to *Unit) {
	b := w.Body(to.Body)
	o := u.Orders[0]
	u.Body = to.Body
	u.popOrder() // and what was meant for somewhere else, if the link has been changed
	up := to.Pos.Norm()
	fwd := to.Forward.ProjectOnPlane(up).Norm()
	if len(u.Orders) > 0 {
		next := u.Orders[0].Pos
		if t := w.Unit(u.Orders[0].Target); t != nil && t.Body == to.Body {
			next = t.Pos
		}
		if next.Sub(to.Pos).Dot(fwd) < 0 {
			fwd = fwd.Neg()
		}
	}
	left := up.Cross(fwd)
	dir, out := up, fwd
	for k := range uint32(3) { // straight ahead, or a little to one side, one after the other
		a := float64(0.6 * float64((to.gate.out+k)%3))
		if a > 1 {
			a = -0.6
		}
		h := fwd.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a)))
		d, f := advance(up, h, float64(to.Def.Radius*0.6)/b.Radius)
		if b.Nav == nil || b.Nav.Passable(moves(u.Def), b.Terrain.CellAt(d)) {
			dir, out = d, f
			break
		}
	}
	gap := int32(math.Ceil(float64(u.Def.Radius * gateGap)))
	g.gate.busy = gap
	to.gate.out++
	c := u.combat
	u.combat = combatState{cooldown: c.cooldown, burst: c.burst, special: c.special, second: gunState{cooldown: c.second.cooldown}}
	u.Forward = out
	u.settle(b, dir, -1)
	if len(u.Orders) == 0 {
		far := to.Def.Radius + gateClear + float64(2*groupArriveDist(u, o.Group))
		d, _ := advance(up, fwd, float64(math.Min(far, float64(b.Radius*0.5)))/b.Radius)
		u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: to.Body, Pos: d.Scale(b.Radius), Group: o.Group})
	}
}

// cutOrders drops u's orders from the i-th on.
func (u *Unit) cutOrders(i int) {
	u.Orders = u.Orders[:i]
	if i == 0 {
		u.Orders = nil
		u.move = moveState{}
		u.build.forgetOrder()
	}
}

// walks reports whether u can use teleporters.
func (u *Unit) walks() bool {
	return u.Def.Speed > 0 && u.Def.Kind == protocol.DefUnit && u.Def.Layer == protocol.LayerLand
}

// orderTeleport handles CmdTeleport for u.
func (w *World) orderTeleport(u *Unit, c protocol.Command) {
	g := w.Unit(c.Target)
	if g == nil || g.gate.link == 0 || !u.walks() || !w.unitVisibleTo(u.Owner, g) {
		return
	}
	if far := w.Unit(g.gate.link); far != nil && w.allied(g.Owner, u.Owner) && far.Body == u.Body && (g.Body != u.Body && !c.Append || !g.entrance()) {
		g = far // clicked at its other end: go there
	}
	body, pos := u.Body, u.Pos
	if c.Append {
		body, pos = w.endOf(u)
	}
	if g.Body == body && g.entrance() && w.walkable(moves(u.Def), body, pos, g.Pos) {
		u.addOrder(teleportOrder(g, len(c.Units)), c.Append)
	}
}

func teleportOrder(g *Unit, group int) Order {
	return Order{Kind: OrderTeleport, Body: g.Body, Pos: g.Pos, Target: g.ID, Group: group}
}

// endOf is where u's orders leave it: the body, and the last place named on it.
// Body 0 means nobody can tell.
func (w *World) endOf(u *Unit) (protocol.BodyID, mathx.Vec3) {
	body, pos := u.Body, u.Pos
	for _, o := range u.Orders {
		switch {
		case o.Kind == OrderTeleport:
			g := w.Unit(o.Target)
			if g == nil {
				return 0, pos
			}
			to := w.Unit(g.gate.link)
			if to == nil {
				return 0, pos
			}
			body, pos = to.Body, to.Pos
		case o.Kind == OrderTransfer:
			body, pos = o.Body, o.Pos.Scale(w.Body(o.Body).Radius)
		case o.Body == body && o.Pos != (mathx.Vec3{}):
			pos = o.Pos
		}
	}
	return body, pos
}

// walkable reports whether a unit of layer can walk from one planet-local point
// to the other. Water and cliffs in between can make that impossible.
func (w *World) walkable(layer protocol.Layer, body protocol.BodyID, from, to mathx.Vec3) bool {
	b := w.Body(body)
	if b == nil || b.Terrain == nil {
		return false
	}
	if b.Nav == nil || !nav.Paths(layer) {
		return true
	}
	return b.Nav.Component(layer, b.Terrain.CellAt(from.Norm())) == b.Nav.Component(layer, b.Terrain.CellAt(to.Norm()))
}

// reach gets u to body to, for an order there that comes next: nothing to do if
// its orders leave it there already, else it adds the walks through the
// teleporters on the way and sets *appendIt, so that the order lands behind
// them. It reports false, and changes nothing, if there is no way.
func (w *World) reach(u *Unit, to protocol.BodyID, appendIt *bool, group int) bool {
	body, pos := u.Body, u.Pos
	if *appendIt {
		body, pos = w.endOf(u)
	}
	if body == to || body == 0 || !u.walks() {
		return body == to
	}
	if !w.gatesKnown {
		w.gatesKnown, w.linkedGates = true, w.linkedGates[:0]
		for _, g := range w.Units {
			if g.Def.Teleporter && w.allied(g.Owner, u.Owner) && g.gate.link != 0 {
				w.linkedGates = append(w.linkedGates, g)
			}
		}
	}
	if len(w.linkedGates) == 0 {
		return false
	}
	// Breadth first over the bodies; at most MaxBodies of them.
	type stop struct {
		body protocol.BodyID
		pos  mathx.Vec3
		from int   // index of the stop before
		gate *Unit // teleporter taken there
	}
	stops := []stop{{body: body, pos: pos, from: -1}}
	for i := 0; i < len(stops); i++ {
		s := stops[i]
		if s.body == to {
			var way []*Unit
			for k := i; stops[k].gate != nil; k = stops[k].from {
				way = append(way, stops[k].gate)
			}
			for k := len(way) - 1; k >= 0; k-- {
				u.addOrder(teleportOrder(way[k], group), *appendIt)
				*appendIt = true
			}
			return true
		}
		for _, next := range w.Bodies {
			seen := false
			for _, t := range stops {
				seen = seen || t.body == next.ID
			}
			if seen {
				continue
			}
			var best *Unit
			for _, g := range w.linkedGates {
				if g.Body != s.body || !g.entrance() {
					continue
				}
				if o := w.Unit(g.gate.link); o == nil || o.Body != next.ID {
					continue
				}
				if (best == nil || g.Pos.Sub(s.pos).LenSq() < best.Pos.Sub(s.pos).LenSq()) && w.walkable(moves(u.Def), s.body, s.pos, g.Pos) {
					best = g
				}
			}
			if best != nil {
				stops = append(stops, stop{next.ID, w.Unit(best.gate.link).Pos, i, best})
			}
		}
	}
	return false
}
