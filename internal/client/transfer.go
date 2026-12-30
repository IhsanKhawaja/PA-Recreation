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
func transferCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID, pos mathx.Vec3, appendIt bool) (protocol.Command, bool) {
	ids := transferUnits(sel, units, catalog, body)
	if len(ids) == 0 || body == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdTransfer, Units: ids, Body: body, Pos: pos, Append: appendIt}, true
}

// inTransit counts the selected units currently flying between bodies.
func inTransit(sel selection, units []protocol.UnitState) int {
	n, j := 0, 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id && units[j].Body == 0 && units[j].Aboard == 0 {
			n++
		}
	}
	return n
}

// transitMarker is how far from a unit in transit a click still finds it, in world
// units: from far away it is an icon on a line (tripsdraw.go).
const transitMarker = 25.0

// pickRadius is the world radius a unit is clicked and hovered by: its own
// radius, or the whole transit marker while it flies between bodies (T13).
func pickRadius(v *unitView) float64 {
	if v.state.Body == 0 {
		return math.Max(v.radius, transitMarker)
	}
	return v.radius
}

// transitText says where the n of sel that fly between two bodies are going, and when the
// last of them gets there: "2 on the way to moon 3, there in 14 s".
func transitText(sel selection, s *protocol.Snapshot, n, rate int) string {
	var to protocol.BodyID
	apart, last := false, 0
	forSelected(sel, s.Units, func(u *protocol.UnitState) {
		if u.Bound != 0 {
			apart = apart || to != 0 && to != u.Bound
			to, last = u.Bound, max(last, u.Eta)
		}
	})
	if to == 0 || apart {
		return fmt.Sprintf("%d on the way to other planets", n)
	}
	return fmt.Sprintf("%d on the way to %s, there in %d s", n, bodyLabel(to, *s), (last+rate-1)/max(rate, 1))
}

// transferHint is the HUD line for a selection with transfer units: how to
// send them, or how many are on their way. "" when there are none.
func transferHint(sel selection, s *protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo, focus protocol.BodyID, rate int) string {
	units := s.Units
	if n := inTransit(sel, units); n > 0 {
		return transitText(sel, s, n, rate)
	}
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id && catalog[units[j].Def].CanTransfer {
			away := len(transferUnits(sel, units, catalog, focus)) > 0
			switch carries, loaded := catalog[units[j].Def].Carries > 0, units[j].Cargo != 0; {
			case carries && away && loaded:
				return "right-click here to fly to this planet and set the load down"
			case away:
				return "right-click here to send them to this planet"
			case carries && loaded:
				return "right-click the ground to set it down, or a planet on the map"
			case carries:
				return "right-click a land unit to pick it up"
			}
			return "to fly to another planet, right-click it on the map"
		}
	}
	return ""
}

// landSnapDist is how far (world units, along the surface) a transfer
// landing on water is moved to the nearest land cell; farther than this the
// spot is refused with a reason instead.
const landSnapDist = 40.0

// landing is where a transfer would land for the cursor, and whether the
// sim will accept it.
type landing struct {
	Pos     mathx.Vec3 // planet-local surface point the CmdTransfer names
	OK      bool
	Orbit   bool   // nobody comes down: they go into orbit above Pos
	Snapped bool   // the cursor was on water and Pos is the nearest land cell
	Reason  string // why not, when !OK
}

// lands reports whether any of the selected units comes down on the other body:
// a lander, or a transport with somebody aboard. The rest stay in orbit there.
func lands(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	any := false
	forSelected(sel, units, func(u *protocol.UnitState) {
		d := catalog[u.Def]
		any = any || d.CanTransfer && (d.Lands || u.Cargo != 0)
	})
	return any
}

// transferLanding mirrors the sim's landing check (sim/transfer.go landable:
// what lands is a land unit, so the cell under the target
// must be land). A water cursor snaps to the nearest land cell within
// landSnapDist, so the order isn't silently dropped.
func (e placeEnv) transferLanding(cursor mathx.Vec3) landing {
	if e.td.Look.Kind.Gas() {
		return landing{Pos: cursor, Reason: "a gas giant has no ground"}
	}
	dir := cursor.Norm()
	if !e.td.Water[e.loc.Nearest(dir)] {
		return landing{Pos: cursor, OK: true}
	}
	best, bestA := int32(-1), math.Inf(1)
	for i, c := range e.td.Cells {
		if e.td.Water[i] {
			continue
		}
		if a := c.AngleTo(dir); a < bestA {
			best, bestA = int32(i), a
		}
	}
	if best < 0 || bestA*e.td.Radius > landSnapDist {
		return landing{Pos: cursor, Reason: "landers can't land on " + seaName(e.td.Look.Kind) + ", and no shore is near"}
	}
	return landing{Pos: e.td.Cells[best].Scale(e.surface[best]), OK: true, Snapped: true}
}

// seaName is what the low ground of a planet of kind k is full of.
func seaName(k protocol.PlanetKind) string {
	if k == protocol.KindVolcano {
		return "lava"
	}
	return "water"
}

// landingHint is the cursor text for a transfer preview of n units.
func landingHint(l landing, n int) string {
	switch {
	case !l.OK:
		return "can't land here: " + l.Reason
	case l.Orbit:
		return fmt.Sprintf("right-click: send %d into orbit here", n)
	case l.Snapped:
		return fmt.Sprintf("right-click: land %d on the nearest shore (water under cursor)", n)
	}
	return fmt.Sprintf("right-click: land %d here", n)
}
