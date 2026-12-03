package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// buildScenario scripts player 1: the commander builds 2 metal extractors, an
// energy plant and a bot factory (shift-queued at tick 0), and once the
// factory is finished it queues 5 raider bots. It prints the economy every
// 10 s of game time. Everything is derived from the world, so the output
// (and the final hash) is deterministic for a given seed.
type buildScenario struct {
	out     io.Writer
	queued  bool
	printed uint64
}

func (s *buildScenario) commands(w *sim.World) []protocol.Command {
	p := w.Players[0]
	c := w.Unit(p.Commander)
	if c == nil {
		return nil
	}
	if w.Tick() == 0 {
		fmt.Fprintln(s.out, "scenario build: commander p1 builds 2 extractors, energy plant, bot factory; factory queues 5 raiders")
		var cmds []protocol.Command
		for _, b := range s.plan(w, c) {
			cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
				Body: c.Body, Pos: b.pos, Def: b.def, Append: true})
		}
		return cmds
	}
	if !s.queued {
		for _, u := range w.Units {
			if u.Owner == p.ID && u.Def.ID == defs.BotFactory && u.Built >= 1 {
				s.queued = true
				fmt.Fprintf(s.out, "  t=%5.1fs  bot factory finished, queueing 5 raiders\n", float64(w.Tick())*sim.TickDT)
				return []protocol.Command{{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{u.ID},
					Def: defs.BotRaider, Count: 5, Append: true}}
			}
		}
	}
	return nil
}

type site struct {
	def protocol.DefID
	pos mathx.Vec3
}

// plan picks sites near the commander: the 2 closest valid metal spots, then
// the closest valid cells for the plant and the factory that don't overlap
// each other or the commander's footprint.
func (s *buildScenario) plan(w *sim.World, c *sim.Unit) []site {
	b := w.Body(c.Body)
	pl := b.Terrain
	home := c.Pos.Norm()
	cells := make([]int32, len(pl.Cells))
	for i := range cells {
		cells[i] = int32(i)
	}
	dist := func(i int32) float64 { return pl.Cells[i].AngleTo(home) * b.Radius }
	slices.SortStableFunc(cells, func(a, b int32) int {
		da, db := dist(a), dist(b)
		switch {
		case da < db:
			return -1
		case da > db:
			return 1
		}
		return 0
	})
	var plan []site
	free := func(d *defs.Def, pos mathx.Vec3) bool {
		if pos.AngleTo(home)*b.Radius < d.Radius+c.Def.Radius+2 {
			return false
		}
		for _, q := range plan {
			if pos.AngleTo(q.pos)*b.Radius < d.Radius+defs.Get(q.def).Radius+2 {
				return false
			}
		}
		return w.CanPlace(c.Owner, d, c.Body, pos)
	}
	pick := func(id protocol.DefID, n int, only []int32) {
		d := defs.Get(id)
		for _, i := range cells {
			if n == 0 {
				return
			}
			if only != nil {
				if _, ok := slices.BinarySearch(only, i); !ok {
					continue
				}
			}
			if free(d, pl.Cells[i]) {
				plan = append(plan, site{id, pl.Cells[i]})
				n--
			}
		}
	}
	pick(defs.MetalExtractor, 2, pl.MetalSpots)
	pick(defs.EnergyPlant, 1, nil)
	pick(defs.BotFactory, 1, nil)
	for _, q := range plan {
		fmt.Fprintf(s.out, "  plan      %-16s %5.1f from commander\n", q.def, q.pos.AngleTo(home)*b.Radius)
	}
	return plan
}

// report prints player 1's economy every 10 s of game time.
func (s *buildScenario) report(w *sim.World) {
	if w.Tick()%(10*sim.TickRate) != 0 || w.Tick() == s.printed {
		return
	}
	s.printed = w.Tick()
	if w.Tick() == 10*sim.TickRate {
		fmt.Fprintln(s.out, "     time   metal stored/cap  +inc  -dem   energy stored/cap  +inc  -dem   structures  units")
	}
	p := w.Players[0]
	structures, units := 0, 0
	for _, u := range w.Units {
		if u.Owner != p.ID {
			continue
		}
		if u.Def.Kind == protocol.DefStructure {
			if u.Built >= 1 {
				structures++
			}
		} else {
			units++
		}
	}
	fmt.Fprintf(s.out, "  %6.0fs   %6.0f/%-6.0f %5.1f %5.1f   %6.0f/%-6.0f %5.1f %5.1f   %10d  %5d\n",
		float64(w.Tick())*sim.TickDT,
		p.Metal.Stored, p.Metal.Capacity, p.Metal.Income, p.Metal.Demand,
		p.Energy.Stored, p.Energy.Capacity, p.Energy.Income, p.Energy.Demand,
		structures, units)
}
