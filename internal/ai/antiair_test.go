package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func countBuilds(cmds []protocol.Command, def protocol.DefID) int {
	n := 0
	for _, c := range cmds {
		if c.Kind == protocol.CmdBuild && c.Def == def {
			n++
		}
	}
	return n
}

// With enemy air in view the AI builds an AA turret; with none it never does.
func TestAIBuildsAATurretAgainstAir(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.BotFactory, sc.at(60, 1), 1)
	sc.add(2, 6, defs.EnergyPlant, sc.at(90, 2), 0)
	sc.add(2, 7, defs.MetalExtractor, sc.at(120, 3), 0)
	sc.add(2, 8, defs.MetalExtractor, sc.at(120, 4), 0)
	if got := countBuilds(p.Think(metalSnap(sc, 0, 0.5)), defs.AATurret); got != 0 || p.wantAATurrets() != 0 {
		t.Fatalf("no enemy air: want no AA turret, got %d (want %d)", got, p.wantAATurrets())
	}
	sc.add(1, 50, defs.AirBomber, sc.at(150, 1), 1)
	sc.add(1, 51, defs.AirBomber, sc.at(150, 2), 1)
	sc.add(1, 52, defs.AirBomber, sc.at(150, 3), 1)
	cmds := p.Think(metalSnap(sc, 20, 0.5))
	if p.wantAATurrets() != 2 {
		t.Fatalf("3 bombers: want 2 AA turrets wanted, got %d", p.wantAATurrets())
	}
	if got := countBuilds(cmds, defs.AATurret); got == 0 {
		t.Fatalf("enemy bombers seen: want an AA turret ordered, got %+v", cmds)
	}
}

// Skyhooks (AA only, ground-based) join the next wave in proportion to the air seen.
func TestAIWaveBringsAA(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range 12 {
		sc.add(1, protocol.EntityID(50+i), defs.AirBomber, sc.at(900, float64(i)), 1)
	}
	for i := range firstWave {
		sc.add(2, protocol.EntityID(30+i), defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	for i := range 4 {
		sc.add(2, protocol.EntityID(20+i), defs.VehicleAA, sc.at(40, float64(i)), 0)
	}
	got := army(p.Think(sc.snap(0)))
	if len(got) != 1 {
		t.Fatalf("want one wave command, got %+v", got)
	}
	aa := 0
	for _, id := range got[0].Units {
		if id >= 20 && id < 24 {
			aa++
		}
	}
	if aa != 2 {
		t.Fatalf("12 bombers seen: want 2 Skyhooks in the wave, got %d (%v)", aa, got[0].Units)
	}
}
