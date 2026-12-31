package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// camHand stands in for the player's hand on the camera in a recording
// (Config.DemoCamera): the wheel, the middle button and the arrow keys. The pointer
// is tourHand.
var camHand struct {
	on                    bool
	wheel                 float32
	middle, pressed       bool
	moved                 rl.Vector2
	left, right, up, down bool
}

func wheelMove() rl.Vector2 {
	if camHand.on {
		return rl.Vector2{Y: camHand.wheel}
	}
	return rl.GetMouseWheelMoveV()
}

func middleDown() bool {
	return camHand.middle || !camHand.on && rl.IsMouseButtonDown(rl.MouseButtonMiddle)
}

func middlePressed() bool {
	return camHand.pressed || !camHand.on && rl.IsMouseButtonPressed(rl.MouseButtonMiddle)
}

func mouseMoved() rl.Vector2 {
	if camHand.on {
		return camHand.moved
	}
	return rl.GetMouseDelta()
}

// demoCamera (Config.DemoCamera) moves the camera about by itself, about 1400 frames: in
// on the commander with the wheel, a look around with the arrow keys, two pulls at the
// planet, once around it from far out, and home by way of an alert.
func (a *App) demoCamera(frameNo int) {
	if !a.cfg.DemoCamera {
		return
	}
	h, t := &camHand, &tourHand
	com, ok := findCommander(a.curr, localPlayer)
	if !ok {
		return
	}
	home := com.Pos.Norm()
	sw, sh := float32(rl.GetScreenWidth())/1280, float32(rl.GetScreenHeight())/800
	if frameNo == 1 {
		h.on, t.on = true, true
		a.lookAt(home)
		a.cam.Upright()
		a.lookAt(home.Add(mvec(a.cam.Up).Scale(0.5)).Sub(mvec(a.cam.Right()).Scale(0.55)).Norm())
		a.cam.Upright()
		a.cam.Dist = 2.9 * a.cam.Radius
		t.at = rl.NewVector2(640*sw, 400*sh)
	}
	h.wheel, h.pressed = 0, false
	h.left, h.right, h.up, h.down = false, false, false, false
	was := t.at
	at := func(from, frames int) (float64, bool) { // how far into a part of it
		return float64(frameNo-from) / float64(frames), frameNo >= from && frameNo < from+frames
	}
	notches := func(from, n, each int, way float32) {
		if k := frameNo - from; k >= 0 && k < n*each && k%each == 0 {
			h.wheel = way
		}
	}
	glideTo := func(from, frames int, x, y float64) {
		if k, on := at(from, frames); on {
			if frameNo == from {
				t.from = t.at
			}
			t.at = rl.Vector2Lerp(t.from, rl.NewVector2(float32(x)*sw, float32(y)*sh), float32(ease(k+1/float64(frames))))
		}
	}
	pull := func(from, frames int, x, y float64) {
		k, on := at(from, frames)
		if on {
			h.middle, h.pressed = true, k == 0
			if h.pressed {
				t.from = t.at
			}
			t.at = rl.Vector2Lerp(t.from, rl.NewVector2(float32(x)*sw, float32(y)*sh), float32(mathx.Clamp(k, 0, 1)))
		} else if frameNo == from+frames {
			h.middle = false
		}
	}
	c := a.camera3D()
	p := rl.GetWorldToScreen(vec(com.Pos.Add(mvec(a.cam.Target))), c)
	if frameNo < 60 {
		glideTo(12, 40, float64(p.X/sw), float64(p.Y/sh))
	}
	notches(80, 11, 13, 1)
	notches(280, 8, 12, -1)
	glideTo(390, 30, 640, 400)
	if _, on := at(430, 50); on {
		h.right = true
	}
	if _, on := at(500, 50); on {
		h.up = true
	}
	glideTo(570, 25, 950, 520)
	pull(610, 24, 430, 330)
	glideTo(720, 25, 420, 300)
	pull(760, 24, 860, 520)
	notches(880, 9, 7, -1)
	if _, on := at(980, 110); on {
		h.right = true
	}
	notches(1130, 9, 7, 1)
	if frameNo == 1250 {
		a.clickAlert(alert{Kind: alertDamage, Body: com.Body, Pos: com.Pos, Unit: com.ID})
	}
	rl.SetMousePosition(int(t.at.X), int(t.at.Y))
	h.moved = rl.Vector2Subtract(t.at, was)
	t.down = h.middle
}
