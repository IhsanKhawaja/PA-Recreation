package client

import (
	"math"
	"math/rand/v2"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

const testW, testH = 1280.0, 800.0

// hand has the mouse over a planet with level ground.
type hand struct {
	c      OrbitCamera
	g      planetGrab
	p      screenPt
	ground float64
}

func newHand(radius, dist float64) *hand {
	h := &hand{c: NewOrbitCamera(radius), ground: radius * 1.004}
	h.c.Dist = dist * radius
	return h
}

func (h *hand) pick(eye, dir mathx.Vec3) (mathx.Vec3, bool) {
	at, ok := onBall(eye, dir, h.ground)
	return at.Scale(h.ground), ok
}

func (h *hand) view() lens { return h.c.lensOver(0, testW, testH) }

func (h *hand) lift() float64 { return 0 }

// off is how many pixels the ground being held is from the cursor.
func (h *hand) off() float64 {
	q := onScreen(h.c, h.g.at.Scale(h.g.r))
	return math.Hypot(q.X-h.p.X, q.Y-h.p.Y)
}

// drag pulls the planet by x, y pixels in frames of dt seconds, and waits.
func (h *hand) drag(g *camGlide, x, y float64, frames, wait int, dt float64) {
	px := lensOf(h.c.Camera3D(), testW, testH).px
	g.grab()
	for i := range frames + wait {
		moved := screenPt{}
		if i < frames {
			moved = screenPt{x / float64(frames), y / float64(frames)}
		}
		h.c.push(g.pull(moved, frictionUsed, dt), px)
	}
}

// The ground in the middle of the screen goes 1.3 times as far as the mouse, as in
// Titans, a moment behind it, at every zoom and frame rate, over the poles as well,
// without turning the view, and back to where it was.
func TestMiddleDrag(t *testing.T) {
	for _, radius := range []float64{150, 500, 900} {
		for _, dist := range []float64{1.12, 1.3, 1.85, 3.2, 6.9} {
			for _, at := range [][2]float64{{0.6, 0.35}, {2, 1.55}, {-1, -1.57}, {0.3, 2.6}, {0, 0}} { // the second and third are over the poles
				for _, dt := range []float64{1.0 / 240, 1.0 / 60, 1.0 / 30} {
					h := newHand(radius, dist)
					h.c.SetYawPitch(at[0], at[1])
					var g camGlide
					was, spot := h.c, mvec(h.c.Dir).Scale(radius)
					x, y := 40/dist, -25/dist
					h.drag(&g, x, y, 6, 0, dt)
					if g.drag == (screenPt{}) {
						t.Fatal("not a moment behind")
					}
					h.drag(&g, 0, 0, 0, int(0.5/dt), dt) // a new pull ends the old one
					h.c = was
					h.drag(&g, x, y, 6, int(0.5/dt), dt)
					if g.drag != (screenPt{}) {
						t.Fatal("never gets there")
					}
					q := onScreen(h.c, spot)
					if dx, dy := q.X-testW/2-dragPace*x, q.Y-testH/2-dragPace*y; math.Hypot(dx, dy) > 1.5 {
						t.Fatalf("radius %.0f, zoom %.2f, from %v: %.1f, %.1f pixels off", radius, dist, at, dx, dy)
					}
					h.drag(&g, -x, -y, 6, int(0.5/dt), dt)
					if d := mvec(h.c.Dir).AngleTo(mvec(was.Dir)); d > 0.004 || math.Abs(turned(was, h.c)) > 0.5 {
						t.Fatalf("there and back is %.4f away and %.2f degrees turned", d, turned(was, h.c))
					}
					orthonormal(t, h.c)
				}
			}
		}
	}
}

// In the system view what is under the cursor comes along.
func TestSlideHoldsTheBody(t *testing.T) {
	bodies := []zoomBody{{1, mathx.V3(0, 0, 0), 500}, {2, mathx.V3(2000, 100, 0), 150}}
	c := systemOrbitCam(12000)
	c.Dist = 6000
	p := onScreen(c, bodies[1].Pos)
	depth := slideDepth(lensOf(c.Camera3D(), testW, testH), p, bodies, c.Dist)
	k := lensOf(c.Camera3D(), testW, testH).px * depth
	c.Pan(-120*k, -45*k)
	q := onScreen(c, bodies[1].Pos)
	if math.Abs(q.X-p.X-120) > 0.5 || math.Abs(q.Y-p.Y+45) > 0.5 {
		t.Errorf("moved the cursor by 120, -45 and the moon by %.1f, %.1f", q.X-p.X, q.Y-p.Y)
	}
}

func onScreen(c OrbitCamera, pos mathx.Vec3) screenPt {
	l := lensOf(c.Camera3D(), testW, testH)
	to := pos.Sub(l.eye)
	z := to.Dot(l.front) * l.px
	return screenPt{testW/2 + to.Dot(l.right)/z, testH/2 - to.Dot(l.up)/z}
}

// The bodies of matches with 2 to 4 of them, about as far apart as in a game.
var systems = map[string][]zoomBody{
	"two":   {{1, mathx.V3(0, 0, 0), 500}, {2, mathx.V3(2000, 0, 0), 200}},
	"three": {{1, mathx.V3(0, 0, 0), 500}, {2, mathx.V3(-1400, 100, 1400), 200}, {3, mathx.V3(3000, -300, 2500), 400}},
	"four":  {{1, mathx.V3(0, 0, 0), 800}, {2, mathx.V3(0, 200, 2600), 250}, {3, mathx.V3(4200, 0, 0), 500}, {4, mathx.V3(-4000, 900, -4000), 300}},
}

// scrollIn turns the wheel until a body is orbited, and returns it.
func scrollIn(t *testing.T, s systemCam, p screenPt, bodies []zoomBody) protocol.BodyID {
	t.Helper()
	for range 60 {
		if id, near := s.zoomIn(p, testW, testH, 1, bodies); near {
			return id
		}
	}
	t.Errorf("60 notches and nowhere")
	return 0
}

// Scrolling in gets to the body under the cursor, from wherever the view was
// left, however it is turned, and whatever lies beside the way.
func TestZoomGoesToTheBodyUnderTheCursor(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	for name, bodies := range systems {
		tried := 0
		for range 3000 {
			var s systemCam
			s.cam = systemOrbitCam(24 * bodies[0].Radius)
			s.cam.SetYawPitch(rnd.Float64()*7, rnd.Float64()*7)
			s.cam.Dist = bodies[0].Radius * (7 + rnd.Float64()*20)
			s.cam.Pan((rnd.Float64()-0.5)*6000, (rnd.Float64()-0.5)*6000)
			want := bodies[rnd.IntN(len(bodies))]
			p := onScreen(s.cam, want.Pos)
			l := lensOf(s.cam.Camera3D(), testW, testH)
			to := want.Pos.Sub(l.eye)
			if p.X < 0 || p.Y < 0 || p.X > testW || p.Y > testH || to.Dot(l.front) < 0 {
				continue
			}
			hidden := false
			for _, b := range bodies {
				rel := b.Pos.Sub(l.eye)
				hidden = hidden || b.ID != want.ID && rel.Len() < to.Len() && rel.AngleTo(to) < math.Asin(math.Min(1, b.Radius/rel.Len()))+0.02
				hidden = hidden || rel.Len() < 1.7*b.Radius
			}
			if hidden {
				continue
			}
			tried++
			if got := scrollIn(t, s, p, bodies); got != want.ID {
				t.Fatalf("%s bodies: cursor on %d at %.0f, %.0f, arrived at %d", name, want.ID, p.X, p.Y, got)
			}
		}
		if tried < 300 {
			t.Errorf("%s bodies: only %d views tried", name, tried)
		}
	}
}

// With the cursor over empty space it is the body nearest the middle of the view,
// and every view gets somewhere.
func TestZoomGoesToTheMiddleOtherwise(t *testing.T) {
	bodies := systems["two"]
	var s systemCam
	s.cam = systemOrbitCam(12000)
	s.cam.SetYawPitch(math.Pi/2, 0.2)
	s.cam.Dist = 5000
	s.cam.Target = vec(bodies[1].Pos) // the moon in the middle, the planet beside it
	if got := scrollIn(t, s, screenPt{640, 60}, bodies); got != 2 {
		t.Errorf("the moon is in the middle, arrived at %d", got)
	}
	s.cam.Target = rl.Vector3{}
	if got := scrollIn(t, s, screenPt{640, 60}, bodies); got != 1 {
		t.Errorf("the planet is in the middle, arrived at %d", got)
	}
	for y := 0.0; y < 6.3; y += 0.4 { // looking away from everything, too
		s.cam.SetYawPitch(y, 0)
		s.cam.Dist, s.cam.Target = 100, rl.NewVector3(9000, 9000, 9000)
		scrollIn(t, s, screenPt{10, 10}, bodies)
	}
}

// Scrolling past a planet doesn't stop there (it used to, within 5.25 radii of
// any body), and a new place for the cursor is a new choice.
func TestZoomHoldsItsTarget(t *testing.T) {
	bodies := systems["two"]
	var s systemCam
	s.cam = systemOrbitCam(12000)
	s.cam.SetYawPitch(math.Pi/2, 0)
	s.cam.Dist = 2400
	s.cam.Target = rl.NewVector3(900, 0, 0)
	p := onScreen(s.cam, bodies[1].Pos)
	if mvec(s.cam.Position()).Dist(bodies[0].Pos) > planetExitZoom*500 {
		t.Fatal("this view should be close to the planet")
	}
	if got := scrollIn(t, s, p, bodies); got != 2 {
		t.Errorf("cursor on the moon, arrived at %d", got)
	}
	s.zoomIn(p, testW, testH, 1, bodies)
	if s.hold.id != 2 {
		t.Fatalf("on the way to %d", s.hold.id)
	}
	if got := scrollIn(t, s, onScreen(s.cam, bodies[0].Pos), bodies); got != 1 {
		t.Errorf("cursor moved to the planet, arrived at %d", got)
	}
}

// Going back out while the view is still on its way in leaves it where it is. It
// used to jump to the sun, and scrolling in from there ended anywhere.
func TestSystemViewWhileComingBack(t *testing.T) {
	a := markApp()
	a.curr.Bodies[0].Pos = mathx.V3(12000, 0, 0) // the sun is at 0, 0, 0
	a.curr.Bodies[1].Pos = mathx.V3(14000, 0, 0)
	a.cam.Target = vec(a.curr.Bodies[0].Pos)
	a.setSystemView(true)
	a.sys.cam.Pan(500, 300)
	a.sys.mix = 0.4
	a.setSystemView(false)
	before := a.camera3D()
	a.setSystemView(true)
	after := a.camera3D()
	if d := rl.Vector3Distance(before.Position, after.Position); d > 1 {
		t.Errorf("the camera jumped by %.0f", d)
	}
	if f := lensOf(before, testW, testH).front.AngleTo(lensOf(after, testW, testH).front); f > 0.001 {
		t.Errorf("it turned by %.3f", f)
	}
}

func TestPickZoomBody(t *testing.T) {
	c := OrbitCamera{Dir: rl.NewVector3(0, 0, -1), Up: rl.NewVector3(0, 1, 0), Dist: 1} // looks along +z
	l := lensOf(c.Camera3D(), testW, testH)
	bodies := []zoomBody{
		{1, mathx.V3(0, 0, 4000), 500},
		{2, mathx.V3(100, 0, 2000), 60}, // in front of 1
		{3, mathx.V3(0, 0, 9000), 300},  // behind it
		{4, mathx.V3(0, 0, -900), 300},  // behind the camera
		{5, mathx.V3(-30000, 0, 60000), 10},
	}
	for _, k := range []struct {
		what string
		p    screenPt
		want protocol.BodyID
		on   bool
	}{
		{"moon before the planet", onScreen(c, bodies[1].Pos), 2, true},
		{"planet beside the moon", onScreen(c, mathx.V3(-300, 0, 4000)), 1, true},
		{"a few pixels off a far one", screenPt{onScreen(c, bodies[4].Pos).X + 6, 400}, 5, true},
		{"a bit beside it", screenPt{onScreen(c, bodies[4].Pos).X, 435}, 5, false},
		{"nothing there", screenPt{1200, 780}, 2, false}, // see below
	} {
		id, on, ok := pickZoomBody(l, k.p, bodies)
		if k.what == "nothing there" {
			if on || !ok || id != 1 && id != 3 {
				t.Errorf("%s: %d, want what is in the middle", k.what, id)
			}
			continue
		}
		if id != k.want || on != k.on || !ok {
			t.Errorf("%s: %d (on it: %v), want %d (%v)", k.what, id, on, k.want, k.on)
		}
	}
	if _, _, ok := pickZoomBody(l, screenPt{1, 1}, nil); ok {
		t.Error("picked a body out of none")
	}
}

func TestBodyWithin(t *testing.T) {
	bodies := systems["two"]
	if _, ok := bodyWithin(mathx.V3(0, 0, 900), bodies, planetTooClose); ok {
		t.Error("1.8 radii is not too close")
	}
	if id, ok := bodyWithin(mathx.V3(2000, 0, 300), bodies, planetTooClose); !ok || id != 2 {
		t.Errorf("right at the moon: %d, %v", id, ok)
	}
}

// Sea and sea bed stay apart for the depth buffer from far away.
func TestSystemNear(t *testing.T) {
	bodies := systems["two"]
	if n := systemNear(mathx.V3(0, 0, 600), bodies); n != systemViewNear {
		t.Errorf("right over the ground: %v", n)
	}
	far := mathx.V3(0, 0, 20000)
	n := systemNear(far, bodies)
	if n >= 20000-500 {
		t.Fatalf("the planet is cut off: %v", n)
	}
	if step := 20000 * 20000 / (n * (1 << 24)); step > 0.1 {
		t.Errorf("at 20,000 the depth buffer has steps of %.2f", step)
	}
}

// Zooming in goes to the ground under the mouse, over the poles too: that stays under
// the mouse until the view leans (the test's ground is above the point it leans about), and close to it all the way down. Zooming out goes
// straight back, and nothing turns where the zoom stops.
func TestZoomGoesToTheMouse(t *testing.T) {
	for _, radius := range []float64{150, 500, 900} {
		for _, at := range [][2]float64{{0.6, 0.35}, {2, 1.55}, {-1, -1.57}, {0.3, 2.6}} { // the second and third are over the poles
			for _, p := range []screenPt{{640, 400}, {760, 330}, {520, 300}, {560, 500}, {400, 600}, {900, 500}, {420, 260}} {
				h := newHand(radius, 3.2)
				h.c.SetYawPitch(at[0], at[1])
				h.p = p
				in := func(wheel float64) { h.g.zoomIn(&h.c, wheel, h.p, testW, testH, h.lift, h.pick) }
				first, _ := h.pick(h.view().eye, h.view().ray(p))
				first = first.Norm()
				far := first.AngleTo(mvec(h.c.Dir))
				for n := 0; h.c.Dist > h.c.MinDist; n++ {
					if n > 200 {
						t.Fatal("never gets there")
					}
					was := h.c.Dir
					in(0.25)
					if !h.g.on {
						t.Fatalf("radius %.0f from %v, mouse %v: lost the ground", radius, at, p)
					}
					if turn := mvec(was).AngleTo(mvec(h.c.Dir)); turn > zoomTurn/4+0.01 {
						t.Fatalf("a quarter notch turned the planet by %.2f", turn)
					}
					off, tilt := h.off(), h.c.EffectiveTilt()*180/math.Pi
					if off > 1 && far < 0.8 && tilt < 3 || off > 25 && far < 0.8 || off > 60 {
						t.Fatalf("radius %.0f from %v, mouse %v: %.0f pixels off the mouse at a tilt of %.0f degrees", radius, at, p, off, tilt)
					}
				}
				orthonormal(t, h.c)
				if now := first.AngleTo(mvec(h.c.Dir)); now > 0.3*far+1e-3 {
					t.Errorf("radius %.0f from %v, mouse %v: still %.2f of %.2f away", radius, at, p, now, far)
				}
				still := h.c.Dir
				in(1)
				in(-1)
				if rl.Vector3Distance(still, h.c.Dir) > 1e-6 {
					t.Error("turned without coming closer")
				}
			}
		}
	}
}
