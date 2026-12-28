package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Teleporter orders. No new key. With a teleporter selected, a right-click on
// another own one links the two (Tab changes the planet and keeps the
// selection), and one on itself takes the link away. With land units selected
// it sends them through, and a right-click on the ground of another planet
// goes there through whatever teleporters lead there: the sim finds the way.
// Pure logic, no raylib calls.

// soleGate is the selected teleporter when nothing that moves is selected with
// it, 0 otherwise. Of several it is the first.
func soleGate(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) *protocol.UnitState {
	var g *protocol.UnitState
	moves := false
	forSelected(sel, units, func(u *protocol.UnitState) {
		moves = moves || catalog[u.Def].Kind == protocol.DefUnit
		if g == nil && catalog[u.Def].Teleporter && u.Owner == localPlayer {
			g = u
		}
	})
	if moves {
		return nil
	}
	return g
}

// walkers returns the selected land units.
func walkers(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) selection {
	var out selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].Kind == protocol.DefUnit && u.Layer == protocol.LayerLand && u.Body != 0 {
			out = append(out, u.ID)
		}
	})
	return out
}

// gateCommands is what a right-click on own teleporter h means, rcNone if
// nothing special.
func gateCommands(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, h *protocol.UnitState, tgt rightClickTarget, appendIt bool) (rcKind, []protocol.Command) {
	if g := soleGate(sel, units, catalog); g != nil {
		if g.ID == h.ID && g.Link == 0 {
			return rcNone, nil
		}
		kind := rcLink
		if g.ID == h.ID {
			kind = rcUnlink
		}
		return kind, []protocol.Command{{Player: player, Kind: protocol.CmdLink, Units: []protocol.EntityID{g.ID}, Target: h.ID}}
	}
	ws := walkers(sel, units, catalog)
	if h.Link == 0 || len(ws) == 0 {
		return rcNone, nil
	}
	cmds := []protocol.Command{{Player: player, Kind: protocol.CmdTeleport, Units: ws, Target: h.ID, Append: appendIt}}
	if others := mobileUnits(sel, units, catalog, ws); len(others) > 0 && tgt.ground {
		if cmd, ok := moveCommand(player, others, tgt.body, tgt.pos, false, appendIt); ok {
			cmds = append(cmds, cmd)
		}
	}
	return rcTeleport, cmds
}

// gateHint is the cursor text over own teleporter h.
func gateHint(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, h *protocol.UnitState) string {
	kind, _ := gateCommands(localPlayer, sel, units, catalog, h, rightClickTarget{}, false)
	switch {
	case kind == rcLink:
		return "right-click: link the teleporters"
	case kind == rcUnlink:
		return "right-click: take the link away"
	case kind == rcTeleport && !h.Open:
		return "right-click: wait to go through (" + gateTrouble(h, units) + ")"
	case kind == rcTeleport:
		return "right-click: go through"
	case len(walkers(sel, units, catalog)) > 0:
		return "not linked: select it and right-click another teleporter"
	}
	return ""
}

// gateTrouble is why linked teleporter g is closed.
func gateTrouble(g *protocol.UnitState, units []protocol.UnitState) string {
	if i, ok := slices.BinarySearchFunc(units, g.Link, func(u protocol.UnitState, id protocol.EntityID) int { return int(int64(u.ID) - int64(id)) }); g.Built < 1 || ok && units[i].Built < 1 {
		return "one end is not finished"
	}
	return "not enough energy"
}

// gateStatus is the HUD line for a selected teleporter, "" for none.
func gateStatus(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) string {
	g := soleGate(sel, units, catalog)
	switch {
	case g == nil:
		return ""
	case g.Link == 0:
		return "not linked: right-click another teleporter, here or on another planet (Tab)"
	case !g.Open:
		return "linked, but closed: " + gateTrouble(g, units)
	}
	return "open: right-click it with land units selected to send them through"
}

// wayHint is the cursor text over the ground of body when the selected land
// units are on another one: whether teleporters lead there. "" when none are.
func wayHint(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID) string {
	var from protocol.BodyID
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].Kind == protocol.DefUnit && u.Layer == protocol.LayerLand && u.Body != 0 && u.Body != body && from == 0 {
			from = u.Body
		}
	})
	switch {
	case from == 0:
		return ""
	case leadsTo(units, catalog, from, body):
		return "right-click: go here through the teleporters"
	}
	return "no linked teleporter leads here"
}

// leadsTo reports whether own linked teleporters lead from one body to another,
// over others if need be. The sim also looks at whether units can walk to them.
func leadsTo(units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, from, to protocol.BodyID) bool {
	at := map[protocol.EntityID]protocol.BodyID{}
	for i := range units {
		if u := &units[i]; u.Link != 0 && u.Owner == localPlayer {
			at[u.ID] = u.Body
		}
	}
	seen := []protocol.BodyID{from}
	for i := 0; i < len(seen); i++ {
		if seen[i] == to {
			return true
		}
		for k := range units {
			if u := &units[k]; u.Link != 0 && u.Owner == localPlayer && u.Body == seen[i] {
				if b := at[u.Link]; b != 0 && !slices.Contains(seen, b) {
					seen = append(seen, b)
				}
			}
		}
	}
	return false
}
