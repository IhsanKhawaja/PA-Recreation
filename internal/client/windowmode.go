package client

import (
	"runtime"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How the game sits on the screen (Settings > Graphics > Window mode).
//
// raylib never changes the monitor's own resolution: both its full screen modes
// are a window without a frame that covers the monitor, so on a Mac and on Linux
// there is one such choice, borderless. On Windows there are two, because a
// graphics driver that sees a window exactly as large as the monitor may give it
// the whole screen, which makes switching to other windows slow. Fullscreen lets
// it. The borderless window is one line taller than the monitor, so that it
// stays a window like any other.
const (
	windowed   = "windowed"
	borderless = "borderless"
	fullscreen = "fullscreen"
)

var (
	windowModes     = windowModesOn(runtime.GOOS)
	windowModeNames = []string{"Windowed", "Borderless windowed", "Fullscreen"} // as windowModes; the last only on Windows
)

func windowModesOn(system string) []string {
	if system == "windows" {
		return []string{windowed, borderless, fullscreen}
	}
	return []string{windowed, borderless}
}

func windowModeNote() string {
	if len(windowModes) == 3 {
		return "Borderless: other windows open at once"
	}
	return "Borderless covers the whole screen"
}

// windowModeOf is the mode a settings file means. full is what files said before
// there were modes, and a file may come from a computer with another system.
func windowModeOf(mode string, full bool) string {
	switch {
	case slices.Contains(windowModes, mode):
		return mode
	case mode == fullscreen || mode == "" && full:
		return windowModes[len(windowModes)-1]
	}
	return windowed
}

// framePlace is where the window with a frame stood, to put it back there.
var framePlace rl.Vector2

// setWindowMode changes the window from one mode to another. The size of the
// window with a frame is the caller's.
func setWindowMode(from, to string) {
	if from == to {
		return
	}
	if from == windowed && rl.IsWindowMaximized() {
		rl.RestoreWindow() // a maximized window doesn't take another size
	}
	taller := runtime.GOOS == "windows"
	switch from { // back to a window with a frame first
	case borderless:
		if !taller {
			rl.ToggleBorderlessWindowed()
			break
		}
		rl.ClearWindowState(rl.FlagWindowUndecorated)
		rl.SetWindowState(rl.FlagWindowResizable)
		rl.SetWindowPosition(int(framePlace.X), int(framePlace.Y))
	case fullscreen:
		rl.ToggleBorderlessWindowed()
	}
	switch to {
	case borderless:
		if !taller {
			rl.ToggleBorderlessWindowed()
			break
		}
		framePlace = rl.GetWindowPosition()
		m := rl.GetCurrentMonitor()
		at := rl.GetMonitorPosition(m)
		rl.ClearWindowState(rl.FlagWindowResizable) // or Windows keeps an edge to pull at, and the window no taller than the monitor
		rl.SetWindowState(rl.FlagWindowUndecorated)
		rl.SetWindowPosition(int(at.X), int(at.Y))
		rl.SetWindowSize(rl.GetMonitorWidth(m), rl.GetMonitorHeight(m)+1)
	case fullscreen:
		rl.ToggleBorderlessWindowed()
	}
}
