package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

func fogTerrain() (protocol.TerrainData, *geo.Locator) {
	ico := planet.NewIcosphere(4)
	td := protocol.TerrainData{Body: 1, Radius: 500, Cells: ico.Verts, Neighbors: ico.Neighbors, Triangles: ico.Triangles}
	return td, geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles)
}

func TestFogMaskFromOwnUnits(t *testing.T) {
	td, loc := fogTerrain()
	m := newFogMask(td, loc)
	visionOf := func(protocol.DefID) float64 { return 100 }
	me := mathx.V3(0, 0, 1).Scale(500)
	enemy := mathx.V3(0, 0, -1).Scale(500)
	s := protocol.Snapshot{Viewer: 1, Units: []protocol.UnitState{
		{ID: 1, Owner: 1, Body: 1, Def: "x", Pos: me},
		{ID: 2, Owner: 2, Body: 1, Def: "x", Pos: enemy},          // an enemy in sight reveals nothing for us
		{ID: 3, Owner: 1, Body: 2, Def: "x", Pos: enemy},          // another body
		{ID: fakeIDBase, Owner: 1, Body: 1, Def: "x", Pos: enemy}, // skipped
	}}
	skip := func(u protocol.UnitState) bool { return u.ID >= fakeIDBase }
	if !m.rebuild(s, 1, 1, visionOf, skip) {
		t.Fatal("first rebuild reported no change")
	}
	n := 0
	for c, v := range m.visible {
		d := td.Cells[c].Scale(500).Sub(me).Len()
		if v {
			n++
		}
		if d < 90 && !v || d > 101 && v {
			t.Errorf("cell %d at distance %.0f: visible %v", c, d, v)
		}
	}
	if n == 0 || n > len(m.visible)/10 {
		t.Fatalf("%d of %d cells visible", n, len(m.visible))
	}
	if m.rebuild(s, 1, 1, visionOf, skip) {
		t.Error("same snapshot reported a change")
	}
	if !m.clear(me, td.Neighbors) || m.clear(enemy, td.Neighbors) {
		t.Error("clear: want true at own unit, false in the fog")
	}
	// Unfiltered snapshot: everything visible.
	s.Viewer = 0
	m.rebuild(s, 1, 1, visionOf, skip)
	for c, v := range m.visible {
		if !v {
			t.Fatalf("Viewer 0: cell %d fogged", c)
		}
	}
}

func TestShadeFog(t *testing.T) {
	base := []uint8{200, 100, 50, 255, 200, 100, 50, 255}
	dst := make([]uint8, len(base))
	shadeFog(base, []bool{true, false}, dst)
	if [4]uint8(dst[:4]) != [4]uint8(base[:4]) {
		t.Errorf("visible cell changed: %v", dst[:4])
	}
	r, g, b := int(dst[4]), int(dst[5]), int(dst[6])
	if r >= 200/2 || dst[7] != 255 || r-b >= 150 {
		t.Errorf("fogged cell not darkened and desaturated: %v", dst[4:])
	}
	if !(r > g && g > b) {
		t.Errorf("fogged cell lost its hue order: %v", dst[4:])
	}
}

func TestSpawnEffectsSkipsHidden(t *testing.T) {
	prev := protocol.Snapshot{
		Units:       []protocol.UnitState{{ID: 1, Owner: 2, Body: 1, Pos: mathx.V3(0, 0, 500)}, {ID: 2, Owner: 2, Body: 1, Pos: mathx.V3(500, 0, 0)}},
		Projectiles: []protocol.ProjectileState{{ID: 1, Owner: 2, Body: 1, Pos: mathx.V3(500, 0, 0)}},
	}
	hidden := func(_ protocol.BodyID, pos mathx.Vec3, _ protocol.PlayerID) bool { return pos.X > 0 }
	fx := spawnEffectsSeen(prev, protocol.Snapshot{}, func(protocol.DefID) (float64, float64) { return 1, 0 }, flatGround, hidden, nil)
	if len(fx) != 1 || !fx[0].death {
		t.Fatalf("want one death flash (the unit that died in sight), got %+v", fx)
	}
}

// BenchmarkFogRebuild500 is the client's share of fog of war: rebuilding the
// mask from 500 own units (once per vision.Interval ticks) on the default
// frequency-45 planet (20252 cells, T1; 0.47 ms at level 5's 10242).
func BenchmarkFogRebuild500(b *testing.B) {
	ico := planet.NewGeodesic(45)
	td := protocol.TerrainData{Body: 1, Radius: 500, Cells: ico.Verts, Neighbors: ico.Neighbors, Triangles: ico.Triangles}
	m := newFogMask(td, geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles))
	s := protocol.Snapshot{Viewer: 1}
	for i := range 500 {
		s.Units = append(s.Units, protocol.UnitState{ID: protocol.EntityID(i + 1), Owner: 1, Body: 1, Pos: td.Cells[i*17%len(td.Cells)].Scale(500)})
	}
	visionOf := func(protocol.DefID) float64 { return 110 }
	for range b.N {
		m.rebuild(s, 1, 1, visionOf, nil)
	}
}
