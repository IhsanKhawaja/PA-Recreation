package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A3: turreted vs fixed-weapon combat. Fixed-weapon land units strafe
// (body toward the target, path unchanged, slower off-forward); turreted
// units fire on the move without turning; fixed-weapon aircraft fire only
// within the arc of their heading.

// newShots returns the projectiles fired by shooter that are not in seen,
// and marks them seen.
func newShots(w *World, shooter *Unit, seen map[uint64]bool) int {
	n := 0
	for _, p := range w.Projectiles {
		if p.Shooter == shooter.ID && !seen[uint64(p.ID)] {
			seen[uint64(p.ID)] = true
			n++
		}
	}
	return n
}

// aimCos is the cosine between v and the horizontal direction from u to t.
func aimCos(u, t *Unit, v mathx.Vec3) float64 {
	up := u.Pos.Norm()
	return v.ProjectOnPlane(up).Norm().Dot(t.Pos.Sub(u.Pos).ProjectOnPlane(up).Norm())
}

// A raider walking past an enemy keeps walking its path (its progress along
// it never goes backward), turns its body to face the enemy while its heading
// stays on the path, and fires only with the enemy inside its arc. With the
// enemy gone its body returns to the path direction.
func TestBotStrafesWhileMoving(t *testing.T) {
	w, base := combatWorld()
	e1 := defaultForward(base)
	raider := spawn(t, w, defs.BotRaider, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 80, 35)) // beside the path, unarmed
	move(w, raider, at(w, base, 220, 0), false)
	progress := func() float64 { return raider.Pos.Norm().Dot(e1) }

	seen := map[uint64]bool{}
	last := progress()
	shots, strafed := 0, false
	for range 4 * TickRate {
		w.Step(nil)
		if w.Unit(fab.ID) == nil || !raider.moving() {
			break
		}
		if p := progress(); p < last-1e-9 {
			t.Fatalf("raider went backward along its path (%.6f -> %.6f)", last, p)
		} else {
			last = p
		}
		// The heading follows the path (+x), not the target.
		if d := raider.Forward.ProjectOnPlane(raider.Pos.Norm()).Norm().Dot(e1); d < 0.95 {
			t.Fatalf("heading left the path while strafing (dot %.2f)", d)
		}
		if raider.combat.target == fab.ID && raider.Facing().Dot(raider.Forward) < 0.5 {
			strafed = true // body more than 60° off the heading
		}
		if n := newShots(w, raider, seen); n > 0 {
			shots += n
			if c := aimCos(raider, fab, raider.Facing()); c < FireArcCos-1e-6 {
				t.Fatalf("fired with the target %.2f off the body (want >= %.2f)", c, FireArcCos)
			}
		}
	}
	if !strafed {
		t.Error("raider never turned its body toward the target while moving")
	}
	if shots == 0 {
		t.Error("raider never fired while strafing")
	}
	if !raider.moving() {
		t.Fatal("setup: raider stopped before the test ended")
	}
	// Target gone: the body swings back to the heading at the turn rate.
	w.removeUnit(fab.ID)
	if !stepUntil(w, TickRate, func() bool { return raider.combat.facing == (mathx.Vec3{}) }) {
		t.Fatalf("body did not return to the heading (facing·forward %.2f)", raider.Facing().Dot(raider.Forward))
	}
}

// A raider walking away from an enemy behind it turns to face backward and
// walks at about StrafeBack of its speed; with nothing to shoot it walks at
// full speed.
func TestStrafeBackwardIsSlower(t *testing.T) {
	speed := func(withEnemy bool) (float64, bool) {
		w, base := combatWorld()
		raider := spawn(t, w, defs.BotRaider, 1, base)
		if withEnemy {
			spawn(t, w, defs.BotFabricator, 2, at(w, base, -12, 0))
		}
		move(w, raider, at(w, base, 300, 0), false)
		// Let it turn and get going, then time 10 ticks.
		for range TickRate {
			w.Step(nil)
		}
		backward := raider.Facing().Dot(raider.Forward) < -0.95
		from := raider.Pos
		for range 10 {
			w.Step(nil)
		}
		return raider.Pos.Sub(from).Len() / float64(10*TickDT), backward
	}
	free, _ := speed(false)
	back, backward := speed(true)
	if !backward {
		t.Fatal("raider did not turn to face the enemy behind it")
	}
	sp := defs.Get(defs.BotRaider).Speed
	if math.Abs(free-sp) > 0.05*sp {
		t.Errorf("free speed %.2f, want about %.2f", free, sp)
	}
	if want := float64(StrafeBack * sp); math.Abs(back-want) > 0.05*sp {
		t.Errorf("backward strafe speed %.2f, want about %.2f (StrafeBack x %.0f)", back, want, sp)
	}
}

func TestStrafeSpeedFactor(t *testing.T) {
	x, y := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)
	for _, c := range []struct {
		body mathx.Vec3
		want float64
	}{{x, 1}, {y, StrafeSide}, {x.Neg(), StrafeBack}} {
		if got := strafeSpeed(c.body, x); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("strafeSpeed(%v, +x) = %v, want %v", c.body, got, c.want)
		}
	}
}

// A tank (turreted) driving past an enemy fires on the move without turning
// its hull: its facing stays its heading, and the heading stays on the path.
func TestTankFiresOnTheMoveWithoutTurning(t *testing.T) {
	w, base := combatWorld()
	e1 := defaultForward(base)
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 60, 70)) // well off to the side
	move(w, tank, at(w, base, 220, 0), false)
	seen := map[uint64]bool{}
	shots := 0
	for range 4 * TickRate {
		w.Step(nil)
		if !tank.moving() {
			break
		}
		if tank.combat.facing != (mathx.Vec3{}) {
			t.Fatal("turreted tank strafed")
		}
		if d := tank.Forward.ProjectOnPlane(tank.Pos.Norm()).Norm().Dot(e1); d < 0.95 {
			t.Fatalf("tank hull turned off its path (dot %.2f)", d)
		}
		if n := newShots(w, tank, seen); n > 0 {
			shots += n
			if c := aimCos(tank, fab, tank.Forward); c >= FireArcCos {
				t.Fatalf("setup: target is inside the hull's arc (%.2f), test proves nothing", c)
			}
		}
	}
	if shots == 0 {
		t.Error("tank never fired while moving")
	}
}

// A fighter (fixed weapon, can't strafe) flying away from an enemy fighter
// behind it neither turns off its course nor fires.
func TestFighterFiresOnlyAhead(t *testing.T) {
	w, base := combatWorld()
	e1 := defaultForward(base)
	f := spawn(t, w, defs.AirFighter, 1, base)
	enemy := spawn(t, w, defs.AirFighter, 2, at(w, base, -30, 0))
	hp := enemy.Health
	move(w, f, at(w, base, 400, 0), false)
	for range TickRate / 2 {
		w.Step(nil)
		if f.combat.target == 0 {
			continue
		}
		if f.combat.facing != (mathx.Vec3{}) {
			t.Fatal("fighter strafed")
		}
		if d := f.Forward.ProjectOnPlane(f.Pos.Norm()).Norm().Dot(e1); d < 0.95 {
			t.Fatalf("fighter turned off its course (dot %.2f)", d)
		}
	}
	if f.combat.target == 0 {
		t.Fatal("setup: fighter never targeted the enemy behind it")
	}
	if w.Unit(enemy.ID).Health != hp {
		t.Error("fighter hit a target behind it")
	}
}
