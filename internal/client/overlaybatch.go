package client

import (
	"fmt"
	"math"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The icons, selection circles and health bars that lie over an army on the
// screen. raylib starts a new draw call whenever the texture changes, and an
// icon, its circle and its bar use two, so a selected army of a thousand took
// a thousand calls and a circle's corners were worked out one by one. Here a
// unit is a few numbers instead, and the graphics card draws them all at once,
// in order, each from the same small mesh.

// overlayUnit is what is drawn for one unit, in screen pixels: its icon's
// shape and glyph, a circle, a bar's frame and its fill.
type overlayUnit struct {
	X, Y, Size float32 // the icon's middle and side; Size 0 = no icon
	Cell       float32 // the icon's place in the atlas
	Ring       float32 // the circle's inner radius; 0 = none
	Bar        overlayBar
	Tint       rl.Color // of the shape; the glyph takes its alpha
	Frame      rl.Color
	Fill       rl.Color
}

// overlayBar is a bar's inside. The frame reaches a pixel past it on every side.
type overlayBar struct {
	X, Y, W, H float32 // H 0 = no bar
	Full       float32 // the filled width
}

// bar gives the unit a bar at (x, y) filled to full.
func (u *overlayUnit) bar(x, y, w, h, full float32, frame uint8, fill rgb) {
	u.Bar = overlayBar{x, y, w, h, full}
	u.Frame, u.Fill = rl.NewColor(0, 0, 0, frame), rl.NewColor(fill.R, fill.G, fill.B, 255)
}

// overlayCorner is a corner of the mesh. What it means depends on the piece:
// for a rectangle (X, Y) goes from 0 to 1 in each direction, for the circle it
// is a direction from the middle and Out says which edge.
type overlayCorner struct{ Piece, X, Y, Out float32 }

const (
	overlayShape = iota
	overlayGlyph
	overlayRing
	overlayFrame
	overlayFill

	overlaySegments = 24  // of the circle
	overlayRingPx   = 1.5 // its width
)

// overlayMesh is what every unit is drawn from, in the order of its pieces.
func overlayMesh() (corners []overlayCorner, index []uint16) {
	quad := func(a, b, c, d uint16) { index = append(index, a, b, c, a, c, d) }
	for piece := range overlayFill + 1 {
		n := uint16(len(corners))
		p := float32(piece)
		if piece != overlayRing {
			corners = append(corners, overlayCorner{p, 0, 0, 0}, overlayCorner{p, 0, 1, 0}, overlayCorner{p, 1, 1, 0}, overlayCorner{p, 1, 0, 0})
			quad(n, n+1, n+2, n+3)
			continue
		}
		for i := range overlaySegments + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / overlaySegments)
			corners = append(corners, overlayCorner{p, float32(cos), float32(sin), 0}, overlayCorner{p, float32(cos), float32(sin), 1})
		}
		for i := range uint16(overlaySegments) {
			k := n + 2*i
			quad(k+1, k, k+2, k+3)
		}
	}
	return corners, index
}

const overlayVS = `#version 330
layout(location = 0) in vec4 corner; // overlayCorner
layout(location = 1) in vec4 icon;   // overlayUnit: x, y, size, cell
layout(location = 2) in vec4 bar;    // ring, bar x, y, w
layout(location = 3) in vec2 more;   // bar h, filled w
layout(location = 4) in vec4 tint;
layout(location = 5) in vec4 frame;
layout(location = 6) in vec4 fill;
uniform mat4 mvp;
uniform float cells; // icons in the atlas
out vec2 uv;
out vec4 color;
flat out float plain;
void main() {
    int piece = int(corner.x + 0.5);
    vec2 at = icon.xy;
    uv = vec2(0.0);
    plain = 1.0;
    color = vec4(0.0);
    if (piece <= 1) {
        at += (corner.yz - 0.5) * icon.z;
        uv = vec2((2.0*icon.w + float(piece) + corner.y) / (2.0*cells), 1.0 - corner.z);
        plain = 0.0;
        color = piece == 0 ? tint : vec4(1.0, 1.0, 1.0, tint.a);
    } else if (piece == 2) {
        if (bar.x > 0.0) at += corner.yz * (bar.x + corner.w*RINGPX);
        color = RINGCOLOR;
    } else if (piece == 3) {
        if (more.x > 0.0) at = bar.yz - 1.0 + corner.yz * (vec2(bar.w, more.x) + 2.0);
        color = frame;
    } else {
        if (more.x > 0.0) at = bar.yz + corner.yz * vec2(more.y, more.x);
        color = fill;
    }
    gl_Position = mvp * vec4(at, -0.5, 1.0);
}
`

const overlayFS = `#version 330
in vec2 uv;
in vec4 color;
flat in float plain;
uniform sampler2D texture0;
out vec4 finalColor;
void main() {
    vec4 t = texture(texture0, uv, -0.5); // a little sharper, for marks at 12 to 16 pixels
    finalColor = (plain > 0.5 ? vec4(1.0) : t) * color;
}
`

// overlaySource is overlayVS with the circle's look filled in.
func overlaySource() string {
	c := selectColor
	return strings.NewReplacer("RINGPX", glf(overlayRingPx),
		"RINGCOLOR", fmt.Sprintf("vec4(%d.0, %d.0, %d.0, %d.0) / 255.0", c.R, c.G, c.B, c.A)).Replace(overlayVS)
}

// overlayBatch gathers a frame's overlayUnits and draws them.
type overlayBatch struct {
	units      []overlayUnit
	shader     rl.Shader
	mvp, cells int32
	vao, mesh  uint32
	order, vbo uint32
	indices    int32
}

func (b *overlayBatch) reset() { b.units = b.units[:0] }

func (b *overlayBatch) add(u overlayUnit) { b.units = append(b.units, u) }

func (b *overlayBatch) load() {
	b.shader = rl.LoadShaderFromMemory(overlaySource(), overlayFS)
	b.mvp, b.cells = rl.GetShaderLocation(b.shader, "mvp"), rl.GetShaderLocation(b.shader, "cells")
	corners, index := overlayMesh()
	b.indices = int32(len(index))
	b.vao = rl.LoadVertexArray()
	rl.EnableVertexArray(b.vao)
	b.mesh = rl.LoadVertexBuffer(corners, false)
	rl.SetVertexAttribute(0, 4, rl.Float, false, 16, 0)
	rl.EnableVertexAttribute(0)
	b.order = rl.LoadVertexBufferElement(index, false)
	for at := uint32(1); at <= 6; at++ {
		rl.EnableVertexAttribute(at)
		rl.SetVertexAttributeDivisor(at, 1)
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
}

// draw draws the units over the picture so far, with icons from atlas, outside
// BeginMode3D.
func (b *overlayBatch) draw(atlas rl.Texture2D) {
	if len(b.units) == 0 {
		return
	}
	if b.vao == 0 {
		b.load()
	}
	rl.DrawRenderBatchActive() // what was drawn before lies under it
	rl.EnableShader(b.shader.ID)
	rl.SetUniformMatrix(b.mvp, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	rl.SetUniform(b.cells, []float32{float32(atlas.Width) / (2 * stratCell)}, int32(rl.ShaderUniformFloat), 1)
	rl.ActiveTextureSlot(0)
	rl.EnableTexture(atlas.ID)
	rl.EnableVertexArray(b.vao)
	if b.vbo != 0 { // a new buffer, as in instBatch.upload
		rl.UnloadVertexBuffer(b.vbo)
	}
	b.vbo = rl.LoadVertexBuffer(b.units, true)
	const size = int32(unsafe.Sizeof(overlayUnit{}))
	for i, floats := range [3]int32{4, 4, 2} {
		rl.SetVertexAttribute(uint32(1+i), floats, rl.Float, false, size, int32(16*i))
	}
	for i := range int32(3) {
		rl.SetVertexAttribute(uint32(4+i), 4, rl.UnsignedByte, true, size, 40+4*i)
	}
	rl.DrawVertexArrayElementsInstanced(0, b.indices, nil, int32(len(b.units)))
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.DisableTexture()
	rl.DisableShader()
}

func (b *overlayBatch) unload() {
	if b.vao == 0 {
		return
	}
	rl.UnloadShader(b.shader)
	rl.UnloadVertexArray(b.vao)
	for _, v := range []uint32{b.mesh, b.order, b.vbo} {
		rl.UnloadVertexBuffer(v)
	}
	*b = overlayBatch{units: b.units[:0]}
}
