package sim

import (
	"math"
	"testing"
)

// Both starts score about the same (metal nearby on the same landmass, land
// around), they share a landmass, they stay far apart, and the old rule's
// bias is gone: the first player isn't systematically the one with the
// better start.
func TestStartsAreFair(t *testing.T) {
	firstBetter, secondBetter := 0, 0
	worst := 0.0
	for seed := uint64(1); seed <= 16; seed++ {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		pl := w.Bodies[0].Terrain
		comp := landComponents(pl)
		a, b := w.Unit(w.Players[0].Commander), w.Unit(w.Players[1].Commander)
		sa, sb := startScore(pl, comp, a.Cell), startScore(pl, comp, b.Cell)
		worst = math.Max(worst, math.Abs(sa-sb))
		if comp[a.Cell] != comp[b.Cell] {
			t.Errorf("seed %d: starts on different landmasses", seed)
		}
		if ang := a.Pos.Norm().AngleTo(b.Pos.Norm()); ang < spawnMinAngle-1e-9 {
			t.Errorf("seed %d: starts %.2f rad apart, want >= %.2f", seed, ang, spawnMinAngle)
		}
		switch {
		case sa > sb:
			firstBetter++
		case sb > sa:
			secondBetter++
		}
	}
	if worst > 0.5 {
		t.Errorf("worst start score difference %.2f, want <= 0.5", worst)
	}
	if firstBetter == 0 && secondBetter > 4 || secondBetter == 0 && firstBetter > 4 {
		t.Errorf("one side always has the better start: first %d, second %d", firstBetter, secondBetter)
	}
	t.Logf("worst score difference %.2f; better start: first %d, second %d", worst, firstBetter, secondBetter)
}

// The sampled pair search is deterministic and works for odd cases.
func TestStartCellsCounts(t *testing.T) {
	for _, players := range []int{1, 2, 3} {
		cfg := DefaultConfig()
		cfg.Players = players
		a, b := New(cfg), New(cfg)
		if len(a.Units) != players {
			t.Fatalf("%d players: %d commanders", players, len(a.Units))
		}
		for i := range a.Units {
			if a.Units[i].Cell != b.Units[i].Cell {
				t.Fatalf("%d players: start %d differs between identical worlds", players, i)
			}
		}
	}
}

func TestLandComponents(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	comp := landComponents(pl)
	for i := range pl.Cells {
		if pl.Water[i] != (comp[i] < 0) {
			t.Fatalf("cell %d: water %v, component %d", i, pl.Water[i], comp[i])
		}
		for _, n := range pl.Neighbors[i] {
			if !pl.Water[i] && !pl.Water[n] && comp[i] != comp[n] {
				t.Fatalf("neighboring land cells %d and %d in different components", i, n)
			}
		}
	}
}
