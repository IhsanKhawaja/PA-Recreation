package client

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// crowdItems is a marching army's marks: a ring under each unit, a line to
// where it goes and a marker there, seen from cam.
func crowdItems(pm *planetMesh, units int, cam mathx.Vec3) []decalItem {
	rng := rand.New(rand.NewPCG(1, 2))
	const r = 500.0
	at := func() mathx.Vec3 {
		return mathx.V3(1, rng.Float64()*0.5, rng.Float64()*0.5).Norm().Scale(r)
	}
	var out []decalItem
	for i := range units {
		from, to := at(), at()
		d := cam.Dist(from)
		out = append(out,
			decalItem{pm: pm, from: from, radius: 6.5, width: 1, n: decalPointsAt(7, selectRingN, d), col: selectColor},
			decalItem{pm: pm, from: from, to: to, width: 1, step: arcStepAt(d), col: orderMoveColor},
			decalItem{from: from, to: from.Norm(), radius: 5, width: 1, n: 40 + i%3, col: selectColor},
			decalItem{pm: pm, from: from, radius: 20, n: lightSegments, light: 0.5, col: selectColor})
	}
	return out
}

// outlineAt is an outline of straight pieces near from.
func outlineAt(from mathx.Vec3, n int) [][2]mathx.Vec3 {
	var out [][2]mathx.Vec3
	for i := range n {
		p := from.Add(mathx.V3(0, float64(i), math.Sin(float64(i))))
		out = append(out, [2]mathx.Vec3{p, p.Add(mathx.V3(0, 1, 0.3))})
	}
	return append(out, [2]mathx.Vec3{from, from}) // too short to draw
}

// However the work is shared out, the triangles are the ones each item gives
// by itself, in order.
func TestDecalCrowdIsEveryItemInOrder(t *testing.T) {
	pm := ruggedPlanet(5, 500, 12, 3)
	cam := mathx.V3(1200, 0, 0)
	origin := mathx.V3(3, 4, 5)
	items := crowdItems(pm, 100, cam)
	segs := outlineAt(mathx.V3(500, 20, 20), 150)
	var want decalBatch
	for _, it := range items {
		switch {
		case it.light > 0:
			want.pool(pm.surfaceAt, it.origin, it.from, it.radius, it.n, [3]uint8{it.col.R, it.col.G, it.col.B}, it.light)
		case it.step > 0:
			want.arcEvery(pm.surfaceAt, it.origin, it.from, it.to, it.width, it.step, it.col)
		case it.pm != nil:
			want.ringOf(pm.surfaceAt, it.origin, it.from, it.radius, it.width, it.n, it.col)
		default:
			want.flatRingOf(it.from, it.to, it.radius, it.width, it.n, it.col)
		}
	}
	want.segments(origin, segs, 2, visionColor)
	want.pack(cam)
	var c decalCrowd
	for range 2 { // the second time reuses the first's memory
		c.reset()
		for i, it := range items {
			if i == 7 {
				c.cut()
			}
			c.add(it)
		}
		c.outline(origin, segs, 2, visionColor)
		c.build(cam)
		if !slices.Equal(triangles(c.verts), solid(want.pos, want.rgba)) {
			t.Fatal("the crowd's triangles are not the items' own")
		}
		if n := c.items[7].pairs(); c.at[8]-c.at[7] != 2*n {
			t.Errorf("item 7 lies in %d corners, want %d pairs", c.at[8]-c.at[7], n)
		}
	}
}

// corner is a corner of a drawn triangle.
type corner struct {
	p [3]float32
	c [4]uint8
}

// triangles are those that stripBuffer draws out of verts, without the ones
// that have no area.
func triangles(verts []decalVert) (out []corner) {
	idx := stripOrder(len(verts) / 2)
	for i := 0; i < len(idx); i += 3 {
		var t [3]corner
		for k := range t {
			v := verts[idx[i+k]]
			t[k] = corner{[3]float32{v.X, v.Y, v.Z}, [4]uint8{v.Col.R, v.Col.G, v.Col.B, v.Col.A}}
		}
		if t[0].p != t[1].p && t[1].p != t[2].p && t[2].p != t[0].p {
			out = append(out, t[:]...)
		}
	}
	return out
}

// solid is a packed batch's triangles, without those that have no area.
func solid(pos []float32, rgba []uint8) (out []corner) {
	for i := 0; i < len(pos); i += 9 {
		var t [3]corner
		for k := range t {
			t[k] = corner{[3]float32(pos[i+3*k:]), [4]uint8(rgba[(i/3+k)*4:])}
		}
		if t[0].p != t[1].p && t[1].p != t[2].p && t[2].p != t[0].p {
			out = append(out, t[:]...)
		}
	}
	return out
}

func TestDecalPointsAt(t *testing.T) {
	const r = 6.5
	full := decalPoints(r, selectRingN)
	if got := decalPointsAt(r, selectRingN, 50); got != full {
		t.Errorf("close up: %d points, want all %d", got, full)
	}
	last := full
	for d := 50.0; d < 5000; d *= 1.3 {
		n := decalPointsAt(r, selectRingN, d)
		if n > last || n < decalMinPoints {
			t.Errorf("%d points at distance %.0f after %d", n, d, last)
		}
		last = n
		if n == full {
			continue // decalPoints' own limits
		}
		// How far the middle of a side strays from the circle, in pixels.
		if off := r * (1 - math.Cos(math.Pi/float64(n))) / (d * decalPx); off > 0.4 {
			t.Errorf("at distance %.0f a ring of %d points is %.2f pixels off", d, n, off)
		}
	}
}

func BenchmarkDecalCrowd(b *testing.B) {
	pm := ruggedPlanet(5, 500, 12, 3)
	cam := mathx.V3(1200, 0, 0)
	c := decalCrowd{items: crowdItems(pm, 500, cam)}
	for b.Loop() {
		c.build(cam)
	}
}

// detailedPlanet is a planet with the ground that Low and High draw.
func detailedPlanet() *planetMesh {
	cfg := sim.DefaultConfig()
	cfg.Seed = 5
	td, _ := sim.New(cfg).Terrain(1)
	pm := &planetMesh{body: 1, terrain: td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), decalHint: -1}
	for _, h := range td.Heights {
		pm.surface = append(pm.surface, math.Max(h, td.SeaLevel))
	}
	pm.tiles = newTileSurface(&pm.terrain, pm.loc, pm.surface)
	pm.tiles.setFine(lookgen.NewSurface(td, pm.loc, 3))
	return pm
}

// The ground found by walking over it is the ground found one point at a time.
func TestGroundWalkFindsTheGround(t *testing.T) {
	pm := detailedPlanet()
	var g groundWalk
	g.on(pm)
	rng := rand.New(rand.NewPCG(3, 4))
	some := func() mathx.Vec3 { return mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5) }
	at, same, land := some(), 0, 0
	for i := range 40000 {
		if at = at.Norm().Add(some().Scale(0.02)); i%500 == 0 {
			at = some()
		}
		was := g.tri
		p, n, ok := g.at(at.Norm())
		wp, wn, _ := pm.surfaceNear(at, new(int32))
		if !ok || p.Dist(wp) > 1e-6 || n.Dist(wn) > 1e-6 {
			t.Fatalf("point %d: %v facing %v, want %v facing %v", i, p, n, wp, wn)
		}
		if g.tri == was {
			same++
		}
		if p.Len() > pm.terrain.SeaLevel+1 {
			land++
		}
	}
	if same < 10000 || land < 5000 {
		t.Errorf("%d points in the last one's triangle and %d on land: this proves little", same, land)
	}
}

// Every triangle knows the three beside it.
func TestGroundTris(t *testing.T) {
	pm := detailedPlanet()
	tris, k := pm.tiles.tris, pm.terrain.Triangles
	for i := range tris {
		for c, n := range tris[i].next {
			a, b := k[3*i+(c+1)%3], k[3*i+(c+2)%3]
			if o := k[3*n:][:3]; int(n) == i || !slices.Contains(o, a) || !slices.Contains(o, b) {
				t.Fatalf("triangle %d has %d across from corner %d, which doesn't share cells %d and %d", i, n, c, a, b)
			}
		}
	}
}

func BenchmarkCrowdRings(b *testing.B) {
	pm := detailedPlanet()
	rng := rand.New(rand.NewPCG(1, 2))
	cam := mathx.V3(1500, 0, 0)
	var c decalCrowd
	for range 500 {
		at := mathx.V3(1, rng.Float64()*0.5, rng.Float64()*0.5).Norm().Scale(500)
		c.add(decalItem{pm: pm, from: at, radius: 13, width: 2.5, n: decalPointsAt(14, selectRingN, cam.Dist(at)), col: selectColor})
	}
	for b.Loop() {
		c.build(cam)
	}
}

// What follows draws the same shapes one triangle after the other. The crowd's
// strips are held against it.

// arc adds a line of the given width along the surface of a body from
// planet-local from to to (arcPoints); origin moves planet-local points to
// world space.
func (b *decalBatch) arc(surf surfaceFunc, origin, from, to mathx.Vec3, width float64, col rl.Color) {
	b.arcEvery(surf, origin, from, to, width, orderArcStep, col)
}

// arcEvery is arc with samples at most step apart.
func (b *decalBatch) arcEvery(surf surfaceFunc, origin, from, to mathx.Vec3, width, step float64, col rl.Color) {
	b.in = arcPointsEvery(b.in[:0], surf, from, to, step)
	pts := b.in
	if len(pts) < 2 {
		return
	}
	h := width / 2
	var l0, r0 mathx.Vec3
	for i, p := range pts {
		side := arcSide(pts, i, h)
		l1, r1 := origin.Add(p.Sub(side)), origin.Add(p.Add(side))
		if i > 0 {
			b.verts = append(b.verts, l0, r0, r1, l0, r1, l1)
			for range 6 {
				b.cols = append(b.cols, col)
			}
		}
		l0, r0 = l1, r1
	}
}

// pool adds a radial gradient (strongest at the center, 0 at the rim) as
// additive triangles over lightRings steps; black = no light.
func (b *decalBatch) pool(surf surfaceFunc, origin, center mathx.Vec3, radius float64, n int, rgb [3]uint8, strength float64) {
	col := func(t float64) rl.Color {
		return rl.NewColor(rgb[0], rgb[1], rgb[2], uint8(255*strength*lightFalloff(t)))
	}
	c := origin.Add(projectPoint(surf, center))
	b.in = projectCircleInto(b.in[:0], surf, center, radius/lightRings, n)
	cc := col(0)
	for i := range n {
		j := (i + 1) % n
		b.verts = append(b.verts, c, origin.Add(b.in[i]), origin.Add(b.in[j]))
		b.cols = append(b.cols, cc, col(1/float64(lightRings)), col(1/float64(lightRings)))
	}
	for k := 2; k <= lightRings; k++ {
		b.out = projectCircleInto(b.out[:0], surf, center, radius*float64(k)/lightRings, n)
		c0, c1 := col(float64(k-1)/lightRings), col(float64(k)/lightRings)
		for i := range n {
			j := (i + 1) % n
			i0, i1 := origin.Add(b.in[i]), origin.Add(b.in[j])
			o0, o1 := origin.Add(b.out[i]), origin.Add(b.out[j])
			b.verts = append(b.verts, i0, o0, o1, i0, o1, i1)
			b.cols = append(b.cols, c0, c1, c1, c0, c1, c0)
		}
		b.in, b.out = b.out, b.in
	}
}

// segments adds the straight pieces of an outline.
func (b *decalBatch) segments(origin mathx.Vec3, segs [][2]mathx.Vec3, w float64, color rl.Color) {
	for _, s := range segs {
		d := s[1].Sub(s[0])
		l := d.Len()
		if l < 1e-9 {
			continue
		}
		dir := d.Scale(1 / l)
		side := dir.Cross(s[0].Add(s[1]).Norm()).Scale(w / 2)
		ext := dir.Scale(w / 2)
		p0, p1 := origin.Add(s[0]).Sub(ext), origin.Add(s[1]).Add(ext)
		b.verts = append(b.verts, p0.Sub(side), p0.Add(side), p1.Add(side), p0.Sub(side), p1.Add(side), p1.Sub(side))
		for range 6 {
			b.cols = append(b.cols, color)
		}
	}
}
