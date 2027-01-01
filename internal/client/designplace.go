package client

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The designer's Place page (PD-5): tools that put hills, platforms, trees,
// metal and starts on the planet beside the panel, with the mouse on the planet
// itself. What is placed is a planetspec.Stamp on the end of Spec.Stamps, so
// undo, saving and the other players' copies need nothing of their own.

// toolErase takes placed things away again, and toolSelect picks one to change it
// (designselect.go). They are no planetspec.Tools.
const (
	toolErase  planetspec.Tool = 200
	toolSelect planetspec.Tool = 201
)

// brushTool is one of the buttons.
type brushTool struct {
	tool  planetspec.Tool
	label string
	level string  // what its second slider is called; "" = it has none
	least float64 // what that starts at: -1 for one that goes both ways
	tip   string  // for the line under the page
}

const numBrushes = 13

var brushTools = [numBrushes]brushTool{
	{toolSelect, "Select", "", 0, "Click something you placed, then drag it or change it"},
	{planetspec.Hill, "Hill", "Height", -1, "Armies can cross it"},
	{planetspec.Plateau, "Plateau", "Height", -1, "A flat top with cliffs"},
	{planetspec.Crater, "Crater", "Depth", 0, ""},
	{planetspec.Flatten, "Flatten", "Strength", 0, "Levels to the height in the middle"},
	{planetspec.Platform, "Platform", "Height", 0, "A floor to build on. Drag to turn it"},
	{planetspec.Trees, "Trees", "How many", 0, ""},
	{planetspec.Rocks, "Rocks", "How many", 0, ""},
	{planetspec.Clear, "Clear", "", 0, "Removes trees and rocks"},
	{planetspec.Deposit, "Metal", "", 0, ""},
	{planetspec.NoMetal, "No metal", "", 0, "Removes metal spots"},
	{planetspec.Landing, "Start", "", 0, ""},
	{toolErase, "Erase", "", 0, "Removes what you placed"},
}

// The buttons under the sliders.
const (
	styleShape = iota // a platform's shape, or the kind of trees
	styleRamps
	styleCopies
	numStyles
)

var treeTitles = [...]string{"Any tree", "Broadleaf", "Pine", "Jungle", "Palm", "Cactus", "Dead tree"}

// brush is the tool in hand.
type brush struct {
	tool   planetspec.Tool
	size   float64
	power  [numBrushes]float64 // per tool, as its slider has it
	round  bool
	ramps  uint8 // planetspec's bits
	tree   uint8
	copies int  // evenly around the planet's axis: 1, 2 or 4
	single bool // on a planet of equal parts: in one of them only, instead of in all

	down bool // the button is held
	over bool // the cursor is on the planet, at at
	at   mathx.Vec3
	from screenPt // where it went down, for turning
	turn float64
	last mathx.Vec3 // where the last one of a stroke went

	selecting // designselect.go
}

func newBrush() brush {
	b := brush{tool: planetspec.Hill, size: 60, ramps: planetspec.Ramps2, copies: 1}
	for i, t := range brushTools {
		if t.level != "" {
			b.power[i] = 0.5
		}
	}
	return b
}

// toolIndex is where tool is in brushTools.
func toolIndex(tool planetspec.Tool) int {
	for i, t := range brushTools {
		if t.tool == tool {
			return i
		}
	}
	return 0
}

func (b *brush) index() int { return toolIndex(b.tool) }

// has reports whether the tool, or what is picked, uses that slider.
func (d *designer) has(slider int) bool {
	t := d.held()
	if slider == slBrushLevel {
		return d.levelTitle() != ""
	}
	return t != planetspec.Deposit && t != planetspec.Landing && t != toolErase && t != toolSelect
}

func (d *designer) levelTitle() string { return brushTools[toolIndex(d.held())].level }
func (b *brush) level() float64        { return b.power[b.index()] }

// sliderRange is what the second slider can be for a tool.
func sliderRange(tool planetspec.Tool) planetspec.Range {
	return planetspec.Range{Min: brushTools[toolIndex(tool)].least, Max: 1}
}

// fromNone reports whether a tool's second slider runs from none to all of what its stamp has
// as -1 to 1.
func fromNone(tool planetspec.Tool) bool {
	return tool == planetspec.Platform || tool == planetspec.Trees || tool == planetspec.Rocks
}

// styleTitle is what stands on button i, "" if the tool, or what is picked, has no use for it.
func (d *designer) styleTitle(i int) string {
	b := &d.brush
	style := b.stamp(b.at).Style
	if s, ok := d.pickedStamp(); ok {
		style = s.Style
	}
	switch t := d.held(); {
	case i == styleCopies && b.tool != toolErase && b.tool != toolSelect:
		if d.spec().Parts > 0 {
			if b.single {
				return "One part"
			}
			return "All parts"
		}
		return [...]string{1: "One place", 2: "2 places", 4: "4 places"}[b.copies]
	case i == styleShape && t == planetspec.Platform:
		if style&planetspec.PlateRound != 0 {
			return "Round"
		}
		return "Square"
	case i == styleRamps && t == planetspec.Platform:
		return [...]string{0: "No ramps", 1: "1 ramp", 2: "2 ramps", 4: "4 ramps"}[planetspec.Ramps(style)]
	case i == styleShape && t == planetspec.Trees:
		return treeTitles[style]
	}
	return ""
}

// nextStyle is a click on button i.
func (d *designer) nextStyle(i int) {
	b := &d.brush
	if s, ok := d.pickedStamp(); ok {
		switch {
		case s.Tool == planetspec.Trees:
			s.Style = (s.Style + 1) % uint8(len(treeTitles))
		case i == styleRamps:
			s.Style = s.Style&planetspec.PlateRound | (s.Style&^planetspec.PlateRound+2)%(planetspec.Ramps4+2)
		default:
			s.Style ^= planetspec.PlateRound
		}
		d.change(s)
		return
	}
	switch {
	case i == styleCopies && d.spec().Parts > 0:
		b.single = !b.single
	case i == styleCopies:
		if b.copies *= 2; b.copies > 4 {
			b.copies = 1
		}
	case i == styleRamps:
		b.ramps = (b.ramps + 2) % (planetspec.Ramps4 + 2)
	case b.tool == planetspec.Platform:
		b.round = !b.round
	default:
		b.tree = (b.tree + 1) % uint8(len(treeTitles))
	}
}

// stamp is what the tool would place at at.
func (b *brush) stamp(at mathx.Vec3) planetspec.Stamp {
	s := planetspec.Stamp{Tool: b.tool, At: at, Size: b.tool.Sizes().Clamp(b.size), Level: b.level(), Turn: b.turn}
	if fromNone(b.tool) {
		s.Level = 2*b.level() - 1
	}
	switch b.tool {
	case planetspec.Platform:
		if s.Style = b.ramps; b.round {
			s.Style |= planetspec.PlateRound
		}
	case planetspec.Trees:
		s.Style = b.tree
	default:
		s.Turn = 0
	}
	return s
}

// put places what is in hand at at, with its copies.
func (d *designer) put(at mathx.Vec3) {
	if d.lay(d.brush.stamp(at)) {
		d.brush.last = at
	}
}

// lay places s and its copies, and reports whether there was room.
func (d *designer) lay(s planetspec.Stamp) bool {
	b, all := d.spec(), d.copies(s)
	if b.Stamps.Len()+len(all) > planetspec.MaxStamps || d.sys.Placed()+len(all) > planetspec.MaxAllStamps {
		d.note, d.bad = "Full. Erase something first", true
		return false
	}
	for _, s := range all {
		b.Stamps = b.Stamps.With(s)
	}
	d.changed()
	return true
}

// spread puts what was placed before the planet had equal parts into each of them, where
// there is room for that.
func (d *designer) spread() {
	b := d.spec()
	if b.Parts == 0 {
		return
	}
	all := b.Stamps.All()
	out := slices.Clone(all)
	for _, s := range all {
		for _, t := range planetspec.Turns(b.Parts)[1:] {
			c := s.In(t)
			if !slices.ContainsFunc(out, func(o planetspec.Stamp) bool {
				return o.Tool == c.Tool && o.Style == c.Style && o.Size == c.Size && o.Level == c.Level && o.At.Dist(c.At) < 0.002
			}) {
				out = append(out, c)
			}
		}
	}
	if len(out) > planetspec.MaxStamps || d.sys.Placed()+len(out)-len(all) > planetspec.MaxAllStamps {
		d.note, d.bad = "Too much placed to have it in every part", true
		return
	}
	for _, s := range out[len(all):] {
		b.Stamps = b.Stamps.With(s)
	}
}

// copies is s with those that go with it: one in each of the planet's equal parts, or around
// its axis.
func (d *designer) copies(s planetspec.Stamp) (out []planetspec.Stamp) {
	if n := d.spec().Parts; n > 0 && !d.brush.single {
		for _, t := range planetspec.Turns(n) {
			out = append(out, s.In(t))
		}
		return out
	}
	n := d.brush.copies
	if d.spec().Parts > 0 {
		n = 1
	}
	for _, p := range planetspec.Around(s.At, n) {
		s.At = p
		out = append(out, s)
	}
	return out
}

// nearest is the placed thing that Erase would take at at, or -1: the one whose
// middle is closest, the newer one of two.
func (d *designer) nearest(at mathx.Vec3) int {
	b, best, most := d.spec(), -1, math.Inf(1)
	for i := range b.Stamps.Len() {
		s := b.Stamps.At(i)
		if far := s.At.Dist(at) * b.Radius; far <= math.Max(s.Size, 25) && far <= most {
			best, most = i, far
		}
	}
	return best
}

// strokeStep is how far a brush goes between two marks, against its size.
const strokeStep = 0.7

// paints reports whether dragging goes on placing.
func (b *brush) paints() bool {
	switch b.tool {
	case planetspec.Platform, planetspec.Deposit, planetspec.Landing, toolErase, toolSelect:
		return false
	}
	return true
}

// place is a frame of the mouse on the planet: over says whether it is there, at
// where. pressed and held are the left button.
func (d *designer) place(over bool, at mathx.Vec3, mouse screenPt, pressed, held bool) {
	b := &d.brush
	b.over = over
	if b.tool == toolSelect {
		b.at = at
		d.selectAt(over, at, pressed, held)
		return
	}
	turning := b.down && b.tool == planetspec.Platform
	if over && !turning {
		b.at = at
	}
	switch {
	case pressed && over:
		b.down, b.from, b.last = true, mouse, mathx.Vec3{}
		if b.tool == toolErase {
			if i := d.nearest(at); i >= 0 {
				d.erase(i)
			}
		} else if b.tool != planetspec.Platform {
			d.put(at)
		}
	case held && b.down:
		if turning && over && at.Dist(b.at)*d.spec().Radius > 0.25*b.stamp(b.at).Size {
			b.turn = planetspec.TurnTo(b.at, at)
		}
		if b.paints() && over && at.Dist(b.last)*d.spec().Radius > strokeStep*b.stamp(at).Size {
			d.put(at)
		}
	case b.down: // let go
		if b.down = false; turning {
			d.put(b.at)
		}
	}
}

// placeAbout is the line under the page while nothing is wrong.
func (d *designer) placeAbout() string {
	b := d.spec()
	if d.brush.tool == planetspec.Landing {
		n := 0
		for _, s := range b.Stamps.All() {
			if s.Tool == planetspec.Landing {
				n++
			}
		}
		if n1 := d.body + 1; n1 > 1 && !d.sys.CanStart(n1) {
			return "Nobody starts on this planet"
		} else if n1 > 1 {
			return fmt.Sprintf("%d placed: the most players that can start here", n)
		}
		return fmt.Sprintf("%d placed, for matches of up to %d players", n, n)
	}
	if _, ok := d.pickedStamp(); ok {
		return "Drag moves it. Q E turn, A D size, W S height, Delete"
	}
	return brushTools[d.brush.index()].tip
}

// ---------------------------------------------------------------- on the screen

// designPlace runs the Place page's mouse on the planet and draws the marks.
func (a *App) designPlace(l designLayout, in wInput) {
	d := &a.menu.design
	if d.tab == tabMetal && d.backdrop && len(a.planets) > 0 && a.planets[0].body == a.focus {
		a.drawStarts(l.panel)
	}
	if d.tab != tabPlace || len(a.planets) == 0 || a.planets[0].body != a.focus || !d.backdrop {
		d.brush.over, d.brush.down = false, false
		return
	}
	pm := a.planets[0]
	m := screenPt{float64(in.MouseX), float64(in.MouseY)}
	free := !l.panel.contains(in.MouseX, in.MouseY) && !l.orbits.contains(in.MouseX, in.MouseY) && in.MouseX >= 0 && d.openList() == nil && d.ask == nil
	var at mathx.Vec3
	over := false
	if free || d.brush.down {
		ray := rl.GetScreenToWorldRay(rl.NewVector2(in.MouseX*float32(zoom), in.MouseY*float32(zoom)), a.camera3D())
		var p mathx.Vec3
		if p, _, over = pm.pick(mvec(ray.Position), mvec(ray.Direction), a.bodyPos(pm.body, 1)); over {
			at = p.Norm()
		}
	}
	d.place(over, at, m, in.Pressed && free, in.Down)
	d.remember()

	mark := a.marker(l.panel)
	// What is on its way: the planet with it isn't ready yet.
	b, shown := d.spec(), d.preview.shownStamps(d.body)
	near := -1
	if (d.brush.tool == toolErase || d.brush.tool == toolSelect && !d.brush.down) && d.brush.over {
		near = d.nearest(d.brush.at)
	}
	for i := range b.Stamps.Len() {
		s := b.Stamps.At(i)
		there := i < shown.Len() && shown.At(i) == s
		if there && s.Tool == planetspec.Platform { // on its floor, not half over the edge
			s.Size -= math.Min(8, s.Size/5)
		}
		switch {
		case slices.Contains(d.brush.picked, i):
			mark.outline(pm, s, designSpot)
		case i == near && d.brush.tool == toolSelect:
			mark.outline(pm, s, rl.White)
		case i == near:
			mark.outline(pm, s, designBad)
		case !there:
			mark.outline(pm, s, rl.Fade(lightCol, 0.5))
		case s.Tool == planetspec.Landing:
			mark.outline(pm, s, designGood)
		case d.brush.tool == toolErase || d.brush.tool == toolSelect:
			mark.dot(pm, s.At, rl.Fade(lightCol, 0.8))
		}
	}
	if d.brush.over && d.brush.tool != toolErase && d.brush.tool != toolSelect && (!d.brush.down || d.brush.tool == planetspec.Platform) {
		for i, s := range d.copies(d.brush.stamp(d.brush.at)) {
			col := rl.White
			if i > 0 {
				col = rl.Fade(rl.White, 0.45)
			}
			mark.outline(pm, s, col)
		}
	}
}

// marker draws lines on the planet that is shown, on the side that can be seen.
type marker struct {
	cam    rl.Camera3D
	center mathx.Vec3
	skip   wRect
}

func (a *App) marker(panel wRect) marker {
	return marker{cam: a.camera3D(), center: a.bodyPos(a.focus, 1), skip: panel}
}

// screen is where the ground along d is, if it can be seen.
func (m *marker) screen(pm *planetMesh, d mathx.Vec3) (rl.Vector2, bool) {
	p, _, _ := pm.tiles.at(d, -1)
	eye := mvec(m.cam.Position).Sub(m.center)
	if d.Dot(eye.Norm()) < pm.terrain.Radius/eye.Len()-0.03 {
		return rl.Vector2{}, false
	}
	s := rl.Vector2Scale(rl.GetWorldToScreen(vec(p.Add(d.Scale(0.6)).Add(m.center)), m.cam), float32(1/zoom))
	return s, !m.skip.contains(s.X, s.Y)
}

func (m *marker) dot(pm *planetMesh, d mathx.Vec3, col rl.Color) {
	if p, ok := m.screen(pm, d); ok {
		fillCircle(p, 4, col)
	}
}

// path draws a line through the points of a stamp's own plane.
func (m *marker) path(pm *planetMesh, at func(x, z float64) mathx.Vec3, pts [][2]float64, col rl.Color) {
	var run []rl.Vector2
	flush := func() {
		if len(run) > 1 {
			softLine(run, 2, col, nil)
		}
		run = run[:0]
	}
	for i, p := range pts {
		steps := 1
		if i > 0 {
			steps = max(1, int(math.Hypot(p[0]-pts[i-1][0], p[1]-pts[i-1][1])/9))
		}
		for k := 1; k <= steps; k++ {
			x, z := p[0], p[1]
			if i > 0 {
				f := float64(k) / float64(steps)
				x, z = pts[i-1][0]+(x-pts[i-1][0])*f, pts[i-1][1]+(z-pts[i-1][1])*f
			}
			if s, ok := m.screen(pm, at(x, z)); ok {
				run = append(run, s)
			} else {
				flush()
			}
		}
	}
	flush()
}

// outline draws how far s reaches.
func (m *marker) outline(pm *planetMesh, s planetspec.Stamp, col rl.Color) {
	r := pm.terrain.Radius
	north := mathx.V3(0, 1, 0).ProjectOnPlane(s.At)
	if north.Len() < 1e-6 {
		north = s.At.AnyPerp()
	}
	north = north.Norm()
	east := north.Cross(s.At)
	sn, cs := math.Sincos(s.Turn)
	ez, ex := north.Scale(cs).Add(east.Scale(sn)), east.Scale(cs).Sub(north.Scale(sn))
	at := func(x, z float64) mathx.Vec3 {
		far := math.Hypot(x, z)
		if far < 1e-9 {
			return s.At
		}
		b, c := math.Sincos(far / r)
		return s.At.Scale(c).Add(ex.Scale(x / far * b)).Add(ez.Scale(z / far * b)).Norm()
	}
	ring := func(size float64) [][2]float64 {
		var out [][2]float64
		for k := range 49 {
			b, c := math.Sincos(float64(k) / 48 * 2 * math.Pi)
			out = append(out, [2]float64{size * b, size * c})
		}
		return out
	}
	switch size := math.Min(s.Size, r*0.9); s.Tool {
	case planetspec.Platform:
		size = math.Min(size, r*0.5)
		if s.Style&planetspec.PlateRound != 0 {
			m.path(pm, at, ring(size), col)
		} else {
			m.path(pm, at, [][2]float64{{-size, -size}, {size, -size}, {size, size}, {-size, size}, {-size, -size}}, col)
		}
		n := planetspec.Ramps(s.Style)
		for k := range n { // arrows where the ramps go down
			b, c := math.Sincos(float64(k) * 2 * math.Pi / float64(n))
			if n == 1 {
				b, c = 0, 1
			}
			out := func(x, z float64) [2]float64 { return [2]float64{x*c + z*b, z*c - x*b} }
			m.path(pm, at, [][2]float64{out(-size*0.3, size+8), out(0, size+24), out(size*0.3, size+8)}, col)
		}
	case planetspec.Deposit:
		m.path(pm, at, ring(7), designSpot)
	case planetspec.Landing:
		m.path(pm, at, ring(14), col)
		m.path(pm, at, ring(50), rl.Fade(col, 0.5))
	default:
		m.path(pm, at, ring(size), col)
	}
}
