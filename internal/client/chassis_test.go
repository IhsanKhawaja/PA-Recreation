package client

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// meshExtremes are mesh-space points that bound each primitive's height range.
var meshExtremes = map[meshKind][]mathx.Vec3{
	meshSphere:   {mathx.V3(0, -1, 0), mathx.V3(0, 1, 0)},
	meshCube:     {mathx.V3(0, -0.5, 0), mathx.V3(0, 0.5, 0)},
	meshCylinder: {mathx.V3(0, 0, 0), mathx.V3(0, 1, 0)},
	// The cone lies on its side: its lowest and highest points are on the base rim.
	meshCone: {mathx.V3(0, 0, 1), mathx.V3(0, 0, -1), mathx.V3(0, 1, 0)},
}

func TestChassisShapesRestOnGround(t *testing.T) {
	for c, sh := range chassisShapes {
		var ys []float64
		for _, p := range meshExtremes[sh.mesh] {
			ys = append(ys, sh.local.apply(p).Y)
		}
		if lo := slices.Min(ys); math.Abs(lo) > 1e-9 {
			t.Errorf("chassis %d: lowest point at y=%v, want 0 (on the ground)", c, lo)
		}
		if hi := slices.Max(ys); math.Abs(hi-sh.height) > 1e-9 {
			t.Errorf("chassis %d: top at y=%v, but height says %v", c, hi, sh.height)
		}
		// Right-handed (positive determinant) so triangle winding survives.
		l := sh.local
		if det := l.X.Dot(l.Y.Cross(l.Z)); det <= 0 {
			t.Errorf("chassis %d: local transform flips handedness (det %v)", c, det)
		}
	}
}

func TestAirConePointsForward(t *testing.T) {
	sh := shapeOf(protocol.ChassisCone)
	apex := sh.local.apply(mathx.V3(0, 1, 0))
	base := sh.local.apply(mathx.Vec3{})
	if d := apex.Sub(base); d.Z <= 0 || math.Abs(d.X) > 1e-9 || math.Abs(d.Y) > 1e-9 {
		t.Errorf("cone axis = %v, want +Z (forward)", d)
	}
}

func TestInstanceTransformOrientation(t *testing.T) {
	ground := mathx.V3(0, 0, 500)
	up := mathx.V3(0, 0, 1)
	fwd := mathx.V3(0, 3, 0.5) // not tangent and not unit length: must be fixed up
	sh := shapeOf(protocol.ChassisBox)
	m := instanceTransform(sh, ground, up, fwd, 10, 1)

	// Box front face center (mesh +Z) is 2*0.5*10 = 10 units ahead along world +Y.
	front := m.apply(mathx.V3(0, 0, 0.5))
	want := ground.Add(mathx.V3(0, 10, 5)) // and half the box height (0.5*10) up
	if !front.ApproxEq(want, 1e-9) {
		t.Errorf("box front = %v, want %v", front, want)
	}
	// Bottom face center sits on the ground.
	if b := m.apply(mathx.V3(0, -0.5, 0)); !b.ApproxEq(ground, 1e-9) {
		t.Errorf("box bottom = %v, want %v", b, ground)
	}
	// Build scale shrinks around the ground point.
	half := instanceTransform(sh, ground, up, fwd, 10, 0.5)
	if b := half.apply(mathx.V3(0, 0.5, 0)); !b.ApproxEq(ground.Add(mathx.V3(0, 0, 5)), 1e-9) {
		t.Errorf("half-built box top = %v", b)
	}
}

func TestUnitFrameDegenerateForward(t *testing.T) {
	up := mathx.V3(1, 1, 0)
	for _, f := range []mathx.Vec3{{}, up.Scale(4)} {
		r, u, fw := unitFrame(up, f)
		for _, v := range []mathx.Vec3{r, u, fw} {
			if math.Abs(v.Len()-1) > 1e-9 {
				t.Fatalf("forward %v: frame vector %v not unit length", f, v)
			}
		}
		if math.Abs(r.Dot(u)) > 1e-9 || math.Abs(u.Dot(fw)) > 1e-9 || math.Abs(r.Dot(fw)) > 1e-9 {
			t.Fatalf("forward %v: frame not orthogonal", f)
		}
		if !r.Cross(u).ApproxEq(fw, 1e-9) {
			t.Fatalf("forward %v: frame not right-handed", f)
		}
	}
}

func TestPartBucketUnique(t *testing.T) {
	seen := map[int]bool{}
	n := int(numMeshKinds) * paletteSize * 2
	for m := meshKind(0); m < numMeshKinds; m++ {
		for pal := 0; pal < paletteSize; pal++ {
			for _, g := range []bool{false, true} {
				b := partBucket(m, pal, g)
				if seen[b] || b < 0 || b >= n {
					t.Fatalf("bucket %d for (%d,%d,%v) repeated or out of range", b, m, pal, g)
				}
				seen[b] = true
				if bm, bp := meshKind(b/2/paletteSize), (b/2)%paletteSize; bm != m || bp != pal {
					t.Fatalf("bucket %d decodes to (%d,%d), want (%d,%d)", b, bm, bp, m, pal)
				}
			}
		}
	}
}
