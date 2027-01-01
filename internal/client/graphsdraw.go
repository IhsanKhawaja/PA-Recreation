package client

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Drawing of the page after a match (graphs.go), inside zoomed.

var (
	graphGrid = rl.NewColor(120, 138, 160, 42)
	graphInk  = rl.NewColor(158, 171, 187, 255)
)

// graphsLayout is the page on a sw x sh window: its plate and the four wells.
func graphsLayout(sw, sh float64, players int) (page screenRect, wells [4]screenRect, back screenRect) {
	w, h := math.Min(sw-32, 1200), math.Min(sh-32, 744)
	page = boxAt(math.Round((sw-w)/2), math.Round((sh-h)/2), w, h)
	const pad, gap, foot = 28.0, 14.0, 66.0
	head := 118 + 20*float64(max(killRows(players)-2, 0))
	cw, ch := math.Floor((w-2*pad-gap)/2), math.Floor((h-head-foot-gap)/2)
	for i := range wells {
		wells[i] = boxAt(page.Min.X+pad+float64(i%2)*(cw+gap), page.Min.Y+head+float64(i/2)*(ch+gap), cw, ch)
	}
	return page, wells, boxAt(page.Max.X-pad-190, page.Max.Y-foot+12, 190, 40)
}

// graphPlot is the part of a well that the lines are in: numbers stand at its left
// and right, times below.
func graphPlot(well screenRect) screenRect {
	return screenRect{Min: screenPt{well.Min.X + 52, well.Min.Y + 40}, Max: screenPt{well.Max.X - 96, well.Max.Y - 26}}
}

// drawGraphsButton draws the button that opens the page, at x, y.
func (a *App) drawGraphsButton(x, y, w int32) {
	if a.menuButton(x, y, w, 44, "Graphs", maNone, false) {
		a.graphsOn = true
	}
}

// drawGraphs draws the page.
func (a *App) drawGraphs() {
	sw, sh := winW(), winH()
	fillBox(0, 0, int32(sw)+1, int32(sh)+1, rl.NewColor(0, 0, 0, 170))
	page, wells, back := graphsLayout(sw, sh, len(a.curr.Players))
	visorPane(page, rl.White)
	x := page.Min.X + 30
	title := "HOW THE MATCH WENT"
	if b, ok := a.verdict(); ok && a.curr.GameOver && !watching {
		title = b.title + "  -  HOW IT WENT"
	}
	stampAt := func(f face, s string, x, y float64, size int32, col rl.Color) int32 {
		faceText(f, s, int32(x), int32(y)+1, size, rl.NewColor(0, 0, 0, 190))
		faceText(f, s, int32(x), int32(y), size, col)
		return faceWidth(f, s, size)
	}
	stampAt(faceBold, title, x, page.Min.Y+18, 30, rl.White)
	me := localPlayer
	if watching {
		me = 0
	}
	if s := graphStory(&a.curr, me); s != "" {
		stampAt(faceBody, fitText(s, 20, int32(page.Max.X-x-30)), x, page.Min.Y+55, 20, visorText)
	}
	// Who is who: the lines' colors, with the score.
	n := len(a.curr.Players)
	rows := killRows(n)
	per := (n + rows - 1) / rows
	room := (page.Max.X-x-30)/float64(per) - 64
	lx, ly := x, page.Min.Y+86
	if rows > 1 {
		ly = page.Min.Y + 77
	}
	for i, p := range a.curr.Players {
		if i > 0 && i%per == 0 {
			lx, ly = x, ly+20
		}
		fillRound(rl.NewRectangle(float32(lx), float32(ly)+7, 22, 5), 1, 4, graphColor(p.ID))
		name, size := sideName(&a.curr, p.ID), int32(19)
		if n > 8 { // no room for whose side they are on
			name, size = playerName(p.ID), 17
		}
		if p.ID == localPlayer && !watching {
			if name += " (you)"; n > 8 {
				name = "You"
			}
		}
		noun := "kills"
		if p.Kills == 1 {
			noun = "kill"
		}
		text := fitText(fmt.Sprintf("%s: %d %s", name, p.Kills, noun), size, int32(room))
		wide := float64(stampAt(faceBody, text, lx+30, ly, size, visorText))
		if rows > 1 { // in columns
			wide = room
		}
		lx += 30 + wide + 34
	}

	h := a.curr.History
	first, last := h[0].Points[0].Tick, h[0].Points[len(h[0].Points)-1].Tick
	mouse, at := mousePt(), -1.0 // where the mouse is along the time, 0..1
	for _, w := range wells {
		if p := graphPlot(w); w.contains(mouse) && mouse.X >= p.Min.X-12 && mouse.X <= p.Max.X+12 {
			at = math.Max(0, math.Min(1, (mouse.X-p.Min.X)/(p.Max.X-p.Min.X)))
		}
	}
	for i := range graphs {
		a.drawGraph(&graphs[i], wells[i], first, last, at)
	}
	hint := ""
	if at >= 0 {
		t := uint64(first) + uint64(at*float64(last-first))
		hint = "At " + clockText(t) + " of " + clockText(uint64(last))
	}
	stampAt(faceBody, hint, x, back.Min.Y+11, 19, visorDim)
	b := Button{R: wRect{float32(back.Min.X), float32(back.Min.Y), float32(back.Max.X - back.Min.X), float32(back.Max.Y - back.Min.Y)}, Label: "Back"}
	drawButtonW(&b, false)
	if wHot(b.R) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		a.graphsOn = false
	}
}

// graphColor is a player's line: their color, a little lighter where it would be dark
// on the dark well.
func graphColor(id protocol.PlayerID) rl.Color {
	return mixColor(teamColors[int(id)%len(teamColors)], rl.White, 0.12)
}

// drawGraph draws g in well, from tick first to last. at is the moment that the mouse is
// at, 0..1, or less for none: the numbers at the right are then of that moment.
func (a *App) drawGraph(g *graph, well screenRect, first, last uint32, at float64) {
	visorWell(well)
	p := graphPlot(well)
	w, h := p.Max.X-p.Min.X, p.Max.Y-p.Min.Y
	tw := faceWidth(faceBold, g.title, 20)
	faceText(faceBold, g.title, int32(well.Min.X)+14, int32(well.Min.Y)+11, 20, visorText)
	drawText(fitText(g.unit, 16, int32(well.Max.X-well.Min.X)-tw-40), int32(well.Min.X)+24+tw, int32(well.Min.Y)+14, 16, graphInk)

	most := 0.0
	for _, s := range a.curr.History {
		for i := range s.Points {
			most = math.Max(most, g.of(&s.Points[i]))
		}
	}
	top, step := scaleTop(most)
	span := math.Max(float64(last-first), 1)
	px := func(t float64) float32 { return float32(p.Min.X + w*(t-float64(first))/span) }
	py := func(v float64) float32 { return float32(p.Max.Y - h*v/top) }
	for v := 0.0; v <= top*1.001; v += step {
		y := float32(math.Round(float64(py(v))))
		col := graphGrid
		if v == 0 {
			col.A = 110
		}
		fillRect(rl.NewRectangle(float32(p.Min.X), y, float32(w), 1), col)
		textRight(faceBody, axisText(v, top), int32(p.Min.X)-7, int32(y)-7, 14, graphInk)
	}
	every := timeStep(last - first)
	for t := (first/every + 1) * every; t <= last; t += every {
		if x := px(float64(t)); float64(x) < p.Max.X+20 {
			fillRect(rl.NewRectangle(x, float32(p.Max.Y), 1, 4), rl.NewColor(120, 138, 160, 130))
			textMid(faceBody, clockText(uint64(t)), int32(x), int32(p.Max.Y)+8, 14, graphInk)
		}
	}

	// The own line lies on top.
	order := make([]int, 0, len(a.curr.History))
	for i, s := range a.curr.History {
		if s.Player != localPlayer {
			order = append(order, i)
		}
	}
	for i, s := range a.curr.History {
		if s.Player == localPlayer {
			order = append(order, i)
		}
	}
	if at >= 0 {
		fillRect(rl.NewRectangle(float32(math.Round(p.Min.X+at*w)), float32(p.Min.Y), 1, float32(h)), rl.NewColor(220, 230, 245, 130))
	}
	now := float64(first) + math.Max(at, 0)*span
	read := make([]*protocol.HistoryPoint, len(a.curr.History))
	ys := make([]float64, len(read))
	for _, i := range order {
		s := &a.curr.History[i]
		pts := thin(s.Points, int(math.Max(w/2, 2)))
		line := make([]rl.Vector2, len(pts))
		for k := range pts {
			line[k] = rl.NewVector2(px(float64(pts[k].Tick)), py(g.of(&pts[k])))
		}
		softLine(line, 2, graphColor(s.Player), nil)
		read[i] = &s.Points[len(s.Points)-1]
		if at >= 0 {
			read[i] = pointAt(s.Points, now)
		}
		v := g.of(read[i])
		c := rl.NewVector2(px(float64(read[i].Tick)), py(v))
		fillCircle(c, 5, rl.NewColor(16, 21, 28, 255))
		fillCircle(c, 3.5, graphColor(s.Player))
		ys[i] = float64(c.Y) - 9
	}
	named := leading(len(ys), int((h+6)/14), func(i int) float64 {
		if a.curr.History[i].Player == localPlayer {
			return math.Inf(1)
		}
		return g.of(read[i])
	})
	tops := make([]float64, len(named))
	for k, i := range named {
		tops[k] = ys[i]
	}
	row := math.Min(18, (h+6)/float64(len(named)))
	for k, y := range spread(tops, row, p.Min.Y-10, p.Max.Y-4) {
		i := named[k]
		s := a.curr.History[i]
		x := int32(p.Max.X) + 12
		fillRound(rl.NewRectangle(float32(x), float32(y)+7, 10, 4), 1, 4, graphColor(s.Player))
		text := short(g.of(read[i]))
		faceText(faceBold, text, x+15, int32(y), 17, visorText)
		if g.count != nil {
			faceText(faceBody, fmt.Sprintf("(%d)", g.count(read[i])), x+19+faceWidth(faceBold, text, 17), int32(y)+1, 15, graphInk)
		}
	}
}

// leading are those of n lines, in order, that get their number beside the graph: all, or the
// most ones with the highest values where there is no room for more.
func leading(n, most int, value func(i int) float64) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	if n > most {
		slices.SortStableFunc(out, func(a, b int) int { return cmp.Compare(value(b), value(a)) })
		out = out[:max(most, 0)]
		slices.Sort(out)
	}
	return out
}
