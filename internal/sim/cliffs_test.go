package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// T2: land structures are refused on cliff cells (too steep) but fine on the
// non-cliff land next to them.
func TestNoBuildingOnCliffs(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Cliffs = true
	for seed := uint64(1); seed <= 3; seed++ {
		cfg.Seed = seed
		w := New(cfg)
		b := w.Bodies[0]
		pl := b.Terrain
		okNext, tested := 0, 0
		for c := range pl.Cliff {
			if !pl.Cliff[c] || pl.Water[c] {
				continue
			}
			next := int32(-1)
			for _, n := range pl.Neighbors[c] {
				if !pl.Cliff[n] && !pl.Water[n] {
					next = n
					break
				}
			}
			if next < 0 {
				continue
			}
			tested++
			for _, id := range []protocol.DefID{defs.EnergyPlant, defs.BotFactory} {
				if w.CanPlace(0, defs.Get(id), b.ID, pl.Cells[c]) {
					t.Fatalf("seed %d: def %v placeable on cliff cell %d", seed, id, c)
				}
			}
			if w.CanPlace(0, defs.Get(defs.EnergyPlant), b.ID, pl.Cells[next]) {
				okNext++
			}
			if tested >= 200 {
				break
			}
		}
		if tested == 0 || okNext == 0 {
			t.Fatalf("seed %d: tested %d cliff cells, %d valid next to a cliff", seed, tested, okNext)
		}
	}
}

// T2: with cliffs on, every start can walk to every other start and to every
// metal spot on its landmass (cliffs never seal a region off; water still
// can). Cliff cells block land units only: naval passability is still
// exactly the water, and air/orbital go anywhere.
func TestCliffsKeepStartsAndMetalReachable(t *testing.T) {
	for _, freq := range []int{DefaultFreq, 64, 80} {
		for seed := uint64(1); seed <= 12; seed++ {
			cfg := DefaultConfig()
			cfg.Seed, cfg.Freq, cfg.Cliffs = seed, freq, true
			w := New(cfg)
			b := w.Bodies[0]
			pl, m := b.Terrain, b.Nav
			if pl.CliffCount() == 0 {
				t.Fatalf("freq %d seed %d: no cliffs", freq, seed)
			}
			mass := pl.LandComponents()
			var starts []int32
			for _, p := range w.Players {
				u := w.Unit(p.Commander)
				if u == nil {
					t.Fatalf("freq %d seed %d: player %d has no commander", freq, seed, p.ID)
				}
				if !pl.Walkable(u.Cell) {
					t.Fatalf("freq %d seed %d: player %d starts on an unwalkable cell", freq, seed, p.ID)
				}
				starts = append(starts, u.Cell)
			}
			for _, s := range starts {
				for _, o := range starts {
					if !m.Reachable(protocol.LayerLand, s, o) {
						t.Fatalf("freq %d seed %d: start %d cannot reach start %d", freq, seed, s, o)
					}
				}
				for _, spot := range pl.MetalSpots {
					if mass[spot] == mass[s] && !m.Reachable(protocol.LayerLand, s, spot) {
						t.Fatalf("freq %d seed %d: start %d cannot reach metal spot %d on its landmass", freq, seed, s, spot)
					}
				}
			}
			for i, cl := range pl.Cliff {
				c := int32(i)
				if cl && m.Passable(protocol.LayerLand, c) {
					t.Fatalf("freq %d seed %d: cliff cell %d passable for land", freq, seed, c)
				}
				if m.Passable(protocol.LayerNaval, c) != pl.Water[c] {
					t.Fatalf("freq %d seed %d: naval passability of cell %d is not its water flag", freq, seed, c)
				}
				if !m.Passable(protocol.LayerAir, c) || !m.Passable(protocol.LayerOrbital, c) {
					t.Fatalf("freq %d seed %d: air/orbital blocked on cell %d", freq, seed, c)
				}
			}
		}
	}
}

// T2: spaced ramps keep detours short: from each start, the walk to every
// spot of the nearest metal cluster is at most twice the straight distance
// plus rampDetour. (Before spaced ramps, seed 4's commander had a 72-unit
// hop to its first spot that took a 137-cell detour.)
func TestCliffsStartToClusterDetour(t *testing.T) {
	const rampDetour = 150.0
	for seed := uint64(1); seed <= 20; seed++ {
		cfg := DefaultConfig()
		cfg.Seed, cfg.Cliffs = seed, true
		w := New(cfg)
		b := w.Bodies[0]
		pl := b.Terrain
		for _, p := range w.Players {
			s := w.Unit(p.Commander).Cell
			best, bestAng := -1, 10.0
			for i, cl := range pl.MetalClusters {
				if a := pl.Cells[cl.Center].AngleTo(pl.Cells[s]); a < bestAng {
					best, bestAng = i, a
				}
			}
			for _, spot := range pl.SpotCells(pl.MetalClusters[best]) {
				path := b.Nav.FindPath(protocol.LayerLand, s, spot)
				walk := 0.0
				for i := 1; i < len(path.Cells); i++ {
					walk += float64(pl.Cells[path.Cells[i-1]].AngleTo(pl.Cells[path.Cells[i]]) * pl.Radius)
				}
				direct := float64(pl.Cells[s].AngleTo(pl.Cells[spot]) * pl.Radius)
				if !path.Reached || walk > float64(2*direct)+rampDetour {
					t.Errorf("seed %d player %d: walk to spot %d is %.0f for a %.0f straight hop (reached %v)", seed, p.ID, spot, walk, direct, path.Reached)
				}
			}
		}
	}
}

// T2: a land path between two starts never steps on a cliff cell.
func TestLandPathsAvoidCliffs(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Cliffs = true
	for seed := uint64(1); seed <= 6; seed++ {
		cfg.Seed = seed
		w := New(cfg)
		b := w.Bodies[0]
		a, z := w.Unit(w.Players[0].Commander).Cell, w.Unit(w.Players[1].Commander).Cell
		p := b.Nav.FindPath(protocol.LayerLand, a, z)
		if !p.Reached {
			t.Fatalf("seed %d: path between starts not reached", seed)
		}
		for _, c := range p.Cells {
			if b.Terrain.Cliff[c] {
				t.Fatalf("seed %d: land path crosses cliff cell %d", seed, c)
			}
		}
	}
}
