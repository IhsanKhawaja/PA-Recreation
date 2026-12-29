package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Command panel and patrol drag: the raylib side of commandpanel.go (G14).

// layoutCommandPanel places the order buttons for this frame's selection, the
// last row ending at bottom. Above a factory's panel they are lower.
func (a *App) layoutCommandPanel(bottom float64) {
	in := &a.input
	in.cmdButtons = buttonsFor(in.sel, a.curr.Units, a.catalog)
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	low := len(in.factoryRows) > 0
	in.cmdRows = append(in.cmdRows[:0], commandPanelRects(len(in.cmdButtons), sw, bottom, low)...)
	if len(in.cmdRows) == 0 {
		return
	}
	pod := screenRect{Min: screenPt{sw - podWidth(), in.cmdRows[0].Min.Y - px(32)}, Max: screenPt{sw + px(10), sh + px(12)}}
	if low {
		pod.Max.Y = bottom + px(14)
	}
	in.cmdPod = pod
	in.pods = append(in.pods, pod)
}

// drawCommandPanel draws the orders as push buttons with their hotkeys and a
// lamp in the order's color; the armed mode's button is lit (2D pass).
func (a *App) drawCommandPanel() {
	in := &a.input
	if len(in.cmdRows) == 0 {
		return
	}
	pod := in.cmdPod
	armorPlate(pod, shapeLeft, paintSteel, 46, 16, rl.White)
	armorHazard(boxAt(pod.Min.X+px(62), pod.Min.Y+px(11), px(340), px(10)))
	armorBolt(pod.Min.X+px(20), pod.Min.Y+px(58))
	armorBolt(pod.Max.X-px(26), pod.Min.Y+px(17))
	mouse := mousePt()
	for i, r := range in.cmdRows {
		b := in.cmdButtons[i]
		if r.contains(mouse) {
			touch(r)
		}
		x, w, h := (r.Min.X+r.Max.X)/2, r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		p, col := paintDark, armorDim
		switch {
		case b.on || b.mode != modeNone && in.mode() == b.mode:
			p, col = paintHot, rl.White
		case r.contains(mouse):
			p, col = paintSteel, rl.White
		}
		lamp := modeColor(b.mode)
		if b.on {
			lamp = selectColor
		}
		armorPlate(r, shapeCut, p, 12, 6, rl.White)
		armorLamp(boxAt(r.Min.X+px(14), r.Min.Y+px(12), w-px(28), math.Max(3, px(8))), lamp)
		key, label := 50.0, r.Max.Y-px(24)
		if h < px(120) {
			key, label = 34, r.Max.Y-px(17)
		}
		stamp(faceBold, fitFace(faceBold, buttonHotkey(b, a.keys), armorSize(key), int32(w-px(16))), x, (r.Min.Y+px(20)+label-px(10))/2, key, rl.White, alignMid)
		stamp(faceBody, fitFace(faceBody, b.label, armorSize(22), int32(w-px(10))), x, label, 22, col, alignMid)
	}
}

// modeColor is an order mode's accent color (its order line color).
func modeColor(m orderMode) rl.Color {
	switch m {
	case modeMove:
		return orderMoveColor
	case modeAttack:
		return attackColor
	case modePatrol:
		return orderPatrolColor
	case modeReclaim:
		return orderReclaimColor
	case modeRepair:
		return orderRepairColor
	case modeSpecial:
		return orderSpecialColor
	}
	return rl.NewColor(213, 219, 226, 255)
}

// modeClick handles a left click on the world while an order mode is armed:
// a move or attack-move to the ground point, or the start of a patrol drag.
// Off the planet it cancels the mode. Shift keeps the mode armed while it is
// down (queueing).
func (a *App) modeClick(mouse screenPt, shift bool) {
	in := &a.input
	if in.mode() == modeSpecial && (a.hover.ok || a.hoverUnit >= 0) {
		a.fireSpecial(shift)
		return
	}
	if !a.hover.ok {
		in.setMode(modeNone)
		return
	}
	body, pos := a.hover.planet.body, a.hover.local
	switch in.mode() {
	case modePatrol, modeReclaim, modeRepair:
		in.patrol = patrolDrag{on: true, body: body, center: pos, start: mouse}
	case modeAttack: // a click is an attack-move, a drag the circle to clear
		in.patrol = patrolDrag{on: true, body: body, center: pos, start: mouse}
	case modeMove:
		tgt := rightClickTarget{ground: true, body: body, pos: pos}
		kind, cmds := rightClickCommands(localPlayer, in.sel, a.curr.Units, a.catalog, tgt, false, shift)
		a.pending = append(a.pending, a.paced(cmds)...)
		if kind != rcNone {
			in.orderGiven(shift)
		}
	}
}

// fireSpecial orders the selection's special weapons to fire at what is under
// the cursor (R3). Shift keeps the mode armed while it is down.
func (a *App) fireSpecial(shift bool) {
	in := &a.input
	var t *protocol.UnitState
	if a.hoverUnit >= 0 {
		t = &a.units[a.hoverUnit].state
	}
	var body protocol.BodyID
	if a.hover.ok {
		body = a.hover.planet.body
	}
	cmd, ok := specialCommand(localPlayer, in.sel, a.curr.Units, a.catalog, t, body, a.hover.local, shift)
	if ok {
		a.pending = append(a.pending, cmd)
	} else if launching(in.sel, a.curr.Units, a.catalog) {
		return // no missile goes there: stay armed, the hint says why
	}
	in.orderGiven(shift)
}

// drawSpecialReach paints how far the selection's special weapons reach while
// one is being aimed, and the ground its shot would hurt (3D pass).
func (a *App) drawSpecialReach(alpha float64) {
	if a.input.mode() != modeSpecial {
		return
	}
	b := &patrolDecals
	b.reset()
	cam := a.camView().Pos
	col := modeColor(modeSpecial)
	if launching(a.input.sel, a.curr.Units, a.catalog) {
		col = nukeColor
	}
	ring := func(body protocol.BodyID, at mathx.Vec3, r float64) {
		origin := a.bodyPos(body, alpha)
		b.ring(a.surfaceOf(body), origin, at, r, decalWidth(cam.Dist(origin.Add(at)), orderMarkerPx, orderMarkerMinW), 96, col)
	}
	splash := 0.0
	for _, id := range specialUnits(a.input.sel, a.curr.Units, a.catalog) {
		if i := findView(a.units, id); i >= 0 {
			v := &a.units[i]
			if v.info.Magazine == 0 { // a missile reaches everywhere
				ring(v.state.Body, v.state.Pos, v.info.SpecialRange)
			}
			splash = max(splash, v.info.SpecialRadius)
		}
	}
	if a.hover.ok && len(specialUnitsFor(a.input.sel, a.curr.Units, a.catalog, a.hover.planet.body)) > 0 {
		ring(a.hover.planet.body, a.hover.local, splash)
	}
	b.draw(cam)
}

// updatePatrolDrag follows the cursor while a patrol circle is dragged and
// gives the patrol when the left button is up again.
func (a *App) updatePatrolDrag(mouse screenPt, shift bool) {
	p := &a.input.patrol
	if !p.on {
		return
	}
	if a.hover.ok && a.hover.planet.body == p.body {
		p.radius = patrolRadius(p.center, a.hover.local, a.bodyRadius(p.body))
	}
	if rl.IsMouseButtonDown(rl.MouseButtonLeft) || demoPatrol.mode != "" {
		return // the -demo-patrol screenshot holds its drag
	}
	if a.input.attackMode && p.start.dist(mouse) < dragThreshold {
		kind, cmds := rightClickCommands(localPlayer, a.input.sel, a.curr.Units, a.catalog, rightClickTarget{ground: true, body: p.body, pos: p.center}, true, shift)
		a.pending = append(a.pending, a.paced(cmds)...)
		if p.on = false; kind != rcNone {
			a.input.orderGiven(shift)
		}
		return
	}
	a.givePatrol(p.body, p.center, patrolDragRadius(p.radius, p.start.dist(mouse)), shift)
}

// givePatrol sends a patrol of (center, radius) for the selection, or the
// order for that circle of another mode. Shift
// keeps the mode armed while it is down.
func (a *App) givePatrol(body protocol.BodyID, center mathx.Vec3, radius float64, shift bool) {
	in := &a.input
	give := patrolCommand
	if in.reclaimMode { // R6: the same circle, for the builders
		give = reclaimCommand
	} else if in.repairMode {
		give = repairCommand
	} else if in.attackMode {
		give = areaAttackCommand
	}
	if cmd, ok := give(localPlayer, in.sel, a.curr.Units, a.catalog, body, center, radius, shift); ok {
		a.pending = append(a.pending, cmd)
	}
	in.orderGiven(shift)
}

var patrolDecals decalBatch

// drawPatrolDrag paints the patrol circle being dragged on the terrain, with
// a small marker at its center (3D pass).
func (a *App) drawPatrolDrag(alpha float64) {
	p := &a.input.patrol
	if !p.on {
		return
	}
	origin := a.bodyPos(p.body, alpha)
	surf := a.surfaceOf(p.body)
	d := a.camView().Pos.Dist(origin.Add(p.center))
	b := &patrolDecals
	b.reset()
	if p.radius >= 1 {
		b.ring(surf, origin, p.center, p.radius, decalWidth(d, orderMarkerPx*1.4, orderMarkerMinW*1.6), 96, modeColor(a.input.mode()))
	}
	b.ring(surf, origin, p.center, orderMarkerRadius, decalWidth(d, orderMarkerPx, orderMarkerMinW), orderMarkerN, modeColor(a.input.mode()))
	b.draw(a.camView().Pos)
}

// demoPatrol is the -demo-patrol screenshot scene (G14): "" = off.
var demoPatrol struct {
	mode string
	done bool
}

// SetDemoPatrol turns on the -demo-patrol screenshot scene: the commander is
// selected and given a real patrol around itself (its order circle shows),
// and a second patrol circle is held mid-drag beside it, with the command
// panel's Patrol button lit. Mode "attack" shows area attacks instead. Screenshot mode only.
func SetDemoPatrol(mode string) { demoPatrol.mode = mode }

// demoPatrolSetup scripts the -demo-patrol scene; called from demoSetup.
func (a *App) demoPatrolSetup() {
	in := &a.input
	if demoPatrol.mode == "" {
		return
	}
	var cmdr *protocol.UnitState
	for i := range a.curr.Units {
		if u := &a.curr.Units[i]; u.Owner == localPlayer && u.Def == "commander" {
			cmdr = u
		}
	}
	if cmdr == nil {
		return
	}
	in.sel = in.sel[:0].set([]protocol.EntityID{cmdr.ID}, false)
	up := cmdr.Pos.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	if !demoPatrol.done {
		demoPatrol.done = true
		give := patrolCommand
		if demoPatrol.mode == "attack" {
			give = areaAttackCommand
		}
		if cmd, ok := give(localPlayer, in.sel, a.curr.Units, a.catalog, cmdr.Body, cmdr.Pos, 45, false); ok {
			a.pending = append(a.pending, cmd)
		}
	}
	r := a.bodyRadius(cmdr.Body)
	center := up.Scale(math.Cos(110 / r)).Add(e1.Scale(math.Sin(110 / r))).Scale(cmdr.Pos.Len())
	in.patrolMode, in.attackMode = demoPatrol.mode != "attack", demoPatrol.mode == "attack"
	in.patrol = patrolDrag{on: true, body: cmdr.Body, center: center, radius: 70, start: screenPt{-1000, -1000}}
}
