package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Standing orders of a factory, with Titans' rules: what it makes gets them on
// the way out, one after the other. The first is the rally point (CmdSetRally),
// a place to attack (CmdSetRally with Count 1), a patrol (CmdPatrol) or an own
// unit or building to stay with and help (CmdSetRally with a Target); Append
// adds the next. Unit.Rally and RallyRadius are the first one's.

// maxStops is how many a factory remembers.
const maxStops = 50

// orderRally handles CmdSetRally for factory u.
func (w *World) orderRally(u *Unit, c protocol.Command) {
	if c.Target != 0 {
		if t := w.Unit(c.Target); t != nil && t != u && t.Owner == u.Owner && t.Body == u.Body && !t.InTransit() {
			u.addStop(Order{Kind: OrderFollow, Body: u.Body, Pos: t.Pos, Target: t.ID, Group: 1}, c.Append)
		}
		return
	}
	if c.Body != u.Body {
		return
	}
	o := Order{Kind: OrderMove, Body: u.Body, Pos: c.Pos, Group: rallyGroup}
	if c.Count == 1 {
		o.Kind = OrderAttackMove
	}
	u.addStop(o, c.Append)
}

// addStop puts o behind factory u's standing orders, or in their place. One
// without a place and a target takes them all away.
func (u *Unit) addStop(o Order, appendIt bool) {
	if o.Pos == (mathx.Vec3{}) {
		if !appendIt {
			u.stops = nil
			u.firstStop()
		}
		return
	}
	if !appendIt {
		u.stops = nil
	} else if len(u.stops) == 0 && u.Rally != (mathx.Vec3{}) {
		u.stops = u.standing()
	}
	if len(u.stops) < maxStops {
		u.stops = append(u.stops, o)
	}
	u.firstStop()
}

// firstStop brings Rally and RallyRadius up to date.
func (u *Unit) firstStop() {
	u.Rally, u.RallyRadius = mathx.Vec3{}, 0
	if len(u.stops) > 0 {
		u.Rally = u.stops[0].Pos
		if u.stops[0].Kind == OrderPatrol {
			u.RallyRadius = u.stops[0].Radius
		}
	}
}

// standing is factory f's standing orders: stops, or what a bare Rally means.
func (f *Unit) standing() []Order {
	switch {
	case len(f.stops) > 0 || f.Rally == (mathx.Vec3{}):
		return f.stops
	case f.RallyRadius > 0:
		return []Order{{Kind: OrderPatrol, Body: f.Body, Pos: f.Rally, Radius: f.RallyRadius, Group: 1}}
	}
	return []Order{{Kind: OrderMove, Body: f.Body, Pos: f.Rally, Group: rallyGroup}}
}

// dropLostStops forgets whom factory f's units were to stay with once they are
// gone, and keeps the places of the others up to date.
func (w *World) dropLostStops(f *Unit) {
	if !slices.ContainsFunc(f.stops, func(o Order) bool { return o.Target != 0 }) {
		return
	}
	f.stops = slices.DeleteFunc(f.stops, func(o Order) bool {
		t := w.Unit(o.Target)
		return o.Target != 0 && (t == nil || t.Body != f.Body || t.InTransit())
	})
	for i := range f.stops {
		if t := w.Unit(f.stops[i].Target); t != nil {
			f.stops[i].Pos = t.Pos
		}
	}
	f.firstStop()
}

// waitingRoom is where a new unit of d from factory f, which comes out at
// dir, ends up (rally.go): zero = nowhere in particular.
func (w *World) waitingRoom(f *Unit, d *defs.Def, dir mathx.Vec3) mathx.Vec3 {
	all := f.standing()
	if len(all) == 0 {
		return w.exitSpot(f, d, dir)
	}
	switch last := &all[len(all)-1]; last.Kind {
	case OrderMove, OrderAttackMove:
		return w.rallySpot(f, d, last.Pos)
	}
	return mathx.Vec3{}
}

// sendOff gives unit u, just made by factory f, its orders; spot is waitingRoom's.
func (w *World) sendOff(u, f *Unit, spot mathx.Vec3) {
	all := f.standing()
	if len(all) == 0 && spot != (mathx.Vec3{}) {
		u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: f.Body, Pos: spot, Group: rallyGroup})
	}
	if u.Def.Speed <= 0 {
		return
	}
	for i, o := range all {
		switch {
		case o.Target != 0:
			w.stayWith(u, w.Unit(o.Target), i > 0)
			continue
		case i == len(all)-1 && spot != (mathx.Vec3{}):
			o.Pos = spot
		}
		if o.Kind != OrderPatrol || !u.lengthenRoute(o) {
			u.Orders = append(u.Orders, o)
		}
	}
}

// stayWith is u's order for a standing one with target t: a builder helps with a
// building, everybody else follows what moves, or goes there.
func (w *World) stayWith(u, t *Unit, appendIt bool) {
	if t == nil {
		return
	}
	n := len(u.Orders)
	if t.Def.Kind == protocol.DefStructure {
		if w.startAssist(u, protocol.Command{Target: t.ID, Append: appendIt, Units: []protocol.EntityID{u.ID}}); len(u.Orders) == n {
			u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: t.Body, Pos: w.rallySpot(u, u.Def, t.Pos), Group: rallyGroup})
		}
		return
	}
	u.Orders = append(u.Orders, Order{Kind: OrderFollow, Body: t.Body, Target: t.ID, Group: 1})
}

// stopStates is factory f's standing orders for the snapshot.
func (w *World) stopStates(f *Unit) []protocol.OrderState {
	if f.Rally == (mathx.Vec3{}) || f.Def.Holds > 0 {
		return nil
	}
	var out []protocol.OrderState
	for _, o := range f.standing() {
		st := protocol.OrderState{Kind: orderKinds[o.Kind], Body: o.Body, Pos: o.Pos, Radius: o.Radius}
		if t := w.Unit(o.Target); o.Target != 0 {
			if t == nil || t.Body != f.Body {
				continue
			}
			st.Target, st.Pos = t.ID, t.Pos
		}
		out = append(out, st)
	}
	return out
}
