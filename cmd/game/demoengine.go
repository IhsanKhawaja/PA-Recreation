package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// -demo-engine puts finished Planet Engines on a moon or an asteroid and sends it off. Use it with
// -planet "Stone Rain" -ai=false -fog=false, and -focus is set to that body by itself.
var (
	demoEngine    = flag.String("demo-engine", "", `with -planet "Stone Rain" -ai=false -fog=false: Planet Engines on the 'moon' or an 'asteroid'`)
	demoEngineAt  = flag.Float64("demo-engine-at", -1, "with -demo-engine: seconds since the body was sent off when the window opens; less than 0: it is in its orbit")
	demoEngineCam = flag.String("demo-engine-cam", "land", "with -demo-engine: the camera: 'close' by the engine, 'land' further off, 'top' over it, 'body' with all of the body in the picture, 'far' ten times as far, 'play' is the player's own")
)

func stageEngine(w *sim.World, game client.Sim, focus *int) {
	var b *sim.Body
	for _, c := range w.Bodies {
		if c.Engines > 0 && (c.Comes > 0) == (*demoEngine == "asteroid") {
			b = c
			break
		}
	}
	if b == nil {
		fmt.Fprintln(os.Stderr, "demo-engine: no such body that engines move")
		os.Exit(2)
	}
	for snap := w.Snapshot(); snap.Tick <= b.Comes; snap = w.Snapshot() {
		game.Step(nil)
	}
	*focus = int(b.ID)
	to := w.Bodies[0]
	for _, c := range w.Bodies {
		if c.Orbit != nil && c.Orbit.Parent == 0 && c.Comes == 0 && c != b && c.ID != 1 {
			to = c
		}
	}
	// A flat, dry place in the light for the first one, and the others next to it.
	sun := b.Pos.Neg().Norm()
	side := sun.Cross(mathx.V3(0, 1, 0)).Norm()
	best, up := -9.0, mathx.V3(0, 1, 0)
	want := sun.Scale(0.62).Add(side.Scale(0.78)).Norm()
	if *filmName != "" { // behind it, when it comes down
		want = sun.Scale(0.45).Add(side.Scale(0.1)).Add(mathx.V3(0, 0.88, 0)).Norm()
	}
	for i, c := range b.Terrain.Cells {
		if b.Terrain.Cliff[i] || b.Terrain.Heights[i] <= b.Terrain.SeaLevel {
			continue
		}
		rough := 0.0
		for _, n := range b.Terrain.Neighbors[i] {
			rough = math.Max(rough, math.Abs(b.Terrain.Heights[n]-b.Terrain.Heights[i]))
		}
		if v := c.Dot(want) - 0.02*rough; v > best {
			best, up = v, c
		}
	}
	r := up.AnyPerp().Norm()
	f := r.Cross(up)
	dir := func(x, z float64) mathx.Vec3 { return up.Scale(b.Radius).Add(r.Scale(x)).Add(f.Scale(z)).Norm() }
	put := func(def protocol.DefID, x, z float64) *sim.Unit {
		u := w.SpawnUnit(defs.Get(def), 1, b.ID, dir(x, z))
		if u == nil {
			fmt.Fprintf(os.Stderr, "demo-engine: %s does not fit at %.0f,%.0f\n", def, x, z)
		}
		return u
	}
	var ids []protocol.EntityID
	var first *sim.Unit
	for i := range b.Engines { // one, and the others in a ring around it
		x, z := 0.0, 0.0
		if i > 0 {
			z, x = math.Sincos(float64(i-1) * math.Pi / 3)
		}
		if u := put(defs.PlanetEngine, 66*x, 66*z); u != nil {
			ids = append(ids, u.ID)
			if first == nil {
				first = u
			}
		}
	}
	if first == nil {
		os.Exit(2)
	}
	for i := range 5 { // for its size
		put([]protocol.DefID{defs.VehicleTank, defs.BotAssault, defs.VehicleFabricator}[i%3], -64+float64(i)*11, -104-float64(i%2)*9)
	}
	put(defs.EnergyPlant, 8, -112)
	put(defs.AdvTurret, -108, 20)
	if *demoEngineAt >= 0 {
		at := b.Pos.Sub(to.Pos).Norm()
		game.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdRam, Units: ids, Body: to.ID, Pos: at.Scale(to.Radius)}})
		for range int(*demoEngineAt * sim.TickRate) {
			game.Step(nil)
		}
	}
	if *demoEngineCam == "play" {
		stageView = &up
		return
	}
	foot := first.Pos
	up = foot.Norm()
	r = f.ProjectOnPlane(up).Norm().Neg()
	right := r.Cross(up)
	client.StageBody = b.ID
	client.StagePath = func(t float64) (eye, to mathx.Vec3, fovy float64) {
		a := 0.35 + 0.05*t
		out := r.Scale(math.Cos(a)).Add(right.Scale(math.Sin(a)))
		place := func(d, h float64) mathx.Vec3 { return foot.Add(out.Scale(d)).Add(up.Scale(h)) }
		switch *demoEngineCam {
		case "close":
			return place(92, 52), foot.Add(up.Scale(25)), 42
		case "top":
			return place(75, 190), foot.Add(up.Scale(40)), 42
		case "body":
			return place(3.6*b.Radius, 1.2*b.Radius), up.Scale(b.Radius * 0.7), 42
		case "far":
			return place(36*b.Radius, 12*b.Radius), up.Scale(b.Radius * 0.7), 42
		}
		return place(330, 130), foot.Add(up.Scale(135)), 52
	}
}
