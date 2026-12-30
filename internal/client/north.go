package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Finding one's way on a ball. The camera is free and goes over the poles, so after
// a while the view is turned some way or other. A key, or a click on the compass at
// the small map, turns it once until north is up, as N does in Planetary
// Annihilation: Titans. It is a turn and no more: nothing holds the view there or
// anywhere else, and nothing turns it unless it is asked to.

// poleNear is how near to a pole, in radians, no way is north any more: a degree.
const poleNear = math.Pi / 180

// toNorth is how far the view has to turn about its middle for north to be up,
// -pi to pi. ok is false over a pole, where every way is up.
func (c *OrbitCamera) toNorth() (ang float64, ok bool) {
	d, up := mvec(c.Dir).Norm(), mvec(c.Up)
	n := mathx.V3(0, 1, 0).ProjectOnPlane(d)
	if n.Len() < math.Sin(poleNear) {
		return 0, false
	}
	return math.Atan2(up.Cross(n).Dot(d), up.Dot(n)), true
}

// northTurn is a turn under way.
type northTurn struct {
	on     bool
	t, dur float64 // seconds
	left   float64 // how far it still has to go, as of the last frame
}

// northSlack is how far off, in radians, the view may be from where a turn left it, for
// what moves it meanwhile. A jump to somewhere else ends the turn.
const northSlack = 0.35

// begin starts one for c, and reports whether there is anything to turn.
func (n *northTurn) begin(c *OrbitCamera) bool {
	ang, ok := c.toNorth()
	if !ok || math.Abs(ang) < 0.002 {
		*n = northTurn{}
		return false
	}
	*n = northTurn{on: true, dur: 0.2 + 0.25*math.Abs(ang)/math.Pi, left: ang}
	return true
}

// frame turns c on, dt seconds later.
func (n *northTurn) frame(c *OrbitCamera, dt float64) {
	if !n.on {
		return
	}
	ang, ok := c.toNorth()
	if !ok || math.Abs(math.Remainder(ang-n.left, 2*math.Pi)) > northSlack {
		n.on = false
		return
	}
	was := ease(n.t / n.dur)
	n.t = math.Min(n.t+dt, n.dur)
	step := ang
	if now := ease(n.t / n.dur); now < 1 {
		step *= (now - was) / (1 - was)
	}
	c.Rotate(c.Dir, step)
	n.left, n.on = ang-step, n.t < n.dur
}

// viewCam is the camera that is in charge: over a planet, or of the solar system.
func (a *App) viewCam() *OrbitCamera {
	if a.sys.on {
		return &a.sys.cam
	}
	return &a.cam
}

// turnNorth is the key and the compass.
func (a *App) turnNorth() {
	a.play(sfxClick, 1)
	if _, ok := a.viewCam().toNorth(); !ok {
		pole := "north"
		if a.viewCam().Dir.Y < 0 {
			pole = "south"
		}
		m := &a.marks
		m.note, m.bad, m.end = "You are over the "+pole+" pole", false, rl.GetTime()+markNoteLife
		return
	}
	a.north.begin(a.viewCam())
}

// turned reports whether the view is turned so far from north that it is worth a hint.
func (a *App) turned() bool {
	ang, ok := a.viewCam().toNorth()
	return ok && math.Abs(ang) > math.Pi/6
}

// northKey is how the key is called in a sentence: a lone ` is easily overlooked.
func northKey(keys ActionMap) string {
	k := keys.Key(ActNorth)
	if k == rl.KeyGrave {
		return "` (left of 1)"
	}
	return keyName(k)
}

// ---------------------------------------------------------------- the compass

// compassR is the compass' radius, in design pixels.
const compassR = 17.0

// compassAt is its place: the top left corner of the map m.
func compassAt(m screenRect) screenRect {
	return boxAt(m.Min.X+px(7), m.Min.Y+px(7), px(2*compassR), px(2*compassR))
}

// drawCompass draws the needle: its red end points north. It stays quiet while that
// is up.
func (a *App) drawCompass() {
	r := a.mini.compass
	c := rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
	size := float32(r.Max.X-r.Min.X) / 2
	hot := r.contains(mousePt())
	ang, ok := a.viewCam().toNorth()
	show := float32(1)
	if ok && math.Abs(ang) < 0.05 && !hot {
		show = 0.55
	}
	rim := armorDim
	if hot {
		rim = rl.White
		touch(r)
		a.cornerTip(tipContent{Title: "North up", Desc: "Turns the view so that north is up again. The red end points north. Key: " + northKey(a.keys)}, r)
	}
	rl.DrawCircleV(c, size, rl.NewColor(8, 12, 19, uint8(215*show)))
	softRing(c, size-0.5, max(float32(1.6*hudK), 1.1), rl.Fade(rim, show*0.9))
	if !ok { // over a pole
		softRing(c, size*0.42, max(float32(2*hudK), 1.2), rl.Fade(compassRed, show))
		return
	}
	s, k := math.Sincos(ang)
	at := func(along, across float32) rl.Vector2 {
		fx, fy := float32(-s), float32(-k)
		return rl.NewVector2(c.X+fx*along*size-fy*across*size, c.Y+fy*along*size+fx*across*size)
	}
	half := func(tip float32, col rl.Color) {
		l, m := at(0, 0.27), at(0, -0.27)
		rl.DrawTriangle(at(tip, 0), l, m, col) // one winding is culled
		rl.DrawTriangle(at(tip, 0), m, l, col)
	}
	half(-0.72, rl.Fade(armorText, show*0.8))
	half(0.78, rl.Fade(compassRed, show))
}

var compassRed = rl.NewColor(255, 92, 74, 255)
