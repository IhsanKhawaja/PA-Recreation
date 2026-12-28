package lookgen

import "math"

// RadarMast is the radar: a scanner turning on a braced mast, over an
// equipment bunker.
func RadarMast(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.02)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(6, [2]float64{0.92, 0}, [2]float64{0.9, 0.14}, [2]float64{0.66, 0.34}, [2]float64{0.6, 0.36}, [2]float64{0, 0.36})
	})
	b.mat = paint
	b.at(0, 0.4, 0, func() {
		b.lathe(32, [2]float64{0.42, 0}, [2]float64{0.4, 0.1}, [2]float64{0.3, 0.18}, [2]float64{0.2, 0.2}, [2]float64{0, 0.2})
	})
	b.mat = gunmetal // the mast
	b.at(0, 0.58, 0, func() {
		b.lathe(20, [2]float64{0.13, 0}, [2]float64{0.1, 0.72}, [2]float64{0.2, 0.78}, [2]float64{0.2, 0.86}, [2]float64{0, 0.86})
		if b.some() {
			b.mat = glow
			b.band(20, 0.125, 0.16, 0.025, 0.012)
			b.band(20, 0.12, 0.3, 0.025, 0.012)
			b.band(20, 0.115, 0.44, 0.025, 0.012)
		}
	})
	b.round(3, func(i int) { // struts
		b.mat = paintDark
		b.taper(0, 0.46, 0.6, 0.2, 0.2, 0.26, 0.7, 0.7, -0.03)
		b.mat = steel
		b.rod(8, 0.035, V(0, 0.5, 0.56), V(0, 1.24, 0.1))
		if b.some() {
			b.mat = gunmetal
			b.rod(6, 0.018, V(0, 0.86, 0.32), V(0.08, 0.7, 0.08))
			b.rod(6, 0.018, V(0, 0.86, 0.32), V(-0.08, 0.7, 0.08))
			b.mat = hazard
			b.box(0, 0.12, 0.79, 0.28, 0.05, 0.02)
			b.with(rotY(60), func() { // cabinets on the sides between
				b.mat = dark
				b.taper(0, 0.27, 0.7, 0.34, 0.26, 0.2, 0.9, 0.8, -0.02)
				b.mat = glowWarm
				b.box(0, 0.3, 0.803, 0.2, 0.03, 0.012)
			})
		}
	})
	if b.some() {
		b.whip(0.3, 0.5, -0.28, 0.6)
		b.whip(-0.34, 0.5, -0.2, 0.45)
	}
	b.in(Rotor, func() {
		b.at(0, 1.44, 0, func() {
			b.mat = dark
			b.disc(24, 0.24, 0.1)
			b.mat = paint
			b.taper(0, 0.2, -0.02, 0.24, 0.24, 0.32, 0.8, 0.8, 0)
			// The scanner: a wide curved reflector on a yoke, its feed in front.
			b.mat = gunmetal
			b.both(func() { b.rod(8, 0.035, V(0.1, 0.2, 0), V(0.34, 0.42, -0.1)) })
			n := 9
			if !b.some() {
				n = 5
			}
			for i := range n {
				a := (float64(i) - float64(n-1)/2) * 104 / float64(n)
				s, c := math.Sincos(a * math.Pi / 180)
				b.with(move(V(0.92*s, 0.5, 0.72-0.86*c)).mul(rotY(-a)).mul(rotX(-8)), func() {
					w := 0.92 * 104 / float64(n) * math.Pi / 180 * 1.04
					b.mat = paint
					b.box(0, 0, 0, w, 0.52, 0.035)
					if b.some() {
						b.mat = steel
						for k := range 4 {
							b.box(0, -0.18+0.12*float64(k), 0.026, w, 0.02, 0.016)
						}
						b.mat = dark
						b.box(0, 0, -0.03, 0.035, 0.5, 0.03)
					}
				})
			}
			b.mat = gunmetal
			b.rod(8, 0.028, V(0, 0.28, 0.08), V(0, 0.42, 0.56))
			b.mat = dark
			b.box(0, 0.45, 0.58, 0.32, 0.1, 0.1)
			b.mat = glow
			b.box(0, 0.45, 0.525, 0.26, 0.05, 0.012)
			b.mat = armor // counterweight
			b.taper(0, 0.2, -0.36, 0.3, 0.2, 0.26, 0.8, 0.8, 0.03)
			b.mat = glowRed
			b.at(0, 0.82, -0.12, func() { b.ball(8, 0.03) })
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Howitzer is the artillery turret: one long gun raised over a dug-in ring of
// armor, with its shells stacked behind.
func Howitzer(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.04)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(10, [2]float64{0.98, 0}, [2]float64{0.96, 0.12}, [2]float64{0.8, 0.24}, [2]float64{0.72, 0.24}, [2]float64{0, 0.24})
	})
	b.round(5, func(i int) { // blast shields around the pit
		b.with(rotY(18), func() {
			b.mat = paint
			b.taper(0, 0.27, 0.84, 0.6, 0.34, 0.14, 0.82, 0.7, -0.05)
			if b.some() {
				b.mat = hazard
				b.box(0, 0.2, 0.915, 0.34, 0.04, 0.012)
				b.mat = gunmetal
				b.box(0, 0.445, 0.79, 0.44, 0.03, 0.05)
			}
		})
	})
	b.group = Turret
	b.mat = dark
	b.at(0, 0.29, 0, func() { b.disc(32, 0.56, 0.08) })
	b.mat = paintDark
	b.plan(0.37, 0.56, 0.94, 0, -0.1, sym([2]float64{0.3, 0.42}, [2]float64{0.46, 0.2}, [2]float64{0.46, -0.46}, [2]float64{0.3, -0.62})...)
	b.both(func() { // trunnion cheeks
		b.mat = paint
		b.slab(0.2, 0.34, [2]float64{-0.42, 0.5}, [2]float64{0.3, 0.5}, [2]float64{0.22, 0.84}, [2]float64{0.06, 1.0}, [2]float64{-0.14, 1.0}, [2]float64{-0.34, 0.76})
		b.mat = steel
		b.cylX(20, 0.27, 0.82, 0, 0.1, 0.2)
		if b.some() {
			b.mat = glow
			b.box(0.345, 0.66, -0.06, 0.01, 0.026, 0.3)
			b.mat = armor
			b.taper(0.4, 0.62, -0.3, 0.12, 0.3, 0.32, 0.85, 0.85, 0)
			b.mat = dark
			b.box(0.4, 0.785, -0.3, 0.08, 0.04, 0.24)
		}
	})
	if b.some() { // shells on the loader
		for i := range 3 {
			b.with(move(V(-0.16+0.16*float64(i), 0.6, -0.56)).mul(rotX(-32)), func() {
				b.mat = copper
				b.disc(14, 0.06, 0.2)
				b.mat = hazard
				b.at(0, 0.2, 0, func() { b.lathe(14, [2]float64{0.06, 0}, [2]float64{0.045, 0.07}, [2]float64{0, 0.12}) })
			})
		}
	}
	b.group = Barrel
	b.with(move(V(0, 0.82, 0)).mul(rotX(-40)), func() {
		b.mat = dark
		b.taper(0, 0, -0.2, 0.32, 0.3, 0.5, 0.9, 0.9, 0)
		b.mat = paint
		b.taper(0, 0.02, 0.18, 0.3, 0.26, 0.4, 0.8, 0.9, 0)
		b.both(func() { b.ram(0.03, V(0.1, -0.12, 0.1), V(0.06, -0.09, 0.62)) })
		b.ahead(0, 0, 0.3, func() { b.gun(0.085, 1.0, true) })
	})
	return b.finish(aoRays(lod), 0.5)
}
