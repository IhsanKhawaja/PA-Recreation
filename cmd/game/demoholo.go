package main

import (
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoHoloPlants is how many energy plants demoHolograms queues.
const demoHoloPlants = 5

// demoHoloMaxTicks bounds how long demoHolograms waits for the first site.
const demoHoloMaxTicks = 60 * sim.TickRate

// demoHolograms scripts a build-queue screenshot (V3) before the window
// opens, commands only: player 1's commander queues 5 energy plants (one
// CmdBuild, then four with Append) on valid sites near it, spaced so none
// overlaps another, and the game runs until the first is about 30% built.
// The client selects the commander (demoSetup), so the capture shows the
// active construction, 4 holograms and the line through them. It returns
// the direction of the row's middle plant, for the camera.
func demoHolograms(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	sites := demoHoloSites(world, c, demoHoloPlants)
	if len(sites) < demoHoloPlants {
		fmt.Fprintf(os.Stderr, "demo-holograms: only %d energy plant sites\n", len(sites))
		return mathx.Vec3{}, false
	}
	var cmds []protocol.Command
	for i, pos := range sites {
		cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
			Body: c.Body, Pos: pos, Def: defs.EnergyPlant, Append: i > 0})
	}
	game.Step(cmds)
	for range demoHoloMaxTicks {
		for _, u := range game.Snapshot().Units {
			if u.Owner == p.ID && u.Def == defs.EnergyPlant && u.Built >= 0.3 {
				return sites[len(sites)/2].Norm(), true
			}
		}
		game.Step(nil)
	}
	fmt.Fprintln(os.Stderr, "demo-holograms: first plant not started")
	return mathx.Vec3{}, false
}

// demoHoloSites returns n valid energy plant sites in a straight row (a
// great circle) starting beside commander c, spaced two footprints apart:
// the first of 16 headings whose whole row can be placed. nil if none can.
func demoHoloSites(w *sim.World, c *sim.Unit, n int) []mathx.Vec3 {
	b := w.Body(c.Body)
	if b == nil || b.Terrain == nil {
		return nil
	}
	d := defs.Get(defs.EnergyPlant)
	home := c.Pos.Norm()
	e1 := home.AnyPerp().Norm()
	e2 := home.Cross(e1)
	gap := 2*d.Radius + 4
	start := d.Radius + c.Def.Radius + 6
	for k := range 16 {
		a := 2 * math.Pi * float64(k) / 16
		heading := e1.Scale(math.Cos(a)).Add(e2.Scale(math.Sin(a)))
		var out []mathx.Vec3
		for i := range n {
			ang := (start + float64(i)*gap) / b.Radius
			pos := home.Scale(math.Cos(ang)).Add(heading.Scale(math.Sin(ang)))
			if !w.CanPlace(c.Owner, d, c.Body, pos) {
				break
			}
			out = append(out, pos)
		}
		if len(out) == n {
			return out
		}
	}
	return nil
}
