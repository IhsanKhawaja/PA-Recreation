package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// C3: retaliation. A "ranged hit" is simulated with w.hit from an attacker
// that sits beyond the victim's sight and weapon range.

const retalDist = 160 // beyond a tank's sight (130), within its leash (200)

func retalSetup(t *testing.T, victim protocol.DefID) (w *World, base mathx.Vec3, v, atk *Unit) {
	t.Helper()
	w, base = combatWorld()
	v = spawn(t, w, victim, 1, base)
	atk = spawn(t, w, defs.BotRaider, 2, at(w, base, retalDist, 0))
	if inSight(v, atk) || inRange(v, atk) {
		t.Fatalf("setup: attacker already seen")
	}
	return
}

func TestRetaliateChasesAndKills(t *testing.T) {
	w, _, tank, atk := retalSetup(t, defs.VehicleTank)
	for range 3 * TickRate {
		w.Step(nil)
	}
	if len(tank.Orders) != 0 {
		t.Fatalf("tank moved without being hit: %+v", tank.Orders)
	}
	w.hit(tank, 1, 2, atk.ID)
	w.Step(nil)
	if tank.combat.engage != atk.ID {
		t.Fatalf("tank engage %d, want attacker %d", tank.combat.engage, atk.ID)
	}
	if !stepUntil(w, 40*TickRate, gone(w, atk)) {
		t.Fatalf("tank did not kill the attacker (tank health %.0f)", tank.Health)
	}
}

func TestRetaliateNeighborJoins(t *testing.T) {
	w, base, tank, atk := retalSetup(t, defs.VehicleTank)
	ally := spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 30))
	far := spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 600))
	w.hit(tank, 1, 2, atk.ID)
	w.Step(nil)
	if ally.combat.engage != atk.ID {
		t.Fatalf("nearby tank engage %d, want %d", ally.combat.engage, atk.ID)
	}
	if far.combat.engage != 0 || far.combat.alert != 0 {
		t.Fatalf("distant tank was alerted")
	}
}

func TestRetaliateKeepsPlayerMove(t *testing.T) {
	w, base, tank, atk := retalSetup(t, defs.VehicleTank)
	dest := at(w, base, -100, 0)
	moveCmd(w, tank, dest, false)
	w.hit(tank, 1, 2, atk.ID)
	for range 10 {
		w.Step(nil)
		if len(tank.Orders) == 0 {
			break // arrived
		}
		if tank.Orders[0].Kind != OrderMove || tank.combat.engage != 0 {
			t.Fatalf("move order overridden: %+v engage %d", tank.Orders, tank.combat.engage)
		}
	}
}

func TestRetaliateFabricatorDoesNotChase(t *testing.T) {
	w, _, fab, atk := retalSetup(t, defs.VehicleFabricator)
	w.hit(fab, 1, 2, atk.ID)
	for range 5 * TickRate {
		w.Step(nil)
		if fab.combat.engage != 0 || len(fab.Orders) != 0 {
			t.Fatalf("builder chased: %+v", fab.Orders)
		}
	}
}

func TestRetaliateBeyondLeashIgnored(t *testing.T) {
	w, base, tank, _ := retalSetup(t, defs.VehicleTank)
	far := spawn(t, w, defs.BotRaider, 2, at(w, base, 400, 0))
	w.hit(tank, 1, 2, far.ID)
	for range 2 * TickRate {
		w.Step(nil)
	}
	if tank.combat.engage != 0 || len(tank.Orders) != 0 {
		t.Fatalf("tank chased an attacker beyond its leash")
	}
}

// A fleeing attacker is chased only as far as the leash, then the tank stops.
func TestRetaliateLeashStopsChase(t *testing.T) {
	w, base, tank, atk := retalSetup(t, defs.VehicleTank)
	start := tank.Pos
	moveCmd(w, atk, at(w, base, 1500, 0), false)
	w.hit(tank, 1, 2, atk.ID)
	leash := float64(RetaliateLeash * tank.Def.Weapon.Range)
	engaged := false
	for range 60 * TickRate {
		w.Step(nil)
		engaged = engaged || tank.combat.engage != 0
		if d := tank.Pos.Sub(start).Len(); d > leash+atk.Def.Radius+tank.Def.Radius+10 {
			t.Fatalf("tank strayed %.0f beyond the leash %.0f", d, leash)
		}
	}
	if !engaged {
		t.Fatal("tank never chased")
	}
	if len(tank.Orders) != 0 || tank.combat.engage != 0 {
		t.Fatalf("tank still engaged after leash: %+v", tank.Orders)
	}
}

func TestRetaliateDeterministic(t *testing.T) {
	run := func() uint64 {
		w, base, tank, atk := retalSetup(t, defs.VehicleTank)
		spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 30))
		w.hit(tank, 1, 2, atk.ID)
		for range 20 * TickRate {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hashes differ: %x %x", a, b)
	}
}

func TestHashCoversRetaliation(t *testing.T) {
	w, _, tank, atk := retalSetup(t, defs.VehicleTank)
	h := w.Hash()
	tank.combat.alert = atk.ID
	if w.Hash() == h {
		t.Fatal("alert not hashed")
	}
	h = w.Hash()
	tank.combat.engageLeash = 5
	if w.Hash() == h {
		t.Fatal("leash not hashed")
	}
}
