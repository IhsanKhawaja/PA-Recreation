package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Build-queue holograms (V3): while a builder is selected, every structure
// in its order queue that is not under construction yet is drawn at its
// placement as a translucent green copy of the real model (V5's model, all
// parts one tint, instanced in holoBatch), and a line on the terrain joins builder -> current
// construction -> next hologram -> ... in build order. Holding Shift shows
// the queues of every own builder.
//
// Everything comes from the snapshot's OrderQueue each frame, so a build
// that starts turns from hologram into the normal construction visual, and
// a cancelled one disappears, with no client state.
//
// The arcs use their own small sampler (queueArc) on top of V1's
// projectPoint. V2's order lines (orderlines.go) need the same thing; the
// two can be unified once both are on main.

var (
	holoColor = rl.NewColor(90, 255, 140, 255) // hologram tint (alpha is holoAlpha)
	// holoAlpha is the hologram opacity: about 43%.
	holoAlpha      uint8 = 110
	queueLineColor       = rl.NewColor(60, 210, 100, 210)
)

const (
	queueLinePx   = 2.0  // line width on screen, about
	queueLineMinW = 0.35 // never thinner than this, planet units
	holoEmissive  = 0.5  // how much holograms ignore the sun
	queueArcStep  = 2.0  // max spacing between arc samples, planet units
	queueArcMax   = 256  // max samples per arc
	// siteMatchDist is how close (planet units) an unfinished own structure
	// of the same def must be to a build order's Pos to count as that
	// order's construction site when the order carries no Target.
	siteMatchDist = 1.0
)

// queueItem is one build order of a builder's queue, in build order.
type queueItem struct {
	def       protocol.DefID
	body      protocol.BodyID
	pos       mathx.Vec3 // planet-local, on the ground
	facing    mathx.Vec3 // planet-local heading (may be zero)
	hologram  bool       // not started: draw a hologram (false = it is a construction site, drawn as a unit)
	orderSlot int        // index in OrderQueue
}

// buildQueueItems returns u's build orders front to back. An order whose
// structure is already under construction is kept (the line goes through
// it) with hologram false. It counts as started when:
//   - its Target (the placed site) is a unit in units, or
//   - an unfinished structure of u's owner with the same def stands at Pos.
//
// u.Building alone is not used: a builder assisting something else (G6)
// has Building set while its first queued plant has not started.
//
// units must be sorted by ID (snapshots are).
func buildQueueItems(u protocol.UnitState, units []protocol.UnitState) []queueItem {
	var out []queueItem
	for i, o := range u.OrderQueue {
		if o.Kind != protocol.OrderBuild || o.Def == "" {
			continue
		}
		it := queueItem{def: o.Def, body: o.Body, pos: o.Pos, facing: o.Facing, orderSlot: i}
		it.hologram = !siteStarted(u, o, units)
		out = append(out, it)
	}
	return out
}

// siteStarted reports whether build order o (OrderQueue[slot] of u) already
// has a construction site (see buildQueueItems).
func siteStarted(u protocol.UnitState, o protocol.OrderState, units []protocol.UnitState) bool {
	if o.Target != 0 {
		if _, ok := slices.BinarySearchFunc(units, o.Target, func(v protocol.UnitState, id protocol.EntityID) int {
			return cmpID(v.ID, id)
		}); ok {
			return true
		}
	}
	for i := range units {
		v := &units[i]
		if v.Owner == u.Owner && v.Def == o.Def && v.Built < 1 && v.Body == o.Body && v.Pos.Dist(o.Pos) <= siteMatchDist {
			return true
		}
	}
	return false
}

func cmpID(a, b protocol.EntityID) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// queueShown reports whether u's build queue is drawn: u is the local
// player's, has orders, and is selected (or showAll, Shift held).
func queueShown(u protocol.UnitState, sel selection, showAll bool, me protocol.PlayerID) bool {
	if u.Owner != me || len(u.OrderQueue) == 0 {
		return false
	}
	return showAll || sel.has(u.ID)
}

// queueChain is the polyline of a builder's queue: its own planet-local
// position, then every item's position in build order. Items on another
// body than the builder's end the chain (no line crosses space).
func queueChain(builderPos mathx.Vec3, builderBody protocol.BodyID, items []queueItem) []mathx.Vec3 {
	if len(items) == 0 {
		return nil
	}
	pts := []mathx.Vec3{builderPos}
	for _, it := range items {
		if it.body != builderBody {
			break
		}
		pts = append(pts, it.pos)
	}
	if len(pts) < 2 {
		return nil
	}
	return pts
}

// queueArc appends to dst the great-circle arc from planet-local a to b
// (both included), sampled at most step apart along the surface and
// projected onto the terrain with projectPoint. Without terrain (surf nil)
// the radius is interpolated between the ends.
func queueArc(dst []mathx.Vec3, surf surfaceFunc, a, b mathx.Vec3, step float64) []mathx.Vec3 {
	ra, rb := a.Len(), b.Len()
	if ra < 1e-9 || rb < 1e-9 {
		return append(dst, a, b)
	}
	da, db := a.Scale(1/ra), b.Scale(1/rb)
	n := int(math.Ceil(da.AngleTo(db) * math.Max(ra, rb) / step))
	n = min(max(n, 1), queueArcMax)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p := da.Slerp(db, t).Scale(ra + (rb-ra)*t)
		dst = append(dst, projectPoint(surf, p))
	}
	return dst
}

// polyline adds a flat ribbon of the given width along pts (planet-local,
// offset by origin) to the batch. Each segment is a quad facing up (the
// radial direction at its start).
func (b *decalBatch) polyline(origin mathx.Vec3, pts []mathx.Vec3, width float64, col rl.Color) {
	for i := 0; i+1 < len(pts); i++ {
		p, q := pts[i], pts[i+1]
		side := q.Sub(p).Cross(p.Norm())
		if side.LenSq() < 1e-18 {
			continue
		}
		side = side.Norm().Scale(width / 2)
		p0, p1 := origin.Add(p.Sub(side)), origin.Add(p.Add(side))
		q0, q1 := origin.Add(q.Sub(side)), origin.Add(q.Add(side))
		b.verts = append(b.verts, p0, p1, q1, p0, q1, q0)
		for range 6 {
			b.cols = append(b.cols, col)
		}
	}
}

// holoBatch collects hologram parts for one frame, instanced: every part of
// every hologram takes the same tint, so one bucket per primitive mesh is
// enough, and a frame costs at most numMeshKinds draw calls however many
// holograms are shown (the same scheme as unitRenderer's buckets).
type holoBatch struct {
	buckets [numMeshKinds][]rl.Matrix
}

func (h *holoBatch) reset() {
	for i := range h.buckets {
		h.buckets[i] = h.buckets[i][:0]
	}
}

// add queues every part of m placed by frame (unit frame -> world).
func (h *holoBatch) add(m *model, frame affine) {
	for i, p := range m.parts {
		h.buckets[p.mesh] = append(h.buckets[p.mesh], toMatrix(frame.then(m.local[i])))
	}
}

// drawCalls is how many instanced draws flush will issue.
func (h *holoBatch) drawCalls() int {
	n := 0
	for _, b := range h.buckets {
		if len(b) > 0 {
			n++
		}
	}
	return n
}

// flush draws every queued part translucent and half emissive, with depth
// writes off, so holograms never hide what is behind them. Call it after
// every opaque pass.
func (h *holoBatch) flush(r *unitRenderer) {
	col := holoColor
	col.A = holoAlpha
	h.flushTint(r, col, holoEmissive) // half-lit: reads as projected light, not a green unit
}

// flushTint is flush with every part in col (alpha included) and the given
// emissive amount. G8 ghosts use it with a faded team color.
func (h *holoBatch) flushTint(r *unitRenderer, col rl.Color, emissive float32) {
	if h.drawCalls() == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	r.light.setEmissive(emissive)
	for m, mats := range h.buckets {
		if len(mats) > 0 {
			r.drawBucket(meshKind(m), col, mats)
		}
	}
	r.light.setEmissive(0)
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// queueDecals, queueHolos and queueArcPts are reused every frame by drawBuildQueues.
var (
	queueDecals decalBatch
	queueHolos  holoBatch
	queueArcPts []mathx.Vec3
)

// holoKey identifies one hologram, so a site queued by several selected
// builders is drawn once (twice would double its opacity).
type holoKey struct {
	def  protocol.DefID
	body protocol.BodyID
	pos  mathx.Vec3
}

// defFrames is this frame's holograms of one def: a line is one model many times.
type defFrames struct {
	def    protocol.DefID
	frames []affine
}

var queueFrames []defFrames

// drawBuildQueues draws the build-queue lines and holograms of the shown
// builders (queueShown). Call it inside BeginMode3D after every opaque
// pass: holograms are drawn with depth writes off, so they never hide what
// is behind them.
func (a *App) drawBuildQueues(alpha float64) {
	mode := a.settings.Gameplay.BuildPreviews
	showAll := mode == showAlways || mode == showSelected && shiftDown()
	if mode == showNever || len(a.input.sel) == 0 && !showAll {
		return
	}
	b := &queueDecals
	b.reset()
	cam := a.camView().Pos
	hb := &queueHolos
	hb.reset()
	for i := range queueFrames {
		queueFrames[i].frames = queueFrames[i].frames[:0]
	}
	var seen map[holoKey]bool
	for i := range a.units {
		v := &a.units[i]
		if v.state.Body == 0 || !queueShown(v.state, a.input.sel, showAll, localPlayer) {
			continue
		}
		items := buildQueueItems(v.state, a.curr.Units)
		if len(items) == 0 {
			continue
		}
		origin := a.bodyPos(v.state.Body, alpha)
		surf := a.surfaceOf(v.state.Body)
		chain := queueChain(v.ground.Sub(origin), v.state.Body, items)
		w := decalWidth(cam.Dist(v.ground), queueLinePx, queueLineMinW)
		for k := 0; k+1 < len(chain); k++ {
			queueArcPts = queueArc(queueArcPts[:0], surf, chain[k], chain[k+1], queueArcStep)
			b.polyline(origin, queueArcPts, w, queueLineColor)
		}
		for _, it := range items {
			if !it.hologram {
				continue
			}
			key := holoKey{it.def, it.body, it.pos}
			if seen[key] {
				continue
			}
			if seen == nil {
				seen = map[holoKey]bool{}
			}
			seen[key] = true
			info := a.catalog[it.def]
			r := info.Radius
			if r <= 0 {
				r = fallbackRadius
			}
			ground := a.bodyPos(it.body, alpha).Add(a.siteLocal(it.body, info, it.pos))
			frame := modelFrame(ground, it.pos.Norm(), it.facing, r, 1)
			i := slices.IndexFunc(queueFrames, func(d defFrames) bool { return d.def == it.def })
			if i < 0 {
				i, queueFrames = len(queueFrames), append(queueFrames, defFrames{def: it.def})
			}
			queueFrames[i].frames = append(queueFrames[i].frames, frame)
		}
	}
	b.draw(cam)
	for _, d := range queueFrames {
		if len(d.frames) == 0 || a.lookOn() && a.look.drawMany(d.def, a.catalog[d.def].Chassis, d.frames, holoColor, true) {
			continue
		}
		for _, f := range d.frames {
			hb.add(modelOf(d.def, a.catalog[d.def].Chassis), f)
		}
	}
	hb.flush(a.unitR)
}
