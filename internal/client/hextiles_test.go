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

// tileTerrain is a GPU-free tile surface: an icosphere of radius 100 with
// random heights of ±amp around it and sea level at the base radius.
func tileTerrain(t *testing.T, level int, amp float64) *tileSurface {
	t.Helper()
	ico := planet.NewIcosphere(level)
	r := rand.New(rand.NewPCG(11, uint64(level)))
	const radius = 100
	td := &protocol.TerrainData{Cells: ico.Verts, Neighbors: ico.Neighbors, Triangles: ico.Triangles, SeaLevel: radius, Radius: radius}
	surface := make([]float64, len(ico.Verts))
	for i := range ico.Verts {
		h := radius + (r.Float64()*2-1)*amp
		td.Heights = append(td.Heights, h)
		td.Water = append(td.Water, h < radius)
		surface[i] = math.Max(h, radius)
	}
	return newTileSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), surface)
}

func TestBiomeBands(t *testing.T) {
	const sea, minH, maxH = 100.0, 80.0, 120.0
	cases := []struct {
		h     float64
		water bool
		want  biome
	}{
		{80, true, biomeDeep},
		{93, true, biomeDeep},    // 35% of max depth
		{95, true, biomeShallow}, // 25%
		{99.99, true, biomeShallow},
		{100, false, biomeBeach},
		{100.7, false, biomeBeach}, // 3.5% of max height
		{101, false, biomeGrass},   // 5%
		{108, false, biomeGrass},   // 40%
		{110, false, biomeHills},   // 50%
		{115, false, biomeRock},    // 75%
		{118, false, biomeSnow},    // 90%
		{120, false, biomeSnow},
	}
	for _, c := range cases {
		if got := biomeOf(c.h, sea, minH, maxH, c.water); got != c.want {
			t.Errorf("biomeOf(%v, water=%v) = %v, want %v", c.h, c.water, got, c.want)
		}
	}
	// Bands are discrete: every cell of a band gets exactly the band's color.
	ts := tileTerrain(t, 3, 10)
	cols := cellColors(ts.td, false)
	seen := map[[3]uint8]bool{}
	for _, c := range cols {
		seen[c] = true
	}
	if len(seen) > len(biomeColors) {
		t.Fatalf("%d distinct tile colors, want at most %d bands", len(seen), len(biomeColors))
	}
}

// Every cell gets exactly one tile, all in one chunk; chunks fit 16-bit
// indices; the triangles face outward.
func TestTileMeshChunks(t *testing.T) {
	{
		ts := tileTerrain(t, 5, 4) // 10242 cells: several chunks
		chunks := ts.build()
		if len(chunks) < 2 {
			t.Fatalf("%d chunks, want the mesh split", len(chunks))
		}
		where := make([]int, len(ts.td.Cells))
		for i := range where {
			where[i] = -1
		}
		for ci, ch := range chunks {
			if len(ch.cell) > maxChunkVert || len(ch.verts) != 3*len(ch.cell) || len(ch.normals) != 3*len(ch.cell) || len(ch.kind) != len(ch.cell) {
				t.Fatalf("chunk %d malformed", ci)
			}
			for _, c := range ch.cell {
				if where[c] != -1 && where[c] != ci {
					t.Fatalf("tile %d split across chunks", c)
				}
				where[c] = ci
			}
			pos := func(i int) mathx.Vec3 {
				return mathx.V3(float64(ch.verts[3*i]), float64(ch.verts[3*i+1]), float64(ch.verts[3*i+2]))
			}
			for f := 0; f < len(ch.indices); f += 3 {
				i, j, k := int(ch.indices[f]), int(ch.indices[f+1]), int(ch.indices[f+2])
				if ch.cell[i] != ch.cell[j] || ch.cell[i] != ch.cell[k] {
					t.Fatalf("a triangle spans tiles")
				}
				a, b, c := pos(i), pos(j), pos(k)
				n := b.Sub(a).Cross(c.Sub(a))
				nv := mathx.V3(float64(ch.normals[3*i]), float64(ch.normals[3*i+1]), float64(ch.normals[3*i+2]))
				if n.Len() > 1e-9 && n.Dot(nv) < 0 {
					t.Fatalf("tile %d kinds %d%d%d triangle %v %v %v (area %g) wound against its normal %v (dot %g)", ch.cell[i], ch.kind[i], ch.kind[j], ch.kind[k], a, b, c, n.Len(), nv, n.Norm().Dot(nv))
				}
			}
		}
		for c, w := range where {
			if w < 0 {
				t.Fatalf("cell %d has no tile", c)
			}
		}
	}
}

// The query surface is the drawn surface: a point near every corner
// of a face is where surfaceAt-style projection puts its direction. That is what keeps
// decals (V1/V2/V3), metal pads and lifted units on the tiles.
func TestTileSurfaceMatchesMesh(t *testing.T) {
	{
		ts := tileTerrain(t, 4, 4)
		for _, ch := range ts.build() {
			vert := func(u uint16) mathx.Vec3 {
				i := int(u)
				return mathx.V3(float64(ch.verts[3*i]), float64(ch.verts[3*i+1]), float64(ch.verts[3*i+2]))
			}
			for f := 0; f < len(ch.indices); f += 3 {
				i, j := ch.indices[f], ch.indices[f+1] // the middle of the tile, and a corner of its rim
				if ch.kind[i] != kindTop {
					continue
				}
				c := ch.cell[i]
				v := vert(i).Lerp(vert(j), 0.96) // the rim itself is shared with a neighbor
				p, n, cell := ts.at(v, -1)
				if cell != c {
					t.Fatalf("a face of tile %d projects into tile %d", c, cell)
				}
				if p.Dist(v) > 1e-4 {
					t.Fatalf("tile %d face at %v, surface says %v", c, v, p)
				}
				if n.Dot(v.Norm()) < 0.5 {
					t.Fatalf("tile %d surface normal %v not outward", c, n)
				}
			}
		}
	}
}

// Land keeps the land exactly on the old smooth triangles (so units,
// which the sim snaps to them, need no lift there); water is flat at sea level.
func TestFlatTilesSurface(t *testing.T) {
	ts := tileTerrain(t, 4, 4)
	pm := &planetMesh{terrain: *ts.td, loc: ts.loc, surface: ts.surface, decalHint: -1} // the pre-V6 triangle path
	r := rand.New(rand.NewPCG(5, 6))
	land, water := 0, 0
	for range 3000 {
		dir := mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1).Norm()
		p, _, c := ts.at(dir, -1)
		if ts.td.Water[c] {
			water++
			if math.Abs(p.Len()-ts.td.SeaLevel) > 0.05 { // chord sag only
				t.Fatalf("water tile %d at radius %v, sea level %v", c, p.Len(), ts.td.SeaLevel)
			}
			continue
		}
		land++
		q, _, ok := pm.surfaceAt(dir)
		if !ok || p.Dist(q) > 1e-6 {
			t.Fatalf("land tile %d: %v, smooth mesh %v", c, p, q)
		}
		// The sim's interpolated radius is not exactly the planar triangle;
		// the lift closes that small gap (it existed before V6 too).
		sim := dir.Scale(ts.loc.Interpolate(dir, ts.surface))
		lf, _ := ts.lift(dir, -1)
		if lifted := sim.Add(dir.Scale(lf)); lifted.Dist(p) > 1e-6 {
			t.Fatalf("land tile %d: lifted %v, face %v", c, lifted, p)
		}
	}
	if land == 0 || water == 0 {
		t.Fatalf("sampled %d land, %d water", land, water)
	}
}

// Picking hits the drawn surface: a ray straight down at a random direction
// hits where at says the surface is.
func TestTileRay(t *testing.T) {
	{
		ts := tileTerrain(t, 4, 4)
		r := rand.New(rand.NewPCG(9, 10))
		for range 500 {
			dir := mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1).Norm()
			center := mathx.V3(10, -20, 30)
			origin := center.Add(dir.Scale(400))
			hit, cell, ok := ts.ray(origin, dir.Scale(-1), center)
			if !ok {
				t.Fatalf("ray down at %v missed", dir)
			}
			p, _, c := ts.at(dir, -1)
			if hit.Dist(p) > 1e-3 || cell != c {
				t.Fatalf("hit %v (tile %d), surface %v (tile %d)", hit, cell, p, c)
			}
		}
	}
}
