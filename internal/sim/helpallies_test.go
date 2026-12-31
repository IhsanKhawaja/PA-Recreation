package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A builder heals an ally's plant, helps with its site and its factory and follows
// its units. Its own player pays, and what is made is the ally's. An enemy gets none.
func TestHelpAllies(t *testing.T) {
	for _, friends := range []bool{true, false} {
		w, base := flatWorld()
		if friends {
			w.Players[0].Team, w.Players[1].Team = 1, 1
		}
		fab := spawn(t, w, defs.BotFabricator, 1, base)
		for i := range w.Players {
			p := &w.Players[i]
			p.Metal.Stored, p.Energy.Stored = 0, 0
		}
		spawn(t, w, defs.EnergyPlant, 1, at(w, base, -60, 0))
		spawn(t, w, defs.MetalStorage, 1, at(w, base, -60, 40))
		tank := spawn(t, w, defs.VehicleTank, 2, at(w, base, 40, 40))
		peace := *tank.Def
		peace.Weapon = defs.Weapon{}
		tank.Def = &peace
		me, ally := &w.Players[0], &w.Players[1]
		pay := func() { me.Metal.Stored, me.Energy.Stored = me.Metal.Capacity, me.Energy.Capacity }
		plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 40, 0))
		site := spawn(t, w, defs.MetalStorage, 2, at(w, base, 0, 45))
		site.Built, site.Health = 0.5, site.Def.MaxHealth/2
		factory := spawn(t, w, defs.BotFactory, 2, at(w, base, 0, -60))
		see(w)
		plant.Health = plant.Def.MaxHealth / 2
		order := func(c protocol.Command) {
			c.Player, c.Units = 1, []protocol.EntityID{fab.ID}
			w.Step([]protocol.Command{c})
		}
		run := func(done func() bool) bool {
			return stepUntil(w, 60*TickRate, func() bool { pay(); return done() })
		}

		order(protocol.Command{Kind: protocol.CmdRepair, Target: plant.ID})
		if got := run(func() bool { return plant.Health >= plant.Def.MaxHealth }); got != friends {
			t.Errorf("allies %v: healed %v", friends, got)
		}
		order(protocol.Command{Kind: protocol.CmdAssist, Target: site.ID})
		if got := run(func() bool { return site.Built >= 1 }); got != friends {
			t.Errorf("allies %v: built %v", friends, got)
		}
		w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{factory.ID}, Def: defs.BotRaider, Count: 1}})
		order(protocol.Command{Kind: protocol.CmdAssist, Target: factory.ID})
		n := len(w.Units)
		got := run(func() bool { ally.Metal.Stored = 0; return len(w.Units) > n })
		if got != friends {
			t.Errorf("allies %v: made one %v", friends, got)
		}
		if friends && w.Units[n].Owner != 2 {
			t.Error("what an ally's factory makes is the ally's")
		}
		order(protocol.Command{Kind: protocol.CmdFollow, Target: tank.ID})
		if follows := len(fab.Orders) > 0 && fab.Orders[len(fab.Orders)-1].Kind == OrderFollow; follows != friends {
			t.Errorf("allies %v: follows %v", friends, follows)
		}
	}
}

// Land units walk through an enemy's teleporter on an order to, and through an
// ally's on the way to another planet as well.
func TestTeleportersServeEverybody(t *testing.T) {
	for _, friends := range []bool{true, false} {
		w, base, moon, a, _ := gateWorld(t)
		if friends {
			w.Players[0].Team, w.Players[1].Team = 1, 1
		}
		tank := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0))
		tank.Def = tough(tank.Def)
		tank.Health = tank.Def.MaxHealth
		see(w)
		w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: MoonID, Pos: moon.Scale(w.Body(MoonID).Radius)}})
		if goes := len(tank.Orders) > 0; goes != friends {
			t.Errorf("allies %v: on its way by itself %v", friends, goes)
		}
		w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdTeleport, Units: []protocol.EntityID{tank.ID}, Target: a.ID}})
		if !stepUntil(w, 60*TickRate, func() bool { return tank.Body == MoonID }) {
			t.Errorf("allies %v: it doesn't get through: %+v", friends, tank.Orders)
		}
		link := w.SnapshotFor(2)
		for _, u := range link.Units {
			if u.ID == a.ID && (u.Link != 0) != friends {
				t.Errorf("allies %v: where it leads is known: %v", friends, u.Link != 0)
			}
		}
	}
}
