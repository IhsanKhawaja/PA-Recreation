package client

import (
	_ "embed"
	"image"
	"maps"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Shared 2D drawing: the fonts, text, smooth lines and glows, and textures made
// once in code. Everything on the screen goes through it, so a change here
// reaches every panel and menu. The two looks built on it are armor.go (in a
// match) and projection.go (the menus before one).
//
// The fonts are under the SIL Open Font License 1.1 (fonts/OFL-*.txt).

//go:embed fonts/Michroma-Regular.ttf
var ttfWide []byte

//go:embed fonts/BarlowCondensed-SemiBold.ttf
var ttfBody []byte

//go:embed fonts/BarlowCondensed-Bold.ttf
var ttfBold []byte

// face is one of the game's type faces.
type face uint8

const (
	faceBody face = iota // Barlow Condensed SemiBold: nearly everything
	faceBold             // Barlow Condensed Bold: numbers, keys, names
	faceWide             // Michroma: the title and the menus' headings
	faceCount
)

// faceFit is how a face sits in a line of size pixels: its own size for that
// line, and where the line's top is, both as a share of the size. Capitals then
// stand in the middle of the line, about as tall as in the built-in font that
// all the layouts were made for.
var faceFit = [faceCount]struct{ size, up float32 }{{1.24, 0.2}, {1.24, 0.2}, {1.06, 0.27}}

type fontKey struct {
	f    face
	size int32
}

// uiState is what the 2D drawing keeps between frames.
var ui struct {
	on    bool // the window is open and textures can be made
	fonts map[fontKey]*letters
	tex   map[any]*uiTexture
	frame int          // counts them, to tell which textures are in use
	soft  rl.Texture2D // a soft line's cross section: clear, white, clear
	dot   rl.Texture2D // a round glow
}

// uiOpen gets the 2D drawing ready once the window is open.
func uiOpen() {
	ui.on = true
	ui.fonts = map[fontKey]*letters{}
	ui.tex = map[any]*uiTexture{}
	line := image.NewRGBA(image.Rect(0, 0, 4, 32))
	for y := range 32 {
		d := math.Abs(float64(y)+0.5-16) / 16
		for x := range 4 {
			putWhite(line, x, y, math.Min(1, (1-d)*3.2))
		}
	}
	ui.soft = uploadTexture(line)
	dot := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			d := math.Hypot(float64(x)-63.5, float64(y)-63.5) / 63.5
			v := math.Max(0, 1-d)
			putWhite(dot, x, y, v*v)
		}
	}
	ui.dot = uploadTexture(dot)
}

func uiClose() {
	for _, f := range ui.fonts {
		rl.UnloadFont(f.font)
	}
	panels2D.unload()
	uiDropTextures(slices.Collect(maps.Keys(ui.tex)))
	rl.UnloadTexture(ui.soft)
	rl.UnloadTexture(ui.dot)
	ui.on, ui.fonts, ui.tex = false, nil, nil
}

func putWhite(m *image.RGBA, x, y int, a float64) {
	i := m.PixOffset(x, y)
	m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = 255, 255, 255, uint8(a*255+0.5)
}

// uploadTexture makes a texture of m. The colors in m are not premultiplied by
// alpha, unlike image.RGBA says: that is what raylib blends.
func uploadTexture(m *image.RGBA) rl.Texture2D {
	b := m.Bounds()
	img := rl.NewImage(m.Pix, int32(b.Dx()), int32(b.Dy()), 1, rl.UncompressedR8g8b8a8)
	t := rl.LoadTextureFromImage(img)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	rl.SetTextureWrap(t, rl.WrapClamp)
	return t
}

// uiTexture is a texture made for a key, and the frame that drew it last.
type uiTexture struct {
	rl.Texture2D
	used int
}

// maxUITextures is when those that are no longer drawn are thrown away: every line of
// text has a plate of its own width, so a long match goes through many.
const maxUITextures = 240

// cachedTexture is the texture for key, made on first use.
func cachedTexture(key any, make func() *image.RGBA) rl.Texture2D {
	return keptTexture(key, func() rl.Texture2D { return uploadTexture(make()) })
}

func keptTexture(key any, make func() rl.Texture2D) rl.Texture2D {
	if t, ok := ui.tex[key]; ok {
		t.used = ui.frame
		return t.Texture2D
	}
	if len(ui.tex) >= maxUITextures {
		uiDropTextures(staleTextures(ui.tex, ui.frame))
	}
	t := make()
	ui.tex[key] = &uiTexture{t, ui.frame}
	return t
}

// staleTextures picks what goes: what has not been drawn for longest, so that the
// panels on screen don't all have to be made again in one frame.
func staleTextures(tex map[any]*uiTexture, frame int) (out []any) {
	for _, age := range []int{600, 60, 2, -1} { // frames; -1 = all
		out = out[:0]
		for k, t := range tex {
			if frame-t.used > age {
				out = append(out, k)
			}
		}
		if len(out) >= maxUITextures/4 {
			break
		}
	}
	return out
}

func uiDropTextures(keys []any) {
	if len(keys) > 0 {
		panels2D.flush()
		rl.DrawRenderBatchActive() // what is drawn with them so far
	}
	for _, k := range keys {
		rl.UnloadTexture(ui.tex[k].Texture2D)
		delete(ui.tex, k)
	}
}

// ---------------------------------------------------------------- text

// uiRunes are the characters there are pictures of.
var uiRunes = func() []rune {
	var r []rune
	for c := rune(32); c < 127; c++ {
		r = append(r, c)
	}
	for c := rune(0xA1); c < 0x180; c++ {
		r = append(r, c)
	}
	return append(r, '–', '—', '’', '“', '”', '…', '•', '×')
}()

// fontFor is face f drawn at size pixels, exactly: letters are never scaled.
func fontFor(f face, size int32) *letters {
	k := fontKey{f, size}
	if ft, ok := ui.fonts[k]; ok {
		return ft
	}
	ft := rl.LoadFontFromMemory(".ttf", [][]byte{ttfBody, ttfBold, ttfWide}[f], size, uiRunes)
	rl.SetTextureFilter(ft.Texture, rl.FilterBilinear)
	l := newLetters(ft)
	ui.fonts[k] = l
	return l
}

// fitSize is the size of the font for text of size pixels: pixels of the screen,
// also when zoomed (zoom.go).
func fitSize(f face, size int32) int32 {
	return max(int32(float32(float64(size)*zoom)*faceFit[f].size+0.5), 8)
}

// faceText draws s in f on a line of size pixels with its top left at (x, y).
func faceText(f face, s string, x, y, size int32, col rl.Color) {
	if !ui.on || s == "" {
		return
	}
	fs := fitSize(f, size)
	at := rl.NewVector2(onPixel(float64(x)), onPixel(float64(float32(y)-float32(size)*faceFit[f].up)))
	l := fontFor(f, fs)
	if panels2D.on && !strings.Contains(s, "\n") {
		l.draw(s, at, float32(float64(fs)/zoom), col)
		return
	}
	panels2D.flush() // several lines are rare
	rl.DrawTextEx(l.font, s, at, float32(float64(fs)/zoom), 0, col)
}

// faceWidth is how wide faceText draws s.
func faceWidth(f face, s string, size int32) int32 {
	if !ui.on { // no window (tests): about right
		return int32(len([]rune(s))) * size / 2
	}
	fs := fitSize(f, size)
	return int32(math.Ceil(float64(fontFor(f, fs).width(s)) / zoom))
}

// drawText and measureText are raylib's DrawText and MeasureText in the game's
// own type.
func drawText(s string, x, y, size int32, col rl.Color) { faceText(faceBody, s, x, y, size, col) }

func measureText(s string, size int32) int32 { return faceWidth(faceBody, s, size) }

// textRight ends at x; textMid has x in its middle.
func textRight(f face, s string, x, y, size int32, col rl.Color) {
	faceText(f, s, x-faceWidth(f, s, size), y, size, col)
}

func textMid(f face, s string, x, y, size int32, col rl.Color) {
	faceText(f, s, x-faceWidth(f, s, size)/2, y, size, col)
}

// shadowText is text with a dark edge below it, to read it over the battle.
func shadowText(f face, s string, x, y, size int32, col rl.Color) {
	shade := rl.NewColor(0, 0, 0, uint8(int(col.A)*3/4))
	faceText(f, s, x, y+1, size, shade)
	faceText(f, s, x+1, y+1, size, shade)
	faceText(f, s, x, y, size, col)
}

// glowKey is a blurred line of text.
type glowKey struct {
	s    string
	f    face
	size int32
	blur int32
}

// glowText is text with light around it.
func glowText(f face, s string, x, y, size int32, col, light rl.Color, blur int32) {
	if !ui.on || s == "" {
		return
	}
	fs := fitSize(f, size)
	blur = int32(float64(blur)*zoom + 0.5)
	k := glowKey{s, f, fs, blur}
	t := keptTexture(k, func() rl.Texture2D {
		img := rl.ImageTextEx(fontFor(f, fs).font, s, float32(fs), 0, rl.White)
		pad := blur * 3
		rl.ImageResizeCanvas(img, img.Width+2*pad, img.Height+2*pad, pad, pad, rl.NewColor(255, 255, 255, 0))
		rl.ImageBlurGaussian(img, blur)
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(t, rl.FilterBilinear)
		return t
	})
	pad := blur * 3
	top := onPixel(float64(float32(y) - float32(size)*faceFit[f].up))
	edge := float32(float64(pad) / zoom)
	panels2D.flush()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawTextureEx(t, rl.NewVector2(onPixel(float64(x))-edge, top-edge), 0, float32(1/zoom), light)
	rl.EndBlendMode()
	faceText(f, s, x, y, size, col)
}

// ---------------------------------------------------------------- lines and glows

// softLine draws a smooth line w pixels wide through pts. alpha, if not nil,
// scales each point's.
func softLine(pts []rl.Vector2, w float32, col rl.Color, alpha func(i int) float32) {
	if !ui.on || len(pts) < 2 {
		return
	}
	h := w/2 + 0.7 // the edge fades within this
	side := func(i int) rl.Vector2 {
		a, b := pts[max(i-1, 0)], pts[min(i+1, len(pts)-1)]
		dx, dy := b.X-a.X, b.Y-a.Y
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l == 0 {
			return rl.Vector2{}
		}
		return rl.Vector2{X: -dy / l * h, Y: dx / l * h}
	}
	tint := func(i int) rl.Color {
		c := col
		if alpha != nil {
			c.A = uint8(float32(col.A) * min(max(alpha(i), 0), 1))
		}
		return c
	}
	if panels2D.on {
		lo, hi := pts[0], pts[0]
		for _, p := range pts {
			lo.X, lo.Y, hi.X, hi.Y = min(lo.X, p.X), min(lo.Y, p.Y), max(hi.X, p.X), max(hi.Y, p.Y)
		}
		r := panels2D.run(ui.soft.ID, lo.X-h, lo.Y-h, hi.X+h, hi.Y+h)
		p, c := side(0), tint(0)
		for i := 1; i < len(pts); i++ {
			a, b, q, d := pts[i-1], pts[i], side(i), tint(i)
			r.corners = append(r.corners, panelCorner{a.X - p.X, a.Y - p.Y, 0.5, 0, c}, panelCorner{a.X + p.X, a.Y + p.Y, 0.5, 1, c},
				panelCorner{b.X + q.X, b.Y + q.Y, 0.5, 1, d}, panelCorner{b.X - q.X, b.Y - q.Y, 0.5, 0, d})
			p, c = q, d
		}
		return
	}
	set := func(c rl.Color) { rl.Color4ub(c.R, c.G, c.B, c.A) }
	rl.SetTexture(ui.soft.ID)
	rl.Begin(rl.Quads)
	for i := 0; i+1 < len(pts); i++ {
		a, b, p, q := pts[i], pts[i+1], side(i), side(i+1)
		set(tint(i))
		rl.TexCoord2f(0.5, 0)
		rl.Vertex2f(a.X-p.X, a.Y-p.Y)
		rl.TexCoord2f(0.5, 1)
		rl.Vertex2f(a.X+p.X, a.Y+p.Y)
		set(tint(i + 1))
		rl.TexCoord2f(0.5, 1)
		rl.Vertex2f(b.X+q.X, b.Y+q.Y)
		rl.TexCoord2f(0.5, 0)
		rl.Vertex2f(b.X-q.X, b.Y-q.Y)
	}
	rl.End()
	rl.SetTexture(0)
}

// softRing is a smooth circle.
func softRing(c rl.Vector2, r, w float32, col rl.Color) {
	n := min(max(int(r), 20), 96)
	pts := make([]rl.Vector2, n+1)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = rl.Vector2{X: c.X + r*float32(math.Cos(a)), Y: c.Y + r*float32(math.Sin(a))}
	}
	softLine(pts, w, col, nil)
}

// glowDot is a round light of radius r around c.
func glowDot(c rl.Vector2, r float32, col rl.Color) { shadeOval(c, r, r, col) }

// shadeOval is a soft oval: a light, or with a dark color a shade.
func shadeOval(c rl.Vector2, rx, ry float32, col rl.Color) {
	src := rl.NewRectangle(0, 0, float32(ui.dot.Width), float32(ui.dot.Height))
	drawPicture(ui.dot, src, rl.NewRectangle(c.X-rx, c.Y-ry, 2*rx, 2*ry), col)
}
