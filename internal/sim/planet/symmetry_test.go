package planet

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Every part of a planet has exactly the same heights, water, cliffs, ways and metal.
func TestPartsAreEqual(t *testing.T) {
	kinds := []protocol.PlanetKind{protocol.KindEarth, protocol.KindLush, protocol.KindMetal, protocol.KindVolcano, protocol.KindMoon}
	for _, parts := range planetspec.Parts[1:] {
		for seed := uint64(1); seed <= 6; seed++ {
			t.Run(fmt.Sprintf("%d/%d", parts, seed), func(t *testing.T) {
				t.Parallel()
				rng := rand.New(rand.NewPCG(seed, 7))
				freq := []int{27, 45, 54}[seed%3]
				p := Params{Radius: 500, Freq: freq, WaterFraction: 0.25, MetalSpots: 48, Cliffs: true, Kind: kinds[seed%5], Parts: parts,
					Shape: Shape{Craters: float64(seed%3) / 2, Plateaus: 0.5, Ravines: 0.5}, Depth: 0.5}
				pl := Generate(rng, p)
				if pl.Parts() != parts {
					t.Fatalf("it has %d parts", pl.Parts())
				}
				metal := func(what string) {
					spot := make([]bool, len(pl.Cells))
					for _, c := range pl.MetalSpots {
						spot[c] = true
					}
					in := 0
					for _, mc := range pl.MetalClusters {
						in += len(mc.Spots)
					}
					if in != len(pl.MetalSpots) || len(pl.MetalSpots)%parts != 0 {
						t.Errorf("%s: %d spots, %d of them in clusters", what, len(pl.MetalSpots), in)
					}
					for turn, to := range pl.parts.to {
						hit := make([]bool, len(pl.Cells))
						for i, c := range to {
							if hit[c] {
								t.Fatalf("turn %d takes two cells to cell %d", turn, c)
							}
							hit[c] = true
							if pl.Cells[c].Dist(pl.parts.turns[turn].Of(pl.Cells[i])) > 1e-9 {
								t.Fatalf("turn %d takes cell %d beside cell %d", turn, i, c)
							}
							if pl.Heights[c] != pl.Heights[i] || pl.Water[c] != pl.Water[i] || pl.Cliff[c] != pl.Cliff[i] || spot[c] != spot[i] {
								t.Fatalf("%s: cell %d and its image %d differ: %v %v, %v %v, %v %v, %v %v", what, i, c,
									pl.Heights[i], pl.Heights[c], pl.Water[i], pl.Water[c], pl.Cliff[i], pl.Cliff[c], spot[i], spot[c])
							}
						}
					}
				}
				metal("as made")
				if n := len(pl.MetalSpots); n < 30 || n > 66 {
					t.Errorf("%d metal spots, asked for 48", n)
				}
				for i, h := range pl.Heights {
					if h < 500*0.8 || h > 500*1.2 || math.IsNaN(h) {
						t.Fatalf("cell %d is %v high", i, h)
					}
				}
				was := len(pl.MetalSpots)
				pl.FillMetal(rng, 40, 3, nil)
				metal("filled up")
				if len(pl.MetalSpots) <= was && parts < 12 {
					t.Errorf("nothing was added to %d spots", was)
				}
			})
		}
	}
}

// Deep water is deep and shallow water shallow, and the coast stays where it is.
func TestDepth(t *testing.T) {
	make := func(depth float64) *Planet {
		return Generate(rand.New(rand.NewPCG(3, 7)), Params{Radius: 500, Freq: 30, WaterFraction: 0.4, MetalSpots: 20, Cliffs: true, Depth: depth})
	}
	deepest := func(pl *Planet) float64 { return pl.SeaLevel - slices.Min(pl.Heights) }
	usual, deep, flat := make(0), make(1), make(-1)
	if !slices.Equal(usual.Water, deep.Water) || !slices.Equal(usual.Water, flat.Water) || !slices.Equal(usual.MetalSpots, deep.MetalSpots) {
		t.Error("the depth moves the coast or the metal")
	}
	if d := deepest(usual); math.Abs(deepest(deep)-2*d) > 1e-6 || math.Abs(deepest(flat)-d/2) > 1e-6 {
		t.Errorf("deepest: %v shallow, %v as usual, %v deep", deepest(flat), d, deepest(deep))
	}
}
