package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Command panel and patrol drag: the raylib side of commandpanel.go (G14).

// layoutCommandPanel places the command panel for this frame's selection.
func (a *App) layoutCommandPanel() {
	in := &a.input
	in.cmdRows = in.cmdRows[:0]
	if commandPanelShown(in.sel, a.curr.Units, a.catalog) {
		in.cmdButtons = buttonsFor(in.sel, a.curr.Units, a.catalog)
		in.cmdRows = append(in.cmdRows, commandPanelRects(len(in.cmdButtons), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))...)
	}
}

// drawCommandPanel draws the Move / Attack / Patrol buttons with their
// hotkeys; the armed mode's button is highlighted (2D pass).
func (a *App) drawCommandPanel() {
	in := &a.input
	if len(in.cmdRows) == 0 {
		return
	}
	mouse := mousePt()
	for i, r := range in.cmdRows {
		b := in.cmdButtons[i]
		x, y := int32(r.Min.X), int32(r.Min.Y)
		w, h := int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
		bg := panelBG
		switch {
		case in.mode() == b.mode:
			bg = panelActive
		case r.contains(mouse):
			bg = panelHover
		}
		rl.DrawRectangle(x, y, w, h, bg)
		rl.DrawRectangle(x, y, 4, h, modeColor(b.mode))
		rl.DrawText(b.label, x+14, y+(h-18)/2, 18, rl.RayWhite)
		if k := buttonHotkey(b, a.keys); k != "" {
			kw := rl.MeasureText(k, 16)
			rl.DrawRectangleLines(x+w-kw-16, y+(h-22)/2, kw+10, 22, textDim)
			rl.DrawText(k, x+w-kw-11, y+(h-16)/2, 16, textDim)
		}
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
	case modeSpecial:
		return orderSpecialColor
	}
	return textDim
}

// modeClick handles a left click on the world while an order mode is armed:
// a move or attack-move to the ground point, or the start of a patrol drag.
// Off the planet it cancels the mode. Shift keeps the mode armed (queueing).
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
	switch m := in.mode(); m {
	case modePatrol, modeReclaim:
		in.patrol = patrolDrag{on: true, body: body, center: pos, start: mouse}
	case modeMove, modeAttack:
		tgt := rightClickTarget{ground: true, body: body, pos: pos}
		kind, cmds := rightClickCommands(localPlayer, in.sel, a.curr.Units, a.catalog, tgt, m == modeAttack, shift)
		a.pending = append(a.pending, cmds...)
		if kind != rcNone && !shift {
			in.setMode(modeNone)
		}
	}
}

// fireSpecial orders the selection's special weapons to fire at what is under
// the cursor (R3). Shift keeps the mode armed.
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
	if !shift {
		in.setMode(modeNone)
	}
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
	a.givePatrol(p.body, p.center, patrolDragRadius(p.radius, p.start.dist(mouse)), shift)
}

// givePatrol sends a patrol of (center, radius) for the selection, or a
// reclaim order in reclaim mode. Shift
// keeps patrol mode armed.
func (a *App) givePatrol(body protocol.BodyID, center mathx.Vec3, radius float64, shift bool) {
	in := &a.input
	give := patrolCommand
	if in.reclaimMode { // R6: the same circle, for the builders
		give = reclaimCommand
	}
	if cmd, ok := give(localPlayer, in.sel, a.curr.Units, a.catalog, body, center, radius, shift); ok {
		a.pending = append(a.pending, cmd)
	}
	if shift {
		in.patrol = patrolDrag{}
	} else {
		in.setMode(modeNone)
	}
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
// panel's Patrol button lit. Screenshot mode only.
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
		if cmd, ok := patrolCommand(localPlayer, in.sel, a.curr.Units, a.catalog, cmdr.Body, cmdr.Pos, 45, false); ok {
			a.pending = append(a.pending, cmd)
		}
	}
	r := a.bodyRadius(cmdr.Body)
	center := up.Scale(math.Cos(110 / r)).Add(e1.Scale(math.Sin(110 / r))).Scale(cmdr.Pos.Len())
	in.patrolMode = true
	in.patrol = patrolDrag{on: true, body: cmdr.Body, center: center, radius: 70, start: screenPt{-1000, -1000}}
}
