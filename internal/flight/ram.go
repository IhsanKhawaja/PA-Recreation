package flight

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Ram is the way of a body whose engines push it into another one. It follows from when it
// set off and from where its old orbit and the other body are, and from nothing that happened
// on the way, so that everybody who knows those can tell where it is at any time.
//
// It sets off slowly and gets faster all the way, goes around the sun the way a comet does, never
// through it, and comes down straight on the place that it is to hit, or as near to that as it gets. It turns until its engines are
// behind it, and keeps them there.
type Ram struct {
	Start, End uint64     // ticks
	Dir        mathx.Vec3 // from the other one's middle to where it hits it
	Touch      float64    // how far apart their middles are then
	Sun        bool       // there is one, in the middle of the system
	Turn       float64    // the way around it at the start, radians
	Via        mathx.Vec3 // the direction, from the other one, that it passes on the way around to Dir
	Aside      mathx.Vec3 // how far it swings out at first, around the planet that it circled ...
	Over       float64    // ... over so much of its way
	Pace       []float64  // what of its course is behind it once every 1/paces of the length is; nobody writes to it

	// Which way the engines push it, a direction on it that looks away from them, and how it was turned when
	// they were lit. None: it doesn't turn.
	Push mathx.Vec3
	Face mathx.Quat
}

// paces is into how many pieces a way is cut to measure how long it is.
const paces = 128

// reach is how far around the other body it can come down, from the side that it comes from, radians. To
// hit it farther behind it would have to turn around when it is the fastest.
const reach = 1.1

// NewRam is the way from a body at from to one at to, from tick start on, at rate ticks a second. rate 0:
// it is there already.
func NewRam(start uint64, rate float64, from, to, dir mathx.Vec3, touch float64, sun bool) Ram {
	r := Ram{Start: start, End: start, Dir: dir.Norm(), Touch: touch, Sun: sun}
	r.Turn = wrap(azimuth(to) - azimuth(from))
	came := r.over(from, to, 0.85).Sub(to).Norm() // from the side that it will come from, around the sun
	if a := came.AngleTo(r.Dir); a > reach {
		if came.Dot(r.Dir) < -0.999 { // right behind it
			r.Dir = came.AnyPerp()
		}
		r.Dir = came.Slerp(r.Dir, reach/came.AngleTo(r.Dir)).Norm()
	}
	r.Via = came.Add(r.Dir).Norm()
	if rate > 0 {
		r.End += ramTicks(r.way(from, to), rate)
		r = r.paced(from, to)
	}
	return r
}

// paced is r with the length of its course measured, so that it can go along it at the speed that it is to have.
func (r Ram) paced(from, to mathx.Vec3) Ram {
	const fine = 4 * paces
	var far [fine + 1]float64
	last := r.at(from, to, 0)
	for k := 1; k <= fine; k++ {
		p := r.at(from, to, float64(k)/fine)
		far[k] = far[k-1] + p.Dist(last)
		last = p
	}
	r.Pace = make([]float64, paces-1)
	k := 1
	for i := range r.Pace {
		want := float64(far[fine] * float64(i+1) / paces)
		for k < fine && far[k] < want {
			k++
		}
		step := far[k] - far[k-1]
		r.Pace[i] = (float64(k-1) + float64((want-far[k-1])/math.Max(step, 1e-9))) / fine
	}
	return r
}

// along is what of its course is behind it once that much of its length is, both 0..1.
func (r Ram) along(far float64) float64 {
	if len(r.Pace) != paces-1 {
		return far
	}
	point := func(i int) float64 {
		switch {
		case i < 0:
			return -r.Pace[0]
		case i == 0:
			return 0
		case i == paces:
			return 1
		case i > paces:
			return 2 - r.Pace[paces-2]
		}
		return r.Pace[i-1]
	}
	x := float64(mathx.Clamp(far, 0, 1) * paces)
	i := min(int(x), paces-1)
	u := x - float64(i)
	a, b, c, d := point(i-1), point(i), point(i+1), point(i+2)
	u2 := float64(u * u)
	u3 := float64(u2 * u)
	return float64((float64(2*b) + float64((c-a)*u) + float64((float64(2*a)-float64(5*b)+float64(4*c)-d)*u2) + float64((float64(3*b)-a-float64(3*c)+d)*u3)) * 0.5)
}

// Around is r for a moon whose planet is at planet: if that is in the way, r swings out so far that
// their middles stay room apart.
func (r Ram) Around(from, to, planet mathx.Vec3, room float64) Ram {
	all := from.Dist(to)
	r.Over = math.Min(float64(4*from.Dist(planet)), float64(0.7*all))
	if r.Over < 1 {
		return r
	}
	room = math.Min(room, float64(0.95*from.Dist(planet)))
	const looks = 400
	for range 6 {
		least, at, out := math.Inf(1), from, 0.0
		for k := 1; k <= looks; k++ {
			s := float64(k) / looks
			p, h := r.at(from, to, s), r.swing(float64(all*s))
			if h == 0 && p.Dist(from) > r.Over {
				break
			}
			if d := p.Dist(planet); d < least && h > 0.05 {
				least, at, out = d, p, h
			}
		}
		if least >= room {
			break
		}
		ahead := to.Sub(from).Norm()
		side := at.Sub(planet).ProjectOnPlane(ahead)
		if side.Len() < float64(0.05*room) { // right through the middle: over it
			side = mathx.V3(0, 1, 0).ProjectOnPlane(ahead)
		}
		r.Aside = r.Aside.Add(side.Norm().Scale(float64(1.05*(room-least)) / out))
	}
	return r.paced(from, to)
}

// swing is how much of Aside there is after that much way: none at the start, and none in the end.
func (r Ram) swing(way float64) float64 {
	if r.Over <= 0 || way >= r.Over {
		return 0
	}
	u := way / r.Over
	return float64(16 * float64(u*u) * float64((1-u)*(1-u)))
}

// ramTicks is how long a body takes for that much way. Flights in Titans were measured at 9 seconds from
// one body to the next and 25 across a system, and players say that none takes longer than a minute.
func ramTicks(way, rate float64) uint64 {
	return uint64(math.Round(float64(mathx.Clamp(10+way/1200, 12, 55) * rate)))
}

// way is about how far it is from from to to, around the sun.
func (r Ram) way(from, to mathx.Vec3) float64 {
	a, b := flat(from), flat(to)
	if !r.Sun || a < 1 || b < 1 {
		return from.Dist(to)
	}
	return math.Max(from.Dist(to), math.Sqrt(float64((a-b)*(a-b))+float64(float64(float64(r.Turn*r.Turn)*(a+b))*(a+b))/4))
}

// Done is how much of its time has gone at a tick and a part of one, 0..1.
func (r Ram) Done(tick float64) float64 {
	if r.End <= r.Start {
		return 1
	}
	return mathx.Clamp((tick-float64(r.Start))/float64(r.End-r.Start), 0, 1)
}

// At is where it is once done of its time has gone, when its old orbit would have it at from and
// the other body is at to.
func (r Ram) At(from, to mathx.Vec3, done float64) mathx.Vec3 {
	return r.at(from, to, r.along(gone(done)))
}

// at is where it is once s of its course is behind it.
func (r Ram) at(from, to mathx.Vec3, s float64) mathx.Vec3 {
	all := from.Dist(to)
	if all <= r.Touch {
		return to.Add(r.Dir.Scale(r.Touch))
	}
	rel := r.over(from, to, s).Sub(to)
	if r.Aside != (mathx.Vec3{}) {
		rel = rel.Add(r.Aside.Scale(r.swing(float64(all * s))))
	}
	// In the last part of it it turns into a straight line that comes down on Dir, past the other body where
	// it is to hit the far side.
	last := float64(0.8*all) / (all + float64(20*r.Touch))
	if x := (s - last) / (1 - last); x > 0 {
		w := float64(float64(float64(x*x)*x) * (10 - float64(x*(15-float64(6*x)))))
		c := r.Via.Dot(r.Dir)
		past := float64(float64(8*r.Touch) * (1 - float64(c*c)))
		rel = rel.Scale(1 - w).Add(r.Dir.Scale(float64(float64(1.2*all) * (1 - s) * w))).Add(r.Via.Scale(float64(past * w * (1 - w))))
	}
	d := rel.Len()
	dir := r.Dir
	if d > 1e-6 {
		dir = rel.Norm()
	}
	return to.Add(dir.Scale(r.Touch + float64(d*(1-r.Touch/all))))
}

// gone is how much of its way is behind it once done of its time has gone: the engines push harder and harder, and
// it is two and a half times as fast in the end as on average.
func gone(done float64) float64 {
	return float64(float64(done*done) * (0.5 + float64(0.5*done)))
}

// Facing is how it is turned once done of its time has gone: from how it was to where its engines are behind it,
// and then along with every bend of its way. moves is how it moves just now, seen from the other one: what is left of its
// old orbit is in that too.
func (r Ram) Facing(from, to mathx.Vec3, done float64, moves mathx.Vec3) mathx.Quat {
	if r.Push == (mathx.Vec3{}) || from.Dist(to) <= r.Touch {
		return r.Face
	}
	const eps = 1.0 / 2048
	ahead := func(s float64) mathx.Vec3 {
		s = mathx.Clamp(s, eps, 1-eps)
		return r.at(from, to, s+eps).Sub(r.at(from, to, s-eps)).Norm()
	}
	s, was := r.along(gone(done)), ahead(0)
	face := mathx.Arc(r.Face.Turn(r.Push), was).Mul(r.Face)
	for k := 1; k < bends && float64(k)/bends < s; k++ {
		now := ahead(float64(k) / bends)
		face, was = mathx.Arc(was, now).Mul(face), now
	}
	now := ahead(s)
	face, was = mathx.Arc(was, now).Mul(face), now
	if moves.Len() > 1e-6 {
		face = mathx.Arc(was, moves.Norm()).Mul(face)
	}
	// It swings around first.
	all := float64(r.End - r.Start)
	x := mathx.Clamp(done/math.Max(turnPart, turnLeast/math.Max(all, 1)), 0, 1)
	return r.Face.To(face, float64(float64(x*x)*(3-float64(2*x))))
}

// bends is how often its way is looked at to follow how it bends.
const bends = 32

// The part of its time that a body takes to turn its engines behind it, and the fewest ticks.
const (
	turnPart  = 0.12
	turnLeast = 50
)

// lift is how high above the other orbits it goes, at most.
const lift = 2600

// Clear is how far from its planet a moon that is sent off keeps, both measured from their skies.
const Clear = 250

// over is s of the way, above what circles the sun in between.
func (r Ram) over(from, to mathx.Vec3, s float64) mathx.Vec3 {
	p := r.across(from, to, s)
	if r.Sun {
		p.Y += float64(math.Min(float64(0.07*r.way(from, to)), lift) * float64(16*float64(s*s)*float64((1-s)*(1-s))))
	}
	return p
}

// across is s of the way from from to to, around the sun where there is one.
func (r Ram) across(from, to mathx.Vec3, s float64) mathx.Vec3 {
	a, b := flat(from), flat(to)
	if !r.Sun || a < 1 || b < 1 {
		return from.Lerp(to, s)
	}
	turn := r.Turn + wrap(azimuth(to)-azimuth(from)-r.Turn) // on the side on which it set off
	at, far := azimuth(from)+float64(turn*s), a+float64((b-a)*s)
	return mathx.V3(float64(far*mathx.Sin(at)), from.Y+float64((to.Y-from.Y)*s), float64(far*mathx.Cos(at)))
}

func azimuth(p mathx.Vec3) float64 { return mathx.Atan2(p.X, p.Z) }

func flat(p mathx.Vec3) float64 { return math.Sqrt(float64(p.X*p.X) + float64(p.Z*p.Z)) }

// wrap is an angle between -pi and pi.
func wrap(a float64) float64 { return a - float64(2*math.Pi*math.Round(a/(2*math.Pi))) }

// Ease is the time that an orbit still goes on for, sec seconds after the engines have begun: at
// first as it did, and then it comes to a stop, for the body has left it.
func Ease(sec float64) float64 { return sec / (1 + sec/easeFor) }

const easeFor = 4

// Circle is the orbit of something that moves at vel around center, from where it is now: what a
// snapshot tells of an orbit is enough to go on with it.
type Circle struct {
	rel, side mathx.Vec3
	rate      float64 // radians a second
}

// NewCircle is the orbit of a body at rel from what it circles, and moving at vel against that.
func NewCircle(rel, vel mathx.Vec3) Circle {
	r, v := rel.Len(), vel.Len()
	if r < 1e-9 || v < 1e-9 {
		return Circle{rel: rel}
	}
	return Circle{rel, vel.Scale(r / v), v / r}
}

// In is where it is that many seconds later, and how fast it moves, both against what it circles.
func (c Circle) In(sec float64) (rel, vel mathx.Vec3) {
	if c.rate == 0 {
		return c.rel, mathx.Vec3{}
	}
	cos, sin := mathx.Cos(float64(c.rate*sec)), mathx.Sin(float64(c.rate*sec))
	return c.rel.Scale(cos).Add(c.side.Scale(sin)), c.side.Scale(float64(cos * c.rate)).Sub(c.rel.Scale(float64(sin * c.rate)))
}
