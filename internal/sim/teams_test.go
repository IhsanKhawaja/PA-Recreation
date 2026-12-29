package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// teamWorld is a planet of land with a player for each of teams.
func teamWorld(teams ...uint8) (*World, mathx.Vec3) {
	cfg := DefaultConfig()
	cfg.Players, cfg.Teams = len(teams), teams
	w := New(cfg)
	allLand(w)
	clearUnits(w)
	return w, mathx.V3(0.3, 0.8, 0.5).Norm()
}

func TestAlliesDontFight(t *testing.T) {
	w, base := teamWorld(1, 1, 2)
	a := spawn(t, w, defs.VehicleTank, 1, base)
	b := spawn(t, w, defs.VehicleTank, 2, at(w, base, 30, 0))
	give(w, a, protocol.Command{Kind: protocol.CmdAttack, Target: b.ID})
	if len(a.Orders) != 0 {
		t.Error("it took an order to attack an ally")
	}
	for range 100 {
		w.Step(nil)
	}
	if a.Health != a.Def.MaxHealth || b.Health != b.Def.MaxHealth {
		t.Fatalf("allies fight: %v and %v", a.Health, b.Health)
	}
	c := spawn(t, w, defs.VehicleTank, 3, at(w, base, 60, 0)) // b stands in a's line of fire
	for range 60 {
		w.Step(nil)
	}
	if b.Health <= 0 || c.Health >= c.Def.MaxHealth {
		t.Errorf("against a common enemy: ally %v, enemy %v", b.Health, c.Health)
	}
	if a.combat.target != c.ID && w.Unit(c.ID) != nil {
		t.Error("the tank behind its ally doesn't shoot past it")
	}
}

func TestAlliesShareSight(t *testing.T) {
	w, base := teamWorld(1, 2, 1, 2)
	spawn(t, w, defs.VehicleTank, 3, base)
	foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, 90, 0))
	foe.fire = protocol.HoldFire
	for range 10 {
		w.Step(nil)
	}
	for p, want := range map[protocol.PlayerID]bool{1: true, 2: true, 3: true} {
		if got := w.unitVisibleTo(p, foe); got != want {
			t.Errorf("player %d sees the enemy: %v", p, got)
		}
	}
	if s := w.SnapshotFor(1); len(s.Units) != 2 || s.Players[2].Team != 1 {
		t.Errorf("player 1's snapshot has %d units, player 3's team is %d", len(s.Units), s.Players[2].Team)
	}
	spawn(t, w, defs.AdvRadar, 3, at(w, base, -20, 0))
	spawn(t, w, defs.AdvPlant, 3, at(w, base, -60, 0))
	spawn(t, w, defs.VehicleTank, 4, at(w, base, 0, 700))
	for range 10 {
		w.Step(nil)
	}
	if n := len(w.SnapshotFor(1).Blips); n != 1 {
		t.Errorf("%d blips from the ally's radar", n)
	}
}

func TestTeamWins(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Players, cfg.Teams = 4, []uint8{1, 2, 2, 1}
	w := New(cfg)
	kill := func(p protocol.PlayerID) {
		w.Unit(w.Player(p).Commander).Health = -1e6
		w.Step(nil)
	}
	kill(2)
	if over, _, _ := w.GameOver(); over {
		t.Fatal("over with one of each team left")
	}
	kill(1)
	if over, _, _ := w.GameOver(); over {
		t.Fatal("over with one of each team left")
	}
	kill(3)
	if over, winner, _ := w.GameOver(); !over || winner != 4 {
		t.Errorf("over %v, winner %d", over, winner)
	}
}

// Teams that would leave nobody an enemy don't count.
func TestOneTeamIsNoTeam(t *testing.T) {
	w, _ := teamWorld(1, 1)
	if w.allied(1, 2) {
		t.Error("two players on one team, and nobody else")
	}
	if w, _ := teamWorld(0, 0, 0); w.allied(1, 2) || !w.allied(2, 2) {
		t.Error("team 0 is no team")
	}
}
