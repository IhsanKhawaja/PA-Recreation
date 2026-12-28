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
			if shots < 10 {
				t.Errorf("at most %d shots in the air: no battle", shots)
			}
			if k.Name == "tiny" && spawns == 0 {
				t.Error("nothing died")
			}
			if h2, _, _ := run(); h1 != h2 {
				t.Errorf("not repeatable: %x and %x", h1, h2)
			}
		})
	}
}
