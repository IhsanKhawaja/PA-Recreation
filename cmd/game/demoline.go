package main

import (
	"flag"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Formation lines (G15) in the staged scenes and the speed test.

var hordeLine = flag.Bool("horde-line", false, "with -horde -horde-select: hold a formation line for the whole army mid-drag, and give it such an order every 5 seconds instead of one attack-move")

// stageLine puts a loose crowd of tanks and Scrappers on the field and a
// curved line in front of it. It returns the orders the line gives.
func stageLine(s *stage) []protocol.Command {
	for i := range 36 {
		def := defs.VehicleTank
		if i%3 == 2 {
			def = defs.BotRaider
		}
		s.put(def, s.me, -88+float64(i/9)*15+3*math.Sin(float64(i)*2.1), float64(i%9)*15-60+3*math.Cos(float64(i)*1.7), 60, 0)
	}
	s.look(-165, 120, 0, 5, 0)
	s.play(0.5)
	var line []mathx.Vec3
	for i := range 60 {
		z := -100 + float64(i)*200/59
		line = append(line, s.dir(40-z*z/180, z).Scale(s.w.Bodies[0].Radius))
	}
	client.DemoLine = line
	td, _ := s.w.Terrain(1)
	return client.LineOrders(s.w.DefCatalog(), td)(s.me, s.w.Snapshot().Units, line, false)
}

// hordeLines orders the player's army into a line across the battlefield, and
// has the client hold one mid-drag.
type hordeLines struct {
	client.Sim
	ticks int
	lines [2][]mathx.Vec3
	give  func(protocol.PlayerID, []protocol.UnitState, []mathx.Vec3, bool) []protocol.Command
}

func newHordeLines(g client.Sim) *hordeLines {
	td, _ := staged.Terrain(1)
	h := &hordeLines{Sim: g, give: client.LineOrders(hordeCatalog(staged.DefCatalog()), td)}
	r := staged.Bodies[0].Radius
	side := staged.Center.Cross(staged.Along)
	for k := range h.lines {
		for i := range 120 {
			x := (float64(i)/119 - 0.5) * 1.1
			off := 0.04 + 0.05*math.Sin(3*x+float64(k)*math.Pi)
			h.lines[k] = append(h.lines[k], staged.Center.Add(side.Scale(x)).Add(staged.Along.Scale(off)).Norm().Scale(r))
		}
	}
	client.DemoLine = h.lines[0]
	return h
}

func (h *hordeLines) Step(cmds []protocol.Command) {
	if h.ticks%(5*sim.TickRate) == 1 {
		cmds = append(cmds[:len(cmds):len(cmds)], h.give(staged.Players[0].ID, staged.Snapshot().Units, h.lines[h.ticks/(5*sim.TickRate)%2], true)...)
	}
	h.ticks++
	h.Sim.Step(cmds)
}
