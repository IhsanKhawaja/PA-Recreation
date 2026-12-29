package lookgen

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func stampedBody(t *testing.T, stamps ...planetspec.Stamp) protocol.TerrainData {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Cliffs = true
	s := planetspec.Default()
	s.Seed = 2
	for _, x := range stamps {
		s.Stamps = s.Stamps.With(x)
	}
	cfg.Planet = &s
	td, _ := sim.Preview(cfg)
	return td
}

// Units stand exactly on the platform and its ramps that are drawn, the ground
// around it stays as it was, and nothing grows through the floor.
func TestPlatesAreStoodOn(t *testing.T) {
	at := mathx.V3(0.8252, -0.3055, 0.4751).Norm()
	for _, style := range []uint8{planetspec.Ramps4, planetspec.PlateRound | planetspec.Ramps2, 0} {
		td := stampedBody(t, planetspec.Stamp{Tool: planetspec.Platform, At: at, Size: 60, Level: 0, Turn: 0.4, Style: style}, planetspec.Stamp{Tool: planetspec.Trees, At: at, Size: 150, Level: 1})
		s := NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), 4)
		plants := s.Grow()
		plates := s.Plates()
		s.Raise()
		f := newPlateFrame(&td.Platforms[0], td.Radius)
		if len(plates) != 1 {
			t.Fatalf("%d patches", len(plates))
		}
		for i, c := range td.Cells { // where a unit can be on it
			x, z, ok := f.place(c)
			if !ok || td.Cliff[i] || td.Water[i] {
				continue
			}
			p, n := s.look(c)
			if f.p.Over(x, z) <= 0 {
				if math.Abs(p.Len()-f.p.Top) > 0.05 || f.p.Over(x, z) < -5 && n.Dot(c) < 0.999 {
					t.Errorf("style %d: cell %d is on the platform, drawn at %.2f instead of %.2f", style, i, p.Len(), f.p.Top)
				}
			} else if h, on := f.p.Ramp(x, z); on && h > td.Ground[i]+1.5 && math.Abs(p.Len()-td.Heights[i]) > 1.2 {
				t.Errorf("style %d: cell %d on a ramp is drawn at %.2f, the sim has %.2f", style, i, p.Len(), td.Heights[i])
			}
		}
		// The mesh is where the ground is that is stood on.
		pos, clime := plates[0].Pos, plates[0].Clime
		for v := 0; v < len(pos)/3; v++ {
			q := V(float64(pos[3*v]), float64(pos[3*v+1]), float64(pos[3*v+2]))
			if math.IsNaN(q.Len()) || q.Dist(at.Scale(500)) > 400 {
				t.Fatalf("vertex at %v", q)
			}
			if clime[4*v+2] == plateTop && clime[4*v+3] > 1 && math.Abs(q.Len()-f.p.Top) > 0.05 {
				t.Fatalf("the top is drawn at %v, not %v", q.Len(), f.p.Top)
			}
		}
		for _, i := range plates[0].Idx {
			if int(i) >= len(pos)/3 {
				t.Fatal("an index out of range")
			}
		}
		if len(plates[0].Tri) != len(pos)/3 || len(plates[0].Aux) != 2*len(plates[0].Tri) {
			t.Error("the fog of war doesn't fit the vertices")
		}
		around := 0
		for _, p := range plants {
			x, z, ok := f.place(p.Pos.Norm())
			if !ok {
				continue
			}
			if f.p.Over(x, z) < 2 {
				t.Fatalf("style %d: a %v grows through the floor", style, p.Kind)
			}
			if math.Hypot(x, z) < 130 && !p.Kind.IsRock() {
				around++
			}
		}
		if around < 30 {
			t.Errorf("style %d: %d trees around it", style, around)
		}
	}
}

// Trees and rocks are planted and cleared where the brush was, by kind, and
// nowhere else.
func TestBrushedPlants(t *testing.T) {
	at := mathx.V3(0.8252, -0.3055, 0.4751).Norm()
	count := func(stamps ...planetspec.Stamp) (in, out map[Species]int) {
		td := stampedBody(t, stamps...)
		s := NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), 2)
		in, out = map[Species]int{}, map[Species]int{}
		for _, p := range s.Grow() {
			if far := p.Pos.Norm().Dist(at) * 500; far < 55 {
				in[p.Kind]++
			} else if far > 75 {
				out[p.Kind]++
			}
		}
		return in, out
	}
	sum := func(m map[Species]int) (n int) {
		for _, k := range m {
			n += k
		}
		return n
	}
	was, away := count()
	brush := func(tool planetspec.Tool, style uint8) planetspec.Stamp {
		return planetspec.Stamp{Tool: tool, Style: style, At: at, Size: 70, Level: 1}
	}
	for style := range uint8(NumTreeKinds) {
		in, out := count(brush(planetspec.Trees, style+1))
		if sp := treeKinds[style].sp; in[sp] < was[sp]+25 {
			t.Errorf("%d trees of kind %d, %d before", in[sp], style+1, was[sp])
		}
		if sum(out) != sum(away) {
			t.Errorf("the rest of the planet has %d plants, not %d", sum(out), sum(away))
		}
	}
	if in, _ := count(brush(planetspec.Trees, 0)); sum(in) < sum(was)+25 {
		t.Errorf("%d plants, %d before", sum(in), sum(was))
	}
	if in, _ := count(brush(planetspec.Rocks, 0)); in[Boulder] < was[Boulder]+15 {
		t.Errorf("%d rocks, %d before", in[Boulder], was[Boulder])
	}
	if in, out := count(brush(planetspec.Clear, 0)); sum(in) != 0 || sum(out) != sum(away) {
		t.Errorf("%d plants left on cleared ground", sum(in))
	}
	if in, _ := count(brush(planetspec.Clear, 0), brush(planetspec.Trees, 2)); in[Pine] < 25 || sum(in) != in[Pine] {
		t.Errorf("pines on cleared ground: %v", in)
	}
}
