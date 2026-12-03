// Command game runs Orbitfall: a local sim glued to the raylib client.
package main

import (
	"flag"
	"runtime"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

func init() {
	// Raylib/OpenGL must stay on the main thread (macOS crashes otherwise).
	runtime.LockOSThread()
}

func main() {
	seed := flag.Uint64("seed", 1, "world seed")
	shot := flag.String("screenshot", "", "render a few frames, save a PNG to this path, and exit")
	yaw := flag.Float64("yaw", 0, "initial camera yaw in radians (0 = default)")
	pitch := flag.Float64("pitch", 0, "initial camera pitch in radians (0 = default)")
	dist := flag.Float64("dist", 0, "initial camera distance in planet radii (0 = default)")
	frames := flag.Int("frames", 30, "with -screenshot: frames to render before saving")
	demoPlace := flag.String("demo-place", "", "with -screenshot: select own units and place this structure def")
	demoTarget := flag.String("demo-target", "", "with -screenshot: put the cursor on a 'metal' spot, 'water' or 'land'")
	fake := flag.Int("fakeunits", 0, "client-only stress test: draw this many fake units of every chassis")
	useAI := flag.Bool("ai", true, "player 2 is controlled by the computer opponent")
	flag.Parse()

	cfg := sim.DefaultConfig()
	cfg.Seed = *seed
	world := sim.New(cfg)

	var terrain []protocol.TerrainData
	for _, b := range world.Bodies {
		if td, ok := world.Terrain(b.ID); ok {
			terrain = append(terrain, td)
		}
	}

	// The client talks to the world through the AI driver, which adds the
	// computer player's commands to each step (same interface as the world).
	var game client.Sim = world
	if *useAI && len(terrain) > 0 && len(world.Players) >= 2 {
		game = ai.NewDriver(world, ai.New(world.Players[1].ID, terrain[0]))
	}

	app := client.New(client.Config{
		Width: 1280, Height: 800, Title: "Orbitfall", TickRate: sim.TickRate,
		ScreenshotPath: *shot, ScreenshotFrames: *frames, CamYaw: *yaw, CamPitch: *pitch, CamDist: *dist, FakeUnits: *fake,
		DemoPlace: protocol.DefID(*demoPlace), DemoTarget: *demoTarget,
	}, game, terrain, world.DefCatalog())
	app.Run()
}
