// Command game opens the Orbitfall window and runs the sim + client loop.
package main

import (
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func init() {
	// Raylib/OpenGL must stay on the main thread (macOS crashes otherwise).
	runtime.LockOSThread()
}

func main() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.InitWindow(1280, 800, "Orbitfall")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		rl.DrawText("Orbitfall", 20, 20, 20, rl.RayWhite)
		rl.DrawFPS(20, 50)
		rl.EndDrawing()
	}
}
