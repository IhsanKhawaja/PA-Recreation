// Command game runs Orbitfall: a local sim glued to the raylib client.
package main

import (
	"flag"
	"runtime"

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

	app := client.New(client.Config{
		Width: 1280, Height: 800, Title: "Orbitfall", TickRate: sim.TickRate,
		ScreenshotPath: *shot, ScreenshotFrames: 30, CamYaw: *yaw, CamPitch: *pitch,
	}, world, terrain, world.DefCatalog())
	app.Run()
}
