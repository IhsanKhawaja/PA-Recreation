package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Bombers keep flying in a fight and come back for pass after
// pass, whatever order brought them there; a gunship hovers.
func TestAttackPasses(t *testing.T) {
	for _, c := range []struct {
		unit, foe protocol.DefID
		order     protocol.CommandKind // 0 = none: it is close by and idle
		passes    bool
	}{
		{defs.AirBomber, defs.DefenseTurret, protocol.CmdAttack, true},
		{defs.AirBomber, defs.VehicleTank, protocol.CmdAttackMove, true},
		{defs.AdvAirBomber, defs.DefenseTurret, 0, true},
		{defs.AirFighter, defs.AirBomber, protocol.CmdAttack, false},
		{defs.AirGunship, defs.DefenseTurret, protocol.CmdAttack, false},
	} {
		w, base := flatWorld()
		u := spawn(t, w, c.unit, 1, base)
		spawn(t, w, defs.EnergyStorage, 1, at(w, base, -200, 0))
		foe := spawn(t, w, c.foe, 2, at(w, base, 45, 0))
		d := *foe.Def
		d.Weapon, d.Speed, d.MaxHealth = defs.Weapon{}, 0, 1e7
		foe.Def, foe.Health = &d, 1e7
		see(w)
		cmd := protocol.Command{Player: 1, Kind: c.order, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: foe.Pos, Target: foe.ID}
		w.Players[0].Energy.Stored = 1e5
		if c.order != 0 {
			w.Step([]protocol.Command{cmd})
		}
		over, ahead, far, slow, shots := 0, true, 0.0, 0, 0
		for i := range 30 * TickRate {
			w.Players[0].Energy.Stored = 1e5
			from, before := u.Pos, foe.Health
			w.Step(nil)
			if foe.Health < before {
				shots++
			}
			if i < 3*TickRate { // climbing, turning in
				continue
			}
			if u.Pos.Sub(from).Len() < 0.5*u.Def.Speed*TickDT {
				slow++
			}
			to := foe.Pos.Sub(u.Pos).ProjectOnPlane(u.Pos.Norm())
			now := u.Forward.Dot(to) > 0
			if ahead && !now {
				over++
			}
			ahead, far = now, max(far, to.Len())
		}
		if shots == 0 || far > 1.4*u.Def.SightRange {
			t.Errorf("%s: %d hits, up to %.0f away from its target", c.unit, shots, far)
		}
		if c.passes && (over < 3 || slow > 15) || !c.passes && over > 0 {
			t.Errorf("%s at a %s, order %d: %d passes, %d slow ticks", c.unit, c.foe, c.order, over, slow)
		}
	}
}

// A bomber finishes what it started instead of drifting from one building to
// the next that its passes bring near, and doesn't circle with nothing to drop.
func TestPassesKeepTheirTarget(t *testing.T) {
	w, base := flatWorld()
	u := spawn(t, w, defs.AirBomber, 1, base)
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -200, 0))
	var row []*Unit
	for i := range 10 {
		row = append(row, spawn(t, w, defs.EnergyPlant, 2, at(w, base, 40, float64(i)*30)))
	}
	see(w)
	hit := func() (n int) {
		for _, b := range row {
			if b.Health < b.Def.MaxHealth || gone(w, b)() {
				n++
			}
		}
		return n
	}
	for range 5 * TickRate {
		w.Players[0].Energy.Stored = 0
		w.Step(nil)
	}
	from := u.Pos
	for range 5 * TickRate {
		w.Players[0].Energy.Stored = 0
		w.Step(nil)
	}
	if d := u.Pos.Sub(from).Len(); d > 1 {
		t.Errorf("without energy it flew %.0f", d)
	}
	for !gone(w, row[0])() && !gone(w, row[1])() && !gone(w, row[2])() && w.Tick() < 120*TickRate {
		w.Players[0].Energy.Stored = 1e5
		w.Step(nil)
	}
	if n := hit(); n > 3 {
		t.Errorf("it damaged %d buildings to destroy one", n)
	}
	if u.Pos.Sub(from).Len() > 150 {
		t.Errorf("it ended up %.0f away", u.Pos.Sub(from).Len())
	}
}
