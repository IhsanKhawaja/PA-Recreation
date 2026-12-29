package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func repair(w *World, u *Unit, target protocol.EntityID, pos mathx.Vec3, radius float64) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdRepair, Units: []protocol.EntityID{u.ID}, Target: target, Body: 1, Pos: pos, Radius: radius}})
}

// repairWorld has a fabricator of player 1 with plenty of metal and energy.
func repairWorld(t *testing.T) (*World, *Unit, mathx.Vec3) {
	w, fab, base := wreckWorld(t)
	w.Players[0].Metal.Stored = 20000
	return w, fab, base
}

// Healing half a tank takes half the metal and half the time building one does.
func TestRepairOne(t *testing.T) {
	w, fab, base := repairWorld(t)
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	tank.Health = tank.Def.MaxHealth / 2
	before := w.Players[0].Metal.Stored
	repair(w, fab, tank.ID, mathx.Vec3{}, 0)
	if s := findUnit(t, w, fab.ID); s.Building != tank.ID || s.OrderQueue[0].Kind != protocol.OrderRepair {
		t.Error("the snapshot doesn't say who heals what")
	}
	ticks := 1
	for ; tank.Health < tank.Def.MaxHealth && ticks < 60*TickRate; ticks++ {
		w.Step(nil)
	}
	half := tank.Def.Cost.Metal / 2
	if want := half / fab.Def.BuildRate * TickRate; math.Abs(float64(ticks)-want) > 2 {
		t.Errorf("healed in %d ticks, want %v", ticks, want)
	}
	if got := before - w.Players[0].Metal.Stored; math.Abs(got-half) > 1 {
		t.Errorf("it cost %v metal, want %v", got, half)
	}
	w.Step(nil)
	if len(fab.Orders) != 0 {
		t.Errorf("still busy: %+v", fab.Orders)
	}
}

// Without metal nothing heals.
func TestRepairNeedsMetal(t *testing.T) {
	w, fab, base := repairWorld(t)
	w.Players[0].Metal.Stored = 0
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	tank.Health = 1
	repair(w, fab, tank.ID, mathx.Vec3{}, 0)
	for range 40 {
		w.Step(nil)
	}
	if tank.Health != 1 {
		t.Errorf("healed to %v for nothing", tank.Health)
	}
}

// A circle: everything damaged in it, structures too, near and far, and not
// what is outside, the enemy's or unfinished.
func TestRepairCircle(t *testing.T) {
	w, fab, base := repairWorld(t)
	var in []*Unit
	for i, d := range []protocol.DefID{defs.VehicleTank, defs.DefenseTurret, defs.BotRaider} {
		u := spawn(t, w, d, 1, at(w, base, 80, float64(40*i-40)))
		u.Health = u.Def.MaxHealth * 0.8
		in = append(in, u)
	}
	out := spawn(t, w, defs.VehicleTank, 1, at(w, base, -120, 0))
	out.Health = 10
	repair(w, fab, 0, at(w, base, 80, 0).Scale(505), 60)
	if !stepUntil(w, 90*TickRate, func() bool { return len(fab.Orders) == 0 }) {
		t.Fatalf("never done: %+v", fab.Orders)
	}
	for _, u := range in {
		if u.Health < u.Def.MaxHealth {
			t.Errorf("%s left at %v", u.Def.Name, u.Health)
		}
	}
	if out.Health != 10 {
		t.Error("it healed a tank outside the circle")
	}
}

// Orders that make no sense are ignored: a tank healing, an enemy, itself, an odd circle.
func TestRepairRefused(t *testing.T) {
	w, fab, base := repairWorld(t)
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	foe := spawn(t, w, defs.BotFactory, 2, at(w, base, 0, 300))
	tank.Health, foe.Health, fab.Health = 10, 10, 10
	repair(w, tank, fab.ID, mathx.Vec3{}, 0)
	repair(w, fab, foe.ID, mathx.Vec3{}, 0)
	repair(w, fab, fab.ID, mathx.Vec3{}, 0)
	repair(w, fab, 0, base.Scale(505), math.NaN())
	repair(w, fab, 0, mathx.Vec3{}, 50)
	if len(tank.Orders) != 0 || len(fab.Orders) != 0 {
		t.Errorf("orders: %+v %+v", tank.Orders, fab.Orders)
	}
}

// A builder told to assist a unit heals it on the way, and the one it helps.
func TestRepairWhileFollowing(t *testing.T) {
	w, fab, base := repairWorld(t)
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 25, 0))
	tank.Health = 50
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: []protocol.EntityID{fab.ID}, Target: tank.ID},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: at(w, base, 160, 0).Scale(505)}})
	if !stepUntil(w, 40*TickRate, func() bool { return tank.Health >= tank.Def.MaxHealth }) {
		t.Errorf("the tank is at %v", tank.Health)
	}
	if len(fab.Orders) == 0 {
		t.Error("it stopped following")
	}
}

// A chasing builder catches up with what it was told to heal.
func TestRepairMovingTarget(t *testing.T) {
	w, fab, base := repairWorld(t)
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 70, 0))
	tank.Health = 50
	repair(w, fab, tank.ID, mathx.Vec3{}, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: at(w, base, 330, 0).Scale(505)}})
	if !stepUntil(w, 90*TickRate, func() bool { return tank.Health >= tank.Def.MaxHealth }) {
		t.Errorf("the tank is at %v, orders %+v", tank.Health, fab.Orders)
	}
}

// On patrol a builder heals, finishes what somebody left unbuilt and takes
// wrecks, and goes on patrolling.
func TestPatrolWork(t *testing.T) {
	w, fab, base := repairWorld(t)
	tower := spawn(t, w, defs.DefenseTurret, 1, at(w, base, 40, 0))
	tower.Health = 1000
	site := spawn(t, w, defs.EnergyPlant, 1, at(w, base, -10, 45))
	site.Built, site.Health = 0.7, 700
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, -40))
	kill(w, dead, 0)
	see(w)
	w.Players[0].Metal.Stored = 10000
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{fab.ID}, Body: 1, Pos: base.Scale(505), Radius: 50}})
	done := func() bool {
		return tower.Health >= tower.Def.MaxHealth && site.Built >= 1 && w.Wreck(dead.ID) == nil
	}
	if !stepUntil(w, 150*TickRate, done) {
		t.Errorf("tower %v, site %v, wreck %v, orders %+v", tower.Health, site.Built, w.Wreck(dead.ID), fab.Orders)
	}
	w.Step(nil)
	if n := len(fab.Orders); n == 0 || fab.Orders[n-1].Kind != OrderPatrol {
		t.Errorf("the patrol is gone: %+v", fab.Orders)
	}
}

func TestRepairDeterministic(t *testing.T) {
	run := func() uint64 {
		w, fab, base := repairWorld(t)
		for i := range 6 {
			u := spawn(t, w, defs.VehicleTank, 1, at(w, base, 60, float64(20*i-60)))
			u.Health = float64(40 * (i + 1))
		}
		repair(w, fab, 0, at(w, base, 60, 0).Scale(505), 80)
		for range 600 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Errorf("%x and %x", a, b)
	}
}

// A builder on patrol doesn't stand at a wreck that the full storage has no
// room for while something beside it needs healing.
func TestPatrolLeavesWreckWhenFull(t *testing.T) {
	w, fab, base := repairWorld(t)
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, -40))
	kill(w, dead, 0)
	see(w)
	w.Players[0].Metal.Stored = 1000
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{fab.ID}, Body: 1, Pos: base.Scale(505), Radius: 50}})
	if !stepUntil(w, 20*TickRate, func() bool { return fab.reclaiming != 0 }) {
		t.Fatal("setup: it takes no metal")
	}
	w.Players[0].Metal.Stored = w.Players[0].Metal.Capacity
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, -20))
	tank.Health = 200
	if !stepUntil(w, 60*TickRate, func() bool { return tank.Health > 210 }) {
		t.Errorf("the tank is at %v, orders %+v", tank.Health, fab.Orders)
	}
}

// Who follows a builder that heals a busy factory heals it too.
func TestFollowerHealsWithLeader(t *testing.T) {
	w, fab, base := repairWorld(t)
	fac := spawn(t, w, defs.BotFactory, 1, at(w, base, 45, 0))
	fac.Health = 1000
	fac.Queue = []protocol.DefID{defs.BotHeavy, defs.BotHeavy, defs.BotHeavy, defs.BotHeavy, defs.BotHeavy, defs.BotHeavy}
	other := spawn(t, w, defs.BotFabricator, 1, at(w, base, 0, 12))
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -100, 0))
	w.Players[0].Energy.Stored = 200000
	repair(w, fab, fac.ID, mathx.Vec3{}, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: []protocol.EntityID{other.ID}, Target: fab.ID}})
	for range 20 {
		w.Step(nil)
	}
	before := fac.Health
	for range 40 {
		w.Step(nil)
	}
	each := fab.Def.BuildRate / fac.Def.Cost.Metal * fac.Def.MaxHealth * 2
	if got := fac.Health - before; got < 1.9*each || got > 2.1*each {
		t.Errorf("healed %v in 2 s, want %v from two builders", got, 2*each)
	}
}
