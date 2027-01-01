package mathx

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestQuat(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	some := func() Vec3 { return V3(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()).Norm() }
	for range 2000 {
		a, b, v := some(), some(), some().Scale(3)
		q := Arc(a, b)
		if got := q.Turn(a); !got.ApproxEq(b, 1e-9) {
			t.Fatalf("%v goes to %v, not %v", a, got, b)
		}
		if got := q.Back().Turn(q.Turn(v)); !got.ApproxEq(v, 1e-9) {
			t.Fatalf("there and back: %v, not %v", got, v)
		}
		p := Arc(b, some())
		if got, want := p.Mul(q).Turn(v), p.Turn(q.Turn(v)); !got.ApproxEq(want, 1e-9) {
			t.Fatalf("both: %v, not %v", got, want)
		}
		if got := (Quat{}).To(q, 0.5).Turn(a); math.Abs(got.AngleTo(a)-a.AngleTo(b)/2) > 1e-6 {
			t.Fatalf("half of %v is %v", a.AngleTo(b), got.AngleTo(a))
		}
		if got := (Quat{}).To(q, 1).Turn(a); !got.ApproxEq(b, 1e-6) {
			t.Fatalf("all of it: %v, not %v", got, b)
		}
	}
	if x := V3(1, 2, 3); Arc(x, x.Neg()).Turn(x).Dist(x.Neg()) > 1e-9 || (Quat{}).Turn(x) != x {
		t.Error("half a turn, or none")
	}
}
