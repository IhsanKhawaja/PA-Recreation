package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Six-legged units. Their legs step one after another, one or two in the air at
// a time, and a foot that is down stays where it is on the ground while the body
// moves over it, also when the unit turns. The detailed models bend each leg to
// where its foot is (lookgen.Legs), on the ground as it is drawn; the Classic
// ones only move their legs as they are.

// sixLegged are the units that walk like this.
var sixLegged = map[protocol.DefID]bool{"titan_bot": true}

const (
	spiderSteps  = 3    // times each leg steps in one walk cycle (strideRadii)
	spiderDown   = 0.72 // part of a step's time its foot is on the ground
	spiderLift   = 0.28 // how high a foot is raised, radii
	spiderSpeed  = 0.15 // speed (radii/s) from which steps are full size
	stompEvery   = 5.0  // seconds between the Colossus's stomps (sim/defs)
	stompRear    = 0.8  // seconds the front legs take to go up before the next one
	stompLand    = 0.1  // seconds from the shot until it lands, and the feet with it
	stompSink    = 0.2  // how far the body drops into its legs then, radii
	stompRearing = 0.5  // how high the front feet go, radii
)

// spiderTurn is when each leg (as in lookgen.Legs) takes its step, as a part of
// a step's time: a wave runs down each side from front to back, the sides half a
// step apart, so that the legs go one after another and never bump.
var spiderTurn = [lookgen.NumLegs]float64{0, 2.0 / 6, 4.0 / 6, 3.0 / 6, 5.0 / 6, 1.0 / 6}

// spiderGroups are the Classic model's legs in the same order.
var spiderGroups = [lookgen.NumLegs]partGroup{grpLegR, grpLegRM, grpLegRB, grpLegL, grpLegLM, grpLegLB}

// gait is what a six-legged unit's legs are doing.
type gait struct {
	cycle      float64 // steps taken; whole numbers don't matter
	amount     float64 // 0 standing .. 1 full steps
	ahead      float64 // how far the body moves in one step's time, radii
	turn       float64 // and how far it turns, radians, + = right
	rear, sink float64 // the stomp: front legs up, body down
}

// gaitOf is the gait of a unit of radius r.
func gaitOf(in animInput, r float64) gait {
	g := gait{cycle: in.walk * spiderSteps, rear: in.rear, sink: stompSinkAt(in.fired)}
	pace := math.Abs(in.speed)/r + math.Abs(in.turn) // as stepSix counts it
	if pace < 1e-3 {
		return g
	}
	f := mathx.Clamp(pace/spiderSpeed, 0, 1)
	g.amount = f * f * (3 - 2*f)
	perStep := 1 / (math.Min(pace/strideRadii, maxWalkHz) * spiderSteps) // seconds
	g.ahead, g.turn = in.speed/r*perStep, in.turn*perStep
	return g
}

// stompSinkAt is how deep the body sits in its legs, radii, since seconds
// after a stomp.
func stompSinkAt(since float64) float64 {
	switch {
	case since < 0 || since > 2.5:
		return 0
	case since < stompLand:
		k := since / stompLand
		return stompSink * k * k
	}
	t := since - stompLand
	return stompSink * math.Exp(-2.8*t) * math.Cos(4.5*t)
}

// stepSix is step for a six-legged unit that moves at speed: how much of a walk
// cycle dt is. The cycle always runs forward, and the feet step back when the
// unit does, so that nothing jumps if it is pushed around.
func (a *unitAnim) stepSix(v *unitView, speed, dt float64) float64 {
	if v.backward {
		speed = -speed
	}
	a.ahead = smooth(a.ahead, speed, dt, speedTau)
	a.stepRear(v, dt)
	r := max(v.info.Radius, 1)
	return walkCycles(math.Abs(a.ahead)+math.Abs(a.turn)*r, r, dt) // they step round to turn, too
}

// stepRear raises the front legs when the next stomp is due and there is
// something to stomp on, and drops them when it comes.
func (a *unitAnim) stepRear(v *unitView, dt float64) {
	due := a.fired > stompEvery-stompRear && a.fired < stompEvery+0.4
	if due && v.state.WeaponTarget != 0 && v.state.Built >= 1 {
		a.rear = math.Min(a.rear+dt/stompRear, 1)
		return
	}
	a.rear = math.Max(a.rear-dt/stompLand, 0)
}

// body is the transform of the hull, which tips about pivot.
func (g *gait) body(pivot mathx.Vec3) affine {
	s, c := math.Sincos(2 * math.Pi * g.cycle)
	up := 0.012*g.amount*(2*s*s-1) + 0.05*ease(g.rear) - g.sink
	roll := rotateAbout(pivot, mathx.V3(0, 0, 1), 0.014*g.amount*c)
	pitch := rotateAbout(pivot, mathx.V3(1, 0, 0), 0.008*g.amount*s+0.35*g.sink-0.15*ease(g.rear))
	return translate(mathx.V3(0, up, 0)).then(roll).then(pitch)
}

// step is where the foot of leg i (as in lookgen.Legs) is compared to its rest
// place p in the unit frame, and how far it is off the ground, 0..1.
func (g *gait) step(i int, p mathx.Vec3) (off mathx.Vec3, air float64) {
	at := g.cycle - spiderTurn[i]
	at -= math.Floor(at)
	// Where p's ground is when the body still has part u of a step's way to go
	// to stand right over it.
	past := func(u float64) mathx.Vec3 {
		u *= spiderDown * g.amount
		s, c := math.Sincos(g.turn * u)
		return mathx.V3(p.X*c+p.Z*s-p.X, 0, p.Z*c-p.X*s-p.Z+g.ahead*u)
	}
	if at < spiderDown {
		return past(0.5 - at/spiderDown), 0
	}
	k := (at - spiderDown) / (1 - spiderDown)
	off = past(ease(k) - 0.5)
	air = math.Sin(math.Pi*k) * g.amount
	off.Y = spiderLift * air
	return off, air
}

// spiderStance is one unit's legs this frame, in the unit frame: what moves the
// model's one leg to each of the six places.
type spiderStance struct {
	body affine
	part [lookgen.Claw - lookgen.Limb + 1][lookgen.NumLegs]affine
}

// surfaceNearFunc finds the ground's point and normal from the planet's
// middle along dir; hint speeds up lookups close together.
type surfaceNearFunc func(dir mathx.Vec3, hint *int32) (mathx.Vec3, mathx.Vec3, bool)

// spiderPlace is where a unit stands: its frame, the ground under it from the
// planet's middle, and the planet's surface (nil: a smooth ball; local zero:
// flat).
type spiderPlace struct {
	frame affine
	local mathx.Vec3
	at    surfaceNearFunc
	hint  *int32
	even  bool // set by smooth: the ground is a plane, this high under the unit
	base  float64
	slope mathx.Vec3
}

// smooth looks the ground up at three points around the unit and takes it to be
// a plane through them: for one so far away that nobody sees each foot, as
// thousands may be.
func (s *spiderPlace) smooth() {
	if s.at == nil {
		return
	}
	const side = 0.866 // the points are 1 radius out, a third of a turn apart
	h0, _ := s.ground(mathx.V3(0, 0, 1))
	h1, _ := s.ground(mathx.V3(side, 0, -0.5))
	h2, _ := s.ground(mathx.V3(-side, 0, -0.5))
	s.even, s.base = true, (h0+h1+h2)/3
	s.slope = mathx.V3((h1-h2)/(2*side), 0, (h0-(h1+h2)/2)/1.5)
}

// ground is how far the ground at (p.X, p.Z) lies above the unit's own
// footing, and which way is up there, in the unit frame.
func (s *spiderPlace) ground(p mathx.Vec3) (float64, mathx.Vec3) {
	up := mathx.V3(0, 1, 0)
	if s.even {
		return s.base + s.slope.X*p.X + s.slope.Z*p.Z, up.Sub(s.slope).Norm()
	}
	size := s.frame.Y.Len()
	R := s.local.Len()
	if R < 1 {
		return 0, up
	}
	flat := s.frame.applyDir(mathx.V3(p.X, 0, p.Z))
	if s.at != nil {
		if q, n, ok := s.at(s.local.Add(flat).Norm(), s.hint); ok {
			d := q.Sub(s.local)
			k := 1 / (size * size)
			return d.Dot(s.frame.Y) * k, mathx.V3(n.Dot(s.frame.X), n.Dot(s.frame.Y), n.Dot(s.frame.Z)).Norm()
		}
	}
	return -flat.LenSq() / (2 * R * size), up.Add(mathx.V3(p.X, 0, p.Z).Scale(size / R)).Norm()
}

// stand works out where every part of the six legs is: feet on the ground,
// hips on the hull, which leans halfway with the ground.
func (st *spiderStance) stand(l *lookgen.Legs, g gait, hull affine, at *spiderPlace) {
	var foot, normal [lookgen.NumLegs]mathx.Vec3
	var mean, tx, tz, xx, zz float64
	for i := range foot {
		off, air := g.step(i, l.Foot[i])
		p := l.Foot[i].Add(off)
		h, n := at.ground(p)
		mean += h / lookgen.NumLegs
		tx, tz = tx+p.X*h, tz+p.Z*h
		xx, zz = xx+p.X*p.X, zz+p.Z*p.Z
		p.Y = h + off.Y
		normal[i] = n
		if front := i == 0 || i == lookgen.NumLegs/2; front && g.rear > 0 {
			k := ease(g.rear)
			p.Y += stompRearing * k
			p.Z += 0.1 * k
			air = max(air, k)
		}
		if air > 0 { // toes hang a little
			normal[i] = n.Add(mathx.V3(p.X, 0, p.Z).Scale(0.35 * air)).Norm()
		}
		foot[i] = p
	}
	const lean = 0.5
	st.body = translate(mathx.V3(0, lean*mean, 0)).
		then(rotateAbout(mathx.Vec3{}, mathx.V3(1, 0, 0), -lean*math.Atan(tz/zz))).
		then(rotateAbout(mathx.Vec3{}, mathx.V3(0, 0, 1), lean*math.Atan(tx/xx))).then(hull)
	b := st.body // a rotation and a shift, so its way back is
	back := func(p mathx.Vec3) mathx.Vec3 {
		p = p.Sub(b.T)
		return mathx.V3(p.Dot(b.X), p.Dot(b.Y), p.Dot(b.Z))
	}
	toLimb, toCalf, toClaw := l.Copies()
	for i := range foot {
		ankle := foot[i].Add(normal[i].Scale(l.Height))
		limb, calf, claw := l.Bend(i, back(ankle))
		st.part[0][i] = b.then(affine(limb)).then(affine(toLimb))
		st.part[1][i] = b.then(affine(calf)).then(affine(toCalf))
		// The claw lies on the ground, whatever the leg does.
		c := affine{T: b.apply(claw.T), Y: normal[i]}
		c.X = c.Y.Cross(b.applyDir(claw.Z)).Norm()
		c.Z = c.X.Cross(c.Y)
		st.part[2][i] = c.then(affine(toClaw))
	}
}
