package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A tank gathers speed, brakes in time for its target, and never changes speed
// by more than its def allows on the way.
func TestTankGathersSpeedAndBrakes(t *testing.T) {
	for _, id := range []protocol.DefID{defs.VehicleTank, defs.VehicleAssault, defs.VehicleTitan, defs.VehicleScout} {
		w, base := combatWorld()
		u := spawn(t, w, id, 1, base)
		d := u.Def
		goal := at(w, base, 200, 0)
		move(w, u, goal, false)
		pace, top, ticks := u.motion.pace, 0.0, 0
		for ; len(u.Orders) > 0 && ticks < 60*TickRate; ticks++ {
			from := u.Pos
			w.Step(nil)
			now := u.Pos.AngleTo(from) * from.Len() * TickRate
			if up := now - pace; len(u.Orders) > 0 && (up > d.Accel*TickDT+0.05 || -up > d.Brake*TickDT+0.05) {
				t.Fatalf("%s, tick %d: from %.2f to %.2f in a tick", id, ticks, pace, now)
			}
			pace, top = now, math.Max(top, now)
		}
		if len(u.Orders) > 0 || surfaceDist(w.Bodies[0], u.Pos, goal) > 1 {
			t.Fatalf("%s did not arrive", id)
		}
		if math.Abs(top-d.Speed) > 0.05 {
			t.Errorf("%s got to %.2f, its speed is %v", id, top, d.Speed)
		}
		if limit := 200/d.Speed + d.Speed/d.Accel + d.Speed/d.Brake + 1.5; float64(ticks)*TickDT > limit {
			t.Errorf("%s took %.1f s, want at most %.1f", id, float64(ticks)*TickDT, limit)
		}
	}
}

// Told to stop, a tank runs out of its speed within v²/2b; legs stop at once.
func TestStopRunsOut(t *testing.T) {
	for _, id := range []protocol.DefID{defs.VehicleTank, defs.NavalHover, defs.BotRaider} {
		w, base := combatWorld()
		u := spawn(t, w, id, 1, base)
		move(w, u, at(w, base, 200, 0), false)
		for range 5 * TickRate {
			w.Step(nil)
		}
		u.Orders, u.move = nil, moveState{}
		from := u.Pos
		for range 5 * TickRate {
			w.Step(nil)
		}
		want := 0.0
		if u.Def.Brake > 0 {
			want = u.Def.Speed * u.Def.Speed / (2 * u.Def.Brake)
		}
		if got := u.Pos.Dist(from); math.Abs(got-want) > 0.06*u.Def.Speed {
			t.Errorf("%s rolled on %.2f, want about %.2f", id, got, want)
		}
		if u.motion != (inertia{}) {
			t.Errorf("%s still has %+v", id, u.motion)
		}
	}
}

// A tank eases into a turn and out of it, no faster than its rate, and ends it
// exactly where it was told to.
func TestTurnHasWeight(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	for _, id := range []protocol.DefID{defs.VehicleTank, defs.VehicleAssault, defs.NavalBattleship, defs.VehicleTitan} {
		d := defs.Get(id)
		u := &Unit{Def: d}
		fwd, want := mathx.V3(0, 0, 1), mathx.V3(0, 0, -1)
		spin, fastest, ticks := 0.0, 0.0, 0
		for ; fwd != want && ticks < 60*TickRate; ticks++ {
			next := u.turnHull(up, fwd, want)
			now := fwd.AngleTo(next) * TickRate
			if now > d.TurnRate+1e-6 || next != want && math.Abs(now-spin) > d.TurnAccel*TickDT+1e-6 {
				t.Fatalf("%s, tick %d: turns at %.2f after %.2f", id, ticks, now, spin)
			}
			fwd, spin, fastest = next, now, math.Max(fastest, now)
		}
		if fwd != want {
			t.Fatalf("%s never got round", id)
		}
		if took, least := float64(ticks)*TickDT, math.Pi/d.TurnRate; took < least || took > least+1.6*d.TurnRate/d.TurnAccel+0.2 {
			t.Errorf("%s turned round in %.2f s, at its full rate it takes %.2f", id, took, least)
		}
	}
}

// Speed and turn are part of the state that online matches compare.
func TestWeightIsHashed(t *testing.T) {
	w, base := combatWorld()
	u := spawn(t, w, defs.VehicleTank, 1, base)
	h := w.Hash()
	u.motion.pace = 1
	if w.Hash() == h {
		t.Error("speed is not hashed")
	}
	u.motion = inertia{spin: 1}
	if w.Hash() == h {
		t.Error("spin is not hashed")
	}
}

// A parked tank turns its turret, not its hull.
func TestParkedHullStaysPut(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	victim := spawn(t, w, defs.EnergyPlant, 2, at(w, base, -60, 0)) // behind it
	was, fired := tank.Forward, false
	for range 4 * TickRate {
		w.Step(nil)
		fired = fired || len(w.Projectiles) > 0
	}
	if !fired || victim.Health >= victim.Def.MaxHealth {
		t.Fatal("it never hit what is behind it")
	}
	if tank.Forward.Dot(was) < 0.9999 {
		t.Errorf("its hull turned by %.2f radians", tank.Forward.AngleTo(was))
	}
}
