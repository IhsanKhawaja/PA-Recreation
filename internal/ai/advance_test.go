package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// With a basic economy a fabricator orders its class's advanced factory, the
// others help build it, and an advanced fabricator turns extractors into
// advanced ones.
func TestAIAdvances(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	td, _ := w.Terrain(1)
	p := New(1, td)
	cmd := w.Unit(w.Players[0].Commander)
	side := cmd.Pos.Norm().AnyPerp().Norm()
	p.Think(w.Snapshot()) // finds its base
	put := func(def protocol.DefID) {
		for _, c := range p.near {
			if w.CanPlace(1, defs.Get(def), 1, td.Cells[c]) && !p.coversSpot(td.Cells[c], defs.Get(def).Radius+spacing) {
				if w.SpawnUnit(defs.Get(def), 1, 1, td.Cells[c]) != nil {
					return
				}
			}
		}
		t.Fatalf("no room for %s", def)
	}
	n := 0
	for _, s := range td.MetalSpots {
		if n < advExtractors && w.CanPlace(1, defs.Get(defs.MetalExtractor), 1, td.Cells[s]) {
			w.SpawnUnit(defs.Get(defs.MetalExtractor), 1, 1, td.Cells[s])
			n++
		}
	}
	for _, d := range []protocol.DefID{defs.BotFactory, defs.VehicleFactory, defs.VehicleFactory, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant, defs.EnergyPlant} {
		put(d)
	}
	a := w.SpawnUnit(defs.Get(defs.BotFabricator), 1, 1, cmd.Pos.Add(side.Scale(30)))
	b := w.SpawnUnit(defs.Get(defs.VehicleFabricator), 1, 1, cmd.Pos.Add(side.Scale(-30)))
	w.Step(nil)
	income := 150.0
	orders := func() map[protocol.EntityID]protocol.Command {
		s := w.Snapshot()
		s.Players[0].Metal.Stored, s.Players[0].Metal.Income = 1400, income
		s.Players[0].Energy.Income = 60000
		out := map[protocol.EntityID]protocol.Command{}
		for _, c := range p.Think(s) {
			for _, id := range c.Units {
				out[id] = c
			}
		}
		return out
	}
	got := orders()
	first := got[a.ID]
	if first.Kind != protocol.CmdBuild || first.Def != defs.AdvBotFactory {
		t.Fatalf("the bot fabricator got %+v, want an advanced bot factory", first)
	}
	if got[b.ID].Def == defs.AdvVehicleFactory {
		t.Error("two advanced factories at once")
	}
	site := w.SpawnUnit(defs.Get(defs.AdvBotFactory), 1, 1, first.Pos)
	site.Built = 0.2
	if c := orders()[b.ID]; c.Kind != protocol.CmdAssist || c.Target != site.ID {
		t.Errorf("the other fabricator got %+v, want to help", c)
	}
	site.Built = 1
	adv := w.SpawnUnit(defs.Get(defs.AdvBotFabricator), 1, 1, cmd.Pos.Add(side.Scale(50)))
	if f := advFactoryOf(adv.Def.ID); f != defs.AdvBotFactory {
		t.Errorf("the advanced fabricator's factory is %s", f)
	}
	if c := orders()[adv.ID]; c.Def != defs.AdvExtractor {
		t.Errorf("the advanced fabricator got %+v, want an advanced extractor", c)
	}
	for _, u := range w.Units {
		if u.Owner == 1 && u.Def.ID == defs.MetalExtractor {
			u.Def = defs.Get(defs.AdvExtractor)
		}
	}
	income = 400
	gun := orders()[adv.ID]
	if gun.Def == defs.EnergyStorage {
		w.SpawnUnit(defs.Get(defs.EnergyStorage), 1, 1, gun.Pos)
		gun = orders()[adv.ID]
	}
	if gun.Def != defs.AdvArtillery { // it reaches the enemy's start from one of the extractors
		t.Fatalf("a rich advanced fabricator got %+v, want a Siege Cannon first", gun)
	}
	w.SpawnUnit(defs.Get(defs.AdvArtillery), 1, 1, gun.Pos)
	c := orders()[adv.ID]
	if c.Def != defs.BotTitanFrame {
		t.Fatalf("a rich advanced fabricator got %+v, want a titan", c)
	}
	frame := w.SpawnUnit(defs.Get(defs.BotTitanFrame), 1, 1, c.Pos)
	frame.Built = 0.1
	if c := orders()[a.ID]; c.Kind != protocol.CmdAssist || c.Target != frame.ID {
		t.Errorf("another fabricator got %+v, want to help with the titan", c)
	}
	income = 20
	for id, c := range orders() {
		if c.Kind == protocol.CmdAssist && c.Target == frame.ID {
			t.Errorf("%d helps with a titan although there is no metal", id)
		}
	}
}
