package flight

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// From anywhere to any side of a body a ram sets off gently, never jumps, never goes through the sun or the
// body it is meant for, and ends where it was aimed.
func TestRam(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	some := func(r float64) mathx.Vec3 {
		return mathx.V3(rng.NormFloat64(), 0.1*rng.NormFloat64(), rng.NormFloat64()).Norm().Scale(r)
	}
	slow := 0.0
	for i := range 3000 {
		to := some(9000 + 28000*rng.Float64())
		from := some(9000 + 28000*rng.Float64())
		rel := some(1200 + 5000*rng.Float64())
		moon := i%3 == 0 // of to
		if moon {
			from = to.Add(rel)
		}
		dir := mathx.V3(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()).Norm()
		if i%7 == 0 {
			dir = to.Sub(from).Norm() // right behind it
		}
		touch := 300 + 500*rng.Float64()
		r := NewRam(0, 20, from, to, dir, touch, true)
		{
			want := dir
			dir = r.Dir
			if side := from.Sub(to); moon && side.AngleTo(want) < 0.9 && dir.Dist(want.Norm()) > 1e-6 {
				t.Fatalf("%d: it is to hit %v, not %v", i, dir, want)
			}
		}
		turn := func(p mathx.Vec3, k float64) mathx.Vec3 { // both go on around the sun meanwhile
			a := k * 2 * math.Pi / (3 * p.Len())
			c, s := math.Cos(a), math.Sin(a)
			return mathx.V3(p.X*c+p.Z*s, p.Y, p.Z*c-p.X*s)
		}
		n := int(r.End)
		last, lastStep := r.At(from, to, 0), 0.0
		was, top := from.Sub(to), 0.0
		if last.Dist(from) > 1e-6 {
			t.Fatalf("%d: it begins %v away from where it was", i, last.Dist(from))
		}
		for k := 1; k <= n; k++ {
			f, g := turn(from, float64(k)), turn(to, float64(k))
			if moon {
				f = g.Add(turn(rel, Ease(float64(k)/20)*20))
			}
			at := r.At(f, g, r.Done(float64(k)))
			step := at.Dist(last)
			if k > 1 && math.Abs(step-lastStep) > 0.15*lastStep+2 {
				t.Fatalf("%d: a step of %.1f after one of %.1f, %d of %d (from %v to %v, %v)", i, step, lastStep, k, n, from, to, dir)
			}
			// As fast as ever, seen from where it goes, and faster all the time.
			near := at.Sub(g).Dist(was)
			if was = at.Sub(g); near < top-0.03*top-1 {
				if top > 20 {
					slow = math.Max(slow, 1-near/top)
				}
				if near < 0.93*top-6 {
					t.Errorf("%d: %.1f a tick after %.1f, %d of %d (from %v to %v, %v, moon %v)", i, near, top, k, n, from, to, dir, moon)
				}
			}
			top = math.Max(top, near)
			if d := at.Dist(g); d < touch-1e-6 {
				t.Fatalf("%d: %.0f from the middle, and it is to stop at %.0f", i, d, touch)
			}
			if at.Len() < 3200 {
				t.Fatalf("%d: %.0f from the sun", i, at.Len())
			}
			last, lastStep = at, step
			if k == n && at.Dist(g.Add(dir.Scale(touch))) > 1e-6 {
				t.Fatalf("%d: it ends %.1f beside its aim", i, at.Dist(g.Add(dir.Scale(touch))))
			}
		}
	}
	t.Logf("at most %.1f%% slower than before", 100*slow)
}

// A moon that is sent elsewhere goes around its own planet, wherever that is, and as gently.
func TestRamAround(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	some := func(r float64) mathx.Vec3 {
		return mathx.V3(rng.NormFloat64(), 0.1*rng.NormFloat64(), rng.NormFloat64()).Norm().Scale(r)
	}
	for i := range 2000 {
		planet := some(10000 + 25000*rng.Float64())
		to := some(10000 + 25000*rng.Float64())
		if planet.Dist(to) < 7000 {
			continue
		}
		size := 400 + 300*rng.Float64()
		from := planet.Add(some(size + 800 + 2500*rng.Float64()))
		if i%2 == 0 { // right behind it
			from = planet.Add(planet.Sub(to).Norm().Scale(from.Dist(planet)))
		}
		r := NewRam(0, 20, from, to, mathx.V3(0, 1, 0), 700, true).Around(from, to, planet, size+Clear)
		last, lastStep, least := from, 0.0, math.Inf(1)
		for k := 1; k <= int(r.End); k++ {
			at := r.At(from, to, r.Done(float64(k)))
			step := at.Dist(last)
			if k > 1 && math.Abs(step-lastStep) > 0.15*lastStep+2 {
				t.Fatalf("%d: a step of %.1f after one of %.1f, %d of %d", i, step, lastStep, k, r.End)
			}
			least = math.Min(least, at.Dist(planet))
			last, lastStep = at, step
		}
		if least < size+Clear/2 {
			t.Errorf("%d: %.0f from the middle of its planet of %.0f, from %v to %v", i, least, size, from.Sub(planet), to.Sub(planet))
		}
		if last.Dist(to.Add(r.Dir.Scale(700))) > 1e-6 {
			t.Fatalf("%d: it ends elsewhere", i)
		}
	}
}

func TestCircle(t *testing.T) {
	c := NewCircle(mathx.V3(100, 0, 0), mathx.V3(0, 0, 10))
	rel, vel := c.In(10 * math.Pi / 2)
	if rel.Dist(mathx.V3(0, 0, 100)) > 1e-9 || vel.Dist(mathx.V3(-10, 0, 0)) > 1e-9 {
		t.Errorf("a quarter of the way around it is at %v, moving at %v", rel, vel)
	}
}
