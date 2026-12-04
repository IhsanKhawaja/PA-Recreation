package planet

import (
	"reflect"
	"testing"
)

func cliffParams(freq int) Params {
	return Params{Radius: 500, Freq: freq, WaterFraction: 0.35, MetalSpots: 24, Cliffs: true}
}

// T2: same seed, same planet; cliff generation takes no draws from the
// caller's RNG (it hashes the base noise), so later draws don't shift.
func TestCliffsDeterministicAndOwnRNG(t *testing.T) {
	a := Generate(rngFor(7), cliffParams(45))
	b := Generate(rngFor(7), cliffParams(45))
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed produced different cliff planets")
	}
	r1, r2 := rngFor(7), rngFor(7)
	p := cliffParams(45)
	Generate(r1, p)
	p.Cliffs = false
	Generate(r2, p)
	if r1.Uint64() != r2.Uint64() {
		t.Fatal("cliffs changed how many draws Generate takes from the caller's RNG")
	}
	c := Generate(rngFor(8), cliffParams(45))
	if reflect.DeepEqual(a.Cliff, c.Cliff) {
		t.Fatal("different seeds produced identical cliffs")
	}
}

// T2: cliffs exist on every setup size, never on water, heights stay in the
// relief band and consistent with Water, metal sits on walkable cells, and
// ramps leave exactly one walkable region per landmass (cliffs never seal
// off land that water doesn't).
func TestCliffsShapeAndConnectivity(t *testing.T) {
	for _, freq := range []int{45, 64, 80} {
		for seed := uint64(1); seed <= 6; seed++ {
			pl := Generate(rngFor(seed), cliffParams(freq))
			n := len(pl.Cells)
			land := n - pl.WaterCount()
			cliffs := pl.CliffCount()
			if frac := float64(cliffs) / float64(land); frac < 0.02 || frac > 0.25 {
				t.Errorf("freq %d seed %d: %d cliff cells = %.1f%% of land, want 2–25%%", freq, seed, cliffs, 100*frac)
			}
			for i, h := range pl.Heights {
				if pl.Cliff[i] && pl.Water[i] {
					t.Fatalf("freq %d seed %d: cell %d is water and cliff", freq, seed, i)
				}
				if pl.Water[i] != (h < pl.SeaLevel) {
					t.Fatalf("freq %d seed %d: cell %d Water=%v but height %v vs sea %v", freq, seed, i, pl.Water[i], h, pl.SeaLevel)
				}
				if h < 500*(1-defaultRelief)-1e-9 || h > 500*(1+defaultRelief)+1e-9 {
					t.Fatalf("freq %d seed %d: cell %d height %v outside relief band", freq, seed, i, h)
				}
			}
			for _, c := range pl.MetalSpots {
				if !pl.Walkable(c) {
					t.Fatalf("freq %d seed %d: metal spot %d not walkable", freq, seed, c)
				}
			}
			for _, cl := range pl.MetalClusters {
				if !pl.Walkable(cl.Center) {
					t.Fatalf("freq %d seed %d: cluster center %d not walkable", freq, seed, cl.Center)
				}
			}
			walk, mass := pl.LandComponents(), pl.landmasses()
			regionOf := map[int32]int32{} // landmass -> its one walkable region
			for i := range pl.Cells {
				if walk[i] < 0 {
					continue
				}
				if r, ok := regionOf[mass[i]]; ok && r != walk[i] {
					t.Fatalf("freq %d seed %d: landmass %d has walkable regions %d and %d (sealed off by cliffs)", freq, seed, mass[i], r, walk[i])
				}
				regionOf[mass[i]] = walk[i]
			}
		}
	}
}

// T2: a cliff is a real step: every cliff cell stands at least half a step
// above some land neighbor.
func TestCliffsAreSteps(t *testing.T) {
	pl := Generate(rngFor(3), cliffParams(45))
	half := 0.5 * cliffStep * 500
	for i, c := range pl.Cliff {
		if !c {
			continue
		}
		ok := false
		for _, nb := range pl.Neighbors[i] {
			ok = ok || !pl.Water[nb] && pl.Heights[i]-pl.Heights[nb] > half
		}
		if !ok {
			t.Fatalf("cliff cell %d has no land neighbor half a step below", i)
		}
	}
}
