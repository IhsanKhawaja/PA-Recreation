package client

import (
	"iter"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	rules "github.com/IhsanKhawaja/PA-Recreation/internal/placement"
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
	ctxBuildMenu                 // the build menu is shown: the active tab's build list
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
	actCancelPlacing
	actPickStructure // build menu: start placing def
	actQueueUnit     // factory: queue def
)

type action struct {
	kind actionKind
	def  protocol.DefID
}

// keymap holds the fixed bindings per context. The build menu has no fixed
// keys: it opens and closes with the selection (U2, buildmenu.go). Build lists add their own
// letters at lookup time from the catalog's Hotkey fields. A future binding
// such as P = patrol in ctxUnits goes here without touching the factory's
// P, because the factory context is consulted first.
var keymap = map[inputCtx]map[rune]actionKind{
	ctxUnits:   {'s': actStop, 'a': actAttackMove},
	ctxPlacing: {keyEsc: actCancelPlacing},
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

// roles splits a selection into builders (mobile units that build), grouped
// into one build menu tab per builder type (buildmenu.go), and factories. Factories are limited to those of the same def as the first one
// (by ID), since only those share a build list. Their queues are summed and
// each one's current item is kept, so the panel shows all of them.
type roles struct {
	builders    []protocol.EntityID // every selected builder, in ID order
	tabs        []builderTab        // builders by type, in selection-panel order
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
			r.builders = append(r.builders, id)
			r.tabs = addBuilder(r.tabs, info, id, catalog)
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
	sortTabs(r.tabs)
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

// place is the ghost for info under the cursor. It applies the shared
// placement rules (internal/placement, the same call the sim makes; the sim
// stays authoritative) after two client-side snaps that make the order name
// an exact site:
//   - a metal-spot structure snaps to the nearest metal spot within
//     metalSnapDist (none in reach: "must be on a metal spot");
//   - hovering the player's own unfinished structure of the same def (within
//     two radii) snaps onto it, so the order joins that build (Assist).
func (e placeEnv) place(info protocol.DefInfo, cursor mathx.Vec3, body protocol.BodyID, owner protocol.PlayerID, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) placement {
	dir := cursor.Norm()
	pos := dir.Scale(e.loc.Interpolate(dir, e.surface))
	if info.NeedsMetalSpot {
		best, bestD := int32(-1), math.Inf(1)
		for _, c := range e.td.MetalSpots {
			spot := e.td.Cells[c].Scale(e.surface[c])
			if d := spot.Dist(pos); d < bestD {
				best, bestD = c, d
			}
		}
		if best < 0 || bestD > metalSnapDist(info.Radius) {
			return placement{Pos: pos, Reason: rules.NeedsMetalSpot.String()}
		}
		dir = e.td.Cells[best]
		pos = dir.Scale(e.surface[best])
	}
	for i := range units {
		u := &units[i]
		if u.Body == body && u.Owner == owner && u.Def == info.ID && u.Built < 1 &&
			e.surfaceDist(u.Pos, pos) < 2*info.Radius {
			dir, pos = u.Pos.Norm(), u.Pos
			break
		}
	}
	r := rules.Check(e.terrain(), rules.FromInfo(info), owner, dir, structuresOn(body, units, catalog))
	switch {
	case r.OK:
		return placement{Pos: pos, OK: true, Assist: r.Assist != 0}
	case r.Reason == rules.Overlap:
		return placement{Pos: pos, Reason: "overlaps " + catalog[r.Blocker.Def].Name}
	}
	return placement{Pos: pos, Reason: r.Reason.String()}
}

// terrain is the body as the placement rules see it.
func (e placeEnv) terrain() rules.Terrain {
	return rules.Terrain{Radius: e.td.Radius, Cells: e.td.Cells, Water: e.td.Water,
		MetalSpots: e.td.MetalSpots, Loc: e.loc}
}

// structuresOn yields the structures among units (sorted by ID, as in a
// snapshot) that are on body, for the placement rules.
func structuresOn(body protocol.BodyID, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) iter.Seq[rules.Structure] {
	return func(yield func(rules.Structure) bool) {
		for i := range units {
			u := &units[i]
			d := catalog[u.Def]
			if u.Body != body || d.Kind != protocol.DefStructure {
				continue
			}
			if !yield(rules.Structure{ID: u.ID, Owner: u.Owner, Def: u.Def, Dir: u.Pos.Norm(), Radius: d.Radius, Built: u.Built}) {
				return
			}
		}
	}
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
