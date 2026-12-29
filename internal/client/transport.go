package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Transport orders, for those in orbit and the Stork. No new key. With transports selected, a right-click
// on an own land unit has them pick it up (several take the ones next to it as
// well), one on the ground has them set down what they carry, and one on
// another body flies there and sets it down there (transfer.go). A plain move
// (Q) keeps the load aboard.

// loadWithin is how far from the unit clicked the other transports of a group
// look for something to pick up.
const loadWithin = 120.0

// willCarry reports whether transport u has a load once it has done its orders
// (queued) or now.
func willCarry(u *protocol.UnitState, queued bool) bool {
	if queued {
		for _, o := range slices.Backward(u.OrderQueue) {
			switch o.Kind {
			case protocol.OrderLoad:
				return true
			case protocol.OrderUnload:
				return false
			}
		}
	}
	return u.Cargo != 0
}

// transports returns the selected finished transports on body that carry
// something (loaded) or nothing, after their orders so far if queued.
func transports(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID, loaded, queued bool) selection {
	var out selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].Carries > 0 && u.Built >= 1 && u.Body == body && body != 0 && willCarry(u, queued) == loaded {
			out = append(out, u.ID)
		}
	})
	return out
}

// loadCommands is what a right-click on own unit h means with empty transports
// selected: each picks one up, h first and then the closest fighting units next to it. nil if it
// can't be carried or no transport is free.
func loadCommands(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, h *protocol.UnitState, appendIt bool) []protocol.Command {
	free := transports(sel, units, catalog, h.Body, false, appendIt)
	if len(free) == 0 {
		return nil
	}
	lifts := math.Inf(1)
	forSelected(free, units, func(u *protocol.UnitState) { lifts = min(lifts, catalog[u.Def].Carries) })
	fits := func(u *protocol.UnitState) bool {
		d := catalog[u.Def]
		return u.Owner == player && u.Built >= 1 && d.Kind == protocol.DefUnit && u.Layer == protocol.LayerLand && u.Body == h.Body && d.Radius <= lifts
	}
	if !fits(h) {
		return nil
	}
	var near []*protocol.UnitState
	for i := range units {
		// Nobody has their commander or a builder flown off by a click on something else.
		if u := &units[i]; fits(u) && (u.ID == h.ID || len(free) > 1 && catalog[u.Def].BuildRate <= 0 && u.Pos.Sub(h.Pos).LenSq() <= loadWithin*loadWithin) {
			near = append(near, u)
		}
	}
	slices.SortStableFunc(near, func(a, b *protocol.UnitState) int {
		return cmp.Compare(a.Pos.Sub(h.Pos).LenSq(), b.Pos.Sub(h.Pos).LenSq())
	})
	var cmds []protocol.Command
	for i, id := range free {
		if i < len(near) {
			cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdLoad, Units: []protocol.EntityID{id}, Target: near[i].ID, Append: appendIt})
		}
	}
	return cmds
}

// unloadCommands has the selected loaded transports on tgt's body set their
// loads down there, and the rest of the selection move there. nil without any.
func unloadCommands(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, tgt rightClickTarget, appendIt bool) []protocol.Command {
	ids := transports(sel, units, catalog, tgt.body, true, appendIt)
	if len(ids) == 0 {
		return nil
	}
	cmds := []protocol.Command{{Player: player, Kind: protocol.CmdUnload, Units: ids, Body: tgt.body, Pos: tgt.pos, Append: appendIt}}
	if cmd, ok := moveCommand(player, mobileUnits(sel, units, catalog, ids), tgt.body, tgt.pos, false, appendIt); ok {
		cmds = append(cmds, cmd)
	}
	return cmds
}

// transportHint is the cursor text with transports selected, over own unit h or
// (h nil) the ground of body. "" when it says nothing special.
func transportHint(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, h *protocol.UnitState, body protocol.BodyID) string {
	switch {
	case h != nil && len(loadCommands(localPlayer, sel, units, catalog, h, false)) > 0:
		return "right-click: pick it up"
	case h == nil && len(transports(sel, units, catalog, body, true, false)) > 0:
		return "right-click: set it down here"
	}
	return ""
}

// liftedOff reports whether somebody else's u, gone from now, was most likely
// picked up: one of their transports is right above where it was.
func liftedOff(u *protocol.UnitState, now []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	if u.Owner == localPlayer || u.Layer != protocol.LayerLand || u.Health <= 0.5*u.MaxHealth {
		return false
	}
	return slices.ContainsFunc(now, func(t protocol.UnitState) bool {
		return t.Owner == u.Owner && t.Body == u.Body && catalog[t.Def].Carries > 0 && t.Pos.Norm().AngleTo(u.Pos.Norm())*u.Pos.Len() < 12
	})
}

// carryCargo puts every unit that is aboard a transport into its bay: the
// snapshot only says who carries it.
func carryCargo(views []unitView) {
	for i := range views {
		v := &views[i]
		if v.state.Aboard == 0 {
			continue
		}
		k, ok := slices.BinarySearchFunc(views, v.state.Aboard, func(c unitView, id protocol.EntityID) int { return cmp.Compare(c.state.ID, id) })
		if !ok {
			continue
		}
		c := &views[k]
		c.cargoOf(v)
	}
}

// cargoOf places v in transport c.
func (c *unitView) cargoOf(v *unitView) {
	at := c.ground.Add(c.up.Scale(cargoLift * c.info.Radius))
	if c.info.Layer == protocol.LayerAir { // it hangs under an aircraft
		at = c.ground.Add(c.up.Scale(0.5*c.info.Radius - 1.1*v.info.Radius))
	}
	info := v.info
	st := v.state
	st.Body = c.state.Body
	*v = makeView(st, info, at, at.Sub(c.ground.Sub(c.local)), c.xform.Z.Norm())
	v.info.Layer = protocol.LayerOrbital // no shadow, no light, no dust: it hangs in the air
}

// cargoLift is how far above the transport's origin its load rests, in its
// radii (lookgen.Transport).
const cargoLift = 0.03
