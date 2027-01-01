package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Command panel and patrol input (G14). Pure (no raylib calls);
// commandpaneldraw.go draws it and input.go wires the mouse.
//
// The panel is a strip of small buttons at the right edge of the screen, beside the
// minimap, with a picture for every order somebody in the selection can carry out
// (canArm). A tooltip has its name and key. The buttons arm an order mode, the same as
// their hotkeys: Move (Q), Attack = attack-move (A) and Patrol (P). With a
// mode armed, a left click on the ground gives the order (a right click
// does too); Esc or a left click off the planet cancels it. Patrol is a
// press and drag: the press point is the circle's center and the drag
// length its radius, drawn on the terrain while dragging. A plain click (or
// right click) patrols a circle of patrolClickRadius.

// orderMode is the order the next ground click gives.
type orderMode uint8

const (
	modeNone orderMode = iota
	modeMove
	modeAttack
	modePatrol
	modeReclaim // R6: a press-and-drag circle, like a patrol
	modeRepair  // the same circle: heal what is damaged in it
	modeAssist  // and for these: help build what is in it (areahelp.go)
	modeLoad    // transports pick up what is in it
	modeUnload  // and set down there
	modeSpecial // R3: fire the special weapon at an enemy or a point on the ground
)

// cmdButton is one command panel button.
type cmdButton struct {
	label string
	pic   orderPic
	act   Action     // its hotkey binding (in its tooltip)
	kind  actionKind // what clicking it does (doAction)
	mode  orderMode  // the mode it arms, for highlighting
	on    bool       // it is a switch, and on (Repeat)
}

// commandButtons are the panel's buttons, top to bottom.
var commandButtons = []cmdButton{
	{label: "Move", pic: picMove, act: ActMove, kind: actMove, mode: modeMove},
	{label: "Attack", pic: picAttack, act: ActAttackMove, kind: actAttackMove, mode: modeAttack},
	{label: "Patrol", pic: picPatrol, act: ActPatrol, kind: actPatrol, mode: modePatrol},
	{label: "Reclaim", pic: picReclaim, act: ActReclaim, kind: actReclaim, mode: modeReclaim}, // only shown for builders
	{label: "Repair", pic: picRepair, act: ActRepair, kind: actRepair, mode: modeRepair},      // the same
	{label: "Assist", pic: picAssist, act: ActAssist, kind: actAssist, mode: modeAssist},
	{label: "Load", pic: picLoad, act: ActLoad, kind: actLoad, mode: modeLoad},                    // only shown for transports
	{label: "Unload", pic: picUnload, act: ActLoad, kind: actUnload, mode: modeUnload},            // the same
	{label: "Uber Cannon", pic: picSpecial, act: ActSpecial, kind: actSpecial, mode: modeSpecial}, // only shown for units that have one
	{label: "Stop", pic: picStop, act: ActStop, kind: actStop},                                    // at once
	{label: "Hold position", pic: picStand, act: ActHold, kind: actHold},                          // the same
}

const rallyAttackLabel = "Rally: attack"

const clearLabel = "Clear the queue" // Stop, for factories

// Patrol radii, planet units along the surface.
const (
	patrolClickRadius = 40.0 // a click (no drag) patrols this circle
	patrolMinRadius   = 10.0 // a drag never makes a smaller one
)

// orderRects lays n order buttons out from the top of the strip beside the map m.
func orderRects(n int, m screenRect) []screenRect {
	w := px(orderSize)
	dy := (m.Max.Y - m.Min.Y - w) / (orderRows - 1) // the last row ends with the map
	out := make([]screenRect, n)
	for i := range out {
		out[i] = boxAt(m.Max.X+px(mapPad)+float64(i%orderCols)*(w+px(orderGap)), math.Round(m.Min.Y+float64(i/orderCols)*dy), w, w)
	}
	return out
}

// orderTip is what a button does, for its tooltip.
func orderTip(b cmdButton) string {
	switch b.kind {
	case actMove:
		if b.label == "Rally point" {
			return "Where new units go. Shift: add a stop."
		}
		return "Go without stopping to fight."
	case actAttackMove:
		if b.label == rallyAttackLabel {
			return "New units fight their way there. Shift: add a stop."
		}
		return "Fight on the way. Drag: clear a circle."
	case actPatrol:
		return "Drag a circle. Shift: a route."
	case actReclaim:
		return "Turn wreckage into metal. Drag: all in a circle."
	case actRepair:
		return "Drag: all in a circle."
	case actAssist:
		return "Help build it. Drag: all in a circle."
	case actLoad:
		return "Drag: all in a circle."
	case actUnload:
		return "Drag: spread over a circle."
	case actSpecial:
		return ""
	case actStop:
		if b.label == clearLabel {
			return "Twice: what is being built, too."
		}
		return ""
	case actHold:
		return "Shoot only what is in reach."
	case actDetonate:
		return "At once, whoever is near."
	case actFire:
		return ""
	case actPower:
		return "Off saves energy."
	case actRepeat:
		return ""
	}
	return ""
}

// buttonsKey is what the buttons of a frame depend on: they stay as they are
// until the next tick or another selection.
type buttonsKey struct {
	made bool
	tick uint64
	sel  selection
}

// buttonsFor are the panel's buttons for a selection.
func buttonsFor(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []cmdButton {
	out := slices.DeleteFunc(slices.Clone(commandButtons), func(b cmdButton) bool {
		return !canArm(b.mode, sel, units, catalog)
	})
	if len(out) > 0 && out[0].mode == modeMove && len(mobileUnits(sel, units, catalog, nil)) == 0 {
		out[0].label, out[0].pic = "Rally point", picRally
		if len(out) > 1 && out[1].mode == modeAttack {
			out[1].label = rallyAttackLabel
		}
	}
	if i := slices.IndexFunc(out, func(b cmdButton) bool { return b.kind == actHold }); i >= 0 {
		out[i].on = true // while all of them do
		forSelected(mobileUnits(sel, units, catalog, nil), units, func(u *protocol.UnitState) { out[i].on = out[i].on && u.Hold })
	}
	if i := slices.IndexFunc(out, func(b cmdButton) bool { return b.mode == modeSpecial }); i >= 0 && launching(sel, units, catalog) {
		out[i].label, out[i].pic = launchLabel(launchKinds(sel, units, catalog)), picMissile
	}
	if ids, mode, mixed := shooters(sel, units, catalog); len(ids) > 0 {
		b := cmdButton{label: fireLabels[mode], pic: [...]orderPic{protocol.FireAtWill: picFire, protocol.ReturnFire: picReturn, protocol.HoldFire: picHold}[mode], act: ActFire, kind: actFire, on: mode != protocol.FireAtWill || mixed}
		if mixed {
			b.label = "Fire: mixed"
		}
		out = append(out, b)
	}
	if cmd, mixed, ok := powerCommand(0, sel, units, catalog); ok {
		b := cmdButton{label: "Power: on", pic: picPower, act: ActPower, kind: actPower, on: mixed || cmd.Count == 1}
		if mixed {
			b.label = "Power: mixed"
		} else if b.on {
			b.label = "Power: off"
		}
		out = append(out, b)
	}
	if len(clearQueues(0, sel, units, catalog)) > 0 && !canArm(modeNone, sel, units, catalog) {
		out = append(out, cmdButton{label: clearLabel, pic: picStop, act: ActStop, kind: actStop})
	}
	if cmd, ok := repeatCommand(0, sel, units, catalog); ok {
		b := cmdButton{label: "Repeat: off", pic: picRepeat, act: ActRepeat, kind: actRepeat, on: cmd.Count == 0}
		if b.on {
			b.label = "Repeat: on"
		}
		out = append(out, b)
	}
	if ids := detonators(sel, units, catalog); len(ids) > 0 { // the last one, away from Stop
		out = append(out, cmdButton{label: "Detonate", pic: picDetonate, act: detonateKey(sel, units, catalog), kind: actDetonate})
	}
	if len(out) > orderCols*orderRows { // the commander, other builders and factories at once
		for _, k := range []actionKind{actHold, actLoad, actUnload, actRepeat, actAssist} { // their keys still work
			if len(out) > orderCols*orderRows {
				out = slices.DeleteFunc(out, func(b cmdButton) bool { return b.kind == k })
			}
		}
	}
	return out
}

// repeatCommand switches the selected factories between building their queue
// once and over and over: on, unless they all repeat already.
func repeatCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (protocol.Command, bool) {
	c := protocol.Command{Player: player, Kind: protocol.CmdRepeat}
	forSelected(factoriesIn(sel, units, catalog), units, func(u *protocol.UnitState) {
		if catalog[u.Def].Magazine > 0 { // a missile launcher
			return
		}
		c.Units = append(c.Units, u.ID)
		if !u.Repeat {
			c.Count = 1
		}
	})
	return c, len(c.Units) > 0
}

// canArm reports whether somebody in the selection can carry out mode's order.
// Its button is there and its hotkey works only then.
func canArm(mode orderMode, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	switch mode {
	case modeNone: // to stop, something has to move
		return len(mobileUnits(sel, units, catalog, nil)) > 0
	case modeMove, modeAttack, modePatrol: // a factory passes them on to its units
		return len(patrollers(sel, units, catalog)) > 0
	case modeLoad:
		return hasTransport(sel, units, catalog, false)
	case modeUnload:
		return hasTransport(sel, units, catalog, true)
	case modeReclaim, modeRepair, modeAssist:
		return len(reclaimers(sel, units, catalog)) > 0
	case modeSpecial:
		return len(specialUnits(sel, units, catalog)) > 0
	}
	return false
}

// patrollers are the selected units a move or patrol order goes to: the mobile
// ones, and factories, whose units then go there or on that patrol. A missile launcher builds
// nothing that leaves it.
func patrollers(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) selection {
	ids := mobileUnits(sel, units, catalog, nil)
	forSelected(factoriesIn(sel, units, catalog), units, func(u *protocol.UnitState) {
		if catalog[u.Def].Magazine == 0 {
			ids = append(ids, u.ID)
		}
	})
	slices.Sort(ids)
	return ids
}

// specialName is what d's special weapon is called.
func specialName(d protocol.DefInfo) string {
	if d.Magazine > 0 {
		return "Missile"
	}
	return "Uber Cannon"
}

// launching reports whether the selection's special order launches a missile.
func launching(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (missile bool) {
	forSelected(specialUnits(sel, units, catalog), units, func(u *protocol.UnitState) { missile = catalog[u.Def].Magazine > 0 })
	return missile
}

// specialUnits are the selected units that the next special order goes to (R3),
// wherever it is sent (specialUnitsFor).
func specialUnits(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) selection {
	return specialUnitsFor(sel, units, catalog, 0)
}

// specialUnitsFor are those for an order on body, 0 for any.
// With only missile launchers selected it is one that has a missile for it, so one
// click is one missile; next to a commander they stay out of its order.
func specialUnitsFor(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID) selection {
	var out, silo selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		switch d := catalog[u.Def]; {
		case d.SpecialRange <= 0 || u.Built < 1 || u.Body == 0:
		case d.Magazine == 0:
			out = append(out, u.ID)
		case u.Ammo > 0 && silo == nil && (body == 0 || reachesBody(u, catalog, body)):
			silo = selection{u.ID}
		}
	})
	if out == nil {
		return silo
	}
	return out
}

// specialCommand fires the selection's special weapons at an enemy, or at the
// ground at pos when target is nil or not an enemy.
func specialCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	target *protocol.UnitState, body protocol.BodyID, pos mathx.Vec3, appendIt bool) (protocol.Command, bool) {
	on := body
	if target != nil {
		on = target.Body
	}
	c := protocol.Command{Player: player, Kind: protocol.CmdSpecial, Units: specialUnitsFor(sel, units, catalog, on), Append: appendIt}
	switch {
	case len(c.Units) == 0:
		return protocol.Command{}, false
	case target != nil && hostile(target.Owner, player):
		c.Target = target.ID
	case body == 0:
		return protocol.Command{}, false
	default:
		c.Body, c.Pos = body, pos
	}
	return c, true
}

// buttonHotkey is the key in a button's tooltip, e.g. "Q" ("" if unbound).
func buttonHotkey(b cmdButton, keys ActionMap) string { return keyName(keys.Key(b.act)) }

// patrolRadius is the surface distance from the drag's center to the cursor,
// both planet-local, on a body of radius bodyR: the patrol circle's radius.
func patrolRadius(center, cursor mathx.Vec3, bodyR float64) float64 {
	if center == (mathx.Vec3{}) || cursor == (mathx.Vec3{}) {
		return 0
	}
	return center.Norm().AngleTo(cursor.Norm()) * bodyR
}

// patrolDragRadius is the radius a finished patrol drag gives: the click
// radius when the mouse barely moved (dragPx below dragThreshold), else the
// dragged radius, at least patrolMinRadius.
func patrolDragRadius(dragged, dragPx float64) float64 {
	if dragPx < dragThreshold {
		return patrolClickRadius
	}
	return max(dragged, patrolMinRadius)
}

// patrolCommand builds a patrol of the circle (center, radius) on body for
// the selection's mobile units and factories (factories get it as a patrol
// rally point). ok is false when nothing in the selection can patrol.
func patrolCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) (protocol.Command, bool) {
	if body == 0 || radius <= 0 || center == (mathx.Vec3{}) {
		return protocol.Command{}, false
	}
	ids := patrollers(sel, units, catalog)
	if len(ids) == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{
		Player: player, Kind: protocol.CmdPatrol, Units: ids,
		Body: body, Pos: center, Radius: radius, Append: appendIt,
	}, true
}

// armed is m when the selection can carry it out, else modeNone.
func (a *App) armed(m orderMode) orderMode {
	if canArm(m, a.input.sel, a.curr.Units, a.catalog) {
		return m
	}
	return modeNone
}

const wholeHint = "the whole planet"

// modeHint is the cursor text for an armed order mode ("" for none).
func modeHint(m orderMode) string {
	switch m {
	case modeMove:
		return "MOVE"
	case modeAttack:
		return "ATTACK"
	case modePatrol:
		return "PATROL"
	case modeReclaim:
		return "RECLAIM"
	case modeRepair:
		return "REPAIR"
	case modeAssist:
		return "ASSIST"
	case modeLoad:
		return "LOAD"
	case modeUnload:
		return "UNLOAD"
	case modeSpecial:
		return "UBER CANNON"
	}
	return ""
}
