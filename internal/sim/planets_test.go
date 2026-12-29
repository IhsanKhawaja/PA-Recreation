package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func planetsConfig(seed uint64, bodies int) Config {
	cfg := DefaultConfig()
	cfg.Seed, cfg.Bodies, cfg.Sun, cfg.Cliffs = seed, bodies, true, true
	return cfg
}

// Config.Bodies gives that many bodies (MP-1), and adding one changes none of
// those before it. 2 is the same world as Moon.
func TestBodiesFromConfig(t *testing.T) {
	for _, c := range []struct{ bodies, want int }{{0, 1}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {9, UsualBodies}} {
		if got := len(New(planetsConfig(5, c.bodies)).Bodies); got != c.want {
			t.Errorf("Bodies %d: %d bodies, want %d", c.bodies, got, c.want)
		}
	}
	moon := planetsConfig(5, 0)
	moon.Moon = true
	if a, b := New(moon), New(planetsConfig(5, 2)); a.Hash() != b.Hash() {
		t.Error("two bodies is not the world with the moon")
	}
	few, all := New(planetsConfig(5, 2)), New(planetsConfig(5, UsualBodies))
	for i, b := range few.Bodies {
		if o := all.Bodies[i]; b.Pos != o.Pos || b.Radius != o.Radius || len(b.Terrain.Cells) != len(o.Terrain.Cells) ||
			b.Terrain.SeaLevel != o.Terrain.SeaLevel || b.Terrain.Heights[7] != o.Terrain.Heights[7] {
			t.Errorf("body %d changed when more were added", b.ID)
		}
	}
	if few.Rand().Uint64() != all.Rand().Uint64() {
		t.Error("the world's RNG changed when more bodies were added")
	}
}

// Every body has land with metal, and none ever comes close enough to
// another to touch its orbits.
func TestBodiesKeepApart(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		w := New(planetsConfig(seed, UsualBodies))
		for _, b := range w.Bodies {
			land := 0
			for _, s := range b.Terrain.MetalSpots {
				if !b.Terrain.Water[s] {
					land++
				}
			}
			if land < 4 {
				t.Errorf("seed %d: body %d has metal on land at %d spots", seed, b.ID, land)
			}
		}
	}
	for i, a := range satellites {
		for _, b := range satellites[:i] {
			if gap := math.Abs(a.orbit-b.orbit) - 2*(a.radius+b.radius); gap < 0 {
				t.Errorf("orbits %.0f and %.0f are too close", a.orbit, b.orbit)
			}
		}
		if a.orbit < 2+2*a.radius {
			t.Errorf("orbit %.0f is too close to the home planet", a.orbit)
		}
	}
}

// A lander gets from the home planet to every other body, whatever the body
// does meanwhile, within a minute and a half, and lands as a fabricator.
func TestTransferToEveryBody(t *testing.T) {
	for id := protocol.BodyID(2); int(id) <= UsualBodies; id++ {
		for _, start := range []uint64{0, 5000} {
			w := New(planetsConfig(2, UsualBodies))
			w.tick = start
			w.updateBodies(false)
			var spot mathx.Vec3
			b := w.Body(id)
			for _, s := range b.Terrain.MetalSpots {
				if !b.Terrain.Water[s] {
					spot = b.Terrain.Cells[s]
					break
				}
			}
			u := w.SpawnUnit(defs.Get(defs.OrbitalLander), 1, 1, w.Unit(w.Players[0].Commander).Pos)
			transfer(w, u, id, spot)
			for u.Body != id && w.tick < start+90*TickRate {
				w.Step(nil)
			}
			if u.Body != id || u.Def.ID != defs.BotFabricator {
				t.Errorf("tick %d: lander for body %d is on body %d as %s after %d s", start, id, u.Body, u.Def.ID, (w.tick-start)/TickRate)
				continue
			}
			t.Logf("tick %d: body %d reached in %d s", start, id, (w.tick-start)/TickRate)
		}
	}
}
