package mathx

import "math"

// Quat is a turn in space. The zero value turns nothing.
type Quat struct{ W, X, Y, Z float64 }

// One is q, and for the zero value the turn that turns nothing.
func (q Quat) One() Quat {
	if q == (Quat{}) {
		return Quat{W: 1}
	}
	return q
}

// Still reports whether q turns nothing.
func (q Quat) Still() bool { return q.X == 0 && q.Y == 0 && q.Z == 0 }

// Back is the turn that undoes q.
func (q Quat) Back() Quat { q = q.One(); return Quat{q.W, -q.X, -q.Y, -q.Z} }

// Mul is p first, and then q.
func (q Quat) Mul(p Quat) Quat {
	q, p = q.One(), p.One()
	return Quat{
		float64(q.W*p.W) - float64(q.X*p.X) - float64(q.Y*p.Y) - float64(q.Z*p.Z),
		float64(q.W*p.X) + float64(q.X*p.W) + float64(q.Y*p.Z) - float64(q.Z*p.Y),
		float64(q.W*p.Y) - float64(q.X*p.Z) + float64(q.Y*p.W) + float64(q.Z*p.X),
		float64(q.W*p.Z) + float64(q.X*p.Y) - float64(q.Y*p.X) + float64(q.Z*p.W),
	}.norm()
}

func (q Quat) norm() Quat {
	l := math.Sqrt(float64(q.W*q.W) + float64(q.X*q.X) + float64(q.Y*q.Y) + float64(q.Z*q.Z))
	if l < 1e-12 {
		return Quat{W: 1}
	}
	return Quat{q.W / l, q.X / l, q.Y / l, q.Z / l}
}

// Turn is v turned.
func (q Quat) Turn(v Vec3) Vec3 {
	if q.Still() {
		return v
	}
	u := Vec3{q.X, q.Y, q.Z}
	t := u.Cross(v).Scale(2)
	return v.Add(t.Scale(q.W)).Add(u.Cross(t))
}

// Arc is the shortest turn that brings direction a to direction b.
func Arc(a, b Vec3) Quat {
	a, b = a.Norm(), b.Norm()
	d := a.Dot(b)
	if d < -0.999999 { // half a turn, one way or the other
		p := a.AnyPerp()
		return Quat{0, p.X, p.Y, p.Z}
	}
	c := a.Cross(b)
	return Quat{1 + d, c.X, c.Y, c.Z}.norm()
}

// To is q on its way to p, t of 0..1 of it, the short way around.
func (q Quat) To(p Quat, t float64) Quat {
	q, p = q.One(), p.One()
	d := float64(q.W*p.W) + float64(q.X*p.X) + float64(q.Y*p.Y) + float64(q.Z*p.Z)
	if d < 0 {
		p, d = Quat{-p.W, -p.X, -p.Y, -p.Z}, -d
	}
	a, b := 1-t, t
	if d < 0.9999 {
		angle := Acos(d)
		s := Sin(angle)
		a, b = Sin(float64(angle*(1-t)))/s, Sin(float64(angle*t))/s
	}
	return Quat{
		float64(q.W*a) + float64(p.W*b), float64(q.X*a) + float64(p.X*b),
		float64(q.Y*a) + float64(p.Y*b), float64(q.Z*a) + float64(p.Z*b),
	}.norm()
}
