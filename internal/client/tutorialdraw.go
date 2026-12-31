package client

import (
	"fmt"
	"image"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How a lesson looks: a plate at the top right with the step at hand, and marks
// on whatever the player is asked to look at. The plate stays clear of the
// panels at the bottom and the marks stay around things, never over them.

// ---------------------------------------------------------------- the words

// piece is part of a text: words, or the name of a key.
type piece struct {
	text string
	key  bool
}

// lessonText fills in the names and keys of a step's text (tutorialsteps.go
// says how they are written). What it doesn't know stays as it is, and is named
// in unknown.
func lessonText(s string, keys ActionMap, catalog map[protocol.DefID]protocol.DefInfo) (out []piece, unknown []string) {
	add := func(p piece) {
		if n := len(out); n > 0 && !p.key && !out[n-1].key {
			out[n-1].text += p.text
		} else if p.text != "" {
			out = append(out, p)
		}
	}
	for s != "" {
		i := strings.IndexAny(s, "{[")
		if i < 0 {
			add(piece{text: s})
			break
		}
		end := strings.IndexByte(s[i:], map[byte]byte{'{': '}', '[': ']'}[s[i]])
		if end < 0 {
			add(piece{text: s})
			unknown = append(unknown, s[i:])
			break
		}
		add(piece{text: s[:i]})
		word, open := s[i+1:i+end], s[i]
		s = s[i+end+1:]
		if open == '{' {
			d, ok := catalog[protocol.DefID(word)]
			if !ok {
				unknown = append(unknown, word)
				d.Name = word
			}
			add(piece{text: d.Name})
			continue
		}
		name, ok := lessonKey(word, keys, catalog)
		if !ok {
			unknown = append(unknown, word)
		}
		add(piece{name, true})
	}
	return out, unknown
}

// lessonKey is the name on the key that word stands for.
func lessonKey(word string, keys ActionMap, catalog map[protocol.DefID]protocol.DefInfo) (string, bool) {
	switch word {
	case "Shift", "F2": // the whole army's key can't be changed (armykeys.go)
		return word, true
	case "Ctrl":
		return controlName(), true
	case "Alt":
		return altName(), true
	}
	if len(word) == 1 && word[0] >= '0' && word[0] <= '9' {
		return word, true
	}
	if id, ok := strings.CutPrefix(word, "build:"); ok {
		d := catalog[protocol.DefID(id)]
		return strings.ToUpper(d.Hotkey), d.Hotkey != ""
	}
	for _, d := range actionDefs {
		if d.name == word {
			return keyName(keys.Key(d.act)), keys.Key(d.act) != 0
		}
	}
	return word, false
}

// ---------------------------------------------------------------- the plate

type panelAct uint8

const (
	panelNone panelAct = iota
	panelSkip
	panelLeave
	panelNext
	panelAgain
	panelPlay
)

// lessonPanel is where the plate and its buttons are.
type lessonPanel struct {
	box  screenRect
	keys [2]screenRect
	acts [2]panelAct
}

const (
	lessonWide = 560.0 // design pixels
	lessonTop  = 104.0
	lessonPad  = 30.0
)

// flow writes pieces in lines of width w, words white or in col and keys as key
// caps, and returns the height it took. Without draw it only measures.
func flow(ps []piece, x, y, w, v float64, col rl.Color, draw bool) float64 {
	size := visorSize(v)
	line, space := math.Round(float64(size)*1.42), float64(faceWidth(faceBody, "n", size))*0.52
	atX, atY := 0.0, 0.0
	glued := true // to what is before it: no space, no new line
	put := func(s string, key bool) {
		f, pad := faceBody, 0.0
		if key {
			f, pad = faceBold, float64(size)*0.42
		}
		wide := float64(faceWidth(f, s, size)) + 2*pad
		if key {
			wide = math.Max(wide, float64(size)*1.35)
		}
		if !glued {
			atX += space
			if atX+wide > w {
				atX, atY = 0, atY+line
			}
		}
		if draw {
			px0, py := math.Round(x+atX), math.Round(y+atY)
			if key {
				keyCap(boxAt(px0, py-math.Round(float64(size)*0.18), wide, math.Round(float64(size)*1.3)), s, size, col.A)
			} else {
				shadowText(f, s, int32(px0), int32(py), size, col)
			}
		}
		atX += wide
	}
	for _, p := range ps {
		if p.key {
			put(p.text, true)
			glued = true
			continue
		}
		words := strings.Split(p.text, " ")
		for i, word := range words {
			if i > 0 {
				glued = false
			}
			if word != "" {
				put(word, false)
				glued = false
			}
		}
		if words[len(words)-1] != "" {
			glued = true
		}
	}
	return atY + line
}

// keyCap draws a key with its name on it.
func keyCap(r screenRect, name string, size int32, a uint8) {
	base := rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y))
	rl.DrawRectangleRounded(base, 0.28, 6, rl.NewColor(10, 14, 18, a))
	top := rl.NewRectangle(base.X+1.5, base.Y+1, base.Width-3, base.Height-4)
	rl.DrawRectangleRounded(top, 0.28, 6, rl.NewColor(214, 222, 230, a))
	faceText(faceBold, name, int32(base.X+base.Width/2)-faceWidth(faceBold, name, size)/2, int32(top.Y+top.Height/2)-size*47/100, size, rl.NewColor(24, 30, 37, a))
}

// drawLessonPanel draws the plate and notes where its buttons are.
func (a *App) drawLessonPanel() {
	t := &a.tut
	if !t.on || a.pause.open() {
		return
	}
	r := t.run
	wide, pad := px(lessonWide), px(lessonPad)
	x0, y0 := float64(rl.GetScreenWidth())-wide, px(lessonTop)
	if a.curr.Landing.On {
		y0 = px(78) + 120 // below the landing's own words, whose clock it would cover in a small window
	}
	x, w := x0+pad+px(8), wide-2*pad-px(14)
	fade := uint8(255 * mathx.Clamp(t.age*5, 0, 1))
	white, dim, amber := visorText, visorDim, visorWarm
	white.A, dim.A, amber.A = fade, fade, fade

	head := fmt.Sprintf("LESSON %d", r.n+1)
	title, why := "", []piece(nil)
	var todo, hint []piece
	acts, labels := [2]panelAct{panelSkip, panelLeave}, [2]string{"Skip step", "Leave lesson"}
	have, want := 0, 0
	s := r.now()
	text := func(s string) []piece { p, _ := lessonText(s, a.keys, a.catalog); return p }
	switch {
	case r.state == runDone:
		title, why = "Lesson done", text(r.lesson().end)
		if r.skip[len(r.skip)-1] {
			title, why = "Lesson over", text("You can play it again whenever you like.")
		}
		acts, labels = [2]panelAct{panelNext, panelLeave}, [2]string{"Next lesson", "All lessons"}
		if r.n+1 == len(lessons) {
			acts[0], labels[0] = panelPlay, "Play a match"
		}
	case r.state == runLost:
		title, why = "Your commander fell", text("When your commander dies, you are out of the match. Keep it away from bigger armies, and try the lesson again.")
		acts, labels = [2]panelAct{panelAgain, panelLeave}, [2]string{"Try again", "All lessons"}
	case s != nil:
		title, why = strings.TrimSpace(plain(text(s.title))), text(s.why)
		if r.ticked == 0 {
			todo = text(t.next.text)
		}
		if s.count != nil {
			have, want = s.count(&t.view)
			have = min(have, want)
		}
		if s.hint != "" && r.idle > hintAfter && r.ticked == 0 {
			hint = text(s.hint)
		}
	}

	// Heights first: the shade is behind everything.
	const vTitle, vWhy, vTodo = 42.0, 28.0, 31.0
	yTitle := y0 + px(70)
	yWhy := yTitle + px(36)
	hWhy := flow(why, x, yWhy, w, vWhy, dim, false)
	yWell := yWhy + hWhy + px(12)
	icon := px(74)
	hWell := 0.0
	if s != nil {
		hWell = math.Max(flow(todo, 0, 0, w-icon-px(34), vTodo, white, false)+px(26), px(92))
		if want > 0 {
			hWell += px(26)
		}
	}
	yHint := yWell + hWell + px(12)
	hHint := 0.0
	if hint != nil {
		hHint = flow(hint, 0, 0, w, vWhy, amber, false) + px(8)
	}
	yKeys := yHint + hHint
	if s == nil {
		yKeys = yWell
	}
	box := screenRect{Min: screenPt{x0, y0}, Max: screenPt{x0 + wide + px(10), yKeys + px(46) + px(24)}}
	t.panel.box, t.panel.acts = box, acts

	visorSheet(box)
	stamp(faceBold, head, x+px(16), y0+px(28), 23, visorWarm, alignLeft)
	pipX := x0 + wide - pad
	for i := len(r.lesson().steps) - 1; i >= 0; i-- {
		if r.lesson().steps[i].given && i != r.step {
			continue
		}
		col := rl.Fade(visorIce, 0.28)
		switch {
		case i < r.step && !r.skip[i] || r.state == runDone && !r.skip[i], i == r.step && r.ticked > 0:
			col = visorGood
		case i < r.step:
			col = visorDim
		case i == r.step && r.state == runOn:
			col = visorWarm
		}
		pipX -= px(26)
		rl.DrawRectangleRounded(rl.NewRectangle(float32(pipX), float32(y0+px(24)), float32(px(20)), float32(math.Max(px(9), 4))), 0.8, 4, col)
	}
	col := rl.White
	if r.state == runDone && !r.skip[len(r.skip)-1] {
		col = visorGood
	} else if r.state == runLost {
		col = visorWarn
	}
	col.A = fade
	stamp(faceBold, fitFace(faceBold, title, visorSize(vTitle), int32(w)), x, yTitle+px(6), vTitle, col, alignLeft)
	flow(why, x, yWhy, w, vWhy, dim, true)
	if s != nil {
		well := boxAt(x-px(8), yWell, w+px(16), hWell)
		visorWell(well)
		mid := yWell + (hWell-pickF(want > 0, px(26), 0))/2
		c := rl.NewVector2(float32(x+icon/2+px(4)), float32(mid))
		if r.ticked > 0 {
			drawTick(c, float32(px(26)), visorGood)
			stamp(faceBold, "DONE", x+icon+px(20), mid, 34, visorGood, alignLeft)
		} else {
			a.drawGesture(c, icon, t.next)
			h := flow(todo, 0, 0, w-icon-px(34), vTodo, white, false)
			flow(todo, x+icon+px(20), mid-h/2+px(5), w-icon-px(34), vTodo, white, true)
		}
		if want > 0 {
			barW := (w - px(70)) / float64(want)
			for i := range want {
				b := boxAt(x+px(4)+float64(i)*barW, well.Max.Y-px(24), barW-px(5), math.Max(px(9), 4))
				if i < have {
					visorBar(b, visorGood)
				} else {
					rl.DrawRectangleRounded(rl.NewRectangle(float32(b.Min.X), float32(b.Min.Y), float32(b.Max.X-b.Min.X), float32(b.Max.Y-b.Min.Y)), 1, 4, rl.Fade(visorIce, 0.28))
				}
			}
			stamp(faceBold, fmt.Sprintf("%d / %d", have, want), x+w, well.Max.Y-px(19), 24, visorText, alignRight)
		}
		flow(hint, x, yHint, w, vWhy, amber, true)
	}
	each := (w - px(14)) / 2
	for i := range t.panel.keys {
		k := boxAt(x+float64(i)*(each+px(14)), yKeys, each, px(46))
		t.panel.keys[i] = k
		uiButton(k, labels[i], visorSize(25), keyState{hot: k.contains(mousePt()), on: s == nil && i == 0})
	}
}

func plain(ps []piece) string {
	out := ""
	for _, p := range ps {
		out += p.text
	}
	return out
}

func drawTick(c rl.Vector2, r float32, col rl.Color) {
	softRing(c, r, 2, col)
	softLine([]rl.Vector2{{X: c.X - r*0.45, Y: c.Y}, {X: c.X - r*0.1, Y: c.Y + r*0.38}, {X: c.X + r*0.5, Y: c.Y - r*0.38}}, max(r*0.24, 3), col, nil)
}

// ---------------------------------------------------------------- the hands

type mouseKey struct {
	h     int32
	lit   uint8 // 0 = nothing, 1 left, 2 wheel, 3 right
	color rl.Color
}

// picture draws a mouse seen from above, h pixels tall.
func (k mouseKey) picture() *image.RGBA {
	h := float64(k.h)
	w := math.Round(h * 0.64)
	img := image.NewRGBA(image.Rect(0, 0, int(w)+2, int(h)+2))
	ink := [3]float64{16, 21, 27}
	for y := range int(h) + 2 {
		for x := range int(w) + 2 {
			p := pt2{float64(x) - 0.5, float64(y) - 0.5}
			d, _, _ := roundDist(w, h, w*0.46, p)
			if d > 0.5 {
				continue
			}
			c := mix3([3]float64{226, 232, 238}, [3]float64{158, 168, 178}, p.y/h)
			lit := [3]float64{float64(k.color.R), float64(k.color.G), float64(k.color.B)}
			seam := h * 0.42
			line := math.Max(h*0.02, 1)
			wheel, _, _ := roundDist(w*0.16, h*0.2, w*0.08, pt2{p.x - w*0.42, p.y - h*0.12})
			switch {
			case wheel < 0:
				c = ink
				if k.lit == 2 {
					c = lit
				}
			case wheel < line*1.3:
				c = ink
			case p.y < seam && math.Abs(p.x-w/2) < line*0.8, math.Abs(p.y-seam) < line*0.8:
				c = ink
			case p.y < seam && (k.lit == 1 && p.x < w/2 || k.lit == 3 && p.x > w/2):
				c = lit
			}
			if d > -line*1.2 {
				c = ink
			}
			i := img.PixOffset(x, y)
			for j := range 3 {
				img.Pix[i+j] = uint8(c[j])
			}
			img.Pix[i+3] = uint8(255 * mathx.Clamp(0.5-d, 0, 1))
		}
	}
	return img
}

// drawGesture shows around c what the hands do in m, size pixels tall.
func (a *App) drawGesture(c rl.Vector2, size float64, m move) {
	now := a.lessonClock()
	beat := math.Mod(now, 1.5) / 1.5
	press := beat > 0.25 && beat < 0.55
	swing := float32(math.Sin(now*2.4) * size * 0.16)
	k := mouseKey{h: int32(size * 0.92), color: visorWarm}
	light := func(on bool, b uint8) {
		if on {
			k.lit = b
		}
	}
	chevron := 0.0
	switch m.do {
	case gWait:
		for i := range 3 {
			g := 0.35 + 0.65*math.Max(0, math.Sin(now*3-float64(i)*0.9))
			rl.DrawCircleV(rl.NewVector2(c.X+float32((float64(i)-1)*size*0.26), c.Y), float32(size*0.085), rl.Fade(visorWarm, float32(g)))
		}
		return
	case gKey:
		name := keyName(m.key)
		down := 0.0
		if press {
			down = size * 0.05
		}
		s := visorSize(34)
		w := math.Max(size*0.72, float64(faceWidth(faceBold, name, s))+size*0.3)
		if w > size*1.2 {
			s = visorSize(22)
			w = math.Max(size*0.72, float64(faceWidth(faceBold, name, s))+size*0.2)
		}
		keyCap(boxAt(float64(c.X)-w/2, float64(c.Y)-size*0.36+down, w, size*0.72-down), name, s, 255)
		return
	case gClick, gModClick, gKeyClick:
		light(press, 1)
	case gRightClick:
		light(press, 3)
	case gBox, gPlace:
		k.lit = 1
		c.X += swing
		c.Y += swing * 0.6
	case gLine:
		k.lit = 3
		c.X += swing
	case gPull:
		k.lit = 2
		c.X += swing
	case gZoomIn, gZoomOnto:
		k.lit, chevron = 2, -1
	case gZoomOut:
		k.lit, chevron = 2, 1
	}
	if a.settings.General.InvertZoom {
		chevron = -chevron
	}
	t := cachedTexture(k, k.picture)
	rl.DrawTextureV(t, rl.NewVector2(float32(math.Round(float64(c.X)-float64(t.Width)/2)), float32(math.Round(float64(c.Y)-float64(t.Height)/2))), rl.White)
	if chevron != 0 {
		x := c.X + float32(size*0.44)
		for i := range 2 {
			f := math.Mod(now*1.1+float64(i)*0.5, 1)
			y := c.Y + float32(chevron*(f-0.5)*size*0.7)
			d := float32(size * 0.09)
			softLine([]rl.Vector2{{X: x - d, Y: y - float32(chevron)*d}, {X: x, Y: y}, {X: x + d, Y: y - float32(chevron)*d}}, max(d*0.55, 2.5), rl.Fade(visorWarm, float32(math.Sin(f*math.Pi))), nil)
		}
	}
}

// lessonClock runs the marks: with the frames in a recording.
func (a *App) lessonClock() float64 {
	if a.exactTiming() {
		return float64(a.frameNo) / 60
	}
	return rl.GetTime()
}

// ---------------------------------------------------------------- the marks

var lessonDecals decalBatch

// drawLessonGround paints rings around the places and units of the move at hand
// (3D pass).
func (a *App) drawLessonGround(alpha float64) {
	t := &a.tut
	if !t.on || t.run.now() == nil {
		return
	}
	b := &lessonDecals
	b.reset()
	cam := a.camView().Pos
	pulse := 0.5 + 0.5*math.Sin(a.lessonClock()*4)
	for _, p := range t.next.at {
		if p.body != a.focus || t.next.do == gBox {
			continue
		}
		pos, r := p.pos, p.r
		switch p.kind {
		case ptGround:
		case ptUnit:
			if a.catalog[a.defOfUnit(p.id)].Layer != protocol.LayerLand {
				continue // in the air: only the mark over it
			}
			r = r*1.35 + 3
		default:
			continue
		}
		origin := a.bodyPos(p.body, alpha)
		w := decalWidth(cam.Dist(origin.Add(pos)), 3, 0.8)
		col := visorWarm
		b.ring(a.surfaceOf(p.body), origin, pos, r, w, 56, col)
		col.A = uint8(150 * (1 - pulse))
		b.ring(a.surfaceOf(p.body), origin, pos, r*(1+0.35*pulse), w*0.7, 56, col)
	}
	b.draw(cam)
}

func (a *App) defOfUnit(id protocol.EntityID) protocol.DefID {
	for i := range a.curr.Units {
		if a.curr.Units[i].ID == id {
			return a.curr.Units[i].Def
		}
	}
	return ""
}

// drawLessonMarks draws the marks over places, tiles and buttons, and arrows to
// what is off the screen (2D pass).
func (a *App) drawLessonMarks() {
	t := &a.tut
	if !t.on || t.run.now() == nil || a.pause.open() {
		return
	}
	m := t.next
	var lo, hi screenPt
	var ends []screenPt
	marked := false // one arrow at the edge is enough
	for i, p := range m.at {
		if r, ok := a.pointerRect(p); ok {
			a.drawFrame(r)
			continue
		}
		var at screenPt
		on := false
		label := p.label
		switch p.kind {
		case ptUnit, ptGround:
			if p.body != a.focus || a.sys.on {
				continue
			}
			at, on = a.lessonPlace(p.body, p.pos)
		case ptBody:
			c := rl.GetWorldToScreen(vec(a.bodyPos(p.body, a.lessonAlpha())), a.camera3D())
			at, on = screenPt{float64(c.X), float64(c.Y) - px(30)}, a.sys.on
		default:
			continue
		}
		if !on {
			if !marked && p.kind != ptBody {
				a.drawAwayArrow(p, label)
				marked = true
			}
			continue
		}
		if m.do == gBox {
			if len(ends) == 0 {
				lo, hi = at, at
			}
			lo, hi = screenPt{math.Min(lo.X, at.X), math.Min(lo.Y, at.Y)}, screenPt{math.Max(hi.X, at.X), math.Max(hi.Y, at.Y)}
			ends = append(ends, at)
			continue
		}
		ends = append(ends, at)
		if drag := m.do == gLine || m.do == gPlace; drag && i == 0 { // the way to the other end goes up as often as not
			size := visorSize(28)
			shadowText(faceBold, label, int32(at.X)-faceWidth(faceBold, label, size)/2, int32(at.Y+px(48)), size, visorWarm)
		} else if i < 3 {
			a.drawChevron(at, label)
		}
	}
	now := a.lessonClock()
	switch {
	case m.do == gBox && len(ends) > 0 && !a.input.dragging:
		g := px(46)
		lo, hi = screenPt{lo.X - g, lo.Y - g}, screenPt{hi.X + g, hi.Y + g}
		f := mathx.Clamp(math.Mod(now, 2.2)/1.2, 0, 1)
		f = f * f * (3 - 2*f)
		r := screenRect{Min: lo, Max: screenPt{lo.X + (hi.X-lo.X)*f, lo.Y + (hi.Y-lo.Y)*f}}
		rl.DrawRectangleLinesEx(rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y)), 2, visorWarm)
		glowDot(rl.NewVector2(float32(r.Max.X), float32(r.Max.Y)), float32(px(26)), visorWarm)
	case (m.do == gLine || m.do == gPlace) && len(ends) == 2 && !a.input.line.shown && !a.input.build.moved:
		f := mathx.Clamp(math.Mod(now, 2.2)/1.4, 0, 1)
		p := func(f float64) rl.Vector2 {
			return rl.NewVector2(float32(ends[0].X+(ends[1].X-ends[0].X)*f), float32(ends[0].Y+(ends[1].Y-ends[0].Y)*f))
		}
		softLine([]rl.Vector2{p(0), p(f)}, 5, visorWarm, nil)
		glowDot(p(f), float32(px(26)), visorWarm)
	}
}

// pointerRect is where the tile, button or gauge of p is.
func (a *App) pointerRect(p pointer) (screenRect, bool) {
	in := &a.input
	row := func(rows []screenRect, i int) (screenRect, bool) {
		if i < 0 || i >= len(rows) {
			return screenRect{}, false
		}
		return rows[i], true
	}
	index := func(menu []protocol.DefInfo) int {
		for i := range menu {
			if menu[i].ID == p.def {
				return i
			}
		}
		return -1
	}
	switch p.kind {
	case ptGauge:
		r, ok := row(resourceBarRects(float64(rl.GetScreenWidth())), p.n)
		r.Max.Y = px(72)
		return r, ok
	case ptBuild:
		if i := index(tabMenu(in.roles.tabs, in.tab)); i >= 0 {
			return row(in.buildRows, i)
		}
		for i := range in.roles.tabs {
			if index(tabMenu(in.roles.tabs, i)) >= 0 {
				return row(in.tabRows, i)
			}
		}
	case ptQueue:
		return row(in.factoryRows, index(in.roles.factoryMenu))
	case ptOrder:
		for i, b := range in.cmdButtons {
			if b.kind == p.act {
				return row(in.cmdRows, i)
			}
		}
	}
	return screenRect{}, false
}

// drawFrame draws a pulsing frame around r.
func (a *App) drawFrame(r screenRect) {
	pulse := 0.5 + 0.5*math.Sin(a.lessonClock()*5)
	g := 3 + 3*pulse
	w := math.Max(px(4), 2.5)
	b := rl.NewRectangle(float32(r.Min.X-g), float32(r.Min.Y-g), float32(r.Max.X-r.Min.X+2*g), float32(r.Max.Y-r.Min.Y+2*g))
	rl.DrawRectangleLinesEx(rl.NewRectangle(b.X-2, b.Y-2, b.Width+4, b.Height+4), float32(w+4), rl.Fade(visorWarm, float32(0.12+0.2*pulse)))
	rl.DrawRectangleLinesEx(b, float32(w), visorWarm)
}

// drawChevron draws an arrow that bounces above p, and a name over it.
func (a *App) drawChevron(p screenPt, label string) {
	s := px(20)
	y := p.Y - px(34) - px(10)*math.Abs(math.Sin(a.lessonClock()*4))
	tri := func(grow float64, col rl.Color) {
		l, r, b := rl.NewVector2(float32(p.X-s-grow), float32(y-s-grow*0.6)), rl.NewVector2(float32(p.X+s+grow), float32(y-s-grow*0.6)), rl.NewVector2(float32(p.X), float32(y+grow*1.4))
		rl.DrawTriangle(l, b, r, col)
	}
	tri(3, rl.NewColor(0, 0, 0, 170))
	tri(0, visorWarm)
	if label != "" {
		size := visorSize(28)
		shadowText(faceBold, label, int32(p.X)-faceWidth(faceBold, label, size)/2, int32(y-s)-size-int32(px(16)), size, visorWarm)
	}
}

// drawAwayArrow points the way to p, which is off the screen or behind the
// planet: along the ground from the middle of the view.
func (a *App) drawAwayArrow(p pointer, label string) {
	up := mvec(a.cam.Dir)
	to := p.pos.Norm().ProjectOnPlane(up)
	if to.LenSq() < 1e-9 {
		return
	}
	cam := a.camView()
	x, y := to.Dot(cam.Forward.Cross(cam.Up)), -to.Dot(cam.Up)
	ang := math.Atan2(y, x)
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	r := math.Min(sw, sh)*0.3 + px(12)*math.Sin(a.lessonClock()*5)
	c, s := math.Cos(ang), math.Sin(ang)
	pt := func(along, across float64) rl.Vector2 {
		return rl.NewVector2(float32(sw/2+c*(r+along)-s*across), float32(sh/2+s*(r+along)+c*across))
	}
	k := px(26)
	for _, q := range []struct {
		grow float64
		col  rl.Color
	}{{4, rl.NewColor(0, 0, 0, 170)}, {0, visorWarm}} {
		tip, l, rr, in := pt(k*1.5+q.grow*1.5, 0), pt(-k-q.grow, k+q.grow), pt(-k-q.grow, -k-q.grow), pt(-k*0.4, 0)
		rl.DrawTriangle(tip, rr, in, q.col)
		rl.DrawTriangle(tip, in, l, q.col)
		rl.DrawTriangle(tip, in, rr, q.col) // whichever way around it is
		rl.DrawTriangle(tip, l, in, q.col)
	}
	if label != "" {
		size := visorSize(28)
		at := pt(-k*3, 0)
		shadowText(faceBold, label, int32(at.X)-faceWidth(faceBold, label, size)/2, int32(at.Y)-size/2, size, visorWarm)
	}
}
