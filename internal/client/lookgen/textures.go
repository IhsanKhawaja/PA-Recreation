package lookgen

import (
	"math"
)

// Generated, seamlessly tiling textures. Each ground material is an albedo
// with its height in alpha; normals of two materials share one texture
// (xy, xy). Unit surfaces use one mask texture (Detail).

// field is a square, wrapping grid of numbers.
type field struct {
	n int
	v []float64
}

func newField(n int) *field { return &field{n: n, v: make([]float64, n*n)} }

func (f *field) at(x, y int) float64 { return f.v[(y&(f.n-1))*f.n+(x&(f.n-1))] }

func (f *field) fill(g func(x, y int) float64) *field {
	parallel(f.n, func(y int) {
		for x := range f.n {
			f.v[y*f.n+x] = g(x, y)
		}
	})
	return f
}

// norm stretches f to 0..1.
func (f *field) norm() *field {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range f.v {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	for i := range f.v {
		f.v[i] = (f.v[i] - lo) / (hi - lo)
	}
	return f
}

// perNoise is value noise on a wrapping lattice of per cells.
func perNoise(x, y float64, per, seed int) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int(fx), int(fy)
	h := func(a, b int) float64 {
		return Hash3(int32(((a%per)+per)%per), int32(((b%per)+per)%per), int32(seed))
	}
	u, v := fade(x-fx), fade(y-fy)
	a := h(ix, iy) + (h(ix+1, iy)-h(ix, iy))*u
	b := h(ix, iy+1) + (h(ix+1, iy+1)-h(ix, iy+1))*u
	return a + (b-a)*v
}

func perFbm(u, v float64, per, oct, seed int) float64 {
	s, a, n := 0.0, 0.5, 0.0
	for i := range oct {
		s += a * perNoise(u*float64(per), v*float64(per), per, seed+i*31)
		n += a
		per *= 2
		a *= 0.5
	}
	return s / n
}

// perCells returns the distances to the nearest and second nearest of one
// random point per cell, and the nearest cell's hash.
func perCells(u, v float64, per, seed int) (d1, d2, id float64) {
	x, y := u*float64(per), v*float64(per)
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	d1, d2 = 9, 9
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			cx, cy := ix+dx, iy+dy
			wx, wy := int32(((cx%per)+per)%per), int32(((cy%per)+per)%per)
			px, py := float64(cx)+Hash3(wx, wy, int32(seed)), float64(cy)+Hash3(wx, wy, int32(seed+1))
			d := math.Hypot(px-x, py-y)
			if d < d1 {
				d2, d1, id = d1, d, Hash3(wx, wy, int32(seed+2))
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return d1, d2, id
}

func sstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func b8(v float64) byte { return byte(math.Max(0, math.Min(255, math.Round(v*255)))) }

// Ground texture indexes.
const (
	Grass = iota
	Dirt
	Stone
	Sand
	NumGround
)

// Ground holds the generated ground textures: Albedo[i] is RGBA with height
// in alpha, Normal[0] packs grass and dirt, Normal[1] stone and sand.
type Ground struct {
	N      int
	Albedo [NumGround][]byte
	Normal [2][]byte
}

// NewGround generates the ground textures at n x n texels (a power of two).
func NewGround(n int) *Ground {
	g := &Ground{N: n}
	var h [NumGround]*field
	var tint [NumGround]*field
	fn := float64(n)
	uv := func(x, y int) (float64, float64) { return (float64(x) + 0.5) / fn, (float64(y) + 0.5) / fn }

	// Grass: a field of thousands of overlapping blades seen from above.
	base := newField(n).fill(func(x, y int) float64 { u, v := uv(x, y); return 0.25 * perFbm(u, v, 8, 5, 11) })
	hue := newField(n)
	blades := n * n / 46
	for i := range blades {
		r := func(k int) float64 { return Hash3(int32(i), int32(k), 77) }
		x, y := r(0)*fn, r(1)*fn
		a := r(2) * 2 * math.Pi
		l := (0.012 + 0.022*r(3)) * fn
		w := (0.0011 + 0.0011*r(4)) * fn
		top := 0.35 + 0.65*r(5)
		dx, dy := math.Cos(a), math.Sin(a)
		steps := int(l * 1.3)
		for s := range steps {
			t := float64(s) / float64(steps)
			bend := 0.25 * l * t * t * (r(6) - 0.5) * 2
			cx, cy := x+dx*l*t-dy*bend, y+dy*l*t+dx*bend
			ww := w * (1 - 0.8*t)
			z := top * (0.35 + 0.65*math.Sin(math.Pi*math.Min(1, 0.15+t*0.75)))
			for oy := -int(ww + 1); oy <= int(ww+1); oy++ {
				for ox := -int(ww + 1); ox <= int(ww+1); ox++ {
					d := math.Hypot(float64(ox), float64(oy)) / (ww + 0.6)
					if d > 1 {
						continue
					}
					ix, iy := (int(cx)+ox)&(n-1), (int(cy)+oy)&(n-1)
					if q := z * (1 - 0.35*d*d); q > base.v[iy*n+ix] {
						base.v[iy*n+ix], hue.v[iy*n+ix] = q, r(7)
					}
				}
			}
		}
	}
	h[Grass], tint[Grass] = base, hue

	// Dirt: lumpy soil with scattered pebbles.
	peb := newField(n)
	h[Dirt] = newField(n).fill(func(x, y int) float64 {
		u, v := uv(x, y)
		s := 0.45*perFbm(u, v, 6, 7, 21) + 0.12*perFbm(u, v, 64, 3, 23)
		for k, per := range []int{22, 48, 96} {
			d, _, id := perCells(u, v, per, 40+k*5)
			if r := 0.16 + 0.2*id; id > [3]float64{0.93, 0.8, 0.66}[k] && d < r {
				dome := math.Sqrt(1-(d/r)*(d/r)) * (0.42 - 0.09*float64(k))
				if q := 0.25 + dome; q > s {
					s = q
					peb.v[y*n+x] = 0.2 + 0.8*Hash3(int32(id*1e6), 5, 9)
				}
			}
		}
		return s
	})
	tint[Dirt] = peb

	// Stone: ridged, weathered rock with a few long cracks.
	crack := newField(n)
	h[Stone] = newField(n).fill(func(x, y int) float64 {
		u, v := uv(x, y)
		wu, wv := u+0.10*(perFbm(u, v, 5, 5, 61)-0.5), v+0.10*(perFbm(u, v, 5, 5, 67)-0.5)
		d1, d2, id := perCells(wu, wv, 5, 71)
		c := mix(1, sstep(0.0, 0.05, d2-d1), sstep(0.45, 0.6, perFbm(u, v, 4, 3, 83)))
		crack.v[y*n+x] = c
		ridge, a, per := 0.0, 0.5, 5
		for k := range 6 {
			q := 1 - math.Abs(2*perNoise(wu*float64(per), wv*float64(per)*1.0, per, 91+k*7)-1)
			ridge += a * q * q
			a *= 0.52
			per *= 2
		}
		return (0.16*id+0.85*ridge)*(0.45+0.55*c) + 0.10*perFbm(u, v, 60, 4, 95)
	})
	tint[Stone] = crack

	// Sand: wind ripples over fine grain.
	h[Sand] = newField(n).fill(func(x, y int) float64 {
		u, v := uv(x, y)
		w := perFbm(u, v, 4, 4, 101)
		r := 0.5 + 0.5*math.Sin(2*math.Pi*(14*v+2.2*w))
		return 0.24*math.Pow(r, 1.4) + 0.36*w + 0.12*perFbm(u, v, 90, 3, 107)
	})
	tint[Sand] = newField(n).fill(func(x, y int) float64 { u, v := uv(x, y); return perFbm(u, v, 128, 2, 113) })
	for i := range h {
		h[i].norm()
	}

	type rgb = [3]float64
	ramp := func(a, b, c rgb, t float64) rgb {
		if t < 0.5 {
			t *= 2
			return rgb{mix(a[0], b[0], t), mix(a[1], b[1], t), mix(a[2], b[2], t)}
		}
		t = t*2 - 1
		return rgb{mix(b[0], c[0], t), mix(b[1], c[1], t), mix(b[2], c[2], t)}
	}
	for i := range NumGround {
		px := make([]byte, 4*n*n)
		parallel(n, func(y int) {
			for x := range n {
				z, q := h[i].at(x, y), tint[i].at(x, y)
				u, v := uv(x, y)
				var c rgb
				switch i {
				case Grass:
					c = ramp(rgb{0.10, 0.13, 0.04}, rgb{0.25, 0.36, 0.12}, rgb{0.46, 0.56, 0.22}, z)
					dry := sstep(0.72, 1, q)
					c = rgb{mix(c[0], 0.60*z+0.08, dry*0.7), mix(c[1], 0.54*z+0.08, dry*0.7), mix(c[2], 0.28*z+0.04, dry*0.7)}
				case Dirt:
					c = ramp(rgb{0.15, 0.10, 0.065}, rgb{0.34, 0.245, 0.165}, rgb{0.50, 0.39, 0.28}, z)
					if q > 0 {
						g := 0.20 + 0.34*q*z
						c = rgb{g * 1.08, g * 0.97, g * 0.84}
					}
				case Stone:
					c = ramp(rgb{0.30, 0.275, 0.25}, rgb{0.55, 0.515, 0.475}, rgb{0.72, 0.685, 0.64}, z)
					k := 0.6 + 0.4*q
					warm := perFbm(u, v, 5, 4, 131)
					c = rgb{c[0] * k * (0.95 + 0.14*warm), c[1] * k, c[2] * k * (1.06 - 0.14*warm)}
				case Sand:
					c = ramp(rgb{0.50, 0.41, 0.28}, rgb{0.70, 0.60, 0.43}, rgb{0.84, 0.75, 0.57}, z)
					k := 0.9 + 0.2*q
					c = rgb{c[0] * k, c[1] * k, c[2] * k}
				}
				o := 4 * (y*n + x)
				px[o], px[o+1], px[o+2], px[o+3] = b8(c[0]), b8(c[1]), b8(c[2]), b8(z)
			}
		})
		g.Albedo[i] = px
	}
	steep := [NumGround]float64{5, 7, 9, 4}
	for k := range 2 {
		px := make([]byte, 4*n*n)
		parallel(n, func(y int) {
			for x := range n {
				o := 4 * (y*n + x)
				for j := range 2 {
					f := h[2*k+j]
					s := steep[2*k+j] * fn / 1024
					dx := (f.at(x+1, y) - f.at(x-1, y)) * s
					dy := (f.at(x, y+1) - f.at(x, y-1)) * s
					l := math.Sqrt(dx*dx + dy*dy + 1)
					px[o+2*j], px[o+2*j+1] = b8(0.5-0.5*dx/l), b8(0.5-0.5*dy/l)
				}
			}
		})
		g.Normal[k] = px
	}
	return g
}

// Detail is the unit surface mask, RGBA n x n: R fine scratches, G blotchy
// grime, B vertical streaks, A fine bump.
func Detail(n int) []byte {
	fn := float64(n)
	scr := newField(n)
	for i := range n * 3 {
		r := func(k int) float64 { return Hash3(int32(i), int32(k), 191) }
		x, y, a := r(0)*fn, r(1)*fn, (r(2)-0.5)*1.3
		if r(6) > 0.7 {
			a += math.Pi / 2
		}
		l := (0.01 + 0.09*r(3)*r(3)) * fn
		s := 0.25 + 0.75*r(4)
		for t := 0.0; t < l; t++ {
			ix, iy := int(x+math.Cos(a)*t)&(n-1), int(y+math.Sin(a)*t)&(n-1)
			k := s * math.Sin(math.Pi*t/l)
			scr.v[iy*n+ix] = math.Max(scr.v[iy*n+ix], k)
		}
	}
	px := make([]byte, 4*n*n)
	parallel(n, func(y int) {
		for x := range n {
			u, v := (float64(x)+0.5)/fn, (float64(y)+0.5)/fn
			o := 4 * (y*n + x)
			px[o] = b8(scr.at(x, y))
			px[o+1] = b8(sstep(0.25, 0.75, perFbm(u, v, 5, 7, 201)))
			// Streaks: noise stretched along v.
			st := 0.0
			a := 0.5
			for k, per := range []int{24, 48, 96} {
				st += a * perNoise(u*float64(per), v*3, per, 211+k)
				a *= 0.5
			}
			px[o+2] = b8(sstep(0.35, 0.8, st) * perFbm(u, v, 4, 3, 221) * 1.4)
			px[o+3] = b8(perFbm(u, v, 48, 4, 231))
		}
	})
	return px
}

// Waves is a tiling water normal map, RGBA (xy, height, 1).
func Waves(n int) []byte {
	fn := float64(n)
	f := newField(n).fill(func(x, y int) float64 {
		u, v := (float64(x)+0.5)/fn, (float64(y)+0.5)/fn
		w := perFbm(u, v, 5, 3, 301)
		s := 0.0
		for k := range 9 {
			a := float64(k)*2.4 + 0.3
			fx, fy := math.Round(math.Cos(a)*float64(3+k)), math.Round(math.Sin(a)*float64(3+k))
			s += math.Sin(2*math.Pi*(fx*u+fy*v)+float64(k)*1.7+3*w) / float64(3+k)
		}
		return s + 0.5*perFbm(u, v, 12, 5, 311)
	}).norm()
	px := make([]byte, 4*n*n)
	parallel(n, func(y int) {
		for x := range n {
			dx, dy := (f.at(x+1, y)-f.at(x-1, y))*5*fn/512, (f.at(x, y+1)-f.at(x, y-1))*5*fn/512
			l := math.Sqrt(dx*dx + dy*dy + 1)
			o := 4 * (y*n + x)
			px[o], px[o+1], px[o+2], px[o+3] = b8(0.5-0.5*dx/l), b8(0.5-0.5*dy/l), b8(f.at(x, y)), 255
		}
	})
	return px
}
