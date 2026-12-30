package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func techWorld(t Tech) *World {
	cfg := DefaultConfig()
	cfg.Tech = []Tech{t}
	return New(cfg)
}

// What is locked is refused, and isn't in the menu; the other player has it.
func TestTechLocked(t *testing.T) {
	w := techWorld(Tech{Locked: []protocol.DefID{defs.VehicleFactory, defs.BotHeavy}})
	order := func(p protocol.PlayerID, def protocol.DefID) int {
		c := w.Unit(w.Player(p).Commander)
		for _, cell := range w.Bodies[0].Terrain.Cells {
			if d := cell.Dot(c.Pos.Norm()); d > math.Cos(60/w.Bodies[0].Radius) && w.CanPlace(p, defs.Get(def), 1, cell) {
				w.Step([]protocol.Command{{Player: p, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: cell, Def: def}})
				break
			}
		}
		return len(c.Orders)
	}
	if n := order(1, defs.VehicleFactory); n != 0 {
		t.Errorf("player 1 has %d orders for what is locked", n)
	}
	if n := order(2, defs.VehicleFactory); n == 0 {
		t.Error("player 2 can't build it either")
	}
	if n := order(1, defs.BotFactory); n == 0 {
		t.Error("player 1 can't build what isn't locked")
	}
	f := w.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, w.Unit(w.Player(1).Commander).Pos)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotHeavy}, {Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotRaider}})
	if !slices.Equal(f.Queue, []protocol.DefID{defs.BotRaider}) {
		t.Errorf("queue %v", f.Queue)
	}
	for id, want := range map[protocol.PlayerID]bool{1: false, 2: true} {
		for _, d := range w.CatalogFor(id) {
			if d.ID == defs.Commander && slices.Contains(d.Builds, defs.VehicleFactory) != want {
				t.Errorf("player %d's menu: %v", id, d.Builds)
			}
		}
	}
}

// A boost is on what a player's factory makes, not on the enemy's, and the usual
// table stays as it was.
func TestTechBoost(t *testing.T) {
	usual := *defs.Get(defs.BotRaider)
	w := techWorld(Tech{Boosts: []Boost{
		{Defs: []protocol.DefID{defs.BotRaider}, Health: 1.5, Damage: 2, Range: 1.2, Speed: 1.1, Cost: 0.5},
		{Defs: []protocol.DefID{defs.MetalExtractor}, Output: 1.3}, {Defs: []protocol.DefID{defs.BotRaider}, Health: 2}}})
	near := w.Unit(w.Player(1).Commander).Pos
	f := w.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, near)
	for w.Tick() < 400 {
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotRaider}}[:min(1, max(0, 1-int(w.Tick())))])
	}
	i := slices.IndexFunc(w.Units, func(u *Unit) bool { return u.Def.ID == defs.BotRaider })
	if i < 0 {
		t.Fatal("no raider was made")
	}
	d := w.Units[i].Def
	if d.MaxHealth != usual.MaxHealth*3 || w.Units[i].Health != d.MaxHealth || d.Weapon.Damage != usual.Weapon.Damage*2 || d.Weapon.Range != float64(usual.Weapon.Range*1.2) || d.Cost.Metal != usual.Cost.Metal/2 {
		t.Errorf("got %+v", *d)
	}
	if e := w.SpawnUnit(defs.Get(defs.BotRaider), 2, 1, near); e.Def != defs.Get(defs.BotRaider) || e.Def.MaxHealth != usual.MaxHealth {
		t.Error("the enemy's changed too")
	}
	x := w.SpawnUnit(defs.Get(defs.MetalExtractor), 1, 1, near)
	if x.Def.Production.Metal != float64(defs.Get(defs.MetalExtractor).Production.Metal*1.3) {
		t.Errorf("extractor makes %v", x.Def.Production.Metal)
	}
}

// Without anything in it a Tech changes nothing.
func TestTechNone(t *testing.T) {
	a, b := New(DefaultConfig()), techWorld(Tech{})
	for range 50 {
		a.Step(nil)
		b.Step(nil)
	}
	if a.Hash() != b.Hash() || b.Player(1).tech != nil {
		t.Error("an empty Tech changed the match")
	}
}
