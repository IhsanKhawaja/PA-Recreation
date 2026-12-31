package client

import (
	"math"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The panels, lists and texts of a match are thousands of small quads: every
// letter, three times for its shade, and every piece of a thin line. Given to
// raylib one corner at a time, each corner is up to three calls out of Go, and those
// took longer than everything else about the panels. So during a match's 2D pass
// (App.draw) the corners are collected here, in Go, and go to the graphics card
// together. The corners are the ones raylib would have made, so the picture is the
// same to the pixel.
//
// All 2D shapes go through the functions below instead of raylib's own. Outside
// of a match's 2D pass, in menus and textures, they are raylib's.

// panelCorner is a corner of a quad, as the graphics card gets it.
type panelCorner struct {
	X, Y, U, V float32
	Col        rl.Color
}

// panelRun is quads with one texture: one drawing call.
type panelRun struct {
	tex                    uint32
	place                  panelPlace
	left, top, right, foot float32 // around all of them, on the screen
	corners                []panelCorner
}

// panelPlace is how large, and how far away, what is drawn ends up on the screen.
type panelPlace struct{ K, X, Y float32 }

// panelBuffer is one of the buffers on the graphics card that take turns, so that
// none is written to while the last frame is still drawn from it.
type panelBuffer struct {
	vao, vbo uint32
	used     int // quads
}

const (
	panelBuffers  = 3
	panelMost     = 8192 // quads in a buffer; four corners each have to fit 16 bits
	panelLookBack = 24   // runs
)

// panelBatch collects quads and draws them.
type panelBatch struct {
	on      bool
	place   panelPlace // of what is drawn now (zoom.go, App.comingIn)
	runs    []panelRun // their slices are used again, so only the first n count
	n       int
	quads   int
	out     []panelCorner
	shader  rl.Shader
	mvp     int32
	buffers [panelBuffers]panelBuffer
	at      int // which one is in use
	order   uint32
}

var panels2D panelBatch

const panelVS = `#version 330
layout(location = 0) in vec2 at;
layout(location = 1) in vec2 uv;
layout(location = 2) in vec4 tint;
uniform mat4 mvp;
out vec2 spot;
out vec4 color;
void main() {
    spot = uv;
    color = tint;
    gl_Position = mvp * vec4(at, 0.0, 1.0);
}
`

const panelFS = `#version 330
in vec2 spot;
in vec4 color;
uniform sampler2D texture0;
out vec4 finalColor;
void main() { finalColor = texture(texture0, spot) * color; }
`

func (b *panelBatch) load() bool {
	if b.order != 0 {
		return true
	}
	if b.shader.ID == 0 {
		b.shader = rl.LoadShaderFromMemory(panelVS, panelFS)
		b.mvp = rl.GetShaderLocation(b.shader, "mvp")
	}
	if !rl.IsShaderValid(b.shader) {
		return false
	}
	index := make([]uint16, 0, 6*panelMost)
	for q := range uint16(panelMost) {
		k := 4 * q
		index = append(index, k, k+1, k+2, k, k+2, k+3)
	}
	const size = int32(unsafe.Sizeof(panelCorner{}))
	for i := range b.buffers {
		p := &b.buffers[i]
		p.vao = rl.LoadVertexArray()
		rl.EnableVertexArray(p.vao)
		p.vbo = rl.LoadVertexBuffer(make([]panelCorner, 4*panelMost), true)
		rl.SetVertexAttribute(0, 2, rl.Float, false, size, 0)
		rl.SetVertexAttribute(1, 2, rl.Float, false, size, 8)
		rl.SetVertexAttribute(2, 4, rl.UnsignedByte, true, size, 16)
		for at := range uint32(3) {
			rl.EnableVertexAttribute(at)
		}
		if i == 0 {
			b.order = rl.LoadVertexBufferElement(index, false)
		} else {
			rl.EnableVertexBufferElement(b.order)
		}
		rl.DisableVertexArray()
	}
	rl.DisableVertexBuffer()
	rl.DisableVertexBufferElement()
	return true
}

func (b *panelBatch) unload() {
	if b.order != 0 {
		for _, p := range b.buffers {
			rl.UnloadVertexArray(p.vao)
			rl.UnloadVertexBuffer(p.vbo)
		}
		rl.UnloadVertexBuffer(b.order)
	}
	if b.shader.ID != 0 {
		rl.UnloadShader(b.shader)
	}
	*b = panelBatch{}
}

// begin starts collecting, until end.
func (b *panelBatch) begin() {
	if !ui.on || !b.load() {
		return
	}
	b.on, b.place = true, panelPlace{K: 1}
	b.at = (b.at + 1) % panelBuffers
	b.buffers[b.at].used = 0
}

func (b *panelBatch) end() {
	b.flush()
	b.on = false
}

// run is where quads with tex go that lie within the given edges. They join quads
// from before, when nothing that came since lies where they are.
func (b *panelBatch) run(tex uint32, left, top, right, foot float32) *panelRun {
	left, top, right, foot = left*b.place.K+b.place.X-1, top*b.place.K+b.place.Y-1, right*b.place.K+b.place.X+1, foot*b.place.K+b.place.Y+1
	for i := b.n - 1; i >= max(b.n-panelLookBack, 0); i-- {
		r := &b.runs[i]
		if r.tex == tex && r.place == b.place {
			r.left, r.top, r.right, r.foot = min(r.left, left), min(r.top, top), max(r.right, right), max(r.foot, foot)
			return r
		}
		if left < r.right && r.left < right && top < r.foot && r.top < foot {
			break
		}
	}
	if b.n == len(b.runs) {
		b.runs = append(b.runs, panelRun{})
	}
	r := &b.runs[b.n]
	b.n++
	*r = panelRun{tex: tex, place: b.place, left: left, top: top, right: right, foot: foot, corners: r.corners[:0]}
	return r
}

// flush draws what is collected, over whatever raylib has been given so far. It is
// due before anything that changes how it is drawn, a blend mode or a texture that goes
// away, and before a shape that raylib draws itself.
func (b *panelBatch) flush() {
	if b.n == 0 {
		return
	}
	b.out = b.out[:0]
	for i := range b.runs[:b.n] {
		r, n := &b.runs[i], len(b.out)
		b.out = append(b.out, r.corners...)
		if p := r.place; p != (panelPlace{K: 1}) {
			for j := n; j < len(b.out); j++ {
				c := &b.out[j]
				c.X, c.Y = c.X*p.K+p.X, c.Y*p.K+p.Y
			}
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableShader(b.shader.ID)
	rl.SetUniformMatrix(b.mvp, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	rl.ActiveTextureSlot(0)
	run, done := 0, 0 // quads of that run that are drawn
	for from := 0; from < len(b.out)/4; {
		p := &b.buffers[b.at]
		if p.used == panelMost {
			b.at = (b.at + 1) % panelBuffers
			p = &b.buffers[b.at]
			p.used = 0
		}
		n := min(len(b.out)/4-from, panelMost-p.used)
		rl.UpdateVertexBuffer(p.vbo, b.out[4*from:4*(from+n)], int32(4*p.used)*int32(unsafe.Sizeof(panelCorner{})))
		rl.EnableVertexArray(p.vao)
		for left := n; left > 0; {
			r := &b.runs[run]
			k := min(len(r.corners)/4-done, left)
			if k > 0 {
				rl.EnableTexture(r.tex)
				rl.DrawVertexArrayElements(int32(6*p.used), int32(6*k), nil)
			}
			p.used, left, done = p.used+k, left-k, done+k
			if done == len(r.corners)/4 {
				run, done = run+1, 0
			}
		}
		from += n
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.DisableTexture()
	rl.DisableShader()
	b.n = 0
}

// plainAt is the middle of ui.soft, which is all white: shapes take their color from
// it, and so join the lines around them.
const plainAt = 0.5

// quad adds a quad of one color without a picture, its corners counterclockwise.
func (b *panelBatch) quad(p [4]rl.Vector2, col rl.Color) {
	r := b.run(ui.soft.ID, min(p[0].X, p[1].X, p[2].X, p[3].X), min(p[0].Y, p[1].Y, p[2].Y, p[3].Y),
		max(p[0].X, p[1].X, p[2].X, p[3].X), max(p[0].Y, p[1].Y, p[2].Y, p[3].Y))
	for _, c := range p {
		r.corners = append(r.corners, panelCorner{c.X, c.Y, plainAt, plainAt, col})
	}
}

// ---------------------------------------------------------------- shapes

func fillRect(r rl.Rectangle, col rl.Color) {
	if !panels2D.on {
		rl.DrawRectangleRec(r, col)
		return
	}
	x1, y1 := r.X+r.Width, r.Y+r.Height
	panels2D.quad([4]rl.Vector2{{X: r.X, Y: r.Y}, {X: r.X, Y: y1}, {X: x1, Y: y1}, {X: x1, Y: r.Y}}, col)
}

func fillBox(x, y, w, h int32, col rl.Color) {
	fillRect(rl.NewRectangle(float32(x), float32(y), float32(w), float32(h)), col)
}

// strokeRect draws the edge of r, thick inward.
func strokeRect(r rl.Rectangle, thick float32, col rl.Color) {
	if !panels2D.on || thick > r.Width/2 || thick > r.Height/2 || thick <= 0 {
		panels2D.flush()
		rl.DrawRectangleLinesEx(r, thick, col)
		return
	}
	fillRect(rl.NewRectangle(r.X, r.Y, r.Width, thick), col)
	fillRect(rl.NewRectangle(r.X, r.Y-thick+r.Height, r.Width, thick), col)
	fillRect(rl.NewRectangle(r.X, r.Y+thick, thick, r.Height-thick*2), col)
	fillRect(rl.NewRectangle(r.X-thick+r.Width, r.Y+thick, thick, r.Height-thick*2), col)
}

// fillTriangle fills a triangle whose corners go counterclockwise; the other way
// around there is nothing to see.
func fillTriangle(p, q, r rl.Vector2, col rl.Color) {
	if !panels2D.on {
		rl.DrawTriangle(p, q, r, col)
		return
	}
	panels2D.quad([4]rl.Vector2{p, q, r, r}, col)
}

func fillCircle(c rl.Vector2, r float32, col rl.Color) { fillSector(c, r, 0, 360, 36, col) }

// fillSector fills a circle's piece between two angles in degrees, with an even
// number of segments.
func fillSector(c rl.Vector2, r, from, to float32, segments int32, col rl.Color) {
	if !panels2D.on {
		rl.DrawCircleSector(c, r, from, to, segments, col)
		return
	}
	if r <= 0 {
		return
	}
	step := (to - from) / float32(segments)
	rim := func(angle float32) rl.Vector2 {
		s, k := math.Sincos(float64(float32(math.Pi/180) * angle))
		return rl.Vector2{X: c.X + float32(k)*r, Y: c.Y + float32(s)*r}
	}
	for ; segments > 0; segments -= 2 {
		panels2D.quad([4]rl.Vector2{c, rim(from + step*2), rim(from + step), rim(from)}, col)
		from += step * 2
	}
}

// The rest are rare in a match, and stay raylib's.

func strokeBox(x, y, w, h int32, col rl.Color) {
	panels2D.flush()
	rl.DrawRectangleLines(x, y, w, h, col)
}

func fillRound(r rl.Rectangle, round float32, segments int32, col rl.Color) {
	panels2D.flush()
	rl.DrawRectangleRounded(r, round, segments, col)
}

func fillPoly(c rl.Vector2, sides int32, r, turn float32, col rl.Color) {
	panels2D.flush()
	rl.DrawPoly(c, sides, r, turn, col)
}

func fillRing(c rl.Vector2, in, out, from, to float32, segments int32, col rl.Color) {
	panels2D.flush()
	rl.DrawRing(c, in, out, from, to, segments, col)
}

// ---------------------------------------------------------------- pictures

// drawPicture draws the part src of t, upside down when its height is negative, into dst.
func drawPicture(t rl.Texture2D, src, dst rl.Rectangle, col rl.Color) {
	if !panels2D.on {
		rl.DrawTexturePro(t, src, dst, rl.Vector2{}, 0, col)
		return
	}
	if t.ID == 0 {
		return
	}
	w, h := float32(t.Width), float32(t.Height)
	if src.Height < 0 {
		src.Y -= src.Height
	}
	u0, u1, v0, v1 := src.X/w, (src.X+src.Width)/w, src.Y/h, (src.Y+src.Height)/h
	x1, y1 := dst.X+dst.Width, dst.Y+dst.Height
	r := panels2D.run(t.ID, dst.X, dst.Y, x1, y1)
	r.corners = append(r.corners, panelCorner{dst.X, dst.Y, u0, v0, col}, panelCorner{dst.X, y1, u0, v1, col},
		panelCorner{x1, y1, u1, v1, col}, panelCorner{x1, dst.Y, u1, v0, col})
}

// drawScaled draws all of t at p, k times as large.
func drawScaled(t rl.Texture2D, p rl.Vector2, k float32, col rl.Color) {
	w, h := float32(t.Width), float32(t.Height)
	drawPicture(t, rl.NewRectangle(0, 0, w, h), rl.NewRectangle(p.X, p.Y, w*k, h*k), col)
}

// ---------------------------------------------------------------- letters

// glyph is what drawing and measuring a letter needs of a font.
type glyph struct {
	x, y, w, h     float32 // in the font's texture, with the room around it
	dx, dy         float32 // from the pen to its picture
	advance, width float32 // to the next letter's pen, when drawn and when measured
}

// letters is a font as the game draws it.
type letters struct {
	font                   rl.Font
	glyphs                 []glyph
	low                    [0x180]int16 // a letter's place in glyphs, for those of the usual alphabets
	high                   map[rune]int16
	other                  int16 // for letters there is no picture of
	left, top, right, foot float32
}

func newLetters(f rl.Font) *letters {
	l := &letters{font: f, high: map[rune]int16{}}
	recs, infos := unsafe.Slice(f.Recs, f.CharsCount), unsafe.Slice(f.Chars, f.CharsCount)
	pad := float32(f.CharsPadding)
	for i := range infos {
		if infos[i].Value == '?' {
			l.other = int16(i)
			break
		}
	}
	for i := range l.low {
		l.low[i] = l.other
	}
	for i := len(infos) - 1; i >= 0; i-- { // the first of two counts
		if c := infos[i].Value; c >= 0 && int(c) < len(l.low) {
			l.low[c] = int16(i)
		} else {
			l.high[c] = int16(i)
		}
	}
	for i := range infos {
		c, r := &infos[i], recs[i]
		g := glyph{x: r.X - pad, y: r.Y - pad, w: r.Width + 2*pad, h: r.Height + 2*pad, dx: float32(c.OffsetX) - pad, dy: float32(c.OffsetY) - pad,
			advance: float32(c.AdvanceX), width: float32(c.AdvanceX)}
		if c.AdvanceX == 0 {
			g.advance, g.width = r.Width, r.Width+float32(c.OffsetX)
		}
		l.glyphs = append(l.glyphs, g)
		l.left, l.top = min(l.left, g.dx), min(l.top, g.dy)
		l.right, l.foot = max(l.right, g.dx+g.w-g.advance), max(l.foot, g.dy+g.h)
	}
	return l
}

func (l *letters) glyph(c rune) *glyph {
	i := l.other
	if c >= 0 && int(c) < len(l.low) {
		i = l.low[c]
	} else if k, ok := l.high[c]; ok {
		i = k
	}
	return &l.glyphs[i]
}

// width is how wide the widest line of s is at the font's own size.
func (l *letters) width(s string) float32 {
	w, most := float32(0), float32(0)
	for _, c := range s {
		if c == '\n' {
			w, most = 0, max(most, w)
			continue
		}
		w += l.glyph(c).width
	}
	return max(w, most)
}

// draw draws s, one line, with its top left at p, in letters of size pixels.
func (l *letters) draw(s string, p rl.Vector2, size float32, col rl.Color) {
	k := size / float32(l.font.BaseSize)
	wide := float32(0)
	for _, c := range s {
		wide += l.glyph(c).advance
	}
	r := panels2D.run(l.font.Texture.ID, p.X+l.left*k, p.Y+l.top*k, p.X+(wide+l.right)*k, p.Y+l.foot*k)
	w, h := float32(l.font.Texture.Width), float32(l.font.Texture.Height)
	pen := float32(0)
	for _, c := range s {
		g := l.glyph(c)
		if c != ' ' && c != '\t' {
			x, y := p.X+pen+g.dx*k, p.Y+g.dy*k
			x1, y1 := x+g.w*k, y+g.h*k
			u, v, u1, v1 := g.x/w, g.y/h, (g.x+g.w)/w, (g.y+g.h)/h
			r.corners = append(r.corners, panelCorner{x, y, u, v, col}, panelCorner{x, y1, u, v1, col}, panelCorner{x1, y1, u1, v1, col}, panelCorner{x1, y, u1, v, col})
		}
		pen += g.advance * k
	}
}
