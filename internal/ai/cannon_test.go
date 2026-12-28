package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The AI's commander answers a real attack with the Uber Cannon, but spends
// nothing on a lone Scrapper, or when it needs the energy for building.
func TestAIFiresUberCannon(t *testing.T) {
	for _, c := range []struct {
		name   string
		enemy  protocol.DefID
		energy float64
		want   bool
	}{
		{"tank", defs.VehicleTank, 45000, true},
		{"lone scrapper", defs.BotRaider, 45000, false},
		{"low energy", defs.VehicleTank, 15000, false},
	} {
		w := sim.New(sim.DefaultConfig())
		td, _ := w.Terrain(1)
		p := New(1, td)
		cmd := w.Unit(w.Players[0].Commander)
		up := cmd.Pos.Norm()
		if w.SpawnUnit(defs.Get(c.enemy), 2, 1, cmd.Pos.Add(up.AnyPerp().Norm().Scale(60))) == nil {
			t.Fatal("no enemy")
		}
		s := w.Snapshot()
		s.Players[0].Energy.Stored = c.energy
		fired := false
		for _, o := range p.Think(s) {
			if o.Kind == protocol.CmdSpecial {
				fired = true
				if len(o.Units) != 1 || o.Units[0] != cmd.ID || o.Target == 0 || o.Pos != (mathx.Vec3{}) {
					t.Errorf("%s: odd order %+v", c.name, o)
				}
			}
		}
		if fired != c.want {
			t.Errorf("%s: fired %v, want %v", c.name, fired, c.want)
		}
	}
}
