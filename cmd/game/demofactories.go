package main

import (
	"flag"
	"math"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

var worksPlay = flag.Float64("demo-works-play", 3, "with -demo-stage works or docks: how many seconds they have been at it")

// works has the factories named by -demo-parade at work side by side, each on
// what follows its name after a colon (bot_factory:assault_bot,...).
func works(s *stage) {
	type job struct{ factory, unit *defs.Def }
	var jobs []job
	wide, high := 0.0, 0.0
	for _, pair := range strings.Split(*paradeFlag, ",") {
		f, u, _ := strings.Cut(pair, ":")
		j := job{defs.Get(protocol.DefID(f)), defs.Get(protocol.DefID(u))}
		if j.factory == nil || j.unit == nil {
			continue
		}
		jobs = append(jobs, j)
		wide += 2.9 * j.factory.Radius
		if j.unit.Layer == protocol.LayerOrbital {
			high = 26 // it is made on top of a rocket, and goes up
		}
	}
	x := -wide / 2
	for _, j := range jobs {
		x += 1.45 * j.factory.Radius
		id := s.put(j.factory.ID, s.me, x, 0, x, -100)
		s.game.Step([]protocol.Command{
			{Player: s.me, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{id}, Body: 1, Pos: s.dir(x-30, -150).Scale(s.w.Bodies[0].Radius)},
			{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{id}, Def: j.unit.ID, Count: 30},
		})
		x += 1.45 * j.factory.Radius
	}
	for i := range 3 {
		p := []protocol.DefID{defs.MetalStorage, defs.EnergyStorage, defs.EnergyStorage}[i]
		if s.w.Bodies[0].Terrain.WaterAt(s.up) {
			break
		}
		s.put(p, s.me, float64(i)*30-30, 150, 0, 0)
	}
	p := s.w.Player(s.me)
	p.Metal.Stored, p.Energy.Stored = 1e6, 1e8
	k := *paradeTurn * math.Pi / 180
	d := max(0.95*wide, 48)
	t := max(*paradeTilt, 24) * math.Pi / 180
	d += 1.3 * high
	s.look(-d*math.Sin(k)*math.Cos(t), 3+d*math.Sin(t), -d*math.Cos(k)*math.Cos(t), 0, -8)
	s.raise(high)
	s.play(*worksPlay)
}

// battery is a unit cannon at work, seen from beside it or from where it throws.
func battery(s *stage, far bool) {
	c := s.put(defs.UnitCannon, s.me, 0, 0, 20, -100)
	for i, d := range []protocol.DefID{defs.AdvPlant, defs.EnergyStorage, defs.EnergyStorage, defs.MetalStorage, defs.MetalStorage} {
		s.put(d, s.me, -120-float64(i%2)*40, float64(i)*40-60, 0, 0)
	}
	s.put(defs.Radar, s.me, -60, 40, 0, 0)
	s.put(defs.AirScout, s.me, 200, 0, 230, 0)
	for i := range 6 {
		s.put(defs.EnergyPlant, s.enemy, 240+float64(i%2)*26, float64(i/2)*34-34, 0, 0)
	}
	for i := range 2 {
		s.put(defs.LightTurret, s.enemy, 205, float64(i)*60-30, 0, 0)
	}
	p := s.w.Player(s.me)
	fill := func() { p.Metal.Stored, p.Energy.Stored = 1e6, 1e8 }
	fill()
	s.game.Step([]protocol.Command{
		{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{c}, Def: defs.BotRaider, Count: 6},
		{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{c}, Def: defs.BotHeavy, Count: 6, Append: true},
		{Player: s.me, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{c}, Count: 1},
	})
	s.play(8.5)
	fill()
	s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{c}, Body: 1, Pos: s.dir(190, 0).Scale(s.w.Bodies[0].Radius)}})
	if far {
		s.look(118, 34, -74, 212, 6)
		s.play(5)
		return
	}
	s.look(-58, 34, -78, 7, 2)
	s.raise(13)
	s.play(*worksPlay)
}
