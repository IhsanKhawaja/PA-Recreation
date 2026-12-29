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
	stompEvery   = 5.0 // seconds between the Colossus's stomps (sim/defs)
	stompRear    = 0.8 // seconds the front legs take to go up before the next one
	stompLand    = 0.1 // seconds from the shot until it lands, and the feet with it
	stompSink    = 0.2 // how far the body drops into its legs then, radii
	stompRearing = 0.5 // how high the front feet go, radii

	spiderShift = 0.02                // how far the body leans off a leg in the air, radii
	spiderDip   = 0.7 * math.Pi / 180 // and tips toward it
	spiderBob   = 0.018               // and rises with it
)

// spiderStride is how the Colossus walks: one or two feet in the air at a time, a
// wave running down each side from front to back, the sides half a step apart, so
// that the legs go one after another and never bump.
var spiderStride = func() *stride {
	s := &stride{feet: lookgen.NumLegs, reach: 0.72, down: 0.72, quick: 1.6, settle: 0.4, lift: 0.28, slack: 0.06,
		when: [maxFeet]float64{0, 2.0 / 6, 4.0 / 6, 3.0 / 6, 5.0 / 6, 1.0 / 6}}
	s.home = lookgen.ColossusLegs().Foot
	return s
}()

// spiderGroups are the Classic model's legs in the same order.
var spiderGroups = [lookgen.NumLegs]partGroup{grpLegR, grpLegRM, grpLegRB, grpLegL, grpLegLM, grpLegLB}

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

// spiderBody is the transform of the hull, which tips about pivot: it leans over
// the legs that carry it.
func spiderBody(in *animInput, pivot mathx.Vec3) affine {
	var side, front, up float64
	if in.legs != nil {
		for i := range in.legs.now.n {
			f := &in.legs.now.feet[i]
			side += math.Copysign(f.air, spiderStride.home[i].X)
			front += f.air * spiderStride.home[i].Z
			up += f.air
		}
	}
	sink := stompSinkAt(in.fired)
	at := mathx.V3(-spiderShift*side, spiderBob*up+0.05*ease(in.rear)-sink, -spiderShift*front)
	roll := rotateAbout(pivot, mathx.V3(0, 0, 1), -spiderDip*side)
	pitch := rotateAbout(pivot, mathx.V3(1, 0, 0), spiderDip*front+0.35*sink-0.15*ease(in.rear))
	return translate(at).then(roll).then(pitch)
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

// stand works out where every part of the six legs is: feet where feet has them
// (nil: at rest, on the ground), hips on the hull, which leans halfway with the
// ground. rear is how far the front legs are up for a stomp, 0..1.
func (st *spiderStance) stand(l *lookgen.Legs, feet *stance, hull affine, rear float64, at *spiderPlace) {
	var foot, normal, toes [lookgen.NumLegs]mathx.Vec3
	var mean, tx, tz, xx, zz float64
	for i := range foot {
		out := l.Foot[i].Sub(l.Hip[i]) // which way its toes point at rest
		out.Y = 0
		p, n, air := l.Foot[i], mathx.Vec3{}, 0.0
		h := 0.0
		if feet != nil {
			f := &feet.feet[i]
			p, n, air = f.at, f.up, f.air
			h = p.Y - spiderStride.lift*air
			// A foot that is down keeps pointing where it did, however the leg over it swings.
			out = f.dir.Scale(out.Z).Add(mathx.V3(f.dir.Z, 0, -f.dir.X).Scale(out.X))
		} else {
			h, n = at.ground(p)
			p.Y = h
		}
		mean += h / lookgen.NumLegs
		tx, tz = tx+p.X*h, tz+p.Z*h
		xx, zz = xx+p.X*p.X, zz+p.Z*p.Z
		if front := i == 0 || i == lookgen.NumLegs/2; front && rear > 0 {
			k := ease(rear)
			p.Y += stompRearing * k
			p.Z += 0.1 * k
			air = max(air, k)
		}
		if air > 0 { // toes hang a little
			n = n.Add(mathx.V3(p.X, 0, p.Z).Scale(0.35 * air)).Norm()
		}
		foot[i], normal[i], toes[i] = p, n, out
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
		c.X = c.Y.Cross(toes[i]).Norm()
		c.Z = c.X.Cross(c.Y)
		st.part[2][i] = c.then(affine(toClaw))
	}
}
