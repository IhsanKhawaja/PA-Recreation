package client

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	// Test-only: the def table is the list of what needs a model. The client
	// itself still never imports the sim.
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestEveryDefHasAModel(t *testing.T) {
	for _, d := range defs.All {
		parts, ok := modelParts[d.ID]
		if !ok {
			t.Errorf("%s has no model in modelParts", d.ID)
			continue
		}
		if len(parts) < 3 {
			t.Errorf("%s: %d parts, want at least 3", d.ID, len(parts))
		}
		team := slices.ContainsFunc(parts, func(p modelPart) bool { return p.color.teamClass() })
		accent := slices.ContainsFunc(parts, func(p modelPart) bool { return !p.color.teamClass() })
		if !team || !accent {
			t.Errorf("%s: wants both team-colored and accent parts (team %v, accent %v)", d.ID, team, accent)
		}
	}
	for id := range modelParts {
		if defs.Get(id) == nil {
			t.Errorf("model %q has no def (typo?)", id)
		}
	}
}

// Builders (commander, fabricators, factories, launcher) carry glowing
// build nozzles; nothing else does. This is what makes a fabricator read
// differently from the combat units of its class.
func TestBuildNozzlesOnlyOnBuilders(t *testing.T) {
	for _, d := range defs.All {
		has := slices.ContainsFunc(modelParts[d.ID], func(p modelPart) bool { return p.color == colBuild })
		if builder := d.BuildRate > 0; has != builder {
			t.Errorf("%s: build nozzle %v, builder %v", d.ID, has, builder)
		}
	}
}

// Same-class units and the factories must differ in shape, not only color.
func TestSilhouettesDistinct(t *testing.T) {
	shape := func(id protocol.DefID) string {
		s := ""
		for _, p := range modelParts[id] {
			s += fmt.Sprintf("%d %v %v %v;", p.mesh, p.at, p.size, p.rot)
		}
		return s
	}
	seen := map[string]protocol.DefID{}
	for _, d := range defs.All {
		if d.Becomes != "" { // the frame a titan is built in looks like the titan
			if shape(d.ID) != shape(d.Becomes) {
				t.Errorf("%s does not look like %s", d.ID, d.Becomes)
			}
			continue
		}
		k := shape(d.ID)
		if other, dup := seen[k]; dup {
			t.Errorf("%s and %s have the same parts", d.ID, other)
		}
		seen[k] = d.ID
	}
}

func TestModelsRestOnGround(t *testing.T) {
	for _, d := range defs.All {
		m := models[d.ID]
		if m == nil {
			continue // reported by TestEveryDefHasAModel
		}
		k := max(1, visualScale[d.ID]) // V7: some models are drawn bigger than their radius
		if m.hi.Y <= m.lo.Y || m.hi.Y > 2.5*k && !d.Ammo {
			t.Errorf("%s: height range %v..%v", d.ID, m.lo.Y, m.hi.Y)
		}
		// Footprint stays near the def radius (selection rings, spacing).
		// Orbital units have no footprint: the laser satellite's panels may spread.
		if r := math.Max(math.Max(-m.lo.X, m.hi.X), math.Max(-m.lo.Z, m.hi.Z)); r > 1.3*k && d.Layer != protocol.LayerOrbital {
			t.Errorf("%s: reaches %v radii out, want <= 1.3", d.ID, r)
		}
		flies := d.Layer == protocol.LayerAir || d.Layer == protocol.LayerOrbital
		if !flies && math.Abs(m.lo.Y) > 0.03 {
			t.Errorf("%s: lowest point y=%v, want on the ground (0)", d.ID, m.lo.Y)
		}
		for i, l := range m.local {
			if det := l.X.Dot(l.Y.Cross(l.Z)); det <= 0 {
				t.Errorf("%s part %d: transform flips handedness (det %v)", d.ID, i, det)
			}
		}
	}
}

func TestModelOfFallsBackByChassis(t *testing.T) {
	if modelOf(defs.VehicleTank, protocol.ChassisSphere) != models[defs.VehicleTank] {
		t.Error("a def with a model should get its own")
	}
	for c := range chassisFallback {
		if modelOf("no_such_def", protocol.Chassis(c)) == nil {
			t.Errorf("chassis %d: no fallback model", c)
		}
	}
	if modelOf("no_such_def", 200) == nil {
		t.Error("unknown chassis: no fallback model")
	}
}

func TestPartTransformConventions(t *testing.T) {
	// A barrel points forward: its far end is length ahead of its base.
	b := partTransform(barrel(colDark, mathx.V3(1, 2, 3), 0.1, 0.5))
	if got := b.apply(mathx.V3(0, 1, 0)); !got.ApproxEq(mathx.V3(1, 2, 3.5), 1e-9) {
		t.Errorf("barrel tip at %v", got)
	}
	// Roll -90 turns mesh +Y to +X (right wing); its mirror to -X.
	w := modelPart{mesh: meshWedge, size: mathx.V3(1, 1, 1)}.rotated(0, 0, -90)
	if got := partTransform(w).applyDir(mathx.V3(0, 1, 0)); !got.ApproxEq(mathx.V3(1, 0, 0), 1e-9) {
		t.Errorf("roll -90: +Y -> %v", got)
	}
	if got := partTransform(mirrorX(w)).applyDir(mathx.V3(0, 1, 0)); !got.ApproxEq(mathx.V3(-1, 0, 0), 1e-9) {
		t.Errorf("mirrored roll: +Y -> %v", got)
	}
	// Yaw +90 turns forward (+Z) to the right (+X).
	y := modelPart{mesh: meshCube, size: mathx.V3(1, 1, 1)}.rotated(0, 90, 0)
	if got := partTransform(y).applyDir(mathx.V3(0, 0, 1)); !got.ApproxEq(mathx.V3(1, 0, 0), 1e-9) {
		t.Errorf("yaw 90: +Z -> %v", got)
	}
}

func TestPartBoundsCylinder(t *testing.T) {
	// A unit cylinder lying along +Z from (0,1,0): radius 0.5, length 2.
	a := partTransform(barrel(colDark, mathx.V3(0, 1, 0), 0.5, 2))
	lo, hi := partBounds(meshCylinder, a)
	if !lo.ApproxEq(mathx.V3(-0.5, 0.5, 0), 1e-9) || !hi.ApproxEq(mathx.V3(0.5, 1.5, 2), 1e-9) {
		t.Errorf("bounds %v..%v", lo, hi)
	}
}

func TestWedgeMesh(t *testing.T) {
	pos, nrm := wedgeTriangles()
	if len(pos) != 24 || len(nrm) != 24 {
		t.Fatalf("%d vertices, %d normals; want 24 (8 triangles)", len(pos), len(nrm))
	}
	centroid := mathx.V3(0, -1.0/6, -1.0/6) // of the triangular cross-section
	for i := 0; i < len(pos); i += 3 {
		n := pos[i+1].Sub(pos[i]).Cross(pos[i+2].Sub(pos[i]))
		if n.Dot(nrm[i]) <= 0 {
			t.Errorf("triangle %d wound clockwise from outside", i/3)
		}
		if pos[i].Sub(centroid).Dot(nrm[i]) <= 0 {
			t.Errorf("triangle %d normal %v points inward", i/3, nrm[i])
		}
		if math.Abs(nrm[i].Len()-1) > 1e-9 {
			t.Errorf("triangle %d normal not unit length", i/3)
		}
	}
}

func TestPaletteRoundTrip(t *testing.T) {
	for c := colorClass(0); c < numColorClasses; c++ {
		for o := 0; o < len(teamColors); o++ {
			i := paletteIndex(c, protocol.PlayerID(o))
			if i < 0 || i >= paletteSize {
				t.Fatalf("palette index %d out of range", i)
			}
			col, cc := paletteColor(i)
			if cc != c {
				t.Errorf("slot %d decodes to class %d, want %d", i, cc, c)
			}
			if c == colTeam && col != teamColors[o] {
				t.Errorf("team slot for owner %d = %v", o, col)
			}
			if !c.teamClass() && i != paletteIndex(c, 1) {
				t.Errorf("accent class %d depends on the owner", c)
			}
		}
	}
	// Darkening must not overflow (it once did: uint8 products wrap).
	if d := darken(teamColors[1]); d.B < 100 || d.B >= teamColors[1].B {
		t.Errorf("darken(blue) = %v", d)
	}
}

func TestLineupLayout(t *testing.T) {
	cat := defs.Catalog()
	slots := lineupLayout(cat)
	if len(slots) != len(cat) {
		t.Fatalf("%d slots for %d defs", len(slots), len(cat))
	}
	for i, a := range slots {
		for _, b := range slots[i+1:] {
			ra, rb := lineupFootprint*lineupRadius(a.info)/2, lineupFootprint*lineupRadius(b.info)/2
			if math.Abs(a.x-b.x) < ra+rb && math.Abs(a.z-b.z) < ra+rb {
				t.Errorf("%s and %s overlap", a.info.ID, b.info.ID)
			}
		}
	}
	if slots[0].info.ID != defs.Commander {
		t.Errorf("first slot %s, want the commander", slots[0].info.ID)
	}
}
