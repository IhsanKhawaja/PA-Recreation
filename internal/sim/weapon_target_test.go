package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A1: a turret's UnitState.WeaponTarget is the enemy it is shooting, and 0
// while it has nothing to shoot (before an enemy is in range and after the
// enemy dies). An unarmed unit never has one.
func TestSnapshotWeaponTarget(t *testing.T) {
	w, base := combatWorld()
	turret := spawn(t, w, defs.DefenseTurret, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 1, at(w, base, -30, 0))

	for range ScanInterval + 1 { // idle: no enemy anywhere
		w.Step(nil)
	}
	if got := snapUnit(t, w.Snapshot(), turret.ID).WeaponTarget; got != 0 {
		t.Fatalf("idle turret aims at %d, want 0", got)
	}

	bot := spawn(t, w, defs.BotRaider, 2, at(w, base, 100, 0))
	if !stepUntil(w, ScanInterval+1, func() bool { return len(w.Projectiles) > 0 }) { // scans are staggered
		t.Fatal("turret never fired at the bot")
	}
	s := w.Snapshot()
	if got := snapUnit(t, s, turret.ID).WeaponTarget; got != bot.ID {
		t.Fatalf("firing turret aims at %d, want the bot %d", got, bot.ID)
	}
	if s.Projectiles[0].Target != bot.ID {
		t.Fatalf("projectile targets %d, want %d", s.Projectiles[0].Target, bot.ID)
	}
	if got := snapUnit(t, s, fab.ID).WeaponTarget; got != 0 {
		t.Errorf("unarmed fabricator aims at %d", got)
	}
	// Hull facing is reported separately from the aim.
	if got := snapUnit(t, s, turret.ID).Forward; got != turret.Forward {
		t.Errorf("snapshot Forward %v, unit Forward %v", got, turret.Forward)
	}

	if !stepUntil(w, 6*TickRate, gone(w, bot)) {
		t.Fatalf("bot survived 6 s (health %.0f)", bot.Health)
	}
	if !stepUntil(w, ScanInterval+1, func() bool { return snapUnit(t, w.Snapshot(), turret.ID).WeaponTarget == 0 }) {
		t.Errorf("turret still aims at %d after the bot died", snapUnit(t, w.Snapshot(), turret.ID).WeaponTarget)
	}
}
