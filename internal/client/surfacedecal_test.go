package client

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// ruggedPlanet is a GPU-free planetMesh (only what surfaceAt needs): an
// icosphere of the given radius with random heights up to ±amp, and some
// cells under a sea level so flat water is covered too.
func ruggedPlanet(level int, radius, amp float64, seed uint64) *planetMesh {
	ico := planet.NewIcosphere(level)
	r := rand.New(rand.NewPCG(seed, 7))
	td := protocol.TerrainData{Cells: ico.Verts, Neighbors: ico.Neighbors, Triangles: ico.Triangles, SeaLevel: radius}
	pm := &planetMesh{terrain: td, loc: geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles), decalHint: -1}
	for range ico.Verts {
		h := radius + (r.Float64()*2-1)*amp
		pm.terrain.Heights = append(pm.terrain.Heights, h)
		pm.surface = append(pm.surface, math.Max(h, radius))
	}
	return pm
}

// bruteSurfacePlane finds, by checking every triangle, the rendered triangle
// the ray from the center along dir passes through, and returns its plane
// (unit outward normal n and offset d, with n·x = d on the plane).
func bruteSurfacePlane(t *testing.T, pm *planetMesh, dir mathx.Vec3) (mathx.Vec3, float64) {
	t.Helper()
	tris, cells := pm.terrain.Triangles, pm.terrain.Cells
	for f := 0; f < len(tris); f += 3 {
		A, B, C := cells[tris[f]], cells[tris[f+1]], cells[tris[f+2]]
		det := A.Dot(B.Cross(C))
		a := dir.Dot(B.Cross(C)) / det
		b := A.Dot(dir.Cross(C)) / det
		c := A.Dot(B.Cross(dir)) / det
		if a < -1e-9 || b < -1e-9 || c < -1e-9 {
			continue
		}
		pa := A.Scale(pm.surface[tris[f]])
		pb := B.Scale(pm.surface[tris[f+1]])
		pc := C.Scale(pm.surface[tris[f+2]])
		n := pb.Sub(pa).Cross(pc.Sub(pa)).Norm()
		if n.Dot(pa) < 0 {
			n = n.Neg()
		}
		return n, n.Dot(pa)
	}
	t.Fatalf("no triangle contains %v", dir)
	return mathx.Vec3{}, 0
}

// Every projected point sits decalLift above the rendered terrain (the
// planar mesh triangle under it), on any slope.
func TestProjectCircleOnTerrain(t *testing.T) {
	pm := ruggedPlanet(3, 500, 25, 1)
	r := rand.New(rand.NewPCG(3, 4))
	for trial := range 40 {
		dir := mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1).Norm()
		center := dir.Scale(500)
		radius := 3 + r.Float64()*30
		pts := projectCircle(pm.surfaceAt, center, radius, 48)
		if len(pts) < 48 {
			t.Fatalf("trial %d: %d points, want >= 48", trial, len(pts))
		}
		e1, e2 := tangentBasis(dir)
		for i, p := range pts {
			a := 2 * math.Pi * float64(i) / float64(len(pts))
			want := center.Add(e1.Scale(radius * math.Cos(a))).Add(e2.Scale(radius * math.Sin(a))).Norm()
			n, d := bruteSurfacePlane(t, pm, want)
			if h := n.Dot(p) - d; math.Abs(h-decalLift) > 1e-6 {
				t.Fatalf("trial %d point %d: %.6f above the terrain, want %v", trial, i, h, decalLift)
			}
			// Removing the lift lands back on the sample's own ray.
			if base := p.Sub(n.Scale(decalLift)).Norm(); base.AngleTo(want) > 1e-6 {
				t.Fatalf("trial %d point %d: off its ray by %g rad", trial, i, base.AngleTo(want))
			}
		}
	}
}

// Neighboring samples are close enough that the straight segment between
// them, where it crosses a mesh crease, never dips below the terrain by more
// than the lift plus the smallest draw-time depth bias. Checked on steep
// random terrain (cells ~35 apart, relief ±25).
func TestProjectCircleChordsStayAboveTerrain(t *testing.T) {
	pm := ruggedPlanet(4, 500, 25, 2)
	r := rand.New(rand.NewPCG(5, 6))
	worst := math.Inf(1)
	for range 60 {
		center := mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1).Norm().Scale(500)
		for _, radius := range []float64{2, 8, 20, 40} {
			pts := projectCircle(pm.surfaceAt, center, radius, 32)
			for i := range pts {
				for _, f := range []float64{0.25, 0.5, 0.75} {
					m := pts[i].Lerp(pts[(i+1)%len(pts)], f)
					n, d := bruteSurfacePlane(t, pm, m.Norm())
					worst = min(worst, n.Dot(m)-d)
				}
			}
		}
	}
	if worst < -decalDepthBias(0) {
		t.Errorf("a chord dips %.3f below the terrain; the depth bias only covers %.3f", -worst, decalDepthBias(0))
	}
	t.Logf("lowest chord point: %.3f above the terrain", worst)
}

// The ring radius follows the radius parameter (on a smooth sphere the
// tangent-plane distance from the center is exactly the radius, minus the
// curvature drop, which is tiny at these sizes).
func TestProjectCircleRadiusScales(t *testing.T) {
	const R = 500.0
	flat := func(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) { return dir.Scale(R), dir, true }
	center := mathx.V3(-0.3, 0.8, 0.2).Norm().Scale(R)
	up := center.Norm()
	meanRadius := func(radius float64) float64 {
		pts := projectCircle(flat, center, radius, 40)
		sum := 0.0
		for _, p := range pts {
			sum += p.Sub(center).ProjectOnPlane(up).Len()
		}
		return sum / float64(len(pts))
	}
	for _, radius := range []float64{4, 9, 16, 21} {
		got := meanRadius(radius)
		if math.Abs(got-radius)/radius > 0.01 {
			t.Errorf("radius %v: mean ring radius %v", radius, got)
		}
	}
	if r1, r2 := meanRadius(6), meanRadius(12); math.Abs(r2/r1-2) > 0.01 {
		t.Errorf("doubling the radius scaled the ring by %v", r2/r1)
	}
	unit := func(r float64) protocol.DefInfo { return protocol.DefInfo{Kind: protocol.DefUnit, Radius: r} }
	if got := selectRingRadius(unit(10)) / selectRingRadius(unit(5)); math.Abs(got-2) > 1e-12 {
		t.Errorf("doubling the def radius scaled the selection ring by %v", got)
	}
	if selectRingRadius(unit(0)) != selectRingRadius(unit(fallbackRadius)) {
		t.Error("a def without a radius must get the fallback ring")
	}
	// A structure's box corners (√2 × radius) stay inside its ring.
	if s := (protocol.DefInfo{Kind: protocol.DefStructure, Radius: 14}); selectRingRadius(s) <= 14*math.Sqrt2 {
		t.Errorf("structure ring %v cuts the box corners", selectRingRadius(s))
	}
}

func TestProjectRibbon(t *testing.T) {
	pm := ruggedPlanet(3, 500, 25, 5)
	center := mathx.V3(0.2, -0.5, 0.9).Norm().Scale(500)
	in, out := projectRibbon(pm.surfaceAt, center, 10, 1.5, 40)
	if len(in) != len(out) || len(in) < 40 {
		t.Fatalf("ribbon edges %d and %d points", len(in), len(out))
	}
	up := center.Norm()
	for i := range in {
		ri := in[i].Sub(center).ProjectOnPlane(up).Len()
		ro := out[i].Sub(center).ProjectOnPlane(up).Len()
		if ro <= ri {
			t.Fatalf("point %d: outer %v not outside inner %v", i, ro, ri)
		}
	}
}

// Without terrain the circle stays on the tangent plane (no NaN, no panic).
func TestProjectCircleNoTerrain(t *testing.T) {
	center := mathx.V3(0, 0, 100)
	for _, p := range projectCircle(nil, center, 5, 16) {
		if math.Abs(p.Z-100) > 1e-9 || math.Abs(p.Dist(center)-5) > 1e-9 {
			t.Fatalf("point %v off the tangent circle", p)
		}
	}
}

func TestDecalBias(t *testing.T) {
	// The bias must beat 24-bit depth precision (≈ d²/(near·2^24), near 0.05)
	// across the camera's zoom range (home planet radius 500, up to 6 radii).
	for _, d := range []float64{20, 100, 500, 1500, 3000} {
		if prec := d * d / (0.05 * (1 << 24)); decalDepthBias(d) <= prec {
			t.Errorf("distance %v: bias %v below depth precision %v", d, decalDepthBias(d), prec)
		}
	}
	if decalWidth(100, 2, 0.6) != 0.6 || decalWidth(3000, 2, 0.6) <= decalWidth(1000, 2, 0.6) {
		t.Error("ribbon width must have a floor and grow with distance")
	}
}

// BenchmarkSelectionRings builds the decal batch for 100 selected units
// (half unit-sized, half structure-sized rings) on a home-sized planet: the
// per-frame CPU cost of the selection rings, without the GPU submit.
func BenchmarkSelectionRings(b *testing.B) {
	pm := ruggedPlanet(5, 500, 15, 9)
	r := rand.New(rand.NewPCG(1, 1))
	centers := make([]mathx.Vec3, 100)
	for i := range centers {
		centers[i] = mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1).Norm().Scale(500)
	}
	var batch decalBatch
	for b.Loop() {
		batch.reset()
		for i, c := range centers {
			radius := 6.5
			if i%2 == 1 {
				radius = 22
			}
			batch.ring(pm.surfaceAt, mathx.Vec3{}, c, radius, 1, selectRingN, selectColor)
		}
	}
}

// Units in transit (body 0), orbital units and bodies without terrain get the
// flat ring; everything else on a body with terrain is painted.
func TestPaintedRing(t *testing.T) {
	cases := []struct {
		name    string
		body    protocol.BodyID
		layer   protocol.Layer
		surface bool
		want    bool
	}{
		{"land on planet", 1, protocol.LayerLand, true, true},
		{"naval on planet", 1, protocol.LayerNaval, true, true},
		{"air on planet", 1, protocol.LayerAir, true, true},
		{"orbital", 1, protocol.LayerOrbital, true, false},
		{"in transit", 0, protocol.LayerLand, false, false},
		{"in transit, surface claimed", 0, protocol.LayerLand, true, false},
		{"body without terrain", 3, protocol.LayerLand, false, false},
	}
	for _, c := range cases {
		if got := paintedRing(c.body, c.layer, c.surface); got != c.want {
			t.Errorf("%s: painted %v, want %v", c.name, got, c.want)
		}
	}
	// Body 0 never has a planet mesh, so its surface lookup is nil as well.
	pm := ruggedPlanet(2, 500, 10, 1)
	pm.body = 1
	a := &App{planets: []*planetMesh{pm}}
	if a.surfaceOf(0) != nil || a.surfaceOf(2) != nil || a.surfaceOf(1) == nil {
		t.Error("surfaceOf: want a surface only for body 1")
	}
}

// The flat fallback ring goes into the same batch: a ribbon in the plane
// perpendicular to up, between radius ± width/2.
func TestFlatRingBatched(t *testing.T) {
	var b decalBatch
	center, up := mathx.V3(10, 20, 30), mathx.V3(1, 1, 0).Norm()
	b.flatRing(center, up, 8, 1, 40, selectColor)
	if len(b.verts) == 0 || len(b.verts)%6 != 0 || len(b.verts) != len(b.cols) {
		t.Fatalf("batch has %d verts, %d colors", len(b.verts), len(b.cols))
	}
	for _, p := range b.verts {
		d := p.Sub(center)
		if math.Abs(d.Dot(up)) > 1e-9 {
			t.Fatalf("vertex %v off the ring plane by %v", p, d.Dot(up))
		}
		if r := d.Len(); math.Abs(r-7.5) > 1e-9 && math.Abs(r-8.5) > 1e-9 {
			t.Fatalf("vertex at radius %v, want 7.5 or 8.5", r)
		}
	}
	n := len(b.verts)
	b.ring(nil, mathx.Vec3{}, mathx.V3(0, 0, 100), 5, 1, 16, selectColor)
	if len(b.verts) <= n {
		t.Error("painted and flat rings must share one batch")
	}
}
