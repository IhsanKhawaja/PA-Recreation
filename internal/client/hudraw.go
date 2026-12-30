package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

var (
	panelBG     = rl.NewColor(10, 14, 24, 210)
	panelHover  = rl.NewColor(60, 80, 120, 230)
	panelActive = rl.NewColor(50, 120, 70, 230)
	textDim     = rl.NewColor(170, 175, 190, 255)
	ghostOK     = rl.NewColor(90, 255, 120, 140)
	ghostBad    = rl.NewColor(255, 70, 60, 150)
	metalCol    = rl.NewColor(150, 200, 255, 255)
	energyCol   = rl.NewColor(255, 220, 90, 255)
	warnCol     = rl.NewColor(255, 90, 70, 255)
	rateUpCol   = rl.NewColor(110, 230, 120, 255)
	rateDownCol = rl.NewColor(255, 100, 90, 255)
	tooltipBG   = rl.NewColor(10, 14, 24, 245)
)

// hudBottom is the y of the help line's top, with nothing selected.
func hudBottom() float64 { return float64(rl.GetScreenHeight()) - 24 - float64(lineSize(helpSize)) }

// infoLine is the top of line n of the text at the top left, from 0 (drawInfo).
func infoLine(n int) float64 { return px(12) + float64(n)*float64(lineSize(15)+5) }

// panelBottom is where the lowest row of tiles and buttons ends.
func panelBottom() float64 { return float64(rl.GetScreenHeight()) - px(10) }

// panelEdge is how far a plate reaches above its first row of tiles.
const panelEdge = 11.0

// backPlate is the tint of the plates that tiles and buttons stand on. What is
// behind them shows through, as a click between the buttons goes through.
var backPlate = rl.NewColor(255, 255, 255, 150)

// factoryLine is the height of a line above a factory's tiles.
const factoryLine = 24.0

// layoutPanels places the build menu and the factory panel (bottom left, the
// factory's above the menu when both are there), the selection panel (bottom center,
// U4) and the order buttons beside the map (bottom right) for this frame's selection,
// and the plates they stand on.
func (a *App) layoutPanels() {
	in := &a.input
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	hudK = a.hudScale()
	pod, bottom := podWidth(), panelBottom()
	in.buildRows, in.factoryRows, in.tabRows, in.pods = in.buildRows[:0], in.factoryRows[:0], in.tabRows[:0], in.pods[:0]
	in.solid = in.solid[:0]
	in.selRows = selectionPanelRects(len(in.selGroups), sw, sh-px(29))
	if len(in.selRows) > 0 {
		// As wide as what is on it, up to the plates beside it.
		in.help = fitText(helpText(a.helpState(), a.keys), armorSize(20), int32(sw-2*pod-px(60)))
		wide := math.Max(float64(measureText(in.help, armorSize(20)))+px(90), sw-2*in.selRows[0].Min.X+px(60))
		half := math.Min(math.Round(wide/16)*8, sw/2-pod+px(20))
		in.pods = append(in.pods, screenRect{Min: screenPt{sw/2 - half, in.selRows[0].Min.Y - px(10)}, Max: screenPt{sw/2 + half, sh + px(12)}})
	}
	left, foot := bottom, sh+px(12) // of the factory panel
	if in.menuOpen {
		in.buildRows = tileRects(len(tabMenu(in.roles.tabs, in.tab)), px(14), bottom)
		if len(in.buildRows) > 0 {
			top := in.buildRows[0].Min.Y - px(panelEdge)
			in.tabRows = tabRects(len(in.roles.tabs), 0, top)
			in.pods = append(in.pods, screenRect{Min: screenPt{-px(10), top}, Max: screenPt{pod, sh + px(12)}})
			foot = in.tabRows[0].Min.Y - px(6)
			left = foot - px(panelEdge)
		}
	}
	if len(in.roles.factories) > 0 {
		in.factoryRows = tileRects(len(in.roles.factoryMenu), px(14), left)
	}
	if len(in.factoryRows) > 0 {
		in.factoryHead = a.factoryHead()
		top := in.factoryRows[0].Min.Y - px(panelEdge) - float64(len(in.factoryHead)-1)*px(factoryLine)
		in.factoryPod = screenRect{Min: screenPt{-px(10), top}, Max: screenPt{pod, foot}}
		in.pods = append(in.pods, in.factoryPod)
	}
	if k := &in.cmdFor; !k.made || k.tick != a.curr.Tick || !slices.Equal(k.sel, in.sel) { // it asks every unit several times
		in.cmdButtons = buttonsFor(in.sel, a.curr.Units, a.catalog)
		*k = buttonsKey{true, a.curr.Tick, append(k.sel[:0], in.sel...)}
	}
	in.cmdRows = append(in.cmdRows[:0], orderRects(len(in.cmdButtons), a.mini.box)...)
	if a.mini.shown {
		in.pods = append(in.pods, cornerPlate(sw, sh))
		in.solid = append(in.solid, a.mini.box)
		in.solid = append(in.solid, a.mini.buttons[:]...)
	}
	if len(a.tempo.keys) > 0 { // tempo.go
		in.solid = append(in.solid, a.tempo.bar)
	}
	if a.tut.on {
		in.solid = append(in.solid, a.tut.panel.box) // tutorialdraw.go
		in.pods = append(in.pods, a.tut.panel.box)
	}
	if a.war.hud.shown {
		in.solid = append(in.solid, a.war.hud.box) // warhud.go
		in.pods = append(in.pods, a.war.hud.box)
	}
}

// factoryHead is the text of the factory panel: its name, then what it is doing
// and how to use it.
func (a *App) factoryHead() []string {
	ro := &a.input.roles
	if ro.factory.Holds > 0 {
		held, waiting, firing := 0, false, false
		forSelected(ro.factories, a.curr.Units, func(u *protocol.UnitState) {
			held, waiting, firing = held+u.Held, waiting || u.Built < 1, firing || u.Rally != (mathx.Vec3{})
		})
		return cannonHeader(ro.factory.Name, len(ro.factories), len(ro.queue), held, ro.factory.Holds*len(ro.factories), waiting, firing)
	}
	return factoryHeader(ro.factory.Name, len(ro.factories), len(ro.queue), ro.fronts, missilesReady(ro.factories, a.curr.Units, a.catalog), ro.factory.Magazine)
}

// drawHUD draws the resource gauges, selection panel, build menu, factory
// panel, order buttons and placement hint (2D pass).
func (a *App) drawHUD() {
	in := &a.input
	mouse := mousePt()
	var metal, energy float64 = math.Inf(1), math.Inf(1)
	if p, ok := findPlayer(a.curr, localPlayer); ok {
		metal, energy = spare(p.Metal), spare(p.Energy)
	}
	a.tip = nil
	a.comingIn(a.hudIn, 0, -100, a.drawResourceBar)
	a.comingIn(a.hudLow-0.2, 0, 240, a.drawSelectionPanel) // selectionpaneldraw.go (U4)
	if len(in.buildRows) > 0 {
		a.comingIn(a.hudLow, -520, 0, func() { a.drawBuildMenu(mouse, metal, energy) })
	}
	if len(in.factoryRows) > 0 {
		a.comingIn(a.hudLow, -520, 0, func() { a.drawFactoryPanel(mouse, metal, energy) })
	}
	a.comingIn(a.hudLow, 520, 0, a.drawCorner) // minimapdraw.go: the map and the order buttons
	if d, r, rate, ok := a.hoveredTile(); ok {
		a.drawTooltip(tooltipFor(a.tipInfo(d), rate), "", r)
	}
	defer a.flushTooltip()   // last, so it sits above every other HUD element
	a.drawPlacingHint(mouse) // buildlinedraw.go
}

// hudInTime is how long the plates of the match screen take to come in when a
// match starts, in seconds.
const hudInTime = 0.9

// comingIn draws a plate that slides into place from (dx, dy) away and stops
// with a small knock. in is how far it is, 0..1.
func (a *App) comingIn(in, dx, dy float64, draw func()) {
	t := mathx.Clamp(in, 0, 1)
	if t >= 1 || a.cfg.ScreenshotPath != "" {
		draw()
		return
	}
	left := (1 - t) * (1 - t) * (1 - t) * (1 - 1.7*t) // goes a little too far, then back
	rl.DrawRenderBatchActive()
	rl.PushMatrix()
	rl.Translatef(float32(math.Round(px(dx)*left)), float32(math.Round(px(dy)*left)), 0)
	draw()
	rl.DrawRenderBatchActive()
	rl.PopMatrix()
}

// drawArrival is the menu's light fading from the screen as a match starts.
func (a *App) drawArrival() {
	left := 1 - a.hudIn*1.6
	if left <= 0 || a.cfg.ScreenshotPath != "" {
		return
	}
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawRectangle(0, 0, w, h, rl.Fade(lightCol, float32(0.35*left*left)))
	softRing(rl.NewVector2(float32(w)/2, float32(h)/2), float32(float64(h)*(0.1+0.9*(1-left))), 3, rl.Fade(lightCol, float32(left)))
	rl.EndBlendMode()
}

// drawBuildMenu draws the builders' tabs and tiles on the left plate.
func (a *App) drawBuildMenu(mouse screenPt, metal, energy float64) {
	in := &a.input
	pod := screenRect{Min: screenPt{-px(10), in.buildRows[0].Min.Y - px(panelEdge)}, Max: screenPt{podWidth(), float64(rl.GetScreenHeight()) + px(12)}}
	for i, t := range in.roles.tabs {
		if i >= len(in.tabRows) {
			break
		}
		r := in.tabRows[i]
		if r.contains(mouse) {
			touch(r)
		}
		p, col := paintDark, armorDim
		switch {
		case i == in.tab:
			p, col = paintTeam, armorText
		case r.contains(mouse):
			p, col = paintSteel, armorText
		}
		plate := r
		if i == 0 {
			plate.Min.X -= px(10)
		}
		plate.Max.Y += px(6) // its foot is behind the plate
		armorPlate(plate, shapeRight, p, 14, 8, rl.White)
		name := t.def.Name
		if n := len(t.builders); n > 1 {
			name = fmt.Sprintf("%s  %d", name, n)
		}
		x, v := r.Min.X+px(14), 23.0
		if len(in.roles.tabs) > 3 {
			x, v = r.Min.X+px(9), 19
		}
		name = fitFace(faceBold, name, armorSize(v), int32(r.Max.X-x-px(6)))
		stamp(faceBold, name, x, r.Min.Y+px(20), v, col, alignLeft)
	}
	armorPlate(pod, shapeRight, paintSteel, 32, 16, backPlate)
	armorBolt(pod.Max.X-px(11), pod.Min.Y+px(46))
	armorBolt(pod.Max.X-px(12), float64(rl.GetScreenHeight())-px(16))
	for i, d := range in.roles.tabs[in.tab].menu {
		if i >= len(in.buildRows) {
			break
		}
		r := in.buildRows[i]
		a.drawTile(r, tileLook{hover: r.contains(mouse), on: d.ID == in.placing}, d, 0, nil, metal, energy)
	}
	// What is picked, in the room beside a short last row.
	n := len(in.buildRows)
	if info, ok := a.catalog[in.placing]; ok && n%tileCols != 0 && n%tileCols <= tileCols-2 {
		r := in.buildRows[n-1]
		x := r.Max.X + px(12)
		w := pod.Max.X - px(16) - x
		armorHazard(boxAt(x, r.Min.Y+px(6), w, px(12)))
		stamp(faceBold, fitFace(faceBold, info.Name, armorSize(21), int32(w)), x, r.Min.Y+px(42), 21, armorText, alignLeft)
		stamp(faceBody, fmt.Sprintf("%.0f metal", info.Cost.Metal), x, r.Min.Y+px(66), 20, metalPaint, alignLeft)
	}
}

// drawFactoryPanel draws the selected factories' queue on a plate at the left.
func (a *App) drawFactoryPanel(mouse screenPt, metal, energy float64) {
	in, ro := &a.input, &a.input.roles
	head, pod := in.factoryHead, in.factoryPod
	tab := screenRect{Min: screenPt{-px(10), pod.Min.Y - px(38)}, Max: screenPt{pod.Max.X - px(40), pod.Min.Y + px(6)}}
	armorPlate(tab, shapeRight, paintTeam, 14, 8, rl.White)
	size := armorSize(23)
	stamp(faceBold, fitFace(faceBold, head[0], size, int32(tab.Max.X-px(34))), px(14), tab.Min.Y+px(20), 23, armorText, alignLeft)
	armorPlate(pod, shapeRight, paintSteel, 32, 16, backPlate)
	armorBolt(pod.Max.X-px(11), pod.Min.Y+px(46))
	armorBolt(pod.Max.X-px(12), pod.Max.Y-px(28))
	x := in.factoryRows[0].Min.X
	for i, l := range head[1:] {
		stamp(faceBody, fitFace(faceBody, l, armorSize(19), int32(pod.Max.X-x-px(44))), x, pod.Min.Y+px(20)+float64(i)*px(factoryLine), 19, armorDim, alignLeft)
	}
	for i, d := range ro.factoryMenu {
		r := in.factoryRows[i]
		n := queueCount(ro.queue, d.ID)
		a.drawTile(r, tileLook{hover: r.contains(mouse), on: n > 0}, d, n, frontProgress(ro.fronts, d.ID), metal, energy)
	}
}

// fitText shortens s with ".." until it is at most width pixels wide.
func fitText(s string, size, width int32) string { return fitFace(faceBody, s, size, width) }

// drawResourceBar draws metal and energy for the local player on a plate that
// hangs from the top.
func (a *App) drawResourceBar() {
	p, ok := findPlayer(a.curr, localPlayer)
	if !ok {
		return
	}
	rects := resourceBarRects(float64(rl.GetScreenWidth()))
	m, e := rects[0], rects[1]
	plate := screenRect{Min: screenPt{m.Min.X - px(46), -px(10)}, Max: screenPt{e.Max.X + px(46), px(80)}}
	armorPlate(plate, shapeHang, paintSteel, 34, 14, rl.White)
	armorBolt(plate.Min.X+px(24), px(22))
	armorBolt(plate.Max.X-px(24), px(22))
	armorHazard(screenRect{Min: screenPt{m.Max.X + px(10), 0}, Max: screenPt{e.Min.X - px(10), px(76)}})
	names := [2]string{"METAL", "ENERGY"}
	res := [2]protocol.Resource{p.Metal, p.Energy}
	for i, r := range rects {
		warn, _ := lowResourceWarning(names[i], res[i])
		if i == 0 && warn == "" && a.curr.Tick > fullQuiet { // energy comes in steps too big to use up
			warn, _ = fullResourceWarning(names[i], res[i])
		}
		drawResource(r, names[i], res[i], [2]rl.Color{metalPaint, energyHue}[i], warn)
	}
	if i := hitRow(rects, mousePt()); i >= 0 {
		bar := rects[i]
		a.zoomedHUD(func() { drawResourceTooltip(bar.scaled(1/zoom), names[i], resourceTooltip(res[i])) })
	}
}

// fullQuiet is how many ticks a match runs before full storage is a waste: until then
// there is nobody to spend it.
const fullQuiet = 1200

// amount is v as the gauges show it: 31,200, or 1.25M where that is too long.
func amount(v float64) string {
	if v >= 1e6 {
		return fmt.Sprintf("%.2fM", v/1e6)
	}
	return thousands(math.Max(v, 0))
}

// drawResource draws one gauge: the name, what is stored and how it changes,
// over a glass tube that is as full as the storage. A plate below warns while
// builds are throttled or metal is wasted.
func drawResource(rect screenRect, name string, r protocol.Resource, col rl.Color, warn string) {
	x, w := rect.Min.X+px(6), rect.Max.X-rect.Min.X-px(12)
	mid := px(26)
	stamp(faceBold, name, x, mid, 23, col, alignLeft)
	net := netRate(r)
	rate := armorText
	switch rateSign(net) {
	case 1:
		rate = armorGood
	case -1:
		rate = armorWarn
	}
	flow := formatRate(net)
	fw := stamp(faceBold, flow, x+w, mid, 24, rate, alignRight)
	stored, whole := amount(r.Stored), "/ "+amount(r.Capacity)
	big, small := armorSize(36), armorSize(20)
	sw := float64(faceWidth(faceBold, stored, big))
	left, right := x+float64(faceWidth(faceBold, name, armorSize(23)))+px(12), x+w-fw-px(12)
	total := sw + px(7) + float64(faceWidth(faceBody, whole, small))
	if total > right-left {
		whole, total = "", sw
	}
	at := right - total
	stamp(faceBold, stored, at, mid, 36, rl.White, alignLeft)
	stamp(faceBody, whole, at+sw+px(7), mid+px(3), 20, armorDim, alignLeft)

	tube := boxAt(x, px(46), w, px(21))
	armorWell(tube, false)
	if r.Capacity > 0 {
		full := mathx.Clamp(r.Stored/r.Capacity, 0, 1)
		pad := math.Max(2, px(3))
		h := tube.Max.Y - tube.Min.Y - 2*pad
		if fill := (w - 2*pad) * full; fill >= h {
			b := rl.NewRectangle(float32(tube.Min.X+pad), float32(tube.Min.Y+pad), float32(fill), float32(h))
			rl.DrawRectangleRounded(b, 1, 8, col)
			low := rl.NewRectangle(b.X+b.Height/2, b.Y+b.Height*0.55, b.Width-b.Height, b.Height*0.45)
			rl.DrawRectangleRec(low, rl.NewColor(0, 0, 0, 46))
		}
		rl.DrawRectangleRec(rl.NewRectangle(float32(tube.Min.X+pad+h/2), float32(tube.Min.Y+pad), float32(w-2*pad-h), float32(max(h*0.3, 1))), rl.NewColor(255, 255, 255, 62))
	}
	if warn != "" {
		size := armorSize(21)
		tw := float64(faceWidth(faceBody, warn, size))
		b := boxAt(rect.Min.X+(rect.Max.X-rect.Min.X-tw)/2-px(18), px(76), tw+px(36), px(34))
		armorPlate(b, shapeHang, paintDark, 9, 6, rl.White)
		stamp(faceBody, warn, b.Min.X+px(18), (b.Min.Y+b.Max.Y)/2, 21, armorAmber, alignLeft)
	}
}

// drawResourceTooltip draws the hover breakdown under a gauge, below its
// warning. Labels are dim, values right-aligned and colored by sign.
func drawResourceTooltip(bar screenRect, title string, lines []tipLine) {
	const lineH, size, pad, colGap = 20, 16, 12, 24
	var lw, vw int32
	for _, l := range lines {
		lw = max(lw, measureText(l.label, size))
		vw = max(vw, measureText(l.value, size))
	}
	w := max(lw+colGap+vw, faceWidth(faceBold, title, size)) + 2*pad
	x := int32((bar.Min.X+bar.Max.X)/2) - w/2
	y := int32(px(116))
	hgt := int32(len(lines)+1)*lineH + 2*pad - 2
	armorPlate(boxAt(float64(x), float64(y), float64(w), float64(hgt)), shapeCut, paintDark, 10, 12, rl.White)
	faceText(faceBold, title, x+pad, y+pad, size, rl.White)
	for i, l := range lines {
		ly := y + pad + int32(i+1)*lineH
		drawText(l.label, x+pad, ly, size, armorDim)
		col := armorText
		switch {
		case l.warn, l.sign < 0:
			col = armorWarn
		case l.sign > 0:
			col = armorGood
		}
		drawText(l.value, x+w-pad-measureText(l.value, size), ly, size, col)
	}
}

// drawInfo says where the camera is, how many units there are and what is under
// the cursor, at the top left.
func (a *App) drawInfo() {
	line := func(s string, y float64, col rl.Color) { // on whatever is behind it
		shadowText(faceBody, s, int32(px(18)), int32(y), lineSize(15), col)
	}
	top := infoLine(0)
	if t := a.curr.Tick; t >= a.idle.next || t+idleEvery < a.idle.next { // or another match has begun
		b, f := countIdle(a.curr.Units, a.catalog, localPlayer)
		a.idle.next, a.idle.text = t+idleEvery, idleText(b, f, keyName(a.keys.Key(ActIdleBuilders)))
		a.idle.units, a.idle.fighters = countOwn(a.curr.Units, a.catalog, localPlayer)
		for _, pm := range a.planets {
			pm.noteTaken(&a.curr, a.catalog)
		}
	}
	where := bodyLabel(a.focus, a.curr) + "   " + unitsText(a.idle.units, a.idle.fighters)
	if a.cfg.RecordTicks == nil { // a recording is drawn slower than it plays
		if a.cfg.RecordDir == "" && a.cfg.ScreenshotPath == "" { // there it says how fast pictures are saved
			where += fmt.Sprintf("   %d FPS", rl.GetFPS())
		}
	}
	line(where, top, armorText)
	what := ""
	if a.hoverUnit >= 0 {
		what = a.units[a.hoverUnit].describe(&a.curr)
	} else if i := a.hoverGhost; i >= 0 && i < len(a.ghosts) {
		what = describeGhost(&a.ghosts[i], sideName(&a.curr, a.ghosts[i].state.Owner), a.curr.Tick, a.cfg.TickRate)
	} else if a.hoverWreck != nil {
		what = a.describeWreck(a.hoverWreck)
	}
	if what != "" {
		line(what, infoLine(1), rl.White)
	}
	if a.idle.text != "" && !a.idle.covered && !a.curr.GameOver {
		line(a.idle.text, infoLine(2), armorAmber)
	}
	if b, ok := a.verdict(); ok && !a.curr.GameOver && a.overFor > overWait && !a.overShown() {
		line(b.sub, infoLine(2), armorAmber) // out of the match, and watching the rest of it
	}
}

// idleNote is the line that says how many of the player's have nothing to do, and how
// many units they have, without buildings. It is counted anew only every idleEvery
// ticks: a big battle has thousands of units.
type idleNote struct {
	text            string
	units, fighters int
	next            uint64
	covered         bool // what the selection needs to say is there instead (drawSelectionOverlay)
}

const idleEvery = 10

// countIdle is how many builders and factories of player's have nothing to do. Those
// that heal by themselves are at work wherever they stand.
func countIdle(units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, player protocol.PlayerID) (builders, factories int) {
	for i := range units {
		u := &units[i]
		if u.Owner != player || u.Built < 1 || u.Orders > 0 {
			continue
		}
		if d := catalog[u.Def]; pickIdleBuilders.picks(u, d) && !d.Tends {
			builders++
		} else if pickIdleFactories.picks(u, d) {
			factories++
		}
	}
	return builders, factories
}

// countOwn is how many units player has, buildings left out, and how many of them fight.
// Somebody who only watches has none and gets everybody's.
func countOwn(units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, player protocol.PlayerID) (all, fighters int) {
	everybody := 0
	for i := range units {
		u := &units[i]
		d := catalog[u.Def]
		if d.Kind != protocol.DefUnit {
			continue
		}
		everybody++
		if u.Owner == player {
			all++
			if pickArmy.picks(u, d) {
				fighters++
			}
		}
	}
	if all == 0 {
		return everybody, 0
	}
	return all, fighters
}

// unitsText is the count at the top left.
func unitsText(all, fighters int) string {
	s := fmt.Sprintf("%d %s", all, plural(all, "unit"))
	if fighters > 0 {
		s += fmt.Sprintf(", %d combat", fighters)
	}
	return s
}

// idleText says so, with the keys that select them, as StarCraft's idle worker button
// does. "" when everybody is busy.
func idleText(builders, factories int, key string) string {
	var s []string
	if builders > 0 {
		s = append(s, fmt.Sprintf("%d idle %s (%s)", builders, plural(builders, "fabricator"), key))
	}
	if factories > 0 {
		word := "factories"
		if factories == 1 {
			word = "factory"
		}
		s = append(s, fmt.Sprintf("%d idle %s (Shift+F2)", factories, word))
	}
	return strings.Join(s, "   ")
}

// ---------------------------------------------------------------- screenshot demo

// demoSetup, in screenshot mode only, preselects the local player's real
// units, and with Config.DemoPlace opens the build menu and starts placing.
// With Config.DemoFactory it selects only local factories (finished or not, G3) instead,
// with Config.DemoOrbital only orbital units, and with Config.DemoBuilders
// only mobile units (so the build menu shows a tab per builder type), with
// Config.DemoOrders only units that have orders.
func (a *App) demoSetup() {
	if a.cfg.ScreenshotPath == "" {
		return
	}
	in := &a.input
	if !a.demoPicked { // a match starts with the commander selected
		a.demoPicked, in.sel = true, in.sel[:0]
	}
	if len(in.sel) == 0 && a.cfg.DemoBox != "drag" {
		for _, u := range a.curr.Units {
			if a.cfg.DemoFactory && !isFactory(u, a.catalog) {
				continue
			}
			if a.cfg.DemoOrbital && u.Layer != protocol.LayerOrbital {
				continue
			}
			if a.cfg.DemoBuilders && a.catalog[u.Def].Kind != protocol.DefUnit {
				continue
			}
			if a.cfg.DemoOrders && u.Orders == 0 {
				continue
			}
			if u.Owner == localPlayer && u.ID < fakeIDBase {
				in.sel = append(in.sel, u.ID)
			}
		}
	}
	if a.cfg.DemoBox == "drag" {
		a.demoDrag()
	} else if a.cfg.DemoBox != "" {
		var mobile, support []protocol.EntityID
		for _, u := range a.curr.Units {
			info := a.catalog[u.Def]
			if u.Owner == localPlayer && u.ID < fakeIDBase && info.Kind == protocol.DefUnit {
				mobile = append(mobile, u.ID)
				if isSupport(info) {
					support = append(support, u.ID)
				}
			}
		}
		if a.cfg.DemoBox == "after" {
			mobile = preferCombatOrSupport(mobile, support)
		}
		in.sel = in.sel[:0].set(mobile, false)
	}
	if a.cfg.DemoPlace != "" {
		in.placing = a.cfg.DemoPlace // the menu itself opens because builders are selected
	}
	if a.cfg.DemoDelete {
		in.del.request(deletableStructures(in.sel, a.curr.Units, a.catalog, localPlayer))
	}
	a.demoPatrolSetup() // G14, commandpaneldraw.go
}

// isFactory reports whether u is a structure that builds units, finished or
// not (an unfinished factory already takes a queue, G3).
func isFactory(u protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	info := catalog[u.Def]
	return info.Kind == protocol.DefStructure && len(info.Builds) > 0
}

// demoMouse, in screenshot mode with Config.DemoTarget set, puts the cursor
// over the visible "metal" spot or "water"/"land" cell nearest the screen
// center, so the capture shows the ghost there. Runs before updateHover.
func (a *App) demoMouse(alpha float64) {
	if a.cfg.ScreenshotPath != "" && a.cfg.DemoTooltip != "" {
		in := &a.input
		on := func(rows []screenRect, menu []protocol.DefInfo) bool {
			i := slices.IndexFunc(menu, func(d protocol.DefInfo) bool { return d.ID == a.cfg.DemoTooltip })
			if i < 0 || i >= len(rows) {
				return false
			}
			c := rows[i]
			rl.SetMousePosition(int((c.Min.X+c.Max.X)/2), int((c.Min.Y+c.Max.Y)/2))
			return true
		}
		if !on(in.buildRows, tabMenu(in.roles.tabs, in.tab)) {
			on(in.factoryRows, in.roles.factoryMenu)
		}
	}
	if a.cfg.ScreenshotPath == "" || a.cfg.DemoTarget == "" {
		return
	}
	i := slices.IndexFunc(a.planets, func(pm *planetMesh) bool { return pm.body == a.focus })
	if i < 0 {
		return
	}
	pm := a.planets[i]
	td := &pm.terrain
	cam := a.camera3D()
	camPos := mvec(cam.Position)
	center := a.bodyPos(pm.body, alpha)
	sc := screenPt{float64(rl.GetScreenWidth()) / 2, float64(rl.GetScreenHeight()) / 2}
	best, bestD := screenPt{}, math.Inf(1)
	try := func(c int32) {
		world := center.Add(td.Cells[c].Scale(pm.surface[c]))
		if td.Cells[c].Dot(camPos.Sub(world)) <= 0 {
			return // far side
		}
		s := rl.GetWorldToScreen(vec(world), cam)
		p := screenPt{float64(s.X), float64(s.Y)}
		if d := p.dist(sc); d < bestD {
			best, bestD = p, d
		}
	}
	switch a.cfg.DemoTarget {
	case "metal":
		for _, c := range td.MetalSpots {
			try(c)
		}
	case "water", "land":
		for c := range td.Cells {
			if td.Water[c] == (a.cfg.DemoTarget == "water") {
				try(int32(c))
			}
		}
	}
	if !math.IsInf(bestD, 1) {
		rl.SetMousePosition(int(best.X), int(best.Y))
	}
}

// demoDrag holds a left-drag box over every own unit by the commander, as
// -demo-box drag asks (U7): the live preview then draws from it.
func (a *App) demoDrag() {
	in := &a.input
	lo, hi := screenPt{math.Inf(1), math.Inf(1)}, screenPt{math.Inf(-1), math.Inf(-1)}
	for _, p := range in.projected {
		if p.Visible && p.Owner == localPlayer && p.ID < fakeIDBase {
			lo = screenPt{min(lo.X, p.Screen.X), min(lo.Y, p.Screen.Y)}
			hi = screenPt{max(hi.X, p.Screen.X), max(hi.Y, p.Screen.Y)}
		}
	}
	if lo.X > hi.X {
		return
	}
	const pad = 45
	in.dragging, in.dragStart = true, screenPt{lo.X - pad, lo.Y - pad}
	rl.SetMousePosition(int(hi.X+pad), int(hi.Y+pad))
}
