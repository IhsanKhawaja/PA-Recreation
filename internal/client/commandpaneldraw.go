package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Command panel and patrol drag: the raylib side of commandpanel.go (G14).

// orderSS is how many times as large the pictures' texture is, for smooth edges: a
// render texture has no MSAA.
const orderSS = 2

// orderShown is one picture as the strip shows it, placed from the strip's corner.
type orderShown struct {
	pic  orderPic
	at   rl.Vector2
	size float32
	drop float32 // how far under it its shadow is
	col  rl.Color
}

// orderPainter keeps the order buttons' pictures in a texture. They are many small
// shapes, which were a third of the drawing calls of a big battle on Low, and they
// change only with the selection, the armed order and the window.
type orderPainter struct {
	tried     bool
	plain     rl.Shader          // orderFS
	large, rt rl.RenderTexture2D // where they are drawn, and as they are shown
	has, want []orderShown       // what is in it, and what should be
}

// orderFS takes the shapes' colors, which are mixed with their alpha after drawing
// them on nothing, apart again: rt then needs no blend mode of its own on the screen.
const orderFS = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0;
out vec4 finalColor;
void main() {
    vec4 c = texture(texture0, fragTexCoord);
    finalColor = vec4(c.rgb / max(c.a, 0.004), c.a);
}
`

func (p *orderPainter) unload() {
	p.size(0, 0)
	if p.plain.ID != 0 {
		rl.UnloadShader(p.plain)
	}
	*p = orderPainter{}
}

// size makes the textures for a strip of w x h pixels.
func (p *orderPainter) size(w, h int32) {
	for _, t := range []*rl.RenderTexture2D{&p.large, &p.rt} {
		if t.ID != 0 {
			rl.UnloadRenderTexture(*t)
		}
		*t = rl.RenderTexture2D{}
	}
	if w > 0 && h > 0 {
		p.large, p.rt = rl.LoadRenderTexture(w*orderSS, h*orderSS), rl.LoadRenderTexture(w, h)
		rl.SetTextureFilter(p.large.Texture, rl.FilterBilinear)
	}
}

// orderLook is how b in r looks with mode armed, and its picture's color: warm when
// it is on.
func orderLook(b cmdButton, r screenRect, mode orderMode, mouse screenPt) (keyState, rl.Color) {
	s := keyState{hot: r.contains(mouse), on: b.on || b.mode != modeNone && mode == b.mode}
	if s.on {
		return s, visorWarm
	}
	return s, visorIce
}

// orderPictures adds the pictures of buttons in slots to out.
func orderPictures(out []orderShown, buttons []cmdButton, slots []screenRect, mode orderMode, mouse screenPt) []orderShown {
	for i := range min(len(buttons), len(slots)) {
		r, from := slots[i], slots[0].Min
		_, col := orderLook(buttons[i], r, mode, mouse)
		out = append(out, orderShown{pic: buttons[i].pic, col: col,
			at:   rl.NewVector2(float32((r.Min.X+r.Max.X)/2-from.X), float32((r.Min.Y+r.Max.Y)/2-from.Y)),
			size: float32(r.Max.X-r.Min.X) * 0.25, drop: max(1, float32(1.5*hudK))})
	}
	return out
}

// orderSlots is where the order buttons are, used or not.
func (a *App) orderSlots() []screenRect { return orderRects(orderCols*orderRows, a.mini.box) }

// updateOrders draws the order buttons' pictures into their texture when they are not
// what it has. Like updateMap it must run before anything of the frame is drawn.
func (a *App) updateOrders() {
	p, in := &a.orderPics, &a.input
	p.want = p.want[:0]
	if !a.mini.shown || !ui.on {
		return
	}
	slots := a.orderSlots()
	from := slots[0].Min
	p.want = orderPictures(p.want, in.cmdButtons[:min(len(in.cmdButtons), len(in.cmdRows))], slots, in.mode(), mousePt())
	if len(p.want) == 0 {
		return
	}
	to := slots[len(slots)-1].Max
	w, h := int32(math.Ceil(to.X-from.X)), int32(math.Ceil(to.Y-from.Y))
	if p.rt.Texture.Width != w || p.rt.Texture.Height != h {
		p.size(w, h)
	} else if slices.Equal(p.has, p.want) {
		return
	}
	if !p.tried {
		p.tried, p.plain = true, rl.LoadShaderFromMemory("", orderFS)
	}
	p.has = append(p.has[:0], p.want...)
	rl.BeginTextureMode(p.large)
	rl.ClearBackground(rl.Blank)
	// Alpha adds up as it would on the screen, so that they look the same on the plates
	// as the shapes themselves.
	rl.SetBlendFactorsSeparate(rl.SrcAlpha, rl.OneMinusSrcAlpha, rl.One, rl.OneMinusSrcAlpha, rl.FuncAdd, rl.FuncAdd)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	rl.PushMatrix()
	rl.Scalef(orderSS, orderSS, 1)
	for _, o := range p.has {
		drawOrderPic(o.pic, rl.NewVector2(o.at.X, o.at.Y+o.drop), o.size, rl.NewColor(0, 0, 0, 150))
		drawOrderPic(o.pic, o.at, o.size, o.col)
	}
	rl.DrawRenderBatchActive()
	rl.PopMatrix()
	rl.EndBlendMode()
	rl.EndTextureMode()

	rl.BeginTextureMode(p.rt)
	rl.DisableColorBlend()
	rl.BeginShaderMode(p.plain)
	t := p.large.Texture
	drawPicture(t, rl.NewRectangle(0, 0, float32(t.Width), -float32(t.Height)), rl.NewRectangle(0, 0, float32(w), float32(h)), rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	rl.EndTextureMode()
}

// drawOrders draws the order buttons beside the map: a picture for every order the
// selection can carry out, and dots where there is none. The armed
// order and switches that are on are warm. The tooltip has the name and the key.
func (a *App) drawOrders() {
	in := &a.input
	mouse := mousePt()
	for i, r := range a.orderSlots() {
		if i >= len(in.cmdRows) {
			fillCircle(rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2), float32(math.Max(px(2), 1.2)), rl.Fade(visorIce, 0.3))
			continue
		}
		if r.contains(mouse) {
			b := in.cmdButtons[i]
			touch(r)
			name := b.label
			if k := buttonHotkey(b, a.keys); k != "" {
				name += "  (" + k + ")"
			}
			a.cornerTip(tipContent{Title: name, Desc: orderTip(b)}, r)
		}
		s, _ := orderLook(in.cmdButtons[i], r, in.mode(), mouse)
		visorPick(r, s.hot, s.on)
	}
	if o := &a.orderPics; o.rt.ID != 0 && len(o.want) > 0 {
		t, from := o.rt.Texture, a.orderSlots()[0].Min
		w, h := float32(t.Width), float32(t.Height)
		drawPicture(t, rl.NewRectangle(0, 0, w, -h), rl.NewRectangle(float32(from.X), float32(from.Y), w, h), rl.White)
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
	case modeAssist, modeLoad:
		return orderFollowColor
	case modeUnload:
		return orderTeleportColor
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
		if h := a.hoveredTakeable(); in.reclaimMode && h != nil {
			in.patrol.unit = h.ID
		}
	case modeAssist, modeLoad, modeUnload:
		in.patrol = patrolDrag{on: true, body: body, center: pos, start: mouse}
		if a.hoverUnit >= 0 {
			in.patrol.unit = a.units[a.hoverUnit].state.ID
		}
	case modeAttack: // a click is an attack-move, a drag the circle to clear
		in.patrol = patrolDrag{on: true, body: body, center: pos, start: mouse}
	case modeMove:
		tgt := rightClickTarget{ground: true, body: body, pos: pos}
		if a.hoverUnit >= 0 {
			if cmds := enemyGateCommands(localPlayer, in.sel, a.curr.Units, a.catalog, &a.units[a.hoverUnit].state, shift); len(cmds) > 0 {
				a.pending = append(a.pending, cmds...)
				in.orderGiven(shift)
				return
			}
		}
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

// specialTooFar reports whether the cursor is out of reach of every selected special
// weapon: whoever has one would walk there first, into whatever is on the way.
func (a *App) specialTooFar() bool {
	ids := specialUnits(a.input.sel, a.curr.Units, a.catalog)
	if !a.hover.ok || len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if i := findView(a.units, id); i >= 0 {
			if v := &a.units[i]; v.state.Body == a.hover.planet.body && v.state.Pos.Dist(a.hover.local) <= v.info.SpecialRange {
				return false
			}
		}
	}
	return true
}

// updatePatrolDrag follows the cursor while a patrol circle is dragged and
// gives the patrol when the left button is up again.
func (a *App) updatePatrolDrag(mouse screenPt, shift bool) {
	p := &a.input.patrol
	if !p.on {
		return
	}
	if demoArea.mode != "" {
		return // the -demo-area screenshot holds its drag
	}
	if p.whole = false; a.hover.ok && a.hover.planet.body == p.body {
		p.radius = patrolRadius(p.center, a.hover.local, a.bodyRadius(p.body))
	} else if !a.hover.ok && !a.mini.over && p.start.dist(mouse) >= dragThreshold { // past its edge, as in Titans
		p.whole, p.radius = true, math.Pi*a.bodyRadius(p.body)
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
	if m := a.input.mode(); (m == modeAssist || m == modeLoad || m == modeUnload) && p.start.dist(mouse) < dragThreshold {
		a.pending = append(a.pending, a.helpOne(m, p.unit, p.body, p.center, shift)...)
		a.input.orderGiven(shift)
		return
	}
	if p.unit != 0 && p.start.dist(mouse) < dragThreshold {
		a.dismantle(p.unit, shift)
		return
	}
	a.givePatrol(p.body, p.center, patrolDragRadius(p.radius, p.start.dist(mouse)), shift)
}

// givePatrol sends a patrol of (center, radius) for the selection, or the
// order for that circle of another mode. Shift
// keeps the mode armed while it is down.
func (a *App) givePatrol(body protocol.BodyID, center mathx.Vec3, radius float64, shift bool) {
	in := &a.input
	if cmds := a.helpArea(in.mode(), body, center, radius, shift); in.help != modeNone {
		a.pending = append(a.pending, cmds...)
		in.orderGiven(shift)
		return
	}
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
		r := p.radius
		if p.whole { // half way round, where it can be seen
			r /= 2
		}
		b.ring(surf, origin, p.center, r, decalWidth(d, orderMarkerPx*1.4, orderMarkerMinW*1.6), 96, modeColor(a.input.mode()))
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
