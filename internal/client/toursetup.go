package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// tourSetup (Config.DemoTour with DemoMenu "setup") sets up a match by itself, for
// recordings: the pointer picks ten planets, adds players and teams and moves one from
// team to team. What it clicks is found on the screen as it is, so it also works in the
// lobby ("lobby-new").
func (a *App) tourSetup(frameNo int) {
	u := &a.menu.ui
	c := &u.teams
	mid := func(r wRect) rl.Vector2 { return rl.NewVector2(r.X+r.W/2, r.Y+r.H/2) }
	steps := []struct {
		at   func() rl.Vector2
		hold bool // the button stays down until the next step
	}{
		{at: func() rl.Vector2 { return mid(u.planets.ItemRect(4)) }},
		{at: func() rl.Vector2 { return mid(u.planets.ItemRect(9)) }},
		{at: func() rl.Vector2 { return mid(u.random.R) }},
		{at: func() rl.Vector2 { return mid(u.random.R) }},
		{at: func() rl.Vector2 { return mid(c.ai[1].R) }},
		{at: func() rl.Vector2 { return mid(c.ai[2].R) }},
		{at: func() rl.Vector2 { return mid(c.add.R) }},
		{at: func() rl.Vector2 { return mid(c.ai[3].R) }},
		{at: func() rl.Vector2 { return mid(c.add.R) }},
		{at: func() rl.Vector2 { return mid(c.levels[2].R) }},
		{at: func() rl.Vector2 { return mid(c.levels[2].ItemRect(len(c.levels[2].Options) - 1)) }},
		{at: func() rl.Vector2 { return rl.NewVector2(c.rowR[6].X+14, c.rowR[6].Y+18) }, hold: true},
		{at: func() rl.Vector2 { return rl.NewVector2(c.cards[0].r.X+90, c.cards[0].r.Y+18) }},
		{at: func() rl.Vector2 { return mid(c.drop[4].R) }},
		{at: func() rl.Vector2 { return mid(c.ai[3].R) }},
		{at: func() rl.Vector2 { return mid(c.two.R) }},
		{at: func() rl.Vector2 { return mid(c.alone.R) }},
		{at: func() rl.Vector2 { return mid(u.start.R) }},
	}
	const each, press, first = 42, 30, 24 // frames of a step, and when in it the click comes
	t := &tourHand
	n, in := (frameNo-first)/each, (frameNo-first)%each
	t.on, t.pressed, t.released = true, false, false
	if frameNo < first || n >= len(steps) {
		if t.at == (rl.Vector2{}) {
			t.at = rl.NewVector2(640, 560)
		}
		t.from = t.at
		return
	}
	if in == 0 {
		t.from = t.at
	}
	s := steps[n]
	if n == len(steps)-1 { // points at Start, no more
		in = min(in, press-1)
	}
	k := mathx.Clamp(float64(in)/(press-6), 0, 1)
	t.at = rl.Vector2Lerp(t.from, s.at(), float32(k*k*(3-2*k)))
	switch {
	case in == press && !t.down:
		t.pressed, t.down = true, true
	case in == press+4 && !s.hold:
		t.down, t.released = false, true
	}
}

// tourPointer is the pointer of a recording, in place of the mouse.
type tourPointer struct {
	on                      bool
	at, from                rl.Vector2
	down, pressed, released bool

	drawn int
	scene rl.Texture2D // what is behind the menu, once
}

// keepScene keeps the picture of the planet behind the menu, which hardly moves, and
// drawTourMenu draws the menu over it: without a graphics card that is many times faster.
func (t *tourPointer) keepScene() {
	if !t.on || t.scene.ID != 0 {
		return
	}
	if t.drawn++; t.drawn < 3 { // some of it takes a few frames to be there
		return
	}
	rl.DrawRenderBatchActive()
	img := rl.LoadImageFromScreen()
	t.scene = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
}

func (a *App) drawTourMenu() {
	s := tourHand.scene
	rl.ClearBackground(rl.Black)
	rl.DrawTexturePro(s, rl.NewRectangle(0, 0, float32(s.Width), float32(s.Height)), rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), rl.Vector2{}, 0, rl.White)
	inMenus, hudK = true, a.hudScale()
	touched.on = false
	a.drawMainMenu()
	a.endDrawing()
}

var tourHand tourPointer

// draw shows it: a recording has no pointer of its own.
func (t *tourPointer) draw() {
	if !t.on {
		return
	}
	p, k := t.at, float32(1)
	if t.down {
		k = 0.86
		softRing(p, 15, 2, rl.Fade(lightCol, 0.8))
	}
	tip := func(x, y float32) rl.Vector2 { return rl.NewVector2(p.X+x*k, p.Y+y*k) }
	a, b, c, d := tip(0, 0), tip(0, 21), tip(5.5, 16), tip(15, 15)
	rl.DrawTriangle(a, b, c, rl.White)
	rl.DrawTriangle(a, c, d, rl.White)
	softLine([]rl.Vector2{a, b, c, d, a}, 1.6, rl.NewColor(0, 20, 26, 255), nil)
}
