package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Taking snapshots changes nothing, whoever takes which: in a match with others
// every computer takes its own player's only.
func TestSnapshotsChangeNothing(t *testing.T) {
	run := func(off int, look func(w *World)) (hashes []uint64, fired bool) {
		w, _, enemy := radarWorld(t)
		target := enemy(330, 0, defs.BotFabricator)
		j := enemy(320, 0, defs.VehicleJammer)
		enemy(320, 40, defs.EnergyPlant)
		enemy(320, 60, defs.EnergyPlant)
		spawn(t, w, defs.AdvArtillery, 1, at(w, w.Units[0].Pos, 0, 40))
		for i := range off + 60 {
			var cmds []protocol.Command
			if i == off {
				cmds = []protocol.Command{{Player: 2, Kind: protocol.CmdPower, Units: []protocol.EntityID{j.ID}}}
			}
			w.Player(1).Energy.Stored = 1e6
			w.Step(cmds)
			look(w)
			hashes = append(hashes, w.Hash())
		}
		return hashes, len(w.Projectiles) > 0 || target.Health < target.Def.MaxHealth || j.Health < j.Def.MaxHealth
	}
	for off := 100; off < 120; off++ { // guns look for a target every few ticks
		a, fired := run(off, func(*World) {})
		if !fired {
			t.Error("setup: nobody shot at what the jammer hid")
		}
		b, _ := run(off, func(w *World) { w.SnapshotFor(1) })
		for i := range a {
			if a[i] != b[i] {
				t.Errorf("jammer off at %d: with player 1's snapshots the match goes otherwise from tick %d on", off, i+1)
				break
			}
		}
	}
}
