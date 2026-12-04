package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Both starts score about the same (metal nearby on the same landmass, land
// around), they share a landmass, they stay far apart, and the old rule's
// bias is gone: the first player isn't systematically the one with the
// better start. Starts next to metal clusters (M3) are at least
// spawnClusterMinAngle apart.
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
		if ang := a.Pos.Norm().AngleTo(b.Pos.Norm()); ang < spawnClusterMinAngle-1e-9 {
			t.Errorf("seed %d: starts %.2f rad apart, want >= %.2f", seed, ang, spawnClusterMinAngle)
		}
		switch {
		case sa > sb:
			firstBetter++
		case sb > sa:
			secondBetter++
		}
	}
	// M3: metal is in clusters of 3 at the default size, and a cluster in
	// the half-weight band counts 1.5, so scores move in coarser steps than
	// with single spots (main had 0.5 here). Seeds 1–40 give a worst of 0.57.
	if worst > 0.75 {
		t.Errorf("worst start score difference %.2f, want <= 0.75", worst)
	}
	if firstBetter == 0 && secondBetter > 4 || secondBetter == 0 && firstBetter > 4 {
		t.Errorf("one side always has the better start: first %d, second %d", firstBetter, secondBetter)
	}
	t.Logf("worst score difference %.2f; better start: first %d, second %d", worst, firstBetter, secondBetter)
}

// M3: on the three setup sizes, both starts sit next to a metal cluster (a full
// cluster within spawnClose), and the metal within spawnNear differs by at most
// one cluster per seed and by under half a cluster on average. Metal comes in
// clumps, so one cluster is the smallest step the pair search can balance;
// the average bound catches a systematic tilt.
func TestStartsNearComparableMetal(t *testing.T) {
	const seeds = 12
	for _, f := range []int{45, 64, 80} {
		total := 0
		size := 0
		for seed := uint64(1); seed <= seeds; seed++ {
			cfg := DefaultConfig()
			cfg.Seed, cfg.Freq = seed, f
			w := New(cfg)
			pl := w.Bodies[0].Terrain
			size = planet.ClusterSizeFor(len(pl.Cells))
			comp := landComponents(pl)
			within := func(c int32, r float64) int {
				n := 0
				for _, m := range pl.MetalSpots {
					if comp[m] == comp[c] && float64(pl.Cells[m].AngleTo(pl.Cells[c])*pl.Radius) <= r {
						n++
					}
				}
				return n
			}
			a, b := w.Unit(w.Players[0].Commander).Cell, w.Unit(w.Players[1].Commander).Cell
			if ca, cb := within(a, spawnClose), within(b, spawnClose); ca < size || cb < size {
				t.Errorf("freq %d seed %d: %d and %d spots within %.0f, want >= %d each", f, seed, ca, cb, spawnClose, size)
			}
			na, nb := within(a, spawnNear), within(b, spawnNear)
			d := max(na-nb, nb-na)
			if d > size {
				t.Errorf("freq %d seed %d: %d vs %d spots within %.0f, want a difference <= %d", f, seed, na, nb, spawnNear, size)
			}
			total += d
		}
		if mean := float64(total) / seeds; mean > float64(size)/2 {
			t.Errorf("freq %d: mean metal difference %.2f spots, want <= %.1f", f, mean, float64(size)/2)
		}
	}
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
