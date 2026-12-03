package planet

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

func rngFor(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed+1)) }

func defaultParams() Params {
	return Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 24}
}

func TestIcosphereTopology(t *testing.T) {
	for level := 0; level <= 5; level++ {
		ico := NewIcosphere(level)
		if got, want := len(ico.Verts), VertexCount(level); got != want {
			t.Fatalf("level %d: %d verts, want %d", level, got, want)
		}
		if got, want := len(ico.Triangles)/3, 20*(1<<(2*level)); got != want {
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
	ico := NewIcosphere(3)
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
		// 0.15 rad ≈ 75 world units on a 500-radius planet: clearly separate.
		if s := pl.MinMetalSpacing(); s < 0.15 {
			t.Errorf("seed %d: metal spots only %.3f rad apart", seed, s)
		}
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
