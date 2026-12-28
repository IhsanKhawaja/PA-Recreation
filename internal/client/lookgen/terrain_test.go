package lookgen

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func testBody(t *testing.T, seed uint64, k int) (*Surface, protocol.TerrainData) {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Cliffs = seed, true
	td, _ := sim.New(cfg).Terrain(1)
	return NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), false, k), td
}

// The drawn ground may bend, but it has to agree with the sim about where
// units can go: walkable land is drawn dry and not on a cliff face, sea is
// drawn as sea, and heights stay close.
func TestSurfaceMatchesSim(t *testing.T) {
	for _, seed := range []uint64{1, 5, 7} {
		s, td := testBody(t, seed, 4)
		var n, wet, dry, steep, simSteep, water int
		worst, sum := 0.0, 0.0
		for i, c := range td.Cells {
			if td.Water[i] {
				water++
				p, _ := s.look(c)
				if p.Len() > td.SeaLevel {
					dry++
				}
				continue
			}
			for _, nb := range append([]int32{int32(i)}, td.Neighbors[i]...) { // cell centers, and halfway to the next
				if td.Water[nb] || td.Cliff[i] || td.Cliff[nb] {
					continue
				}
				d := c.Add(td.Cells[nb]).Norm()
				p, nrm := s.look(d)
				n++
				if p.Len() < td.SeaLevel {
					wet++
				}
				if nrm.Dot(d) < 0.75 {
					steep++
				}
				if math.Abs(td.Heights[i]-td.Heights[nb])/(td.Cells[i].Dist(td.Cells[nb])*td.Radius) > 0.88 {
					simSteep++
				}
				e := math.Abs(p.Len() - (td.Heights[i]+td.Heights[nb])/2)
				worst, sum = math.Max(worst, e), sum+e
			}
		}
		t.Logf("seed %d: %d walkable points: %.2f%% drawn under water, %.2f%% drawn steep (sim %.2f%%), height off by %.2f on average, %.1f at most; %.2f%% of sea cells drawn dry", seed, n,
			100*float64(wet)/float64(n), 100*float64(steep)/float64(n), 100*float64(simSteep)/float64(n), sum/float64(n), worst, 100*float64(dry)/float64(water))
		if float64(wet) > 0.005*float64(n) || float64(steep) > 0.015*float64(n) || float64(dry) > 0.015*float64(water) || sum/float64(n) > 1.2 {
			t.Errorf("seed %d: the drawn ground strays from the sim's", seed)
		}
	}
}

func (s *Surface) look(d mathx.Vec3) (p, n mathx.Vec3) {
	f, w := s.loc.Triangle(d)
	return s.At(f, d, w)
}

// Neighboring triangles are drawn from their own vertices, which must meet.
func TestSurfaceHasNoCracks(t *testing.T) {
	s, td := testBody(t, 3, 3)
	corner := make([]mathx.Vec3, len(td.Cells))
	at := []int{s.at(0, 0), s.at(s.k, 0), s.at(0, s.k)}
	for f := 0; f < len(td.Triangles); f += 3 {
		for q := range 3 {
			c, p := td.Triangles[f+q], s.pts[f/3*s.per+at[q]]
			if corner[c] == (mathx.Vec3{}) {
				corner[c] = p
			} else if corner[c].Dist(p) > 1e-6 {
				t.Fatalf("cell %d is drawn at %v and %v", c, corner[c], p)
			}
		}
	}
}

// A home planet should have most biomes, and things growing in them.
func TestBiomes(t *testing.T) {
	seen := map[Biome]int{}
	kinds := map[Species]int{}
	for _, seed := range []uint64{1, 5, 7, 9} {
		s, td := testBody(t, seed, 2)
		here := map[Biome]int{}
		land := 0
		for i, p := range s.pts {
			if p.Len() > td.SeaLevel {
				here[s.clim[i].Biome()]++
				land++
			}
		}
		n := 0
		for b, c := range here {
			seen[b] += c
			if float64(c) > 0.01*float64(land) {
				n++
			}
		}
		plants := s.Grow()
		for _, p := range plants {
			kinds[p.Kind]++
			if p.Pos.Len() < td.SeaLevel {
				t.Fatalf("a plant under water: %+v", p)
			}
		}
		t.Logf("seed %d: biomes %v, %d plants", seed, here, len(plants))
		if n < 6 {
			t.Errorf("seed %d has only %d biomes of any size", seed, n)
		}
	}
	if len(seen) != int(NumBiomes) {
		t.Errorf("only %d of %d biomes in four planets", len(seen), NumBiomes)
	}
	if len(kinds) != int(NumSpecies) {
		t.Errorf("only %d of %d species: %v", len(kinds), NumSpecies, kinds)
	}
}
