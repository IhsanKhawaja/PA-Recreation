package horde

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Every horde stages, fights, stays at full strength and repeats exactly.
func TestHordes(t *testing.T) {
	for _, k := range Kinds {
		t.Run(k.Name, func(t *testing.T) {
			t.Parallel()
			run := func() (uint64, int, int) {
				cfg := sim.DefaultConfig()
				cfg.Cliffs = true
				k.Adjust(&cfg)
				b, err := Stage(sim.New(cfg), k, min(k.Side, 120))
				if err != nil {
					t.Fatal(err)
				}
				shots := 0
				for range 25 * sim.TickRate {
					b.Step(nil)
					shots = max(shots, len(b.Projectiles))
				}
				if n := len(b.armies[0].ids) + len(b.armies[1].ids); n != 2*b.Kind.Side {
					t.Errorf("%d units, want %d", n, 2*b.Kind.Side)
				}
				return b.Hash(), shots, b.Spawns
			}
			h1, shots, spawns := run()
			blowsUp := k.Name == "bombs"
			if shots < 10 && !blowsUp {
				t.Errorf("at most %d shots in the air: no battle", shots)
			}
			if (k.Name == "tiny" || blowsUp) && spawns == 0 {
				t.Error("nothing died")
			}
			if h2, _, _ := run(); h1 != h2 {
				t.Errorf("not repeatable: %x and %x", h1, h2)
			}
		})
	}
}

// Split over eight players, each side is one team, and every one of them has its share.
func TestHordeOfEight(t *testing.T) {
	k, _ := Find("tiny")
	k.Owners = 8
	cfg := sim.DefaultConfig()
	cfg.Cliffs = true
	k.Adjust(&cfg)
	b, err := Stage(sim.New(cfg), k, 100)
	if err != nil {
		t.Fatal(err)
	}
	for range 20 * sim.TickRate {
		b.Step(nil)
	}
	n := make([]int, 9)
	idle := 0
	for i := range b.armies {
		for _, id := range b.armies[i].ids {
			u := b.World.Unit(id)
			if u == nil {
				continue // fell this very tick
			}
			if n[u.Owner]++; int(u.Owner-1)%2 != i {
				t.Errorf("a unit of player %d is on side %d", u.Owner, i)
			}
			if len(u.Orders) == 0 {
				idle++
			}
		}
	}
	for p := 1; p <= 8; p++ {
		if n[p] < 10 {
			t.Errorf("the players have %v units", n[1:])
			break
		}
	}
	if idle > 20 || b.Spawns == 0 {
		t.Errorf("%d of 200 have no orders, %d died", idle, b.Spawns)
	}
}
