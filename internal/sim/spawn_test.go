package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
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

// startsOf returns the start cells of a new world, by player, with its terrain.
func startsOf(cfg Config) ([]int32, *planet.Planet) {
	w := New(cfg)
	cells := make([]int32, len(w.Players))
	for i, p := range w.Players {
		cells[i] = w.Unit(p.Commander).Cell
	}
	return cells, w.Bodies[0].Terrain
}

// MN-3: with 3 and 4 players the starts are as fair as with 2 (scores within
// spawnMaxDiff, smooth and with cliffs, at every size), each has a full metal
// cluster in reach, no two share one, every start can walk to every other,
// and no player systematically gets the best start.
func TestGroupStartsAreFair(t *testing.T) {
	for _, m := range []struct {
		freq, seeds int
		cliffs      bool
	}{{45, 40, false}, {45, 40, true}, {64, 12, true}, {80, 12, true}} { // Small smooth, then the three sizes of the skirmish screen (the larger two passed 40 seeds too, MN-4)
		freq, seeds, cliffs := m.freq, m.seeds, m.cliffs
		for _, players := range []int{3, 4} {
			t.Run(fmt.Sprintf("freq=%d/players=%d/cliffs=%v", freq, players, cliffs), func(t *testing.T) {
				t.Parallel()
				worst, closest := 0.0, math.Inf(1)
				best := make([]int, players)
				for seed := uint64(1); seed <= uint64(seeds); seed++ {
					cfg := DefaultConfig()
					cfg.Seed, cfg.Players, cfg.Cliffs, cfg.Freq = seed, players, cliffs, freq
					cells, pl := startsOf(cfg)
					comp := landComponents(pl)
					mesh := nav.FromPlanet(pl)
					lo, hi, top := math.Inf(1), math.Inf(-1), 0
					for i, c := range cells {
						s := startScore(pl, comp, c)
						lo = min(lo, s)
						if s > hi {
							hi, top = s, i
						}
						near := 0
						for _, m := range pl.MetalSpots {
							if comp[m] == comp[c] && float64(pl.Cells[m].AngleTo(pl.Cells[c])*pl.Radius) <= spawnClose {
								near++
							}
						}
						if size := planet.ClusterSizeFor(len(pl.Cells)); near < size {
							t.Errorf("seed %d: player %d has %d metal spots within %.0f, want >= %d", seed, i+1, near, spawnClose, size)
						}
						for j, d := range cells[:i] {
							closest = min(closest, pl.Cells[c].AngleTo(pl.Cells[d]))
							if !mesh.Reachable(protocol.LayerLand, c, d) {
								t.Errorf("seed %d: no land path between the starts of players %d and %d", seed, i+1, j+1)
							}
						}
					}
					best[top]++
					worst = max(worst, hi-lo)
					if hi-lo > spawnMaxDiff {
						t.Errorf("seed %d: start scores differ by %.2f, want <= %.2f", seed, hi-lo, spawnMaxDiff)
					}
				}
				if floor := 2 * spawnClose / DefaultConfig().PlanetRadius; closest < floor-1e-9 {
					t.Errorf("closest starts %.2f rad apart, want >= %.2f", closest, floor)
				}
				for i, n := range best {
					if seeds >= 40 && n < seeds/players/3 { // 12 seeds are too few to tell
						t.Errorf("player %d has the best start on only %d of %d seeds: %v", i+1, n, seeds, best)
					}
				}
				t.Logf("worst score difference %.2f; closest starts %.0f°; best start by player %v", worst, closest*180/math.Pi, best)
			})
		}
	}
}

// Two players' starts must not move when the rule for more players changes:
// these are the cells main picked before MN-3.
func TestPairStartsUnchanged(t *testing.T) {
	for _, c := range []struct {
		seed   uint64
		freq   int
		cliffs bool
		want   []int32
	}{
		{1, 45, false, []int32{12948, 5516}},
		{2, 45, false, []int32{10844, 2815}},
		{3, 45, false, []int32{14109, 1693}},
		{1, 45, true, []int32{19249, 15730}},
		{2, 45, true, []int32{14309, 3293}},
		{3, 45, true, []int32{15495, 8201}},
		{1, 64, false, []int32{22381, 7918}},
		{2, 64, false, []int32{24779, 19014}},
		{3, 64, false, []int32{24991, 4327}},
		{1, 64, true, []int32{37632, 1281}},
		{2, 64, true, []int32{26679, 20035}},
		{3, 64, true, []int32{27770, 1052}},
		{1, 80, false, []int32{41682, 7230}},
		{2, 80, false, []int32{34496, 10456}},
		{3, 80, false, []int32{48389, 22068}},
		{1, 80, true, []int32{53655, 30646}},
		{2, 80, true, []int32{59061, 20309}},
		{3, 80, true, []int32{63383, 24161}},
	} {
		cfg := DefaultConfig()
		cfg.Seed, cfg.Freq, cfg.Cliffs = c.seed, c.freq, c.cliffs
		if got, _ := startsOf(cfg); !slices.Equal(got, c.want) {
			t.Errorf("seed %d freq %d cliffs %v: starts %v, want %v", c.seed, c.freq, c.cliffs, got, c.want)
		}
	}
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
	for _, players := range []int{1, 2, 3, 4, 5} {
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
