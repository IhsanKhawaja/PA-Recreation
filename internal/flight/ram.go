package flight

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Ram is the way of a body whose engines push it into another one. It follows from when it
// set off and from where its old orbit and the other body are, and from nothing that happened
// on the way, so that everybody who knows those can tell where it is at any time.
//
// It leaves its orbit slowly, goes around the sun the way a comet does, never through
// it, and comes down straight on the place that it is to hit.
type Ram struct {
	Start, End uint64     // ticks
	Dir        mathx.Vec3 // from the other one's middle to where it hits it
	Touch      float64    // how far apart their middles are then
	Sun        bool       // there is one, in the middle of the system
	Turn       float64    // the way around it at the start, radians
	Via        mathx.Vec3 // the direction, from the other one, that it passes on the way around to Dir
	Aside      mathx.Vec3 // how far it swings out at first, around the planet that it circled ...
	Over       float64    // ... over so much of its way
}

// NewRam is the way from a body at from to one at to, from tick start on, at rate ticks a second. rate 0:
// it is there already.
func NewRam(start uint64, rate float64, from, to, dir mathx.Vec3, touch float64, sun bool) Ram {
	r := Ram{Start: start, End: start, Dir: dir.Norm(), Touch: touch, Sun: sun}
	r.Turn = wrap(azimuth(to) - azimuth(from))
	came := r.over(from, to, 0.85).Sub(to).Norm()                // from the side that it will come from, around the sun
	if r.Via = came.Add(r.Dir).Norm(); came.Dot(r.Dir) < -0.95 { // right behind it: to one side or the other
		if r.Via = came.ProjectOnPlane(r.Dir); r.Via.Len() < 1e-3 {
			r.Via = r.Dir.AnyPerp()
		}
		r.Via = r.Via.Norm()
	}
	if rate > 0 {
		r.End += ramTicks(r.way(from, to), rate)
	}
	return r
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
			p, h := r.out(from, to, float64(k)/looks)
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
	return r
}

// out is where r is once done of its time has gone, and how much of Aside is in that, 0..1.
func (r Ram) out(from, to mathx.Vec3, done float64) (mathx.Vec3, float64) {
	return r.At(from, to, done), r.swing(float64(from.Dist(to) * r.gone(from.Dist(to), done)))
}

// swing is how much of Aside there is after that much way: none at the start, and none in the end.
func (r Ram) swing(way float64) float64 {
	if r.Over <= 0 || way >= r.Over {
		return 0
	}
	u := way / r.Over
	return float64(16 * float64(u*u) * float64((1-u)*(1-u)))
}

// ramTicks is how long a body takes for that much way: little more than half a minute for a moon that falls
// on its own planet, one to two and a half around the sun.
func ramTicks(way, rate float64) uint64 {
	return uint64(math.Round(float64(mathx.Clamp(27+way/400, 32, 165) * rate)))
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
	all := from.Dist(to)
	if all <= r.Touch {
		return to.Add(r.Dir.Scale(r.Touch))
	}
	s := r.gone(all, done)
	rel := r.over(from, to, s).Sub(to)
	if r.Aside != (mathx.Vec3{}) {
		rel = rel.Add(r.Aside.Scale(r.swing(float64(all * s))))
	}
	// In the last part of it it turns into a straight line that comes down on Dir, past the other body where
	// it is to hit the far side.
	last := float64(0.8*all) / (all + float64(10*r.Touch))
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

// gone is how much of its way is behind it once done of its time has gone. It takes a while to get going,
// and then a moon falls faster and faster, nearly three times as fast in the end as on average. What comes from
// far away is fast enough before.
func (r Ram) gone(all, done float64) float64 {
	even := 0.25 + 0.85*all/(all+float64(20*r.Touch))
	return float64(float64(done*done) * (even + float64((1-even)*done)))
}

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

const easeFor = 15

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
