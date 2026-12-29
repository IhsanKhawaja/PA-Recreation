package client

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// Layout and drawing of the planet designer (designer.go).

const (
	designPanelX     = 40
	designPanelW     = 500
	designPanelRight = designPanelX + designPanelW
	designRowH       = 42
	designRowStep    = designRowH + 9
	designMap        = 170 // the map of the orbits, each way
	designCtlX       = 170 // controls, from the panel's inner left edge
)

var (
	designGood = rl.NewColor(150, 220, 160, 255)
	designBad  = rl.NewColor(255, 190, 110, 255)
	designSpot = rl.NewColor(255, 220, 120, 255)
)

// designRows are the rows over the sliders: saved, name, bodies, seed.
const designRows = 4

// designLayout is where the parts of the designer go.
type designLayout struct {
	panel  wRect
	left   float32
	rowY   [designRows + len(designSliders)]float32
	status float32
	orbits wRect // the map, at the bottom right of the screen
}

// layout places the widgets for a screen sh high.
func (d *designer) layout(sw, sh int32) designLayout {
	const inner = designPanelW - 48
	h := float32(58 + (designRows+len(designSliders))*designRowStep + 84 + setupRowH + 20)
	l := designLayout{panel: wRect{designPanelX, float32(math.Floor(float64(float32(sh)-h) / 2)), designPanelW, h}}
	l.left = l.panel.X + 24
	l.orbits = wRect{float32(sw) - 40 - designMap, float32(sh) - 40 - designMap, designMap, designMap}
	for i := range l.rowY {
		l.rowY[i] = l.panel.Y + 58 + float32(i*designRowStep)
	}
	x, w := l.left+designCtlX, float32(inner-designCtlX)
	d.saved.R = wRect{x, l.rowY[0], w - 110, designRowH}
	d.delete.R = wRect{x + w - 100, l.rowY[0], 100, designRowH}
	d.name = wRect{x, l.rowY[1], w, designRowH}
	bw := float32(inner-3*8) / 4
	for i := range d.bodies {
		d.bodies[i].R = wRect{l.left + float32(i)*(bw+8), l.rowY[2], bw, designRowH}
	}
	d.remove.R = wRect{l.left + inner - 160, l.panel.Y + 12, 160, 36}
	d.seed = wRect{x, l.rowY[3], w - 110, designRowH}
	d.random.R = wRect{x + w - 100, l.rowY[3], 100, designRowH}
	for i := range d.slider {
		d.slider[i].R = wRect{x, l.rowY[designRows+i], w - 74, designRowH}
	}
	l.status = l.rowY[len(l.rowY)-1] + designRowStep
	by := l.status + 84
	bw = float32(inner-20) / 3
	for i, b := range d.buttons() {
		b.R = wRect{l.left + float32(i)*(bw+10), by, bw, setupRowH}
	}
	return l
}

// moonOrbitMinutes is how long a moon on the closest orbit takes for a turn
// around the planet. The time grows with the distance (sim.moonYear).
const moonOrbitMinutes = 4.5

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
	if d.body > 0 {
		s := d.sys.Moon[d.body-1].Orbit / planetspec.OrbitRange.Min * moonOrbitMinutes
		return fmt.Sprintf("Moon %d goes around the planet in %.0f minutes.", d.body, s), false
	}
	return "Everyone has land and metal here.", false
}

// drawDesigner updates the designer from this frame's input and draws it.
func (a *App) drawDesigner(sw, sh int32) {
	d := &a.menu.design
	l := d.layout(sw, sh)
	in := readWInput()
	if act := d.update(in); act != maNone {
		a.menu.action = act
	}
	a.dragPlanet(l.panel)
	if d.backdrop {
		a.drawDesignMetal(l.panel)
	}

	rl.DrawRectangleRec(l.panel.rl(), rl.NewColor(8, 11, 22, 215))
	rl.DrawRectangleLinesEx(l.panel.rl(), 1, rl.NewColor(120, 150, 220, 90))
	text := func(s string, x, y float32, col rl.Color) { rl.DrawText(s, int32(x), int32(y), wFontPx, col) }
	rl.DrawText("Solar system", int32(l.left), int32(l.panel.Y)+18, 26, rl.RayWhite)
	const down = (designRowH - 22) / 2
	for i, s := range []string{"System", "Name", "", "Seed"} {
		text(s, l.left, l.rowY[i]+down, rl.LightGray)
	}
	for i := range designSliders {
		if d.shown(dsSliders + i) {
			text(designSliders[i].label, l.left, l.rowY[designRows+i]+down, rl.LightGray)
		}
	}
	if d.body == 0 { // where a moon has two more sliders
		for i, s := range []string{"Everybody starts on the planet. Moons", "have metal too, for whoever gets there."} {
			rl.DrawText(s, int32(l.left), int32(l.rowY[designRows+4])+14+int32(i)*26, 20, rl.Gray)
		}
	}
	field := func(r wRect, s string, focused bool) {
		rl.DrawRectangleRec(r.rl(), rl.NewColor(10, 14, 26, 230))
		rl.DrawRectangleLinesEx(r.rl(), 1, wBorderFor(focused))
		for focused && float32(rl.MeasureText(s, wFontPx)) > r.W-30 { // the end is where the typing is
			s = string([]rune(s)[1:])
		}
		s = fitText(s, wFontPx, int32(r.W)-20)
		text(s, r.X+10, r.Y+down, rl.RayWhite)
		if focused {
			rl.DrawRectangle(int32(r.X)+13+rl.MeasureText(s, wFontPx), int32(r.Y)+down-1, 2, wFontPx+2, wFocusC)
		}
	}
	field(d.name, d.sys.Home.Name, d.focus.Cur == dsName)
	field(d.seed, d.seedText, d.focus.Cur == dsSeed)
	drawButtonW(&d.random, d.focus.Cur == dsRandom)
	for i := range d.bodies {
		if !d.shown(dsBodies + i) {
			continue
		}
		drawButtonW(&d.bodies[i], d.focus.Cur == dsBodies+i)
		if i == d.body {
			r := d.bodies[i].R
			rl.DrawRectangleRec(wRect{r.X, r.Y + r.H - 4, r.W, 4}.rl(), wAccent)
		}
	}
	if d.shown(dsRemove) {
		drawButtonW(&d.remove, d.focus.Cur == dsRemove)
	}
	for i := range d.slider {
		if d.shown(dsSliders + i) {
			drawSlider(&d.slider[i], d.focus.Cur == dsSliders+i, designSliders[i].show(d.slider[i].Value))
		}
	}
	d.drawOrbits(l.orbits)
	s, bad := d.status()
	col := designGood
	switch {
	case bad:
		col = designBad
	case s == making:
		col = rl.LightGray
	}
	for i, line := range wrapText(s, func(s string) bool { return rl.MeasureText(s, 20) <= designPanelW-48 }) {
		rl.DrawText(line, int32(l.left), int32(l.status)+6+int32(i)*24, 20, col)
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
	drawButtonW(&d.delete, d.focus.Cur == dsDelete)
	drawDropdown(&d.saved, d.focus.Cur == dsSaved)
	if d.ask != nil { // the rest waits
		top := l.panel.Y + 50
		rl.DrawRectangleRec(rl.NewRectangle(l.panel.X+1, top, l.panel.W-2, l.status-top), rl.NewColor(8, 11, 22, 150))
	}
	drawDropdownList(&d.saved)
}

// drawOrbits draws the system from above: the planet in the middle and the
// moons on their orbits, to scale, the one being designed marked.
func (d *designer) drawOrbits(r wRect) {
	if d.sys.Moons == 0 {
		return
	}
	rl.DrawRectangleRec(r.rl(), rl.NewColor(8, 11, 22, 170))
	rl.DrawRectangleLinesEx(r.rl(), 1, rl.NewColor(120, 150, 220, 90))
	far := 0.0
	for _, m := range d.sys.All() {
		far = math.Max(far, m.Orbit+m.Radius)
	}
	scale := float64(r.W/2-10) / far
	c := rl.NewVector2(r.X+r.W/2, r.Y+r.H/2)
	dot := func(p rl.Vector2, radius float64, col rl.Color, on bool) {
		px := float32(math.Max(radius*scale, 2.5))
		rl.DrawCircleV(p, px, col)
		if on {
			rl.DrawRing(p, px+3, px+5, 0, 360, 32, wFocusC)
		}
	}
	for i, m := range d.sys.All() {
		o := float32(m.Orbit * scale)
		rl.DrawRing(c, o-0.6, o+0.6, 0, 360, 96, rl.NewColor(120, 150, 220, 110))
		at := float64(i)*2.2 - 0.6
		p := rl.NewVector2(c.X+o*float32(math.Cos(at)), c.Y+o*float32(math.Sin(at)))
		dot(p, m.Radius, rl.NewColor(170, 170, 178, 255), d.body == i+1)
	}
	dot(c, d.sys.Home.Radius, rl.NewColor(90, 160, 210, 255), d.body == 0)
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

// dragPlanet turns the planet with the left button beside the panel.
func (a *App) dragPlanet(panel wRect) {
	m := rl.GetMousePosition()
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonPressed(rl.MouseButtonLeft) || panel.contains(m.X, m.Y) || a.menu.design.saved.Open {
		return
	}
	for i := range a.menu.design.slider {
		if a.menu.design.slider[i].Dragging {
			return
		}
	}
	v := rl.GetMouseDelta()
	a.cam.Orbit(-float64(v.X)*0.006, 0)
	c := a.cam
	if c.Orbit(0, float64(v.Y)*0.006); c.Up.Y > 0.25 { // never over the poles
		a.cam = c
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
			p := rl.GetWorldToScreen(vec(d.Scale(pm.surface[c]).Add(center)), cam)
			if panel.contains(p.X, p.Y) {
				continue
			}
			rl.DrawPoly(p, 4, 6, 0, rl.NewColor(10, 12, 20, 230))
			rl.DrawPoly(p, 4, 4, 0, designSpot)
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
