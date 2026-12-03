// Package mathx is the simulation's float64 vector math. It has no dependencies
// so that both the sim and the protocol (and through it, the client) can use it.
//
// Determinism: every float multiplication is wrapped in an explicit float64(...)
// conversion. The Go spec lets the compiler fuse x*y + z into one FMA
// instruction (arm64 does), and whether it fuses depends on inlining and build
// mode (-race), so the same code could round differently in two binaries. An
// explicit conversion forces the product to be rounded, which blocks fusion.
// Keep this pattern in all sim code: write float64(a*b) + c, never a*b + c.
package mathx

import "math"

// Vec3 is a 3D vector in float64. It is a plain value type, safe to copy and serialize.
type Vec3 struct {
	X, Y, Z float64
}

// V3 is shorthand for Vec3{x, y, z}.
func V3(x, y, z float64) Vec3 { return Vec3{x, y, z} }

// Add returns a + b.
func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }

// Sub returns a - b.
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }

// Scale returns a * s.
func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{float64(a.X * s), float64(a.Y * s), float64(a.Z * s)}
}

// Neg returns -a.
func (a Vec3) Neg() Vec3 { return Vec3{-a.X, -a.Y, -a.Z} }

// Dot returns the dot product a · b.
func (a Vec3) Dot(b Vec3) float64 { return float64(a.X*b.X) + float64(a.Y*b.Y) + float64(a.Z*b.Z) }

// Cross returns the cross product a × b.
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		float64(a.Y*b.Z) - float64(a.Z*b.Y),
		float64(a.Z*b.X) - float64(a.X*b.Z),
		float64(a.X*b.Y) - float64(a.Y*b.X),
	}
}

// LenSq returns the squared length.
func (a Vec3) LenSq() float64 { return a.Dot(a) }

// Len returns the length.
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }

// Dist returns the distance between a and b.
func (a Vec3) Dist(b Vec3) float64 { return a.Sub(b).Len() }

// Norm returns a scaled to unit length. The zero vector stays zero.
func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l == 0 {
		return Vec3{}
	}
	return a.Scale(1 / l)
}

// Lerp linearly interpolates from a to b by t.
func (a Vec3) Lerp(b Vec3, t float64) Vec3 { return a.Add(b.Sub(a).Scale(t)) }

// Slerp spherically interpolates between unit vectors a and b by t.
// It falls back to a normalized Lerp when they are nearly parallel.
func (a Vec3) Slerp(b Vec3, t float64) Vec3 {
	d := clamp(a.Dot(b), -1, 1)
	theta := math.Acos(d)
	if theta < 1e-6 {
		return a.Lerp(b, t).Norm()
	}
	s := math.Sin(theta)
	if s < 1e-9 { // antipodal: no unique arc, so pick any perpendicular
		axis := a.AnyPerp()
		return a.Scale(math.Cos(float64(math.Pi * t))).Add(axis.Scale(math.Sin(float64(math.Pi * t))))
	}
	return a.Scale(math.Sin(float64((1-t)*theta)) / s).Add(b.Scale(math.Sin(float64(t*theta)) / s))
}

// ProjectOnPlane removes the component of a along the unit normal n,
// giving the part of a that is tangent to a surface with normal n.
func (a Vec3) ProjectOnPlane(n Vec3) Vec3 { return a.Sub(n.Scale(a.Dot(n))) }

// AngleTo returns the angle in radians between a and b.
func (a Vec3) AngleTo(b Vec3) float64 {
	la, lb := a.Len(), b.Len()
	if la == 0 || lb == 0 {
		return 0
	}
	return math.Acos(clamp(a.Dot(b)/float64(la*lb), -1, 1))
}

// AnyPerp returns some unit vector perpendicular to a (a must be non-zero).
func (a Vec3) AnyPerp() Vec3 {
	ref := Vec3{1, 0, 0}
	if math.Abs(a.X) > float64(0.9*a.Len()) {
		ref = Vec3{0, 1, 0}
	}
	return a.Cross(ref).Norm()
}

// ApproxEq reports whether every component of a and b differs by at most eps.
func (a Vec3) ApproxEq(b Vec3, eps float64) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps && math.Abs(a.Z-b.Z) <= eps
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// Clamp limits v to [lo, hi].
func Clamp(v, lo, hi float64) float64 { return clamp(v, lo, hi) }
