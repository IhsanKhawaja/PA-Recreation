package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// An advanced extractor goes on top of the owner's basic one, which works
// until the new one is done and is then gone, without a wreck. Attackers of
// the old one don't trip over it.
func TestUpgradeExtractor(t *testing.T) {
	w := New(DefaultConfig())
	td := w.Bodies[0].Terrain
	near := func(from mathx.Vec3) mathx.Vec3 {
		best, d := mathx.Vec3{}, math.Inf(1)
		for _, s := range td.MetalSpots {
			if x := td.Cells[s].AngleTo(from.Norm()); x < d {
				best, d = td.Cells[s], x
			}
		}
		return best
	}
	spot := near(w.Unit(w.Players[0].Commander).Pos)
	mex, adv := defs.Get(defs.MetalExtractor), defs.Get(defs.AdvExtractor)
	old := w.SpawnUnit(mex, 1, 1, spot)
	site := old.Pos
	if w.CanPlace(2, adv, 1, site) {
		t.Error("the enemy may build on my extractor")
	}
	if w.CanPlace(1, mex, 1, site) || !w.CanPlace(1, adv, 1, site) {
		t.Error("want the advanced one allowed on top, and nothing else")
	}
	old.Built = 0.5
	if w.CanPlace(1, adv, 1, site) {
		t.Error("allowed on top of an unfinished extractor")
	}
	old.Built = 1
	fab := w.SpawnUnit(defs.Get(defs.AdvBotFabricator), 1, 1, spot.Add(spot.AnyPerp().Norm().Scale(0.05)))
	raider := w.SpawnUnit(defs.Get(defs.BotRaider), 2, 1, spot.Add(spot.AnyPerp().Norm().Scale(-0.08)))
	d := *raider.Def
	d.Weapon.Damage, d.MaxHealth = 1e-6, 1e9 // harmless, and there to stay
	raider.Def, raider.Health = &d, 1e9
	see(w)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdAttack, Units: []protocol.EntityID{raider.ID}, Target: old.ID}})
	attacks := func() bool {
		for _, o := range raider.Orders {
			if o.Target == old.ID {
				return true
			}
		}
		return false
	}
	if !attacks() {
		t.Fatal("setup: no attack order")
	}
	p := &w.Players[0]
	p.Metal.Stored, p.Energy.Stored = 1500, 45000
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab.ID}, Body: 1, Pos: site, Def: defs.AdvExtractor}})
	base := p.Metal.Income
	for range 90 * TickRate {
		p.Metal.Stored, p.Energy.Stored = 1500, 45000
		if w.Unit(old.ID) == nil {
			break
		}
		if n := len(w.Units); n > 0 && p.Metal.Income < base-1e-9 {
			t.Fatal("the old extractor stopped before the new one was done")
		}
		w.Step(nil)
	}
	w.Step(nil)
	w.Step(nil)
	if attacks() || raider.combat.target == old.ID {
		t.Errorf("the attacker still goes for the old extractor: %+v", raider.Orders)
	}
	var got []protocol.DefID
	for _, u := range w.Units {
		if u.Owner == 1 && u.Def.NeedsMetalSpot && u.Built >= 1 {
			got = append(got, u.Def.ID)
		}
	}
	if len(got) != 1 || got[0] != defs.AdvExtractor {
		t.Fatalf("extractors afterwards: %v", got)
	}
	if want := base + adv.Production.Metal - mex.Production.Metal; math.Abs(p.Metal.Income-want) > 1e-9 {
		t.Errorf("metal income %v, want %v", p.Metal.Income, want)
	}
	if w.Wreck(old.ID) != nil || p.Lost != 0 {
		t.Errorf("wreck %v and %d losses from an upgrade", w.Wreck(old.ID), p.Lost)
	}
}

// The road to the second tier: each basic fabricator builds its own class's
// advanced factory, that one the advanced fabricator, and that the rest.
func TestAdvancedTree(t *testing.T) {
	builds := func(a, b protocol.DefID) bool {
		for _, id := range defs.Get(a).Builds {
			if id == b {
				return true
			}
		}
		return false
	}
	for _, c := range []struct{ fab, factory, advFab protocol.DefID }{
		{defs.BotFabricator, defs.AdvBotFactory, defs.AdvBotFabricator},
		{defs.VehicleFabricator, defs.AdvVehicleFactory, defs.AdvVehicleFabricator},
		{defs.AirFabricator, defs.AdvAirFactory, defs.AdvAirFabricator},
		{defs.NavalFabricator, defs.AdvNavalFactory, defs.AdvNavalFabricator},
	} {
		if !builds(c.fab, c.factory) || !builds(c.factory, c.advFab) || !builds(c.factory, c.fab) || !builds(c.advFab, c.factory) || !builds(c.advFab, defs.AdvExtractor) || !builds(c.advFab, defs.MetalExtractor) {
			t.Errorf("%s: broken chain", c.factory)
		}
		if builds(defs.Commander, c.factory) || builds(c.fab, defs.AdvExtractor) {
			t.Errorf("%s: open too early", c.factory)
		}
	}
}
