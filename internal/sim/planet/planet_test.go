package planet

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func rngFor(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed+1)) }

func defaultParams() Params {
	return Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 24}
}

func TestIcosphereTopology(t *testing.T) {
	for level := 0; level <= 5; level++ {
		checkTopology(t, NewIcosphere(level), level, VertexCount(level), 20*(1<<(2*level)))
	}
}

// T1: frequency-n geodesic spheres have 10·n²+2 cells and the same topology.
func TestGeodesicTopology(t *testing.T) {
	if got := GeodesicVertexCount(45); got != 20252 {
		t.Fatalf("GeodesicVertexCount(45) = %d, want 20252", got)
	}
	if got := GeodesicVertexCount(32); got != VertexCount(5) {
		t.Fatalf("frequency 32 has %d cells, level 5 has %d", got, VertexCount(5))
	}
	for _, n := range []int{1, 2, 3, 7, 23, 45} {
		checkTopology(t, NewGeodesic(n), n, GeodesicVertexCount(n), 20*n*n)
		checkWinding(t, NewGeodesic(n))
	}
}

// The geodesic mesh is built from slices in a fixed traversal order, so two
// builds are identical (vertex order, triangles, neighbors).
func TestGeodesicDeterministic(t *testing.T) {
	a, b := NewGeodesic(45), NewGeodesic(45)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("two NewGeodesic(45) builds differ")
	}
	// Pin the order itself, not just run-to-run equality: corners first,
	// then the first edge's vertices.
	if a.Verts[0] != NewIcosphere(0).Verts[0] || a.Triangles[0] != 0 {
		t.Fatalf("unexpected first vertex/triangle: %v %d", a.Verts[0], a.Triangles[0])
	}
}

// Cells stay roughly even in size: the largest cell's nearest-neighbor gap
// is under 1.5× the smallest's (flat-face subdivision bunches cells near the
// icosahedron's corners a little).
func TestGeodesicCellSpread(t *testing.T) {
	g := NewGeodesic(45)
	lo, hi := math.Inf(1), 0.0
	for i, nb := range g.Neighbors {
		for _, j := range nb {
			d := g.Verts[i].AngleTo(g.Verts[j])
			lo, hi = math.Min(lo, d), math.Max(hi, d)
		}
	}
	if hi/lo > 1.5 {
		t.Fatalf("edge length spread %.3f (min %g, max %g)", hi/lo, lo, hi)
	}
}

func checkTopology(t *testing.T, ico *Icosphere, level, wantVerts, wantTris int) {
	t.Helper()
	{
		if got, want := len(ico.Verts), wantVerts; got != want {
			t.Fatalf("level %d: %d verts, want %d", level, got, want)
		}
		if got, want := len(ico.Triangles)/3, wantTris; got != want {
			t.Fatalf("level %d: %d tris, want %d", level, got, want)
		}
		fives := 0
		for i, nb := range ico.Neighbors {
			switch len(nb) {
			case 5:
				fives++
			case 6:
			default:
				t.Fatalf("level %d: vertex %d has %d neighbors", level, i, len(nb))
			}
			for _, j := range nb {
				if !containsInt32(ico.Neighbors[j], int32(i)) {
					t.Fatalf("neighbor relation not symmetric: %d -> %d", i, j)
				}
			}
		}
		if fives != 12 {
			t.Fatalf("level %d: %d pentagon cells, want 12", level, fives)
		}
		for i, v := range ico.Verts {
			if math.Abs(v.Len()-1) > 1e-9 {
				t.Fatalf("vertex %d not unit length: %v", i, v.Len())
			}
		}
	}
}

// Triangles must wind counter-clockwise seen from outside (normal points outward),
// or the client would back-face cull the planet.
func TestTriangleWinding(t *testing.T) {
	checkWinding(t, NewIcosphere(3))
}

func checkWinding(t *testing.T, ico *Icosphere) {
	t.Helper()
	for f := 0; f < len(ico.Triangles); f += 3 {
		a, b, c := ico.Verts[ico.Triangles[f]], ico.Verts[ico.Triangles[f+1]], ico.Verts[ico.Triangles[f+2]]
		n := b.Sub(a).Cross(c.Sub(a))
		if n.Dot(a.Add(b).Add(c)) <= 0 {
			t.Fatalf("triangle %d winds inward", f/3)
		}
	}
}

func containsInt32(s []int32, v int32) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestWaterFraction(t *testing.T) {
	for _, frac := range []float64{0.2, 0.35, 0.6} {
		p := defaultParams()
		p.WaterFraction = frac
		pl := Generate(rngFor(3), p)
		got := float64(pl.WaterCount()) / float64(len(pl.Cells))
		if math.Abs(got-frac) > 0.01 {
			t.Errorf("water fraction %.3f, want %.2f±0.01", got, frac)
		}
		for i, h := range pl.Heights {
			if pl.Water[i] != (h < pl.SeaLevel) {
				t.Fatalf("cell %d: Water=%v but height %v vs sea %v", i, pl.Water[i], h, pl.SeaLevel)
			}
		}
	}
}

func TestHeightsWithinRelief(t *testing.T) {
	pl := Generate(rngFor(5), defaultParams())
	for i, h := range pl.Heights {
		if h < 500*(1-defaultRelief)-1e-9 || h > 500*(1+defaultRelief)+1e-9 {
			t.Fatalf("cell %d height %v outside relief band", i, h)
		}
	}
}

func TestMetalSpots(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		pl := Generate(rngFor(seed), defaultParams())
		if len(pl.MetalSpots) != 24 {
			t.Fatalf("seed %d: %d metal spots, want 24", seed, len(pl.MetalSpots))
		}
		for _, c := range pl.MetalSpots {
			if pl.Water[c] {
				t.Fatalf("seed %d: metal spot on water cell %d", seed, c)
			}
		}
		// Spots in a cluster are clusterSpotGap (20) world units apart: two
		// extractors (radius 6) never overlap.
		if s := float64(pl.MinMetalSpacing() * pl.Radius); s < clusterSpotGap-1e-9 {
			t.Errorf("seed %d: metal spots only %.1f units apart", seed, s)
		}
	}
}

// M3: on the three setup sizes (W1: 45/64/80), every spot belongs to exactly
// one cluster and lies within ClusterRadius of its center; bigger planets get
// fewer clusters with more spots each.
func TestMetalClusters(t *testing.T) {
	prevCount, prevSize := 1<<30, 0
	for _, f := range []int{45, 64, 80} {
		counts := map[int]bool{}
		for seed := uint64(1); seed <= 4; seed++ {
			p := defaultParams()
			p.Freq = f
			pl := Generate(rngFor(seed), p)
			if len(pl.MetalSpots) != 24 {
				t.Fatalf("freq %d seed %d: %d spots, want 24", f, seed, len(pl.MetalSpots))
			}
			owner := make([]int, len(pl.MetalSpots))
			for i := range owner {
				owner[i] = -1
			}
			minSize := 1 << 30
			for ci, c := range pl.MetalClusters {
				if ci > 0 && pl.MetalClusters[ci-1].Center >= c.Center {
					t.Fatalf("freq %d seed %d: clusters not sorted by center", f, seed)
				}
				if slices.Contains(pl.MetalSpots, c.Center) {
					t.Errorf("freq %d seed %d: cluster center %d is a metal spot", f, seed, c.Center)
				}
				minSize = min(minSize, len(c.Spots))
				for _, s := range c.Spots {
					if owner[s] >= 0 {
						t.Fatalf("freq %d seed %d: spot %d in two clusters", f, seed, s)
					}
					owner[s] = ci
					if d := float64(pl.Cells[pl.MetalSpots[s]].AngleTo(pl.Cells[c.Center]) * pl.Radius); d > ClusterRadius+1e-9 {
						t.Errorf("freq %d seed %d: spot %.1f units from its cluster center, want <= %.0f", f, seed, d, ClusterRadius)
					}
				}
			}
			if slices.Contains(owner, -1) {
				t.Fatalf("freq %d seed %d: a spot is in no cluster", f, seed)
			}
			n := len(pl.MetalClusters)
			counts[n] = true
			if n >= prevCount || minSize <= prevSize {
				t.Errorf("freq %d seed %d: %d clusters (smallest %d spots); smaller planet had %d clusters of %d",
					f, seed, n, minSize, prevCount, prevSize)
			}
			if want := 24 / ClusterSizeFor(len(pl.Cells)); n != want || minSize != 24/want {
				t.Errorf("freq %d seed %d: %d clusters, smallest %d spots; want %d of %d", f, seed, n, minSize, want, 24/want)
			}
		}
		if len(counts) != 1 {
			t.Fatalf("freq %d: cluster count varies by seed: %v", f, counts)
		}
		prevCount = 24 / ClusterSizeFor(GeodesicVertexCount(f))
		prevSize = 24 / prevCount
	}
}

// The first two clusters are an anchor pair far apart on the largest
// landmass, so two players can both start near metal (spawn.go).
func TestMetalClusterAnchorsFarApart(t *testing.T) {
	for seed := uint64(1); seed <= 4; seed++ {
		p := defaultParams()
		p.Freq = 80
		pl := Generate(rngFor(seed), p)
		best := 0.0
		for i, a := range pl.MetalClusters {
			for _, b := range pl.MetalClusters[i+1:] {
				best = max(best, pl.Cells[a.Center].AngleTo(pl.Cells[b.Center]))
			}
		}
		if best < 0.8*math.Pi {
			t.Errorf("seed %d: farthest clusters only %.2f rad apart", seed, best)
		}
	}
}

func TestMetalClustersDeterministic(t *testing.T) {
	p := defaultParams()
	p.Freq = 64
	a, b := Generate(rngFor(7), p), Generate(rngFor(7), p)
	if !reflect.DeepEqual(a.MetalClusters, b.MetalClusters) || !reflect.DeepEqual(a.MetalSpots, b.MetalSpots) {
		t.Fatal("same seed produced different metal clusters")
	}
}

func TestDeterministic(t *testing.T) {
	a := Generate(rngFor(42), defaultParams())
	b := Generate(rngFor(42), defaultParams())
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed produced different planets")
	}
	c := Generate(rngFor(43), defaultParams())
	if reflect.DeepEqual(a.Heights, c.Heights) {
		t.Fatal("different seeds produced identical heights")
	}
}

func BenchmarkGenerateLevel5(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Generate(rngFor(1), defaultParams())
	}
}

func BenchmarkGenerateFreq45(b *testing.B) {
	p := defaultParams()
	p.Freq = 45
	for range b.N {
		Generate(rngFor(1), p)
	}
}

func BenchmarkGenerateLevel6(b *testing.B) {
	p := defaultParams()
	p.Subdiv = 6
	for i := 0; i < b.N; i++ {
		Generate(rngFor(1), p)
	}
}

func TestPointQueries(t *testing.T) {
	pl := Generate(rngFor(11), defaultParams())
	for _, c := range []int32{0, 100, 5000, int32(len(pl.Cells) - 1)} {
		d := pl.Cells[c]
		if got := pl.CellAt(d.Scale(pl.Heights[c])); got != c {
			t.Errorf("CellAt(cell %d position) = %d", c, got)
		}
		if got := pl.CellAtFrom(d, 0); got != c {
			t.Errorf("CellAtFrom(cell %d, hint 0) = %d", c, got)
		}
		if got := pl.HeightAt(d); math.Abs(got-pl.Heights[c]) > 1e-9 {
			t.Errorf("HeightAt(cell %d) = %v want %v", c, got, pl.Heights[c])
		}
		if pl.WaterAt(d) != pl.Water[c] {
			t.Errorf("WaterAt(cell %d) disagrees with Water", c)
		}
	}
	// Between two neighbors, height lies between theirs (it is interpolated).
	a := int32(200)
	b := pl.Neighbors[a][0]
	mid := pl.Cells[a].Add(pl.Cells[b]).Norm()
	h := pl.HeightAtFrom(mid, a)
	lo, hi := min(pl.Heights[a], pl.Heights[b]), max(pl.Heights[a], pl.Heights[b])
	if h < lo-1e-9 || h > hi+1e-9 {
		t.Errorf("edge midpoint height %v not within [%v, %v]", h, lo, hi)
	}
}
