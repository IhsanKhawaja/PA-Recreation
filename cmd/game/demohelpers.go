package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// helpers has four Wrenches help a factory with its last tank, with two energy
// plants and a laser tower ordered after that.
func helpers(s *stage) {
	f := s.put(defs.VehicleFactory, s.me, -45, 10, -45, -100)
	var ids []protocol.EntityID
	for i := range 4 {
		ids = append(ids, s.put(defs.VehicleFabricator, s.me, -12, float64(i)*12-20, -45, 10))
	}
	for i := range 3 {
		s.put([]protocol.DefID{defs.MetalStorage, defs.EnergyStorage, defs.EnergyStorage}[i], s.me, float64(i)*30-30, 150, 0, 0)
	}
	p := s.w.Player(s.me)
	p.Metal.Stored, p.Energy.Stored = 1e6, 1e8
	at := func(x, z float64) protocol.Command {
		return protocol.Command{Player: s.me, Kind: protocol.CmdBuild, Units: ids, Body: 1, Pos: s.dir(x, z).Scale(s.w.Bodies[0].Radius), Append: true}
	}
	plant, second, tower := at(35, -18), at(35, 14), at(68, -4)
	plant.Def, second.Def, tower.Def = defs.EnergyPlant, defs.EnergyPlant, defs.DefenseTurret
	s.game.Step([]protocol.Command{
		{Player: s.me, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{f}, Body: 1, Pos: s.dir(-70, -90).Scale(s.w.Bodies[0].Radius)},
		{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f}, Def: defs.VehicleTank, Count: 1},
		{Player: s.me, Kind: protocol.CmdAssist, Units: ids, Target: f},
		plant, second, tower,
	})
	s.look(-5, 62, -105, 5, 0)
}
