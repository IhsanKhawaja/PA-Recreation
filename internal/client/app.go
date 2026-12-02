// Package client renders the game and turns input into protocol.Commands.
// It is the only package that imports raylib, and it never imports the sim:
// it sees the world only through protocol.Snapshot and protocol.TerrainData.
package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sim is what the client needs from a simulation (a local World now, a network proxy later).
type Sim interface {
	Step(cmds []protocol.Command)
	Snapshot() protocol.Snapshot
}

// Config holds client settings.
type Config struct {
	Width, Height int32
	Title         string
	TickRate      int // sim ticks per second

	// ScreenshotPath, if set, renders ScreenshotFrames frames, saves a PNG
	// there, and exits. Used for headless-ish visual self-checks.
	ScreenshotPath   string
	ScreenshotFrames int
	CamYaw, CamPitch float64 // initial camera angles when non-zero
}

// App owns the window, camera and render state.
type App struct {
	cfg      Config
	sim      Sim
	terrain  []protocol.TerrainData
	planets  []*planetMesh
	cam      OrbitCamera
	prev     protocol.Snapshot
	curr     protocol.Snapshot
	acc      float64 // seconds of sim time not yet stepped
	pending  []protocol.Command
	cellInfo string
}

// maxStepsPerFrame bounds catch-up after a stall so the loop can't spiral.
const maxStepsPerFrame = 5

// New creates an App. terrain is the static terrain of every body, sent once.
func New(cfg Config, sim Sim, terrain []protocol.TerrainData) *App {
	a := &App{cfg: cfg, sim: sim, terrain: terrain}
	a.curr = sim.Snapshot()
	a.prev = a.curr
	radius := 500.0
	if len(a.curr.Bodies) > 0 {
		radius = a.curr.Bodies[0].Radius
	}
	a.cam = NewOrbitCamera(radius)
	if cfg.CamYaw != 0 || cfg.CamPitch != 0 {
		a.cam.Yaw, a.cam.Pitch = cfg.CamYaw, cfg.CamPitch
	}
	if len(terrain) > 0 {
		t := terrain[0]
		water := 0
		for _, w := range t.Water {
			if w {
				water++
			}
		}
		a.cellInfo = fmt.Sprintf("cells %d  water %.0f%%  metal %d",
			len(t.Cells), 100*float64(water)/float64(len(t.Cells)), len(t.MetalSpots))
	}
	return a
}

// Run opens the window and runs the frame loop until it is closed.
// It must be called from the main OS thread.
func (a *App) Run() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.InitWindow(a.cfg.Width, a.cfg.Height, a.cfg.Title)
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)
	rl.SetClipPlanes(1, 20000)

	for _, td := range a.terrain {
		a.planets = append(a.planets, newPlanetMesh(td))
	}
	defer func() {
		for _, pm := range a.planets {
			pm.unload()
		}
	}()

	dt := 1.0 / float64(a.cfg.TickRate)
	for frameNo := 1; !rl.WindowShouldClose(); frameNo++ {
		frame := float64(rl.GetFrameTime())
		a.acc += frame
		steps := 0
		for a.acc >= dt && steps < maxStepsPerFrame {
			a.sim.Step(a.pending)
			a.pending = a.pending[:0]
			a.prev, a.curr = a.curr, a.sim.Snapshot()
			a.acc -= dt
			steps++
		}
		if steps == maxStepsPerFrame {
			a.acc = math.Min(a.acc, dt) // drop the backlog after a long stall
		}
		alpha := a.acc / dt

		focus := a.bodyPos(1, alpha)
		a.cam.Target = vec(focus)
		a.cam.Update(frame, a.bodyRadius(1))
		a.draw(alpha)

		if a.cfg.ScreenshotPath != "" && frameNo >= max(a.cfg.ScreenshotFrames, 2) {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, a.cfg.ScreenshotPath)
			rl.UnloadImage(img)
			return
		}
	}
}

// bodyPos interpolates body id's position between the last two snapshots.
func (a *App) bodyPos(id protocol.BodyID, alpha float64) mathx.Vec3 {
	cur, ok := findBody(a.curr, id)
	if !ok {
		return mathx.Vec3{}
	}
	prev, ok := findBody(a.prev, id)
	if !ok {
		return cur.Pos
	}
	return prev.Pos.Lerp(cur.Pos, alpha)
}

func (a *App) bodyRadius(id protocol.BodyID) float64 {
	if b, ok := findBody(a.curr, id); ok {
		return b.Radius
	}
	return 500
}

func findBody(s protocol.Snapshot, id protocol.BodyID) (protocol.BodyState, bool) {
	for _, b := range s.Bodies {
		if b.ID == id {
			return b, true
		}
	}
	return protocol.BodyState{}, false
}

func (a *App) draw(alpha float64) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(6, 8, 16, 255))

	rl.BeginMode3D(a.cam.Camera3D())
	for _, pm := range a.planets {
		pm.draw(vec(a.bodyPos(pm.body, alpha)))
	}
	rl.EndMode3D()

	rl.DrawFPS(12, 12)
	rl.DrawText(fmt.Sprintf("tick %d", a.curr.Tick), 12, 36, 18, rl.RayWhite)
	rl.DrawText(a.cellInfo, 12, 58, 18, rl.RayWhite)
	help := "middle-drag / WASD / arrows: orbit    scroll: zoom    esc: quit"
	rl.DrawText(help, 12, int32(rl.GetScreenHeight())-28, 16, rl.Gray)
	rl.EndDrawing()
}
