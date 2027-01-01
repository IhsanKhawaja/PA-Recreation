package client

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Layout and drawing of the planet designer (designer.go).

const (
	designPanelX     = 30
	designPanelW     = 560
	designPanelRight = designPanelX + designPanelW
	designRowH       = 42
	designRowStep    = designRowH + 5
	designSliderStep = 54  // a slider with its label above it
	designMap        = 250 // the map of the orbits, each way
	designTop        = 58  // of the first row, from the panel's top
	designPage       = 5 * designSliderStep
)

var (
	designGood = rl.NewColor(150, 220, 160, 255)
	designBad  = rl.NewColor(255, 190, 110, 255)
	designSpot = rl.NewColor(255, 220, 120, 255)
)

// kindDots are the types' colors on the map and on the buttons.
var kindDots = map[planetspec.Kind]rl.Color{
	planetspec.Earth: rl.NewColor(96, 170, 190, 255), planetspec.Ocean: rl.NewColor(56, 120, 220, 255), planetspec.Lush: rl.NewColor(72, 168, 88, 255),
	planetspec.Desert: rl.NewColor(216, 172, 106, 255), planetspec.Ice: rl.NewColor(208, 228, 242, 255), planetspec.Volcano: rl.NewColor(226, 92, 48, 255),
	planetspec.Barren: rl.NewColor(166, 166, 174, 255), planetspec.Metal: rl.NewColor(104, 128, 170, 255), planetspec.Gas: rl.NewColor(208, 172, 132, 255),
}

func kindDot(s *planetspec.Spec) rl.Color {
	if s.Kind.Gas() && s.Knobs.Heat < -0.4 {
		return rl.NewColor(110, 170, 214, 255)
	}
	return kindDots[s.Kind]
}

// designRows are the rows over the pages: the system's name, its bodies, the name and the type
// of the one that is shown, what can be done with it, and the pages.
const designRows = 5

// designLayout is where the parts of the designer go.
type designLayout struct {
	panel  wRect
	left   float32
	rowY   [designRows]float32
	page   float32 // the top of the page
	status float32
	orbits wRect // the small map, at the bottom right of the screen; empty on the Place page and where the large one is
}

// layout places the widgets for a screen sh high.
func (d *designer) layout(sw, sh int32) designLayout {
	const inner = designPanelW - 48
	h := float32(designTop + designRows*designRowStep + 4 + designPage + 58 + setupRowH + 18)
	l := designLayout{panel: wRect{designPanelX, float32(math.Floor(float64(float32(sh)-h) / 2)), designPanelW, h}}
	l.left = l.panel.X + 24
	if d.tab != tabPlace && !d.chartOn() { // there the planet needs the room
		l.orbits = wRect{float32(sw) - 30 - designMap, float32(sh) - 30 - designMap, designMap, designMap}
	}
	for i := range l.rowY {
		l.rowY[i] = l.panel.Y + designTop + float32(i*designRowStep)
	}
	// row cuts part of a row's width: n equal pieces, the i-th.
	row := func(y float32, n, i int) wRect {
		w := (float32(inner) - 8*float32(n-1)) / float32(n)
		return wRect{l.left + float32(i)*(w+8), y, w, designRowH}
	}
	const label = 92
	d.redoB.R = wRect{l.left + inner - 84, l.panel.Y + 12, 84, 36}
	d.undoB.R = wRect{l.left + inner - 84 - 92, l.panel.Y + 12, 84, 36}
	d.name = wRect{l.left + label, l.rowY[0], inner - label, designRowH}
	d.other.R = wRect{l.left + inner - 154, l.rowY[0], 154, designRowH}
	if d.shown(dsOther) {
		d.name.W -= 162
	}
	n, gap, least, belt := min(d.sys.Bodies()+1, len(d.bodies)), float32(8), 8, float32(84)
	if n > least { // closer together
		gap = 4
	}
	if n > beltWords {
		belt = 42
	}
	d.beltB.R = wRect{l.left + inner - belt, l.rowY[1], belt, designRowH}
	w := (inner - belt - 8 - gap*float32(max(n, least)-1)) / float32(max(n, least))
	for i := range d.bodies {
		d.bodies[i].R = wRect{l.left + float32(i)*(w+gap), l.rowY[1], w, designRowH}
	}
	d.called = wRect{l.left + label, l.rowY[2], inner - label - 184, designRowH}
	d.kind.R = wRect{l.left + inner - 176, l.rowY[2], 176, designRowH}
	x := l.left
	for _, b := range []struct {
		r    *wRect
		w    float32
		here bool
	}{{&d.start.R, 138, d.shown(dsStart)}, {&d.first.R, 86, d.shown(dsFirst)}, {&d.copy.R, 66, true}, {&d.keep.R, 112, true}, {&d.remove.R, 78, true}} {
		if b.here {
			*b.r = wRect{x, l.rowY[3], b.w, designRowH}
			x += b.w + 8
		}
	}
	shown, at := 0, 0
	for i := range d.tabs {
		if d.tabShown(designTab(i)) {
			shown++
		}
	}
	for i := range d.tabs {
		if d.tabShown(designTab(i)) {
			d.tabs[i].R = row(l.rowY[4], shown, at)
			at++
		}
	}
	l.page = l.rowY[4] + designRowStep + 4
	d.seed = wRect{l.left + label, l.page, 190, designRowH}
	d.random.R = wRect{l.left + label + 198, l.page, inner - label - 198, designRowH}
	d.parts.R = wRect{l.left + label, l.page + designRowStep, inner - label, designRowH}
	d.around.R = wRect{l.left + label, l.page, inner - label, designRowH - 6} // its list of up to ten just fits the smallest window
	y := l.page
	if d.onBelt() { // its sliders have the rows over the pages too
		d.called, d.kind.R = wRect{}, wRect{}
		d.remove.R = wRect{l.left + inner - 78, l.rowY[2], 78, 34}
		y = l.rowY[2] + 37
	} else if d.tab == tabOrbit || d.tab == tabLand && !d.spec().Kind.Gas() { // a row of its own over the sliders
		y += designRowStep
	}
	if d.shown(dsParts) {
		y += designRowStep
	}
	if d.tab == tabPlace {
		for i := range d.tools {
			r := row(y+float32(i/brushCols)*37, brushCols, i%brushCols)
			r.H = 32
			d.tools[i].R = r
		}
		y += 3*37 + 1
		for i := range d.styles {
			d.styles[i].R = row(l.page+designPage-designRowH+2, numStyles, i)
		}
	}
	for i := range d.slider {
		if d.shown(dsSliders + i) {
			d.value[i] = wRect{l.left + inner - 96, y, 96, 24}
			if i == slPlayers {
				d.value[i] = wRect{l.left + inner - 130, y, 130, 24}
			}
			if i == slEngines && d.spec().Engines == 0 { // it says so in words
				d.value[i] = wRect{l.left + inner - 140, y, 140, 24}
			}
			d.slider[i].R = wRect{l.left + sliderInset, y + 24, inner - 2*sliderInset, 30}
			y += designSliderStep
		}
	}
	l.status = l.page + designPage + 4
	by := l.status + 54
	for i, b := range d.buttons() {
		b.R = row(by, 3, i)
		b.R.H = setupRowH
	}
	return l
}

// brushCols is how many of the Place page's tools stand beside each other.
const brushCols = 5

// sliderInset keeps the knob of a slider at either end inside the panel.
const sliderInset = 12

// orbitMinutes is how long body n takes for a turn (sim.moonYear and sunYear).
func orbitMinutes(s *planetspec.System, n int) float64 {
	if s.Parent(n) == 0 {
		return s.OrbitOf(n) * 30 / planetspec.UsualSunOrbit
	}
	return s.OrbitOf(n) * 6 / 2000
}

// making is the status while a planet isn't there yet.
const making = "Making the planet..."

// status is the line under the sliders, and whether it is a problem.
func (d *designer) status() (string, bool) {
	if d.ask != nil {
		return d.ask.text, true
	}
	switch err := d.sys.Check(); {
	case err != nil:
		return sentence(err), true
	case d.bad:
		return d.note, true
	}
	switch err, known := d.preview.answer(); {
	case known && err != nil:
		return strings.TrimSpace(d.note + " " + sentence(err)), true
	case d.note != "":
		return d.note, false
	case !known:
		return making, false
	}
	return d.about(), false
}

// about says what the body shown means in a match.
func (d *designer) about() string {
	if d.onBelt() {
		return beltAbout(d.sys.Belt)
	}
	n, k := d.body+1, d.spec().Kind
	if d.tab == tabOrbit {
		what := "the sun"
		if p := d.sys.Parent(n); p > 0 {
			what = "planet " + strconv.Itoa(p)
		}
		return fmt.Sprintf("Around %s in %.0f minutes", what, orbitMinutes(&d.sys, n))
	}
	switch {
	case d.tab == tabPlace:
		return d.placeAbout()
	case k.Gas():
		return "Nothing can land on a gas giant"
	case k == planetspec.Volcano:
		return "Ships can't sail on lava"
	case n > 1 && d.sys.CanStart(n):
		return "Room for " + upTo(d.spec().Room())
	}
	return ""
}

// drawDesigner updates the designer from this frame's input and draws it.
func (a *App) drawDesigner(sw, sh int32) {
	d := &a.menu.design
	l := d.layout(sw, sh)
	in := readWInput()
	mouse := in
	if n := d.mapHit(l.orbits, in); n > 0 {
		d.look(n - 1)
		in = in.noMouse()
	}
	if d.gallery.on { // it has the mouse and the keys
		in = in.noMouse()
		in.Keys = nil
	} else { // the click that opens it isn't one beside it
		mouse = mouse.noMouse()
		mouse.Keys = nil
	}
	if act := d.update(in); act != maNone {
		a.menu.action = act
	}
	l = d.layout(sw, sh) // another page has other sliders
	if d.chartOn() {
		a.findAngles(&d.map2, &d.sys)
		a.drawChartBack(sw, sh)
		if !d.gallery.on {
			a.drawSystemMap(l, in)
			d.chartInput(a.chartMouse(l, in))
			d.show()
			d.remember()
		}
	} else {
		a.designCamera(l, in)
		if d.backdrop {
			a.drawDesignMetal(l.panel)
		}
		a.designPlace(l, in)
	}

	uiPanel(l.panel.screen())
	text := func(s string, x, y float32, col rl.Color) { drawText(s, int32(x), int32(y), wFontPx, col) }
	faceText(faceWide, "System creator", int32(l.left), int32(l.panel.Y)+20, 22, lightCol)
	key := func(b *Button, at int, on, off bool) {
		uiButton(b.R.screen(), b.Label, wFontPx, keyState{hot: wHot(b.R), focus: d.focus.Cur == at, on: on, off: off})
	}
	key(&d.undoB, dsUndo, false, len(d.past) == 0 && d.sys == d.last)
	key(&d.redoB, dsRedo, false, len(d.future) == 0)
	const down = (designRowH - 22) / 2
	text("System", l.left, l.rowY[0]+down, lightDim)
	drawField(d.name, d.sys.Home.Name, "", d.focus.Cur == dsName, a.frameNo)
	if d.given.fresh && d.focus.Cur == dsName {
		drawPicked(d.name, d.sys.Home.Name)
	}
	for i := range d.bodies {
		if !d.shown(dsBodies + i) {
			continue
		}
		if i <= d.sys.Moons { // its type's color, then its number
			r, b := d.bodies[i].R, d.bodies[i]
			b.Label = ""
			on := i == d.body && !d.onBelt()
			key(&b, dsBodies+i, on, false)
			col := uiText(false)
			if on || wHot(r) {
				col = rl.White
			}
			num := d.bodies[i].Label
			wide := float32(measureText(num, wFontPx))
			if r.W < 38 { // no room beside each other
				fillCircle(rl.NewVector2(r.X+r.W/2, r.Y+9), 4, kindDot(d.sys.Body(i+1)))
				text(num, r.X+(r.W-wide)/2, r.Y+14, col)
			} else {
				fillCircle(rl.NewVector2(r.X+11, r.Y+r.H/2), 5, kindDot(d.sys.Body(i+1)))
				text(num, r.X+18+(r.W-22-wide)/2, r.Y+r.H/2-float32(wFontPx*47/100), col)
			}
		} else {
			key(&d.bodies[i], dsBodies+i, false, false)
		}
		if i == d.body && !d.onBelt() {
			underKey(d.bodies[i].R)
		}
	}
	d.drawBeltKey()
	if d.onBelt() {
		text("Asteroid belt", l.left, d.remove.R.Y+6, lightText)
	} else {
		text(fmt.Sprintf("Planet %d", d.body+1), l.left, l.rowY[2]+down, lightDim)
		drawField(d.called, d.spec().Called, "No name", d.focus.Cur == dsCalled, a.frameNo)
		key(&d.copy, dsCopy, false, !d.shown(dsCopy))
		key(&d.keep, dsKeep, false, false)
	}
	if d.shown(dsStart) {
		key(&d.start, dsStart, d.sys.CanStart(d.body+1), false)
		key(&d.first, dsFirst, false, false)
	}
	if d.shown(dsRemove) {
		key(&d.remove, dsRemove, false, false)
	}
	for i := range d.tabs {
		if d.shown(dsTabs + i) {
			key(&d.tabs[i], dsTabs+i, designTab(i) == d.tab, false)
		}
	}
	if d.shown(dsSeed) {
		text("Seed", l.left, d.seed.Y+down, lightDim)
		drawField(d.seed, d.seedText, "", d.focus.Cur == dsSeed, a.frameNo)
		key(&d.random, dsRandom, false, false)
	}
	if d.shown(dsParts) {
		text("Symmetry", l.left, d.parts.R.Y+down, lightDim)
	}
	for i := range d.tools {
		if d.shown(dsTools + i) {
			key(&d.tools[i], dsTools+i, brushTools[i].tool == d.brush.tool, false)
		}
	}
	for i := range d.styles {
		if d.shown(dsStyles + i) {
			key(&d.styles[i], dsStyles+i, false, false)
		}
	}
	if d.shown(dsOther) {
		key(&d.other, dsOther, false, false)
	}
	if d.shown(dsAround) {
		text("Circles", l.left, d.around.R.Y+down, lightDim)
	}
	for i := range d.slider {
		if d.shown(dsSliders + i) {
			d.drawNumber(i, a.frameNo)
		}
	}
	if d.shown(dsAround) {
		drawDropdown(&d.around, d.focus.Cur == dsAround)
	}
	if d.shown(dsParts) {
		drawDropdown(&d.parts, d.focus.Cur == dsParts)
	}
	d.drawOrbits(l.orbits)
	s, bad := d.status()
	col := designGood
	switch {
	case bad:
		col = designBad
	case s == making:
		col = lightDim
	}
	for i, line := range wrapText(s, func(s string) bool { return measureText(s, 20) <= designPanelW-48 }) {
		drawText(line, int32(l.left), int32(l.status)+2+int32(i)*24, 20, col)
	}
	for i, b := range d.buttons() {
		show := *b
		if d.ask != nil {
			show.Label = d.ask.answers[i].label
		}
		if show.Label != "" {
			drawButtonW(&show, d.focus.Cur == dsSave+i)
		}
	}
	if d.shown(dsKind) {
		drawDropdown(&d.kind, d.focus.Cur == dsKind)
	}
	if d.ask != nil { // the rest waits
		top := l.panel.Y + 50
		fillRect(rl.NewRectangle(l.panel.X+1, top, l.panel.W-2, l.status-top), rl.NewColor(3, 19, 24, 170))
	}
	for _, list := range []*Dropdown{&d.around, &d.parts, &d.kind} {
		drawDropdownList(list)
	}
	if d.gallery.on {
		a.drawGallery(l, mouse, sw, sh)
	}
}

// underKey marks the button r as the one whose page this is.
func underKey(r wRect) {
	y := r.Y + r.H - 5
	softLine([]rl.Vector2{{X: r.X + 10, Y: y}, {X: r.X + r.W - 10, Y: y}}, 3, lightCol, nil)
}

// drawNumber draws slider i: its label and its number over the track.
func (d *designer) drawNumber(i, frameNo int) {
	s, w, r := &designSliders[i], &d.slider[i], d.value[i]
	on := d.focus.Cur == dsSliders+i
	drawText(s.title(d), int32(w.R.X)-sliderInset, int32(r.Y)+3, 20, uiText(!on && !w.Dragging))
	entering := d.entering && d.entryAt == i
	uiWell(r.screen(), entering)
	str, col := s.show(w.Value), uiText(false)
	if entering {
		if str = d.entry; str == "" {
			str, col = s.show(w.Value), rl.Fade(uiText(true), 0.6) // what it will stay
		}
	}
	x := int32(r.X+r.W) - 10 - measureText(str, 20)
	drawText(str, x, int32(r.Y)+3, 20, col)
	if entering && frameNo/30%2 == 0 {
		fillBox(int32(r.X+r.W)-7, int32(r.Y)+5, 2, 17, rl.White)
	}
	uiBigTrack(w.R, w.Frac(), on || w.Dragging, wHot(w.R))
}

// uiBigTrack is uiTrack for the designer's sliders, which are as wide as the
// panel and need no aim.
func uiBigTrack(r wRect, f float64, focused, hot bool) {
	x, cy, w := float64(r.X), float64(r.Y+r.H/2), float64(r.W)
	line := func(to float64) []rl.Vector2 {
		return []rl.Vector2{{X: float32(x), Y: float32(cy)}, {X: float32(x + w*to), Y: float32(cy)}}
	}
	softLine(line(1), 7, rl.Fade(lightCol, 0.20), nil)
	softLine(line(f), 16, rl.Fade(lightCol, 0.20), nil)
	softLine(line(f), 7, lightCol, nil)
	c := rl.NewVector2(float32(x+w*f), float32(cy))
	size := float32(11)
	if hot || focused {
		size = 12.5
	}
	glowDot(c, 32, rl.Fade(lightCol, 0.6))
	fillCircle(c, size, rl.White)
	if focused {
		softRing(c, size+4, 1.6, rl.White)
	}
}

// mapBody is a body on the map of the orbits: a dot at at, on a ring around mid.
type mapBody struct {
	at, mid rl.Vector2
	r, ring float32
}

// orbitMap places the sun (0) and the bodies in r, as large as they fit. It shows
// what circles what and in which order, not how far: to scale, the moons of a
// planet would be one dot with it. Only the rings around the sun go beyond r.
func (d *designer) orbitMap(r wRect) []mapBody {
	bodies, _ := d.orbitMapBelt(r)
	return bodies
}

// beltRing is an asteroid belt on that map: half of it is wide to each side of ring, and it has a
// hole where a planet and what circles it are.
type beltRing struct {
	mid        rl.Vector2
	ring, half float32
	holes      []mapBody
}

// orbitMapBelt is orbitMap, and the belt: one without a ring if there is none.
func (d *designer) orbitMapBelt(r wRect) ([]mapBody, beltRing) {
	const gap = 5
	n := d.sys.Bodies()
	dot := func(b int) float64 {
		if b == 0 {
			return 12
		}
		return 9 * math.Sqrt(d.sys.Body(b).Radius/500)
	}
	kids := func(p int) (out []int) {
		for b := 1; b <= n; b++ {
			if d.sys.Parent(b) == p {
				out = append(out, b)
			}
		}
		slices.SortStableFunc(out, func(a, b int) int { return cmp.Compare(d.sys.OrbitOf(a), d.sys.OrbitOf(b)) })
		return out
	}
	var reach func(p int) float64 // how far from p what circles it goes
	reach = func(p int) float64 {
		at := dot(p)
		for _, k := range kids(p) {
			at += gap + 2*reach(k)
		}
		return at
	}
	type circle struct{ x, y, r, ring float64 }
	at := make([]circle, n+1)
	at[0].r = dot(0)
	lo, hi := [2]float64{-dot(0), -dot(0)}, [2]float64{dot(0), dot(0)}
	stones, belt := 6.0, 0.0 // half the belt's width, and its ring once it is there
	if n > mapMany {
		stones = 4
	}
	beltAfter := func(inside []int, out float64) { // right around those
		if belt = out + gap + stones; n <= mapMany {
			return
		}
		belt = dot(0) + 2*gap + stones // among them as they are among each other, with holes where they are
		for _, o := range inside {
			belt = math.Max(belt, at[o].ring+gap+stones)
		}
	}
	var place func(p int)
	place = func(p int) {
		out := dot(p)
		if p == 0 {
			out += 16 // room for the number of a moon there
		}
		around := kids(p)
		for i, k := range around {
			own := reach(k)
			if p == 0 && belt == 0 && d.sys.Belt.Is() && d.sys.OrbitOf(k) > d.sys.Belt.Orbit {
				beltAfter(around[:i], out)
				out = belt + stones
			}
			ring := out + gap + own
			out += gap + 2*own
			turn := float64(i)*2.2 - 0.6 + float64(p)*0.9
			if p == 0 && n > mapMany { // closer together, as on the minimap
				turn = float64(i)*2.4 - 0.6
				ring = dot(0) + 2*gap + own
				if belt > 0 {
					ring = math.Max(ring, belt+stones+gap)
				}
				for j, o := range around[:i] {
					ring = math.Max(ring, at[o].ring+2*gap)
					ring = math.Max(ring, clearOf(at[o].ring, math.Cos(float64(i-j)*2.4), reach(o)+own+2*gap))
				}
			}
			c := circle{at[p].x + ring*math.Cos(turn), at[p].y + ring*math.Sin(turn), dot(k), ring}
			at[k] = c
			if p == 0 {
				lo = [2]float64{math.Min(lo[0], c.x-own), math.Min(lo[1], c.y-own)}
				hi = [2]float64{math.Max(hi[0], c.x+own), math.Max(hi[1], c.y+own)}
			}
			place(k)
		}
		if p == 0 && belt == 0 && d.sys.Belt.Is() {
			beltAfter(around, out)
			lo[0], hi[0] = math.Min(lo[0], -belt-stones), math.Max(hi[0], belt+stones) // or there might be little of it to see
		}
	}
	place(0)
	const edge = 16
	scale := math.Min(float64(r.W-2*edge)/(hi[0]-lo[0]), float64(r.H-2*edge)/(hi[1]-lo[1]))
	scale = math.Min(scale, 1.8)
	spot := func(b int) rl.Vector2 {
		return rl.NewVector2(r.X+r.W/2+float32((at[b].x-(lo[0]+hi[0])/2)*scale), r.Y+r.H/2+float32((at[b].y-(lo[1]+hi[1])/2)*scale))
	}
	out := make([]mapBody, n+1)
	for b := range out {
		out[b] = mapBody{at: spot(b), mid: spot(0), r: float32(at[b].r * scale), ring: float32(at[b].ring * scale)}
		if b > 0 {
			out[b].mid = spot(d.sys.Parent(b))
		}
	}
	around := beltRing{mid: spot(0), ring: float32(belt * scale), half: float32(stones * scale)}
	for _, k := range kids(0) {
		around.holes = append(around.holes, mapBody{at: spot(k), r: float32((reach(k) + 2) * scale)})
	}
	return out, around
}

// mapHit is the body clicked on the map, 0 for none.
func (d *designer) mapHit(r wRect, in wInput) int {
	if !in.Pressed || d.ask != nil || d.openList() != nil || !r.contains(in.MouseX, in.MouseY) {
		return 0
	}
	hit, near := 0, float32(16)
	for n, b := range d.orbitMap(r) {
		if off := rl.Vector2Distance(b.at, rl.NewVector2(in.MouseX, in.MouseY)); n > 0 && off < near {
			hit, near = n, off
		}
	}
	return hit
}

// drawOrbits draws the map: the sun in the middle and every body on its orbit
// around what it circles, the one that is shown marked.
func (d *designer) drawOrbits(r wRect) {
	if r.W == 0 {
		return
	}
	uiPanel(r.screen())
	bodies, belt := d.orbitMapBelt(r)
	rl.BeginScissorMode(scissorPx(r.X)+3, scissorPx(r.Y)+3, scissorPx(r.W)-6, scissorPx(r.H)-6)
	for n, b := range bodies[1:] {
		col := rl.Fade(lightCol, 0.35)
		if n == d.body {
			col = rl.Fade(lightCol, 0.9)
		}
		softRing(b.mid, b.ring, 1.2, col)
	}
	if belt.ring > 0 {
		drawStones(belt.mid, float64(belt.ring), float64(belt.half), d.sys.Belt.Seed, r, 0.9, belt.holes...)
	}
	rl.EndScissorMode()
	glowDot(bodies[0].at, bodies[0].r*2.6, sunGlowColor)
	fillCircle(bodies[0].at, bodies[0].r, sunCore)
	for n := 1; n < len(bodies); n++ {
		b := bodies[n]
		fillCircle(b.at, max(b.r, 3), kindDot(d.sys.Body(n)))
		if d.sys.CanStart(n) {
			softRing(b.at, max(b.r, 3)+4, 2.5, startMark)
		}
		if n == d.body+1 {
			softRing(b.at, max(b.r, 3)+7, 2, rl.White)
		}
		num := strconv.Itoa(n)
		if away, ok := d.offMoons(bodies, n); ok { // beside it, but not on what circles it
			gap := max(b.r, 3) + 10
			if d.sys.CanStart(n) {
				gap += 4
			}
			at := rl.Vector2Add(b.at, rl.Vector2Scale(away, gap))
			drawText(num, int32(at.X)-measureText(num, 16)/2, int32(at.Y)-8, 16, uiText(n != d.body+1))
			continue
		}
		off := int32(7)
		if d.sys.CanStart(n) {
			off = 11
		}
		x := int32(b.at.X+max(b.r, 3)) + off
		if d.sys.Parent(n) > 0 && b.at.X < b.mid.X { // not over its planet
			x = int32(b.at.X-max(b.r, 3)) - off - measureText(num, 16)
		}
		drawText(num, x, int32(b.at.Y)-8, 16, uiText(n != d.body+1))
	}
}

// offMoons is the direction from body n on the map that is farthest from what circles it,
// if anything does.
func (d *designer) offMoons(bodies []mapBody, n int) (away rl.Vector2, ok bool) {
	var sum rl.Vector2
	for m := 1; m < len(bodies); m++ {
		if m != n && d.sys.Parent(m) == n {
			sum, ok = rl.Vector2Add(sum, rl.Vector2Normalize(rl.Vector2Subtract(bodies[n].at, bodies[m].at))), true
		}
	}
	if rl.Vector2Length(sum) < 0.1 {
		return rl.NewVector2(0, -1), ok
	}
	return rl.Vector2Normalize(sum), ok
}

// wrapText breaks s into lines that fit, between words.
func wrapText(s string, fits func(string) bool) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + w)
		if line != "" && !fits(next) {
			out, next = append(out, line), w
		}
		line = next
	}
	return append(out, line)
}

// designCamera turns the planet with a drag beside the panel, freely over the
// poles too, and goes closer with the wheel.
func (a *App) designCamera(l designLayout, in wInput) {
	d, m := &a.menu.design, cursor()
	if d.openList() != nil || d.ask != nil {
		return
	}
	free := !l.panel.contains(m.X, m.Y) && !l.orbits.contains(m.X, m.Y)
	pressed := false
	for _, b := range []rl.MouseButton{rl.MouseButtonLeft, rl.MouseButtonRight, rl.MouseButtonMiddle} {
		if rl.IsMouseButtonPressed(b) {
			d.turning, pressed = free && !(b == rl.MouseButtonLeft && d.tab == tabPlace), true // that one places
		}
	}
	down := rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight) || rl.IsMouseButtonDown(rl.MouseButtonMiddle)
	if !down {
		d.turning = false
	}
	if v := rl.GetMouseDelta(); d.turning && !pressed && (v.X != 0 || v.Y != 0) {
		rate := 0.006 * mathx.Clamp(a.cam.Dist/a.bodyRadius(a.focus)-0.9, 0.1, 1.5) / 1.5
		a.cam.Orbit(float64(v.X)*rate, float64(v.Y)*rate)
		d.still = true
	}
	if shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift); free && in.Wheel != 0 && shift && d.tab == tabPlace {
		d.brush.size = d.brush.tool.Sizes().Clamp(d.brush.size * math.Pow(1.1, float64(in.Wheel)))
	} else if free && in.Wheel != 0 {
		d.zoom = mathx.Clamp(d.zoom*math.Pow(0.88, float64(in.Wheel)), 0.3, 1.8)
	}
}

// drawDesignMetal marks the metal spots on the near side: from this far their
// pads are a pixel or two.
func (a *App) drawDesignMetal(panel wRect) {
	cam := a.camera3D()
	for _, pm := range a.planets {
		center := a.bodyPos(pm.body, 1)
		eye := mvec(cam.Position).Sub(center)
		edge := pm.terrain.Radius / eye.Len() // cosine of the horizon
		for _, c := range pm.terrain.MetalSpots {
			d := pm.terrain.Cells[c]
			if d.Dot(eye.Norm()) < edge+0.02 {
				continue
			}
			p := rl.Vector2Scale(rl.GetWorldToScreen(vec(d.Scale(pm.surface[c]).Add(center)), cam), float32(1/zoom))
			if panel.contains(p.X, p.Y) {
				continue
			}
			fillPoly(p, 4, 6, 0, rl.NewColor(10, 12, 20, 230))
			fillPoly(p, 4, 4, 0, designSpot)
		}
	}
}

// besidePanel moves the camera sideways so that what it looks at stands in the
// middle of the screen right of x = right.
func besidePanel(c rl.Camera3D, right, sw, sh float32) rl.Camera3D {
	if sw <= right || sh <= 0 {
		return c
	}
	at, eye := mvec(c.Target), mvec(c.Position)
	view := at.Sub(eye)
	// The middle of the free part, as a fraction of half the screen's width.
	f := float64((right+sw)/sw - 1)
	half := math.Tan(float64(c.Fovy)*math.Pi/360) * float64(sw/sh) * view.Len()
	side := view.Cross(mvec(c.Up)).Norm().Scale(-f * half)
	c.Target, c.Position = vec(at.Add(side)), vec(eye.Add(side))
	return c
}
