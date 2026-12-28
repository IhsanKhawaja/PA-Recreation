package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The orbital transport (Planetary Annihilation's Astraeus) carries one land
// unit (Def.Carries). CmdLoad sends it over an own unit to pick it up, CmdUnload
// over a point to set it down, and CmdTransfer to another body, where it sets
// down what it has at the point named and stays in orbit.
//
// What it carries stays in World.Units with aboard set. It is on no body, like
// a unit in transit: it does nothing, nothing can target it, and it takes no
// orders. It goes down with the transport.

// loadReach is how close, over the ground, a transport has to be to a unit to
// pick it up, and to a point to set one down.
const loadReach = 6.0

// canCarry reports whether transport u can pick up t.
func canCarry(u, t *Unit) bool {
	return u.Def.Carries && u.Built >= 1 && u.cargo == 0 && t != nil && t != u && t.Owner == u.Owner && t.Health > 0 && t.walks() && t.Body == u.Body && t.Body != 0
}

// orderLoad handles CmdLoad for u.
func (w *World) orderLoad(u *Unit, c protocol.Command) {
	if t := w.Unit(c.Target); canCarry(u, t) {
		u.addOrder(Order{Kind: OrderLoad, Body: u.Body, Pos: t.Pos, Target: t.ID, Group: 1}, c.Append)
	}
}

// orderUnload handles CmdUnload for u.
func (w *World) orderUnload(u *Unit, c protocol.Command) {
	b := w.Body(c.Body)
	if !u.Def.Carries || b == nil || b.Terrain == nil || c.Body != u.Body || c.Pos == (mathx.Vec3{}) {
		return
	}
	loads := u.cargo != 0
	for _, o := range u.Orders {
		loads = loads || c.Append && o.Kind == OrderLoad
	}
	if dir := c.Pos.Norm(); loads && setDownAt(b, dir) {
		u.addOrder(Order{Kind: OrderUnload, Body: u.Body, Pos: dir.Scale(b.Radius), Group: 1}, c.Append)
	}
}

// setDownAt reports whether a land unit can stand at direction dir on b.
func setDownAt(b *Body, dir mathx.Vec3) bool {
	if b.Nav != nil {
		return b.Nav.Passable(protocol.LayerLand, b.Terrain.CellAt(dir))
	}
	return !b.Terrain.WaterAt(dir)
}

// updateTransports loads and unloads the transports that have arrived where
// they were sent to, and takes along what they carry. It runs after movement.
func (w *World) updateTransports() {
	for _, u := range w.Units {
		if !u.Def.Carries || u.Health <= 0 {
			continue
		}
		if len(u.Orders) > 0 {
			o := &u.Orders[0]
			switch o.Kind {
			case OrderLoad:
				t := w.Unit(o.Target)
				if !canCarry(u, t) {
					u.popOrder()
					break
				}
				if o.Pos.Sub(t.Pos).LenSq() > 1 { // it walks: keep after it
					o.Pos, u.move = t.Pos, moveState{}
				}
				if surfaceDist(w.Body(u.Body), u.Pos, t.Pos) <= loadReach {
					u.popOrder()
					t.clearOrders()
					t.combat = combatState{cooldown: t.combat.cooldown}
					u.cargo, t.aboard, t.Body = t.ID, u.ID, 0
				}
			case OrderUnload:
				if u.cargo == 0 {
					u.popOrder()
				} else if surfaceDist(w.Body(u.Body), u.Pos, o.Pos) <= loadReach {
					w.setDown(u, o.Pos.Norm())
					u.popOrder()
				}
			}
		}
		if t := w.Unit(u.cargo); t != nil {
			t.Pos, t.Forward = u.Pos, u.Forward
			if b := w.Body(u.Body); b != nil {
				t.Pos = b.Pos.Add(u.Pos)
			}
		}
	}
}

// setDown puts what u carries on the ground at dir, or as close to it as there
// is room to stand.
func (w *World) setDown(u *Unit, dir mathx.Vec3) {
	b, t := w.Body(u.Body), w.Unit(u.cargo)
	u.cargo = 0
	if t == nil {
		return
	}
	if !setDownAt(b, dir) {
		best := math.Inf(-1)
		at := dir
		for i, c := range b.Terrain.Cells {
			if d := c.Dot(at); d > best && (b.Nav == nil && !b.Terrain.Water[i] || b.Nav != nil && b.Nav.Passable(protocol.LayerLand, int32(i))) {
				best, dir = d, c
			}
		}
	}
	t.aboard, t.Body = 0, u.Body
	r, cell := surfaceRadius(b, t.Layer, dir, -1, 0)
	t.Pos, t.Cell, t.Forward = dir.Scale(r), cell, defaultForward(dir)
}

// loseCargo takes what the transports that died this tick carried with them. It
// runs right before removeDead.
func (w *World) loseCargo() {
	for _, u := range w.Units {
		if u.cargo != 0 && u.Health <= 0 {
			if t := w.Unit(u.cargo); t != nil {
				t.Health, t.combat.killedBy = 0, u.combat.killedBy
			}
		}
	}
}

// loading reports whether a transport is on its way to pick up t.
func (w *World) loading(t *Unit) bool {
	return slices.ContainsFunc(w.Units, func(u *Unit) bool {
		return len(u.Orders) > 0 && u.Orders[0].Kind == OrderLoad && u.Orders[0].Target == t.ID
	})
}
