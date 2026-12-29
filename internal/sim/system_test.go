package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func systemConfig(seed uint64, s planetspec.System) Config {
	cfg := designedConfig(seed, s.Home)
	cfg.Moons = s.All()
	return cfg
}

// Every premade system works for two, three and four players on any seed.
func TestPremadeSystemsWork(t *testing.T) {
	seeds := uint64(12)
	if testing.Short() {
		seeds = 2
	}
	for _, s := range planetspec.Premade() {
		t.Run(s.Home.Name, func(t *testing.T) {
			t.Parallel()
			for players := 2; players <= 4; players++ {
				for seed := range seeds {
					cfg := systemConfig(seed, s)
					cfg.Players = players
					if _, err := Preview(cfg); err != nil {
						t.Errorf("%d players, seed %d: %v", players, seed, err)
					}
				}
			}
			for i, m := range s.All() {
				td, ok := PreviewMoon(systemConfig(1, s), protocol.BodyID(i+2))
				if !ok || len(td.MetalSpots) < m.Metal/2 {
					t.Errorf("moon %d has %d metal spots, asked for %d", i+1, len(td.MetalSpots), m.Metal)
				}
			}
		})
	}
}

// Designed moons are where and what they were designed to be, for the world
// and for the preview, and they stay apart all the way around.
func TestDesignedMoons(t *testing.T) {
	s := planetspec.Premade()[3]
	cfg := systemConfig(5, s)
	cfg.Bodies = 1 // doesn't count
	w := New(cfg)
	if len(w.Bodies) != 4 {
		t.Fatalf("%d bodies, want 4", len(w.Bodies))
	}
	for i, m := range s.All() {
		b := w.Bodies[i+1]
		if b.Radius != m.Radius || b.Orbit.Radius != m.Orbit || math.Abs(b.Orbit.Inclination*180/math.Pi-m.Tilt) > 1e-9 {
			t.Errorf("moon %d: radius %v, orbit %+v, want %+v", i+1, b.Radius, *b.Orbit, m)
		}
		if water := float64(b.Terrain.WaterCount()) / float64(len(b.Terrain.Cells)); math.Abs(water-m.Water) > 0.02 {
			t.Errorf("moon %d has %.2f water, want %.2f", i+1, water, m.Water)
		}
		td, ok := PreviewMoon(cfg, b.ID)
		got, _ := w.Terrain(b.ID)
		if !ok || !slices.Equal(td.Heights, got.Heights) || !slices.Equal(td.MetalSpots, got.MetalSpots) {
			t.Errorf("moon %d: the preview is another moon", i+1)
		}
	}
	for tick := uint64(0); tick < 40000; tick += 97 {
		w.tick = tick
		w.updateBodies(false)
		for i, a := range w.Bodies {
			for _, b := range w.Bodies[:i] {
				if a.Pos.Sub(b.Pos).Len() < OrbitRadius(a)+OrbitRadius(b) {
					t.Fatalf("tick %d: bodies %d and %d touch", tick, a.ID, b.ID)
				}
			}
		}
	}
	if _, ok := PreviewMoon(cfg, 5); ok {
		t.Error("a preview of a moon that isn't there")
	}
}

// The state hash tells systems apart by their moons, and the world keeps its
// own copy of them.
func TestSystemHash(t *testing.T) {
	s := planetspec.Premade()[0]
	cfg := systemConfig(1, s)
	w := New(cfg)
	before := w.Hash()
	cfg.Moons[0].Metal++
	w.Config().Moons[0].Metal += 5
	if w.Hash() != before {
		t.Error("the world changed with somebody else's list")
	}
	if New(cfg).Hash() == before {
		t.Error("another moon has the same hash")
	}
}

// The largest and smallest systems that Check lets through can be played.
func TestExtremeSystems(t *testing.T) {
	for i, s := range []planetspec.System{
		{Home: planetspec.Spec{Name: "Big", Seed: 1, Radius: 800, Water: 0, Relief: 0.12, Metal: 60}, Moons: 3, Moon: [planetspec.MaxMoons]planetspec.Moon{
			{Kind: planetspec.Barren, Seed: 1, Radius: 400, Water: 0.7, Relief: 0.12, Metal: 40, Orbit: 1750, Tilt: 30}, {Kind: planetspec.Barren, Seed: 2, Radius: 400, Water: 0, Relief: 0.02, Metal: 0, Orbit: 3000, Tilt: -30},
			{Kind: planetspec.Barren, Seed: 3, Radius: 400, Water: 0.7, Relief: 0.12, Metal: 40, Orbit: 7000, Tilt: 30}}},
		{Home: planetspec.Spec{Name: "Small", Seed: 1, Radius: 300, Water: 0.1, Relief: 0.02, Metal: 20}, Moons: 3, Moon: [planetspec.MaxMoons]planetspec.Moon{
			{Kind: planetspec.Barren, Seed: 1, Radius: 150, Water: 0.7, Relief: 0.12, Metal: 40, Orbit: 1500, Tilt: 0}, {Kind: planetspec.Barren, Seed: 2, Radius: 150, Water: 0, Relief: 0.02, Metal: 0, Orbit: 1900, Tilt: 0},
			{Kind: planetspec.Barren, Seed: 3, Radius: 150, Water: 0.7, Relief: 0.02, Metal: 40, Orbit: 2300, Tilt: 0}}},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if err := s.Check(); err != nil {
				t.Fatal(err)
			}
			cfg := systemConfig(2, s)
			if _, err := Preview(cfg); err != nil {
				t.Fatal(err)
			}
			w, again := New(cfg), New(cfg)
			for range 200 {
				w.Step(nil)
				again.Step(nil)
			}
			if w.Hash() != again.Hash() {
				t.Error("two runs differ")
			}
		})
	}
}
