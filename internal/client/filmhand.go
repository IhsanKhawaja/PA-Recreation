package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// FilmHand is the player's hand in a filmed shot: it moves the pointer the
// way people do and presses the buttons, and the game answers as to a mouse.
// The script runs beside the film, one yield a frame.
type FilmHand struct {
	a     *App
	f     *filmState
	at    screenPt
	prev  screenPt
	yield func()
	rng   uint64

	left, right       bool
	leftWas, rightWas bool
	shift             bool
	keys              []int32
	ring              float64 // seconds since the last click, for the small pulse at the tip
	rightRing         bool
	hidden            bool
	t                 float64
}

// filmHand is the hand the input functions below listen to instead of the mouse.
var filmHand *FilmHand

func mouseAt() rl.Vector2 {
	if h := filmHand; h != nil {
		return rl.NewVector2(float32(h.at.X), float32(h.at.Y))
	}
	return rl.GetMousePosition()
}

func mouseMoved() rl.Vector2 {
	if h := filmHand; h != nil {
		return rl.NewVector2(float32(h.at.X-h.prev.X), float32(h.at.Y-h.prev.Y))
	}
	return rl.GetMouseDelta()
}

func mouseDown(b rl.MouseButton) bool {
	if h := filmHand; h != nil {
		return b == rl.MouseButtonLeft && h.left || b == rl.MouseButtonRight && h.right
	}
	return rl.IsMouseButtonDown(b)
}

func mousePressed(b rl.MouseButton) bool {
	if h := filmHand; h != nil {
		return b == rl.MouseButtonLeft && h.left && !h.leftWas || b == rl.MouseButtonRight && h.right && !h.rightWas
	}
	return rl.IsMouseButtonPressed(b)
}

func mouseReleased(b rl.MouseButton) bool {
	if h := filmHand; h != nil {
		return b == rl.MouseButtonLeft && !h.left && h.leftWas || b == rl.MouseButtonRight && !h.right && h.rightWas
	}
	return rl.IsMouseButtonReleased(b)
}

// begin is the start of a frame, before the script says what happens in it.
func (h *FilmHand) begin() {
	h.leftWas, h.rightWas, h.prev = h.left, h.right, h.at
	h.keys = h.keys[:0]
	h.t += 1 / float64(h.f.FPS)
	h.ring += 1 / float64(h.f.FPS)
}

func (h *FilmHand) rnd() float64 {
	h.rng = h.rng*6364136223846793005 + 1442695040888963407
	return float64(h.rng>>33) / (1 << 31)
}

func (h *FilmHand) span(a, b float64) float64 { return a + (b-a)*h.rnd() }

// tremble is what no hand can hold back, in pixels at 1080 lines.
func (h *FilmHand) tremble() screenPt {
	t := h.t
	return screenPt{0.35*math.Sin(t*11.3) + 0.22*math.Sin(t*23.9+1), 0.35*math.Sin(t*9.7+2) + 0.22*math.Sin(t*27.1)}
}

// Wait keeps the hand where it is, all but still.
func (h *FilmHand) Wait(secs float64) {
	at := h.at
	for t := 0.0; t < secs; t += 1 / float64(h.f.FPS) {
		q := h.tremble()
		h.at = screenPt{at.X + 0.5*q.X, at.Y + 0.5*q.Y}
		h.yield()
	}
	h.at = at
}

// Target is a place on the screen, asked for every frame as the picture may move.
type Target func() (x, y float64, ok bool)

// Point is a fixed place, as shares of the picture.
func (h *FilmHand) Point(x, y float64) Target {
	return func() (float64, float64, bool) { return x * float64(h.a.cfg.Width), y * float64(h.a.cfg.Height), true }
}

// Spot is a point on the ground, planet-local.
func (h *FilmHand) Spot(p mathx.Vec3) Target {
	return func() (float64, float64, bool) {
		o := h.a.bodyPos(1, h.a.acc*float64(h.a.cfg.TickRate))
		g, _ := h.a.ground(1, p.Norm())
		s := rl.GetWorldToScreen(vec(o.Add(p.Norm().Scale(g))), h.a.camera3D())
		return float64(s.X), float64(s.Y), true
	}
}

// Thing is a unit, as drawn.
func (h *FilmHand) Thing(id protocol.EntityID) Target {
	return func() (float64, float64, bool) {
		v, ok := h.a.unitView(id)
		if !ok {
			return 0, 0, false
		}
		s := rl.GetWorldToScreen(vec(v.center), h.a.camera3D())
		return float64(s.X), float64(s.Y), true
	}
}

// Tile is a build or factory tile.
func (h *FilmHand) Tile(def protocol.DefID) Target {
	dx, dy := h.span(0.35, 0.65), h.span(0.35, 0.65)
	return func() (float64, float64, bool) {
		in := &h.a.input
		in2 := func(r screenRect) (float64, float64, bool) {
			return r.Min.X + dx*(r.Max.X-r.Min.X), r.Min.Y + dy*(r.Max.Y-r.Min.Y), true
		}
		if in.menuOpen && in.tab >= 0 && in.tab < len(in.roles.tabs) {
			for i, d := range tabMenu(in.roles.tabs, in.tab) {
				if d.ID == def && i < len(in.buildRows) {
					return in2(in.buildRows[i])
				}
			}
		}
		for i, d := range in.roles.factoryMenu {
			if d.ID == def && i < len(in.factoryRows) {
				return in2(in.factoryRows[i])
			}
		}
		return 0, 0, false
	}
}

// Move takes the pointer to a target: off quickly, slowing down, mostly a
// little past it or short of it and then the correction. secs 0 picks the
// time the distance asks for.
func (h *FilmHand) Move(to Target, secs float64) {
	x, y, ok := to()
	for tries := 0; !ok && tries < 3*h.f.FPS; tries++ {
		h.yield()
		x, y, ok = to()
	}
	if !ok {
		return
	}
	from := h.at
	k := float64(h.a.cfg.Height) / 1080
	dist := math.Hypot(x-from.X, y-from.Y)
	if secs == 0 {
		secs = 0.16 + 0.105*math.Log2(1+dist/(24*k))
	}
	if dist < 1 {
		return
	}
	nx, ny := -(y-from.Y)/dist, (x-from.X)/dist
	bow := h.span(-0.075, 0.075) * dist
	over := 0.0
	if dist > 120*k {
		over = h.span(-0.035, 0.05)
	}
	missSide := h.span(-0.018, 0.018) * dist
	first := secs * 0.74
	for t := 1 / float64(h.f.FPS); t < secs; t += 1 / float64(h.f.FPS) {
		x, y, _ = to()
		var s, side float64
		if t < first {
			u := t / first
			u = math.Pow(u, 0.86) // faster off than it stops
			s = u * u * u * (10 + u*(-15+6*u)) * (1 + over)
			side = bow*math.Sin(math.Pi*math.Pow(u, 1.15)) + missSide*u*u
		} else {
			u := (t - first) / (secs - first)
			e := u * u * u * (10 + u*(-15+6*u))
			s = 1 + over*(1-e)
			side = missSide * (1 - e)
		}
		q := h.tremble()
		h.at = screenPt{from.X + (x-from.X)*s + nx*side + q.X*k, from.Y + (y-from.Y)*s + ny*side + q.Y*k}
		h.yield()
	}
	x, y, _ = to()
	h.at = screenPt{x, y}
	h.yield()
}

// Stay holds the pointer on a target that moves with the picture.
func (h *FilmHand) Stay(to Target, secs float64) {
	for t := 0.0; t < secs; t += 1 / float64(h.f.FPS) {
		if x, y, ok := to(); ok {
			q := h.tremble()
			h.at = screenPt{x + 0.4*q.X, y + 0.4*q.Y}
		}
		h.yield()
	}
}

// Click presses and lets go again.
func (h *FilmHand) Click() { h.press(&h.left, false) }

// RightClick is the same with the other button.
func (h *FilmHand) RightClick() { h.press(&h.right, true) }

func (h *FilmHand) press(b *bool, right bool) {
	*b, h.ring, h.rightRing = true, 0, right
	h.f.events = append(h.f.events, filmEvent{h.f.t, 0.6, 0, sfxClick})
	h.Wait(h.span(0.065, 0.1))
	*b = false
	h.yield()
	h.Wait(h.span(0.05, 0.09))
}

// Drag holds the left button from here to there.
func (h *FilmHand) Drag(to Target, secs float64) {
	h.left, h.ring, h.rightRing = true, 0, false
	h.Wait(0.09)
	h.Move(to, secs)
	h.Wait(0.13)
	h.left = false
	h.yield()
}

// Shift holds or lets go of the shift key.
func (h *FilmHand) Shift(on bool) { h.shift = on }

// Key taps a key.
func (h *FilmHand) Key(k int32) {
	h.keys = append(h.keys, k)
	h.yield()
}

// Hide takes the pointer off the picture.
func (h *FilmHand) Hide() { h.hidden = true }

// Rest leaves the hand where it is until the shot is over.
func (h *FilmHand) Rest() {
	at := h.at
	for {
		q := h.tremble()
		h.at = screenPt{at.X + 0.5*q.X, at.Y + 0.5*q.Y}
		h.yield()
	}
}

// draw draws the pointer: an arrow with a dark edge.
func (h *FilmHand) draw(k float64) {
	if h.hidden {
		return
	}
	x, y := float32(h.at.X), float32(h.at.Y)
	if h.ring < 0.32 {
		u := h.ring / 0.32
		c := rl.NewColor(255, 255, 255, byteOf(210*(1-u)))
		if h.rightRing {
			c = rl.NewColor(130, 255, 160, byteOf(230*(1-u)))
		}
		r := float32((7 + 17*u) * k)
		rl.DrawRing(rl.NewVector2(x, y), r, r+float32(2.2*k), 0, 360, 40, c)
	}
	s := float32(1.45 * k)
	if h.left || h.right {
		s *= 0.93
	}
	at := func(px, py float32) rl.Vector2 { return rl.NewVector2(x+px*s, y+py*s) }
	tri := func(a, b, c rl.Vector2, col rl.Color) { rl.DrawTriangle(a, b, c, col); rl.DrawTriangle(a, c, b, col) }
	shape := func(g float32, col rl.Color) {
		// the head, then the tail
		tri(at(-g, -2.2*g), at(-g, 17+2.2*g), at(12.4+2.2*g, 12.4+g), col)
		tri(at(4.4-g, 12-g), at(7.4-g, 19.2+g), at(10.2+g, 18+g), col)
		tri(at(4.4-g, 12-g), at(10.2+g, 18+g), at(7.4+g, 11-g), col)
	}
	shape(1.5, rl.NewColor(12, 14, 20, 255))
	shape(0, rl.NewColor(250, 250, 252, 255))
}
