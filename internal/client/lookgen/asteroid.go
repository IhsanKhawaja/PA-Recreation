package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// asteroidRadius is the largest that a barren body can be to look like an asteroid: dark
// rubble with craters in it instead of the plains of a moon. Moons of the game's own systems
// are larger.
const asteroidRadius = 175

// IsAsteroid reports whether td is drawn as one.
func IsAsteroid(td *protocol.TerrainData) bool {
	return td.Look.Asteroid || td.Look.Kind == protocol.KindMoon && td.Radius <= asteroidRadius
}

// pit is a crater in the drawn ground. It is too shallow to matter to what drives through it.
type pit struct {
	at   mathx.Vec3
	r    float64 // as an angle
	deep float64 // world units
}

// asteroidPits are the craters of an asteroid: a few large ones and many small, as it is hit.
func asteroidPits(seed int32, radius float64) []pit {
	out := make([]pit, 90)
	for i := range out {
		h := func(k int32) float64 { return Hash3(seed+int32(i), k, 41) }
		z, t := 2*h(1)-1, 2*math.Pi*h(2)
		q := math.Sqrt(1 - z*z)
		size := 4 + 26*math.Pow(h(3), 4) // world units
		out[i] = pit{at: V(q*math.Cos(t), z, q*math.Sin(t)), r: size / radius, deep: 0.21 * size * (0.7 + 0.5*h(4))}
	}
	return out
}

// pitted is how much the craters raise or lower the ground along d, and how much it is the
// floor of one, or its rim, 0..1.
func (s *Surface) pitted(d mathx.Vec3) (high, floor, rim float64) {
	for i := range s.pits {
		p := &s.pits[i]
		x := d.Dist(p.at) / p.r
		if x > 1.7 {
			continue
		}
		x *= 1 + 0.16*Fbm(d.Scale(2.2/p.r).Add(s.off), 2) // none is quite round
		bowl := 1 - sstep(0.35, 1.0, x)
		wall := sstep(0.72, 1.0, x) * (1 - sstep(1.0, 1.65, x))
		high += p.deep * (0.45*wall - bowl)
		floor, rim = math.Max(floor, 1-sstep(0.45, 0.8, x)), math.Max(rim, wall)
	}
	return high, floor, rim
}

// rubbleCover is what an asteroid is made of along d: gravel over rock, rock bare on the rims,
// and dust in the craters.
func (s *Surface) rubbleCover(d mathx.Vec3) weights {
	_, floor, rim := s.pitted(d)
	w := weights{1: 1}
	n := Fbm(d.Scale(s.td.Radius/30).Add(s.off), 4)
	w.to(2, sstep(-0.05, 0.35, n)*0.8)
	w.to(2, rim*0.85)
	w.to(3, floor*0.5)
	return w
}

// Asteroid is a rock that floats in space, about one unit large in every direction: a lump
// with a few flat breaks and craters in it. n is how often its faces are divided: 1 for one
// that is hardly more than a dot, 3 for one that is seen from close by.
func Asteroid(seed, n int) *Mesh {
	s := float64(seed) * 23.7
	h := func(i, k int) float64 { return Hash3(int32(seed*57+i), int32(k), 11) }
	type pit struct {
		at    mathx.Vec3
		r, in float64
	}
	var pits []pit
	for i := range 7 {
		d := V(h(i, 1)-0.5, h(i, 2)-0.5, h(i, 3)-0.5).Norm()
		r := 0.25 + 0.5*h(i, 4)*h(i, 4)
		pits = append(pits, pit{d, r, 0.3 * r})
	}
	return floating(n, func(d mathx.Vec3) float64 {
		k := 1 + 0.30*Fbm(d.Scale(1.3).Add(V(s, 2, 5)), 2) + 0.10*Fbm(d.Scale(4).Add(V(3, s, 1)), 3)
		for i := range 4 { // flat where something broke off
			p := V(h(i, 5)-0.5, h(i, 6)-0.5, h(i, 7)-0.5).Norm()
			if c := d.Dot(p); c > 0.1 {
				k = math.Min(k, (0.74+0.15*h(i, 8))/c)
			}
		}
		for _, p := range pits {
			x := d.Dist(p.at) / p.r
			if x < 1.35 { // a bowl with a rim
				k += p.in * (-0.75*(1-sstep(0, 0.95, x)) + 0.28*sstep(0.7, 1, x)*(1-sstep(1, 1.35, x)))
			}
		}
		return k
	})
}

// floating is a ball divided n times with its ground at r.
func floating(n int, r func(d mathx.Vec3) float64) *Mesh {
	m := &Mesh{}
	t := (1 + math.Sqrt(5)) / 2
	for _, v := range []mathx.Vec3{{X: -1, Y: t}, {X: 1, Y: t}, {X: -1, Y: -t}, {X: 1, Y: -t}, {Y: -1, Z: t}, {Y: 1, Z: t}, {Y: -1, Z: -t}, {Y: 1, Z: -t}, {X: t, Z: -1}, {X: t, Z: 1}, {X: -t, Z: -1}, {X: -t, Z: 1}} {
		m.V = append(m.V, Vert{P: v.Norm()})
	}
	m.I = []uint32{0, 11, 5, 0, 5, 1, 0, 1, 7, 0, 7, 10, 0, 10, 11, 1, 5, 9, 5, 11, 4, 11, 10, 2, 10, 7, 6, 7, 1, 8,
		3, 9, 4, 3, 4, 2, 3, 2, 6, 3, 6, 8, 3, 8, 9, 4, 9, 5, 2, 4, 11, 6, 2, 10, 8, 6, 7, 9, 8, 1}
	for range n {
		half := map[[2]uint32]uint32{}
		mid := func(a, b uint32) uint32 {
			k := [2]uint32{min(a, b), max(a, b)}
			i, ok := half[k]
			if !ok {
				i = uint32(len(m.V))
				half[k] = i
				m.V = append(m.V, Vert{P: m.V[a].P.Add(m.V[b].P).Norm()})
			}
			return i
		}
		var next []uint32
		for i := 0; i < len(m.I); i += 3 {
			a, b, c := m.I[i], m.I[i+1], m.I[i+2]
			x, y, z := mid(a, b), mid(b, c), mid(c, a)
			next = append(next, a, x, z, b, y, x, c, z, y, x, y, z)
		}
		m.I = next
	}
	for i := range m.V {
		v := &m.V[i]
		v.P, v.AO, v.Mat = v.P.Scale(r(v.P)), 1, Mat{Col: [3]uint8{128, 122, 114}, Rough: 0.9}
	}
	for i := 0; i < len(m.I); i += 3 {
		a, b, c := &m.V[m.I[i]], &m.V[m.I[i+1]], &m.V[m.I[i+2]]
		f := b.P.Sub(a.P).Cross(c.P.Sub(a.P))
		a.N, b.N, c.N = a.N.Add(f), b.N.Add(f), c.N.Add(f)
	}
	for i := range m.V {
		m.V[i].N = m.V[i].N.Norm()
	}
	return m
}
