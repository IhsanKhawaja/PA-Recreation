package geo_test

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// One tile per cell, 12 pentagons and the rest hexagons, each tile closed
// (its corner ring walks all the cell's triangles once), convex, wound
// counter-clockwise from outside, and its edges shared with the right neighbor.
func TestDualTiles(t *testing.T) {
	// level >= 100: geodesic frequency level-100 (T1)
	for _, level := range []int{0, 1, 3, 5, 107, 145} {
		var ico *planet.Icosphere
		if level >= 100 {
			ico = planet.NewGeodesic(level - 100)
		} else {
			ico = planet.NewIcosphere(level)
		}
		d := geo.NewDual(ico.Verts, ico.Triangles)
		if len(d.Tiles) != len(ico.Verts) || len(d.Corners) != len(ico.Triangles)/3 {
			t.Fatalf("level %d: %d tiles for %d cells, %d corners for %d triangles", level, len(d.Tiles), len(ico.Verts), len(d.Corners), len(ico.Triangles)/3)
		}
		pent := 0
		for c, tile := range d.Tiles {
			switch len(tile) {
			case 5:
				pent++
			case 6:
			default:
				t.Fatalf("level %d: tile %d has %d corners", level, c, len(tile))
			}
			// Closed: the ring visits every triangle touching c exactly once,
			// and its neighbors are exactly the cell's neighbors.
			seen := map[int32]bool{}
			for _, tr := range tile {
				if seen[tr] || !slices.Contains(ico.Triangles[3*tr:3*tr+3], int32(c)) {
					t.Fatalf("level %d: tile %d ring bad at triangle %d", level, c, tr)
				}
				seen[tr] = true
			}
			if got, want := sorted(d.Across[c]), sorted(ico.Neighbors[c]); !reflect.DeepEqual(got, want) {
				t.Fatalf("level %d: tile %d across %v, neighbors %v", level, c, got, want)
			}
			up := ico.Verts[c]
			n := len(tile)
			for k := range n {
				p0, p1, p2 := d.Corners[tile[k]], d.Corners[tile[(k+1)%n]], d.Corners[tile[(k+2)%n]]
				if turn := p1.Sub(p0).Cross(p2.Sub(p1)).Dot(up); turn <= 0 {
					t.Fatalf("level %d: tile %d not convex/CCW at corner %d (%g)", level, c, k, turn)
				}
				// The edge k..k+1 seen from the neighbor across it runs the other way.
				nb := d.Across[c][k]
				nt := d.Tiles[nb]
				j := slices.Index(nt, tile[(k+1)%n])
				if j < 0 || nt[(j+1)%len(nt)] != tile[k] || d.Across[nb][j] != int32(c) {
					t.Fatalf("level %d: edge %d of tile %d not mirrored by tile %d", level, k, c, nb)
				}
			}
		}
		if pent != 12 {
			t.Fatalf("level %d: %d pentagons, want 12", level, pent)
		}
	}
}

// Tiles are the cells' Voronoi regions: every corner is equidistant from its
// three cells, and points inside a tile have that cell as Nearest. This is
// what makes the drawn tiles match the nav cells.
func TestDualTilesMatchNearest(t *testing.T) {
	loc, ico := locatorFor(5)
	d := geo.NewDual(ico.Verts, ico.Triangles)
	for tr, p := range d.Corners {
		a, b, c := ico.Verts[ico.Triangles[3*tr]], ico.Verts[ico.Triangles[3*tr+1]], ico.Verts[ico.Triangles[3*tr+2]]
		da, db, dc := p.Dot(a), p.Dot(b), p.Dot(c)
		if math.Abs(da-db) > 1e-12 || math.Abs(da-dc) > 1e-12 {
			t.Fatalf("corner %d not equidistant: %g %g %g", tr, da, db, dc)
		}
	}
	r := rand.New(rand.NewPCG(3, 4))
	for range 5000 {
		c := r.IntN(len(ico.Verts))
		tile := d.Tiles[c]
		k := r.IntN(len(tile))
		// A random point strictly inside the wedge (center, corner k, corner k+1).
		u, v := r.Float64()*0.98+0.01, r.Float64()*0.98+0.01
		if u+v > 0.99 {
			u, v = 0.99-u, 0.99-v
			u, v = max(u, 0.005), max(v, 0.005)
		}
		p := ico.Verts[c].Scale(1 - u - v).Add(d.Corners[tile[k]].Scale(u)).Add(d.Corners[tile[(k+1)%len(tile)]].Scale(v))
		if got := loc.Nearest(p); got != int32(c) {
			// Allow only float ties right on a border.
			if math.Abs(ico.Verts[got].Dot(p.Norm())-ico.Verts[c].Dot(p.Norm())) > 1e-12 {
				t.Fatalf("point in tile %d has Nearest %d", c, got)
			}
		}
	}
}

func TestDualDeterministic(t *testing.T) {
	ico := planet.NewIcosphere(4)
	if !reflect.DeepEqual(geo.NewDual(ico.Verts, ico.Triangles), geo.NewDual(ico.Verts, ico.Triangles)) {
		t.Fatal("NewDual is not deterministic")
	}
}

func sorted(s []int32) []int32 {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
