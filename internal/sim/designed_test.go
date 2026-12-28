package sim

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

func designedConfig(seed uint64, s planetspec.Spec) Config {
	cfg := DefaultConfig()
	cfg.Seed, cfg.Moon, cfg.Sun, cfg.Cliffs, cfg.Planet = seed, true, true, true, &s
	return cfg
}

// A designed planet is what the Spec says, the same in every match, and
// nothing else in the world changes with it.
func TestDesignedPlanet(t *testing.T) {
	s := planetspec.Spec{Name: "Test", Seed: 9, Radius: 400, Water: 0.5, Relief: 0.1, Metal: 30}
	a, b := New(designedConfig(1, s)), New(designedConfig(2, s))
	pa, pb := a.Bodies[0].Terrain, b.Bodies[0].Terrain
	if !slices.Equal(pa.Heights, pb.Heights) || !slices.Equal(pa.MetalSpots, pb.MetalSpots) || a.Bodies[0].Atmosphere != b.Bodies[0].Atmosphere {
		t.Error("another match seed gives another planet")
	}
	if a.starts[0] == b.starts[0] {
		t.Error("another match seed starts the players at the same place")
	}
	if a.Bodies[0].Radius != 400 || pa.Radius != 400 || len(pa.MetalSpots) != 30 {
		t.Errorf("radius %v and %v, %d metal spots", a.Bodies[0].Radius, pa.Radius, len(pa.MetalSpots))
	}
	if w := float64(pa.WaterCount()) / float64(len(pa.Cells)); math.Abs(w-0.5) > 0.01 {
		t.Errorf("%.2f water, want 0.5", w)
	}
	if h := slices.Max(pa.Heights)/400 - 1; h < 0.07 || h > 0.1001 {
		t.Errorf("relief %.3f, want up to 0.1", h)
	}
	usual := designedConfig(1, s)
	usual.Planet = nil
	moon, same := a.Bodies[1], New(usual).Bodies[1]
	if moon.Radius != same.Radius || *moon.Orbit != *same.Orbit || !slices.Equal(moon.Terrain.Heights, same.Terrain.Heights) {
		t.Error("the moon changed with the home planet")
	}
}

// The default Spec has the size and cells of the usual planet.
func TestDesignedLikeUsual(t *testing.T) {
	s, d := planetspec.Default(), DefaultConfig()
	if s.Radius != d.PlanetRadius || s.Water != d.WaterFraction || s.Metal != d.MetalSpots {
		t.Errorf("Default %+v is not the usual planet %+v", s, d)
	}
	if got, want := len(New(designedConfig(1, s)).Bodies[0].Terrain.Cells), 10*DefaultFreq*DefaultFreq+2; got != want {
		t.Errorf("%d cells, want %d", got, want)
	}
}

// The state hash tells designed planets apart, and the world keeps its own
// copy of the Spec.
func TestDesignedHash(t *testing.T) {
	s := planetspec.Default()
	cfg := designedConfig(1, s)
	w, again := New(cfg), New(cfg)
	if w.Hash() != again.Hash() {
		t.Error("the same planet twice gives two hashes")
	}
	before := w.Hash()
	cfg.Planet.Metal = 40
	if w.Hash() != before {
		t.Error("the world changed with the caller's Spec")
	}
	if New(cfg).Hash() == before {
		t.Error("another planet has the same hash")
	}
}

// Preview shows exactly the planet the match is played on and says the same
// about it.
func TestPreviewIsTheMatch(t *testing.T) {
	for _, players := range []int{2, 4} {
		for seed := uint64(1); seed <= 6; seed++ {
			s := planetspec.Spec{Name: "Test", Seed: seed, Radius: 350, Water: 0.6, Relief: 0.06, Metal: 24}
			cfg := designedConfig(seed, s)
			cfg.Players = players
			td, err := Preview(cfg)
			w := New(cfg)
			got, _ := w.Terrain(1)
			if !slices.Equal(td.Heights, got.Heights) || !slices.Equal(td.MetalSpots, got.MetalSpots) || !slices.Equal(td.Cliff, got.Cliff) || td.Atmosphere != got.Atmosphere {
				t.Fatalf("seed %d: the preview is another planet", seed)
			}
			if e := w.CheckHome(); (e == nil) != (err == nil) || e != nil && e.Error() != err.Error() {
				t.Errorf("seed %d, %d players: preview says %v, the match %v", seed, players, err, e)
			}
		}
	}
}

func TestCheckHome(t *testing.T) {
	check := func(players int, change func(*planetspec.Spec)) error {
		s := planetspec.Default()
		change(&s)
		cfg := designedConfig(3, s)
		cfg.Players = players
		_, err := Preview(cfg)
		return err
	}
	for players := 1; players <= 4; players++ {
		if err := check(players, func(*planetspec.Spec) {}); err != nil {
			t.Errorf("the default planet with %d players: %v", players, err)
		}
	}
	if err := check(4, func(s *planetspec.Spec) { s.Metal = 12 }); err == nil || !strings.Contains(err.Error(), "metal") {
		t.Errorf("12 metal spots for four players: %v", err)
	}
	if err := check(2, func(s *planetspec.Spec) { s.Metal = 0 }); err == nil || !strings.Contains(err.Error(), "metal is 0") {
		t.Errorf("no metal: %v", err)
	}
	islands := false
	for seed := uint64(1); seed <= 12 && !islands; seed++ {
		err := check(2, func(s *planetspec.Spec) { s.Seed, s.Water, s.Metal = seed, 0.7, 60 })
		islands = err != nil && strings.Contains(err.Error(), "islands")
	}
	if !islands {
		t.Error("no planet of islands was refused")
	}
}

// Every planet in range that passes the check can be played: each player's
// commander can walk to metal and to the others. Any Spec at all gives a world
// and never a crash.
func TestDesignedPlanetsPlay(t *testing.T) {
	r := planetspec.RadiusRange
	passed, n := 0, 0
	for i, s := range []planetspec.Spec{
		{}, {Radius: math.NaN(), Water: math.Inf(1), Relief: -1, Metal: 1 << 40},
		{Radius: r.Min, Water: 0.7, Relief: 0.12, Metal: 60}, {Radius: r.Min, Relief: 0.02, Metal: 60}, {Radius: r.Min, Water: 0.4, Relief: 0.12, Metal: 24},
		{Radius: r.Max, Water: 0.5, Relief: 0.02, Metal: 60}, {Radius: 620, Water: 0.2, Relief: 0.12, Metal: 40}, {Radius: 450, Water: 0.55, Relief: 0.09, Metal: 33},
	} {
		s.Name, s.Seed = "Test", uint64(i)
		cfg := designedConfig(uint64(i), s)
		cfg.Players = 2 + i%3
		w := New(cfg)
		for range 20 {
			w.Step(nil)
		}
		n++
		if w.CheckHome() != nil {
			continue
		}
		passed++
		home := w.Bodies[0]
		first := w.Unit(w.Players[0].Commander)
		for _, p := range w.Players {
			c := w.Unit(p.Commander)
			if !home.Nav.Reachable(first.Layer, first.Cell, c.Cell) {
				t.Errorf("planet %d: no way from player 1 to player %d", i, p.ID)
			}
		}
	}
	if passed < 4 {
		t.Errorf("only %d of %d planets passed the check", passed, n)
	}
}
