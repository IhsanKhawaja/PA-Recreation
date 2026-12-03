package client

import (
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Interplanetary transfer orders (Phase 3, T7b). No new key: the selection
// survives Tab, so the player selects landers (DefInfo.CanTransfer) on one
// body, Tabs to another, and right-clicks a spot there. Selected transfer
// units on a different body get a CmdTransfer to that spot; the usual move
// command still goes out for the rest (the sim ignores it for units on
// other bodies). Units in transit have Body 0 and are drawn in system space.
// Pure logic, no raylib calls.

// transferUnits returns the selected, finished transfer-capable units that
// are on a body other than body (and not already in transit), in ID order.
func transferUnits(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID) []protocol.EntityID {
	var ids []protocol.EntityID
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j >= len(units) || units[j].ID != id {
			continue
		}
		u := &units[j]
		if catalog[u.Def].CanTransfer && u.Built >= 1 && u.Body != 0 && u.Body != body {
			ids = append(ids, id)
		}
	}
	return ids
}

// transferCommand builds a CmdTransfer sending the selected transfer units
// that are on other bodies to the planet-local point pos on body. ok is false
// when there are none.
func transferCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID, pos mathx.Vec3) (protocol.Command, bool) {
	ids := transferUnits(sel, units, catalog, body)
	if len(ids) == 0 || body == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdTransfer, Units: ids, Body: body, Pos: pos}, true
}

// inTransit counts the selected units currently flying between bodies.
func inTransit(sel selection, units []protocol.UnitState) int {
	n, j := 0, 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id && units[j].Body == 0 {
			n++
		}
	}
	return n
}

// transitMarker is the radius of the wire sphere drawn around units in
// transit, so they can be found from a camera zoomed out to system scale.
const transitMarker = 25.0

// pickRadius is the world radius a unit is clicked and hovered by: its own
// radius, or the whole transit marker while it flies between bodies (T13).
func pickRadius(v *unitView) float64 {
	if v.state.Body == 0 {
		return math.Max(v.radius, transitMarker)
	}
	return v.radius
}

// transferHint is the HUD line for a selection with transfer units: how to
// send them, or how many are on their way. "" when there are none.
func transferHint(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, focus protocol.BodyID) string {
	if n := inTransit(sel, units); n > 0 {
		return fmt.Sprintf("%d in transit to another body", n)
	}
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id && catalog[units[j].Def].CanTransfer {
			if len(transferUnits(sel, units, catalog, focus)) > 0 {
				return "right-click here to send the landers to this body"
			}
			return "transfer: Tab to another body, then right-click a land spot"
		}
	}
	return ""
}
