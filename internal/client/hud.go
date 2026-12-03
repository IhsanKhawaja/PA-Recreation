package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Build menu, placement, factory queue and resource bar logic. Pure (no
// raylib calls); hudraw.go reads input, draws, and calls into this file.

// ---------------------------------------------------------------- keymap

// inputCtx is a hotkey context. Several can be active at once; the most
// specific one gets the first chance at a key (see contextStack).
type inputCtx uint8

const (
	ctxUnits     inputCtx = iota // own units selected
	ctxFactory                   // a factory is selected: its build list
	ctxBuildMenu                 // the build menu is open: the builder's build list
	ctxPlacing                   // a structure ghost follows the cursor
)

// keyEsc is the key value used for Escape in the keymap (letters are 'a'..'z').
const keyEsc rune = 0x1b

// keyEnter is the key value used for Enter (only the spectator screen uses it).
const keyEnter rune = '\r'

type actionKind uint8

const (
	actNone actionKind = iota
	actStop
	actAttackMove
	actOpenBuildMenu
	actCloseBuildMenu
	actCancelPlacing
	actPickStructure // build menu: start placing def
	actQueueUnit     // factory: queue def
)

type action struct {
	kind actionKind
	def  protocol.DefID
}

// keymap holds the fixed bindings per context. Build lists add their own
// letters at lookup time from the catalog's Hotkey fields. A future binding
// such as P = patrol in ctxUnits goes here without touching the factory's
// P, because the factory context is consulted first.
var keymap = map[inputCtx]map[rune]actionKind{
	ctxUnits:     {'s': actStop, 'a': actAttackMove, 'b': actOpenBuildMenu},
	ctxBuildMenu: {'b': actCloseBuildMenu, keyEsc: actCloseBuildMenu},
	ctxPlacing:   {keyEsc: actCancelPlacing},
}

// contextStack lists the active contexts, most specific first.
func contextStack(placing, menuOpen, hasFactories, hasUnits bool) []inputCtx {
	var s []inputCtx
	if placing {
		s = append(s, ctxPlacing)
	}
	if placing || menuOpen {
		s = append(s, ctxBuildMenu) // while placing, menu letters switch structure
	} else if hasFactories {
		s = append(s, ctxFactory)
	}
	if hasUnits {
		s = append(s, ctxUnits)
	}
	return s
}

// resolveKey finds what key means in the given context stack. buildMenu and
// factoryMenu are the defs the active build lists offer.
func resolveKey(stack []inputCtx, key rune, buildMenu, factoryMenu []protocol.DefInfo) action {
	for _, c := range stack {
		switch c {
		case ctxBuildMenu:
			if d, ok := menuHotkey(buildMenu, key); ok {
				return action{kind: actPickStructure, def: d}
			}
		case ctxFactory:
			if d, ok := menuHotkey(factoryMenu, key); ok {
				return action{kind: actQueueUnit, def: d}
			}
		}
		if k, ok := keymap[c][key]; ok {
			return action{kind: k}
		}
	}
	return action{}
}

func menuHotkey(menu []protocol.DefInfo, key rune) (protocol.DefID, bool) {
	for _, d := range menu {
		if len(d.Hotkey) == 1 && rune(d.Hotkey[0]) == key {
			return d.ID, true
		}
	}
	return "", false
}

// ---------------------------------------------------------------- selection roles

// roles splits a selection into builders (mobile units that build) and
// factories. Factories are limited to those of the same def as the first one
// (by ID), since only those share a build list. Their queues are summed and
// each one's current item is kept, so the panel shows all of them.
type roles struct {
	builders    []protocol.EntityID
	buildMenu   []protocol.DefInfo // first builder's Builds
	factories   []protocol.EntityID
	factory     protocol.DefInfo   // def of the selected factories
	factoryMenu []protocol.DefInfo // its Builds
	queue       []protocol.DefID   // every selected factory's queue, concatenated (counts are totals)
	fronts      []factoryFront     // what each selected factory is producing now, in ID order
}

// selectionRoles works over snapshot units (sorted by ID) and the catalog.
// Unfinished structures don't count as factories yet.
func selectionRoles(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) roles {
	var r roles
	j := 0
	for _, id := range sel {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j >= len(units) || units[j].ID != id {
			continue
		}
		u := &units[j]
		info := catalog[u.Def]
		if len(info.Builds) == 0 {
			continue
		}
		switch {
		case info.Kind == protocol.DefUnit:
			if len(r.builders) == 0 {
				r.buildMenu = menuDefs(info.Builds, catalog)
			}
			r.builders = append(r.builders, id)
		case u.Built >= 1 && (len(r.factories) == 0 || info.ID == r.factory.ID):
			if len(r.factories) == 0 {
				r.factory, r.factoryMenu = info, menuDefs(info.Builds, catalog)
			}
			r.factories = append(r.factories, id)
			r.queue = append(r.queue, u.Queue...)
			f := factoryFront{}
			if len(u.Queue) > 0 {
				f = factoryFront{def: u.Queue[0], progress: u.QueueProgress}
			}
			r.fronts = append(r.fronts, f)
		}
	}
	return r
}

func menuDefs(ids []protocol.DefID, catalog map[protocol.DefID]protocol.DefInfo) []protocol.DefInfo {
	out := make([]protocol.DefInfo, 0, len(ids))
	for _, id := range ids {
		if d, ok := catalog[id]; ok {
			out = append(out, d)
		}
	}
	return out
}

// queueCount is how many of def are in a factory queue.
func queueCount(queue []protocol.DefID, def protocol.DefID) int {
	n := 0
	for _, d := range queue {
		if d == def {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------- commands

func buildCommand(player protocol.PlayerID, builders []protocol.EntityID, def protocol.DefID, body protocol.BodyID, pos mathx.Vec3, appendIt bool) (protocol.Command, bool) {
	if len(builders) == 0 || def == "" || body == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{
		Player: player, Kind: protocol.CmdBuild, Units: slices.Clone(builders),
		Def: def, Body: body, Pos: pos, Append: appendIt,
	}, true
}

// queueCommand queues (or, with cancel, removes) count of def on the factories.
func queueCommand(player protocol.PlayerID, factories []protocol.EntityID, def protocol.DefID, count int, cancel bool) (protocol.Command, bool) {
	if len(factories) == 0 || def == "" || count <= 0 {
		return protocol.Command{}, false
	}
	kind := protocol.CmdQueueUnit
	if cancel {
		kind = protocol.CmdCancelQueue
	}
	return protocol.Command{
		Player: player, Kind: kind, Units: slices.Clone(factories),
		Def: def, Count: count, Append: !cancel, // queueing adds to the back; Append means nothing for a cancel
	}, true
}

// attackCommand orders the selection to attack target. ok is false when
// nothing is selected or the target is the player's own (or unowned).
func attackCommand(player protocol.PlayerID, sel selection, target protocol.UnitState) (protocol.Command, bool) {
	if len(sel) == 0 || target.Owner == player || target.Owner == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdAttack, Units: slices.Clone(sel), Target: target.ID}, true
}

// ---------------------------------------------------------------- placement

// placeEnv is one body's terrain, for placement checks.
type placeEnv struct {
	td      *protocol.TerrainData
	loc     *geo.Locator
	surface []float64 // max(height, sea level) per cell
}

// placement is where a structure ghost goes and whether it may be built there.
type placement struct {
	Pos    mathx.Vec3 // planet-local, on the surface
	OK     bool
	Assist bool   // joins the player's own unfinished structure at Pos
	Reason string // why not, when !OK
}

// metalSnapDist is how close (world units) the cursor must be to a metal spot
// for an extractor ghost to snap onto it.
func metalSnapDist(radius float64) float64 { return math.Max(3*radius, 25) }

// assistDist mirrors the sim's (build.go): a build order within this
// great-circle distance of the player's own unfinished structure of the same
// def joins that build instead of being rejected as an overlap.
const assistDist = 1.0

// place mirrors the sim's placement rules (sim/build.go placement) for
// feedback; the sim stays authoritative:
//   - metal-spot structures need a metal spot (the client snaps the ghost to
//     the nearest one within reach, so the order names the spot exactly);
//   - the cell under the center must be land, or water for naval structures;
//   - no overlap (great-circle distance < sum of radii) with structures on the
//     body, except the player's own unfinished structure of the same def,
//     which the ghost snaps onto (Assist): the order then helps build it.
func (e placeEnv) place(info protocol.DefInfo, cursor mathx.Vec3, body protocol.BodyID, owner protocol.PlayerID, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) placement {
	dir := cursor.Norm()
	p := placement{Pos: dir.Scale(e.loc.Interpolate(dir, e.surface)), OK: true}
	if info.NeedsMetalSpot {
		best, bestD := int32(-1), math.Inf(1)
		for _, c := range e.td.MetalSpots {
			spot := e.td.Cells[c].Scale(e.surface[c])
			if d := spot.Dist(p.Pos); d < bestD {
				best, bestD = c, d
			}
		}
		if best < 0 || bestD > metalSnapDist(info.Radius) {
			return placement{Pos: p.Pos, Reason: "must be on a metal spot"}
		}
		dir = e.td.Cells[best]
		p.Pos = dir.Scale(e.surface[best])
	}
	// Hovering one's own unfinished structure of this def: snap onto it to assist.
	assist := protocol.EntityID(0)
	for i := range units {
		u := &units[i]
		if u.Body == body && u.Owner == owner && u.Def == info.ID && u.Built < 1 &&
			e.surfaceDist(u.Pos, p.Pos) < 2*info.Radius {
			assist, dir, p.Pos, p.Assist = u.ID, u.Pos.Norm(), u.Pos, true
			break
		}
	}
	water := e.td.Water[e.loc.Nearest(dir)]
	switch {
	case info.Layer == protocol.LayerNaval && !water:
		return placement{Pos: p.Pos, Reason: "must be on water"}
	case info.Layer != protocol.LayerNaval && water:
		return placement{Pos: p.Pos, Reason: "must be on land"}
	}
	for i := range units {
		u := &units[i]
		other := catalog[u.Def]
		if u.Body != body || other.Kind != protocol.DefStructure || u.ID == assist {
			continue
		}
		if e.surfaceDist(u.Pos, p.Pos) < info.Radius+other.Radius {
			return placement{Pos: p.Pos, Reason: "overlaps " + other.Name}
		}
	}
	return p
}

// surfaceDist is the great-circle distance between two planet-local points
// at the body's base radius, as the sim measures overlap.
func (e placeEnv) surfaceDist(a, b mathx.Vec3) float64 {
	return a.Norm().AngleTo(b.Norm()) * e.td.Radius
}

// ---------------------------------------------------------------- resource bar

// econDT matches the sim's tick (20 Hz): efficiency is computed per tick.
const econDT = 1.0 / 20

// efficiency is the build-speed factor the economy grants for a resource:
// min(1, (stored + income·dt) / (demand·dt)), as in sim/econ.
func efficiency(r protocol.Resource) float64 {
	need := r.Demand * econDT
	if need <= 0 {
		return 1
	}
	return math.Min(1, (r.Stored+r.Income*econDT)/need)
}

func findPlayer(s protocol.Snapshot, id protocol.PlayerID) (protocol.PlayerState, bool) {
	for _, p := range s.Players {
		if p.ID == id {
			return p, true
		}
	}
	return protocol.PlayerState{}, false
}

// ---------------------------------------------------------------- panel layout

// panelRow is the height of one menu row in pixels; panelWidth the menu width.
const (
	panelRow   = 26.0
	panelWidth = 330.0
)

// menuRects lays out n rows growing upward from bottom-left corner (x, bottom).
// Row 0 is the top row.
func menuRects(n int, x, bottom float64) []screenRect {
	out := make([]screenRect, n)
	for i := range out {
		top := bottom - float64(n-i)*panelRow
		out[i] = screenRect{Min: screenPt{x, top}, Max: screenPt{x + panelWidth, top + panelRow - 2}}
	}
	return out
}

// hitRow returns the index of the row containing p, or -1.
func hitRow(rows []screenRect, p screenPt) int {
	for i, r := range rows {
		if r.contains(p) {
			return i
		}
	}
	return -1
}
