package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// C2: focus targets persist through move orders; retarget scoring.

func moveCmd(w *World, u *Unit, dir mathx.Vec3, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: u.Body, Pos: dir, Append: appendIt}})
}

// focusSetup: a tank told to attack an enemy energy plant (a low-priority
// target) with an armed enemy raider also in range, which auto-acquire
// would prefer. Returns once the tank has the plant as its focus and its
// team sees it.
func focusSetup(t *testing.T) (w *World, base mathx.Vec3, tank, plant, raider *Unit) {
	t.Helper()
	w, base = combatWorld()
	tank = spawn(t, w, defs.VehicleTank, 1, base)
	plant = spawn(t, w, defs.EnergyPlant, 2, at(w, base, 50, 0))
	raider = spawn(t, w, defs.BotRaider, 2, at(w, base, -45, 20))
	attack(w, tank, plant, false)
	if !stepUntil(w, 40, func() bool { return tank.combat.focus == plant.ID && w.unitVisibleTo(1, plant) }) {
		t.Fatalf("setup: focus %d, plant visible %v", tank.combat.focus, w.unitVisibleTo(1, plant))
	}
	return w, base, tank, plant, raider
}

// An attack order followed by a plain move: the tank keeps shooting the
// plant while it walks past, rather than switching to the armed raider.
func TestFocusKeptThroughMove(t *testing.T) {
	w, base, tank, plant, raider := focusSetup(t)
	moveCmd(w, tank, at(w, base, 0, 140), false)
	if len(tank.Orders) != 1 || tank.Orders[0].Kind != OrderMove {
		t.Fatalf("setup: orders %+v, want just the move", tank.Orders)
	}
	h0 := plant.Health
	inRangeTicks := 0
	for range 200 {
		w.Step(nil)
		if w.Unit(tank.ID) == nil || w.Unit(plant.ID) == nil {
			break
		}
		if inRange(tank, plant) {
			inRangeTicks++
			if tank.combat.target != plant.ID {
				t.Fatalf("tick %d: target %d while the focus plant %d is in range (raider %d)", w.tick, tank.combat.target, plant.ID, raider.ID)
			}
		}
	}
	if inRangeTicks < 2*TickRate {
		t.Fatalf("setup: plant in range only %d ticks of the walk", inRangeTicks)
	}
	if plant.Health >= h0 {
		t.Fatalf("plant took no damage during the walk (%.0f -> %.0f)", h0, plant.Health)
	}
	if !tank.moving() && len(tank.Orders) > 0 {
		t.Fatal("tank stopped walking")
	}
}

// Proof the rule can fail: with no attack order the tank picks the raider.
func TestNoFocusPrefersArmedRaider(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	spawn(t, w, defs.EnergyPlant, 2, at(w, base, 50, 0))
	raider := spawn(t, w, defs.BotRaider, 2, at(w, base, -45, 20))
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target != 0 }) || tank.combat.target != raider.ID {
		t.Fatalf("target %d, want raider %d", tank.combat.target, raider.ID)
	}
}

// Stop clears the focus; a new attack order replaces it.
func TestStopClearsFocus(t *testing.T) {
	w, _, tank, plant, raider := focusSetup(t)
	attack(w, tank, raider, false)
	if tank.combat.focus != raider.ID {
		t.Fatalf("focus %d after attacking the raider, want %d", tank.combat.focus, raider.ID)
	}
	attack(w, tank, plant, false)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{tank.ID}}})
	if tank.combat.focus != 0 {
		t.Fatalf("focus %d after stop, want 0", tank.combat.focus)
	}
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target == raider.ID }) {
		t.Fatalf("after stop the tank aims at %d, want the armed raider %d", tank.combat.target, raider.ID)
	}
}

// A focus its team can no longer see is dropped (G7 fog).
func TestFocusClearedOutOfSight(t *testing.T) {
	w, base, tank, plant, raider := focusSetup(t)
	w.removeUnit(raider.ID) // nothing to fight on the way
	moveCmd(w, tank, at(w, base, -400, 0), false)
	if !stepUntil(w, 60*TickRate, func() bool { return !w.unitVisibleTo(1, plant) }) {
		t.Fatal("setup: plant never left player 1's vision")
	}
	w.Step(nil)
	if tank.combat.focus != 0 {
		t.Fatalf("focus %d on a plant the team can't see, want 0", tank.combat.focus)
	}
}

// The focus dies: it is cleared and the tank retargets by score, taking an
// armed raider over a closer harmless fabricator.
func TestFocusDiesRetargetsThreat(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	x := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 0, -50))
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 30, 0))
	raider := spawn(t, w, defs.BotRaider, 2, at(w, base, -75, 0))
	attack(w, tank, x, false)
	if !stepUntil(w, 40, func() bool { return tank.combat.target == x.ID }) {
		t.Fatal("setup: tank never aimed at its attack target")
	}
	x.Health = 0
	w.Step(nil)
	if tank.combat.focus != 0 {
		t.Fatalf("focus %d on a dead unit", tank.combat.focus)
	}
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target != 0 }) || tank.combat.target != raider.ID {
		t.Fatalf("retargeted to %d, want raider %d over the closer fabricator %d", tank.combat.target, raider.ID, fab.ID)
	}
}

// Scoring: the commander wins over another threat at a similar distance,
// and an armed threat wins over a closer harmless fabricator; equal scores
// go to the lower ID.
func TestScorePriorities(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 25, 0))
	raider := spawn(t, w, defs.BotRaider, 2, at(w, base, -60, 0))
	w.buildCombatGrid()
	if got := w.acquire(tank); got != raider {
		t.Fatalf("acquire = %v, want raider %d over closer fabricator %d", got, raider.ID, fab.ID)
	}
	cmdr := spawn(t, w, defs.Commander, 2, at(w, base, 0, 65))
	w.buildCombatGrid()
	if got := w.acquire(tank); got != cmdr {
		t.Fatalf("acquire = %v, want commander %d over raider %d at a similar distance", got, cmdr.ID, raider.ID)
	}
	// A commander far beyond a close threat loses: priority mixes with distance.
	w.removeUnit(cmdr.ID)
	near := spawn(t, w, defs.BotRaider, 2, at(w, base, 0, 15))
	w.buildCombatGrid()
	if got := w.acquire(tank); got != near {
		t.Fatalf("acquire = %v, want the nearest raider %d", got, near.ID)
	}
	// Ties by ID: two raiders mirrored at the same distance.
	w2, b2 := combatWorld()
	t2 := spawn(t, w2, defs.VehicleTank, 1, b2)
	a := spawn(t, w2, defs.BotRaider, 2, at(w2, b2, 0, 40))
	spawn(t, w2, defs.BotRaider, 2, at(w2, b2, 0, 40))
	w2.buildCombatGrid()
	if got := w2.acquire(t2); got != a {
		t.Fatalf("tie: acquire = %v, want the lower ID %d", got, a.ID)
	}
}

// Focus and scoring are deterministic and the focus is hashed.
func TestFocusDeterminism(t *testing.T) {
	run := func() uint64 {
		w, base := combatWorld()
		var tanks []protocol.EntityID
		for i := range 8 {
			tanks = append(tanks, spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(i%4)*12, float64(i/4)*12)).ID)
			spawn(t, w, defs.BotRaider, 2, at(w, base, 150+float64(i%4)*12, float64(i/4)*12))
		}
		plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 80, 60))
		spawn(t, w, defs.Commander, 2, at(w, base, 200, 0))
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: tanks, Target: plant.ID}})
		for range 40 {
			w.Step(nil)
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: tanks, Body: 1, Pos: at(w, base, 160, 120)}})
		for range 900 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("diverged: %x vs %x", a, b)
	}
	w, _, tank, _, _ := focusSetup(t)
	h := w.Hash()
	tank.combat.focus = 0
	if w.Hash() == h {
		t.Fatal("Hash ignores the focus target")
	}
}
