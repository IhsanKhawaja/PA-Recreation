package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Hash3 is a hash of a lattice point, 0..1.
func Hash3(x, y, z int32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	h *= 2654435761
	h ^= h >> 15
	return float64(h) / 4294967295
}

func fade(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

// Noise is smooth value noise, -1..1.
func Noise(p mathx.Vec3) float64 {
	fx, fy, fz := math.Floor(p.X), math.Floor(p.Y), math.Floor(p.Z)
	x, y, z := int32(fx), int32(fy), int32(fz)
	u, v, w := fade(p.X-fx), fade(p.Y-fy), fade(p.Z-fz)
	l := func(a, b, t float64) float64 { return a + (b-a)*t }
	c := func(dy, dz int32) float64 { return l(Hash3(x, y+dy, z+dz), Hash3(x+1, y+dy, z+dz), u) }
	return 2*l(l(c(0, 0), c(1, 0), v), l(c(0, 1), c(1, 1), v), w) - 1
}

// Fbm is octaves of Noise, about -1..1.
func Fbm(p mathx.Vec3, octaves int) float64 {
	s, a, n := 0.0, 0.5, 0.0
	for range octaves {
		s += a * Noise(p)
		n += a
		p = V(p.Y*2.03+13.7, p.Z*2.03-5.1, p.X*2.03+7.9)
		a *= 0.5
	}
	return s / n
}
