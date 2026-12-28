package lookgen

// shipHull is a boat hull from below the waterline (y < 0) to the deck, w
// wide and from z0 to z1 long, flared at the bow, with a boot stripe and a
// deck edge.
func (b *builder) shipHull(w, z0, z1, h float64) {
	line := func(k float64, z1 float64) [][2]float64 {
		w := w / 2 * k
		l := z1 - z0
		return sym([2]float64{0, z1}, [2]float64{w * 0.42, z1 - l*0.13}, [2]float64{w * 0.8, z1 - l*0.27}, [2]float64{w, z1 - l*0.44}, [2]float64{w, z0 + l*0.1}, [2]float64{w * 0.82, z0})
	}
	put := func(y0, y1 float64, a, c [][2]float64) {
		lo, hi := make([]vec3, len(a)), make([]vec3, len(a))
		for i := range a {
			lo[i], hi[i] = V(a[i][0], y0, a[i][1]), V(c[i][0], y1, c[i][1])
		}
		b.loft(lo, hi)
	}
	b.mat = black
	put(-0.16, 0.035, line(0.7, z1-0.2), line(0.87, z1-0.08))
	b.mat = armor
	put(0.035, 0.07, line(0.87, z1-0.08), line(0.89, z1-0.07))
	b.mat = paint
	put(0.07, h, line(0.89, z1-0.07), line(1, z1))
	b.mat = deck
	put(h, h+0.012, line(0.95, z1-0.05), line(0.95, z1-0.05))
	if b.fine() { // guard rail along both sides
		b.mat = steel
		p := line(0.95, z1-0.05)
		b.both(func() {
			for i := 1; i < 5; i++ {
				q0, q1 := V(p[i][0], h+0.055, p[i][1]), V(p[i+1][0], h+0.055, p[i+1][1])
				b.rod(5, 0.0035, q0, q1)
				n := max(1, int(q0.Dist(q1)/0.11))
				for k := range n {
					q := q0.Lerp(q1, float64(k)/float64(n))
					b.rod(5, 0.003, V(q.X, h, q.Z), q)
				}
			}
		})
	}
}

// shipTurret is a faceted gun house of radius r on a ring, its barrels
// (offsets in X) lying along +Z. It adds to the turret and barrel groups g and g+1.
func (b *builder) shipTurret(g Group, x, y, z, r, gunR, gunL float64, back bool, off ...float64) {
	t := move(V(x, y, z))
	if back {
		t = t.mul(rotY(180))
	}
	b.with(t, func() {
		b.in(g, func() {
			b.mat = gunmetal
			b.lathe(24, [2]float64{r * 0.98, 0}, [2]float64{r * 0.98, r * 0.14}, [2]float64{r * 0.86, r * 0.2}, [2]float64{0, r * 0.2})
			b.mat = paint
			b.plan(r*0.18, r*0.86, 0.78, 0, -r*0.1, sym([2]float64{r * 0.42, r * 0.92}, [2]float64{r * 0.84, r * 0.36}, [2]float64{r * 0.84, -r * 0.5}, [2]float64{r * 0.5, -r * 1.0})...)
			if b.some() {
				b.mat = armor
				b.box(0, r*0.88, -r*0.25, r*0.7, r*0.08, r*0.6)
				b.mat = dark
				b.taper(r*0.34, r*0.98, -r*0.1, r*0.26, r*0.2, r*0.3, 0.8, 0.8, 0)
				b.mat = glow
				b.box(r*0.34, r*1.0, r*0.045, r*0.18, r*0.06, r*0.03)
				b.both(func() { b.box(r*0.8, r*0.42, -r*0.1, r*0.05, r*0.07, r*0.5) })
			}
		})
		b.in(g+1, func() {
			for _, dx := range off {
				b.mat = dark
				b.box(dx, r*0.52, r*0.72, gunR*4.2, gunR*4.2, r*0.36)
				b.ahead(dx, r*0.52, r*0.8, func() { b.gun(gunR, gunL, true) })
			}
		})
	})
}

// mast is a lattice of radar and lights standing on a ship's bridge.
func (b *builder) shipMast(y, z, h float64) {
	if !b.some() {
		b.mat = gunmetal
		b.rod(6, 0.02, V(0, y, z), V(0, y+h, z))
		return
	}
	b.mat = gunmetal
	b.both(func() { b.rod(8, 0.011, V(0.07, y, z-0.05), V(0.012, y+h*0.8, z)) })
	b.rod(8, 0.011, V(0, y, z+0.08), V(0, y+h, z))
	b.rod(6, 0.007, V(-0.13, y+h*0.62, z), V(0.13, y+h*0.62, z))
	b.rod(6, 0.006, V(-0.09, y+h*0.78, z), V(0.09, y+h*0.78, z))
	b.mat = armor
	b.box(0, y+h*0.48, z+0.03, 0.2, 0.05, 0.04)
	b.at(0, y+h*0.62, z+0.02, func() {
		b.lathe(14, [2]float64{0.03, 0}, [2]float64{0.045, 0.03}, [2]float64{0.03, 0.07}, [2]float64{0, 0.08})
	})
	b.mat = glowRed
	b.at(0, y+h, z, func() { b.ball(8, 0.014) })
}

// Sentinel is the frigate.
func Sentinel(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.17
	b.group = Body
	b.shipHull(0.82, -1.1, 1.12, 0.29)
	const d = 0.3
	// Bridge: stepped, with a band of windows.
	b.mat = hullGrey
	b.plan(d, d+0.17, 0.95, 0, -0.25, sym([2]float64{0.17, 0.1}, [2]float64{0.27, -0.02}, [2]float64{0.27, -0.58}, [2]float64{0.2, -0.66})...)
	b.mat = paint
	b.plan(d+0.17, d+0.3, 0.88, 0, -0.18, sym([2]float64{0.13, 0.04}, [2]float64{0.21, -0.06}, [2]float64{0.21, -0.34}, [2]float64{0.15, -0.4})...)
	if b.some() {
		b.mat = glass
		b.plan(d+0.215, d+0.262, 0.975, 0, -0.18, sym([2]float64{0.131, 0.042}, [2]float64{0.212, -0.058}, [2]float64{0.212, -0.26})...)
		b.mat = glowWarm
		b.both(func() {
			for i := range 4 {
				b.box(0.267, d+0.1, -0.14-float64(i)*0.11, 0.008, 0.02, 0.045)
			}
			// Missile boxes and life rafts.
			b.mat = dark
			b.with(move(V(0.19, d+0.21, -0.56)).mul(rotX(-24)), func() {
				b.box(0, 0, 0, 0.11, 0.08, 0.2)
				b.mat = hazard
				b.box(0, 0, 0.09, 0.114, 0.084, 0.014)
			})
			b.mat = hullGrey
			b.ahead(0.33, d+0.045, -0.5, func() {
				b.lathe(12, [2]float64{0, 0}, [2]float64{0.03, 0.01}, [2]float64{0.03, 0.11}, [2]float64{0, 0.12})
			})
			b.whip(0.16, d+0.3, -0.3, 0.3)
			b.mat = gunmetal // anchor
			b.box(0.225, 0.2, 0.83, 0.02, 0.08, 0.04)
		})
		// Helipad astern.
		b.mat = dark
		b.at(0, d+0.012, -0.86, func() { b.disc(24, 0.2, 0.012) })
		b.mat = hazard
		b.at(0, d+0.02, -0.86, func() {
			b.lathe(24, [2]float64{0.15, 0}, [2]float64{0.17, 0.006}, [2]float64{0.15, 0.006})
			b.box(0, 0.004, 0, 0.03, 0.006, 0.16)
		})
		// Hatches and vents forward.
		b.mat = armor
		b.box(0, d+0.02, 0.17, 0.16, 0.025, 0.1)
		b.vent(0, d+0.02, 0.76, 0.12, 0.08)
	}
	b.mat = gunmetal
	b.at(0, d+0.17, -0.5, func() {
		b.lathe(18, [2]float64{0.085, 0}, [2]float64{0.07, 0.17}, [2]float64{0.078, 0.18}, [2]float64{0.078, 0.21}, [2]float64{0.058, 0.21}, [2]float64{0.055, 0.12}, [2]float64{0, 0.12})
		b.exhaustAt(0, 0.23, 0)
	})
	b.shipMast(d+0.29, -0.2, 0.5)
	b.shipTurret(Turret, 0, d, 0.45, 0.17, 0.03, 0.42, false, 0)
	return b.finish(aoRays(lod), 0.4)
}

// Cutlass is the destroyer: long, with gun houses fore and aft.
func Cutlass(lod int) *Model {
	b := newBuilder(lod, 0.007)
	b.maxLen = 0.17
	b.group = Body
	b.shipHull(0.76, -1.15, 1.18, 0.31)
	const d = 0.32
	b.mat = hullGrey
	b.plan(d, d+0.15, 0.96, 0, -0.1, sym([2]float64{0.16, 0.3}, [2]float64{0.26, 0.16}, [2]float64{0.26, -0.5}, [2]float64{0.2, -0.58})...)
	b.mat = paint
	b.plan(d+0.15, d+0.28, 0.9, 0, 0.02, sym([2]float64{0.13, 0.22}, [2]float64{0.21, 0.1}, [2]float64{0.21, -0.2}, [2]float64{0.16, -0.26})...)
	b.mat = hullGrey
	b.plan(d+0.28, d+0.38, 0.85, 0, 0.02, sym([2]float64{0.1, 0.16}, [2]float64{0.16, 0.06}, [2]float64{0.16, -0.12}, [2]float64{0.11, -0.16})...)
	if b.some() {
		b.mat = glass
		b.plan(d+0.32, d+0.355, 0.97, 0, 0.02, sym([2]float64{0.099, 0.157}, [2]float64{0.157, 0.058}, [2]float64{0.157, -0.08})...)
		b.both(func() {
			b.mat = glowWarm
			for i := range 7 {
				b.box(0.257, d+0.085, 0.08-float64(i)*0.085, 0.008, 0.016, 0.034)
			}
			// Secondary batteries on the wings of the bridge.
			b.at(0.3, d, -0.02, func() {
				b.mat = gunmetal
				b.disc(14, 0.055, 0.03)
				b.mat = armor
				b.taper(0, 0.065, 0, 0.08, 0.07, 0.1, 0.7, 0.7, 0)
				b.mat = dark
				b.ahead(0, 0.065, 0.04, func() { b.disc(8, 0.01, 0.12) })
			})
			b.mat = dark // torpedo tubes
			b.with(move(V(0.24, d+0.05, -0.66)).mul(rotY(28)), func() {
				for k := range 3 {
					b.ahead(-0.045+float64(k)*0.045, 0, -0.12, func() {
						b.lathe(10, [2]float64{0, 0}, [2]float64{0.02, 0}, [2]float64{0.02, 0.24}, [2]float64{0.014, 0.24}, [2]float64{0, 0.2})
					})
				}
			})
			b.mat = gunmetal
			b.box(0.2, 0.22, 0.88, 0.016, 0.07, 0.035)
			b.whip(0.14, d+0.28, -0.2, 0.28)
			b.mat = hullGrey
			for i := range 2 {
				b.ahead(0.31, d+0.035, -0.32-float64(i)*0.13, func() {
					b.lathe(12, [2]float64{0, 0}, [2]float64{0.024, 0.01}, [2]float64{0.024, 0.09}, [2]float64{0, 0.1})
				})
			}
		})
		// Vertical launch cells ahead of the bridge.
		b.mat = dark
		b.box(0, d+0.02, 0.36, 0.2, 0.03, 0.12)
		b.mat = armor
		for i := range 4 {
			for k := range 2 {
				b.box(-0.072+float64(i)*0.048, d+0.038, 0.335+float64(k)*0.05, 0.036, 0.012, 0.038)
			}
		}
		b.vent(0, d+0.02, 0.92, 0.1, 0.08)
	}
	b.mat = gunmetal
	for i := range 2 { // two raked funnels
		b.with(move(V(0, d+0.14, -0.3-float64(i)*0.17)).mul(rotX(-10)), func() {
			b.lathe(18, [2]float64{0.075, 0}, [2]float64{0.062, 0.2}, [2]float64{0.07, 0.21}, [2]float64{0.07, 0.24}, [2]float64{0.05, 0.24}, [2]float64{0.048, 0.14}, [2]float64{0, 0.14})
			b.exhaustAt(0, 0.26, 0)
			if b.some() {
				old := b.mat
				b.mat = paint
				b.band(18, 0.066, 0.12, 0.04, 0.004)
				b.mat = old
			}
		})
	}
	b.shipMast(d+0.37, -0.02, 0.42)
	b.shipTurret(Turret, 0, d, 0.6, 0.175, 0.025, 0.4, false, -0.055, 0.055)
	b.shipTurret(Turret2, 0, d, -0.86, 0.155, 0.022, 0.33, true, -0.05, 0.05)
	return b.finish(aoRays(lod), 0.35)
}

// Shipwright is the naval fabricator: a wide workboat with a big crane.
func Shipwright(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.17
	b.group = Body
	b.shipHull(1.02, -0.92, 0.95, 0.29)
	const d = 0.3
	if b.some() {
		b.both(func() { b.stripes(0, 0, 0, 0.001, 0.001, 0.001, 0) })
		b.mat = hazard
		b.both(func() { b.box(0.47, d+0.02, 0.0, 0.03, 0.035, 0.9) })
		b.mat = armor // deck plates and a hold hatch
		b.box(0, d+0.02, 0.5, 0.5, 0.02, 0.22)
		b.stripes(0, d+0.032, 0.5, 0.46, 0.01, 0.05, 8)
		b.both(func() {
			b.mat = paintDark // containers
			b.taper(0.33, d+0.075, -0.16, 0.18, 0.13, 0.3, 0.98, 0.98, 0)
			b.mat = ore
			b.rod(10, 0.035, V(0.33, d+0.04, 0.05), V(0.33, d+0.04, 0.38))
			b.rod(10, 0.035, V(0.25, d+0.04, 0.05), V(0.25, d+0.04, 0.38))
			b.rod(10, 0.035, V(0.29, d+0.1, 0.05), V(0.29, d+0.1, 0.38))
			b.mat = rubber // fenders over the side
			for i := range 4 {
				b.ahead(0.515, 0.17, -0.5+float64(i)*0.26, func() { b.disc(12, 0.035, 0.12) })
			}
		})
	}
	// Wheelhouse aft.
	b.mat = hullGrey
	b.plan(d, d+0.2, 0.96, 0, -0.62, sym([2]float64{0.24, -0.4}, [2]float64{0.31, -0.48}, [2]float64{0.31, -0.78}, [2]float64{0.24, -0.84})...)
	b.mat = paint
	b.plan(d+0.2, d+0.38, 0.9, 0, -0.62, sym([2]float64{0.19, -0.42}, [2]float64{0.25, -0.5}, [2]float64{0.25, -0.72}, [2]float64{0.18, -0.78})...)
	if b.some() {
		b.mat = glass
		b.plan(d+0.27, d+0.33, 0.97, 0, -0.62, sym([2]float64{0.189, -0.417}, [2]float64{0.249, -0.497}, [2]float64{0.249, -0.7})...)
		b.both(func() { b.lamp(0.12, d+0.4, -0.45, 0.026, glowWarm) })
		b.mat = glowBuild
		b.at(0, d+0.38, -0.6, func() { b.lathe(14, [2]float64{0.035, 0}, [2]float64{0.035, 0.03}, [2]float64{0, 0.05}) })
		b.whip(-0.14, d+0.38, -0.68, 0.36)
	}
	// Crane.
	b.group = Arm
	b.at(0, d, 0.2, func() {
		b.mat = gunmetal
		b.lathe(26, [2]float64{0.19, 0}, [2]float64{0.19, 0.06}, [2]float64{0.15, 0.1}, [2]float64{0.13, 0.26}, [2]float64{0, 0.26})
		b.mat = hazard
		b.both(func() {
			b.slab(0.06, 0.095, [2]float64{-0.13, 0.2}, [2]float64{0.1, 0.2}, [2]float64{0.05, 0.38}, [2]float64{-0.08, 0.38})
		})
		b.with(move(V(0, 0.32, 0)).mul(rotX(48)), func() {
			b.mat = hazard
			b.taper(0, 0.34, 0, 0.1, 0.7, 0.13, 0.7, 0.7, 0)
			b.ram(0.026, V(0, -0.02, 0.1), V(0, 0.42, 0.07))
			if b.fine() {
				b.mat = black
				b.pipe(8, 0.011, V(0.06, 0, -0.03), V(0.065, 0.4, -0.05), V(0.04, 0.66, 0))
			}
			b.mat = dark
			b.cylX(16, 0, 0.7, 0, 0.07, 0.15)
			b.with(move(V(0, 0.7, 0)).mul(rotX(78)), func() { b.emitter(0.09) })
		})
	})
	return b.finish(aoRays(lod), 0.45)
}
