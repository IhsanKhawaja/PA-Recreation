package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// trek walks a body over a planet frame by frame.
type trek struct {
	w     walkPlace
	k     walker
	s     *stride
	dt    float64
	ahead float64    // speed along its heading, world units per second
	side  float64    // and to its right
	want  [2]float64 // the same, wanted
	accel float64    // how fast it gets there, units per second squared
}

func newTrek(s *stride, r float64, ground surfaceNearFunc) *trek {
	t := &trek{s: s, dt: 1.0 / 60}
	t.w = walkPlace{at: mathx.V3(0, 500, 0), r: r, ground: ground}
	t.face(mathx.V3(0, 0, 1))
	t.settle()
	t.k.hint = -1
	return t
}

func (t *trek) face(fwd mathx.Vec3) {
	t.w.right, t.w.up, t.w.fwd = unitFrame(t.w.at, fwd)
}

func (t *trek) settle() {
	if t.w.ground != nil {
		h := int32(-1)
		t.w.at, _, _ = t.w.ground(t.w.at.Norm(), &h)
	}
}

func (t *trek) frame() {
	if t.accel > 0 {
		d := t.accel * t.dt
		t.ahead += mathx.Clamp(t.want[0]-t.ahead, -d, d)
		t.side += mathx.Clamp(t.want[1]-t.side, -d, d)
	}
	t.w.vel = t.w.fwd.Scale(t.ahead).Add(t.w.right.Scale(t.side))
	t.w.at = t.w.at.Add(t.w.vel.Scale(t.dt)).Norm().Scale(t.w.at.Len())
	t.settle()
	s, c := math.Sincos(t.w.turn * t.dt)
	t.face(t.w.fwd.Scale(c).Add(t.w.right.Scale(s)))
	t.k.step(t.s, &t.w, t.dt)
	t.k.footings(t.s, &t.w, &t.k.now)
}

// world is unit-frame point p in radii, planet-local.
func (t *trek) world(p mathx.Vec3) mathx.Vec3 {
	return t.w.world(p).Add(t.w.up.Scale(p.Y * t.w.r))
}

// hills is ground that goes up and down by a few units.
func hills(dir mathx.Vec3, _ *int32) (mathx.Vec3, mathx.Vec3, bool) {
	h := func(d mathx.Vec3) mathx.Vec3 {
		d = d.Norm()
		return d.Scale(500 + 4*math.Sin(40*d.X) + 3*math.Cos(55*d.Z))
	}
	p := h(dir)
	x := p.AnyPerp().Norm().Scale(0.002)
	z := p.Norm().Cross(x)
	n := h(dir.Norm().Add(z)).Sub(p).Cross(h(dir.Norm().Add(x)).Sub(p)).Norm()
	if n.Dot(p) < 0 {
		n = n.Neg()
	}
	return p, n, true
}

// A program is what a unit does second by second: speed, sideways speed, turn.
var program = [][3]float64{{0, 0, 0}, {1, 0, 0}, {1, 0, 0}, {1, 0, 0.8}, {1, 0, -0.8}, {0, 0, 0}, {0, 0, 1.5}, {0.6, 0, 0}, {0, 0, 0}, {-0.6, 0, 0}, {0, 0.6, 0}, {0.5, -0.5, 0.4}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0}}

// Whatever a walker does, a foot that is down doesn't move and is on the ground,
// no foot is far from where the leg can reach it, nothing jumps, and at the end
// it stands on both feet under its body.
func TestFeetStayPut(t *testing.T) {
	for _, d := range defs.All {
		s := spiderStride
		if !sixLegged[d.ID] {
			make := lookgen.All[string(d.ID)]
			if make == nil {
				continue
			}
			m := make(lookgen.LOD2)
			if m.Walk == nil {
				continue
			}
			s = botStride(m.Walk)
		}
		tr := newTrek(s, d.Radius, hills)
		var was [maxFeet]foot
		tr.accel = d.Accel
		steps, worst, when := 0, 0.0, 0.0
		for sec, p := range program {
			tr.want, tr.w.turn = [2]float64{p[0] * d.Speed, p[1] * d.Speed}, mathx.Clamp(p[2], -d.TurnRate, d.TurnRate)
			for f := range 60 {
				tr.frame()
				for i := range s.feet {
					k := &tr.k.feet[i]
					if sec > 0 && was[i].at != (mathx.Vec3{}) {
						moved := k.at.Dist(was[i].at)
						if !k.air && !was[i].air && moved > 0 {
							t.Fatalf("%s, %d.%02d s: foot %d slides", d.ID, sec, f, i)
						}
						if moved > 0.5*d.Radius+0.15*d.Speed {
							t.Fatalf("%s, %d.%02d s: foot %d jumps %.1f", d.ID, sec, f, i, moved)
						}
						if down := was[i].air && !k.air; down != (tr.k.landed&(1<<i) != 0) {
							t.Fatalf("%s: foot %d came down: %v, noted as %b", d.ID, i, down, tr.k.landed)
						}
						if was[i].air && !k.air {
							steps++
						}
					}
					if g, _, _ := hills(k.at, nil); !k.air && g.Dist(k.at) > 1e-6 {
						t.Fatalf("%s: foot %d is down at %.2f over the ground", d.ID, i, k.at.Len()-g.Len())
					}
					if off := k.at.Sub(tr.w.world(s.home[i])).ProjectOnPlane(tr.w.up).Len() / d.Radius; off > worst {
						worst, when = off, float64(sec)+float64(f)/60
					}
					was[i] = *k
				}
			}
		}
		if steps < 8*s.feet {
			t.Errorf("%s made %d steps", d.ID, steps)
		}
		if worst > 1.3*s.reach && d.Speed < 10*d.Radius || worst > 2*s.reach { // the Boom flies between its steps
			t.Errorf("%s left a foot %.2f radii behind at %.2f s, its reach is %.2f", d.ID, worst, when, s.reach)
		}
		for i := range s.feet {
			if f := &tr.k.feet[i]; f.air || f.at.Sub(tr.w.world(s.home[i])).ProjectOnPlane(tr.w.up).Len() > 1.01*s.slack*d.Radius {
				t.Errorf("%s: foot %d is not back at rest", d.ID, i)
			}
		}
	}
}

// Every two-legged bot at its own speed: the feet it is drawn with are where they
// stepped, legs in one piece.
func TestDrawnFeetDontSlip(t *testing.T) {
	for _, d := range defs.All {
		make := lookgen.All[string(d.ID)]
		if make == nil {
			continue
		}
		l := make(lookgen.LOD2).Walk
		if l == nil {
			continue
		}
		s := botStride(l)
		tr := newTrek(s, d.Radius, nil)
		tr.ahead = d.Speed
		tr.k.walks, tr.k.stride = l, s
		worst, down, n := 0.0, 0, 0
		var legs [4][3]affine
		for f := range 300 {
			tr.frame()
			body := tr.k.ride(l, &tr.k.now, mathx.V3(0, 0.9, 0), d.Speed/d.Radius, 0, tr.dt)
			tr.k.body = body
			if f < 100 {
				continue
			}
			tr.k.allLegsOn(&legs)
			for i := range s.feet {
				at, body := l.At(i%2), body
				if l.Next != nil {
					body = tr.k.bots[i/2]
				}
				if i >= 2 {
					at = l.Next.At(i % 2)
				}
				if gap := legs[i][0].apply(at[1]).Dist(legs[i][1].apply(at[1])); gap > 1e-6 {
					t.Fatalf("%s: leg %d apart at the knee by %.3f", d.ID, i, gap)
				}
				if gap := legs[i][1].apply(at[2]).Dist(legs[i][2].apply(at[2])); gap > 1e-6 {
					t.Fatalf("%s: leg %d apart at the ankle by %.3f", d.ID, i, gap)
				}
				if gap := legs[i][0].apply(at[0]).Dist(body.apply(at[0])); gap > 1e-6 {
					t.Fatalf("%s: leg %d apart at the hip by %.3f", d.ID, i, gap)
				}
				n++
				if tr.k.feet[i].air {
					continue
				}
				down++
				// The tip of the toes: it stays put even as the heel lifts.
				toe := mathx.V3(at[2].X, 0, at[2].Z+l.Toe)
				want := tr.k.now.feet[i].at.Add(tr.k.now.feet[i].dir.Scale(l.Toe))
				worst = math.Max(worst, legs[i][2].apply(toe).Dist(want))
			}
		}
		if worst > 0.06 {
			t.Errorf("%s: a foot that is down is drawn %.3f radii from where it stands", d.ID, worst)
		}
		share := float64(down) / float64(n)
		t.Logf("%-20s %.1f radii/s, reach %.2f, a foot is down %.0f%% of the time, off by %.3f at most", d.ID, d.Speed/d.Radius, s.reach, 100*share, worst)
	}
}

// Two bots with a load between them: each pair of feet walks like a bot's own, one of its two always down,
// the second half a step after the first, and the load goes up and down with who carries it.
func TestTwoCarry(t *testing.T) {
	d := defs.Get(defs.BotBurner)
	l := lookgen.All[string(d.ID)](lookgen.LOD2).Walk
	if l == nil || l.Next == nil || l.Next.Hip.Z >= l.Hip.Z {
		t.Fatal("there is no second bot behind the first")
	}
	s := botStride(l)
	tr := newTrek(s, d.Radius, hills)
	tr.k.walks, tr.k.stride, tr.ahead = l, s, d.Speed
	low, high, together := math.Inf(1), math.Inf(-1), 0
	for f := range 900 {
		tr.frame()
		load := tr.k.ride(l, &tr.k.now, mathx.V3(0, 0.9, 0), d.Speed/d.Radius, 0, tr.dt)
		if f < 120 {
			continue
		}
		k := &tr.k.feet
		if k[0].air && k[1].air || k[2].air && k[3].air {
			t.Fatalf("frame %d: a bot has both feet in the air", f)
		}
		if k[0].air && k[2].air && math.Abs(k[0].swing-k[2].swing) < 0.1 {
			together++
		}
		for i := range l.Carry { // it lies on both, whatever the ground does
			if gap := load.apply(l.Carry[i]).Dist(tr.k.bots[i].apply(l.Carry[i])); gap > 0.06 {
				t.Fatalf("frame %d: the load is %.3f radii off the shoulders of bot %d", f, gap, i)
			}
		}
		y := load.apply(mathx.V3(0, l.Carry[0].Y, 0)).Y
		low, high = math.Min(low, y), math.Max(high, y)
	}
	if together > 0 {
		t.Errorf("both bots step at once in %d frames", together)
	}
	if high-low < 0.01 {
		t.Errorf("the load doesn't move: %.3f radii", high-low)
	}
}

// Drawn feet of the Colossus: down they neither move nor turn, and the legs stay
// in one piece.
func TestSpiderFeetDontTurn(t *testing.T) {
	d := defs.Get(defs.BotTitan)
	tr := newTrek(spiderStride, d.Radius, hills)
	var st spiderStance
	var at, dir [lookgen.NumLegs]mathx.Vec3
	var down [lookgen.NumLegs]bool
	l := spiderLegs
	for sec, p := range program {
		tr.ahead, tr.side, tr.w.turn = p[0]*d.Speed, p[1]*d.Speed, p[2]*0.5
		for range 60 {
			tr.frame()
			in := animInput{legs: &tr.k, fired: longAgo}
			st.stand(l, &tr.k.now, spiderBody(&in, mathx.V3(0, 1, 0)), 0, &spiderPlace{})
			atLimb, atCalf, atClaw := l.Rest(1)
			for i := range lookgen.NumLegs {
				limb, calf, claw := st.part[0][i], st.part[1][i], st.part[2][i]
				if gap := limb.apply(affine(atLimb).apply(mathx.V3(0, 0, l.Thigh))).Dist(calf.apply(atCalf.T)); gap > 1e-9 {
					t.Fatalf("leg %d is apart at the knee by %v", i, gap)
				}
				if gap := calf.apply(affine(atCalf).apply(mathx.V3(0, -l.Shin, 0))).Dist(claw.apply(atClaw.T)); gap > 1e-9 {
					t.Fatalf("leg %d is apart at the ankle by %v", i, gap)
				}
				sole := tr.world(claw.apply(l.Foot[1]))
				z := claw.applyDir(mathx.V3(1, 0, 0)) // outward on the model's one leg
				out := tr.w.right.Scale(z.X).Add(tr.w.up.Scale(z.Y)).Add(tr.w.fwd.Scale(z.Z))
				on := !tr.k.feet[i].air
				if on && down[i] {
					if turned := out.AngleTo(dir[i]); turned > 0.002 {
						t.Fatalf("second %d: foot %d turns %.3f rad in a frame while it is down", sec, i, turned)
					}
					if moved := sole.Dist(at[i]); moved > 0.05 {
						t.Fatalf("second %d: foot %d is drawn sliding %.3f in a frame", sec, i, moved)
					}
				}
				at[i], dir[i], down[i] = sole, out, on
			}
		}
	}
}

// The legs of the Colossus step one after another, never two neighbors at once,
// and at least four carry it.
func TestSpiderStepsStaggered(t *testing.T) {
	d := defs.Get(defs.BotTitan)
	tr := newTrek(spiderStride, d.Radius, nil)
	tr.ahead = d.Speed
	for f := range 900 {
		tr.frame()
		inAir := 0
		for i := range lookgen.NumLegs {
			if !tr.k.feet[i].air {
				continue
			}
			inAir++
			if j := i + 1; f > 120 && j%3 != 0 && tr.k.feet[j].air && math.Abs(tr.k.feet[i].swing-tr.k.feet[j].swing) < 0.1 {
				t.Fatalf("frame %d: legs %d and %d step together", f, i, j)
			}
		}
		if inAir > 2 {
			t.Fatalf("frame %d: %d legs in the air", f, inAir)
		}
	}
}

// A unit that leaves the screen starts afresh: no feet left where it was.
func TestWalkerStartsAfresh(t *testing.T) {
	s := spiderStride
	tr := newTrek(s, 20, nil)
	tr.frame()
	tr.w.at = mathx.V3(300, 400, 0)
	tr.face(mathx.V3(0, 0, 1))
	tr.frame()
	if off := tr.k.feet[0].at.Dist(tr.w.world(s.home[0])); off > 1 {
		t.Errorf("its foot is %.0f away", off)
	}
}

func BenchmarkBotLegs(b *testing.B) {
	l := lookgen.All["assault_bot"](lookgen.LOD2).Walk
	s := botStride(l)
	tr := newTrek(s, 3, nil)
	tr.ahead = 20
	var legs [4][3]affine
	for b.Loop() {
		tr.frame()
		legsOn(l, s, &tr.k.now, 0, tr.k.ride(l, &tr.k.now, mathx.Vec3{}, 6, 0, tr.dt), &legs)
	}
}

func BenchmarkTwoCarry(b *testing.B) {
	l := lookgen.All["bot_burner"](lookgen.LOD2).Walk
	s := botStride(l)
	tr := newTrek(s, 9, nil)
	tr.k.walks, tr.k.stride, tr.ahead = l, s, 12
	var legs [4][3]affine
	for b.Loop() {
		tr.frame()
		tr.k.body = tr.k.ride(l, &tr.k.now, mathx.Vec3{}, 1.3, 0, tr.dt)
		tr.k.allLegsOn(&legs)
	}
}

func BenchmarkSpiderStand(b *testing.B) {
	tr := newTrek(spiderStride, 23, nil)
	tr.ahead = 11
	var st spiderStance
	for b.Loop() {
		tr.frame()
		st.stand(spiderLegs, &tr.k.now, identity, 0, &spiderPlace{})
	}
}

// A frame of standing and walking units makes no garbage.
func TestTouchDownAllocates(t *testing.T) {
	d, tank := *defInfo(defs.BotRaider), *defInfo(defs.VehicleTank)
	views := []unitView{}
	for i := range 40 {
		info := d
		if i%2 == 1 {
			info = tank
		}
		at := mathx.V3(float64(i)*8, 500, 0)
		v := makeView(protocol.UnitState{ID: protocol.EntityID(i + 1), Def: info.ID, Body: 1, Pos: at, Built: 1, Health: 1, MaxHealth: 1}, info, at, at, mathx.V3(0, 0, 1))
		v.speed, v.vel = 5, mathx.V3(0, 0, 5)
		views = append(views, v)
	}
	s := &animState{ground: func(protocol.BodyID) surfaceNearFunc { return hills }}
	s.update(views, 0.01)
	if n := testing.AllocsPerRun(20, func() { s.update(views, 0.01) }); n > 1 {
		t.Errorf("%v allocations a frame", n)
	}
}

// What leaves its factory stands on the floor there, not on the slope below.
func TestOnFactoryFloor(t *testing.T) {
	tank := *defInfo(defs.VehicleTank)
	at := mathx.V3(0, 500, 0)
	n := mathx.V3(0.3, 1, 0).Norm()
	slope := func(dir mathx.Vec3, _ *int32) (mathx.Vec3, mathx.Vec3, bool) {
		return dir.Scale(at.Dot(n) / dir.Dot(n)), n, true
	}
	for _, inside := range []bool{false, true} {
		v := makeView(protocol.UnitState{ID: 1, Def: tank.ID, Body: 1, Pos: at, Built: 1, Health: 1, MaxHealth: 1}, tank, at, at, mathx.V3(0, 0, 1))
		v.inside = inside
		s := &animState{ground: func(protocol.BodyID) surfaceNearFunc { return slope }}
		s.update([]unitView{v}, 1.0/60)
		if level := s.units[0].ride.normal.Dot(at.Norm()) > 0.999; level != inside {
			t.Errorf("inside %v: level %v", inside, level)
		}
	}
}

// From far away a tank still lies on the slope, but nothing works out its springs.
func TestSmallOnScreen(t *testing.T) {
	tank := *defInfo(defs.VehicleTank)
	at := mathx.V3(0, 500, 0)
	v := makeView(protocol.UnitState{ID: 1, Def: tank.ID, Body: 1, Pos: at, Built: 1, Health: 1, MaxHealth: 1}, tank, at, at, mathx.V3(0, 0, 1))
	n := mathx.V3(0.3, 1, 0).Norm()
	slope := func(dir mathx.Vec3, _ *int32) (mathx.Vec3, mathx.Vec3, bool) {
		return dir.Scale(at.Dot(n) / dir.Dot(n)), n, true
	}
	for _, c := range []struct {
		away  float64
		rocks bool
	}{{100, true}, {5000, false}} {
		s := &animState{ground: func(protocol.BodyID) surfaceNearFunc { return slope }, cam: at.Add(mathx.V3(0, c.away, 0))}
		var w []unitView
		for i := range 40 {
			w = []unitView{v}
			w[0].speed = float64(i)
			w[0].vel = mathx.V3(0, 0, float64(i))
			s.update(w, 1.0/60)
		}
		if w[0].xform.Y.Norm().Dot(at.Norm()) > 0.99 {
			t.Errorf("from %v away it stands level on a slope", c.away)
		}
		if rocks := s.units[0].ride.pitch != 0; rocks != c.rocks {
			t.Errorf("from %v away: on its springs %v, want %v", c.away, rocks, c.rocks)
		}
	}
}
