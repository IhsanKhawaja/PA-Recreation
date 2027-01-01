package client

import (
	"fmt"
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

type actionKind uint8

const (
	actNone actionKind = iota
	actStop
	actHold // stay where they are, and shoot from there
	actAttackMove
	actPickStructure // build menu: start placing def
	actQueueUnit     // factory: queue def
	actDelete        // ask to delete the selected own structures (G9)
	actMove          // the next ground click is a move (G14)
	actPatrol        // the next ground press-and-drag is a patrol (G14)
	actReclaim       // the next ground press-and-drag is a circle to reclaim (R6)
	actRepair        // the next ground press-and-drag is a circle to repair
	actAssist        // the next one a circle to help in (areahelp.go)
	actLoad          // ... to pick units up in
	actUnload        // ... to set them down in
	actLoadKey       // whichever of the two the transports selected can do, and then the other
	actSpecial       // the next click fires the special weapon there (R3)
	actFire          // the selected units' next fire mode
	actPower         // the selection off, or on again
	actRepeat        // the selected factories repeat their queue, or stop repeating it
	actDetonate      // the selected bombs go off (detonate.go)
)

type action struct {
	kind actionKind
	def  protocol.DefID
}

// keymap holds the fixed bindings per context, by Action: which key each
// action is on comes from the player's ActionMap (actionmap.go, U1). The
// build menu has no fixed keys: it opens and closes with the selection (U2,
// buildmenu.go). Build lists add their own letters at lookup time from the
// catalog's Hotkey fields. Esc is not here: resolveEsc (pausemenu.go) decides
// what it closes. Build-list letters win over these (their context comes
// first), so the structure menu avoids P and Q (G14).
var keymap = map[inputCtx]map[Action]actionKind{
	ctxUnits: {ActStop: actStop, ActHold: actHold, ActAttackMove: actAttackMove, ActDelete: actDelete, ActDeleteAlt: actDelete,
		ActMove: actMove, ActPatrol: actPatrol, ActReclaim: actReclaim, ActRepair: actRepair, ActAssist: actAssist, ActLoad: actLoadKey, ActSpecial: actSpecial, ActRepeat: actRepeat, ActFire: actFire, ActPower: actPower},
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

// resolveKey finds what raylib key k means in the given context stack, with
// the player's bindings keys. buildMenu and factoryMenu are the defs the
// active build lists offer.
func resolveKey(stack []inputCtx, k int32, keys ActionMap, buildMenu, factoryMenu []protocol.DefInfo) action {
	key := keyRune(k)
	acts := keys.ActionsFor(k)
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
		for _, a := range acts {
			if kind, ok := keymap[c][a]; ok {
				return action{kind: kind}
			}
		}
	}
	return action{}
}

func menuHotkey(menu []protocol.DefInfo, key rune) (protocol.DefID, bool) {
	if key == 0 {
		return "", false
	}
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
// Unfinished factories count too (G3): they take a queue, marked waiting,
// and the sim starts it once construction finishes.
func selectionRoles(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) roles {
	return selectionRolesOf(sel, units, catalog, "")
}

// selectionRolesOf is selectionRoles with the factories of kind before others,
// when there are any.
func selectionRolesOf(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, kind protocol.DefID) roles {
	var r roles
	if d := catalog[kind]; d.Kind != protocol.DefStructure || len(d.Builds) == 0 || !selects(sel, units, kind) {
		kind = ""
	}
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
		case kind != "" && info.ID != kind:
		case len(r.factories) == 0 || info.ID == r.factory.ID:
			if len(r.factories) == 0 {
				r.factory, r.factoryMenu = info, menuDefs(info.Builds, catalog)
			}
			r.factories = append(r.factories, id)
			r.queue = append(r.queue, u.Queue...)
			f := factoryFront{waiting: u.Built < 1, repeat: u.Repeat, off: u.Off}
			if len(u.Queue) > 0 {
				f.def, f.progress = u.Queue[0], u.QueueProgress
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

// clearQueues takes everything off the queues of the selected factories but what each is
// building now, which has been paid for in part, and stops them repeating it. Where only
// that is left, it goes too.
func clearQueues(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.Command {
	var out []protocol.Command
	again := protocol.Command{Player: player, Kind: protocol.CmdRepeat}
	forSelected(factoriesIn(sel, units, catalog), units, func(u *protocol.UnitState) {
		if len(u.Queue) == 0 {
			return
		}
		if u.Repeat {
			again.Units = append(again.Units, u.ID)
		}
		rest := u.Queue
		if len(rest) > 1 {
			rest = rest[1:]
		}
		var seen []protocol.DefID
		for _, d := range rest {
			if slices.Contains(seen, d) {
				continue
			}
			seen = append(seen, d)
			if c, ok := queueCommand(player, []protocol.EntityID{u.ID}, d, queueCount(rest, d), true); ok {
				out = append(out, c) // the last ones first, so what is being built stays
			}
		}
	})
	if len(again.Units) > 0 {
		out = append(out, again)
	}
	return out
}

// attackCommand orders the selection to attack target. ok is false when
// nothing is selected or the target is the player's own, an ally's or nobody's, or between two
// planets, where nothing reaches it.
func attackCommand(player protocol.PlayerID, sel selection, target protocol.UnitState) (protocol.Command, bool) {
	if len(sel) == 0 || !hostile(target.Owner, player) || travels(&target) {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdAttack, Units: slices.Clone(sel), Target: target.ID}, true
}

// ---------------------------------------------------------------- placement

// placeEnv is one body's terrain, for placement checks.
type placeEnv struct {
	td      *protocol.TerrainData
	loc     *geo.Locator
	surface []float64             // max(height, sea level) per cell
	ghosts  []protocol.GhostState // enemy structures seen before and out of sight now
	from    mathx.Vec3            // where the builder sets out from, for the order in an area; zero = the press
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
	p := placement{Pos: pos}
	p.judge(rules.Check(e.terrain(), rules.FromInfo(info), owner, dir, e.structures(body, units, catalog)), info, owner, catalog)
	return p
}

// judge takes over what the placement rules say about p's site.
func (p *placement) judge(r rules.Result, info protocol.DefInfo, owner protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) {
	switch {
	case r.OK:
		p.OK, p.Assist = true, r.Assist != 0
	case r.Reason == rules.Overlap && info.NeedsMetalSpot && r.Blocker.Owner != owner:
		p.Reason = "the enemy has this metal spot"
		if !hostile(r.Blocker.Owner, owner) {
			p.Reason = "somebody else has this metal spot"
		}
	case r.Reason == rules.Overlap:
		p.Reason = "overlaps " + catalog[r.Blocker.Def].Name
	default:
		p.Reason = r.Reason.String()
	}
}

// terrain is the body as the placement rules see it.
func (e placeEnv) terrain() rules.Terrain {
	return rules.Terrain{Radius: e.td.Radius, Cells: e.td.Cells, Water: e.td.Water, Cliff: e.td.Cliff,
		MetalSpots: e.td.MetalSpots, Loc: e.loc, Lava: !e.td.Look.Kind.Sails(), Gas: e.td.Look.Kind.Gas()}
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
			if !yield(rules.Structure{ID: u.ID, Owner: u.Owner, Def: u.Def, Dir: u.Pos.Norm(), Radius: d.Radius, Built: u.Built, Orbit: d.Layer == protocol.LayerOrbital}) {
				return
			}
		}
	}
}

// structures yields those of structuresOn, then the ghosts there: a spot that
// was taken when last seen counts as taken.
func (e placeEnv) structures(body protocol.BodyID, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) iter.Seq[rules.Structure] {
	return func(yield func(rules.Structure) bool) {
		for s := range structuresOn(body, units, catalog) {
			if !yield(s) {
				return
			}
		}
		for i := range e.ghosts {
			if g := &e.ghosts[i]; g.Body == body && !yield(rules.Structure{ID: g.ID, Owner: g.Owner, Def: g.Def, Dir: g.Pos.Norm(), Radius: catalog[g.Def].Radius, Built: g.Built, Orbit: catalog[g.Def].Layer == protocol.LayerOrbital}) {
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

// netRate is a resource's net flow per second: income minus demand, exactly
// the sim's values from the snapshot (U3).
func netRate(r protocol.Resource) float64 { return r.Income - r.Demand }

// rateSign classifies a rate as it is displayed (one decimal): +1 positive,
// -1 negative, 0 when it would print as 0.0. It picks the bar's rate color.
func rateSign(v float64) int {
	switch {
	case v >= 0.05:
		return 1
	case v <= -0.05:
		return -1
	}
	return 0
}

// formatRate prints a per-second rate with an explicit sign, e.g. "+2.0/s",
// "-15.0/s", and "0.0/s" (never "-0.0/s") for anything that rounds to zero.
func formatRate(v float64) string {
	switch rateSign(v) {
	case 1:
		return fmt.Sprintf("+%.1f/s", v)
	case -1:
		return fmt.Sprintf("%.1f/s", v)
	}
	return "0.0/s"
}

// resourceLabel is the bar's left text, e.g. "METAL 0/500".
func resourceLabel(name string, r protocol.Resource) string {
	return fmt.Sprintf("%s %.0f/%.0f", name, r.Stored, r.Capacity)
}

// effPercent is efficiency as a whole percent, rounded down so a slight
// stall never shows as 100%.
func effPercent(r protocol.Resource) float64 { return math.Floor(efficiency(r) * 100) }

// lowResourceWarning is the line shown under a bar while builds are throttled
// by this resource, e.g. "LOW METAL: builds at 11%". ok is false at full speed.
func lowResourceWarning(name string, r protocol.Resource) (string, bool) {
	if efficiency(r) >= 1 {
		return "", false
	}
	return fmt.Sprintf("LOW %s: builds at %.0f%%", name, effPercent(r)), true
}

// gauge is the color of a bar and of the rate beside it, by the rule of Titans' own
// bars: it says at a glance what no text has to.
type gauge uint8

const (
	gaugeGood  gauge = iota // more comes in than goes out, or enough is stored
	gaugeFull               // ... and the storage is full: what comes in is lost
	gaugeLess               // more goes out, and the storage is less than 60% full
	gaugeEmpty              // ... less than 30%
)

func gaugeOf(r protocol.Resource) gauge {
	full := 0.0
	if r.Capacity > 0 {
		full = r.Stored / r.Capacity
	}
	switch {
	case r.Income >= r.Demand && r.Capacity > 0 && r.Stored > r.Capacity-1:
		return gaugeFull
	case r.Income >= r.Demand || full > 0.6:
		return gaugeGood
	case full > 0.3:
		return gaugeLess
	}
	return gaugeEmpty
}

// tipLine is one tooltip row: a label and its value. sign picks the value's
// color: +1 green, -1 red, 0 neutral; warn marks a throttled efficiency.
type tipLine struct {
	label, value string
	sign         int
	warn         bool
}

// resourceTooltip is the hover breakdown for a bar: income, spending
// (demand), net and build efficiency.
func resourceTooltip(r protocol.Resource) []tipLine {
	net := netRate(r) - r.Weapons
	lines := []tipLine{
		{label: "Income", value: formatRate(r.Income), sign: rateSign(r.Income)},
		{label: "Spending", value: formatRate(-r.Demand), sign: rateSign(-r.Demand)},
		{label: "Net", value: formatRate(net), sign: rateSign(net)},
		{label: "Build efficiency", value: fmt.Sprintf("%.0f%%", effPercent(r)), warn: efficiency(r) < 1},
	}
	if r.Weapons >= 0.05 { // R4: what weapons take straight out of storage
		lines = slices.Insert(lines, 2, tipLine{label: "Weapons", value: formatRate(-r.Weapons), sign: -1})
	}
	return lines
}

// resourceBarRects lays out the metal (0) and energy (1) gauges for a screen
// width: side by side, centered at the top. hitRow on the result gives the
// hovered one, or -1.
func resourceBarRects(screenW float64) []screenRect {
	cx, w, gap, h := math.Round(screenW/2), px(336), px(22), px(72)
	return []screenRect{boxAt(cx-gap-w, 0, w, h), boxAt(cx+gap, 0, w, h)}
}

// resourceBarArea is all that the gauges darken, on the same screen: the shade around
// them, the arc and the line below it that sometimes warns.
func resourceBarArea(screenW float64) screenRect {
	r := resourceBarRects(screenW)
	return screenRect{Min: screenPt{r[0].Min.X - px(64), 0}, Max: screenPt{r[1].Max.X + px(64), px(114)}}
}

func findPlayer(s protocol.Snapshot, id protocol.PlayerID) (protocol.PlayerState, bool) {
	for _, p := range s.Players {
		if p.ID == id {
			return p, true
		}
	}
	return protocol.PlayerState{}, false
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
