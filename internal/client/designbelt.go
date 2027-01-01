package client

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The asteroid belt (planetspec.Belt) in the system creator and on the maps of systems. In the
// creator it is picked like a planet, with its button beside theirs or on the map, where it is
// dragged closer and farther out. Its numbers are sliders like a planet's (designsliders.go).

// chartBelt is the belt where the map has the number of a body.
const chartBelt = planetspec.MaxBodies + 1

// beltWords is up to how many buttons in the row of planets the belt's has a word on it.
const beltWords = 11

// onBelt reports whether the sliders are for the belt.
func (d *designer) onBelt() bool { return d.belt && d.tab == tabOrbit && d.sys.Belt.Is() }

// page is what the sliders are for.
func (d *designer) page() designTab {
	if d.onBelt() {
		return tabBelt
	}
	return d.tab
}

// pickBelt turns to the belt, and adds one where there is none.
func (d *designer) pickBelt() {
	if !d.sys.Belt.Is() {
		s := d.sys
		s.Belt = planetspec.NewBelt(rand.Uint64N(1_000_000))
		if s = s.BeltAt(s.Belt.Orbit); s.Check() != nil && d.sys.Check() == nil {
			d.note, d.bad = "No room for a belt", true
			return
		}
		d.sys = s
		d.changed()
	}
	d.look(d.body)
	d.tab, d.belt, d.map2.hand = tabOrbit, true, nil
}

// removeBelt takes it away.
func (d *designer) removeBelt() {
	d.sys.Belt, d.belt = planetspec.Belt{}, false
	d.changed()
}

// ofBelt is the number of b that the slider is for.
func (s *designSlider) ofBelt(b *planetspec.Belt) float64 {
	switch {
	case s.is(slBeltSize):
		return b.Radius
	case s.is(slBeltOrbit):
		return b.Orbit
	}
	return float64(*s.wholeOfBelt(b))
}

// wholeOfBelt is that number if it is a whole one.
func (s *designSlider) wholeOfBelt(b *planetspec.Belt) *int {
	switch {
	case s.is(slBeltCount):
		return &b.Count
	case s.is(slBeltFirst):
		return &b.First
	case s.is(slBeltEvery):
		return &b.Every
	case s.is(slBeltMetal):
		return &b.Metal
	}
	return &b.Engines
}

// changeBelt is sys with v for its belt. The planets stay where they are: the belt goes to
// the nearest place that they leave.
func (s *designSlider) changeBelt(sys planetspec.System, v float64) planetspec.System {
	switch b := &sys.Belt; {
	case !b.Is():
	case s.is(slBeltSize):
		b.Radius = v
	case s.is(slBeltOrbit):
		return sys.BeltAt(v)
	default:
		*s.wholeOfBelt(b) = int(math.Round(v))
	}
	return sys
}

// beltStep is where a key that takes the belt to v gets it: past a planet that is in the way.
func beltStep(sys planetspec.System, v float64) float64 {
	from := sys.Belt.Orbit
	step := math.Copysign(designSliders[slBeltOrbit].step, v-from)
	for to := v; planetspec.BeltOrbitRange.Clamp(to) == to; to += step {
		if got := sys.BeltAt(to).Belt.Orbit; (got-from)*step > 0 {
			return got
		}
	}
	return from
}

// beltAbout is the line under the sliders.
func beltAbout(b planetspec.Belt) string {
	if b.Count == 1 {
		return ""
	}
	return "The last one comes after " + minutes(b.Comes(b.Count-1))
}

// withBelt is a number of planets, and the belt in a word.
func withBelt(s *planetspec.System, planets string) string {
	if s.Belt.Is() {
		return planets + ", belt"
	}
	return planets
}

// asteroidCount is how many come out of b, for a list.
func asteroidCount(b planetspec.Belt) string {
	if b.Count == 1 {
		return "1 asteroid"
	}
	return fmt.Sprintf("%d asteroids", b.Count)
}

// ---------------------------------------------------------------- on the map

// onBelt reports whether the mouse is on the belt of s.
func (c *chart) onBelt(s *planetspec.System, x, y float32) bool {
	if !s.Belt.Is() {
		return false
	}
	off := math.Abs(place2{}.to(c.toPlace(x, y))-s.Belt.Orbit) * c.scale
	return off < math.Max(planetspec.BeltWidth*c.scale, catchPx)
}

// dragBelt takes the belt to where the mouse at p has it.
func (d *designer) dragBelt(p place2) {
	c := &d.map2
	to := place2{}.to(p) + c.offX
	if !c.moved && math.Abs(to-c.grabbed.Belt.Orbit)*c.scale <= 3 {
		return
	}
	c.moved = true
	d.sys = c.grabbed.BeltAt(planetspec.BeltOrbitRange.Clamp(math.Round(to/sunRound) * sunRound))
	d.changed()
}

// drawBelt draws the belt of s. on says that it is picked.
func (c *chart) drawBelt(s *planetspec.System, on bool) {
	if !s.Belt.Is() {
		return
	}
	light := float32(0.9)
	edge := func(alpha float32) {
		for _, side := range [2]float64{-1, 1} {
			c.drawRing(place2{}, place2{s.Belt.Orbit + side*1.25*planetspec.BeltWidth, 0}, rl.Fade(lightCol, alpha), false)
		}
	}
	switch {
	case on:
		light = 1
		edge(0.6)
	case c.over == chartBelt:
		light = 1
		edge(0.35)
	}
	drawStones(c.toScreen(place2{}), s.Belt.Orbit*c.scale, planetspec.BeltWidth*c.scale, s.Belt.Seed, c.area, light)
}

// stoneCol is the color of the asteroids on the maps.
var stoneCol = rl.NewColor(186, 174, 156, 255)

// beltStone is one of the stones that a belt is drawn with.
type beltStone struct {
	turn  float64 // where it is around the sun, radians
	off   float64 // from the middle of the belt, -1 to 1
	size  float64 // 0 to 1, most of them small
	light float32
}

// stoneOf is stone i of a belt. The first n of them are spread evenly around the sun for every n,
// so that a larger picture has more stones and not others.
func stoneOf(seed uint64, i int) beltStone {
	roll := func(k uint64) float64 { // splitmix64
		z := seed*0x9E3779B97F4A7C15 + uint64(i)*0xBF58476D1CE4E5B9 + k*0x94D049BB133111EB
		z = (z ^ z>>30) * 0xBF58476D1CE4E5B9
		z = (z ^ z>>27) * 0x94D049BB133111EB
		return float64((z^z>>31)>>11) / (1 << 53)
	}
	a, b, size := roll(1), roll(2), roll(3)
	const golden = 0.6180339887498949
	_, turn := math.Modf(float64(i)*golden + 0.03*roll(4) + float64(seed%997)/997)
	return beltStone{turn: 2 * math.Pi * turn, off: a + b - 1, size: size * size * size, light: float32(0.45 + 0.55*roll(5))}
}

// drawStones draws a belt around mid, r pixels out and half of them wide to each side, as far as
// it is in clip, but for the holes.
func drawStones(mid rl.Vector2, r, half float64, seed uint64, clip wRect, light float32, holes ...mapBody) {
	half = math.Max(half, 3)
	k := math.Min(math.Max(half/9, 0.9), 4) // the stones are larger on a larger picture
	n := int(math.Min(math.Max(2*math.Pi*r/3.5, 4*math.Pi*r*half/(50*k)), 1200))
	for i := range n {
		s := stoneOf(seed, i)
		sin, cos := math.Sincos(s.turn)
		out := r + s.off*half
		p := rl.NewVector2(mid.X+float32(out*cos), mid.Y+float32(out*sin))
		if !clip.grown(8).contains(p.X, p.Y) || slices.ContainsFunc(holes, func(h mapBody) bool { return rl.Vector2Distance(h.at, p) < h.r }) {
			continue
		}
		turn := float32(s.turn * 200)
		fillSector(p, float32((0.8+1.9*s.size)*k), turn, turn+360, 6, rl.Fade(stoneCol, light*s.light))
	}
}

// drawStoneMark draws a few stones at p: what stands for a belt in a list and on its button.
func drawStoneMark(p rl.Vector2, light float32) {
	for _, s := range [...]struct{ x, y, r float32 }{{-5, 2.5, 2.6}, {0.5, -2, 3.2}, {5.5, 3, 2}, {-4, -5, 1.4}, {5.5, -5, 1.5}} {
		fillSector(rl.NewVector2(p.X+s.x, p.Y+s.y), s.r, s.x*20, s.x*20+360, 6, rl.Fade(stoneCol, light))
	}
}

// drawBeltKey draws the button that adds the belt or turns to it.
func (d *designer) drawBeltKey() {
	b, r, on := d.beltB, d.beltB.R, d.onBelt()
	word := "Belt"
	col := uiText(false)
	if !d.sys.Belt.Is() {
		word = "+ Belt"
	}
	if on || wHot(r) {
		col = rl.White
	}
	b.Label = ""
	uiButton(r.screen(), b.Label, wFontPx, keyState{hot: wHot(r), focus: d.focus.Cur == dsBelt, on: on})
	y := r.Y + r.H/2
	wide := float32(measureText(word, wFontPx))
	switch {
	case r.W < 60 && d.sys.Belt.Is():
		drawStoneMark(rl.NewVector2(r.X+r.W/2, y), 1)
	case r.W < 60:
		drawStoneMark(rl.NewVector2(r.X+r.W/2, y-5), 0.5)
		drawText("+", int32(r.X+r.W/2)-measureText("+", wFontPx)/2, int32(y)+1, wFontPx, col)
	case d.sys.Belt.Is():
		x := r.X + (r.W-wide-22)/2
		drawStoneMark(rl.NewVector2(x+7, y), 1)
		drawText(word, int32(x)+22, int32(y)-wFontPx*47/100, wFontPx, col)
	default:
		drawText(word, int32(r.X+(r.W-wide)/2), int32(y)-wFontPx*47/100, wFontPx, col)
	}
	if on {
		underKey(r)
	}
}
