package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// mapSystem is a planet with three moons, a second planet with one, and a moon of
// that moon, each turned along its orbit by turn times its own speed.
func mapSystem(turn float64) protocol.Snapshot {
	at := func(r, a float64) mathx.Vec3 { return mathx.V3(r*math.Cos(a), 0.1*r*math.Sin(a), r*math.Sin(a)) }
	s := protocol.Snapshot{Bodies: []protocol.BodyState{
		{ID: 1, Radius: 500, Pos: at(12000, 1+turn)},
		{ID: 2, Parent: 1, Radius: 225, Pos: at(2000, 5*turn)},
		{ID: 3, Parent: 1, Radius: 800, Pos: at(6000, 2+3.1*turn)},
		{ID: 4, Radius: 1000, Pos: at(30000, 0.7*turn)},
		{ID: 5, Parent: 4, Radius: 150, Pos: at(4000, 1.7*turn)},
		{ID: 6, Parent: 5, Radius: 300, Pos: at(1000, 7*turn)},
		{ID: 7, Parent: 1, Radius: 175, Pos: at(4000, 3+1.9*turn)},
	}}
	b := s.Bodies
	b[1].Pos, b[2].Pos, b[6].Pos, b[4].Pos = b[1].Pos.Add(b[0].Pos), b[2].Pos.Add(b[0].Pos), b[6].Pos.Add(b[0].Pos), b[4].Pos.Add(b[3].Pos)
	b[5].Pos = b[5].Pos.Add(b[4].Pos)
	return s
}

// The whole system is always on the map, and no planet, moon or sun hides another
// or gets too small to click, all the way around their orbits.
func TestMapShowsTheWholeSystem(t *testing.T) {
	const w = 175.0 // across the map in a 1280 x 800 window
	for _, tc := range []struct {
		name  string
		take  []int // of mapSystem's
		least float64
	}{
		{"one planet", []int{0}, 60}, {"a planet and its moon", []int{0, 1}, 20}, {"a planet with three moons", []int{0, 1, 2, 6}, 9},
		{"two planets", []int{0, 3}, 20}, {"two planets and four moons", []int{0, 1, 2, 3, 4, 5}, 3.5},
	} {
		bodies, small := len(tc.take), math.Inf(1)
		for step := range 200 {
			s := mapSystem(float64(step) * 0.13)
			var on []protocol.BodyState
			for _, i := range tc.take {
				on = append(on, s.Bodies[i])
			}
			s.Bodies = on
			bs := mapLayout(&s, mathx.Vec3{}, true)
			if len(bs) != bodies+1 {
				t.Fatalf("%d bodies and the sun: %d on the map", bodies, len(bs))
			}
			e := systemEye(bs, w)
			for i, b := range bs {
				p, r := e.project(b.at), b.r*e.scale
				if math.Hypot(p.X, p.Y)+r > w/2 {
					t.Fatalf("%d bodies, step %d: body %d is at %+v, %.0f large, off the map", bodies, step, b.id, p, r)
				}
				for _, o := range bs[:i] {
					if gap := p.dist(e.project(o.at)) - r - o.r*e.scale; gap < 0 {
						t.Fatalf("%d bodies, step %d: %d and %d overlap by %.1f", bodies, step, o.id, b.id, -gap)
					}
				}
				if b.id != 0 {
					small = math.Min(small, r)
				}
			}
		}
		if t.Logf("%s: the smallest is %.1f pixels across", tc.name, 2*small); 2*small < tc.least {
			t.Errorf("%s: want at least %.1f", tc.name, tc.least)
		}
	}
}

// Ten bodies fit too: every one can be clicked, all the way around the orbits, and nothing
// jumps on the way.
func TestMapShowsTenBodies(t *testing.T) {
	const w = 175.0                                                                         // as above
	for n, want := range map[int][2]float64{10: {3.5, 8}, planetspec.MaxBodies: {2, 5.5}} { // the smallest, and on average
		showsBodies(t, w, n, want[0], want[1])
	}
}

func showsBodies(t *testing.T, w float64, n int, least, usual float64) {
	small, sum, count := math.Inf(1), 0.0, 0
	for seed := range uint64(12) {
		sys := planetspec.Generate(seed, n, 1, 2)
		var last []miniBody
		for step := range 400 {
			s := bodiesOf(&sys, float64(seed), float64(step)*4) // seconds
			bs := mapLayout(&s, mathx.Vec3{}, true)
			e := systemEye(bs, w)
			for i, b := range bs {
				p, r := e.project(b.at), b.r*e.scale
				if math.Hypot(p.X, p.Y)+r > w/2 {
					t.Fatalf("seed %d, step %d: body %d is off the map", seed, step, b.id)
				}
				for _, o := range bs[:i] {
					if gap := p.dist(e.project(o.at)) - r - o.r*e.scale; gap < 0 {
						t.Fatalf("seed %d, step %d: %d and %d overlap by %.1f", seed, step, o.id, b.id, -gap)
					}
				}
				if b.id == 0 {
					continue
				}
				small, sum, count = math.Min(small, 2*r), sum+2*r, count+1
				if last != nil && last[i].id == b.id && last[i].at.Dist(b.at) > 0.6 {
					t.Fatalf("seed %d, step %d: body %d jumps by %.2f", seed, step, b.id, last[i].at.Dist(b.at))
				}
			}
			last = bs
		}
	}
	t.Logf("%.1f pixels across, the smallest %.1f", sum/float64(count), small)
	if small < least || sum/float64(count) < usual {
		t.Errorf("%d bodies: %.1f pixels across, the smallest %.1f", n, sum/float64(count), small)
	}
}

// bodiesOf is what a snapshot says of sys's bodies after so many seconds, each having
// begun somewhere on its orbit.
func bodiesOf(sys *planetspec.System, begin, seconds float64) protocol.Snapshot {
	var s protocol.Snapshot
	for n := 1; n <= sys.Bodies(); n++ {
		s.Bodies = append(s.Bodies, protocol.BodyState{ID: protocol.BodyID(n), Parent: protocol.BodyID(sys.Parent(n)), Radius: sys.Body(n).Radius})
	}
	for n := 1; n <= sys.Bodies(); n++ { // parents have lower numbers
		a, o := begin*1.7+2.4*float64(n)+2*math.Pi*seconds/(60*orbitMinutes(sys, n)), sys.OrbitOf(n)
		p := mathx.V3(o*math.Cos(a), 0, o*math.Sin(a))
		if up := sys.Parent(n); up > 0 {
			p = p.Add(s.Bodies[up-1].Pos)
		}
		s.Bodies[n-1].Pos = p
	}
	return s
}

// A moon is on the side of its planet that it is really on.
func TestMapKeepsDirections(t *testing.T) {
	s := mapSystem(0.4)
	bs := mapLayout(&s, mathx.Vec3{}, true)
	for _, b := range s.Bodies {
		on, _ := findMiniBody(bs, b.ID)
		from, real := mathx.Vec3{}, b.Pos
		if p, ok := findMiniBody(bs, b.Parent); ok {
			parent, _ := findBody(s, b.Parent)
			from, real = p.at, b.Pos.Sub(parent.Pos)
		}
		real.Y = 0
		if a := on.at.Sub(from).AngleTo(real); a > 1e-6 {
			t.Errorf("body %d is %.2f rad off", b.ID, a)
		}
	}
	// Without a sun the first planet is the middle.
	if bs = mapLayout(&s, mathx.Vec3{}, false); bs[0].id != 1 || bs[0].at != (mathx.Vec3{}) {
		t.Errorf("no sun: %+v", bs[0])
	}
}

// testMap is a map of mapSystem that has come to rest, for a camera over dir.
func testMap(dir, up mathx.Vec3, set func(*miniMap)) *miniMap {
	m := &miniMap{box: boxAt(1000, 600, 197, 141)}
	s := mapSystem(0.4)
	m.bodies = mapLayout(&s, mathx.Vec3{}, true)
	m.look(1)
	if set != nil {
		set(m)
	}
	m.follow(dir, up, 0)
	return m
}

// A click on the map finds the ground that is drawn there, on the whole system
// and on one planet, from both sides, and at the poles as anywhere else.
func TestMapClickFindsTheGround(t *testing.T) {
	north := mathx.V3(0, 1, 0)
	for _, view := range []struct{ dir, up mathx.Vec3 }{
		{mathx.V3(1, 0, 0), north},
		{mathx.V3(0.3, -0.5, 0.8).Norm(), mathx.V3(1, 0.2, 0.1)},
		{north, mathx.V3(0, 0, 1)},
		{north.Neg(), mathx.V3(1, 0, 0)},
	} {
		up := view.up.ProjectOnPlane(view.dir).Norm()
		for name, set := range map[string]func(*miniMap){
			"system":     nil,
			"system far": func(m *miniMap) { m.far = true },
			"planet":     func(m *miniMap) { m.globe = true },
			"planet far": func(m *miniMap) { m.globe, m.far = true, true },
			"close":      func(m *miniMap) { m.globe, m.zoom = true, 2.5 },
		} {
			m := testMap(view.dir, up, set)
			b, _ := findMiniBody(m.bodies, 1)
			middle := view.dir
			if m.far {
				middle = middle.Neg()
			}
			side := up.Cross(middle)
			for _, off := range [][2]float64{{0, 0}, {0.5, 0}, {0, 0.6}, {-0.4, -0.7}} {
				z := math.Sqrt(1 - off[0]*off[0] - off[1]*off[1])
				want := middle.Scale(z).Add(up.Scale(off[1])).Add(side.Scale(off[0]))
				at, ok := m.eye.spot(b, want)
				q := m.eye.project(at)
				if !ok || off[0] > 0 && q.X <= m.eye.project(b.at).X || off[1] > 0 && q.Y >= m.eye.project(b.at).Y {
					t.Errorf("%s, camera over %v: %v is at %+v, shown %v", name, view.dir, off, q, ok)
				}
				if name == "close" && (math.Abs(q.X) > 98 || math.Abs(q.Y) > 70) {
					continue // off the map
				}
				id, got, ok := m.ground(screenPt{q.X + 1000 + 197.0/2, q.Y + 600 + 141.0/2})
				if !ok || id != 1 || got.AngleTo(want) > 1e-6 {
					t.Errorf("%s, camera over %v: a click on %v finds %v of body %d, %v", name, view.dir, want, got, id, ok)
				}
			}
			if _, ok := m.eye.spot(b, middle.Neg()); ok {
				t.Errorf("%s: the other side shows", name)
			}
		}
	}
}

// Beside a planet there is nothing to click, just beside it still the planet; a drag
// that leaves it stays at its rim.
func TestMapDragStaysOnThePlanet(t *testing.T) {
	dir, up := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)
	m := testMap(dir, up, func(m *miniMap) { m.globe = true })
	b, _ := findMiniBody(m.bodies, 1)
	r, mid := b.r*m.eye.scale, screenPt{1000 + 197.0/2, 600 + 141.0/2}
	if _, _, ok := m.ground(screenPt{mid.X + r + mapSlack + 2, mid.Y}); ok {
		t.Error("a click in space finds ground")
	}
	if id, _, ok := m.ground(screenPt{mid.X + r + mapSlack - 2, mid.Y}); !ok || id != 1 {
		t.Error("a click just beside the planet misses it")
	}
	m.on = 1
	got, ok := m.dragged(screenPt{mid.X + 900, mid.Y})
	if want := up.Cross(dir); !ok || got.AngleTo(want) > 0.15 {
		t.Errorf("dragged far to the right: %v, want about %v", got, want)
	}
}

// The wheel goes in on the planet under the mouse and out again to all of them.
func TestMapScroll(t *testing.T) {
	m := testMap(mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), nil)
	rest := func() {
		for range 60 {
			m.follow(mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), 1.0/60)
		}
	}
	b, _ := findMiniBody(m.bodies, 3)
	m.scroll(0.5, m.eye.project(b.at))
	m.scroll(0.5, m.eye.project(b.at)) // the same turn of the wheel: one step
	if !m.globe || m.body != 3 || m.zoom != 1 {
		t.Fatalf("in on 3: %v %d %v", m.globe, m.body, m.zoom)
	}
	rest()
	m.scroll(3, screenPt{})
	if m.zoom <= 1 {
		t.Error("no closer")
	}
	for range 20 {
		m.scroll(1, screenPt{})
	}
	if m.zoom != mapClose {
		t.Errorf("closer than it goes: %v", m.zoom)
	}
	m.scroll(-10, screenPt{})
	if !m.globe || m.zoom != 1 {
		t.Errorf("out: %v %v, want the planet whole first", m.globe, m.zoom)
	}
	if m.scroll(-1, screenPt{}); m.globe {
		t.Error("and then the system")
	}
	rest()
	m.scroll(1, screenPt{-98, -70}) // on nothing: the planet that the camera is on
	if !m.globe || m.body != 1 {
		t.Errorf("in on nothing: %v %d, want planet 1", m.globe, m.body)
	}
	if m.look(4); m.body != 4 {
		t.Error("the map stays behind when the camera goes to another planet")
	}
}

// The map turns after the camera by the shortest way, also when it has to go all the
// way around, and holds still while the button is down.
func TestMapFollowsTheCamera(t *testing.T) {
	dir, up := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)
	for _, to := range []struct{ dir, up mathx.Vec3 }{
		{mathx.V3(0, 0, 1), up}, {mathx.V3(-1, 0, 0), up}, {mathx.V3(0, 1, 0), mathx.V3(-1, 0, 0)}, {dir, mathx.V3(0, -1, 0)},
	} {
		m := testMap(dir, up, func(m *miniMap) { m.globe = true })
		for range 90 {
			m.follow(to.dir, to.up, 1.0/60)
			if l := m.eye.front.Len(); math.Abs(l-1) > 1e-9 || math.Abs(m.eye.front.Dot(m.eye.up)) > 1e-9 || math.IsNaN(l) {
				t.Fatalf("to %v: the map's eye is bent: %+v", to.dir, m.eye)
			}
		}
		if m.eye.front.AngleTo(to.dir.Neg()) > 0.01 || m.eye.up.AngleTo(to.up) > 0.01 {
			t.Errorf("to %v, up %v: the map looks along %v, up %v", to.dir, to.up, m.eye.front, m.eye.up)
		}
	}
	m := testMap(dir, up, nil)
	m.held = true
	before := m.eye
	if m.follow(mathx.V3(0, 0, 1), up, 0.1); m.eye != before {
		t.Error("the map turns under a held button")
	}
}

// What the camera sees: a small patch from close by, up to the horizon from afar.
func TestViewOutline(t *testing.T) {
	const r = 500.0
	c := NewOrbitCamera(r)
	for _, tc := range []struct{ dist, least, most float64 }{{1.2 * r, 0, 1.0}, {6 * r, 1.2, 1.6}} {
		c.Dist = tc.dist
		pts := viewOutline(nil, lensOf(c.Camera3D(), 1280, 800), r, 16)
		if len(pts) != 65 || pts[0] != pts[64] {
			t.Fatalf("%d points, closed %v", len(pts), pts[0] == pts[len(pts)-1])
		}
		for _, p := range pts {
			if a := p.AngleTo(mvec(c.Dir)); math.Abs(p.Len()-1) > 1e-6 || a < tc.least || a > tc.most {
				t.Fatalf("from %.0f: %v is %.2f rad from the middle, want %.2f to %.2f", tc.dist, p, a, tc.least, tc.most)
			}
		}
	}
}

// A ship between two planets is between them on the map, as far as it has come.
func TestMapSpot(t *testing.T) {
	s := mapSystem(0.4)
	bs := mapLayout(&s, mathx.Vec3{}, true)
	a, _ := findMiniBody(bs, 1)
	b, _ := findMiniBody(bs, 2)
	home, moon := s.Bodies[0], s.Bodies[1]
	out := moon.Pos.Sub(home.Pos).Norm()
	at := func(share float64) mathx.Vec3 {
		return home.Pos.Add(out.Scale(home.Radius)).Lerp(moon.Pos.Sub(out.Scale(moon.Radius)), share)
	}
	dir := b.at.Sub(a.at).Norm()
	rim, there := a.at.Add(dir.Scale(a.r)), b.at.Sub(dir.Scale(b.r))
	got, end, ok := mapWay(at(0.25), 1, 2, &s, bs)
	if want := rim.Lerp(there, 0.25); !ok || got.Dist(want) > mapLane+1e-6 || end.Dist(there) > mapLane+1e-6 {
		t.Errorf("a quarter of the way to the moon: %v to %v, want %v to %v", got, end, want, there)
	}
	if back, _, _ := mapWay(at(0.25), 2, 1, &s, bs); back.Dist(got) < 1.9*mapLane {
		t.Error("the way back has no lane of its own")
	}
	s.Bodies = s.Bodies[:1]
	if _, _, ok := mapWay(mathx.Vec3{}, 1, 2, &s, mapLayout(&s, mathx.Vec3{}, true)); ok {
		t.Error("between planets, with only one")
	}
}

// The ball that planets are drawn as is round, closed and faces outward.
func TestUnitBall(t *testing.T) {
	b := unitBall()
	if len(b.dirs) != 10242 || len(b.index) != 3*20480 {
		t.Fatalf("%d points, %d corners", len(b.dirs), len(b.index))
	}
	for i := 0; i < len(b.index); i += 3 {
		p, q, r := b.dirs[b.index[i]], b.dirs[b.index[i+1]], b.dirs[b.index[i+2]]
		if q.Sub(p).Cross(r.Sub(p)).Dot(p) <= 0 {
			t.Fatalf("triangle %d faces inward", i/3)
		}
	}
}

// The map is drawn again every fourth frame on Low and every second on High, and at
// more than 120 frames a second as if there were 120. Under the mouse it is always new.
func TestMapDue(t *testing.T) {
	for _, c := range []struct {
		q     Quality
		mouse bool
		fps   float64
		want  int // frames from one picture to the next
	}{
		{QualityLow, false, 30, 4}, {QualityLow, false, 60, 4}, {QualityLow, false, 120, 4}, {QualityLow, false, 240, 8}, {QualityLow, false, 480, 16},
		{QualityHigh, false, 60, 2}, {QualityHigh, false, 120, 2}, {QualityHigh, false, 240, 4},
		{QualityLow, true, 60, 1}, {QualityLow, true, 480, 1},
	} {
		n := 1
		for !mapDue(c.q, c.mouse, n, float64(n)/c.fps) {
			n++
		}
		if n != c.want {
			t.Errorf("%v at %v FPS, mouse %v: a picture lasts %d frames, not %d", c.q, c.fps, c.mouse, n, c.want)
		}
	}
}
