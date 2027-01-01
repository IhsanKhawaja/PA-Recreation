package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// inputState is the client's selection, menus and in-progress mouse gestures.
type inputState struct {
	sel         selection
	projected   []projectedUnit // this frame's units in screen space
	dragging    bool            // left button is down
	rightHold   rightHold       // right press in progress: click = orders, drag = camera rotation (CAM3) or a formation line (G15)
	line        formationDrag   // the formation line being drawn (G15)
	rightClick  bool            // a right click (no drag) just finished: give orders this frame
	dragStart   screenPt
	clicks      clickTracker // double-click detection (G2)
	attackMode  bool         // A was pressed: the next right-click is an attack-move
	moveMode    bool         // Q / Move button (G14): the next ground click is a move
	help        orderMode    // Assist, Load or Unload (areahelp.go), else modeNone
	patrolMode  bool         // P / Patrol button (G14): the next ground press-and-drag is a patrol
	specialMode bool         // D / Uber Cannon button (R3): the next click fires the special weapon there
	patrol      patrolDrag   // the patrol or reclaim circle being dragged (G14, R6)
	reclaimMode bool         // C / Reclaim button (R6): the next ground press-and-drag is a circle to reclaim
	repairMode  bool         // comma / Repair button: ... or to repair (repair.go)
	cmdButtons  []cmdButton  // the command panel's buttons for this selection
	cmdFor      buttonsKey   // what cmdButtons was made for
	cmdRows     []screenRect // command panel buttons, when shown (G14, commandpanel.go)
	alert       *alert       // the alert the left button went down on
	pods        []screenRect // every panel's plate, this frame (the selection's is first)
	solid       []screenRect // ... of those, the ones no click goes through
	queued      bool         // the armed order was given with shift: it stays armed until shift comes up
	del         deleteDialog // delete-structures confirmation (G9, deletedialog.go)

	roles       roles          // what the selection can build, this frame
	menuOpen    bool           // build menu shown: the selection has builders (U2)
	kind        protocol.DefID // the kind in the selection that the player picked last, with Tab or on a builder's tab (kinds.go)
	tab         int            // index of the shown tab in roles.tabs, this frame (-1 = none)
	placing     protocol.DefID // structure being placed ("" = none)
	place       placement      // ghost position and validity, when placeShown
	placeShown  bool
	placeBody   protocol.BodyID
	build       buildDrag    // the button is held with a structure picked: it turns, or becomes a line (buildline.go)
	sites       []buildSite  // where structures would go now, when placeShown
	buildRows   []screenRect // build menu rows, when shown
	buildPod    float64      // how wide its plate is, or would be
	buildHeads  []screenRect // the lines with its groups' names, if it has groups
	tabRows     []screenRect // build menu tabs, when two or more builder types are selected
	factoryRows []screenRect // factory panel rows, when shown
	factoryPod  screenRect   // the plate they stand on
	selGroups   []selGroup   // the selection by unit type, this frame (U4, selectionpanel.go)
	selRows     []screenRect // selection panel boxes, one per selGroups entry
	selHealth   []float64    // and each entry's health, 0..1
	factoryHead []string     // the factory panel's text
	preview     selection    // units a drag in progress would select (U7); valid when previewOn
	previewOn   bool

	// Transfer landing preview (T13): selected landers on another body and
	// the cursor on the focused body.
	landing      landing
	landingShown bool
	landingBody  protocol.BodyID
	landingN     int // how many selected units would transfer
}

// patrolDrag is a patrol circle being dragged (G14): center and body from
// the press, radius from the cursor.
type patrolDrag struct {
	on     bool
	body   protocol.BodyID
	center mathx.Vec3        // planet-local
	radius float64           // surface distance, planet units
	whole  bool              // the cursor is past the planet's edge: all of it
	start  screenPt          // where the press was, to tell a click from a drag
	unit   protocol.EntityID // reclaiming: the unit or building the press was on, 0 = none
}

// hintsAtCursor reports whether the text beside the cursor says what a right-click does:
// not over the map, where it would run off the screen, and not with a building in hand,
// which has its own text there.
func (in *inputState) hintsAtCursor(overMap bool) bool { return !overMap && in.placing == "" }

// mode is the armed order mode (G14).
func (in *inputState) mode() orderMode {
	switch {
	case in.patrolMode:
		return modePatrol
	case in.reclaimMode:
		return modeReclaim
	case in.repairMode:
		return modeRepair
	case in.help != modeNone:
		return in.help
	case in.specialMode:
		return modeSpecial
	case in.moveMode:
		return modeMove
	case in.attackMode:
		return modeAttack
	}
	return modeNone
}

// setMode arms m (modeNone cancels) and drops a patrol drag in progress and,
// when arming, a structure picked for placement: the next click is m's.
func (in *inputState) setMode(m orderMode) {
	if m != modeNone {
		in.placing, in.placeShown = "", false
	}
	in.moveMode, in.attackMode, in.patrolMode, in.reclaimMode, in.specialMode = m == modeMove, m == modeAttack, m == modePatrol, m == modeReclaim, m == modeSpecial
	in.repairMode = m == modeRepair
	if in.help = modeNone; m == modeAssist || m == modeLoad || m == modeUnload {
		in.help = m
	}
	in.patrol, in.queued = patrolDrag{}, false
}

// orderGiven is called when the armed order has been given. With shift down it
// stays armed, for the next stop on the way, until shift comes up (shiftUp).
func (in *inputState) orderGiven(shift bool) {
	if !shift {
		in.setMode(modeNone)
		return
	}
	in.patrol, in.queued = patrolDrag{}, true
}

// shiftUp ends a mode that only shift kept armed. A click after that is a click
// again, and not one more order.
func (in *inputState) shiftUp() {
	if in.queued && !in.patrol.on && !in.line.on { // what is being drawn is finished first
		in.setMode(modeNone)
	}
}

// shownSel is the selection to display: the drag preview while a box is being
// dragged, the real selection otherwise.
func (in *inputState) shownSel() selection {
	if in.previewOn {
		return in.preview
	}
	return in.sel
}

// onPanel reports whether p is on a plate or a tab, so that a panel hides what is there.
func (in *inputState) onPanel(p screenPt) bool {
	return hitRow(in.pods, p) >= 0 || hitRow(in.tabRows, p) >= 0
}

// buttonSlack is how far around a button a click still isn't one on the ground,
// in design pixels: more than half the way to the next button.
const buttonSlack = 6.0

// onButton reports whether a click at p is the panels': on a tile, a tab, an order
// button or a selection box, just beside one, or on the lesson's text. Anywhere
// else on a plate it goes to the unit or the ground behind it.
func (in *inputState) onButton(p screenPt) bool {
	if hitRow(in.solid, p) >= 0 {
		return true
	}
	s := px(buttonSlack)
	for _, row := range [...][]screenRect{in.buildRows, in.factoryRows, in.tabRows, in.cmdRows, in.selRows} {
		for _, r := range row {
			if p.X >= r.Min.X-s && p.X <= r.Max.X+s && p.Y >= r.Min.Y-s && p.Y <= r.Max.Y+s {
				return true
			}
		}
	}
	return false
}

// dragRect returns the box being dragged, and whether it is past the threshold.
func (in *inputState) dragRect(mouse screenPt) (screenRect, bool) {
	if !in.dragging || in.dragStart.dist(mouse) < dragThreshold {
		return screenRect{}, false
	}
	return rectFrom(in.dragStart, mouse), true
}

func mousePt() screenPt {
	m := cursor() // zoom.go
	return screenPt{float64(m.X), float64(m.Y)}
}

func shiftDown() bool { return rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) }

// camView returns the current camera in sim vector types.
func (a *App) camView() camView {
	c := a.camera3D()
	pos, target := mvec(c.Position), mvec(c.Target)
	fwd := target.Sub(pos).Norm()
	right := fwd.Cross(mvec(c.Up)).Norm()
	return camView{Pos: pos, Forward: fwd, Up: right.Cross(fwd)}
}

// projector maps world points to this frame's screen.
func (a *App) projector() projectFunc {
	return lensOf(a.camera3D(), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())).toScreen
}

// projectShown finds every unit's place on the screen for clicks, icons and
// health bars. Those who only watch need the last two as well, so it isn't
// part of handleInput.
func (a *App) projectShown(alpha float64) {
	in := &a.input
	body := func(id protocol.BodyID) (mathx.Vec3, float64) {
		if _, ok := findBody(a.curr, id); !ok {
			return mathx.Vec3{}, 0 // in transit (body 0): nothing hides it
		}
		return a.bodyPos(id, alpha), a.bodyRadius(id)
	}
	in.projected = projectUnits(a.units, a.camView(), a.projector(), body, in.projected[:0])
	hideOtherBodies(in.projected, a.units, a.focus)
	for i := range in.projected { // I1: icons are what is on screen, so they are what is clicked
		if v := &a.units[i]; v.iconic() {
			in.projected[i].Radius = max(in.projected[i].Radius, v.iconPx/2)
		}
	}
}

// handleInput reads mouse and keyboard for selection, menus and orders. It
// must run after interpolateUnits, updateHover and projectShown for this frame. Orders go
// out only through a.pending.
func (a *App) handleInput(alpha float64) {
	in := &a.input
	if spectating(a.curr, localPlayer) {
		a.spectatorInput()
		return
	}
	if a.curr.Landing.On { // G12: the game hasn't begun
		a.landingInput()
		return
	}
	if a.ramInput(alpha) { // ramdraw.go: in either view
		in.sel = in.sel.prune(a.curr.Units, localPlayer)
		return
	}
	if a.sys.on { // CAM1: commands and selection are disabled in system view
		in.dragging, in.placeShown, in.landingShown, in.line, in.build = false, false, false, formationDrag{}, buildDrag{}
		in.sel = in.sel.prune(a.curr.Units, localPlayer)
		if al, ok := a.alertUnder(mousePt()); ok && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			a.clickAlert(al)
		}
		return
	}
	a.demoSetup()
	in.sel = in.sel.prune(a.curr.Units, localPlayer)

	project := a.projector()
	in.roles = selectionRolesOf(in.sel, a.curr.Units, a.catalog, in.kind)
	if a.curr.Left() < 2 { // nowhere to send an IPBM
		in.roles.factoryMenu = slices.DeleteFunc(in.roles.factoryMenu, func(d protocol.DefInfo) bool { return d.Interplanetary })
	}
	if !slices.ContainsFunc(a.curr.Bodies, func(b protocol.BodyState) bool { return b.Engines > 0 && !b.Broken(a.curr.Tick) }) { // nothing to push
		for i := range in.roles.tabs {
			t := &in.roles.tabs[i]
			t.menu = slices.DeleteFunc(t.menu, func(d protocol.DefInfo) bool { return d.Engine })
			t.groups = groupSpans(t.menu)
		}
	}
	in.tab = activeTab(in.roles.tabs, in.kind)
	in.menuOpen = in.tab >= 0 // the build menu follows the selection (U2)
	in.panelOfKind(a.curr.Units, a.catalog)
	a.sandboxMenu() // sandbox.go
	in.previewOn = false
	if _, ok := in.dragRect(mousePt()); ok { // U7: live preview of what the release will select
		in.preview = dragResult(in.sel, in.projected, in.dragStart, mousePt(), shiftDown(), localPlayer)
		in.previewOn = true
	}
	in.selGroups = selectionGroups(in.shownSel(), a.curr.Units, a.catalog)
	if !in.menuOpen {
		in.placing = ""
	}
	if m := in.mode(); m != modeNone && a.armed(m) == modeNone { // whoever it was for is gone
		in.setMode(modeNone)
	}

	mouse, shift := mousePt(), shiftDown()
	if !shift {
		in.shiftUp()
	}

	// Keys go through the action map and the context keymap (hud.go). Esc
	// and Tab were handled before this (menuKeys, pausemenudraw.go).
	for _, k := range a.pressed {
		if in.del.open() { // the dialog is modal for keys: Enter confirms, the rest is swallowed
			if cmd, ok := in.del.key(a.keys.ActionsFor(k), localPlayer); ok {
				a.pending = append(a.pending, cmd)
				a.alerts.noteDeleted(deletableStructures(cmd.Units, a.curr.Units, a.catalog, localPlayer)) // a titan's frame may have got up meanwhile
			}
			continue
		}
		stack := contextStack(in.placing != "", in.menuOpen, len(in.roles.factories) > 0, len(in.sel) > 0)
		act := resolveKey(stack, k, a.keys, tabMenu(in.roles.tabs, in.tab), in.roles.factoryMenu)
		if act.kind == actNone && a.keys.Bound(ActIdleBuilders, k) {
			a.pick(pickIdleBuilders, false)
			continue
		}
		a.doAction(act, shift)
	}
	a.layoutPanels()
	if in.del.open() { // and for the mouse
		in.dragging, in.placeShown, in.landingShown, in.line, in.build = false, false, false, formationDrag{}, buildDrag{}
		in.patrol, in.rightHold, in.rightClick = patrolDrag{}, rightHold{}, false
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			in.del.click(mouse)
		}
		return
	}

	// Placement preview.
	a.updatePlacing(mouse, shift, alpha, project) // buildlinedraw.go

	// Transfer landing preview (transfer.go): where selected landers would land.
	in.landingShown = false
	if in.placing == "" && a.hover.ok {
		if n := len(transferUnits(in.sel, a.curr.Units, a.catalog, a.hover.planet.body, shift)); n > 0 {
			pm := a.hover.planet
			env := placeEnv{td: &pm.terrain, loc: pm.loc, surface: pm.surface}
			in.landing, in.landingShown, in.landingBody, in.landingN = landing{Pos: a.hover.local, OK: true, Orbit: true}, true, pm.body, n
			if lands(in.sel, a.curr.Units, a.catalog) {
				in.landing = env.transferLanding(a.hover.local)
			}
		}
	}

	buildRow, factoryRow, tabRow := hitRow(in.buildRows, mouse), hitRow(in.factoryRows, mouse), hitRow(in.tabRows, mouse)
	selRow, cmdRow := hitRow(in.selRows, mouse), hitRow(in.cmdRows, mouse)
	alert, onAlert := a.alertUnder(mouse) // orders and placing go through it
	overUI := in.onButton(mouse)

	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		in.alert = nil
		switch {
		case in.line.on:
			in.dropLine() // a left click takes the line back
		case onAlert && in.placing == "" && in.mode() == modeNone:
			in.alert = &alert // once the button comes up; a drag from here draws a box as from anywhere
			in.dragging, in.dragStart = true, mouse
		case a.sandboxClick(mouse):
		case tabRow >= 0 && a.sandboxOpen():
			a.sand.tab, a.sand.taker, in.placing = tabRow, false, ""
		case tabRow >= 0:
			// Switch builder type. A structure being placed stays picked only
			// if the new tab offers it too.
			in.tab, in.kind = tabRow, in.roles.tabs[tabRow].def.ID
			if !slices.ContainsFunc(tabMenu(in.roles.tabs, in.tab), func(d protocol.DefInfo) bool { return d.ID == in.placing }) {
				in.placing = ""
			}
		case selRow >= 0:
			// Selection panel (U4): narrow to that type, shift = deselect it.
			if shift {
				in.sel = removeGroup(in.sel, in.selGroups[selRow])
			} else if len(in.selGroups) == 1 { // that is all there is: go there
				a.goToUnits(in.selGroups[0])
			} else {
				in.sel = narrowTo(in.selGroups[selRow])
			}
		case buildRow >= 0:
			a.sand.taker = false
			a.doAction(action{kind: actPickStructure, def: tabMenu(in.roles.tabs, in.tab)[buildRow].ID}, shift)
		case factoryRow >= 0:
			a.doAction(action{kind: actQueueUnit, def: in.roles.factoryMenu[factoryRow].ID}, shift)
		case cmdRow >= 0:
			a.doAction(action{kind: in.cmdButtons[cmdRow].kind}, shift)
		case a.mini.over && in.mode() != modeNone:
			a.modeClick(mouse, shift) // the armed order, given on the map
		case overUI: // between two buttons, or on the map (mapInput)
		case in.placing != "":
			a.pressPlacing(mouse, shift) // the order goes out when the button comes up
		case in.mode() != modeNone:
			a.modeClick(mouse, shift) // G14: give the armed order, or cancel off the planet
		default:
			in.dragging, in.dragStart = true, mouse
		}
	}
	a.releasePlacing(shift)
	if in.dragging && rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		in.dragging = false
		isClick := in.dragStart.dist(mouse) < dragThreshold
		done := isClick && in.alert != nil
		if done {
			a.clickAlert(*in.alert)
		} else if isClick && in.clicks.click(rl.GetTime(), mouse) {
			viewport := screenRect{Max: screenPt{float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())}}
			in.sel, done = doubleClickSelect(in.sel, in.projected, mouse, shift, localPlayer, viewport)
		}
		if !isClick {
			in.clicks = clickTracker{} // a drag never starts a double-click
		}
		if !done {
			in.sel = leftRelease(in.sel, in.projected, in.dragStart, mouse, shift, localPlayer)
		}
	}

	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		switch {
		case in.build.on:
			in.dropBuildDrag() // a right click takes the drag back
		case selRow >= 0: // selection panel (U4): deselect that type
			in.sel = removeGroup(in.sel, in.selGroups[selRow])
		case factoryRow >= 0:
			if cmd, ok := queueCommand(localPlayer, in.roles.factories, in.roles.factoryMenu[factoryRow].ID, queueBatch(shift), true); ok {
				a.pending = append(a.pending, cmd)
			}
		}
	}
	a.updatePatrolDrag(mouse, shift)
	a.updateFormation(shift)

	if in.rightClick { // CAM3: orders and placing-cancel fire on release, only if the mouse did not drag
		switch {
		case overUI && !a.mini.over:
		case a.sand.taker:
			a.sand.taker = false
		case in.placing != "":
			in.placing = ""
		case in.patrolMode, in.reclaimMode, in.repairMode:
			if h := a.hoveredTakeable(); in.reclaimMode && h != nil {
				a.dismantle(h.ID, shift)
			} else if a.hover.ok { // G14: a right click patrols (or reclaims, R6) the click-radius circle
				a.givePatrol(a.hover.planet.body, a.hover.local, patrolClickRadius, shift)
			}
		case in.help != modeNone:
			if a.hover.ok {
				var on protocol.EntityID
				if a.hoverUnit >= 0 {
					on = a.units[a.hoverUnit].state.ID
				}
				a.pending = append(a.pending, a.helpOne(in.help, on, a.hover.planet.body, a.hover.local, shift)...)
				in.orderGiven(shift)
			}
		case in.specialMode:
			a.fireSpecial(shift)
		default:
			// Attack, assist, follow, rally or move, by selection and target (rightclick.go).
			tgt := rightClickTarget{ground: a.hover.ok}
			if a.hover.ok {
				tgt.body, tgt.pos = a.hover.planet.body, a.hover.local
			}
			if a.hoverUnit >= 0 {
				st := a.units[a.hoverUnit].state
				tgt.unit = &st
			} else if i := a.hoverGhost; i >= 0 && i < len(a.ghosts) {
				g := a.ghosts[i].state
				tgt.ghost = &g
			} else if a.hoverWreck != nil {
				tgt.wreck = a.hoverWreck.id
			}
			kind, cmds := rightClickCommands(localPlayer, in.sel, a.curr.Units, a.catalog, tgt, in.attackMode, shift)
			if kind == rcMove {
				// Selected landers on another body transfer here (transfer.go),
				// to the previewed spot: snapped to land, or not at all on open water.
				if in.landingShown && in.landingBody == tgt.body && in.landing.OK {
					if cmd, ok := transferCommand(localPlayer, in.sel, a.curr.Units, a.catalog, tgt.body, in.landing.Pos, shift); ok {
						a.pending = append(a.pending, cmd)
						cmds = without(cmds, cmd.Units)
					}
				}
			}
			a.pending = append(a.pending, a.paced(cmds)...)
			if kind != rcNone && in.mode() != modeNone {
				in.orderGiven(shift)
			}
		}
	}
}

// spectatorInput replaces handleInput once the local player can no longer
// play (game over or eliminated): no orders, no menus, only restart (Esc still opens the pause menu).
// The camera keeps working (it reads its own input in OrbitCamera.Update).
func (a *App) spectatorInput() {
	a.input.enterSpectator()
	if al, ok := a.alertUnder(mousePt()); ok && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		a.clickAlert(al) // a ping
	}
	a.pending = a.pending[:0]
	for _, k := range a.pressed {
		if spectatorKey(a.keys.ActionsFor(k), a.canRestart() && a.overShown() && !a.graphsUp()) == specRestart {
			a.restartReq = true
		}
	}
}

// queueBatch is how many units one click or hotkey queues (shift = 5).
func queueBatch(shift bool) int {
	if shift {
		return 5
	}
	return 1
}

// doAction applies a resolved hotkey or panel click.
func (a *App) doAction(act action, shift bool) {
	in := &a.input
	switch act.kind {
	case actStop:
		if o := ramOrderOf(&a.curr, in.sel, localPlayer, a.catalog); o.going && !o.last {
			a.pending = append(a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdStop, Units: o.ids[:1]})
		} else if len(mobileUnits(in.sel, a.curr.Units, a.catalog, nil)) == 0 { // only factories, or nobody who can stop
			a.pending = append(a.pending, clearQueues(localPlayer, in.sel, a.curr.Units, a.catalog)...)
		} else if cmd, ok := stopCommand(localPlayer, in.sel); ok {
			a.pending = append(a.pending, cmd)
		}
		in.setMode(modeNone)
	case actHold:
		a.holdPosition()
	case actAttackMove:
		in.setMode(a.armed(modeAttack))
	case actMove:
		in.setMode(a.armed(modeMove))
	case actPatrol:
		in.setMode(a.armed(modePatrol))
	case actReclaim:
		in.setMode(a.armed(modeReclaim))
	case actRepair:
		in.setMode(a.armed(modeRepair))
	case actAssist:
		in.setMode(a.armed(modeAssist))
	case actLoad:
		in.setMode(a.armed(modeLoad))
	case actUnload:
		in.setMode(a.armed(modeUnload))
	case actLoadKey:
		m := a.armed(modeUnload)
		if in.mode() == modeUnload && a.armed(modeLoad) != modeNone || m == modeNone {
			m = a.armed(modeLoad)
		}
		in.setMode(m)
	case actSpecial:
		if ramOrderOf(&a.curr, in.sel, localPlayer, a.catalog).ready() {
			a.aimRam()
			return
		}
		if detonateKey(in.sel, a.curr.Units, a.catalog) == ActSpecial && a.detonate() {
			return
		}
		in.setMode(a.armed(modeSpecial))
	case actPower:
		if cmd, _, ok := powerCommand(localPlayer, in.sel, a.curr.Units, a.catalog); ok {
			a.pending = append(a.pending, cmd)
		}
	case actFire:
		if cmd, ok := fireCommand(localPlayer, in.sel, a.curr.Units, a.catalog); ok {
			a.pending = append(a.pending, cmd)
		}
	case actRepeat:
		if cmd, ok := repeatCommand(localPlayer, in.sel, a.curr.Units, a.catalog); ok {
			a.pending = append(a.pending, cmd)
		}
	case actDelete:
		if ids := deletableStructures(in.sel, a.curr.Units, a.catalog, localPlayer); len(ids) > 0 {
			in.del.request(ids)
		} else {
			a.detonate()
		}
	case actDetonate:
		a.detonate()
	case actPickStructure:
		in.placing = act.def
		in.setMode(modeNone)
	case actQueueUnit:
		if cmd, ok := queueCommand(localPlayer, in.roles.factories, act.def, queueBatch(shift), false); ok {
			if ctrlDown() { // out of turn, once
				cmd.Kind = protocol.CmdQueueFirst
			}
			a.pending = append(a.pending, cmd)
		}
	}
}

var (
	selectColor = rl.NewColor(120, 255, 140, 255)
	attackColor = rl.NewColor(255, 110, 90, 255)
)

// drawSelection draws what startMarks prepared (order lines, a ring on the
// surface under each selected unit, what they see) and a line to the rally
// point of each selected factory that has one (3D pass).
func (a *App) drawSelection(alpha float64) {
	marks := a.finishMarks()
	if marks {
		a.decals.crowd.drawPart(0)
	}
	if len(a.input.sel) == 0 {
		return
	}
	if in := &a.input; in.landingShown {
		a.drawLandingGhost(alpha)
	}
	for i := range a.units {
		v := &a.units[i]
		if !a.decals.picked[i] {
			continue
		}
		if v.state.Rally != (mathx.Vec3{}) && v.state.Body != 0 {
			a.drawRally(v, alpha)
		}
	}
	a.drawPatrolDrag(alpha) // G14
	if marks {
		a.decals.crowd.drawPart(1) // the formation line (G15)
	}
	a.drawReaches(alpha) // ranges.go
	a.drawSpecialReach(alpha)
	a.drawLandings(alpha) // nuke.go
}

var rallyDecals decalBatch

var rallyColor = rl.NewColor(110, 200, 255, 255)

// drawLandingGhost draws the transfer landing preview: a ring and post at
// the landing spot, green when the sim will accept it and red on open water,
// and a line from the cursor when the spot was snapped to the shore.
func (a *App) drawLandingGhost(alpha float64) {
	in := &a.input
	col := ghostOK
	if !in.landing.OK {
		col = ghostBad
	}
	col.A = 255
	center := a.bodyPos(in.landingBody, alpha)
	up := in.landing.Pos.Norm()
	at := center.Add(in.landing.Pos).Add(up.Scale(1.5))
	b := &placeDecals
	b.reset()
	b.ring(a.surfaceOf(in.landingBody), center, in.landing.Pos, 10, 0.9, 48, col)
	b.ring(a.surfaceOf(in.landingBody), center, in.landing.Pos, 14, 0.9, 48, col)
	b.draw(a.camView().Pos)
	rl.DrawLine3D(vec(at), vec(at.Add(up.Scale(30))), col)
	rl.DrawSphere(vec(at.Add(up.Scale(30))), 3, col)
	if in.landing.Snapped && a.hover.ok {
		rl.DrawLine3D(vec(center.Add(a.hover.local).Add(up.Scale(1.5))), vec(at), col)
	}
}

const rallyLineW = 0.9 // rally line width, planet units

// rallyArc is the factory-to-rally line: a great-circle arc projected onto
// the terrain (L3), so it follows hills instead of cutting through them.
func rallyArc(dst []mathx.Vec3, surf surfaceFunc, from, rally mathx.Vec3) []mathx.Vec3 {
	return queueArc(dst, surf, from, rally, queueArcStep)
}

var rallyPts []mathx.Vec3

// drawRally draws where a selected factory sends its units: a line over the
// ground from stop to stop in each order's color, two painted rings and a post at
// the first one (the rally point), and a ring at every other.
func (a *App) drawRally(v *unitView, alpha float64) {
	body, from := v.state.Body, v.ground
	if to := v.state.RallyBody; to != 0 { // a unit cannon's, on another body: no line leads there
		body, from = to, a.bodyPos(to, alpha).Add(v.state.Rally)
	}
	origin := a.bodyPos(body, alpha)
	surf := a.surfaceOf(body)
	b := &rallyDecals
	b.reset()
	stops := v.state.Stops
	if len(stops) == 0 {
		rallyOnly[0] = protocol.OrderState{Kind: protocol.OrderMove, Pos: v.state.Rally}
		stops = rallyOnly[:]
	}
	at := from.Sub(origin)
	for i, o := range stops {
		col := rallyStopColor(o.Kind)
		rallyPts = rallyArc(rallyPts[:0], surf, at, o.Pos)
		b.polyline(origin, rallyPts, rallyLineW, col)
		if at = o.Pos; o.Radius > 0 { // G14: the circle new units patrol
			b.ring(surf, origin, o.Pos, o.Radius, 0.9, 64, orderPatrolColor)
		}
		b.ring(surf, origin, o.Pos, 4, 0.7, 32, col)
		if i > 0 {
			continue
		}
		b.ring(surf, origin, o.Pos, 6, 0.7, 40, col)
		top, up := origin.Add(rallyPts[len(rallyPts)-1]), o.Pos.Norm()
		rl.DrawLine3D(vec(top), vec(top.Add(up.Scale(12))), col)
	}
	if first := routeStart(stops); first >= 0 { // and round again
		rallyPts = rallyArc(rallyPts[:0], surf, at, stops[first].Pos)
		b.polyline(origin, rallyPts, rallyLineW, orderPatrolColor)
	}
	b.draw(a.camView().Pos)
}

var rallyOnly [1]protocol.OrderState

// rallyStopColor is the color of one of a factory's standing orders: a move is the
// rally point's, the others as for units.
func rallyStopColor(k protocol.OrderKind) rl.Color {
	if col, ok := orderColor(k); ok && k != protocol.OrderMove {
		return col
	}
	return rallyColor
}

// routeStart is where the patrol route begins that stops end with, -1 if they don't.
func routeStart(stops []protocol.OrderState) int {
	i := len(stops)
	for i > 0 && stops[i-1].Kind == protocol.OrderPatrol {
		i--
	}
	if len(stops)-i < 2 {
		return -1
	}
	return i
}

// drawSelectionOverlay draws the drag box and mode text (2D pass).
func (a *App) drawSelectionOverlay() {
	a.idle.covered = false
	mouse := mousePt()
	if r, ok := a.input.dragRect(mouse); ok {
		x, y := int32(r.Min.X), int32(r.Min.Y)
		w, h := int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
		fillBox(x, y, w, h, rl.NewColor(120, 255, 140, 40))
		strokeBox(x, y, w, h, selectColor)
	}
	// The selection count lives in the U4 selection panel; only the
	// transfer hint is drawn top left.
	if len(a.input.sel) > 0 {
		if t := transferHint(a.input.sel, &a.curr, a.cfg.TickRate); t != "" {
			a.idle.covered = true
			shadowText(faceBody, t, int32(px(18)), int32(infoLine(1)), lineSize(16), selectColor)
		} else if t := gateStatus(a.input.sel, a.curr.Units, a.catalog); t != "" {
			a.idle.covered = true
			shadowText(faceBody, t, int32(px(18)), int32(infoLine(1)), lineSize(16), selectColor)
		}
	}
	if a.catalog[a.input.placing].Breaks > 0 && a.hover.ok { // planetbreak.go
		a.cursorText(breakHint(&a.curr, a.hover.planet.body, localPlayer), screenPt{mouse.X, mouse.Y + float64(lineSize(16)) + 2}, visorWarn)
	}
	if !a.input.hintsAtCursor(a.mini.over) || a.ping.armed {
		return
	}
	if a.hoverUnit >= 0 && a.input.mode() == modeNone && len(a.input.roles.builders) > 0 {
		if h := a.units[a.hoverUnit].state; allied(h.Owner, localPlayer) && heals(&h, a.catalog) {
			a.cursorText("Repair", mouse, selectColor)
		} else if allied(h.Owner, localPlayer) && assistable(h, a.catalog) {
			a.cursorText("Assist", mouse, selectColor)
		}
	}
	if a.hoverUnit >= 0 && a.input.mode() == modeNone {
		if h := a.units[a.hoverUnit].state; h.Owner == localPlayer && a.input.sel.has(h.ID) && h.Rally != (mathx.Vec3{}) &&
			len(mobileUnits(a.input.sel, a.curr.Units, a.catalog, nil)) == 0 {
			text := "Clear rally point"
			if len(h.Stops) > 1 {
				text = "Clear their orders"
			}
			if a.catalog[h.Def].Holds > 0 {
				text = "Hold the units for a salvo"
			}
			a.cursorText(text, mouse, rallyColor)
		}
	}
	if a.hoverUnit >= 0 && a.input.mode() == modeNone && len(a.input.roles.factories) > 0 {
		h := a.units[a.hoverUnit].state
		if kind, _ := rightClickCommands(localPlayer, a.input.sel, a.curr.Units, a.catalog, rightClickTarget{unit: &h}, false, false); kind == rcRallyWith {
			text := "New units follow it"
			if a.catalog[h.Def].Kind == protocol.DefStructure {
				text = "New builders help here"
			}
			a.cursorText(text, mouse, rallyColor)
		}
	}
	if a.input.mode() == modeNone && a.hoverUnit < 0 && a.hover.ok && !a.input.onButton(mouse) && onlyCannons(a.input.sel, a.curr.Units, a.catalog) {
		a.cursorText("Fire the units here", mouse, rallyColor)
	}
	if m := a.input.mode(); (m == modeNone || m == modeMove || m == modeAttack) && !a.input.landingShown && len(a.input.sel) > 0 {
		t := ""
		if a.hoverUnit < 0 {
			if a.hover.ok {
				if t = wayHint(a.input.sel, a.curr.Units, a.catalog, a.hover.planet.body); t == "" {
					t = aheadHint(a.input.sel, a.curr.Units, a.hover.planet.body)
				}
				if t == "" && m == modeNone {
					t = transportHint(a.input.sel, a.curr.Units, a.catalog, nil, a.hover.planet.body)
				}
			}
		} else if h := a.units[a.hoverUnit].state; m == modeNone && allied(h.Owner, localPlayer) && a.catalog[h.Def].Teleporter {
			t = gateHint(a.input.sel, a.curr.Units, a.catalog, &h)
		} else if m == modeMove && len(enemyGateCommands(localPlayer, a.input.sel, a.curr.Units, a.catalog, &h, false)) > 0 {
			t = "Go through the enemy's teleporter"
		} else if m == modeNone && h.Owner == localPlayer {
			t = transportHint(a.input.sel, a.curr.Units, a.catalog, &h, h.Body)
		}
		if t != "" {
			a.cursorText(t, screenPt{mouse.X, mouse.Y + float64(lineSize(16)) + 2}, selectColor)
		}
	}
	if in := &a.input; in.landingShown && in.mode() == modeNone {
		col := selectColor
		if !in.landing.OK {
			col = warnCol
		}
		a.cursorText(landingHint(in.landing, in.landingN), mouse, col)
	}
	if a.input.line.shown {
		a.cursorText(a.formationHint(), mouse, modeColor(a.formationMode()))
	} else if m := a.input.mode(); m != modeNone && a.input.patrol.whole {
		a.cursorText(wholeHint, mouse, modeColor(m))
	} else if m != modeNone && !a.input.patrol.on {
		hint, col := modeHint(m), modeColor(m)
		if m == modeSpecial && launching(a.input.sel, a.curr.Units, a.catalog) {
			here, across := launchKinds(a.input.sel, a.curr.Units, a.catalog)
			on := protocol.BodyID(0)
			if a.hover.ok {
				on = a.hover.planet.body
			}
			hint, _ = launchHint(here, across, on != 0, len(specialUnitsFor(a.input.sel, a.curr.Units, a.catalog, on)) > 0)
			col = nukeColor
		} else if m == modeSpecial && a.specialTooFar() {
			hint, col = "UBER CANNON: walks closer first", visorWarm
		} else if h := a.hoveredTakeable(); m == modeReclaim && h != nil {
			hint = takeHint(h, a.catalog)
		}
		a.cursorText(hint, mouse, col)
	}
}
