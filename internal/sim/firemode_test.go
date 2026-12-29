package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func fireMode(w *World, u *Unit, m protocol.FireMode) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdFire, Units: []protocol.EntityID{u.ID}, Count: int(m)}})
}

// Holding fire a tank shoots at nobody, not when hit either, but at what it is
// ordered to attack. Returning fire it shoots once it is hit, and stops again.
func TestFireModes(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 0))
	hurt := func(ticks int) bool {
		before := plant.Health
		for range ticks {
			w.Step(nil)
		}
		return plant.Health < before
	}
	if !hurt(100) {
		t.Fatal("setup: it should shoot at will")
	}
	fireMode(w, tank, protocol.HoldFire)
	hurt(40) // shots on their way
	if tank.combat.hitBy = plant.ID; hurt(100) {
		t.Error("it doesn't hold its fire")
	}
	if len(tank.Orders) != 0 {
		t.Errorf("it moves: %+v", tank.Orders)
	}
	attack(w, tank, plant, false)
	if !hurt(100) {
		t.Error("holding fire it must still attack what it is told to")
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{tank.ID}}})
	fireMode(w, tank, protocol.ReturnFire)
	hurt(40)
	if hurt(100) {
		t.Error("nobody hit it, and it shoots")
	}
	if tank.combat.hitBy = plant.ID; !hurt(100) {
		t.Error("it doesn't return the fire")
	}
	if hurt(provokedFor + 40); hurt(100) {
		t.Error("it goes on shooting")
	}
	fireMode(w, tank, 77)
	if tank.fire != protocol.ReturnFire {
		t.Error("a mode that doesn't exist was taken")
	}
}

// A sight engagement ends with hold fire, and the commander's anti-air guns
// stay quiet too.
func TestHoldFireEverywhere(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	spawn(t, w, defs.EnergyPlant, 2, at(w, base, 125, 0))
	if !stepUntil(w, 40, func() bool { return len(tank.Orders) > 0 }) {
		t.Fatal("setup: it should go for the plant")
	}
	fireMode(w, tank, protocol.HoldFire)
	pos := tank.Pos
	for range 60 {
		w.Step(nil)
	}
	if tank.Pos.Dist(pos) > 3 {
		t.Error("it went on")
	}
	c := spawn(t, w, defs.Commander, 1, at(w, base, 0, 200))
	fireMode(w, c, protocol.HoldFire)
	plane := spawn(t, w, defs.AirScout, 2, at(w, base, 20, 200))
	for range 60 {
		w.Step(nil)
	}
	if plane.Health < plane.Def.MaxHealth {
		t.Error("the commander shot at the plane")
	}
}

// With a pace a fast unit moves like the slow one it goes with.
func TestMovePace(t *testing.T) {
	w, base := combatWorld()
	fast, slow := spawn(t, w, defs.BotBomb, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 25))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{fast.ID, slow.ID}, Body: 1, Pos: at(w, base, 300, 12).Scale(505), Pace: slow.Def.Speed}})
	for range 10 * TickRate {
		w.Step(nil)
	}
	if d := fast.Pos.Dist(at(w, base, 0, 0).Scale(505)); d < 80 || d > 105 {
		t.Errorf("the fast one is %v away after 10 s at 10", d)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(fast.Orders)+len(slow.Orders) == 0 }) {
		t.Error("they never arrive")
	}
	for _, bad := range []float64{math.NaN(), -3, math.Inf(1), 1e-300} {
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{fast.ID}, Body: 1, Pos: base.Scale(505), Pace: bad}})
		p := fast.Pos
		for range 20 {
			w.Step(nil)
		}
		if fast.Pos == p || fast.Pos != fast.Pos || fast.Pos == (mathx.Vec3{}) {
			t.Errorf("pace %v: at %v", bad, fast.Pos)
		}
	}
}

// Hit once from far away, a tank that returns fire goes for the enemy and gives
// up again, instead of walking up to it without a shot.
func TestReturnFireGivesUp(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	far := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 190, 0))
	fireMode(w, tank, protocol.ReturnFire)
	tank.combat.hitBy = far.ID
	w.Step(nil)
	w.Step(nil)
	if len(tank.Orders) == 0 {
		t.Fatal("setup: it should go for whoever hit it")
	}
	for range 20 * TickRate {
		w.Step(nil)
	}
	if d := tank.Pos.Sub(far.Pos).Len(); d < 100 || len(tank.Orders) != 0 {
		t.Errorf("it is %.0f away with orders %+v", d, tank.Orders)
	}
}
