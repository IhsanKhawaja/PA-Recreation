package client

import (
	"fmt"
	"math"
	"slices"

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

// hudBottom is the y of the bottom edge of the panels (above the help line).
func hudBottom() float64 { return float64(rl.GetScreenHeight()) - 40 }

// layoutPanels places the build menu (bottom-left), factory panel
// (bottom-right) and selection panel (bottom center, U4) for this frame's
// selection.
func (a *App) layoutPanels() {
	in := &a.input
	in.buildRows, in.factoryRows, in.tabRows = in.buildRows[:0], in.factoryRows[:0], in.tabRows[:0]
	in.selRows = selectionPanelRects(len(in.selGroups), float64(rl.GetScreenWidth()), hudBottom())
	if in.menuOpen {
		in.buildRows = tileRects(len(tabMenu(in.roles.tabs, in.tab)), 12, hudBottom())
		if len(in.buildRows) > 0 {
			// Tabs sit above the title line that is above the first row.
			in.tabRows = tabRects(len(in.roles.tabs), 12, in.buildRows[0].Min.Y-24)
		}
	}
	if len(in.roles.factories) > 0 {
		in.factoryRows = tileRects(len(in.roles.factoryMenu), float64(rl.GetScreenWidth())-panelWidth-12, hudBottom())
	}
	a.layoutCommandPanel() // G14, commandpaneldraw.go
}

// drawPlacementGhost draws the structure being placed (3D pass).
func (a *App) drawPlacementGhost(alpha float64) {
	in := &a.input
	info, ok := a.catalog[in.placing]
	if !ok || !in.placeShown {
		return
	}
	col := ghostOK
	if !in.place.OK {
		col = ghostBad
	}
	up := in.place.Pos.Norm()
	ground := a.bodyPos(in.placeBody, alpha).Add(a.liftLocal(in.placeBody, in.place.Pos))
	solid := col
	solid.A = 255
	b := &placeDecals // first, to show through the ghost
	b.reset()
	cam := a.camView().Pos
	b.ring(a.surfaceOf(in.placeBody), a.bodyPos(in.placeBody, alpha), in.place.Pos, info.Radius, decalWidth(cam.Dist(ground), selectRingPx, selectRingMinW), 48, solid)
	b.draw(cam)
	frame := modelFrame(ground, up, mathx.Vec3{}, info.Radius, 1)
	if a.lookOn() && a.look.drawNow(in.placing, info.Chassis, frame, solid, true) {
		return
	}
	placeHolo.reset()
	placeHolo.add(modelOf(in.placing, info.Chassis), frame)
	col.A = holoAlpha
	placeHolo.flushTint(a.unitR, col, holoEmissive)
}

var placeHolo holoBatch

// placeDecals holds the rings under what is being placed or landed.
var placeDecals decalBatch

// drawHUD draws the resource bar, selection panel, build menu, factory
// panel and placement hint (2D pass).
func (a *App) drawHUD() {
	in := &a.input
	mouse := mousePt()
	var metal, energy float64 = math.Inf(1), math.Inf(1)
	if p, ok := findPlayer(a.curr, localPlayer); ok {
		metal, energy = p.Metal.Stored, p.Energy.Stored
	}
	a.tip = nil
	a.drawResourceBar()
	a.drawSelectionPanel() // selectionpaneldraw.go (U4)
	a.drawCommandPanel()   // commandpaneldraw.go (G14)

	if in.menuOpen && len(in.buildRows) > 0 {
		tab := in.roles.tabs[in.tab]
		title := fmt.Sprintf("BUILD: %s x%d  (letter = pick)", tab.def.Name, len(tab.builders))
		drawPanelTitle(in.buildRows[0], title)
		for i, t := range in.roles.tabs {
			if i >= len(in.tabRows) {
				break
			}
			r := in.tabRows[i]
			bg := panelBG
			switch {
			case i == in.tab:
				bg = panelActive
			case r.contains(mouse):
				bg = panelHover
			}
			rl.DrawRectangle(int32(r.Min.X), int32(r.Min.Y), int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y), bg)
			label := fitText(fmt.Sprintf("%s (%d)", t.def.Name, len(t.builders)), 16, int32(r.Max.X-r.Min.X)-8)
			rl.DrawText(label, int32(r.Min.X)+4, int32(r.Min.Y)+5, 16, rl.RayWhite)
		}
		for i, d := range tab.menu {
			r := in.buildRows[i]
			bg := panelBG
			switch {
			case d.ID == in.placing:
				bg = panelActive
			case r.contains(mouse):
				bg = panelHover
			}
			a.drawTile(r, bg, d, 0, nil, metal, energy)
		}
	}
	if len(in.factoryRows) > 0 {
		ro := &in.roles
		drawPanelHeader(in.factoryRows[0], factoryHeader(ro.factory.Name, len(ro.factories), len(ro.queue), ro.fronts, missilesReady(ro.factories, a.curr.Units, a.catalog), ro.factory.Magazine))
		for i, d := range ro.factoryMenu {
			r := in.factoryRows[i]
			bg := panelBG
			if r.contains(mouse) {
				bg = panelHover
			}
			a.drawTile(r, bg, d, queueCount(ro.queue, d.ID), frontProgress(ro.fronts, d.ID), metal, energy)
		}
	}
	if d, r, rate, ok := a.hoveredTile(); ok {
		a.drawTooltip(tooltipFor(a.tipInfo(d), rate), "", r)
	}
	defer a.flushTooltip() // last, so it sits above every other HUD element
	if info, ok := a.catalog[in.placing]; ok {
		msg := "placing " + info.Name + ": left-click build (shift = keep placing), right-click/Esc cancel"
		col := textDim
		if in.placeShown && in.place.Assist {
			msg = "assist: left-click to help build this " + info.Name
		}
		if in.placeShown && !in.place.OK {
			msg = "can't build here: " + in.place.Reason
			col = warnCol
		}
		x := min(int32(mouse.X)+18, int32(rl.GetScreenWidth())-rl.MeasureText(msg, 16)-8)
		y := min(int32(mouse.Y)+18, int32(hudBottom())-24)
		rl.DrawText(msg, x, y, 16, col)
	}
}

// drawPanelTitle draws title above the panel, shifted left if needed so a
// title wider than the panel (the factory panel sits at the right edge)
// stays on screen.
func drawPanelTitle(firstRow screenRect, title string) {
	x := min(int32(firstRow.Min.X), int32(rl.GetScreenWidth())-rl.MeasureText(title, 16)-8)
	rl.DrawText(title, max(x, 4), int32(firstRow.Min.Y)-20, 16, textDim)
}

// drawProgress draws production progress bars (each 0..1) along the bottom
// of row r: one segment per factory producing the row's item, side by side.
func drawProgress(r screenRect, ps []float64) {
	const h = 5
	for _, s := range progressSegments(r.Min.X, r.Max.X, len(ps)) {
		x, y := int32(s.x0), int32(r.Max.Y)-h
		w := s.x1 - s.x0
		rl.DrawRectangle(x, y, int32(w), h, rl.NewColor(30, 40, 60, 255))
		rl.DrawRectangle(x, y, int32(w*mathx.Clamp(ps[s.i], 0, 1)), h, selectColor)
	}
}

// drawPanelHeader draws lines (the first bright, the rest dim) on a panel
// background directly above a panel's first row, clipped to the panel's
// width, so the header never spills over the 3D view (it used to cover the
// rally flag in the -demo-factory shot).
func drawPanelHeader(firstRow screenRect, lines []string) {
	const lineH, size = 18, 16
	x, w := int32(firstRow.Min.X), int32(panelWidth) // the column width, not the (narrower) first tile
	top := int32(firstRow.Min.Y) - int32(len(lines))*lineH - 6
	rl.DrawRectangle(x, top, w, int32(len(lines))*lineH+4, panelBG)
	for i, l := range lines {
		col := textDim
		if i == 0 {
			col = rl.RayWhite
		}
		rl.DrawText(fitText(l, size, w-12), x+6, top+3+int32(i)*lineH, size, col)
	}
}

// fitText shortens s with ".." until it is at most width pixels wide.
func fitText(s string, size, width int32) string {
	if rl.MeasureText(s, size) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && rl.MeasureText(string(r)+"..", size) > width {
		r = r[:len(r)-1]
	}
	return string(r) + ".."
}

// drawResourceBar draws metal and energy for the local player at the top center.
func (a *App) drawResourceBar() {
	p, ok := findPlayer(a.curr, localPlayer)
	if !ok {
		return
	}
	rects := resourceBarRects(float64(rl.GetScreenWidth()))
	names := [2]string{"METAL", "ENERGY"}
	res := [2]protocol.Resource{p.Metal, p.Energy}
	cols := [2]rl.Color{metalCol, energyCol}
	for i, r := range rects {
		drawResource(r, names[i], res[i], cols[i])
	}
	if i := hitRow(rects, mousePt()); i >= 0 {
		drawResourceTooltip(rects[i], names[i], resourceTooltip(res[i]))
	}
}

// drawResource draws one bar: fill = stored/capacity, the label on the left,
// the net rate (green/red/neutral) on the right, and the low-resource
// warning underneath while builds are throttled.
func drawResource(rect screenRect, name string, r protocol.Resource, col rl.Color) {
	x, y := rect.Min.X, rect.Min.Y
	w, h := rect.Max.X-rect.Min.X, rect.Max.Y-rect.Min.Y
	rl.DrawRectangle(int32(x), int32(y), int32(w), int32(h), panelBG)
	if r.Capacity > 0 {
		fill := mathx.Clamp(r.Stored/r.Capacity, 0, 1)
		fc := col
		fc.A = 110
		rl.DrawRectangle(int32(x), int32(y), int32(w*fill), int32(h), fc)
	}
	rl.DrawRectangleLines(int32(x), int32(y), int32(w), int32(h), col)
	rl.DrawText(resourceLabel(name, r), int32(x)+6, int32(y)+3, 16, rl.White)
	net := netRate(r)
	flow := formatRate(net)
	fw := rl.MeasureText(flow, 16)
	rl.DrawText(flow, int32(x+w)-fw-6, int32(y)+3, 16, rateColor(net))
	if warn, ok := lowResourceWarning(name, r); ok {
		rl.DrawText(warn, int32(x)+6, int32(y+h)+4, 16, warnCol)
	}
}

// rateColor is the color of a displayed rate: green up, red down, white zero.
func rateColor(v float64) rl.Color {
	switch rateSign(v) {
	case 1:
		return rateUpCol
	case -1:
		return rateDownCol
	}
	return rl.White
}

// drawResourceTooltip draws the hover breakdown under a bar, right-aligned
// with it (clear of the debug text at the top left) and below the
// low-resource warning line so both stay readable. Labels are dim, values
// right-aligned and colored by sign.
func drawResourceTooltip(bar screenRect, title string, lines []tipLine) {
	const lineH, size, pad, colGap = 18, 16, 8, 16
	var lw, vw int32
	for _, l := range lines {
		lw = max(lw, rl.MeasureText(l.label, size))
		vw = max(vw, rl.MeasureText(l.value, size))
	}
	w := max(lw+colGap+vw, rl.MeasureText(title, size)) + 2*pad
	x := int32(bar.Max.X) - w
	y := int32(bar.Max.Y) + 24
	hgt := int32(len(lines)+1)*lineH + 2*pad - 2
	rl.DrawRectangle(x, y, w, hgt, tooltipBG)
	rl.DrawRectangleLines(x, y, w, hgt, textDim)
	rl.DrawText(title, x+pad, y+pad, size, rl.White)
	for i, l := range lines {
		ly := y + pad + int32(i+1)*lineH
		rl.DrawText(l.label, x+pad, ly, size, textDim)
		col := rateColor(float64(l.sign))
		if l.warn {
			col = warnCol
		}
		rl.DrawText(l.value, x+w-pad-rl.MeasureText(l.value, size), ly, size, col)
	}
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
