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

// crowd is the most players on a planet as large as the setup screen's are for so many; beyond
// it they get larger (TestGeneratedSystemsWork).
const crowd = 8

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
		for players := 5; players <= crowd; players++ {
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
	first := make([]int, crowd)
	for seed := uint64(1); seed <= 40; seed++ {
		cfg := DefaultConfig()
		cfg.Seed, cfg.Players, cfg.Freq = seed, crowd, 24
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

// Each team starts together and the enemies are far away, whatever the teams are, on the
// usual planets, on those made for a match and on the premade ones. Before, an ally was as
// far away as an enemy with up to four players, and often on the other side of the planet.
func TestTeamsStartTogether(t *testing.T) {
	for _, c := range []struct {
		teams []uint8
		enemy float64 // how far the closest one is at least, as a share of half the way around the planet
	}{
		{[]uint8{1, 2, 2}, 0.55}, {[]uint8{1, 2, 1, 2}, 0.5}, {[]uint8{2, 1, 2, 2}, 0.55}, {[]uint8{1, 1, 2, 2, 1, 2}, 0.5},
		{[]uint8{1, 2, 3, 1, 2, 3}, 0.35}, {[]uint8{1, 2, 1, 2, 1, 2, 1, 2}, 0.42}, {[]uint8{1, 2, 3, 4, 1, 2, 3, 4}, 0.27},
		{[]uint8{1, 0, 1, 2, 2, 0}, 0.3}, {[]uint8{0, 0, 0, 0}, 0.32},
	} {
		t.Run(fmt.Sprint(c.teams), func(t *testing.T) {
			t.Parallel()
			least, most, sum, n := math.Inf(1), 0.0, 0.0, 0.0
			for seed := uint64(1); seed <= 6; seed++ {
				cfg := DefaultConfig()
				cfg.Seed, cfg.Players, cfg.Teams, cfg.Cliffs = seed, len(c.teams), c.teams, true
				if seed%2 == 0 {
					s := planetspec.Generate(seed, 2, 1, cfg.Players)
					cfg.Planet, cfg.Moons = &s.Home, s.All()
				}
				cells, pl := homeStarts(cfg)
				if err := checkHome(cfg, pl, cells); err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				if diff, closest := startSpread(pl, cells); diff > spawnMaxDiff || closest < 2*spawnClose/pl.Radius-1e-9 {
					t.Errorf("seed %d: the scores of the starts differ by %.2f, the closest are %.2f rad apart", seed, diff, closest)
				}
				for i, a := range cells {
					mate := math.Inf(1)
					for j, b := range cells {
						switch ang := pl.Cells[a].AngleTo(pl.Cells[b]); {
						case i == j:
						case c.teams[i] != 0 && c.teams[i] == c.teams[j]:
							mate = min(mate, ang)
						default:
							least = min(least, ang)
						}
					}
					if !math.IsInf(mate, 1) {
						most, sum, n = max(most, mate), sum+mate, n+1
					}
				}
			}
			if least < c.enemy*math.Pi {
				t.Errorf("the closest enemies are %.0f° apart, want %.0f°", least*180/math.Pi, c.enemy*180)
			}
			if n > 0 && sum/n > 0.3*math.Pi {
				t.Errorf("the next ally is %.0f° away on average", sum/n*180/math.Pi)
			}
			t.Logf("closest enemy %.0f°, next ally %.0f° away on average and %.0f° at most", least*180/math.Pi, sum/max(n, 1)*180/math.Pi, most*180/math.Pi)
		})
	}
}

// The same on every other planet that can be started on: whoever has a place there has
// allies near and enemies far.
func TestTeamsTogetherOnOtherPlanets(t *testing.T) {
	var near, far []float64
	for seed := uint64(1); seed <= 6; seed++ {
		cfg := startsConfig(seed, 4, 4, true)
		cfg.Teams = []uint8{1, 2, 1, 2}
		w := New(cfg)
		zones := w.Snapshot().Landing.Zones
		for i, a := range zones {
			for _, b := range zones[:i] {
				if a.Body == 1 || a.Body != b.Body {
					continue
				}
				if d := a.Spot.Norm().AngleTo(b.Spot.Norm()); w.allied(a.Player, b.Player) {
					near = append(near, d)
				} else {
					far = append(far, d)
				}
			}
		}
	}
	if len(near) == 0 || len(far) == 0 {
		t.Fatalf("%d pairs of allies and %d of enemies share another planet", len(near), len(far))
	}
	mean := func(l []float64) (m float64) {
		for _, x := range l {
			m += x / float64(len(l))
		}
		return m
	}
	if mean(near) > 0.6*mean(far) {
		t.Errorf("allies are %.0f° apart on average, enemies %.0f°", mean(near)*180/math.Pi, mean(far)*180/math.Pi)
	}
	t.Logf("%d pairs of allies %.0f° apart on average, %d of enemies %.0f°, the closest %.0f°", len(near), mean(near)*180/math.Pi, len(far), mean(far)*180/math.Pi, slices.Min(far)*180/math.Pi)
}

// Eight players in one world: each sees its own army alone, every one of them
// remembers wrecks, and the match runs the same twice.
func TestEightPlayers(t *testing.T) {
	play := func() *World {
		cfg := DefaultConfig()
		cfg.Players, cfg.Cliffs = crowd, true
		w := New(cfg)
		if len(w.Units) != crowd {
			t.Fatalf("%d commanders", len(w.Units))
		}
		for p := protocol.PlayerID(1); p <= crowd; p++ {
			if n := len(w.SnapshotFor(p).Units); n != 1 {
				t.Fatalf("player %d sees %d units", p, n)
			}
		}
		for p := protocol.PlayerID(1); p <= crowd; p++ { // a tank of the next player beside each commander, on its last legs
			c := cmdr(w, p)
			tank := spawn(t, w, defs.VehicleTank, p%crowd+1, at(w, c.Pos.Norm(), 40, 0))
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
	if len(w.Wrecks) != crowd {
		t.Fatalf("%d wrecks", len(w.Wrecks))
	}
	for p := protocol.PlayerID(1); p <= crowd; p++ {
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

// idealAngle is the largest angle that players points on a sphere can all
// keep from each other: a triangle around the equator for 3, a regular
// tetrahedron for 4, an octahedron for 5 and 6, and what is known for 7 and 8.
func idealAngle(players int) float64 {
	switch players {
	case 3:
		return 2 * math.Pi / 3
	case 4:
		return mathx.Acos(-1.0 / 3)
	case 5, 6:
		return math.Pi / 2
	case 7:
		return 1.35908
	}
	return 1.30653
}
