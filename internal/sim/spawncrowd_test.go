package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// homeStarts is startsOf without the rest of the world, which takes longer.
func homeStarts(cfg Config) ([]int32, *planet.Planet) {
	_, rng := newRNG(cfg.Seed)
	pl := newHome(cfg, rng).Terrain
	return startCells(rng, pl, cfg.Players, cfg.Teams), pl
}

// startSpread is how far apart the scores of the starts are, and the smallest
// angle between two of them.
func startSpread(pl *planet.Planet, cells []int32) (diff, closest float64) {
	comp := landComponents(pl)
	lo, hi, closest := math.Inf(1), math.Inf(-1), math.Inf(1)
	for i, a := range cells {
		s := startScore(pl, comp, a)
		lo, hi = min(lo, s), max(hi, s)
		for _, b := range cells[:i] {
			closest = min(closest, pl.Cells[a].AngleTo(pl.Cells[b]))
		}
	}
	return hi - lo, closest
}

// Five to eight players start as fairly as three or four (TestGroupStartsAreFair):
// scores within spawnMaxDiff, a full metal cluster in reach of each, all on one
// landmass and far enough apart, at every size of the setup screen.
func TestCrowdStartsAreFair(t *testing.T) {
	for _, m := range []struct{ freq, seeds int }{{45, 12}, {64, 6}, {80, 4}} {
		for players := 5; players <= MaxPlayers; players++ {
			t.Run(fmt.Sprintf("freq=%d/players=%d", m.freq, players), func(t *testing.T) {
				t.Parallel()
				worst, least := 0.0, math.Inf(1)
				for seed := uint64(1); seed <= uint64(m.seeds); seed++ {
					cfg := DefaultConfig()
					cfg.Seed, cfg.Players, cfg.Cliffs, cfg.Freq = seed, players, true, m.freq
					cells, pl := homeStarts(cfg)
					comp := landComponents(pl)
					if err := checkHome(cfg, pl, cells); err != nil {
						t.Errorf("seed %d: %v", seed, err)
					}
					if near := withMetal(pl, comp, cells, planet.ClusterSizeFor(len(pl.Cells))); len(near) < players {
						t.Errorf("seed %d: only %d of the starts have a whole metal cluster within %.0f", seed, len(near), spawnClose)
					}
					diff, closest := startSpread(pl, cells)
					worst, least = max(worst, diff), min(least, closest)
				}
				if worst > spawnMaxDiff {
					t.Errorf("the scores of the starts differ by %.2f, want at most %.2f", worst, spawnMaxDiff)
				}
				if want := 0.55 * idealAngle(players); least < want {
					t.Errorf("the closest starts are %.0f° apart, want %.0f°", least*180/math.Pi, want*180/math.Pi)
				}
				t.Logf("worst score difference %.2f; closest starts %.0f°", worst, least*180/math.Pi)
			})
		}
	}
}

// Everybody has the same chance of the best start.
func TestCrowdStartsAreDrawn(t *testing.T) {
	first := make([]int, MaxPlayers)
	for seed := uint64(1); seed <= 40; seed++ {
		cfg := DefaultConfig()
		cfg.Seed, cfg.Players, cfg.Freq = seed, MaxPlayers, 24
		cells, _ := homeStarts(cfg)
		first[slices.Index(cells, slices.Min(cells))]++
	}
	if slices.Max(first) > 15 {
		t.Errorf("the start nearest the top of the planet goes to %v", first)
	}
}

// Every system that comes with the game has room and metal for eight. Its metal
// is as designed for up to four; for more, some is added to it.
func TestPremadeForEight(t *testing.T) {
	for _, s := range planetspec.Premade() {
		t.Run(s.Home.Name, func(t *testing.T) {
			t.Parallel()
			cfg := designedConfig(1, s.Home)
			cfg.Players = 4
			_, four := homeStarts(cfg)
			for _, players := range []int{5, 6, 8} {
				for seed := uint64(1); seed <= 3; seed++ {
					cfg.Seed, cfg.Players = seed, players
					cells, pl := homeStarts(cfg)
					if err := checkHome(cfg, pl, cells); err != nil {
						t.Errorf("%d players, seed %d: %v", players, seed, err)
						continue
					}
					if !slices.Equal(pl.Heights, four.Heights) {
						t.Fatalf("%d players have another landscape", players)
					}
					for _, m := range four.MetalSpots {
						if _, ok := slices.BinarySearch(pl.MetalSpots, m); !ok {
							t.Fatalf("%d players: a metal spot is gone", players)
						}
					}
					if len(pl.MetalClusters) < minClusters(players) {
						t.Errorf("%d players have %d metal clusters", players, len(pl.MetalClusters))
					}
					diff, _ := startSpread(pl, cells)
					if designed := landings(pl, cells); len(designed) > 0 {
						for _, c := range landings(pl, designed) {
							if !slices.Contains(cells, c) {
								t.Errorf("%d players: nobody starts at a place made for it", players)
							}
						}
						if len(designed) != 4 {
							t.Errorf("%d players: %d of the 4 places made to start at are used", players, len(designed))
						}
					} else if diff > spawnMaxDiff {
						t.Errorf("%d players, seed %d: the scores of the starts differ by %.2f", players, seed, diff)
					}
				}
			}
		})
	}
}

// The metal that is added keeps off platforms and out of places without metal.
func TestAddedMetalKeepsOff(t *testing.T) {
	s := planetspec.Spec{Name: "Test", Seed: 5, Radius: 400, Water: 0.1, Relief: 0.05, Metal: 12}
	at := mathx.V3(1, 0.2, 0.3).Norm()
	s.Stamps = s.Stamps.With(planetspec.Stamp{Tool: planetspec.NoMetal, At: at, Size: 200}).
		With(planetspec.Stamp{Tool: planetspec.Platform, Style: planetspec.Ramps4, At: at.Scale(-1), Size: 90})
	cfg := designedConfig(1, s)
	_, was := homeStarts(cfg)
	cfg.Players = 8
	_, pl := homeStarts(cfg)
	if len(pl.MetalSpots) < 2*len(was.MetalSpots) {
		t.Errorf("only %d metal spots", len(pl.MetalSpots))
	}
	bare := s.Stamps.At(0)
	for _, m := range pl.MetalSpots {
		if pl.Cells[m].AngleTo(bare.At)*pl.Radius < bare.Size-1 {
			t.Error("metal where the designer wants none")
		}
		if _, designed := slices.BinarySearch(was.MetalSpots, m); !designed && pl.Heights[m] != pl.Ground[m] {
			t.Error("metal on a platform")
		}
	}
	for i, m := range pl.MetalSpots {
		for _, o := range pl.MetalSpots[:i] {
			if d := pl.Cells[m].AngleTo(pl.Cells[o]) * pl.Radius; d < 12 {
				t.Errorf("two metal spots %.0f apart", d)
			}
		}
	}
}

// Allies start side by side when more than four play. Up to four, teams change
// nothing about who starts where.
func TestAlliesStartTogether(t *testing.T) {
	for _, teams := range [][]uint8{{1, 2, 1, 2, 1, 2, 1, 2}, {1, 2, 3, 4, 1, 2, 3, 4}, {1, 0, 1, 2, 2, 0}} {
		var friends, others float64
		for seed := uint64(1); seed <= 6; seed++ {
			cfg := DefaultConfig()
			cfg.Seed, cfg.Players, cfg.Teams, cfg.Freq = seed, len(teams), teams, 24
			cells, pl := homeStarts(cfg)
			var f, o, nf, no float64
			for i, a := range cells {
				for j, b := range cells[:i] {
					if d := pl.Cells[a].AngleTo(pl.Cells[b]); teams[i] != 0 && teams[i] == teams[j] {
						f, nf = f+d, nf+1
					} else {
						o, no = o+d, no+1
					}
				}
			}
			friends, others = friends+f/nf, others+o/no
		}
		if friends > 0.75*others {
			t.Errorf("teams %v: allies start %.0f° apart, enemies %.0f°", teams, friends/6*180/math.Pi, others/6*180/math.Pi)
		}
	}
	cfg := DefaultConfig()
	cfg.Players = 4
	alone, _ := homeStarts(cfg)
	cfg.Teams = []uint8{1, 1, 2, 2}
	if teamed, _ := homeStarts(cfg); !slices.Equal(alone, teamed) {
		t.Errorf("four players start at %v, on teams at %v", alone, teamed)
	}
}

// Eight players in one world: each sees its own army alone, every one of them
// remembers wrecks, and the match runs the same twice.
func TestEightPlayers(t *testing.T) {
	play := func() *World {
		cfg := DefaultConfig()
		cfg.Players, cfg.Cliffs = MaxPlayers, true
		w := New(cfg)
		if len(w.Units) != MaxPlayers {
			t.Fatalf("%d commanders", len(w.Units))
		}
		for p := protocol.PlayerID(1); p <= MaxPlayers; p++ {
			if n := len(w.SnapshotFor(p).Units); n != 1 {
				t.Fatalf("player %d sees %d units", p, n)
			}
		}
		for p := protocol.PlayerID(1); p <= MaxPlayers; p++ { // a tank of the next player beside each commander, on its last legs
			c := cmdr(w, p)
			tank := spawn(t, w, defs.VehicleTank, p%MaxPlayers+1, at(w, c.Pos.Norm(), 40, 0))
			tank.Health = 1
		}
		for range 200 {
			w.Step(nil)
		}
		return w
	}
	w, again := play(), play()
	if w.Hash() != again.Hash() {
		t.Error("the same match twice ends differently")
	}
	if len(w.Wrecks) != MaxPlayers {
		t.Fatalf("%d wrecks", len(w.Wrecks))
	}
	for p := protocol.PlayerID(1); p <= MaxPlayers; p++ {
		if n := len(w.wreckStates(p)); n != 2 { // the one it made and its own tank's
			t.Errorf("player %d knows of %d wrecks", p, n)
		}
		if w.Player(p).Kills != 1 || w.Player(p).Lost != 1 {
			t.Errorf("player %d: %d kills, %d lost", p, w.Player(p).Kills, w.Player(p).Lost)
		}
	}
}

// Teams of any size: the match goes on while two of them have somebody left.
func TestUnevenTeamsWin(t *testing.T) {
	for _, c := range []struct {
		teams  []uint8
		out    []protocol.PlayerID // in this order; the match ends with the last
		winner protocol.PlayerID   // the first of those left
	}{
		{[]uint8{1, 2, 2, 2}, []protocol.PlayerID{3, 2, 4}, 1},
		{[]uint8{1, 1, 2, 2, 3, 3, 4, 4}, []protocol.PlayerID{1, 3, 4, 5, 2, 6}, 7},
		{[]uint8{1, 1, 1, 1, 1, 2, 3, 3}, []protocol.PlayerID{6, 1, 2, 3, 7, 5, 8}, 4},
		{[]uint8{8, 7, 6, 5, 4, 3, 2, 1}, []protocol.PlayerID{8, 1, 7, 2, 6, 3, 5}, 4},
		{[]uint8{1, 1, 0, 0, 0}, []protocol.PlayerID{3, 1, 4, 5}, 2},
	} {
		w, base := teamWorld(c.teams...)
		for p := range c.teams {
			w.Players[p].Commander = spawn(t, w, defs.Commander, protocol.PlayerID(p+1), at(w, base, float64(300*(p-4)), 0)).ID
		}
		for i, p := range c.out {
			if over, _, _ := w.GameOver(); over {
				t.Fatalf("%v: over after %d of %v", c.teams, i, c.out)
			}
			w.removeUnit(w.Player(p).Commander) // without the bang, which would reach the next one
			w.Players[p-1].Alive = false
			w.inDoubt = true
			w.Step(nil)
		}
		if over, winner, _ := w.GameOver(); !over || winner != c.winner {
			t.Errorf("%v: over %v, winner %d, want %d", c.teams, over, winner, c.winner)
		}
	}
}
