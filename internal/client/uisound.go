package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The sounds of the interface: a quiet one when the mouse moves onto a button,
// a tile, a tab or a slider, and a click when it is pressed. Whatever draws
// such a thing calls touch; the last one drawn lies on top.

// touchState is the control under the cursor in one frame.
type touchState struct {
	on bool
	r  screenRect // tells it from the others
}

// touched is this frame's; after drawing it stays for the next frame's input.
var touched touchState

func touch(r screenRect) { touched = touchState{true, r} }

// same reports whether both are one control, which may have slid a little.
func (t touchState) same(o touchState) bool {
	return t.on == o.on && math.Abs(t.r.Min.X-o.r.Min.X) < 6 && math.Abs(t.r.Min.Y-o.r.Min.Y) < 6
}

// touchSound follows the cursor from control to control.
type touchSound struct {
	last  touchState
	still float64 // seconds since the mouse moved
	quiet float64 // seconds until a new control may be heard
}

// next is what there is to hear after dt more seconds: the mouse has to bring the
// cursor onto the control. A menu that opens under it says nothing.
func (s *touchSound) next(now touchState, moved, pressed bool, dt float64) (id sfxID, ok bool) {
	s.still += dt
	s.quiet = max(0, s.quiet-dt)
	if moved {
		s.still = 0
	}
	fresh := now.on && !now.same(s.last)
	s.last = now
	switch {
	case pressed && now.on:
		s.quiet = 0.15
		return sfxClick, true
	case fresh && s.still < 0.05 && s.quiet == 0:
		return sfxHover, true
	}
	return 0, false
}

// touchSounds plays what this frame's cursor touched. It runs after everything
// is drawn, before raylib takes the next input.
func (a *App) touchSounds() {
	d := rl.GetMouseDelta()
	if id, ok := a.audio.touch.next(touched, d.X != 0 || d.Y != 0, rl.IsMouseButtonPressed(rl.MouseButtonLeft), float64(rl.GetFrameTime())); ok {
		a.play(id, 1)
	}
}
