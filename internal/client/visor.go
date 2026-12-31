package client

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Visor: the look of everything on the screen during a match, as if it were
// thrown onto the inside of a helmet's glass. There are no panels. Text and thin
// lines of ice-blue light stand on a soft shade that fades out around them, dark
// enough to read them over snow and explosions. Warm light marks what is active,
// and corners frame what is under the cursor. The menus before a match have a
// look of their own (projection.go).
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

var (
	visorText  = rl.NewColor(241, 251, 255, 255)
	visorIce   = rl.NewColor(169, 227, 245, 255) // lines, and pictures at rest
	visorDim   = rl.NewColor(166, 203, 216, 255)
	visorWarm  = rl.NewColor(255, 202, 122, 255) // what is active
	visorWarn  = rl.NewColor(255, 146, 124, 255)
	visorGood  = rl.NewColor(168, 240, 186, 255)
	metalPaint = rl.NewColor(214, 236, 247, 255)
	energyHue  = rl.NewColor(255, 208, 92, 255)
)

// glassLines says which lines of light a piece of glass has.
type glassLines uint8

const (
	lineUnder   glassLines = 1 << iota // along its foot
	lineOver                           // along its top
	lineCorners                        // around its corners
	lineSide                           // down its left side
)

// glass is a piece of shade with lines of light on it: everything its picture
// depends on.
type glass struct {
	w, h  int32
	soft  int32    // how far the shade fades out around it
	inset int32    // and how far inside it is at its darkest
	fill  uint8    // how dark that is
	tint  [3]uint8 // the shade's color
	lines glassLines
	light rl.Color // of the lines
	thick float32
	arm   float32 // how long the corners' lines are
}

// glassInk is the usual shade: nearly black, a little blue.
var glassInk = [3]uint8{3, 11, 17}

// segDist is how far p is from the line a-b, and how far along it the nearest point is, 0..1.
func segDist(p, a, b pt2) (d, t float64) {
	dx, dy := b.x-a.x, b.y-a.y
	t = math.Max(0, math.Min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/math.Max(dx*dx+dy*dy, 1e-9)))
	return math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy), t
}

// pad is the room around the piece that its picture takes.
func (g glass) pad() int32 { return max(g.soft, int32(math.Ceil(float64(g.thick)*3))) }

// picture works it out.
func (g glass) picture() *image.RGBA {
	w, h, pad := float64(g.w), float64(g.h), int(g.pad())
	img := image.NewRGBA(image.Rect(0, 0, int(g.w)+2*pad, int(g.h)+2*pad))
	type seg struct {
		a, b pt2
		fade bool // toward its ends
	}
	var segs []seg
	if g.lines&lineUnder != 0 {
		segs = append(segs, seg{pt2{0, h}, pt2{w, h}, true})
	}
	if g.lines&lineOver != 0 {
		segs = append(segs, seg{pt2{0, 0}, pt2{w, 0}, true})
	}
	if g.lines&lineSide != 0 {
		segs = append(segs, seg{pt2{0, 0}, pt2{0, h}, false})
	}
	if g.lines&lineCorners != 0 {
		r := math.Min(float64(g.arm), math.Min(w, h)*0.4)
		for _, c := range [4][4]float64{{0, 0, 1, 1}, {w, 0, -1, 1}, {0, h, 1, -1}, {w, h, -1, -1}} {
			segs = append(segs, seg{pt2{c[0], c[1]}, pt2{c[0] + c[2]*r, c[1]}, false}, seg{pt2{c[0], c[1]}, pt2{c[0], c[1] + c[3]*r}, false})
		}
	}
	round := math.Min(float64(g.soft)+4, math.Min(w, h)/2)
	light, thick := [3]float64{float64(g.light.R), float64(g.light.G), float64(g.light.B)}, float64(g.thick)
	// Past the shade's edge, the lines' light and the corners' arms the middle is all the
	// same, but for the lines that fade toward their ends.
	deep := math.Max(math.Max(round, float64(g.inset)+1), 12*thick)
	if g.lines&lineCorners != 0 {
		deep = math.Max(deep, float64(g.arm)+12*thick)
	}
	edge := pad + int(math.Ceil(deep)) + 1
	cols, rows := span{edge, int(g.w) + 2*pad - edge}, span{edge, int(g.h) + 2*pad - edge}
	if g.lines&(lineUnder|lineOver) != 0 {
		cols = span{}
	}
	paint(img, cols, rows, func(x, y int) {
		p := pt2{float64(x-pad) + 0.5, float64(y-pad) + 0.5}
		d, _, _ := roundDist(w, h, round, p)
		a := 1 - smoothstep(-float64(g.inset)-0.5, float64(g.soft)+0.5, d)
		a *= float64(g.fill) / 255 * (0.55 + 0.45*a) // the end is long and faint: no edge to see on snow
		l := 0.0
		for _, s := range segs {
			far, t := segDist(p, s.a, s.b)
			if far > 12*thick { // its light is long gone
				continue
			}
			v := math.Max(0, math.Min(1, thick/2+0.5-far))
			v = math.Max(v, 0.30*math.Exp(-math.Max(far-thick/2, 0)/(thick*0.9)))
			if s.fade {
				v *= smoothstep(0, 0.10, t) * (1 - smoothstep(0.90, 1, t))
			}
			l = math.Max(l, v)
		}
		l *= float64(g.light.A) / 255
		all := l + a*(1-l)
		if all <= 0.002 {
			return
		}
		c := mix3(floats(g.tint), light, l/all)
		i := img.PixOffset(x, y)
		for k := range 3 {
			img.Pix[i+k] = uint8(c[k])
		}
		img.Pix[i+3] = uint8(all*255 + 0.5)
	})
	return img
}

// drawGlass draws the piece with its top left at the corner of r.
func drawGlass(g glass, r screenRect, tint rl.Color) {
	g.w, g.h = int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
	if !ui.on || g.w < 1 || g.h < 1 {
		return
	}
	if zoom != 1 { // zoom.go
		up := func(v int32) int32 { return int32(math.Round(float64(v) * zoom)) }
		g.w, g.h, g.soft, g.inset, g.thick, g.arm = up(g.w), up(g.h), up(g.soft), up(g.inset), g.thick*float32(zoom), g.arm*float32(zoom)
	}
	t, k := cachedTexture(g, g.picture), float32(zoom)
	drawScaled(t, rl.NewVector2(onPixel(r.Min.X)-float32(g.pad())/k, onPixel(r.Min.Y)-float32(g.pad())/k), 1/k, tint)
}

// hairline is the width of a line of light.
func hairline() float32 { return float32(math.Max(1.6*hudK, 1.1)) }

// visorShade darkens what is behind a group of things on the screen, fading out
// around it.
func visorShade(r screenRect) {
	drawGlass(glass{soft: int32(math.Max(px(90), 56)), inset: int32(px(14)), fill: 206, tint: glassInk}, r, rl.White)
}

// visorPane is the back of something that comes up over the rest: a tooltip, a
// dialog, a page. Little shows through it.
func visorPane(r screenRect, tint rl.Color) {
	drawGlass(glass{soft: int32(px(16)), inset: int32(px(6)), fill: 236, tint: glassInk, lines: lineCorners, light: rl.Fade(visorIce, 0.8), thick: hairline(), arm: float32(px(20))}, r, tint)
}

// visorSheet is the back of a panel of text at the right edge of the screen. The
// match goes on beside it.
func visorSheet(r screenRect) {
	drawGlass(glass{soft: int32(px(36)), inset: int32(px(18)), fill: 222, tint: glassInk}, screenRect{Min: screenPt{r.Min.X + px(10), r.Min.Y + px(10)}, Max: screenPt{r.Max.X + px(60), r.Max.Y - px(8)}}, rl.White)
	y := float32(r.Min.Y + px(43))
	visorRule([]rl.Vector2{{X: float32(r.Min.X + px(30)), Y: y}, {X: float32(r.Max.X), Y: y}}, hairline(), rl.Fade(visorIce, 0.45))
}

// visorNote is the back of a line of text at the top of the screen.
func visorNote(r screenRect, tint rl.Color) {
	drawGlass(glass{soft: int32(px(20)), inset: int32(px(8)), fill: 214, tint: glassInk}, r, tint)
}

// keyState is how a button looks.
type keyState struct {
	hot   bool // the cursor is on it
	on    bool // it is what is chosen
	focus bool // the keyboard is on it
	off   bool // it can't be used
}

// visorKey is a button: a line of light under it, brighter with corners when the
// cursor is on it, and warm when it is on.
func visorKey(r screenRect, s keyState) {
	g := glass{soft: 3, inset: 2, fill: 96, tint: [3]uint8{16, 48, 62}, lines: lineUnder, light: rl.Fade(visorIce, 0.55), thick: hairline(), arm: float32(px(12))}
	switch {
	case s.off:
		g.fill, g.light.A = 40, 50
	case s.on:
		g.fill, g.tint, g.light, g.thick = 130, [3]uint8{74, 56, 28}, visorWarm, 1.5*hairline()
	}
	if s.hot && !s.off {
		g.fill, g.lines, g.light.A = g.fill+50, g.lines|lineCorners, 255
	}
	if s.focus && !s.off {
		g.light, g.thick = visorWarm, 1.5*hairline()
	}
	drawGlass(g, r, rl.White)
}

// visorPick is what is behind a picture that can be picked: nothing, corners when
// the cursor is on it, and a warm shine with a line under it when it is on.
func visorPick(r screenRect, hot, on bool) {
	g := glass{soft: 2, inset: 1, thick: hairline(), light: visorIce, arm: float32(px(11)), tint: [3]uint8{60, 130, 150}}
	if on {
		g.lines, g.light, g.fill, g.tint = lineUnder, visorWarm, 66, [3]uint8{150, 104, 40}
	}
	if hot {
		g.lines, g.fill = g.lines|lineCorners, max(g.fill, 56)
	}
	if hot || on {
		drawGlass(g, r, rl.White)
	}
}

// visorWell is the back of a field, a slider or a graph.
func visorWell(r screenRect) {
	drawGlass(glass{soft: 1, inset: 1, fill: 120, tint: [3]uint8{10, 30, 40}, lines: lineUnder, light: rl.Fade(visorIce, 0.35), thick: 1}, r, rl.White)
}

// visorBar is a strip of light in r.
func visorBar(r screenRect, col rl.Color) {
	w, h := float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y)
	glow := col
	glow.A = uint8(int(col.A) * 70 / 255)
	long := max(w, h)
	shadeOval(rl.NewVector2(float32(r.Min.X)+w/2, float32(r.Min.Y)+h/2), w/2+0.06*long, h/2+0.06*long, glow)
	fillRect(rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), w, h), col)
}

// visorRule is a thin line of light through pts, with a dark edge so that it shows
// on snow.
func visorRule(pts []rl.Vector2, w float32, col rl.Color) {
	softLine(pts, w+3, rl.Fade(rl.NewColor(3, 11, 17, 255), 0.35*float32(col.A)/255), nil)
	softLine(pts, w*3.2, rl.Fade(col, 0.16*float32(col.A)/255), nil)
	softLine(pts, w, col, nil)
}

// align is where a text's x is.
type align uint8

const (
	alignLeft align = iota
	alignMid
	alignRight
)

// visorSize is the line size for letters v design pixels tall.
func visorSize(v float64) int32 { return max(int32(math.Round(v*hudK/1.24)), 11) }

// lineSize is the size of text on no shade, small in a 1280 × 800 window: like the
// panels it grows with the window, and it never gets smaller.
func lineSize(small int32) int32 {
	return max(int32(math.Round(float64(small)*hudK*1.5)), small)
}

// stamp draws text with its middle at height y, letters v design pixels tall, with
// a dark edge. It returns how wide the text is.
func stamp(f face, s string, x, y, v float64, col rl.Color, al align) float64 {
	size := visorSize(v)
	w := faceWidth(f, s, size)
	at := int32(math.Round(x))
	switch al {
	case alignMid:
		at -= w / 2
	case alignRight:
		at -= w
	}
	shadowText(f, s, at, int32(math.Round(y-0.47*float64(size))), size, col)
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
