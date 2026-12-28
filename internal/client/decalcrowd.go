package client

import (
	"math"
	"runtime"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The marks of a selected army: a ring under each unit, a line to where it is
// going and a marker there. Every point of them lies on the ground, and
// finding it there takes time, so for a thousand units
//   - what is small on screen gets fewer points (decalPointsAt, arcStepAt);
//   - the work is shared out over the processor's cores (decalCrowd).

// decalItem is one ring, line or pool of light. On a body (pm set) from and to are
// planet-local; a ring without one is flat, around from and square to to.
type decalItem struct {
	pm       *planetMesh
	origin   mathx.Vec3 // the body's center
	from, to mathx.Vec3
	radius   float64 // of a ring
	n        int     // samples of a ring
	step     float64 // of a line, between samples; 0 for a ring
	width    float64
	light    float64 // of a pool, its strength; 0 for the others
	col      rl.Color
}

// decalCrowd collects a frame's items and draws them in the order given.
type decalCrowd struct {
	items []decalItem
	parts []decalBatch
}

const (
	decalChunk    = 24 // items worth a goroutine
	decalMaxParts = 8  // each is one draw call
	// decalPx is one pixel at distance 1 in a window 700 pixels high, as in
	// decalWidth. A higher one shows more, in finer pixels.
	decalPx = 0.0012
	// decalSidePx and arcStepPx are how long a ring's sides and a line's
	// pieces may be on screen. A side of 5 pixels strays a third of a pixel
	// from the true circle, and both sag less over a crease in the ground
	// than decalDepthBias makes up for.
	decalSidePx = 5
	arcStepPx   = 6
)

// decalPointsAt is decalPoints for a circle seen from distance d: no more
// points than can be told apart on screen.
func decalPointsAt(r float64, n int, d float64) int {
	sides := int(math.Ceil(2 * math.Pi * r / (max(d, 1) * decalPx * decalSidePx)))
	return min(decalPoints(r, n), max(sides, decalMinPoints))
}

// arcStepAt is the spacing of a line's samples seen from distance d.
func arcStepAt(d float64) float64 { return max(orderArcStep, d*decalPx*arcStepPx) }

func (c *decalCrowd) reset()           { c.items = c.items[:0] }
func (c *decalCrowd) add(it decalItem) { c.items = append(c.items, it) }

// build turns the items into triangles, packed for drawing, a stretch of
// them per part and in order.
func (c *decalCrowd) build(cam mathx.Vec3) []decalBatch {
	n := min((len(c.items)+decalChunk-1)/decalChunk, runtime.GOMAXPROCS(0), decalMaxParts)
	for len(c.parts) < n {
		c.parts = append(c.parts, decalBatch{})
	}
	parts := c.parts[:n]
	var wg sync.WaitGroup
	for k := range parts {
		items := c.items[k*len(c.items)/n : (k+1)*len(c.items)/n]
		b := &parts[k]
		if k == n-1 {
			b.fill(items, cam)
			break
		}
		wg.Go(func() { b.fill(items, cam) })
	}
	wg.Wait()
	return parts
}

// fill builds the items into dst. It works on a copy of dst, because its
// neighbors in decalCrowd.parts belong to other cores.
func (dst *decalBatch) fill(items []decalItem, cam mathx.Vec3) {
	b := *dst
	defer func() { *dst = b }()
	b.reset()
	hint := int32(-1)
	var pm *planetMesh
	surf := func(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) { return pm.surfaceNear(dir, &hint) }
	for i := range items {
		it := &items[i]
		if it.pm != pm {
			pm, hint = it.pm, -1
		}
		switch {
		case it.light > 0:
			b.pool(surf, it.origin, it.from, it.radius, it.n, [3]uint8{it.col.R, it.col.G, it.col.B}, it.light)
		case it.step > 0 && pm != nil:
			b.arcEvery(surf, it.origin, it.from, it.to, it.width, it.step, it.col)
		case it.step > 0:
			b.arcEvery(nil, it.origin, it.from, it.to, it.width, it.step, it.col)
		case pm != nil:
			b.ringOf(surf, it.origin, it.from, it.radius, it.width, it.n, it.col)
		default:
			b.flatRingOf(it.from, it.to, it.radius, it.width, it.n, it.col)
		}
	}
	b.pack(cam)
}

// draw renders the crowd from camera position cam (inside BeginMode3D).
func (c *decalCrowd) draw(cam mathx.Vec3) {
	if len(c.items) == 0 {
		return
	}
	parts := c.build(cam)
	rl.DrawRenderBatchActive()
	for i := range parts {
		if !fastDraw {
			parts[i].draw(cam)
		} else if len(parts[i].verts) > 0 {
			parts[i].drawPacked()
		}
	}
}
