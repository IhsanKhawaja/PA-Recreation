package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// spiderLegs are the Colossus's.
var spiderLegs = lookgen.Colossus(lookgen.LOD2).Legs

// A walking, turning unit's feet stay where they are on the ground while they
// are down, and four or more of the six always are.
func TestSpiderFeetStayPut(t *testing.T) {
	const r, dt = 20.0, 1.0 / 120
	for _, c := range []struct{ speed, turn float64 }{{13, 0}, {13, 0.4}, {13, -0.4}, {0, 1}, {6, 0.2}, {-13, 0}, {-8, -0.3}} {
		v := unitView{state: protocol.UnitState{Def: defs.BotTitan, Built: 1}, speed: math.Abs(c.speed), turn: c.turn, backward: c.speed < 0}
		v.info.Radius = r
		a := unitAnim{fired: longAgo, lost: longAgo}
		for range 1000 {
			a.step(&v, dt) // up to speed
		}
		x, z, yaw := 0.0, 0.0, 0.0 // the body on flat ground, radii
		var was [lookgen.NumLegs]mathx.Vec3
		var down [lookgen.NumLegs]bool
		steps := 0
		for range 1200 {
			a.step(&v, dt)
			yaw += c.turn * dt
			s, co := math.Sincos(yaw)
			x, z = x+s*c.speed/r*dt, z+co*c.speed/r*dt
			g := gaitOf(animInput{speed: a.ahead, turn: a.turn, walk: a.walk, fired: a.fired}, r)
			standing := 0
			for i, p := range spiderLegs.Foot {
				off, air := g.step(i, p)
				p = p.Add(off)
				at := mathx.V3(x+p.X*co+p.Z*s, 0, z-p.X*s+p.Z*co)
				if air == 0 {
					standing++
					// Walking a bend is taken as a turn and a straight line.
					if d := at.Dist(was[i]) / dt; down[i] && d > 0.04+0.2*math.Abs(c.turn*c.speed)/r {
						t.Fatalf("speed %v turn %v: foot %d slides at %.3f radii/s", c.speed, c.turn, i, d)
					}
				} else if down[i] {
					steps++
				}
				was[i], down[i] = at, air == 0
			}
			if standing < lookgen.NumLegs-2 {
				t.Fatalf("speed %v turn %v: %d feet down", c.speed, c.turn, standing)
			}
		}
		if steps < 20 {
			t.Errorf("speed %v turn %v: %d steps in 10 s", c.speed, c.turn, steps)
		}
	}
	if off, air := (&gait{cycle: 0.8}).step(0, spiderLegs.Foot[0]); off != (mathx.Vec3{}) || air != 0 {
		t.Errorf("standing still, foot at %v, %v up", off, air)
	}
}

// On a slope and on a small moon every foot is on the ground and every leg in
// one piece, mid-stride too.
func TestSpiderFeetOnTheGround(t *testing.T) {
	l := spiderLegs
	const r = 20.0
	up := mathx.V3(0, 1, 0)
	slope := mathx.V3(0.25, 1, -0.1).Norm()
	base := up.Scale(150)
	hill := func(dir mathx.Vec3, _ *int32) (mathx.Vec3, mathx.Vec3, bool) {
		return dir.Scale(base.Dot(slope) / dir.Dot(slope)), slope, true
	}
	frame := modelFrame(mathx.Vec3{}, up, mathx.V3(0.6, 0, 0.8), r, 1)
	for name, at := range map[string]spiderPlace{
		"flat":  {frame: frame},
		"moon":  {frame: frame, local: base},
		"slope": {frame: frame, local: base, at: hill, hint: new(int32)},
		"far":   {frame: frame, local: base, at: hill, hint: new(int32)},
	} {
		if name == "far" {
			at.smooth()
		}
		for k := range 40 {
			g := gaitOf(animInput{speed: 13, turn: 0.3, walk: float64(k) / 40, fired: float64(k) * 0.05, rear: float64(k%5) / 4}, r)
			var st spiderStance
			st.stand(l, g, g.body(mathx.V3(0, 1, 0)), &at)
			for i := range lookgen.NumLegs {
				limb, calf, claw := st.part[0][i], st.part[1][i], st.part[2][i]
				atLimb, atCalf, atClaw := l.Rest(1) // where the model's one leg is
				if d := limb.apply(affine(atLimb).apply(mathx.V3(0, 0, l.Thigh))).Dist(calf.apply(atCalf.T)); d > 1e-9 {
					t.Fatalf("%s: leg %d is apart at the knee by %v", name, i, d)
				}
				if d := calf.apply(affine(atCalf).apply(mathx.V3(0, -l.Shin, 0))).Dist(claw.apply(atClaw.T)); d > 1e-9 {
					t.Fatalf("%s: leg %d is apart at the ankle by %v", name, i, d)
				}
				if calf.apply(atCalf.T).Y < 0.9 && name == "flat" {
					t.Errorf("%s: knee %d at %.2f", name, i, calf.apply(atCalf.T).Y)
				}
				front := i%(lookgen.NumLegs/2) == 0
				if _, air := g.step(i, l.Foot[i]); air > 0 || front && g.rear > 0 {
					continue
				}
				sole := claw.apply(l.Foot[1])
				h := 0.0
				switch name {
				case "moon": // the ground falls away from under it
					p := frame.apply(sole).Add(base)
					h = p.Len() - base.Len()
				case "slope", "far":
					h = frame.apply(sole).Dot(slope)
				default:
					h = sole.Y * r
				}
				if math.Abs(h) > 0.3 { // world units; the claws are 3.6 high
					t.Errorf("%s: foot %d is %.2f off the ground", name, i, h)
				}
			}
		}
	}
}

// The front feet are up when the next stomp comes, and down as it lands.
func TestSpiderStomp(t *testing.T) {
	if got := defs.Get(defs.BotTitan).Weapon.Reload; got != stompEvery {
		t.Errorf("the legs go by %v s between stomps, it is %v", float64(stompEvery), got)
	}
	for id := range sixLegged {
		if m := lookgen.All[string(id)](lookgen.LOD2); m.Legs == nil {
			t.Errorf("%s has no six legs", id)
		}
	}
	const dt = 1.0 / 60
	v := unitView{state: protocol.UnitState{Def: defs.BotTitan, Built: 1, WeaponTarget: 7}}
	a := unitAnim{}
	for a.fired < stompEvery-dt {
		a.fired += dt
		a.stepRear(&v, dt)
	}
	if a.rear < 0.95 {
		t.Errorf("front legs %.2f up when the stomp is due", a.rear)
	}
	a.fired = 0
	for a.fired < stompLand {
		a.fired += dt
		a.stepRear(&v, dt)
	}
	if a.rear > 0.01 {
		t.Errorf("front legs %.2f up as the stomp lands", a.rear)
	}
	if s := stompSinkAt(stompLand); math.Abs(s-stompSink) > 1e-9 {
		t.Errorf("the body has sunk %v then", s)
	}
	v.state.WeaponTarget = 0
	a.fired = stompEvery - 0.1
	a.stepRear(&v, dt)
	if a.rear > 0 {
		t.Error("it rears with nothing to stomp on")
	}
}

func BenchmarkSpiderStand(b *testing.B) {
	at := spiderPlace{frame: modelFrame(mathx.Vec3{}, mathx.V3(0, 1, 0), mathx.V3(0, 0, 1), 20, 1), local: mathx.V3(0, 500, 0)}
	g := gaitOf(animInput{speed: 13, walk: 0.3, fired: longAgo}, 20)
	var st spiderStance
	for b.Loop() {
		st.stand(spiderLegs, g, identity, &at)
	}
}

// A unit that is pushed back and forth while it turns doesn't throw its feet
// about.
func TestSpiderPushedAround(t *testing.T) {
	const r, dt = 20.0, 1.0 / 60
	v := unitView{state: protocol.UnitState{Def: defs.BotTitan, Built: 1}, speed: 5, turn: 1}
	v.info.Radius = r
	a := unitAnim{fired: longAgo, lost: longAgo}
	var was [lookgen.NumLegs]mathx.Vec3
	for k := range 600 {
		v.backward = k/7%2 == 0
		a.step(&v, dt)
		g := gaitOf(animInput{speed: a.ahead, turn: a.turn, walk: a.walk, fired: a.fired}, r)
		for i, p := range spiderLegs.Foot {
			off, _ := g.step(i, p)
			if d := off.Dist(was[i]); k > 60 && d > 0.12 {
				t.Fatalf("frame %d: foot %d jumps %.2f radii", k, i, d)
			}
			was[i] = off
		}
	}
}

// What a building site shows up to some height is measured on the model as it
// is kept, so its one leg must stand on the ground there.
func TestSpiderLegKeptUpright(t *testing.T) {
	m := lookgen.Colossus(lookgen.LOD1)
	for g, want := range map[lookgen.Group][2]float64{lookgen.Limb: {0.7, 1.5}, lookgen.Calf: {0.1, 1.5}, lookgen.Claw: {-0.02, 0.3}} {
		for _, p := range m.Groups[g].V {
			if p.P.Y < want[0] || p.P.Y > want[1] {
				t.Fatalf("group %d has a corner at height %.2f, want within %v", g, p.P.Y, want)
			}
		}
	}
}

// The legs step one after another, not in sets, and neighbors keep clear of each
// other all the while.
func TestSpiderStepsStaggered(t *testing.T) {
	const r = 23.0
	var began []int
	var up [lookgen.NumLegs]bool
	for k := range 1200 { // one step of each leg, after one to start from
		g := gaitOf(animInput{speed: 11, walk: math.Mod(float64(k)/600/spiderSteps, 1), fired: longAgo}, r)
		var at [lookgen.NumLegs]mathx.Vec3
		for i, p := range spiderLegs.Foot {
			off, air := g.step(i, p)
			at[i] = p.Add(off)
			if air > 0 && !up[i] && k >= 600 {
				began = append(began, k-600)
			}
			up[i] = air > 0
		}
		for _, n := range [][2]int{{0, 1}, {1, 2}, {3, 4}, {4, 5}} {
			if d := math.Hypot(at[n[0]].X-at[n[1]].X, at[n[0]].Z-at[n[1]].Z); d < 0.6 {
				t.Fatalf("feet %v are %.2f radii apart", n, d)
			}
		}
	}
	if len(began) != lookgen.NumLegs {
		t.Fatalf("%d steps begun in one round", len(began))
	}
	for i, k := range began {
		if next := began[(i+1)%len(began)]; (next-k+600)%600 < 90 {
			t.Errorf("steps begin %d and %d hundredths of a round in", k/6, next/6)
		}
	}
}
