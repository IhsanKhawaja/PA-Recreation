package lookgen

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

// capitalHull is a big warship's hull: like shipHull, with a sharper bow, a
// belt of armor along the sides and a forecastle fc high from the bow to zf.
func (b *builder) capitalHull(w, z0, z1, h, zf, fc float64) {
	l := z1 - z0
	side := [][2]float64{{0.36, 0.1}, {0.68, 0.22}, {0.9, 0.35}, {1, 0.48}, {1, 0.86}, {0.88, 0.965}, {0.62, 1}}
	if !b.some() {
		side = [][2]float64{{0.36, 0.1}, {0.9, 0.35}, {1, 0.48}, {1, 0.86}, {0.62, 1}}
	}
	line := func(k, back float64) [][2]float64 { // the outline, k as wide, the bow drawn back
		out := [][2]float64{{0, z1 - back}}
		for _, p := range side {
			out = append(out, [2]float64{w / 2 * k * p[0], z1 - back - (l-back)*p[1]})
		}
		return sym(out...)
	}
	put := func(y0, y1 float64, a, c [][2]float64) {
		lo, hi := make([]vec3, len(a)), make([]vec3, len(a))
		for i := range a {
			lo[i], hi[i] = V(a[i][0], y0, a[i][1]), V(c[i][0], y1, c[i][1])
		}
		b.loft(lo, hi)
	}
	b.mat = black
	put(-0.16, 0.035, line(0.7, 0.2), line(0.89, 0.09))
	if b.some() {
		b.mat = armor
		put(0.035, 0.065, line(0.9, 0.09), line(0.91, 0.08))
	}
	b.mat = paint
	put(0.065, h, line(0.91, 0.08), line(1, 0))
	b.mat = deck
	put(h, h+0.012, line(0.95, 0.05), line(0.95, 0.05))
	// The forecastle.
	fore := func(k, back float64) [][2]float64 {
		out := [][2]float64{{0, z1 - back}}
		for i, p := range side {
			z := z1 - back - (l-back)*p[1]
			if z <= zf {
				q := side[i-1]
				zq := z1 - back - (l-back)*q[1]
				t := (zq - zf) / (zq - z)
				out = append(out, [2]float64{w / 2 * k * (q[0] + (p[0]-q[0])*t), zf})
				break
			}
			out = append(out, [2]float64{w / 2 * k * p[0], z})
		}
		return sym(out...)
	}
	b.mat = paint
	put(h, h+fc, fore(0.998, 0.002), fore(1.03, -0.03))
	b.mat = deck
	put(h+fc, h+fc+0.012, fore(0.97, 0.03), fore(0.97, 0.03))
	b.both(func() { // the belt
		b.mat = paintDark
		zb, za := z0+0.17*l, z1-0.47*l
		b.with(move(V(w/2*0.965, (h+0.075)/2, 0)).mul(rotZ(-12)), func() {
			hh := (h - 0.075) / 2
			b.slab(-0.02, 0.03, [2]float64{zb, -hh}, [2]float64{za - 0.05, -hh}, [2]float64{za, hh * 0.5}, [2]float64{za, hh}, [2]float64{zb - 0.06, hh}, [2]float64{zb - 0.06, hh * 0.3})
			if b.some() {
				b.mat = glow
				b.box(0.03, hh*0.45, (za+zb)/2-0.02, 0.012, 0.018, (za-zb)*0.7)
			}
		})
		if !b.some() {
			return
		}
		b.mat = gunmetal // anchors
		b.with(move(V(w/2*0.5, h-0.03, z1-0.155*l)).mul(rotY(50)), func() { b.box(0.012, 0, 0, 0.03, 0.09, 0.05) })
		b.mat = steel // bollards
		for _, z := range []float64{z1 - 0.2*l, z0 + 0.1*l} {
			y, k := h+0.012, 0.8
			if z > zf {
				y, k = y+fc, 0.5
			}
			b.at(w/2*k, y, z, func() {
				b.lathe(10, [2]float64{0.012, 0}, [2]float64{0.012, 0.025}, [2]float64{0.018, 0.03}, [2]float64{0.018, 0.04}, [2]float64{0, 0.04})
			})
		}
	})
	if b.fine() { // guard rails
		b.mat = steel
		run := func(y float64, p [][2]float64) {
			b.both(func() {
				for i := range len(p) - 1 {
					q0, q1 := V(p[i][0], y+0.05, p[i][1]), V(p[i+1][0], y+0.05, p[i+1][1])
					b.rod(5, 0.0032, q0, q1)
					n := max(1, int(q0.Dist(q1)/0.12))
					for k := range n {
						q := q0.Lerp(q1, float64(k)/float64(n))
						b.rod(5, 0.0028, V(q.X, y, q.Z), q)
					}
				}
			})
		}
		f := fore(0.96, 0.05)
		run(h+fc+0.01, f[1:len(f)/2+1])
		p := line(0.95, 0.05)
		run(h+0.01, [][2]float64{{w / 2 * 0.95, zf - 0.04}, p[5], p[6], p[7]})
	}
}

// lifeRafts is a row of n raft canisters along Z on the deck at y.
func (b *builder) lifeRafts(x, y, z, step float64, n int) {
	if !b.some() {
		return
	}
	b.mat = hullGrey
	for i := range n {
		b.ahead(x, y+0.024, z-float64(i)*step, func() {
			b.lathe(12, [2]float64{0, 0}, [2]float64{0.022, 0.008}, [2]float64{0.022, 0.08}, [2]float64{0, 0.088})
		})
	}
}

// gunTable is the Dreadnought's main battery mount: two gun houses of three
// long guns side by side on one turntable, turning about its middle. It adds
// to the turret and barrel groups g and g+1; reach is how far the muzzles are
// from the middle.
func (b *builder) gunTable(g Group, y, z, reach float64, back bool) {
	const hx, step, k = 0.158, 0.076, 0.92 // the middle of a house, the space between its guns, the scale of it all
	t := move(V(0, y, z))
	if back {
		t = t.mul(rotY(180))
	}
	t, reach = t.mul(grow(k)), reach/k
	b.with(t, func() {
		b.in(g, func() {
			b.mat = gunmetal
			if !b.some() {
				b.lathe(36, [2]float64{0.3, 0}, [2]float64{0.29, 0.045}, [2]float64{0, 0.045})
			} else {
				b.lathe(36, [2]float64{0.3, 0}, [2]float64{0.3, 0.03}, [2]float64{0.285, 0.045}, [2]float64{0, 0.045})
				b.mat = glow
				b.band(36, 0.3, 0.008, 0.012, 0.003)
			}
			b.mat = armor // the spine between the houses
			b.slab(-0.05, 0.05, [2]float64{-0.23, 0.04}, [2]float64{0.19, 0.04}, [2]float64{0.12, 0.17}, [2]float64{-0.04, 0.2}, [2]float64{-0.22, 0.2})
			b.both(func() {
				at := func(x, z float64) [2]float64 { return [2]float64{hx + x, z} }
				b.mat = paint
				b.plan(0.045, 0.19, 0.8, hx, -0.03, at(0.075, 0.21), at(0.13, 0.13), at(0.13, -0.17), at(0.07, -0.25), at(-0.07, -0.25), at(-0.115, -0.17), at(-0.115, 0.13), at(-0.075, 0.21))
				if !b.some() {
					return
				}
				b.mat = armor // roof plate and side slab
				b.taper(hx, 0.196, -0.05, 0.13, 0.022, 0.22, 0.88, 0.92, 0)
				b.mat = paintDark
				b.with(move(V(0.281, 0.12, -0.03)).mul(rotZ(10)), func() { b.box(0, 0, 0, 0.02, 0.1, 0.2) })
				b.mat = glow
				b.with(move(V(0.293, 0.135, -0.03)).mul(rotZ(10)), func() { b.box(0, 0, 0, 0.008, 0.016, 0.13) })
				b.mat = dark // sights
				b.taper(hx, 0.215, 0.05, 0.05, 0.03, 0.06, 0.85, 0.85, 0)
				b.mat = glowRed
				b.box(hx, 0.216, 0.0805, 0.03, 0.012, 0.004)
				b.mat = hazard
				b.box(hx, 0.1, -0.2445, 0.1, 0.03, 0.02)
				b.vent(hx, 0.208, -0.11, 0.08, 0.07)
			})
			if b.some() { // a rangefinder across both houses
				b.mat = dark
				b.cylX(14, 0, 0.225, -0.16, 0.024, 0.5)
				b.mat = glass
				b.both(func() { b.box(0.235, 0.225, -0.139, 0.02, 0.026, 0.012) })
				b.mat = gunmetal
				b.box(0, 0.21, -0.16, 0.09, 0.04, 0.09)
			}
		})
		b.in(g+1, func() {
			b.both(func() {
				for i := -1; i <= 1; i++ {
					x := hx + step*float64(i) + 0.006
					if !b.some() {
						b.mat = gunmetal
						b.box(x, 0.12, (0.1+reach)/2, 0.042, 0.042, reach-0.1)
						b.ahead(x, 0.12, reach, func() { b.muzzleAt(0, 0.01, 0) })
						continue
					}
					b.mat = dark
					b.taper(x, 0.12, 0.18, 0.066, 0.075, 0.13, 0.8, 0.95, -0.005)
					b.ahead(x, 0.12, 0.2, func() { b.navalGun(0.0205, reach-0.2, i == 0) })
				}
			})
		})
	})
}

// navalGun is a long thin barrel along +Y of length l: a stepped jacket, a
// bare tube and a slotted muzzle.
func (b *builder) navalGun(r, l float64, lit bool) {
	b.mat = gunmetal
	b.lathe(16, [2]float64{r * 1.6, 0}, [2]float64{r * 1.6, l * 0.18}, [2]float64{r * 1.3, l * 0.21}, [2]float64{r * 1.2, l * 0.5}, [2]float64{r, l * 0.52}, [2]float64{r * 0.92, l * 0.9})
	b.mat = dark
	b.lathe(16, [2]float64{r, l * 0.9}, [2]float64{r * 1.45, l * 0.91}, [2]float64{r * 1.45, l}, [2]float64{r * 0.8, l}, [2]float64{r * 0.75, l * 0.95}, [2]float64{0, l * 0.95})
	b.mat = glow
	b.band(16, r*1.24, l*0.3, l*0.022, r*0.12)
	if b.fine() || lit {
		b.band(16, r*1.22, l*0.38, l*0.022, r*0.12)
	}
	b.muzzleAt(0, l*1.01, 0)
}

// Dreadnought is the battleship: a tall armored citadel between two turntables
// that carry its four triple turrets, two and two.
func Dreadnought(lod int) *Model {
	b := newBuilder(lod, 0.0055)
	b.maxLen = 0.19
	b.group = Body
	const h, zf, fc = 0.275, 0.18, 0.05
	b.capitalHull(0.78, -1.2, 1.24, h, zf, fc)
	const d = h + 0.012
	b.mat = armor // barbettes
	if b.some() {
		b.at(0, d+fc, 0.54, func() { b.lathe(32, [2]float64{0.25, 0}, [2]float64{0.24, 0.03}, [2]float64{0, 0.03}) })
	}
	b.at(0, d, -0.73, func() { b.lathe(32, [2]float64{0.27, 0}, [2]float64{0.25, 0.05}, [2]float64{0, 0.05}) })

	// The citadel, in steps up to the bridge.
	b.mat = hullGrey
	b.plan(d, d+0.13, 0.94, 0, -0.1, sym([2]float64{0.2, 0.2}, [2]float64{0.33, 0.06}, [2]float64{0.33, -0.32}, [2]float64{0.24, -0.4})...)
	b.mat = paint
	b.plan(d+0.13, d+0.26, 0.92, 0, -0.02, sym([2]float64{0.14, 0.15}, [2]float64{0.24, 0.05}, [2]float64{0.24, -0.16}, [2]float64{0.17, -0.22})...)
	b.mat = hullGrey
	b.plan(d+0.26, d+0.52, 0.8, 0, 0.01, sym([2]float64{0.08, 0.12}, [2]float64{0.15, 0.05}, [2]float64{0.15, -0.07}, [2]float64{0.09, -0.12})...)
	b.mat = paint // the bridge, wider than the tower under it
	b.plan(d+0.52, d+0.61, 1.1, 0, 0.02, sym([2]float64{0.08, 0.14}, [2]float64{0.17, 0.05}, [2]float64{0.17, -0.06}, [2]float64{0.1, -0.11})...)
	if b.some() {
		b.mat = armor
		b.plan(d+0.61, d+0.635, 0.95, 0, 0.02, sym([2]float64{0.09, 0.155}, [2]float64{0.19, 0.055}, [2]float64{0.19, -0.07}, [2]float64{0.11, -0.125})...)
		b.mat = glass
		b.plan(d+0.545, d+0.59, 1.045, 0, 0.02, sym([2]float64{0.085, 0.147}, [2]float64{0.178, 0.054}, [2]float64{0.178, -0.04})...)
		// A lower bridge deck with a second band of windows.
		b.mat = armor
		b.plan(d+0.35, d+0.37, 1, 0, 0.01, sym([2]float64{0.1, 0.16}, [2]float64{0.2, 0.06}, [2]float64{0.2, -0.08}, [2]float64{0.12, -0.13})...)
		b.mat = glass
		b.plan(d+0.385, d+0.42, 0.96, 0, 0.01, sym([2]float64{0.079, 0.119}, [2]float64{0.146, 0.05}, [2]float64{0.146, -0.05})...)
		b.rail(0.035, V(0.19, d+0.37, -0.07), V(0.19, d+0.37, 0.055), V(0.095, d+0.37, 0.15), V(-0.095, d+0.37, 0.15), V(-0.19, d+0.37, 0.055), V(-0.19, d+0.37, -0.07))
		b.both(func() {
			b.mat = glowWarm
			for i := range 5 {
				b.box(0.323, d+0.08, 0.02-float64(i)*0.075, 0.008, 0.014, 0.03)
			}
			b.mat = glow // the tower's power lines
			b.with(move(V(0.134, d+0.31, -0.01)).mul(rotZ(5.5)), func() { b.box(0, 0, 0, 0.01, 0.07, 0.03) })
			// Secondary batteries on the shoulders.
			for i := range 3 {
				b.at(0.276, d+0.13, 0.0-float64(i)*0.13, func() {
					b.mat = gunmetal
					b.disc(14, 0.045, 0.015)
					b.with(rotY(62-22*float64(i)), func() {
						b.mat = paint
						b.taper(0, 0.04, 0, 0.07, 0.055, 0.085, 0.7, 0.75, -0.005)
						b.mat = dark
						for _, x := range []float64{-0.014, 0.014} {
							b.ahead(x, 0.042, 0.03, func() { b.disc(8, 0.0075, 0.11) })
						}
					})
				})
			}
			b.mat = dark // boats under davits
			b.slab(0.335, 0.362, [2]float64{-0.36, d + 0.01}, [2]float64{-0.3, d + 0.01}, [2]float64{-0.3, d + 0.05}, [2]float64{-0.36, d + 0.05})
			b.whip(0.15, d+0.63, -0.08, 0.24)
			b.lamp(0.13, d+0.65, 0.1, 0.018, glowWarm)
			// Hatches on the foredeck.
			b.mat = armor
			b.box(0.12, d+fc+0.008, 0.24, 0.1, 0.018, 0.07)
		})
		b.lifeRafts(0.352, d, 0.0, 0.1, 3)
		b.vent(0, d+fc+0.005, 0.86, 0.1, 0.07)
		// The capstans and their chains.
		b.both(func() {
			b.mat = steel
			b.at(0.055, d+fc, 0.94, func() { b.disc(12, 0.02, 0.03) })
			b.mat = black
			b.box(0.055, d+fc+0.006, 1.0, 0.012, 0.01, 0.1)
		})
	}
	// Main rangefinder on top, and the radar mast behind it.
	b.at(0, d+0.635, 0.03, func() {
		if b.some() {
			b.mat = dark
			b.lathe(18, [2]float64{0.06, 0}, [2]float64{0.05, 0.03}, [2]float64{0, 0.03})
		}
		b.mat = paint
		b.taper(0, 0.06, 0, 0.13, 0.06, 0.11, 0.85, 0.85, 0)
		if b.some() {
			b.mat = gunmetal
			b.cylX(14, 0, 0.055, 0.02, 0.02, 0.36)
			b.mat = glow
			b.both(func() { b.box(0.165, 0.055, 0.04, 0.022, 0.022, 0.01) })
		}
	})
	b.shipMast(d+0.63, -0.1, 0.28)
	// One great trunked funnel, raked aft, with three mouths.
	b.with(move(V(0, d+0.12, -0.29)).mul(rotX(-9)), func() {
		out := sym([2]float64{0.05, 0.09}, [2]float64{0.1, 0.045}, [2]float64{0.1, -0.065}, [2]float64{0.05, -0.11})
		b.mat = paint
		b.plan(0, 0.31, 0.92, 0, -0.01, out...)
		b.mat = dark
		b.plan(0.31, 0.36, 1, 0, -0.01, out...)
		if b.some() {
			b.mat = hazard
			b.plan(0.2, 0.225, 0.99, 0, -0.01, sym([2]float64{0.051, 0.092}, [2]float64{0.101, 0.046}, [2]float64{0.101, -0.066}, [2]float64{0.051, -0.112})...)
			b.mat = engineHot
			for _, z := range []float64{0.045, -0.01, -0.065} {
				b.box(0, 0.358, z, 0.11, 0.012, 0.03)
			}
			b.both(func() {
				b.mat = gunmetal
				b.rod(10, 0.018, V(0.115, 0.0, -0.03), V(0.115, 0.27, -0.03))
			})
		}
		b.exhaustAt(0, 0.38, 0.03)
		b.exhaustAt(0, 0.38, -0.05)
	})
	b.gunTable(Turret, d+fc+0.03, 0.54, 0.7, false)
	b.gunTable(Turret2, d+0.05, -0.73, 0.55, true)
	return b.finish(aoRays(lod), 0.35)
}

// bigMissile is a missile lying along +Y from its tail: radius r, length l.
func (b *builder) bigMissile(r, l float64) {
	if !b.some() {
		b.mat = hullGrey
		b.lathe(20, [2]float64{r * 0.8, 0}, [2]float64{r, l * 0.08}, [2]float64{r, l * 0.76}, [2]float64{0, l})
		b.mat = paint
		b.round(4, func(int) {
			b.with(rotY(45), func() {
				b.slab(-0.008, 0.008, [2]float64{r * 0.8, 0}, [2]float64{r * 2, 0}, [2]float64{r * 0.8, l * 0.2})
			})
		})
		return
	}
	b.mat = dark // motor
	b.lathe(20, [2]float64{0, l * 0.03}, [2]float64{r * 0.5, l * 0.03}, [2]float64{r * 0.66, -l * 0.01}, [2]float64{r * 0.76, -l * 0.01}, [2]float64{r * 0.7, l * 0.04}, [2]float64{r, l * 0.07}, [2]float64{r, l * 0.2})
	b.mat = hullGrey
	b.lathe(20, [2]float64{r, l * 0.2}, [2]float64{r, l * 0.62})
	b.mat = paint
	b.lathe(20, [2]float64{r, l * 0.62}, [2]float64{r, l * 0.74})
	b.mat = hullGrey
	b.lathe(20, [2]float64{r, l * 0.74}, [2]float64{r * 0.93, l * 0.82}, [2]float64{r * 0.72, l * 0.9})
	b.mat = glowRed
	b.lathe(20, [2]float64{r * 0.72, l * 0.9}, [2]float64{r * 0.4, l * 0.965}, [2]float64{0, l})
	b.mat = hazard
	b.band(20, r, l*0.22, l*0.02, r*0.03)
	b.band(20, r, l*0.6, l*0.02, r*0.03)
	b.round(4, func(int) {
		b.with(rotY(45), func() {
			b.mat = paint
			b.slab(-0.006, 0.006, [2]float64{r * 0.9, l * 0.02}, [2]float64{r * 2.0, l * 0.0}, [2]float64{r * 2.0, l * 0.07}, [2]float64{r * 0.9, l * 0.2})
			b.mat = paintDark
			b.slab(-0.004, 0.004, [2]float64{r * 0.9, l * 0.46}, [2]float64{r * 1.5, l * 0.46}, [2]float64{r * 0.9, l * 0.57})
		})
	})
}

// Tempest is the missile cruiser: two missiles as long as its bow on one
// launcher, and a scanner and a dish to find targets for them.
func Tempest(lod int) *Model {
	b := newBuilder(lod, 0.0065)
	b.maxLen = 0.18
	b.group = Body
	const h, zf, fc = 0.27, 0.82, 0.045
	b.capitalHull(0.78, -1.15, 1.18, h, zf, fc)
	const d = h + 0.012
	const lz = 0.42 // the launcher's middle
	// Launch deck: a round pad with a blast deflector around the back.
	b.mat = armor
	b.at(0, d, lz, func() { b.lathe(32, [2]float64{0.31, 0}, [2]float64{0.3, 0.02}, [2]float64{0, 0.02}) })
	if b.some() {
		b.mat = hazard
		b.at(0, d+0.02, lz, func() { b.lathe(32, [2]float64{0.255, 0}, [2]float64{0.275, 0.004}, [2]float64{0.255, 0.004}) })
		b.both(func() {
			b.mat = dark // magazine doors ahead of the pad
			b.box(0.09, d+0.01, 0.775, 0.15, 0.03, 0.07)
			b.mat = hazard
			b.box(0.012, d+0.027, 0.775, 0.012, 0.006, 0.06)
			b.mat = glowWarm
			b.box(0.09, d+0.027, 0.775, 0.08, 0.006, 0.012)
		})
	}
	// Deckhouse, and a pyramid of radar faces on it.
	b.mat = hullGrey
	b.plan(d, d+0.14, 0.95, 0, -0.45, sym([2]float64{0.2, -0.13}, [2]float64{0.31, -0.24}, [2]float64{0.31, -0.68}, [2]float64{0.22, -0.76})...)
	const py, pt, pk, pz = d + 0.14, 0.38, 0.5, -0.36 // the pyramid's foot, height, taper and middle
	b.mat = paint
	oct := func(r, c float64) [][2]float64 { // a square of half width r with its corners cut by c
		return sym([2]float64{r - c, pz + r}, [2]float64{r, pz + r - c}, [2]float64{r, pz - r + c}, [2]float64{r - c, pz - r})
	}
	b.plan(py, py+pt, pk, 0, pz, oct(0.23, 0.08)...)
	b.mat = armor
	b.plan(py+pt, py+pt+0.03, 0.9, 0, pz, oct(0.14, 0.05)...)
	for i := range 4 { // each face is a flat scanner
		b.with(move(V(0, py, pz)).mul(rotY(90*float64(i))).mul(move(V(0, 0, 0.23))).mul(rotX(-16.8)), func() {
			b.mat = solar
			b.box(0, 0.175, 0.004, 0.17, 0.2, 0.014)
			if !b.some() {
				return
			}
			b.mat = dark
			b.both(func() { b.box(0.092, 0.175, 0.008, 0.018, 0.236, 0.022) })
			b.box(0, 0.066, 0.008, 0.2, 0.018, 0.022)
			b.box(0, 0.284, 0.008, 0.2, 0.018, 0.022)
			b.mat = glow
			for k := range 3 {
				b.box(0, 0.115+0.06*float64(k), 0.0125, 0.15, 0.007, 0.004)
			}
			b.both(func() { b.box(0.03, 0.175, 0.0125, 0.005, 0.18, 0.004) })
		})
	}
	if b.some() {
		b.mat = glass // the bridge, set into the front of the deckhouse
		b.plan(d+0.08, d+0.12, 0.985, 0, -0.45, sym([2]float64{0.201, -0.122}, [2]float64{0.31, -0.235}, [2]float64{0.31, -0.4})...)
		b.both(func() {
			b.mat = glowWarm
			for i := range 3 {
				b.box(0.306, d+0.07, -0.47-float64(i)*0.07, 0.008, 0.014, 0.03)
			}
			b.mat = armor
			b.slab(0.24, 0.3, [2]float64{-0.42, py}, [2]float64{-0.2, py}, [2]float64{-0.26, py + 0.04}, [2]float64{-0.42, py + 0.04})
			b.whip(0.26, py, -0.6, 0.34)
			b.mat = gunmetal
			b.rod(10, 0.014, V(0.27, py, -0.5), V(0.27, py+0.06, -0.5))
			b.mat = hullGrey // sealed domes
			b.at(0.265, py+0.05, -0.5, func() { b.ball(16, 0.042) })
		})
		b.lifeRafts(0.345, d, -0.28, 0.1, 3)
		b.vent(0, py+0.005, -0.66, 0.16, 0.07)
		b.vent(0, d+fc+0.005, 0.95, 0.09, 0.06)
	}
	b.mat = gunmetal
	b.both(func() { // funnels, canted out
		b.with(move(V(0.13, py-0.01, -0.67)).mul(rotZ(-14)).mul(rotX(-10)), func() {
			if b.some() {
				b.lathe(16, [2]float64{0.05, 0}, [2]float64{0.042, 0.15}, [2]float64{0.05, 0.155}, [2]float64{0.05, 0.18}, [2]float64{0.036, 0.18}, [2]float64{0.034, 0.12}, [2]float64{0, 0.12})
			} else {
				b.lathe(16, [2]float64{0.045, 0}, [2]float64{0.045, 0.18}, [2]float64{0, 0.18})
			}
			b.exhaustAt(0, 0.2, 0)
		})
	})
	// The dish astern, looking back over the wake.
	b.at(0, d, -0.93, func() {
		b.mat = dark
		if b.some() {
			b.lathe(20, [2]float64{0.11, 0}, [2]float64{0.09, 0.05}, [2]float64{0.055, 0.07}, [2]float64{0.055, 0.13}, [2]float64{0, 0.13})
		} else {
			b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.05, 0.13})
		}
		b.with(move(V(0, 0.16, 0)).mul(rotX(-38)), func() {
			if b.some() {
				b.mat = gunmetal
				b.cylX(12, 0, 0, 0, 0.035, 0.16)
			}
			b.at(0, 0.015, 0, func() { b.dish(0.215) })
		})
	})
	b.in(Rotor, func() { // the long scanner on top, turning
		b.pivot[Rotor] = V(0, 0, pz)
		b.at(0, py+pt+0.03, pz, func() {
			if b.some() {
				b.mat = dark
				b.disc(20, 0.07, 0.05)
			}
			b.mat = paint
			b.taper(0, 0.08, -0.01, 0.11, 0.07, 0.11, 0.85, 0.85, 0)
			n := 7
			if !b.some() {
				n = 3
			}
			for i := range n {
				a := (float64(i) - float64(n-1)/2) * 84 / float64(n)
				c, s := deg(a)
				b.with(move(V(0.44*s, 0.18, 0.36-0.42*c)).mul(rotY(-a)).mul(rotX(-10)), func() {
					w := 0.44 * 84 / float64(n) * 0.01745 * 1.05
					b.mat = paint
					b.box(0, 0, 0, w, 0.2, 0.018)
					if b.some() {
						b.mat = steel
						b.box(0, -0.05, 0.012, w, 0.01, 0.01)
						b.box(0, 0.05, 0.012, w, 0.01, 0.01)
						b.mat = dark
						b.box(0, 0, -0.015, 0.016, 0.19, 0.014)
					}
				})
			}
			if b.some() {
				b.mat = gunmetal
				b.rod(8, 0.012, V(0, 0.09, 0.04), V(0, 0.15, 0.24))
				b.mat = armor
				b.taper(0, 0.09, -0.14, 0.13, 0.07, 0.1, 0.8, 0.8, 0)
			}
			b.mat = glow
			b.box(0, 0.165, 0.245, 0.12, 0.025, 0.025)
		})
	})
	// The launcher.
	b.at(0, d+0.02, lz, func() {
		b.in(Turret, func() {
			b.mat = gunmetal
			b.lathe(28, [2]float64{0.2, 0}, [2]float64{0.2, 0.03}, [2]float64{0.17, 0.05}, [2]float64{0, 0.05})
			b.mat = paint
			b.plan(0.045, 0.13, 0.85, 0, 0, sym([2]float64{0.07, 0.16}, [2]float64{0.14, 0.09}, [2]float64{0.14, -0.09}, [2]float64{0.07, -0.16})...)
			b.both(func() {
				b.mat = paint
				b.slab(0.045, 0.075, [2]float64{-0.11, 0.12}, [2]float64{0.11, 0.12}, [2]float64{0.05, 0.34}, [2]float64{-0.05, 0.34})
				if b.some() {
					b.mat = steel
					b.cylX(14, 0.06, 0.31, 0, 0.032, 0.05)
					b.mat = glow
					b.box(0.078, 0.19, 0, 0.008, 0.014, 0.1)
				}
			})
		})
		b.in(Barrel, func() {
			b.with(move(V(0, 0.31, 0)).mul(rotX(64)), func() { // +Y runs forward and up, +Z down
				b.mat = dark
				b.taper(0, 0.03, 0.03, 0.075, 0.84, 0.07, 0.85, 0.85, 0)
				b.both(func() {
					for _, y := range []float64{-0.24, 0.22} {
						b.mat = hazard
						b.box(0.1, y, 0.075, 0.2, 0.06, 0.03)
					}
					if b.some() {
						b.mat = gunmetal
						b.box(0.155, 0.0, 0.088, 0.05, 0.72, 0.028)
						b.mat = armor // clamps
						for _, y := range []float64{-0.24, 0.22} {
							b.box(0.24, y, 0.03, 0.018, 0.05, 0.12)
						}
						b.mat = glow
						b.box(0.043, 0.06, 0.04, 0.008, 0.4, 0.014)
						b.ram(0.02, V(0.03, -0.12, 0.2), V(0.03, 0.2, 0.075))
					}
					b.at(0.155, -0.4, 0, func() { b.bigMissile(0.076, 1.0) })
				})
				b.at(0.155, 0.6, 0, func() { b.both(func() { b.muzzleAt(0, 0.01, 0) }) })
			})
		})
	})
	return b.finish(aoRays(lod), 0.4)
}

// Dockmaster is the advanced naval fabricator: a floating dock of two hulls,
// open ahead, with a gantry crane that rides along both.
func Dockmaster(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.18
	b.group = Body
	const h = 0.28
	b.both(func() {
		half := func(k, back float64) [][2]float64 { // the right hull, k as wide about its own middle
			var out [][2]float64
			for _, p := range [][2]float64{{0.03, 1.08}, {0.13, 0.84}, {0.175, 0.56}, {0.175, -0.92}, {0.12, -1.0}, {-0.11, -1.0}, {-0.16, -0.92}, {-0.16, 0.56}, {-0.1, 0.84}} {
				z := p[1]
				if z > 0.5 {
					z -= back * (z - 0.5) / 0.58
				}
				out = append(out, [2]float64{0.43 + p[0]*k, z})
			}
			return out
		}
		b.mat = black
		b.frustum(-0.16, half(0.7, 0.2), 0.035, half(0.84, 0.1))
		b.mat = armor
		b.frustum(0.035, half(0.85, 0.1), 0.07, half(0.87, 0.09))
		b.mat = paint
		b.frustum(0.07, half(0.87, 0.09), h, half(1, 0))
		b.mat = deck
		b.frustum(h, half(0.94, 0.04), h+0.014, half(0.94, 0.04))
		if !b.some() {
			return
		}
		b.mat = steel // crane rails
		b.box(0.36, h+0.024, 0.28, 0.022, 0.02, 1.0)
		b.box(0.5, h+0.024, 0.28, 0.022, 0.02, 1.0)
		b.mat = hazard // buffers at their ends, and an edge along the well
		b.box(0.43, h+0.035, 0.8, 0.2, 0.045, 0.03)
		b.box(0.285, h+0.004, 0.24, 0.022, 0.024, 0.72)
		b.mat = glowBuild
		for i := range 5 {
			b.box(0.272, 0.2, -0.06+0.15*float64(i), 0.014, 0.026, 0.07)
		}
		b.mat = rubber // fenders
		for i := range 5 {
			b.ahead(0.605, 0.17, -0.72+float64(i)*0.27, func() { b.disc(12, 0.034, 0.12) })
		}
		b.mat = steel
		b.at(0.45, h+0.014, 0.9, func() {
			b.lathe(12, [2]float64{0.022, 0}, [2]float64{0.016, 0.03}, [2]float64{0.026, 0.045}, [2]float64{0, 0.05})
		})
		b.mat = glowRed
		b.at(0.455, h+0.014, 0.99, func() { b.lathe(10, [2]float64{0.018, 0}, [2]float64{0.016, 0.03}, [2]float64{0, 0.04}) })
		b.mat = glow
		b.with(move(V(0.6, 0.2, -0.2)).mul(rotZ(-7)), func() { b.box(-0.002, 0, 0, 0.01, 0.02, 0.8) })
	})
	// The deck that ties the hulls together, and its front wall in the well.
	b.mat = armor
	b.box(0, 0.19, -0.56, 0.62, 0.2, 0.84)
	b.mat = deck
	b.box(0, h+0.005, -0.56, 0.62, 0.02, 0.84)
	b.stripes(0, 0.23, -0.135, 0.5, 0.06, 0.014, 10)
	if b.some() {
		b.mat = glowBuild
		b.box(0, 0.16, -0.135, 0.4, 0.024, 0.012)
	}
	// Wheelhouse, right across the stern.
	const d = h + 0.014
	b.mat = hullGrey
	b.plan(d, d+0.17, 0.95, 0, -0.7, sym([2]float64{0.3, -0.42}, [2]float64{0.42, -0.52}, [2]float64{0.42, -0.84}, [2]float64{0.32, -0.92})...)
	b.mat = paint
	b.plan(d+0.17, d+0.34, 0.92, 0, -0.68, sym([2]float64{0.27, -0.44}, [2]float64{0.36, -0.52}, [2]float64{0.36, -0.74}, [2]float64{0.26, -0.82})...)
	b.mat = armor // the roof, out over the bridge's wings
	b.plan(d+0.34, d+0.365, 0.96, 0, -0.66, sym([2]float64{0.3, -0.4}, [2]float64{0.46, -0.52}, [2]float64{0.46, -0.68}, [2]float64{0.26, -0.8})...)
	if b.some() {
		b.mat = glass
		b.plan(d+0.235, d+0.3, 0.97, 0, -0.68, sym([2]float64{0.264, -0.439}, [2]float64{0.353, -0.52}, [2]float64{0.353, -0.7})...)
		b.both(func() {
			b.lamp(0.2, d+0.39, -0.44, 0.024, glowWarm)
			b.lamp(0.3, d+0.39, -0.48, 0.024, glowWarm)
			b.mat = glowWarm
			for i := range 3 {
				b.box(0.412, d+0.1, -0.6-0.08*float64(i), 0.01, 0.02, 0.036)
			}
			b.stack(0.2, d+0.16, -0.87, 0.045, 0.34)
			// Stores beside the rails: girders, and tanks of build matter.
			b.mat = ore
			for i := range 4 {
				b.box(0.1+0.055*float64(i%2), d+0.03+0.04*float64(i/2), -0.27, 0.045, 0.036, 0.24)
			}
			b.whip(0.34, d+0.36, -0.68, 0.34)
		})
		b.mat = glowBuild
		b.at(0, d+0.365, -0.6, func() {
			b.lathe(16, [2]float64{0.05, 0}, [2]float64{0.05, 0.04}, [2]float64{0.034, 0.065}, [2]float64{0, 0.07})
		})
		b.with(move(V(-0.14, d+0.365, -0.68)).mul(rotY(-30)).mul(rotX(42)), func() { b.dish(0.085) })
	}
	// The gantry: legs on the rails, two girders over the well, and a jib out
	// over the bows with a big emitter at its end.
	b.group = Arm
	b.at(0, 0, 0.22, func() {
		b.both(func() {
			b.mat = dark
			b.box(0.43, h+0.075, 0, 0.21, 0.07, 0.38)
			b.mat = paint
			b.loft([]mathx.Vec3{V(0.35, h+0.1, -0.17), V(0.51, h+0.1, -0.17), V(0.51, h+0.1, 0.17), V(0.35, h+0.1, 0.17)},
				[]mathx.Vec3{V(0.35, 0.9, -0.13), V(0.47, 0.9, -0.13), V(0.47, 0.9, 0.13), V(0.35, 0.9, 0.13)})
			if b.some() {
				b.mat = armor
				b.with(move(V(0.494, 0.62, 0)).mul(rotZ(4.4)), func() {
					b.box(0, 0, 0, 0.03, 0.3, 0.2)
					b.mat = glowBuild
					b.box(0.017, 0, 0, 0.01, 0.2, 0.036)
				})
				b.mat = glowRed
				b.at(0.42, 1.03, 0, func() { b.ball(8, 0.022) })
			}
		})
		for _, z := range []float64{-0.11, 0.11} {
			b.mat = hazard
			b.box(0, 0.95, z, 1.0, 0.12, 0.07)
		}
		if b.some() {
			b.mat = black
			for i := range 8 {
				b.with(move(V(-0.42+0.12*float64(i), 0.95, 0.147)).mul(rotZ(32)), func() { b.box(0, 0, 0, 0.036, 0.11, 0.008) })
			}
		}
		// The jib.
		b.mat = hazard
		b.both(func() { b.box(0.085, 1.06, 0.14, 0.05, 0.09, 1.0) })
		if b.some() {
			b.mat = gunmetal
			for i := range 7 {
				b.box(0, 1.05, -0.28+0.15*float64(i), 0.13, 0.03, 0.026)
			}
			b.mat = steel // stays from the king post
			b.both(func() {
				b.rod(6, 0.01, V(0.03, 1.36, -0.06), V(0.085, 1.1, 0.56))
				b.rod(6, 0.01, V(0.03, 1.36, -0.06), V(0.085, 1.1, -0.32))
			})
		}
		b.mat = paint
		b.both(func() { b.rod(10, 0.024, V(0.09, 1.0, -0.06), V(0.02, 1.38, -0.06)) })
		b.mat = armor // counterweight
		b.taper(0, 1.03, -0.4, 0.26, 0.17, 0.16, 0.9, 0.85, 0)
		b.mat = hullGrey // the driver's cab
		b.taper(0.24, 0.84, 0.13, 0.13, 0.13, 0.14, 1.1, 1.1, 0)
		if b.some() {
			b.mat = glass
			b.box(0.24, 0.85, 0.206, 0.11, 0.07, 0.012)
		}
		b.mat = dark
		b.box(0, 1.03, 0.58, 0.24, 0.12, 0.12)
		b.with(move(V(0, 0.98, 0.6)).mul(rotX(152)), func() { b.emitter(0.095) })
		if b.some() { // two builder arms under the girders, for the well
			b.both(func() {
				b.mat = dark
				b.box(0.2, 0.87, -0.02, 0.1, 0.08, 0.12)
				b.with(move(V(0.2, 0.82, -0.02)).mul(rotY(-40)).mul(rotX(48)), func() { b.factoryArm(0.17, 40, 0.95) })
			})
		}
	})
	return b.finish(aoRays(lod), 0.45)
}

// AdvNavalFactory is the advanced naval factory: the same dock open to the
// sea, its head inside a tall ribbed hall, under a double gantry with four
// emitters.
func AdvNavalFactory(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.2
	b.wear = 0.014
	b.group = Body
	b.mat = concrete
	b.box(0, -0.02, -0.86, 2.1, 0.56, 0.4)
	b.both(func() { b.box(0.82, -0.05, 0.12, 0.46, 0.5, 1.84) })
	b.mat = deck
	b.box(0, 0.27, -0.86, 2.04, 0.03, 0.36)
	b.both(func() {
		b.box(0.82, 0.205, 0.12, 0.42, 0.02, 1.78)
		// Bastions at the mouth.
		b.mat = armor
		b.plan(-0.3, 0.3, 0.94, 0.83, 0.98, [2]float64{0.6, 0.84}, [2]float64{0.6, 1.02}, [2]float64{0.7, 1.12}, [2]float64{0.96, 1.12}, [2]float64{1.06, 1.02}, [2]float64{1.06, 0.84})
		b.mat = paint
		b.plan(0.3, 0.52, 0.8, 0.84, 0.97, [2]float64{0.68, 0.88}, [2]float64{0.68, 1.0}, [2]float64{0.74, 1.06}, [2]float64{0.94, 1.06}, [2]float64{1.0, 1.0}, [2]float64{1.0, 0.88})
		if !b.some() {
			return
		}
		b.mat = black
		b.with(move(V(0.84, 0.405, 1.054)).mul(rotX(-5)), func() {
			b.box(0, 0, 0, 0.16, 0.13, 0.014)
			b.mat = glow
			for i := range 3 {
				b.box(0, -0.04+0.04*float64(i), 0.009, 0.12, 0.016, 0.008)
			}
		})
		b.mat = glowRed
		b.at(0.84, 0.52, 0.97, func() {
			b.lathe(14, [2]float64{0.04, 0}, [2]float64{0.036, 0.04}, [2]float64{0.02, 0.06}, [2]float64{0, 0.065})
		})
		b.with(move(V(0.83, 0.02, 1.112)).mul(rotX(-1)), func() { b.stripes(0, 0.16, 0, 0.24, 0.05, 0.02, 6) })
		// Along the piers.
		b.mat = steel
		b.box(0.74, 0.225, 0.2, 0.025, 0.02, 1.26)
		b.box(0.9, 0.225, 0.2, 0.025, 0.02, 1.26)
		b.mat = hazard
		b.box(0.605, 0.2, 0.14, 0.03, 0.03, 1.4)
		b.mat = rubber
		for i := range 7 {
			b.box(0.58, 0.04, -0.52+float64(i)*0.21, 0.05, 0.24, 0.08)
		}
		b.mat = glowBuild
		for i := range 6 {
			b.box(0.588, 0.16, -0.415+float64(i)*0.21, 0.02, 0.03, 0.09)
		}
		for i := range 4 { // armor on the seaward side
			b.mat = paint
			if i%2 == 1 {
				b.mat = paintDark
			}
			b.box(1.055, 0.08, -0.42+0.34*float64(i), 0.035, 0.26, 0.3)
		}
		b.rail(0.08, V(1.02, 0.215, -0.35), V(1.02, 0.215, 0.05), V(1.02, 0.215, 0.45), V(1.02, 0.215, 0.82))
	})
	if b.some() {
		b.mat = black
		b.box(0, -0.02, -0.655, 1.2, 0.42, 0.03)
		b.mat = glowBuild
		b.box(0, 0.12, -0.637, 0.9, 0.035, 0.012)
	}

	// The hall over the head of the dock: walls on the piers, a stepped roof,
	// and heavy ribs over it.
	b.both(func() {
		b.mat = paint
		b.taper(0.83, 0.62, -0.72, 0.36, 0.84, 0.66, 0.9, 0.96, 0)
		b.mat = paintDark // the roof's slopes
		b.loft([]mathx.Vec3{V(0.52, 1.02, -1.0), V(0.52, 1.02, -0.44), V(0.52, 1.22, -0.48), V(0.52, 1.22, -0.96)},
			[]mathx.Vec3{V(0.98, 0.98, -1.0), V(0.98, 0.98, -0.44), V(0.98, 1.02, -0.48), V(0.98, 1.02, -0.96)})
		for _, z := range []float64{-0.9, -0.66, -0.46} { // ribs
			if !b.some() && z == -0.66 {
				continue
			}
			b.mat = armor
			b.slab(0.98, 1.06, [2]float64{z - 0.045, 0.24}, [2]float64{z + 0.045, 0.24}, [2]float64{z + 0.035, 1.08}, [2]float64{z - 0.035, 1.08})
			b.with(move(V(0.78, 1.17, z)).mul(rotZ(-23.5)), func() { b.box(0, 0, 0, 0.56, 0.05, 0.07) })
			if b.some() {
				b.mat = glow
				b.box(1.063, 0.66, z, 0.01, 0.4, 0.022)
			}
		}
	})
	b.mat = paint
	b.slab(-0.53, 0.53, [2]float64{-1.0, 1.02}, [2]float64{-0.44, 1.02}, [2]float64{-0.48, 1.24}, [2]float64{-0.96, 1.24})
	b.box(0, 0.64, -0.99, 1.36, 0.8, 0.1)
	b.mat = armor
	for _, z := range []float64{-0.9, -0.66, -0.46} {
		if b.some() || z != -0.66 {
			b.box(0, 1.27, z, 1.1, 0.05, 0.07)
		}
	}
	b.stripes(0, 0.36, -1.045, 0.5, 0.06, 0.02, 8)
	b.stripes(0, 1.075, -0.428, 1.0, 0.07, 0.024, 16)
	if b.some() {
		b.both(func() {
			b.mat = glowWarm // light inside
			for i := range 3 {
				b.box(0.648, 0.7, -0.88+0.17*float64(i), 0.012, 0.035, 0.12)
			}
			b.mat = dark
			b.box(0.655, 0.5, -0.7, 0.02, 0.14, 0.5)
			b.mat = glass // skylights
			b.with(move(V(0.27, 1.243, -0.56)), func() { b.box(0, 0, 0, 0.36, 0.014, 0.1) })
			b.mat = copper
			b.pipe(10, 0.02, V(0.3, 0.3, -1.06), V(0.3, 1.0, -1.06), V(0.3, 1.14, -0.98))
			b.vent(0.27, 1.25, -0.78, 0.3, 0.12)
			for i := range 2 { // heat exchangers on the back wall
				b.at(0.5+0.3*float64(i), 0.64, -1.05, func() {
					b.mat = paintDark
					b.box(0, 0, 0, 0.25, 0.6, 0.05)
					b.mat = black
					b.box(0, 0, -0.024, 0.19, 0.5, 0.012)
					if !b.fine() {
						return
					}
					b.mat = gunmetal
					for k := range 6 {
						b.with(move(V(0, -0.2+0.08*float64(k), -0.034)).mul(rotX(-30)), func() { b.box(0, 0, 0, 0.18, 0.045, 0.014) })
					}
				})
			}
			b.mat = glowBuild
			b.box(0.645, 0.6, -0.4, 0.014, 0.6, 0.024)
		})
		b.mat = dark
		b.box(0, 0.6, -0.93, 1.26, 0.66, 0.03)
		b.mat = gunmetal
		b.taper(0, 0.5, -0.89, 0.5, 0.42, 0.08, 0.9, 0.8, 0)
		b.mat = engineHot
		for i := range 2 {
			b.box(0, 0.44+0.1*float64(i), -0.846, 0.34-0.06*float64(i), 0.035, 0.014)
		}
		b.both(func() { // charged vessels each side of the furnace
			b.at(0.43, 0.28, -0.84, func() {
				b.mat = armor
				b.lathe(18, [2]float64{0.09, 0}, [2]float64{0.09, 0.05}, [2]float64{0.075, 0.07}, [2]float64{0.075, 0.5}, [2]float64{0.05, 0.56}, [2]float64{0, 0.57})
				b.mat = glow
				for i := range 3 {
					b.band(18, 0.075, 0.16+0.1*float64(i), 0.03, 0.004)
				}
			})
		})
		b.whip(0.9, 1.05, -0.8, 0.4)
	}
	b.both(func() {
		if !b.some() {
			b.mat = gunmetal
			b.at(0.36, 1.2, -0.86, func() { b.lathe(20, [2]float64{0.08, 0}, [2]float64{0.08, 0.42}, [2]float64{0, 0.42}) })
			b.exhaustAt(0.36, 1.64, -0.86)
		} else {
			b.stack(0.36, 1.2, -0.86, 0.075, 0.42)
			b.stack(0.17, 1.22, -0.88, 0.055, 0.3)
		}
	})
	// Harbor control, at the corner of the roof.
	b.at(-0.78, 1.0, -0.7, func() {
		b.mat = paint
		b.taper(0, 0.22, 0, 0.26, 0.44, 0.28, 0.82, 0.86, 0)
		b.mat = glass
		b.taper(0, 0.5, 0, 0.27, 0.11, 0.29, 1.14, 1.14, 0)
		b.mat = paint
		b.box(0, 0.575, 0, 0.36, 0.04, 0.38)
		if b.some() {
			b.mat = glow
			for i := range 3 {
				b.box(0, 0.2+0.07*float64(i), 0.135-0.004*float64(i), 0.12, 0.016, 0.012)
			}
			b.with(move(V(0.06, 0.6, -0.04)).mul(rotX(48)), func() { b.dish(0.13) })
			b.whip(-0.12, 0.59, -0.1, 0.36)
		}
	})

	// The double gantry.
	b.group = Arm
	b.at(0, 0, 0.24, func() {
		b.both(func() {
			for _, z := range []float64{-0.24, 0.24} {
				b.mat = dark
				b.box(0.82, 0.275, z, 0.24, 0.08, 0.24)
				b.mat = paint
				b.loft([]mathx.Vec3{V(0.75, 0.3, z-0.09), V(0.89, 0.3, z-0.09), V(0.89, 0.3, z+0.09), V(0.75, 0.3, z+0.09)},
					[]mathx.Vec3{V(0.76, 1.12, z*0.75-0.07), V(0.88, 1.12, z*0.75-0.07), V(0.88, 1.12, z*0.75+0.07), V(0.76, 1.12, z*0.75+0.07)})
			}
			if b.some() {
				b.mat = armor
				b.box(0.82, 0.62, 0, 0.09, 0.07, 0.36)
				b.mat = gunmetal
				b.rod(8, 0.018, V(0.82, 0.62, -0.18), V(0.82, 1.0, 0.13))
				b.rod(8, 0.018, V(0.82, 0.62, 0.18), V(0.82, 1.0, -0.13))
				b.mat = glowBuild
				b.box(0.87, 0.62, 0, 0.012, 0.03, 0.24)
				b.mat = glowRed
				for _, z := range []float64{-0.18, 0.18} {
					b.at(0.9, 1.29, z, func() { b.ball(8, 0.02) })
				}
			}
		})
		for _, z := range []float64{-0.18, 0.18} {
			b.mat = hazard
			b.slab(-0.96, 0.96, [2]float64{z - 0.06, 1.12}, [2]float64{z + 0.06, 1.12}, [2]float64{z + 0.05, 1.27}, [2]float64{z - 0.05, 1.27})
		}
		b.mat = paint // end carriages, tying the girders together
		b.both(func() { b.taper(0.82, 1.2, 0, 0.2, 0.17, 0.5, 0.9, 0.95, 0) })
		if b.some() {
			b.mat = black
			for i := range 13 {
				b.with(move(V(-0.66+0.11*float64(i), 1.195, 0.236)).mul(rotX(-4)).mul(rotZ(32)), func() { b.box(0, 0, 0, 0.036, 0.13, 0.012) })
			}
			b.mat = hullGrey
			b.taper(0.62, 1.03, 0.2, 0.15, 0.13, 0.15, 1.1, 1.1, 0)
			b.mat = glass
			b.box(0.62, 1.04, 0.28, 0.12, 0.075, 0.012)
		}
		b.both(func() {
			for i, x := range []float64{0.17, 0.46} {
				b.mat = paint
				b.taper(x, 1.285, 0, 0.17, 0.07, 0.42, 0.85, 0.92, 0)
				b.mat = dark
				b.box(x, 1.19, 0, 0.12, 0.13, 0.16)
				turn := 0.0
				if i == 1 {
					turn = 180
				}
				if !b.some() {
					b.at(x, 0.9, 0, func() { b.disc(12, 0.04, 0.25) })
					continue
				}
				b.with(move(V(x, 1.11, 0)).mul(rotY(turn)).mul(rotX(52)), func() { b.factoryArm(0.23, 40, 1.0) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.42)
}

// SiegeCannon is the heaviest gun there is: one stepped barrel as long as
// its emplacement is wide, braced like a bridge and raised at 42 degrees.
func SiegeCannon(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.17
	b.group = Body
	b.plinth(1.06)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(12, [2]float64{0.98, 0}, [2]float64{0.98, 0.1}, [2]float64{0.8, 0.22}, [2]float64{0.76, 0.22}, [2]float64{0.76, 0.27}, [2]float64{0, 0.27})
	})
	b.round(6, func(i int) { // buttresses that carry the recoil into the ground
		b.with(rotY(30), func() {
			b.mat = paint
			b.slab(-0.14, 0.14, [2]float64{0.6, 0.1}, [2]float64{1.05, 0.04}, [2]float64{1.05, 0.2}, [2]float64{0.84, 0.44}, [2]float64{0.7, 0.48}, [2]float64{0.6, 0.48})
			if !b.some() {
				return
			}
			b.mat = hazard
			b.box(0, 0.11, 1.052, 0.26, 0.055, 0.016)
			b.mat = glow
			b.with(move(V(0, 0.325, 0.952)).mul(rotX(-41.2)), func() { b.box(0, 0, 0, 0.055, 0.2, 0.012) })
			b.mat = armor
			b.both(func() {
				b.slab(0.14, 0.17, [2]float64{0.62, 0.1}, [2]float64{0.98, 0.08}, [2]float64{0.98, 0.17}, [2]float64{0.8, 0.36}, [2]float64{0.62, 0.36})
			})
		})
		if !b.some() {
			return
		}
		// Between them, by turns, shells standing ready and charged capacitors.
		if i%2 == 0 {
			for k := -1; k <= 1; k++ {
				b.at(0.13*float64(k), 0.2, 0.84-0.03*float64(k*k), func() {
					b.mat = dark
					b.lathe(16, [2]float64{0.056, 0}, [2]float64{0.056, 0.05}, [2]float64{0.043, 0.06}, [2]float64{0.043, 0.2}, [2]float64{0.056, 0.21}, [2]float64{0.056, 0.25}, [2]float64{0.03, 0.27}, [2]float64{0, 0.27})
					b.mat = glow
					b.band(16, 0.043, 0.08, 0.035, 0.004)
					b.band(16, 0.043, 0.14, 0.035, 0.004)
				})
			}
		} else {
			b.mat = dark
			b.box(0, 0.23, 0.84, 0.36, 0.08, 0.14)
			for k := -1; k <= 1; k++ {
				b.at(0.12*float64(k), 0.26, 0.84, func() { b.shell(0.05, 0.24) })
			}
		}
	})
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.32, 0, func() {
		b.lathe(40, [2]float64{0.66, 0}, [2]float64{0.66, 0.05}, [2]float64{0.6, 0.08}, [2]float64{0, 0.08})
		if b.some() {
			b.mat = glow
			b.band(40, 0.66, 0.012, 0.022, 0.005)
		}
	})
	b.mat = paintDark
	b.plan(0.4, 0.54, 0.95, 0, 0, sym([2]float64{0.34, 0.5}, [2]float64{0.55, 0.26}, [2]float64{0.55, -0.4}, [2]float64{0.36, -0.58})...)
	const ty, tz = 0.8, -0.2 // the trunnions
	b.both(func() {
		b.mat = paint // cheeks, as tall as a house
		b.slab(0.27, 0.42, [2]float64{-0.48, 0.52}, [2]float64{0.44, 0.52}, [2]float64{0.42, 0.64}, [2]float64{0.0, 0.99}, [2]float64{-0.3, 1.02}, [2]float64{-0.5, 0.74})
		b.mat = steel
		b.cylX(24, 0.36, ty, tz, 0.13, 0.2)
		if !b.some() {
			return
		}
		b.mat = dark
		b.cylX(24, 0.45, ty, tz, 0.08, 0.05)
		b.mat = armor
		b.slab(0.42, 0.455, [2]float64{-0.4, 0.54}, [2]float64{0.36, 0.54}, [2]float64{0.34, 0.62}, [2]float64{0.27, 0.68}, [2]float64{-0.36, 0.68})
		b.mat = glow
		b.box(0.457, 0.63, 0, 0.012, 0.026, 0.4)
		b.mat = hazard
		b.box(0.457, 0.57, -0.03, 0.012, 0.03, 0.56)
		b.mat = copper // power to the breech
		b.pipe(10, 0.024, V(0.42, 0.5, -0.49), V(0.42, 0.7, -0.5), V(0.2, 0.7, -0.5))
		b.whip(0.36, 1.0, -0.2, 0.4)
	})
	if b.some() {
		b.mat = hullGrey // the gunners' cabin
		b.taper(-0.56, 0.6, 0.12, 0.18, 0.16, 0.28, 0.86, 0.88, 0)
		b.mat = glass
		b.box(-0.56, 0.62, 0.252, 0.12, 0.06, 0.02)
		b.mat = dark // the hoist behind the breech, a shell on it
		b.slab(0.12, 0.17, [2]float64{-0.7, 0.42}, [2]float64{-0.52, 0.42}, [2]float64{-0.5, 0.6}, [2]float64{-0.68, 0.6})
		b.slab(-0.17, -0.12, [2]float64{-0.7, 0.42}, [2]float64{-0.52, 0.42}, [2]float64{-0.5, 0.6}, [2]float64{-0.68, 0.6})
	}
	b.group = Barrel
	b.with(move(V(0, ty, tz)).mul(rotX(48)), func() { // +Y runs up the barrel, +Z under it
		b.mat = dark // breech block
		b.taper(0, -0.38, 0, 0.36, 0.26, 0.36, 1.1, 1.1, 0)
		b.mat = paint
		b.box(0, -0.05, 0, 0.46, 0.44, 0.42)
		b.mat = gunmetal
		b.lathe(32, [2]float64{0.18, 0.16}, [2]float64{0.18, 0.24}, [2]float64{0.142, 0.28}, [2]float64{0.142, 0.52}, [2]float64{0.108, 0.56}, [2]float64{0.104, 0.86}, [2]float64{0.086, 0.89}, [2]float64{0.079, 1.33})
		b.mat = dark
		b.lathe(32, [2]float64{0.079, 1.31}, [2]float64{0.12, 1.33}, [2]float64{0.12, 1.365}, [2]float64{0.088, 1.37}, [2]float64{0.088, 1.39}, [2]float64{0.12, 1.395}, [2]float64{0.12, 1.475}, [2]float64{0.066, 1.475}, [2]float64{0.062, 1.35}, [2]float64{0, 1.35})
		b.muzzleAt(0, 1.48, 0)
		if !b.some() {
			return
		}
		b.mat = black
		b.at(0, 1.35, 0, func() { b.disc(24, 0.062, 0.01) })
		b.mat = glow // rings that charge up the barrel
		for i := range 3 {
			b.band(32, 0.142, 0.31+0.06*float64(i), 0.026, 0.012)
			b.band(32, 0.107-0.001*float64(i), 0.63+0.075*float64(i), 0.018, 0.009)
		}
		b.mat = hazard
		b.band(32, 0.12, 1.42, 0.03, 0.005)
		b.mat = armor // collars where the sections meet
		b.band(32, 0.142, 0.5, 0.045, 0.016)
		b.band(32, 0.104, 0.85, 0.04, 0.014)
		// The brace over the barrel: a post, and stays to breech and muzzle.
		b.mat = paint
		b.taper(0, 0.25, -0.22, 0.13, 0.12, 0.12, 0.85, 0.85, 0)
		b.both(func() {
			b.mat = paintDark
			b.rod(8, 0.02, V(0.05, 0.27, -0.24), V(0.012, 0.42, -0.42))
			b.mat = steel
			b.rod(6, 0.011, V(0.012, 0.42, -0.42), V(0.045, 0.875, -0.105))
			b.rod(6, 0.011, V(0.012, 0.42, -0.42), V(0.02, 1.33, -0.112))
			b.rod(6, 0.011, V(0.012, 0.42, -0.42), V(0.12, -0.24, -0.2))
			// Recoil cylinders each side.
			b.mat = gunmetal
			b.at(0.235, 0.02, 0.02, func() {
				b.lathe(18, [2]float64{0.065, 0}, [2]float64{0.065, 0.36}, [2]float64{0.046, 0.39}, [2]float64{0, 0.39})
			})
			b.mat = steel
			b.rod(12, 0.03, V(0.235, 0.38, 0.02), V(0.2, 0.52, 0.02))
			b.mat = armor
			b.box(0.17, 0.525, 0.02, 0.13, 0.05, 0.085)
			b.ram(0.042, V(0.12, 0.02, 0.4), V(0.08, 0.46, 0.135))
		})
		b.mat = armor // plates on the cradle
		b.box(0, -0.05, -0.22, 0.3, 0.3, 0.03)
		b.mat = hazard
		b.box(0, -0.23, -0.22, 0.36, 0.035, 0.03)
		b.mat = furnace
		b.box(0, -0.36, -0.195, 0.22, 0.035, 0.012)
		b.box(0, -0.42, -0.19, 0.17, 0.026, 0.012)
	})
	return b.finish(aoRays(lod), 0.5)
}
