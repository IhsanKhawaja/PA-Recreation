package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A turret takes its time to come round to a target behind it, at TurretRate,
// and doesn't fire before it points there. Its shot leaves along its aim.
func TestTurretTurnsBeforeItFires(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.DefenseTurret, 1, base)
	gun.Forward = at(w, base, 1, 0).Sub(base).ProjectOnPlane(base).Norm()
	foe := spawn(t, w, defs.VehicleFabricator, 2, at(w, base, -80, 0))
	foe.Health = 1e9
	was, first := mathx.Vec3{}, 0
	for tick := 1; tick < 5*TickRate && len(w.Projectiles) == 0; tick++ {
		w.Step(nil)
		aim := gun.combat.aim
		if aim == (mathx.Vec3{}) {
			continue
		}
		if first == 0 {
			first = tick
		} else if turned := aim.AngleTo(was); turned > float64(TurretRate*TickDT)+1e-6 {
			t.Fatalf("tick %d: it turned by %v at once", tick, turned)
		}
		was = aim
		if len(w.Projectiles) == 0 {
			continue
		}
		if took, want := float64(tick-first)*TickDT, math.Pi/TurretRate; took < want-0.1 || took > want+0.3 {
			t.Errorf("it fired after %.2f s, and needs %.2f to turn round", took, want)
		}
		if off := w.Projectiles[0].step.AngleTo(aim); off > 0.1 {
			t.Errorf("the shot left %.2f rad off its aim", off)
		}
	}
	if len(w.Projectiles) == 0 {
		t.Fatal("it never fired")
	}
	// The target is gone: it stays as it is for a moment, then lets go.
	foe.Health = 0
	w.Step(nil)
	if w.Step(nil); gun.combat.aim == (mathx.Vec3{}) || snapUnit(t, w.Snapshot(), gun.ID).Aim != (mathx.Vec3{}) {
		t.Error("just after: it should hold its aim, and the snapshot say that it has none")
	}
	for range aimKept + 1 {
		w.Step(nil)
	}
	if gun.combat.aim != (mathx.Vec3{}) {
		t.Error("it never goes back to rest")
	}
}

// A shell that is lobbed leaves a gun that points up, although the straight line
// to its target runs down through the planet; and the guns astern fire astern.
func TestAimFollowsTheShellsPath(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.Artillery, 1, base)
	foe := spawn(t, w, defs.VehicleFabricator, 2, at(w, base, 220, 0))
	d := w.launch(gun, &gun.Def.Weapon, foe, hitCenter(foe))
	if up := mathx.Asin(d.Dot(base)); up < 0.7 || up > 0.9 {
		t.Errorf("it aims %.2f rad up, want about a quarter of pi", up)
	}
	if hitCenter(foe).Sub(gun.Pos).Dot(base) > 0 {
		t.Error("setup: the target isn't below the horizon")
	}
	ship := defs.Get(defs.NavalBattleship)
	u := &Unit{Def: ship, Pos: base.Scale(505), Forward: gun.Forward}
	body := u.bodyFacing(base)
	for _, s := range []float64{1, -1} {
		p := muzzlePos(u, &ship.Weapon, u.Pos.Add(body.Scale(300*s))).Sub(u.Pos).Dot(body)
		if want := s * (ship.Weapon.Muzzle.Pivot + ship.Weapon.Muzzle.Forward); math.Abs(p-want) > 0.1 {
			t.Errorf("target %v ahead: its shells leave at %v, want %v", 300*s, p, want)
		}
	}
}

// Who sees a shot learns which unit fired it only if they see that unit, and an
// enemy's aim only with its target.
func TestAimAndShooterHideWhatFogHides(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.Artillery, 1, base)
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -60, 0))
	spawn(t, w, defs.EnergyPlant, 1, at(w, base, 215, 30))
	w.Players[0].Energy.Stored = 1e5
	foe := spawn(t, w, defs.VehicleFabricator, 2, at(w, base, 220, 0))
	foe.Health = 1e9
	if !stepUntil(w, 5*TickRate, func() bool { return len(w.Projectiles) > 0 }) {
		t.Fatal("it never fired")
	}
	mine := w.SnapshotFor(1)
	if p := mine.Projectiles[0]; p.Shooter != gun.ID || p.Step == (mathx.Vec3{}) {
		t.Errorf("its owner sees a shot by %d, step %v", p.Shooter, p.Step)
	}
	if !stepUntil(w, 5*TickRate, func() bool { return len(w.SnapshotFor(2).Projectiles) > 0 }) {
		t.Fatal("player 2 never sees the shell")
	}
	if s := w.SnapshotFor(2); s.Projectiles[0].Shooter != 0 {
		t.Error("the shell names a gun that player 2 can't see")
	}
}
