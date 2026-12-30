package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Armor plate: the look of everything on the screen during a match. Panels are
// painted steel with worn edges, like the units, and what is on them sits in
// dark wells. Paint in the player's own color marks what is active, lamps carry
// the colors of orders and alerts.
//
// Sizes are given for a 1920 × 1200 window and scaled to the real one (px), so
// a small window shows the same picture, smaller.

// hudK is this window's scale. The start value is a 1280 × 800 window's, which
// the tests lay out for.
var hudK = 2.0 / 3

// hudScaleFor is the scale for a window: text stays readable in a small one,
// and a huge one isn't all panels.
func hudScaleFor(w, h float64) float64 {
	return mathx.Clamp(math.Min(w/1920, h/1200), 0.58, 1.5)
}

// px is v pixels of the 1920 × 1200 picture in this window.
func px(v float64) float64 { return math.Round(v * hudK) }

// paint is a plate's color.
type paint uint8

const (
	paintSteel paint = iota
	paintDark
	paintTeam // the player's color: what is active
	paintHot  // the same, lit: under the cursor or picked
)

var (
	armorText  = rl.NewColor(236, 241, 247, 255)
	armorDim   = rl.NewColor(176, 187, 200, 255)
	armorWarn  = rl.NewColor(255, 128, 98, 255)
	armorGood  = rl.NewColor(143, 227, 106, 255)
	armorAmber = rl.NewColor(255, 190, 70, 255)
	metalPaint = rl.NewColor(214, 227, 241, 255)
	energyHue  = rl.NewColor(255, 208, 92, 255)
)

// coat is the three tones of a paint, light at the top.
func coat(p paint) (top, mid, lo [3]uint8) {
	switch p {
	case paintDark:
		return [3]uint8{60, 68, 78}, [3]uint8{42, 48, 56}, [3]uint8{28, 33, 39}
	case paintTeam, paintHot:
		c := teamColors[int(localPlayer)%len(teamColors)]
		tone := func(to, k float64) [3]uint8 {
			m := mix3([3]float64{float64(c.R), float64(c.G), float64(c.B)}, [3]float64{to, to, to}, k)
			return [3]uint8{uint8(m[0]), uint8(m[1]), uint8(m[2])}
		}
		if p == paintHot {
			return tone(255, 0.34), tone(255, 0.10), tone(0, 0.20)
		}
		return tone(255, 0.16), tone(0, 0.14), tone(0, 0.40)
	}
	return [3]uint8{108, 116, 125}, [3]uint8{69, 76, 85}, [3]uint8{47, 53, 61}
}

// armorPlate draws a metal plate in r. cut and drop are in design pixels.
func armorPlate(r screenRect, shape plateShape, p paint, cut, drop float64, tint rl.Color) {
	top, mid, lo := coat(p)
	drawPlate(plateSpec{kind: plateMetal, shape: shape, w: int32(r.Max.X - r.Min.X), h: int32(r.Max.Y - r.Min.Y),
		cut: float32(px(cut)), bevel: float32(math.Max(1.5, 3*hudK)), drop: int32(px(drop)), wear: 1, top: top, mid: mid, lo: lo},
		float32(r.Min.X), float32(r.Min.Y), tint)
}

// armorWell draws a dark opening in r. lit gives it the player's color.
func armorWell(r screenRect, lit bool) {
	top, lo := [3]uint8{12, 17, 23}, [3]uint8{33, 41, 51}
	if lit {
		_, m, l := coat(paintTeam)
		top, lo = l, m
	}
	drawPlate(plateSpec{kind: plateWell, shape: shapeRound, w: int32(r.Max.X - r.Min.X), h: int32(r.Max.Y - r.Min.Y),
		cut: float32(px(6)), top: top, lo: lo}, float32(r.Min.X), float32(r.Min.Y), rl.White)
}

// armorHazard draws warning stripes in r.
func armorHazard(r screenRect) {
	drawPlate(plateSpec{kind: plateHazard, shape: shapeRound, cut: float32(max(px(10), 4)), w: int32(r.Max.X - r.Min.X), h: int32(r.Max.Y - r.Min.Y)},
		float32(r.Min.X), float32(r.Min.Y), rl.White)
}

// armorBolt draws a hexagonal bolt head.
func armorBolt(x, y float64) {
	c, r := rl.NewVector2(float32(x), float32(y)), float32(math.Max(2.5, 5*hudK))
	rl.DrawCircleV(rl.NewVector2(c.X, c.Y+1), r+1.2, rl.NewColor(0, 0, 0, 130))
	rl.DrawPoly(c, 6, r, 17, rl.NewColor(74, 82, 91, 255))
	rl.DrawPoly(rl.NewVector2(c.X-r*0.12, c.Y-r*0.2), 6, r*0.62, 17, rl.NewColor(150, 159, 168, 255))
}

// armorLamp draws a lit strip in r.
func armorLamp(r screenRect, col rl.Color) {
	w, h := float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y)
	glow := col
	glow.A = uint8(int(col.A) * 90 / 255)
	shadeOval(rl.NewVector2(float32(r.Min.X)+w/2, float32(r.Min.Y)+h/2), w*0.62, h*2.4, glow)
	rl.DrawRectangleRounded(rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), w, h), 1, 6, col)
	rl.DrawRectangleRec(rl.NewRectangle(float32(r.Min.X)+h, float32(r.Min.Y)+h*0.25, w-2*h, max(h*0.25, 1)), rl.NewColor(255, 255, 255, uint8(int(col.A)*150/255)))
}

// align is where a text's x is.
type align uint8

const (
	alignLeft align = iota
	alignMid
	alignRight
)

// armorSize is the line size for letters v design pixels tall.
func armorSize(v float64) int32 { return max(int32(math.Round(v*hudK/1.24)), 11) }

// lineSize is the size of text on no plate, small in a 1280 × 800 window: like the
// panels it grows with the window, and it never gets smaller.
func lineSize(small int32) int32 {
	return max(int32(math.Round(float64(small)*hudK*1.5)), small)
}

// stamp draws text on metal: its middle at height y, letters v design pixels
// tall, with a dark edge below. It returns how wide the text is.
func stamp(f face, s string, x, y, v float64, col rl.Color, al align) float64 {
	size := armorSize(v)
	w := faceWidth(f, s, size)
	at := int32(math.Round(x))
	switch al {
	case alignMid:
		at -= w / 2
	case alignRight:
		at -= w
	}
	top := int32(math.Round(y - 0.47*float64(size)))
	faceText(f, s, at, top+max(1, int32(1.6*hudK)), size, rl.NewColor(0, 0, 0, uint8(int(col.A)*3/4)))
	faceText(f, s, at, top, size, col)
	return float64(w)
}

// boxAt is the rectangle w × h with its top left at (x, y).
func boxAt(x, y, w, h float64) screenRect {
	return screenRect{Min: screenPt{x, y}, Max: screenPt{x + w, y + h}}
}

// fitFace is fitText in face f.
func fitFace(f face, s string, size, width int32) string {
	if faceWidth(f, s, size) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && faceWidth(f, string(r)+"..", size) > width {
		r = r[:len(r)-1]
	}
	return string(r) + ".."
}
