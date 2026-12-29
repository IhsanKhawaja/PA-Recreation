package planet

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func stamped(seed uint64, stamps ...planetspec.Stamp) *Planet {
	return Generate(rand.New(rand.NewPCG(seed, 9)), Params{Radius: 500, Freq: 45, WaterFraction: 0.35, MetalSpots: 24, Cliffs: true, Stamps: stamps})
}

// openGround is a flat piece of land far from everything.
func openGround(t *testing.T, pl *Planet, reach float64) mathx.Vec3 {
	t.Helper()
	near := math.Cos(reach / pl.Radius)
	best, least := mathx.Vec3{}, math.Inf(1)
	for i, c := range pl.Cells {
		if i%7 != 0 || !pl.Walkable(int32(i)) {
			continue
		}
		lo, hi, ok := math.Inf(1), 0.0, true
		for j, q := range pl.Cells {
			if q.Dot(c) > near {
				lo, hi = min(lo, pl.Heights[j]), max(hi, pl.Heights[j])
				ok = ok && pl.Walkable(int32(j))
			}
		}
		if ok && hi-lo < least {
			best, least = c, hi-lo
		}
	}
	if best == (mathx.Vec3{}) {
		t.Fatal("no open ground")
	}
	return best
}

func same(a, b *Planet) bool {
	return slices.Equal(a.Heights, b.Heights) && slices.Equal(a.Water, b.Water) && slices.Equal(a.Cliff, b.Cliff) && slices.Equal(a.MetalSpots, b.MetalSpots)
}

// Every tool does what it says where it is used, and nothing beyond its reach.
func TestStampTools(t *testing.T) {
	plain := stamped(5)
	at := openGround(t, plain, 90)
	var sea mathx.Vec3 // the deepest water
	low := math.Inf(1)
	for i, h := range plain.Heights {
		if h < low {
			sea, low = plain.Cells[i], h
		}
	}
	c := plain.CellAt(at)
	for _, x := range []struct {
		name string
		s    planetspec.Stamp
		ok   func(pl *Planet) bool
	}{
		{"hill", planetspec.Stamp{Tool: planetspec.Hill, At: at, Size: 80, Level: 0.8}, func(pl *Planet) bool { return pl.Heights[c] > plain.Heights[c]+25 && pl.Walkable(c) }},
		{"valley under the sea", planetspec.Stamp{Tool: planetspec.Hill, At: at, Size: 150, Level: -1}, func(pl *Planet) bool { return pl.Water[c] && !pl.Walkable(c) }},
		{"island", planetspec.Stamp{Tool: planetspec.Hill, At: sea, Size: 150, Level: 1}, func(pl *Planet) bool { return pl.Walkable(pl.CellAt(sea)) }},
		{"plateau", planetspec.Stamp{Tool: planetspec.Plateau, At: at, Size: 80, Level: 1}, func(pl *Planet) bool { return pl.Walkable(c) && pl.CliffCount() > plain.CliffCount()+10 }},
		{"crater", planetspec.Stamp{Tool: planetspec.Crater, At: at, Size: 80, Level: 0.5}, func(pl *Planet) bool { return pl.Heights[c] < plain.Heights[c]-6 }},
		{"platform", planetspec.Stamp{Tool: planetspec.Platform, At: at, Size: 60, Level: 0}, func(pl *Planet) bool {
			return len(pl.Plates) == 1 && pl.Heights[c] == pl.Plates[0].Top && pl.Ground[c] == plain.Heights[c] && pl.Walkable(c)
		}},
		{"platform at sea", planetspec.Stamp{Tool: planetspec.Platform, At: sea, Size: 60, Level: -1}, func(pl *Planet) bool {
			q := pl.CellAt(sea)
			return pl.Walkable(q) && pl.Heights[q] > pl.SeaLevel+3 && pl.Heights[q] < pl.SeaLevel+6
		}},
		{"deposit", planetspec.Stamp{Tool: planetspec.Deposit, At: at, Size: 20}, func(pl *Planet) bool { return slices.Contains(pl.MetalSpots, c) }},
		{"no metal", planetspec.Stamp{Tool: planetspec.NoMetal, At: plain.Cells[plain.MetalSpots[0]], Size: 100}, func(pl *Planet) bool {
			return !slices.Contains(pl.MetalSpots, plain.MetalSpots[0]) && len(pl.MetalSpots) < len(plain.MetalSpots)
		}},
		{"trees", planetspec.Stamp{Tool: planetspec.Trees, At: at, Size: 50, Level: 1}, func(pl *Planet) bool { return same(pl, plain) && len(pl.Growth) == 1 && pl.Growth[0].Amount == 1 }},
		{"landing", planetspec.Stamp{Tool: planetspec.Landing, At: at, Size: 50}, func(pl *Planet) bool { return same(pl, plain) && slices.Equal(pl.Landings, []int32{c}) }},
	} {
		pl := stamped(5, x.s)
		if !x.ok(pl) {
			t.Errorf("%s: didn't do it", x.name)
		}
		if !same(pl, stamped(5, x.s)) {
			t.Errorf("%s: another planet the second time", x.name)
		}
		far := math.Cos((x.s.Size*1.5 + 20) / 500)
		for i := range pl.Cells {
			if pl.Cells[i].Dot(x.s.At) < far && (pl.Heights[i] != plain.Heights[i] || pl.Cliff[i] != plain.Cliff[i] || pl.Water[i] != plain.Water[i]) {
				t.Errorf("%s: cell %d far away changed", x.name, i)
				break
			}
		}
		checkMetalGroups(t, x.name, pl)
	}
	// Flatten over the steepest cliffs there are opens them.
	var cliff int32
	for i, on := range plain.Cliff {
		if on {
			cliff = int32(i)
		}
	}
	flat := stamped(5, planetspec.Stamp{Tool: planetspec.Flatten, At: plain.Cells[cliff], Size: 60, Level: 1})
	if !flat.Walkable(cliff) || plain.Walkable(cliff) {
		t.Error("a levelled cliff is still one")
	}
}

func checkMetalGroups(t *testing.T, name string, pl *Planet) {
	t.Helper()
	seen := make([]int, len(pl.MetalSpots))
	for _, g := range pl.MetalClusters {
		if len(g.Spots) == 0 || !pl.Walkable(g.Center) {
			t.Errorf("%s: metal group %+v", name, g)
		}
		for _, s := range g.Spots {
			seen[s]++
		}
	}
	for i, n := range seen {
		if n != 1 || !pl.Walkable(pl.MetalSpots[i]) {
			t.Errorf("%s: metal spot %d is in %d groups, walkable %v", name, i, n, pl.Walkable(pl.MetalSpots[i]))
		}
	}
	if !slices.IsSorted(pl.MetalSpots) {
		t.Errorf("%s: metal spots out of order", name)
	}
}

// A platform can be walked onto over its ramps and nowhere else, whatever its
// shape and height, and there is room on top. The lowest is only a step high.
func TestPlatformRamps(t *testing.T) {
	plain := stamped(5)
	at := openGround(t, plain, 170)
	c := plain.CellAt(at)
	for _, size := range []float64{36, 60, 100, 140} {
		for _, level := range []float64{-1, -0.3, 0.4, 1} {
			for _, style := range []uint8{0, planetspec.PlateRound, planetspec.Ramps1, planetspec.Ramps1 | planetspec.PlateRound, planetspec.Ramps2, planetspec.Ramps4 | planetspec.PlateRound} {
				for _, turn := range []float64{0, 0.6} {
					s := planetspec.Stamp{Tool: planetspec.Platform, At: at, Size: size, Level: level, Style: style, Turn: turn}
					pl := stamped(5, s)
					comp := pl.LandComponents()
					top := 0
					for i := range pl.Cells {
						if pl.Walkable(int32(i)) && pl.Heights[i] == pl.Plates[0].Top && comp[i] == comp[c] {
							top++
						}
					}
					if want := int(size * size / 156 * 0.8); top < min(want, 20) {
						t.Errorf("size %v, level %v, style %d, turn %v: %d cells to build on, want %d", size, level, style, turn, top, want)
					}
					joined := comp[c] == largestComponent(comp)
					if joined != (planetspec.Ramps(style) > 0) && level > -1 {
						t.Errorf("size %v, level %v, style %d, turn %v: joined to the land %v", size, level, style, turn, joined)
					}
				}
			}
		}
	}
	// Two that overlap at the lowest level are one floor.
	side := newFrame(planetspec.Stamp{At: at}, 500, 1)
	next := at.Scale(math.Cos(90.0 / 500)).Add(side.ex.Scale(math.Sin(90.0 / 500))).Norm()
	pl := stamped(5, planetspec.Stamp{Tool: planetspec.Platform, At: at, Size: 50, Level: 0}, planetspec.Stamp{Tool: planetspec.Platform, At: next, Size: 50, Level: -1})
	comp := pl.LandComponents()
	if pl.Plates[0].Top != pl.Plates[1].Top || comp[c] < 0 || comp[c] != comp[pl.CellAt(next)] {
		t.Errorf("two platforms side by side: tops %v and %v, parts %d and %d", pl.Plates[0].Top, pl.Plates[1].Top, comp[c], comp[pl.CellAt(next)])
	}
}

// Whatever is stamped where, the ground stays in its range and every cell is
// what its height says.
func TestStampsAnywhere(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	for i := range 6 {
		var stamps []planetspec.Stamp
		for range 60 {
			tool := planetspec.Tool(1 + rng.IntN(int(planetspec.Landing)))
			r := tool.Sizes()
			style := uint8(0)
			if tool == planetspec.Platform {
				style = uint8(rng.IntN(8))
			}
			stamps = append(stamps, planetspec.Stamp{Tool: tool, Style: style, At: mathx.V3(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()).Norm(),
				Size: r.Min + rng.Float64()*(r.Max-r.Min), Level: rng.Float64()*2 - 1, Turn: rng.Float64() * 6})
		}
		pl := stamped(uint64(i), stamps...)
		for j, h := range pl.Heights {
			if !(h >= 500*0.8399 && h <= 500*1.1601) || pl.Water[j] != (h < pl.SeaLevel) || pl.Water[j] && pl.Cliff[j] {
				t.Fatalf("cell %d: height %v, water %v, cliff %v, sea %v", j, h, pl.Water[j], pl.Cliff[j], pl.SeaLevel)
			}
		}
		checkMetalGroups(t, "anywhere", pl)
	}
}
