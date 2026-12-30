package client

import (
	"math"
	"runtime"
	"slices"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The marks of a selected army: a ring under each unit, a line to where it is
// going and a marker there. Every point of them lies on the ground, and
// finding it there takes time, so for a thousand units
//   - what is small on screen gets fewer points (decalPointsAt, arcStepAt);
//   - the work is shared out over the processor's cores (decalCrowd), while the
//     frame's units are being drawn (marks.go);
//   - all of it goes to the graphics card as one buffer (stripBuffer). Making
//     a mesh for each stretch of it cost the Mac more than the drawing.

// decalItem is one ring, line, outline or pool of light. On a body (pm set) from and to are
// planet-local; a ring without one is flat, around from and square to to.
type decalItem struct {
	pm       *planetMesh
	origin   mathx.Vec3 // the body's center
	from, to mathx.Vec3
	radius   float64 // of a ring
	n        int     // samples of a ring, pieces of a line (set by pairs)
	step     float64 // of a line, between samples; 0 for a ring
	width    float64
	light    float64         // of a pool, its strength; 0 for the others
	segs     [][2]mathx.Vec3 // of an outline: straight pieces, planet-local, already on the ground
	col      rl.Color
}

// decalVert is a corner as the graphics card reads it.
type decalVert struct {
	X, Y, Z float32
	Col     rl.Color
}

// decalCrowd collects a frame's items and draws them in the order given. The
// items become strips, which are pairs of corners with a piece between each
// pair and the next. Every strip starts and ends with a pair in one place, so
// all of them together are one long strip and nothing shows between them.
type decalCrowd struct {
	items []decalItem
	cuts  []int // items before which a part of its own starts (cut)
	at    []int // where in verts each item starts, and the last one ends
	verts []decalVert
	buf   stripBuffer
	parts []stripMaker
}

const (
	decalChunk    = 24 // items worth a goroutine
	decalMaxParts = 8
	// decalPx is one pixel at distance 1 in a window 700 pixels high, as in
	// decalWidth. A higher one shows more, in finer pixels.
	decalPx = 0.0012
	// decalSidePx and arcStepPx are how long a ring's sides and a line's
	// pieces may be on screen. A side of 5 pixels strays a third of a pixel
	// from the true circle, and both sag less over a crease in the ground
	// than decalDepthBias makes up for.
	decalSidePx = 5
	arcStepPx   = 6
	// stripEnds is how many pairs a strip has besides its own.
	stripEnds = 2
	// outlineRun is how many pieces of an outline make an item.
	outlineRun = 64
)

// decalPointsAt is decalPoints for a circle seen from distance d: no more
// points than can be told apart on screen.
func decalPointsAt(r float64, n int, d float64) int {
	sides := int(math.Ceil(2 * math.Pi * r / (max(d, 1) * decalPx * decalSidePx)))
	return min(decalPoints(r, n), max(sides, decalMinPoints))
}

// arcStepAt is the spacing of a line's samples seen from distance d.
func arcStepAt(d float64) float64 { return max(orderArcStep, d*decalPx*arcStepPx) }

func (c *decalCrowd) reset()           { c.items, c.cuts = c.items[:0], c.cuts[:0] }
func (c *decalCrowd) add(it decalItem) { c.items = append(c.items, it) }

// cut starts a new part: what is added from here on is drawn by the next
// drawPart.
func (c *decalCrowd) cut() { c.cuts = append(c.cuts, len(c.items)) }

// outline adds straight pieces along the ground.
func (c *decalCrowd) outline(origin mathx.Vec3, segs [][2]mathx.Vec3, width float64, col rl.Color) {
	for run := range slices.Chunk(segs, outlineRun) {
		c.add(decalItem{origin: origin, segs: run, width: width, col: col})
	}
}

// pairs is how many pairs of corners the item takes. For a line it also works
// out the pieces.
func (it *decalItem) pairs() int {
	switch {
	case it.segs != nil:
		return len(it.segs) * (2 + stripEnds)
	case it.light > 0:
		return lightRings * (it.n + 1 + stripEnds)
	case it.step > 0:
		it.n = arcPieces(it.from, it.to, it.step)
	}
	return it.n + 1 + stripEnds
}

// build turns the items into strips, for a camera at cam. It draws nothing,
// so it may run on any goroutine.
func (c *decalCrowd) build(cam mathx.Vec3) {
	c.at = append(c.at[:0], 0)
	total := 0
	for i := range c.items {
		total += 2 * c.items[i].pairs()
		c.at = append(c.at, total)
	}
	if cap(c.verts) < total {
		c.verts = make([]decalVert, total+total/4)
	}
	c.verts = c.verts[:total]
	n := min((len(c.items)+decalChunk-1)/decalChunk, runtime.GOMAXPROCS(0), decalMaxParts)
	for len(c.parts) < n {
		c.parts = append(c.parts, stripMaker{walk: new(groundWalk)})
	}
	var wg sync.WaitGroup
	for k := range n {
		from, to := k*len(c.items)/n, (k+1)*len(c.items)/n
		m := &c.parts[k]
		m.out, m.cam = c.verts[c.at[from]:c.at[to]:c.at[to]], cam
		if k == n-1 {
			m.fill(c.items[from:to])
			break
		}
		wg.Go(func() { m.fill(c.items[from:to]) })
	}
	wg.Wait()
}

// stripMaker writes the strips of a stretch of items into out.
type stripMaker struct {
	out  []decalVert
	cam  mathx.Vec3
	l, r []mathx.Vec3 // scratch: the two edges of a strip
	walk *groundWalk
}

// fill writes the items. It works on a copy of dst, because its neighbors in
// decalCrowd.parts belong to other cores.
func (dst *stripMaker) fill(items []decalItem) {
	m := *dst
	defer func() { *dst = m }()
	ground := m.walk
	ground.on(nil) // the bodies may be others than last time
	onGround := surfaceFunc(ground.at)
	for i := range items {
		it := &items[i]
		if it.pm != ground.pm {
			ground.on(it.pm)
		}
		surf := onGround
		if it.pm == nil {
			surf = nil
		}
		switch {
		case it.segs != nil:
			m.pieces(it)
		case it.light > 0:
			m.pool(it)
		case it.step > 0:
			m.arc(surf, it)
		case it.pm != nil:
			m.l, m.r = ground.rings(m.l[:0], m.r[:0], it.from, max(it.radius-it.width/2, 0), it.radius+it.width/2, it.n)
			m.ring(it.origin, it.col, it.col)
		default:
			m.l = circleInto(m.l[:0], it.from, it.to, max(it.radius-it.width/2, 0), it.n)
			m.r = circleInto(m.r[:0], it.from, it.to, it.radius+it.width/2, it.n)
			m.ring(mathx.Vec3{}, it.col, it.col)
		}
	}
}

// vert is the corner at world point p, pulled toward the camera (decalDepthBias).
func (m *stripMaker) vert(p mathx.Vec3, col rl.Color) decalVert {
	toCam := m.cam.Sub(p)
	if d := toCam.Len(); d > 1e-9 {
		p = p.Add(toCam.Scale(min(decalDepthBias(d), d*0.5) / d))
	}
	return decalVert{float32(p.X), float32(p.Y), float32(p.Z), col}
}

// strip writes n pairs, which at gives, and the strip's ends.
func (m *stripMaker) strip(n int, at func(i int) (l, r decalVert)) {
	out := m.out[:2*(n+stripEnds)]
	m.out = m.out[len(out):]
	for i := range n {
		out[2*i+2], out[2*i+3] = at(i)
	}
	out[0], out[1] = out[2], out[2]
	last := out[2*n+1]
	out[2*n+2], out[2*n+3] = last, last
}

// ring closes the edges m.l and m.r, moved by origin, into a ring.
func (m *stripMaker) ring(origin mathx.Vec3, in, out rl.Color) {
	k := len(m.r)
	var l0, r0 decalVert
	m.strip(k+1, func(i int) (l, r decalVert) {
		if i == k {
			return l0, r0
		}
		l, r = m.vert(origin.Add(m.l[i]), in), m.vert(origin.Add(m.r[i]), out)
		if i == 0 {
			l0, r0 = l, r
		}
		return l, r
	})
}

// arc writes a line along the ground.
func (m *stripMaker) arc(surf surfaceFunc, it *decalItem) {
	m.l = arcPointsN(m.l[:0], surf, it.from, it.to, it.n)
	m.strip(it.n+1, func(i int) (l, r decalVert) {
		side := arcSide(m.l, i, it.width/2)
		return m.vert(it.origin.Add(m.l[i].Sub(side)), it.col), m.vert(it.origin.Add(m.l[i].Add(side)), it.col)
	})
}

// pieces writes the straight pieces of an outline.
func (m *stripMaker) pieces(it *decalItem) {
	for _, s := range it.segs {
		d := s[1].Sub(s[0])
		var side, ext mathx.Vec3
		if l := d.Len(); l >= 1e-9 {
			dir := d.Scale(1 / l)
			side = dir.Cross(s[0].Add(s[1]).Norm()).Scale(it.width / 2)
			ext = dir.Scale(it.width / 2) // overlap the joints so corners stay closed
		}
		p := [2]mathx.Vec3{it.origin.Add(s[0]).Sub(ext), it.origin.Add(s[1]).Add(ext)}
		m.strip(2, func(i int) (l, r decalVert) {
			return m.vert(p[i].Sub(side), it.col), m.vert(p[i].Add(side), it.col)
		})
	}
}

// pool writes a radial gradient, strongest at the center and 0 at the rim, as
// lightRings rings one around the other.
func (m *stripMaker) pool(it *decalItem) {
	col := func(k int) rl.Color {
		return rl.NewColor(it.col.R, it.col.G, it.col.B, uint8(255*it.light*lightFalloff(float64(k)/lightRings)))
	}
	c := projectPoint(m.walk.at, it.from)
	m.l = m.l[:0]
	for range it.n {
		m.l = append(m.l, c)
	}
	for k := 1; k <= lightRings; k++ {
		m.r = m.walk.ring(m.r[:0], it.from, it.radius*float64(k)/lightRings, it.n)
		m.ring(it.origin, col(k-1), col(k))
		m.l, m.r = m.r, m.l
	}
}

// draw renders the crowd from camera position cam (inside BeginMode3D).
func (c *decalCrowd) draw(cam mathx.Vec3) {
	if len(c.items) == 0 {
		return
	}
	c.build(cam)
	c.upload()
	c.drawPart(0)
}

func (c *decalCrowd) upload() { c.buf.upload(c.verts) }

// drawPart renders what lies between two cuts, built and uploaded before.
func (c *decalCrowd) drawPart(k int) {
	from, to := 0, len(c.items)
	if k > 0 {
		from = c.cuts[k-1]
	}
	if k < len(c.cuts) {
		to = c.cuts[k]
	}
	if from < to {
		c.buf.draw(c.at[from], c.at[to])
	}
}

// stripBuffer holds strips on the graphics card. The corners are new every
// frame; how they make triangles never changes.
type stripBuffer struct {
	vao, vbo, order uint32
}

const (
	stripPairs = 1 << 15 // the most that 16-bit indices reach
	stripVert  = 16      // bytes of a decalVert
)

var stripIndex uint16 // DrawMesh only asks whether there are indices

// stripOrder is two triangles between each pair and the next.
func stripOrder(pairs int) []uint16 {
	out := make([]uint16, 0, 6*(pairs-1))
	for i := range pairs - 1 {
		k := uint16(2 * i)
		out = append(out, k, k+1, k+3, k, k+3, k+2)
	}
	return out
}

func (b *stripBuffer) upload(verts []decalVert) {
	if len(verts) == 0 {
		return
	}
	if b.vao == 0 {
		b.vao = rl.LoadVertexArray()
		rl.EnableVertexArray(b.vao)
		b.order = rl.LoadVertexBufferElement(stripOrder(stripPairs), false)
		rl.EnableVertexAttribute(0) // position
		rl.EnableVertexAttribute(3) // color
		rl.DisableVertexArray()
	}
	// A new buffer, as in instBatch.upload.
	if b.vbo != 0 {
		rl.UnloadVertexBuffer(b.vbo)
	}
	b.vbo = rl.LoadVertexBuffer(verts, true)
	rl.DisableVertexBuffer()
}

// draw renders the corners from to to, inside BeginMode3D.
func (b *stripBuffer) draw(from, to int) {
	if decalMat.Maps == nil {
		decalMat = rl.LoadMaterialDefault()
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	for from+2 < to {
		n := min(to-from, 2*stripPairs)
		rl.EnableVertexArray(b.vao)
		rl.EnableVertexBuffer(b.vbo)
		rl.SetVertexAttribute(0, 3, rl.Float, false, stripVert, int32(from)*stripVert)
		rl.SetVertexAttribute(3, 4, rl.UnsignedByte, true, stripVert, int32(from)*stripVert+12)
		rl.DrawMesh(rl.Mesh{VaoID: b.vao, VertexCount: int32(n), TriangleCount: int32(n - 2), Indices: &stripIndex}, decalMat, rl.MatrixIdentity())
		from += n - 2 // the last pair starts the next piece
	}
	rl.DisableVertexBuffer()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
