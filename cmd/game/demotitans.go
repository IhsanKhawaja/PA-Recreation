package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Scenes of the orders that came from Titans on Dec 31 (sim/stops.go, sim/patrol.go).
var titansScenes = []scene{
	// A factory with four orders for its units, and the ones it has made on their way.
	{"factory-orders", func(s *stage) {
		f := s.put(defs.BotFactory, s.me, -110, -40, 0, -40)
		s.put(defs.EnergyPlant, s.me, -150, -10, 0, 0)
		s.put(defs.EnergyPlant, s.me, -150, -50, 0, 0)
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 1e6, 1e8
		s.give(protocol.CmdSetRally, 0, false, -40, -40, 0, f)
		s.give(protocol.CmdSetRally, 1, true, 20, 40, 0, f)
		s.give(protocol.CmdPatrol, 0, true, 90, 40, 14, f)
		s.give(protocol.CmdPatrol, 0, true, 120, -30, 14, f)
		s.give(protocol.CmdPatrol, 0, true, 60, -50, 14, f)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f}, Def: defs.BotRaider, Count: 40}})
		s.look(-60, 190, -190, 0, -4)
		s.play(70)
		client.DemoGesture.Sel = []protocol.EntityID{f}
	}},
	// Tanks on a route round a base.
	{"patrol-route", func(s *stage) {
		s.put(defs.BotFactory, s.me, 0, 0, 0, -90)
		for i := range 4 {
			s.put(defs.EnergyPlant, s.me, -40+float64(i)*26, 45, 0, 0)
		}
		var ids []protocol.EntityID
		for i := range 5 {
			ids = append(ids, s.put(defs.VehicleTank, s.me, -90+float64(i)*12, -80, 0, -80))
		}
		for i, at := range [][2]float64{{-80, -70}, {80, -70}, {95, 80}, {-90, 80}} {
			s.give(protocol.CmdPatrol, 0, i > 0, at[0], at[1], 14, ids...)
		}
		s.look(-60, 190, -190, 0, 0)
		s.play(9)
		client.DemoGesture.Sel = ids
	}},
}

// give is an order at (x, z), behind the others with more.
func (s *stage) give(kind protocol.CommandKind, count int, more bool, x, z, radius float64, ids ...protocol.EntityID) {
	s.game.Step([]protocol.Command{{Player: s.me, Kind: kind, Count: count, Units: ids, Body: 1, Radius: radius, Append: more,
		Pos: s.dir(x, z).Scale(s.w.Bodies[0].Radius)}})
}
