package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Fog of war (G7): own data must not carry hidden enemy information.

// An own attack order on an enemy that dies (or is removed) in the fog must
// not reveal where it was: combat.go's chase writes the live target's
// position into the order, whatever the vision.
func TestFogDeadHiddenTargetLeaksNothing(t *testing.T) {
	for _, natural := range []bool{true, false} {
		w := New(DefaultConfig())
		allLand(w)
		home := commander(w, 0).Pos.Norm()
		raider := spawn(t, w, defs.BotRaider, 1, nearDir(w, home, 20))
		enemy := spawn(t, w, defs.VehicleTank, 2, nearDir(w, home, 320))
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{raider.ID}, Target: enemy.ID}})
		for range 2 * vision.Interval {
			w.Step(nil)
		}
		if hasUnit(w.SnapshotFor(1), enemy.ID) {
			t.Fatal("setup: the enemy must be hidden")
		}
		chased := false
		for _, o := range raider.Orders {
			chased = chased || o.Target == enemy.ID && o.Pos.Sub(enemy.Pos).Len() < 1
		}
		if !chased {
			t.Fatalf("setup: the chase should have stored the hidden target's position in an order: %+v", raider.Orders)
		}
		spot := enemy.Pos
		if natural {
			enemy.Health = 0 // dies in the fog this tick
			w.Step(nil)
		} else {
			// The target is gone but the order stays: the path that used to leak.
			// updateEngage and the chase keep o.Pos on the live target, so
			// orders like these can hold its last spot, fog or not.
			w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool { return u.ID == enemy.ID })
			raider.Orders = []Order{
				{Kind: OrderEngage, Body: 1, Pos: spot, Target: enemy.ID},
				{Kind: OrderAttack, Body: 1, Pos: spot, Target: enemy.ID},
				{Kind: OrderMove, Body: 1, Pos: spot, Target: enemy.ID}, // a chase leg left last
			}
		}
		for _, o := range snapUnit(t, w.SnapshotFor(1), raider.ID).OrderQueue {
			if o.Pos.Sub(spot).Len() < 50 {
				t.Errorf("natural %v: order %+v reveals where the hidden enemy died (%v)", natural, o, spot)
			}
		}
	}
}

// A visible enemy builder working on something hidden doesn't reveal its ID.
func TestFogEnemyBuildingTargetHidden(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	home := commander(w, 0).Pos.Norm()
	builder := spawn(t, w, defs.BotFabricator, 2, nearDir(w, home, 40)) // in sight
	site := spawn(t, w, defs.EnergyPlant, 2, nearDir(w, home, -330))    // far away, hidden
	w.updateVision()
	builder.building = site.ID
	s := w.SnapshotFor(1)
	if hasUnit(s, site.ID) || !hasUnit(s, builder.ID) {
		t.Fatal("setup: builder must be visible, site hidden")
	}
	if b := snapUnit(t, s, builder.ID).Building; b != 0 {
		t.Errorf("visible enemy builder shows hidden target %d", b)
	}
	if b := snapUnit(t, w.Snapshot(), builder.ID).Building; b != site.ID {
		t.Errorf("unfiltered snapshot: Building = %d, want %d", b, site.ID)
	}

	// Weapon aim (A1): a target out of the viewer's sight reads as 0, for own
	// and visible enemy units alike; a visible target is kept.
	own := spawn(t, w, defs.VehicleTank, 1, nearDir(w, home, 30))
	w.updateVision()
	own.combat.target = site.ID
	builder.combat.target = site.ID
	s = w.SnapshotFor(1)
	if a, b := snapUnit(t, s, own.ID).WeaponTarget, snapUnit(t, s, builder.ID).WeaponTarget; a != 0 || b != 0 {
		t.Errorf("WeaponTarget shows a hidden unit: own %d, enemy %d", a, b)
	}
	builder.combat.target = own.ID
	if got := snapUnit(t, w.SnapshotFor(1), builder.ID).WeaponTarget; got != own.ID {
		t.Errorf("enemy aiming at my unit: WeaponTarget = %d, want %d", got, own.ID)
	}
	if got := snapUnit(t, w.Snapshot(), own.ID).WeaponTarget; got != site.ID {
		t.Errorf("unfiltered snapshot: WeaponTarget = %d, want %d", got, site.ID)
	}
}

// Who sees an enemy factory sees what is on its pad (Making, Made), but not
// what it makes next, nor its queue.
func TestFogEnemyFactoryShowsItsPad(t *testing.T) {
	w, base := combatWorld()
	f := spawn(t, w, defs.BotFactory, 2, base)
	scout := spawn(t, w, defs.Radar, 1, at(w, base, 60, 0))
	p := w.Player(2)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotHeavy, Count: 2}})
	p.Metal.Stored, p.Energy.Stored = 1000, 100000
	for range TickRate {
		w.Step(nil)
	}
	seen := func() *protocol.UnitState {
		s := w.SnapshotFor(1)
		for i := range s.Units {
			if s.Units[i].ID == f.ID {
				return &s.Units[i]
			}
		}
		return nil
	}
	u := seen()
	if u == nil {
		t.Fatal("the radar's crew doesn't see it")
	}
	if u.Making != defs.BotHeavy || u.Made <= 0 || u.Made >= 1 {
		t.Errorf("on the pad: %q, %v", u.Making, u.Made)
	}
	if u.Queue != nil || u.QueueProgress != 0 {
		t.Errorf("its queue leaks: %v, %v", u.Queue, u.QueueProgress)
	}
	scout.Health = 0
	for range 2 * TickRate {
		w.Step(nil)
	}
	if seen() != nil {
		t.Error("it still shows in the fog")
	}
}
