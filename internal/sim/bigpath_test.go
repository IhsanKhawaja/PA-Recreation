package sim

import (
	"math/rand"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A titan gets where it is sent, around cliffs too. It took every corner from 24 units away,
// its radius, and so walked into the cliff that its path led around: one order in ten was
// dropped there without a word (found in a practice match, where one stood still for minutes).
func TestTitansGetAroundCliffs(t *testing.T) {
	const trips = 30
	for _, id := range []protocol.DefID{defs.VehicleTitan, defs.BotTitan} {
		for seed := uint64(1); seed <= 3; seed++ {
			cfg := DefaultConfig()
			cfg.Seed, cfg.Freq, cfg.Cliffs = seed, 64, true
			w := New(cfg)
			b := w.Bodies[0]
			cells := b.Terrain.Cells
			r := rand.New(rand.NewSource(int64(seed)))
			for n := 0; n < trips; {
				from, to := int32(r.Intn(len(cells))), int32(r.Intn(len(cells)))
				if d := cells[from].AngleTo(cells[to]) * b.Radius; d < 100 || d > 300 || !b.Nav.Reachable(protocol.LayerLand, from, to) {
					continue
				}
				n++
				clearUnits(w)
				u := w.SpawnUnit(defs.Get(id), 1, 1, cells[from])
				move(w, u, cells[to].Scale(b.Radius), false)
				for range 60 * TickRate {
					if w.Step(nil); len(u.Orders) == 0 {
						break
					}
				}
				if left := surfaceDist(b, u.Pos, cells[to]); len(u.Orders) == 0 && left > groupArriveDist(u, 1)+2 {
					t.Errorf("%s, planet %d, trip %d: it dropped its order %.0f from where it was sent", id, seed, n, left)
				}
			}
		}
	}
}
