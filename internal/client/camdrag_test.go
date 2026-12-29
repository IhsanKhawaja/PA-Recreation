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

// hand drags over a planet with level ground, and a hill under the camera if there
// is one.
type hand struct {
	c      OrbitCamera
	g      planetGrab
	p      screenPt
	ground float64
	hill   func(eye rl.Vector3) float64
}

func newHand(radius, dist, tiltFar float64) *hand {
	h := &hand{c: NewOrbitCamera(radius), ground: radius * 1.004}
	h.c.Dist, h.c.TiltFar = dist*radius, tiltFar*radius
	return h
}

func (h *hand) to(x, y float64) {
	moved := screenPt{x - h.p.X, y - h.p.Y}
	h.p = screenPt{x, y}
	h.g.pullPlanet(&h.c, h.p, moved, testW, testH, h.lift, func(eye, dir mathx.Vec3) (mathx.Vec3, bool) {
		at, _, ok := onBall(eye, dir, h.ground)
		return at.Scale(h.ground), ok
	})
}

func (h *hand) lift() float64 {
	if h.hill == nil {
		return 0
	}
	return h.hill(h.c.Camera3D().Position)
}

// off is how many pixels the ground being pulled is from the cursor.
func (h *hand) off() float64 {
	l := lensOf(h.c.Camera3D(), testW, testH)
	to := h.g.at.Scale(h.g.r).Sub(l.eye)
	z := to.Dot(l.front) * l.px
	return math.Hypot(testW/2+to.Dot(l.right)/z-h.p.X, testH/2-to.Dot(l.up)/z-h.p.Y)
}

// The ground that is pulled stays under the cursor: at every zoom, from every
// side, across the poles, slowly or in one jerk, and around and back.
func TestMiddleDragHoldsTheGround(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	for _, radius := range []float64{150, 500, 900} {
		for _, dist := range []float64{1.12, 1.3, 1.85, 3.2, 6.9} {
			for _, at := range [][2]float64{{0.6, 0.35}, {2, 1.55}, {-1, -1.57}, {0.3, 2.6}, {0, 0}} { // the second and third are over the poles
				h := newHand(radius, dist, 2.4)
				h.c.SetYawPitch(at[0], at[1])
				h.p = screenPt{640, 460}
				h.to(640, 460)
				if !h.g.on {
					t.Fatalf("radius %.0f, zoom %.2f: nothing to hold in the middle of the screen", radius, dist)
				}
				first := h.g.at
				step := 25.0 / dist // the planet is smaller then
				held := 0
				x, y := 640.0, 460.0
				for range 300 {
					x = mathx.Clamp(x+(rnd.Float64()-0.5)*step*4, 640-400/dist, 640+400/dist)
					y = mathx.Clamp(y+(rnd.Float64()-0.5)*step*4, 430, 430+300/dist)
					h.to(x, y)
					if !h.g.on {
						h.to(x, y)
						continue
					}
					held++
					if off := h.off(); off > 0.05 {
						t.Fatalf("radius %.0f, zoom %.2f, from %v: the ground is %.2f pixels off the cursor", radius, dist, at, off)
					}
				}
				orthonormal(t, h.c)
				if held < 290 {
					t.Errorf("radius %.0f, zoom %.2f: let go of the ground %d times", radius, dist, 300-held)
				}
				if held == 300 && h.g.at != first {
					t.Errorf("holds other ground than at first")
				}
			}
		}
	}
}

// Pulling along the middle of the view slides the planet past without rolling it.
func TestMiddleDragDoesNotRoll(t *testing.T) {
	for _, dist := range []float64{1.12, 1.85, 3.2} {
		h := newHand(500, dist, 2.4)
		h.c.SetYawPitch(1, 0)
		h.p = screenPt{640, 420}
		h.to(640, 420)
		up := h.c.Up
		for x := 640.0; x <= 760; x += 5 {
			h.to(x, 420)
		}
		if d := rl.Vector3DotProduct(up, h.c.Up); d < 0.9999 {
			t.Errorf("zoom %.2f: up turned by %.2f degrees", dist, math.Acos(float64(d))*180/math.Pi)
		}
	}
}

// Off the planet the drag goes on turning it, the same way and without a jump,
// and takes hold of the ground again on coming back.
func TestMiddleDragOffThePlanet(t *testing.T) {
	for _, dist := range []float64{1.12, 1.85, 3.2, 6.9} {
		h := newHand(500, dist, 2.4)
		h.p = screenPt{640, 420}
		h.to(640, 420)
		let, most, usual := false, 0.0, 0.0
		for y := 418.0; y > 2; y -= 2 {
			before := h.c
			h.to(640, y)
			went := rl.Vector3Subtract(h.c.Dir, before.Dir)
			if let = let || !h.g.on; rl.Vector3DotProduct(went, before.Up) >= 0 {
				t.Fatalf("zoom %.2f: pulled up at %.0f, the camera didn't go down", dist, y)
			}
			most = max(most, float64(rl.Vector3Length(went)))
			if usual == 0 {
				usual = most
			}
		}
		if !let {
			t.Errorf("zoom %.2f: still held at the top of the screen", dist)
		}
		if most > 7*usual {
			t.Errorf("zoom %.2f: %.1f times the turn of the middle of the screen in one step", dist, most/usual)
		}
		for y := 2.0; y < 470; y += 2 {
			h.to(640, y)
		}
		if !h.g.on || h.off() > 0.05 {
			t.Errorf("zoom %.2f: back over the ground and not holding it", dist)
		}
	}
}

// Coming down from a hill the camera doesn't leap, though the view does sink.
func TestMiddleDragOverHills(t *testing.T) {
	h := newHand(500, 1.12, 2.4)
	h.c.SetYawPitch(0, 0)
	h.hill = func(eye rl.Vector3) float64 { return 60 * math.Exp(-math.Pow(float64(eye.Y)/20, 2)) }
	h.p = screenPt{640, 440}
	h.to(640, 440)
	for y := 440.0; y < 800; y += 8 {
		before := h.c.Dir
		h.to(640, y)
		if went := 500 * float64(rl.Vector3Distance(h.c.Dir, before)); went > 25 {
			t.Fatalf("at %.0f: %.0f units in one step", y, went)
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

// Zooming in goes to the ground under the mouse, over the poles too, and stops
// turning where the zoom stops. Zooming out goes straight back.
func TestZoomGoesToTheMouse(t *testing.T) {
	for _, radius := range []float64{150, 500, 900} {
		for _, at := range [][2]float64{{0.6, 0.35}, {2, 1.55}, {-1, -1.57}, {0.3, 2.6}} { // the second and third are over the poles
			for _, p := range []screenPt{{640, 400}, {760, 330}, {520, 300}, {560, 500}} {
				c := NewOrbitCamera(radius)
				c.TiltFar = 2.4 * radius
				c.SetYawPitch(at[0], at[1])
				under := func() (mathx.Vec3, bool) {
					l := lensOf(c.Camera3D(), testW, testH)
					q, _, ok := onBall(l.eye, l.ray(p), radius)
					return q, ok
				}
				first, _ := under()
				off := func() float64 { return first.AngleTo(mvec(c.Dir)) * radius }
				far := off()
				for n := 0; c.Dist > c.MinDist; n++ {
					if n > 200 {
						t.Fatal("never gets there")
					}
					q, ok := under()
					if !ok { // the view has tilted up until the mouse is in the sky
						if c.Dist > 1.4*radius {
							t.Fatalf("radius %.0f from %v, mouse %v: lost the ground after %d notches", radius, at, p, n)
						}
						c.zoomBy(1, radius)
						continue
					}
					was := c.Dir
					c.zoomToward(1, radius, q)
					if before, now := q.AngleTo(mvec(was)), q.AngleTo(mvec(c.Dir)); now > before*0.95+1e-6 {
						t.Fatalf("radius %.0f from %v, mouse %v: a notch went from %.4f to %.4f off the place", radius, at, p, before, now)
					}
					if turn := mvec(was).AngleTo(mvec(c.Dir)); turn > 0.15 {
						t.Fatalf("one notch turned the planet by %.2f", turn)
					}
				}
				orthonormal(t, c)
				if off() > 0.12*radius+0.02*far {
					t.Errorf("radius %.0f from %v, mouse %v: ended %.0f off the place, from %.0f", radius, at, p, off(), far)
				}
				still := c.Dir
				c.zoomToward(1, radius, mvec(c.Up))
				c.zoomToward(-1, radius, mvec(c.Up))
				if rl.Vector3Distance(still, c.Dir) > 1e-6 {
					t.Error("turned without coming closer")
				}
			}
		}
	}
	// Straight over the north pole.
	c := NewOrbitCamera(500)
	c.SetYawPitch(0, 1.4)
	for range 40 {
		c.zoomToward(1, 500, mathx.V3(-0.2, 0.98, 0))
	}
	if c.Dir.X > -0.15 {
		t.Errorf("stopped before the pole at %v", c.Dir)
	}
}
