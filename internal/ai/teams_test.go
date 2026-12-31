package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// An ally is nobody to fight, and nobody to drop a missile on either.
func TestAlliesAreNoTargets(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	td, _ := w.Terrain(1)
	at := func(x, y float64) mathx.Vec3 { return mathx.V3(x, y, 0).Norm().Scale(td.Radius) }
	enemy, ally := at(0, 1), at(-1, 0.1)
	unit := func(id protocol.EntityID, owner protocol.PlayerID, def protocol.DefID, pos mathx.Vec3) protocol.UnitState {
		return protocol.UnitState{ID: id, Owner: owner, Def: def, Body: 1, Pos: pos, Health: 1e4, MaxHealth: 1e4, Built: 1}
	}
	see := func(teams ...uint8) *Player {
		p := New(1, td)
		s := protocol.Snapshot{Tick: 40}
		for i, team := range teams {
			s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: team, Alive: true})
		}
		s.Units = []protocol.UnitState{unit(1, 1, defs.Commander, at(1, 0)), unit(2, 2, defs.Commander, ally), unit(3, 3, defs.Commander, enemy)}
		p.observe(s)
		return p
	}
	if p := see(1, 1, 2); len(p.enemies) != 1 || p.enemies[0].owner != 3 || len(p.friends) != 1 || p.foe(2) || !p.foe(3) || p.foe(0) {
		t.Errorf("with player 2 as ally: enemies %+v, friends %+v", p.enemies, p.friends)
	}
	if p := see(0, 0, 0); len(p.enemies) != 2 || len(p.friends) != 0 {
		t.Errorf("alone: enemies %+v, friends %+v", p.enemies, p.friends)
	}
}

// In a match of five or more, a wave goes to the enemies at an ally's commander close by
// instead of on to the enemy's.
func TestAlliesAreHelped(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.WaterFraction = 0
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	at := func(deg float64) mathx.Vec3 {
		return mathx.V3(mathx.Cos(deg*0.0174533), mathx.Sin(deg*0.0174533), 0).Scale(td.Radius)
	}
	calls := func(raiders, players int) *Player {
		p := New(1, td)
		s := protocol.Snapshot{Tick: 40}
		for i := range players {
			s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: uint8(1 + i/2), Alive: true})
		}
		unit := func(owner protocol.PlayerID, def protocol.DefID, pos mathx.Vec3) {
			s.Units = append(s.Units, protocol.UnitState{ID: protocol.EntityID(len(s.Units) + 1), Owner: owner, Def: def, Body: 1, Pos: pos, Health: 100, MaxHealth: 100, Built: 1, Layer: protocol.LayerLand})
		}
		unit(1, defs.Commander, at(0))
		unit(2, defs.Commander, at(50))
		unit(3, defs.Commander, at(180))
		for i := range raiders {
			unit(3, defs.BotRaider, at(60+float64(i)))
		}
		p.observe(s)
		return p
	}
	p := calls(3, 5)
	if c, ok := p.help(at(0)); !ok || c.id != 4 {
		t.Errorf("raiders at the ally's: %+v, %v", c, ok)
	}
	if _, ok := p.help(at(180)); ok {
		t.Error("a wave at the other end of the planet turns round")
	}
	if _, ok := calls(2, 5).help(at(0)); ok {
		t.Error("two raiders are no reason to come")
	}
	if _, ok := calls(3, 4).help(at(0)); ok {
		t.Error("four players play as they always did")
	}
}
