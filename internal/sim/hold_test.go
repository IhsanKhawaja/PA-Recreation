package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A tank that holds its position shoots at what is in range, and neither goes for
// what it only sees nor after somebody who hits it, until it is told something else.
func TestHoldPosition(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	far := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 125, 0))
	order := func(c protocol.Command) {
		c.Player, c.Units = 1, []protocol.EntityID{tank.ID}
		w.Step([]protocol.Command{c})
	}
	order(protocol.Command{Kind: protocol.CmdMove, Body: tank.Body, Pos: at(w, base, 0, 90)})
	order(protocol.Command{Kind: protocol.CmdHold})
	if s := w.SnapshotFor(1); len(tank.Orders) != 0 || !findState(s, tank.ID).Hold {
		t.Fatalf("it doesn't hold: %+v", tank.Orders)
	}
	for range 60 { // it brakes
		w.Step(nil)
	}
	pos := tank.Pos
	for i := range 200 {
		if i%50 == 0 {
			tank.combat.hitBy = far.ID
		}
		w.Step(nil)
	}
	if d := tank.Pos.Dist(pos); d > 1 || far.Health < far.Def.MaxHealth {
		t.Errorf("it moved %.1f, the plant has %.0f of %.0f", d, far.Health, far.Def.MaxHealth)
	}
	near := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 0, 60))
	if !stepUntil(w, 100, func() bool { return near.Health < near.Def.MaxHealth }) {
		t.Error("it doesn't shoot at what is in range")
	}
	w.removeUnit(near.ID)
	order(protocol.Command{Kind: protocol.CmdFire}) // no order to go anywhere
	if !tank.hold {
		t.Error("the fire mode ended it")
	}
	order(protocol.Command{Kind: protocol.CmdStop})
	if !stepUntil(w, 100, func() bool { return len(tank.Orders) > 0 }) {
		t.Error("it still holds after another order")
	}
}
