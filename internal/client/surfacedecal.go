package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Surface decals (V1): circles and ribbons painted onto a body's terrain.
// Selection rings use them now; order markers (V2) and build holograms (V3)
// are meant to reuse projectCircle / projectRibbon and decalBatch.
//
// How a decal stays visible without floating:
//   - every point is projected onto the exact rendered terrain (the planar
//     triangle of the mesh it lies on, not an interpolated height), then lifted
//     decalLift along that triangle's normal;
//   - circles are sampled densely enough (decalStep) that a chord crossing a
//     mesh crease sags far less than the depth bias below;
//   - when drawn, each vertex is pulled toward the camera along its view ray
//     (decalDepthBias). That changes only its depth, not where it lands on
//     screen, so the decal looks painted on yet wins the depth test against the
//     terrain under it at any zoom. Depth writes are off, so overlapping decals
//     never fight each other.

// surfaceFunc projects a planet-local direction onto a body's visible
// surface: it returns the planet-local surface point along dir and the
// surface normal there. ok is false when the body has no terrain.
type surfaceFunc func(dir mathx.Vec3) (point, normal mathx.Vec3, ok bool)

const (
	decalLift      = 0.15 // along the surface normal, planet units
	decalStep      = 1.0  // max spacing between circle samples, planet units
	decalMinPoints = 12
	decalMaxPoints = 256
)

// decalPoints is how many samples a circle of radius r gets: at least n, and
// enough that no two neighbors are more than decalStep apart.
func decalPoints(r float64, n int) int {
	need := int(math.Ceil(2 * math.Pi * r / decalStep))
	return min(max(n, need, decalMinPoints), decalMaxPoints)
}

// tangentBasis returns two unit vectors spanning the plane perpendicular to up.
func tangentBasis(up mathx.Vec3) (mathx.Vec3, mathx.Vec3) {
	e1 := up.AnyPerp().Norm()
	return e1, up.Cross(e1)
}

// projectCircle returns points of a circle of the given radius around the
// planet-local point center, each projected onto the surface and lifted
// decalLift along its normal. The result is planet-local, closed implicitly
// (the last point connects back to the first). n is a minimum sample count.
// Without terrain (surf reports !ok) a point stays on the tangent plane.
func projectCircle(surf surfaceFunc, center mathx.Vec3, radius float64, n int) []mathx.Vec3 {
	return projectCircleInto(nil, surf, center, radius, decalPoints(radius, n))
}

// projectCircleInto appends exactly n projected circle points to dst.
func projectCircleInto(dst []mathx.Vec3, surf surfaceFunc, center mathx.Vec3, radius float64, n int) []mathx.Vec3 {
	up := center.Norm()
	e1, e2 := tangentBasis(up)
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		dst = append(dst, projectPoint(surf, center.Add(e1.Scale(radius*math.Cos(a))).Add(e2.Scale(radius*math.Sin(a)))))
	}
	return dst
}

// projectPoint moves a planet-local point radially onto the surface, lifted
// decalLift along the surface normal.
func projectPoint(surf surfaceFunc, p mathx.Vec3) mathx.Vec3 {
	if surf == nil {
		return p
	}
	q, nrm, ok := surf(p.Norm())
	if !ok {
		return p
	}
	return q.Add(nrm.Scale(decalLift))
}

// projectRibbon returns the inner and outer edges (same length, paired by
// index) of a ring of the given radius and width, projected like projectCircle.
func projectRibbon(surf surfaceFunc, center mathx.Vec3, radius, width float64, n int) (inner, outer []mathx.Vec3) {
	k := decalPoints(radius+width/2, n)
	inner = projectCircleInto(nil, surf, center, max(radius-width/2, 0), k)
	outer = projectCircleInto(nil, surf, center, radius+width/2, k)
	return inner, outer
}

// surfaceAt is the planet's surfaceFunc: the exact point on the rendered
// mesh (the planar triangle the ray from the center along dir crosses) and
// that triangle's normal. With hex tiles (V6, hextiles.go) it is the drawn
// tile face instead; the triangle path remains for meshes without tiles.
func (pm *planetMesh) surfaceAt(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	if pm == nil {
		return mathx.Vec3{}, mathx.Vec3{}, false
	}
	return pm.surfaceNear(dir, &pm.decalHint)
}

// surfaceNear is surfaceAt with the caller's own hint (the last cell it
// landed near), so several goroutines can ask at once.
func (pm *planetMesh) surfaceNear(dir mathx.Vec3, hint *int32) (mathx.Vec3, mathx.Vec3, bool) {
	if pm.loc == nil {
		return mathx.Vec3{}, mathx.Vec3{}, false
	}
	if pm.tiles != nil {
		p, n, c := pm.tiles.at(dir, *hint)
		*hint = c
		return p, n, true
	}
	t, _ := pm.loc.TriangleFrom(dir, *hint)
	if t < 0 {
		return mathx.Vec3{}, mathx.Vec3{}, false
	}
	tris := pm.terrain.Triangles
	ia, ib, ic := tris[3*t], tris[3*t+1], tris[3*t+2]
	*hint = ia
	return rayTriangle(dir,
		pm.terrain.Cells[ia].Scale(pm.surface[ia]),
		pm.terrain.Cells[ib].Scale(pm.surface[ib]),
		pm.terrain.Cells[ic].Scale(pm.surface[ic]))
}

// rayTriangle intersects the ray from the origin along dir with the plane of
// triangle (a, b, c) and returns the hit point and the plane's outward normal.
func rayTriangle(dir, a, b, c mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	nrm := b.Sub(a).Cross(c.Sub(a))
	den := nrm.Dot(dir)
	if math.Abs(den) < 1e-12 {
		return mathx.Vec3{}, mathx.Vec3{}, false
	}
	s := nrm.Dot(a) / den
	nrm = nrm.Norm()
	if nrm.Dot(a) < 0 {
		nrm = nrm.Scale(-1)
	}
	return dir.Scale(s), nrm, true
}

// surfaceOf returns the surfaceFunc of body id, or nil if it has no terrain.
func (a *App) surfaceOf(id protocol.BodyID) surfaceFunc {
	if pm := a.meshOf(id); pm != nil {
		return pm.surfaceAt
	}
	return nil
}

// meshOf returns body id's mesh, or nil if it has no terrain.
func (a *App) meshOf(id protocol.BodyID) *planetMesh {
	for _, pm := range a.planets {
		if pm.body == id {
			return pm
		}
	}
	return nil
}

// projectCircle is projectCircle on body id (planet-local in, planet-local out).
func (a *App) projectCircle(body protocol.BodyID, center mathx.Vec3, radius float64, n int) []mathx.Vec3 {
	return projectCircle(a.surfaceOf(body), center, radius, n)
}

// decalDepthBias is how far a decal vertex at distance d from the camera is
// pulled toward it: enough to beat depth-buffer precision and crease sag at
// every zoom, small next to real occluders (hills, units).
func decalDepthBias(d float64) float64 { return 0.4 + 0.006*d }

// decalWidth is the ribbon width that reads as about px pixels at distance d.
// Never thinner than minW planet units.
func decalWidth(d, px, minW float64) float64 { return max(minW, d*px*0.0012) }

// decalBatch collects decal triangles (world space) for one frame and draws
// them in a single immediate-mode batch.
type decalBatch struct {
	verts []mathx.Vec3
	cols  []rl.Color
	in    []mathx.Vec3 // scratch for ribbon edges
	out   []mathx.Vec3
	pos   []float32 // scratch for drawBulk
	rgba  []uint8
}

func (b *decalBatch) reset() {
	b.verts, b.cols = b.verts[:0], b.cols[:0]
}

// ring adds a ribbon ring on body surf around planet-local center; origin
// moves planet-local points to world space.
func (b *decalBatch) ring(surf surfaceFunc, origin, center mathx.Vec3, radius, width float64, n int, col rl.Color) {
	b.ringOf(surf, origin, center, radius, width, decalPoints(radius+width/2, n), col)
}

// ringOf is ring with exactly k samples.
func (b *decalBatch) ringOf(surf surfaceFunc, origin, center mathx.Vec3, radius, width float64, k int, col rl.Color) {
	b.in = projectCircleInto(b.in[:0], surf, center, max(radius-width/2, 0), k)
	b.out = projectCircleInto(b.out[:0], surf, center, radius+width/2, k)
	b.strip(origin, col)
}

// flatRing adds an unprojected ribbon ring in the plane perpendicular to up
// around the world-space point center: for units with no ground under them
// (orbital, in transit). It goes in the same batch as the painted rings.
func (b *decalBatch) flatRing(center, up mathx.Vec3, radius, width float64, n int, col rl.Color) {
	b.flatRingOf(center, up, radius, width, decalPoints(radius+width/2, n), col)
}

// flatRingOf is flatRing with exactly k samples.
func (b *decalBatch) flatRingOf(center, up mathx.Vec3, radius, width float64, k int, col rl.Color) {
	b.in = circleInto(b.in[:0], center, up, max(radius-width/2, 0), k)
	b.out = circleInto(b.out[:0], center, up, radius+width/2, k)
	b.strip(mathx.Vec3{}, col)
}

// strip turns the paired closed edges b.in / b.out (offset by origin) into
// ribbon triangles.
func (b *decalBatch) strip(origin mathx.Vec3, col rl.Color) {
	k := len(b.in)
	for i := range k {
		j := (i + 1) % k
		i0, i1 := origin.Add(b.in[i]), origin.Add(b.in[j])
		o0, o1 := origin.Add(b.out[i]), origin.Add(b.out[j])
		b.verts = append(b.verts, i0, o0, o1, i0, o1, i1)
		for range 6 {
			b.cols = append(b.cols, col)
		}
	}
}

// circleInto appends n points of a flat circle around center, perpendicular to up.
func circleInto(dst []mathx.Vec3, center, up mathx.Vec3, radius float64, n int) []mathx.Vec3 {
	e1, e2 := tangentBasis(up.Norm())
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		dst = append(dst, center.Add(e1.Scale(radius*math.Cos(a))).Add(e2.Scale(radius*math.Sin(a))))
	}
	return dst
}

// draw renders the batch from camera position cam (inside BeginMode3D).
func (b *decalBatch) draw(cam mathx.Vec3) {
	if len(b.verts) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	if fastDraw {
		b.drawBulk(cam)
		return
	}
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.Begin(rl.Triangles)
	var last rl.Color
	for i, p := range b.verts {
		toCam := cam.Sub(p)
		d := toCam.Len()
		if d > 1e-9 {
			p = p.Add(toCam.Scale(min(decalDepthBias(d), d*0.5) / d))
		}
		// rlgl keeps the current color, so only send it when it changes
		// (each call is a cgo crossing).
		if c := b.cols[i]; i == 0 || c != last {
			rl.Color4ub(c.R, c.G, c.B, c.A)
			last = c
		}
		rl.Vertex3f(float32(p.X), float32(p.Y), float32(p.Z))
	}
	rl.End()
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// fastDraw (Config.FastDraw) turns on two speed-ups of the look test: decals
// go to the graphics card in one upload instead of two calls per corner, and
// units out of view are skipped (App.cullUnits).
var fastDraw bool

// decalMat is the material of drawBulk; the High look swaps its shader.
var decalMat rl.Material

// drawBulk is draw with a single upload.
func (b *decalBatch) drawBulk(cam mathx.Vec3) {
	b.pack(cam)
	b.drawPacked()
}

// pack readies the batch for drawPacked. It draws nothing, so it may run on
// any goroutine.
func (b *decalBatch) pack(cam mathx.Vec3) {
	b.pos, b.rgba = b.pos[:0], b.rgba[:0]
	for i, p := range b.verts {
		toCam := cam.Sub(p)
		if d := toCam.Len(); d > 1e-9 {
			p = p.Add(toCam.Scale(min(decalDepthBias(d), d*0.5) / d))
		}
		c := b.cols[i]
		b.pos = append(b.pos, float32(p.X), float32(p.Y), float32(p.Z))
		b.rgba = append(b.rgba, c.R, c.G, c.B, c.A)
	}
}

func (b *decalBatch) drawPacked() {
	if decalMat.Maps == nil {
		decalMat = rl.LoadMaterialDefault()
	}
	m := &rl.Mesh{VertexCount: int32(len(b.verts)), TriangleCount: int32(len(b.verts) / 3), Vertices: &b.pos[0], Colors: &b.rgba[0]}
	rl.UploadMesh(m, true)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.DrawMesh(*m, decalMat, rl.MatrixIdentity())
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	rl.UnloadMesh(m)
}

// selectionDecals is reused every frame by drawSelectionRings (the client
// draws from one thread only).
var selectionDecals decalCrowd

const (
	selectRingScale = 1.3 // ring radius / def footprint radius, units
	// Structures are boxes and cylinders as wide as their footprint: a
	// bigger margin keeps box corners (√2 × radius) inside the ring.
	selectRingStructScale = 1.5
	selectRingPx          = 2.5 // ring width on screen, about
	selectRingMinW        = 0.6 // never thinner than this, planet units
	selectRingN           = 40  // minimum samples per ring
	fallbackRadius        = 5.0 // footprint for defs without a radius
)

// selectRingRadius is the selection ring radius for a def: its footprint
// radius times a margin.
func selectRingRadius(d protocol.DefInfo) float64 {
	r := d.Radius
	if r <= 0 {
		r = fallbackRadius
	}
	if d.Kind == protocol.DefStructure {
		return r * selectRingStructScale
	}
	return r * selectRingScale
}

// paintedRing reports whether a selected unit's ring is painted on the
// terrain. Units in transit (body 0) and orbital units have no ground under
// them, and neither does a body without terrain (hasSurface false): those get
// a flat ring around the unit instead.
func paintedRing(body protocol.BodyID, layer protocol.Layer, hasSurface bool) bool {
	return body != 0 && layer != protocol.LayerOrbital && hasSurface
}

// drawSelectionRings draws a ring under every selected unit, all in one
// batch: painted on the terrain where there is ground (paintedRing), flat
// around the unit otherwise.
func (a *App) drawSelectionRings(alpha float64) {
	b := &selectionDecals
	b.reset()
	cam := a.camView().Pos
	shown := a.input.shownSel()
	for i := range a.units {
		v := &a.units[i]
		if !shown.has(v.state.ID) {
			continue
		}
		r := selectRingRadius(v.info)
		d := cam.Dist(v.ground)
		w := decalWidth(d, selectRingPx, selectRingMinW)
		k := decalPointsAt(r+w/2, selectRingN, d)
		var pm *planetMesh
		if v.state.Body != 0 {
			pm = a.meshOf(v.state.Body)
		}
		if !paintedRing(v.state.Body, v.info.Layer, pm != nil) {
			b.add(decalItem{from: v.ground.Add(v.up.Scale(1.5)), to: v.up, radius: r, width: w, n: k, col: selectColor})
			continue
		}
		origin := a.bodyPos(v.state.Body, alpha)
		b.add(decalItem{pm: pm, origin: origin, from: v.ground.Sub(origin), radius: r, width: w, n: k, col: selectColor})
	}
	b.draw(cam)
}
