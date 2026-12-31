package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Right-click dispatch (T10). Pure (no raylib calls) so it can be unit
// tested; input.go reads the mouse and calls rightClickCommands.

// rcKind is what a right-click on the world means for the selection.
type rcKind uint8

const (
	rcNone        rcKind = iota
	rcMove               // move (or attack-move) to the ground point
	rcAttack             // attack the hovered enemy
	rcAssist             // builders help build the hovered own structure (unfinished, or a factory's queue)
	rcRally              // only factories selected: set their rally point at the ground point
	rcRallyWith          // only factories selected, clicking an own unit or building: new units stay with it and help
	rcRallyClear         // only factories selected, clicking one of them: clear their rally points
	rcFollow             // mobile units follow the hovered own mobile unit (G5)
	rcRepair             // builders heal the hovered own building (repair.go)
	rcReclaim            // builders reclaim the wreck under the cursor (R6)
	rcLink               // a teleporter selected: link it to the hovered one (teleporter.go)
	rcUnlink             // ... or take its link away
	rcTeleport           // land units go through the hovered teleporter
	rcLoad               // transports pick the hovered land unit up (transport.go)
	rcUnload             // ... and set what they carry down at the ground point
	rcAttackGhost        // attack-move to the hovered ghost of an enemy structure (G8)
)

// rightClickTarget is what is under the cursor when the right button goes down.
type rightClickTarget struct {
	unit   *protocol.UnitState // the hovered unit, nil if none
	ghost  *protocol.UnitState // the hovered ghost (G8) when no unit is hovered, nil if none
	wreck  protocol.EntityID   // the wreck under the cursor when nothing else is, 0 if none (R6)
	ground bool                // the cursor is on a body's surface
	body   protocol.BodyID     // that body, when ground
	pos    mathx.Vec3          // planet-local surface point, when ground
}

// assistable reports whether builders can be told to assist u: an unfinished
// structure, or a finished factory (they help its current queue item).
func assistable(u protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	info := catalog[u.Def]
	return info.Kind == protocol.DefStructure && (u.Built < 1 || len(info.Builds) > 0)
}

// rightClickCommands decides what a right-click means and builds the
// commands for it, in this order:
//   - hovering an enemy (not in attack-move mode): attack it;
//   - hovering the player's own damaged building with builders selected: they
//     heal it, and assist it afterwards if it is a factory;
//   - hovering the player's own unfinished structure or factory with
//     builders selected: the builders assist it, and any other selected
//     mobile units move to the click point;
//   - hovering one of the selected factories with only factories (no
//     mobile units) selected: clear their rally points;
//   - hovering an own land unit with empty transports selected: they pick it up
//     (loadCommands);
//   - hovering an own teleporter: link it to the selected one, or send the
//     selected land units through (gateCommands);
//   - hovering another of the player's own mobile units: the selected
//     mobile units on its body follow it (G5). Assist comes first, so
//     builders over an unfinished structure still help build it; own
//     structures that can't be assisted are not follow targets (the click
//     moves there, as before);
//   - hovering a ghost of an enemy structure (G8): attack-move to where it
//     was last seen (it may be gone, so this is not an attack order on its
//     ID; units fight it if it is still there);
//   - hovering a wreck with builders selected (R6): they reclaim it, and any
//     other selected mobile units move to the click point;
//   - on the ground with loaded transports selected: they set their loads down
//     there (unloadCommands);
//   - on the ground with only factories (no mobile units) selected: set
//     their rally point there (attack-move: their units fight their way there), and
//     with shift behind what they already pass on to their units (sim/stops.go);
//   - on the ground otherwise: move (or attack-move) there.
//
// With only factories selected another own factory, unfinished building or unit under
// the cursor is whom their new units stay with and help.
//
// An ally's things are healed, helped, followed and walked through like own ones.
//
// appendIt (shift) queues the order instead of replacing.
func rightClickCommands(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, tgt rightClickTarget, attackMode, appendIt bool) (rcKind, []protocol.Command) {
	if len(sel) == 0 {
		return rcNone, nil
	}
	if h := tgt.unit; h != nil && !attackMode {
		if hostile(h.Owner, player) {
			if cmd, ok := attackCommand(player, sel, *h); ok {
				return rcAttack, []protocol.Command{cmd}
			}
			return rcNone, nil
		}
		r := selectionRoles(sel, units, catalog)
		builders := slices.DeleteFunc(slices.Clone(r.builders), func(id protocol.EntityID) bool { return id == h.ID })
		heal := heals(h, catalog)
		if len(builders) > 0 && (heal || assistable(*h, catalog)) {
			kind, cmds := rcAssist, []protocol.Command{{Player: player, Kind: protocol.CmdAssist, Units: builders, Target: h.ID, Append: appendIt}}
			if heal {
				kind, cmds = rcRepair, repairStructure(player, builders, h, catalog, appendIt)
			}
			others := mobileUnits(sel, units, catalog, builders)
			if len(others) > 0 && tgt.ground {
				if cmd, ok := moveCommand(player, others, tgt.body, tgt.pos, false, appendIt); ok {
					cmds = append(cmds, cmd)
				}
			}
			return kind, cmds
		}
		if cmds := loadCommands(player, sel, units, catalog, h, appendIt); h.Owner == player && len(cmds) > 0 {
			return rcLoad, cmds
		}
		if catalog[h.Def].Teleporter {
			if kind, cmds := gateCommands(player, sel, units, catalog, h, tgt, appendIt); kind != rcNone {
				return kind, cmds
			}
		}
		// Right-clicking one of the selected factories themselves (only
		// factories selected) clears their rally points.
		if h.Owner == player && sel.has(h.ID) && len(mobileUnits(sel, units, catalog, nil)) == 0 {
			if cmds := rallyClearCommands(player, sel, units, catalog); len(cmds) > 0 {
				return rcRallyClear, cmds
			}
		}
		if h.Owner == player && len(mobileUnits(sel, units, catalog, nil)) == 0 && (catalog[h.Def].Kind == protocol.DefUnit || assistable(*h, catalog)) {
			if facs := factoriesOn(h.Body, sel, units, catalog); len(facs) > 0 {
				return rcRallyWith, []protocol.Command{{Player: player, Kind: protocol.CmdSetRally, Units: facs, Target: h.ID, Append: appendIt}}
			}
		}
		if catalog[h.Def].Kind == protocol.DefUnit {
			if fs := followers(sel, units, catalog, *h); len(fs) > 0 {
				return rcFollow, []protocol.Command{{Player: player, Kind: protocol.CmdFollow, Units: fs, Target: h.ID, Append: appendIt}}
			}
		}
	}
	if g := tgt.ghost; g != nil && tgt.unit == nil && hostile(g.Owner, player) {
		// Mobile units only: factories alone fall through to the rally below.
		if cmd, ok := moveCommand(player, mobileUnits(sel, units, catalog, nil), g.Body, g.Pos, true, appendIt); ok {
			return rcAttackGhost, []protocol.Command{cmd}
		}
	}
	if !tgt.ground {
		return rcNone, nil
	}
	if ids := reclaimers(sel, units, catalog); tgt.wreck != 0 && !attackMode && len(ids) > 0 {
		cmds := []protocol.Command{{Player: player, Kind: protocol.CmdReclaim, Units: ids, Target: tgt.wreck, Append: appendIt}}
		if others := mobileUnits(sel, units, catalog, ids); len(others) > 0 {
			if cmd, ok := moveCommand(player, others, tgt.body, tgt.pos, false, appendIt); ok {
				cmds = append(cmds, cmd)
			}
		}
		return rcReclaim, cmds
	}
	if !attackMode {
		if cmds := unloadCommands(player, sel, units, catalog, tgt, appendIt); len(cmds) > 0 {
			return rcUnload, cmds
		}
	}
	if len(mobileUnits(sel, units, catalog, nil)) == 0 {
		if facs := factoriesIn(sel, units, catalog); len(facs) > 0 {
			c := rallyCommand(player, facs, tgt.body, tgt.pos)
			if c.Append = appendIt; attackMode {
				c.Count = 1
			}
			return rcRally, []protocol.Command{c}
		}
		return rcNone, nil // only structures that can't do anything there
	}
	if cmd, ok := moveCommand(player, sel, tgt.body, tgt.pos, attackMode, appendIt); ok {
		return rcMove, []protocol.Command{cmd}
	}
	return rcNone, nil
}

// rallyCommand sets the factories' rally point to pos on body (zero pos clears it).
func rallyCommand(player protocol.PlayerID, factories []protocol.EntityID, body protocol.BodyID, pos mathx.Vec3) protocol.Command {
	return protocol.Command{Player: player, Kind: protocol.CmdSetRally, Units: slices.Clone(factories), Body: body, Pos: pos}
}

// rallyClearCommands clears the rally point of every selected factory: one
// CmdSetRally with zero Pos per body (the sim only accepts a rally command
// naming the factory's own body), in body order.
func rallyClearCommands(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.Command {
	var cmds []protocol.Command
	forSelected(sel, units, func(u *protocol.UnitState) {
		if info := catalog[u.Def]; info.Kind != protocol.DefStructure || len(info.Builds) == 0 || u.Body == 0 {
			return
		}
		i := slices.IndexFunc(cmds, func(c protocol.Command) bool { return c.Body == u.Body })
		if i < 0 {
			cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdSetRally, Body: u.Body})
			i = len(cmds) - 1
		}
		cmds[i].Units = append(cmds[i].Units, u.ID)
	})
	slices.SortFunc(cmds, func(a, b protocol.Command) int { return int(a.Body) - int(b.Body) })
	return cmds
}

// mobileUnits returns the selected mobile units (catalog Kind DefUnit), in
// selection order, leaving out the IDs in skip (sorted).
func mobileUnits(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, skip []protocol.EntityID) selection {
	var out selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		if _, skipped := slices.BinarySearch(skip, u.ID); !skipped && catalog[u.Def].Kind == protocol.DefUnit {
			out = append(out, u.ID)
		}
	})
	return out
}

// followers returns the selected mobile units that can follow leader: on its
// body, and not the leader itself (the sim rejects the rest).
func followers(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, leader protocol.UnitState) []protocol.EntityID {
	var out []protocol.EntityID
	forSelected(sel, units, func(u *protocol.UnitState) {
		if u.ID != leader.ID && u.Body == leader.Body && catalog[u.Def].Kind == protocol.DefUnit {
			out = append(out, u.ID)
		}
	})
	return out
}

// factoriesIn returns the selected structures that build units, finished or
// not (a factory under construction may already get a rally point).
func factoriesIn(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.EntityID {
	var out []protocol.EntityID
	forSelected(sel, units, func(u *protocol.UnitState) {
		if info := catalog[u.Def]; info.Kind == protocol.DefStructure && len(info.Builds) > 0 {
			out = append(out, u.ID)
		}
	})
	return out
}

// factoriesOn is those of them on body.
func factoriesOn(body protocol.BodyID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.EntityID {
	var out []protocol.EntityID
	forSelected(factoriesIn(sel, units, catalog), units, func(u *protocol.UnitState) {
		if u.Body == body && catalog[u.Def].Holds == 0 && catalog[u.Def].Magazine == 0 {
			out = append(out, u.ID)
		}
	})
	return out
}

// forSelected calls f for each selected unit found in units (both sorted by ID).
func forSelected(sel selection, units []protocol.UnitState, f func(u *protocol.UnitState)) {
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id {
			f(&units[j])
		}
	}
}
