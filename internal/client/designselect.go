package client

import (
	"math"
	"slices"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Place page's Select: something that was placed is picked with a click, and can then be
// dragged elsewhere, turned, made larger or higher, changed in style, copied or deleted, with
// the buttons or with the keys that Titans' terrain editor has for it: Q and E turn, A and D
// size, W and S height, Delete. Its copies in the other parts of the planet, or around the
// axis, go along with it.

// selecting is the state of it.
type selecting struct {
	picked []int             // places in Stamps, the one that was clicked first
	turns  []planetspec.Turn // what takes that one to each of them
	off    mathx.Vec3        // from the mouse to its middle
	busy   bool              // a key is held: all of it is one change
	clip   planetspec.Stamp  // what was copied, if it has a Tool
}

// quarters are the turns around the planet's axis that "2 places" and "4 places" use.
var quarters = []planetspec.Turn{
	{mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)},
	{mathx.V3(0, 0, -1), mathx.V3(0, 1, 0), mathx.V3(1, 0, 0)},
	{mathx.V3(-1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, -1)},
	{mathx.V3(0, 0, 1), mathx.V3(0, 1, 0), mathx.V3(-1, 0, 0)},
}

// pick picks stamp i and its copies.
func (d *designer) pick(i int) {
	b, all := d.spec(), quarters
	if b.Parts > 0 {
		all = planetspec.Turns(b.Parts)
	}
	s := b.Stamps.At(i)
	d.brush.picked, d.brush.turns = []int{i}, []planetspec.Turn{all[0]}
	stamps := b.Stamps.All()
	for _, t := range all[1:] {
		at := t.Of(s.At)
		for j, o := range stamps {
			if o.Tool == s.Tool && o.Style == s.Style && o.Size == s.Size && o.Level == s.Level && o.At.Dist(at) < 0.002 && !slices.Contains(d.brush.picked, j) {
				d.brush.picked, d.brush.turns = append(d.brush.picked, j), append(d.brush.turns, t)
				break
			}
		}
	}
}

// unpick lets go of what is picked.
func (d *designer) unpick() { d.brush.picked, d.brush.turns, d.brush.busy = nil, nil, false }

// pickedStamp is what is picked.
func (d *designer) pickedStamp() (planetspec.Stamp, bool) {
	p := d.brush.picked
	if d.brush.tool != toolSelect || len(p) == 0 || slices.Max(p) >= d.spec().Stamps.Len() {
		return planetspec.Stamp{}, false
	}
	return d.spec().Stamps.At(p[0]), true
}

// held is the tool that the sliders and buttons are for: that of what is picked, or the one in hand.
func (d *designer) held() planetspec.Tool {
	if s, ok := d.pickedStamp(); ok {
		return s.Tool
	}
	return d.brush.tool
}

// change puts s in place of what is picked, and its copies in place of the copies.
func (d *designer) change(s planetspec.Stamp) {
	b := d.spec()
	for k, i := range d.brush.picked {
		b.Stamps = b.Stamps.Set(i, s.In(d.brush.turns[k]))
	}
	d.changed()
}

// erase takes stamp i away, with those in the other parts of the planet if it has any.
func (d *designer) erase(i int) {
	b := d.spec()
	gone := []int{i}
	if b.Parts > 0 && !d.brush.single || d.brush.tool == toolSelect {
		d.pick(i)
		gone = slices.Clone(d.brush.picked)
	}
	d.unpick()
	slices.Sort(gone)
	for _, i := range slices.Backward(gone) {
		b.Stamps = b.Stamps.Without(i)
	}
	d.changed()
}

// selectAt is a frame of the mouse with Select in hand.
func (d *designer) selectAt(over bool, at mathx.Vec3, pressed, held bool) {
	b := &d.brush
	switch {
	case pressed && over:
		i := d.nearest(at)
		if i < 0 {
			d.unpick()
			return
		}
		if len(b.picked) == 0 || b.picked[0] != i {
			d.pick(i)
		}
		s := d.spec().Stamps.At(i)
		b.down, b.last, b.off = true, at, s.At.Sub(at)
	case held && b.down:
		if s, ok := d.pickedStamp(); ok && over && at.Dist(b.last)*d.spec().Radius > 2 {
			b.last, s.At = at, at.Add(b.off).Norm()
			d.change(s)
		}
	case b.down:
		b.down = false
	}
}

// brushSize and brushLevel are what the two sliders show, and the others what they do.
func (d *designer) brushSize() float64 {
	if s, ok := d.pickedStamp(); ok {
		return s.Size
	}
	return d.brush.tool.Sizes().Clamp(d.brush.size)
}

func (d *designer) brushLevel() float64 {
	s, ok := d.pickedStamp()
	switch {
	case !ok:
		return d.brush.level()
	case fromNone(s.Tool):
		return (s.Level + 1) / 2
	case sliderRange(s.Tool).Min >= 0:
		return math.Abs(s.Level)
	}
	return s.Level
}

func (d *designer) setBrushSize(v float64) {
	v = d.held().Sizes().Clamp(math.Round(v))
	if s, ok := d.pickedStamp(); ok {
		s.Size = v
		d.change(s)
		return
	}
	d.brush.size = v
}

func (d *designer) setBrushLevel(v float64) {
	v = sliderRange(d.held()).Clamp(math.Round(v*100) / 100)
	if s, ok := d.pickedStamp(); ok {
		if s.Level = v; fromNone(s.Tool) {
			s.Level = 2*v - 1
		}
		d.change(s)
		return
	}
	d.brush.power[d.brush.index()] = v
}

// placeKeys is what the keys of the Place page do in a frame: turn, size and level are how
// far each goes, and the others are presses.
type placeKeys struct {
	turn, size, level          float64
	remove, copy, paste        bool
	metal, clear, start, clean bool // M, B, G and J
}

// keysOnPlanet runs a frame of them.
func (d *designer) keysOnPlanet(k placeKeys) {
	b := &d.brush
	s, ok := d.pickedStamp()
	b.busy = k.turn != 0 || k.size != 0 || k.level != 0
	if k.turn != 0 {
		if ok {
			s.Turn += k.turn
			d.change(s)
		} else {
			b.turn += k.turn
		}
	}
	if k.size != 0 && d.has(slBrushSize) {
		if to := d.brushSize() * (1 + k.size); math.Round(to) != d.brushSize() {
			d.setBrushSize(to)
		} else { // at least a step
			d.setBrushSize(d.brushSize() + math.Copysign(1, k.size))
		}
	}
	if k.level != 0 && d.has(slBrushLevel) {
		d.setBrushLevel(d.brushLevel() + math.Copysign(math.Max(math.Abs(k.level), 0.01), k.level))
	}
	at := b.at
	switch {
	case k.remove && ok:
		d.erase(b.picked[0])
	case k.copy && ok:
		b.clip = s
	case k.paste && b.clip.Tool != 0 && b.over:
		c := b.clip
		c.At = at
		if d.lay(c) && b.tool == toolSelect {
			d.pick(d.spec().Stamps.Len() - 1)
		}
	case k.metal && b.over:
		d.lay(planetspec.Stamp{Tool: planetspec.Deposit, At: at, Size: 20})
	case k.clear && b.over:
		d.lay(planetspec.Stamp{Tool: planetspec.NoMetal, At: at, Size: 25})
	case k.start && b.over:
		d.lay(planetspec.Stamp{Tool: planetspec.Landing, At: at, Size: 40})
	case k.clean && b.over:
		for i, s := range d.spec().Stamps.All() {
			if s.Tool == planetspec.Landing && s.At.Dist(at)*d.spec().Radius < 60 {
				d.erase(i)
				break
			}
		}
	}
}

// readPlaceKeys reads them. dt is how long the frame takes.
func readPlaceKeys(dt float64, mod bool) (k placeKeys) {
	if mod {
		k.copy, k.paste = rl.IsKeyPressed(rl.KeyC), rl.IsKeyPressed(rl.KeyV)
		return k
	}
	fast := 1.0
	if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
		fast = 3
	}
	hold := func(less, more int32, rate float64) (v float64) {
		if rl.IsKeyDown(less) {
			v -= rate * dt * fast
		}
		if rl.IsKeyDown(more) {
			v += rate * dt * fast
		}
		return v
	}
	k.turn, k.size, k.level = hold(rl.KeyQ, rl.KeyE, 1.2), hold(rl.KeyA, rl.KeyD, 0.6), hold(rl.KeyS, rl.KeyW, 0.5)
	k.remove = rl.IsKeyPressed(rl.KeyDelete) || rl.IsKeyPressed(rl.KeyBackspace)
	k.metal, k.clear, k.start, k.clean = rl.IsKeyPressed(rl.KeyM), rl.IsKeyPressed(rl.KeyB), rl.IsKeyPressed(rl.KeyG), rl.IsKeyPressed(rl.KeyJ)
	return k
}

// drawStarts marks where the players start on the planet that is shown.
func (a *App) drawStarts(panel wRect) {
	pm, mark := a.planets[0], a.marker(panel)
	for i, c := range pm.terrain.Starts {
		dir := pm.terrain.Cells[c]
		mark.outline(pm, planetspec.Stamp{Tool: planetspec.Landing, At: dir}, startMark)
		if p, ok := mark.screen(pm, dir); ok {
			text := strconv.Itoa(i + 1)
			fillCircle(p, 15, rl.NewColor(6, 24, 20, 235))
			softRing(p, 15, 2.5, startMark)
			drawText(text, int32(p.X)-measureText(text, 20)/2, int32(p.Y)-9, 20, rl.White)
		}
	}
}
