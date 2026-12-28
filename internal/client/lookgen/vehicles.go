package lookgen

import "math"

// Skyhook is the mobile anti-air launcher: a low tracked hull under a
// turntable with four missile tubes and a radar.
func Skyhook(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.tracks(trackSpec{x: 0.62, w: 0.25, z0: -0.66, z1: 0.68, cy: 0.2, r: 0.175, wheels: 5, wheelR: 0.12})
	b.group = Body
	b.mat = dark
	b.slab(-0.47, 0.47, [2]float64{-0.8, 0.18}, [2]float64{0.66, 0.15}, [2]float64{0.92, 0.32}, [2]float64{0.88, 0.4}, [2]float64{-0.86, 0.4})
	b.mat = armor
	b.both(func() {
		b.slab(0.46, 0.77, [2]float64{-0.84, 0.4}, [2]float64{0.78, 0.4}, [2]float64{0.78, 0.435}, [2]float64{-0.84, 0.435})
		b.slab(0.48, 0.76, [2]float64{0.78, 0.4}, [2]float64{0.96, 0.28}, [2]float64{0.975, 0.31}, [2]float64{0.78, 0.435})
	})
	b.mat = paint
	b.slab(-0.56, 0.56, [2]float64{-0.86, 0.41}, [2]float64{0.9, 0.41}, [2]float64{0.62, 0.56}, [2]float64{-0.8, 0.57})
	if b.some() {
		slope := math.Atan2(0.15, 0.28) * 180 / math.Pi
		b.both(func() {
			b.with(move(V(0.27, 0.495, 0.765)).mul(rotX(slope)), func() {
				b.mat = paint
				b.taper(0, 0.012, 0, 0.46, 0.035, 0.27, 0.94, 0.9, 0)
				b.bolts(0, 0.03, 0, 0.38, 0.2, 0.013)
			})
			for i := range 3 {
				b.mat = paint
				if i == 1 {
					b.mat = paintDark
				}
				b.with(move(V(0.775, 0.33, -0.52+float64(i)*0.52)).mul(rotZ(4)), func() {
					b.slab(0, 0.032, [2]float64{-0.24, -0.11}, [2]float64{0.21, -0.11}, [2]float64{0.25, -0.06}, [2]float64{0.25, 0.1}, [2]float64{-0.24, 0.1})
				})
			}
			b.lamp(0.6, 0.47, 0.82, 0.03, glowWarm)
			b.mat = glowRed
			b.box(0.62, 0.48, -0.87, 0.09, 0.026, 0.02)
			// Reload crates on the fenders.
			b.mat = armor
			b.taper(0.66, 0.5, -0.42, 0.16, 0.13, 0.46, 0.95, 0.97, 0)
			b.mat = hazard
			b.box(0.66, 0.5, -0.42, 0.164, 0.024, 0.462)
			b.mat = gunmetal
			b.astern(0.4, 0.48, -0.84, func() {
				b.lathe(14, [2]float64{0, 0}, [2]float64{0.045, 0}, [2]float64{0.045, 0.12}, [2]float64{0.034, 0.12}, [2]float64{0.032, 0.05}, [2]float64{0, 0.05})
				b.exhaustAt(0, 0.13, 0)
			})
		})
		b.vent(0, 0.572, -0.68, 0.7, 0.2)
		b.mat = armor
		b.at(0, 0.55, 0.5, func() {
			b.lathe(22, [2]float64{0.13, 0}, [2]float64{0.13, 0.03}, [2]float64{0.11, 0.045}, [2]float64{0, 0.05})
		})
	}

	// Turntable and the launcher's cradle.
	b.group = Turret
	b.at(0, 0.565, -0.1, func() {
		b.mat = gunmetal
		b.lathe(32, [2]float64{0.45, 0}, [2]float64{0.45, 0.05}, [2]float64{0.4, 0.08}, [2]float64{0, 0.08})
	})
	b.mat = paint
	b.plan(0.64, 0.8, 0.86, 0, -0.18, sym([2]float64{0.2, 0.2}, [2]float64{0.37, 0.04}, [2]float64{0.37, -0.4}, [2]float64{0.26, -0.56})...)
	b.both(func() {
		b.mat = armor
		b.slab(0.36, 0.42, [2]float64{-0.32, 0.68}, [2]float64{0.06, 0.68}, [2]float64{0.0, 0.98}, [2]float64{-0.2, 0.98})
		b.mat = steel
		b.cylX(18, 0.4, 0.92, -0.1, 0.07, 0.07)
		if b.some() {
			b.mat = glow
			b.box(0.424, 0.8, -0.13, 0.008, 0.018, 0.16)
		}
	})
	// Radar.
	b.mat = gunmetal
	b.rod(12, 0.045, V(0, 0.76, -0.6), V(0, 1.42, -0.62))
	if b.some() {
		b.mat = dark
		b.box(0, 0.86, -0.6, 0.16, 0.2, 0.14)
		b.ram(0.016, V(0, 0.95, -0.52), V(0, 1.28, -0.58))
	}
	b.with(move(V(0, 1.42, -0.6)).mul(rotX(58)), func() { b.dish(0.3) })
	b.whip(0.28, 0.79, -0.5, 0.5)

	// Four tubes in a box, resting low; aiming lifts them.
	b.group = Barrel
	b.with(move(V(0, 0.92, -0.1)).mul(rotX(-28)), func() {
		b.mat = dark
		b.box(0, 0.02, 0.02, 0.66, 0.1, 0.44)
		b.both(func() {
			b.mat = paint
			b.slab(0.02, 0.34, [2]float64{-0.24, 0.05}, [2]float64{0.3, 0.05}, [2]float64{0.34, 0.09}, [2]float64{0.34, 0.31}, [2]float64{-0.2, 0.33}, [2]float64{-0.26, 0.26})
			for _, p := range [][2]float64{{0.1, 0.13}, {0.26, 0.13}} {
				b.ahead(p[0], p[1], 0.05, func() { b.tube(0.072, 0.72, glowRed) })
				b.ahead(p[0], p[1]+0.15, 0.0, func() { b.tube(0.072, 0.72, glowRed) })
			}
			if b.some() {
				b.mat = hazard
				b.box(0.345, 0.2, 0.08, 0.012, 0.05, 0.36)
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Wrench is the vehicle fabricator: a stubby tracked truck with a cab up
// front and a crane that ends in a build emitter.
func Wrench(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.tracks(trackSpec{x: 0.61, w: 0.27, z0: -0.5, z1: 0.52, cy: 0.2, r: 0.175, wheels: 4, wheelR: 0.12})
	b.group = Body
	b.mat = dark
	b.slab(-0.46, 0.46, [2]float64{-0.62, 0.17}, [2]float64{0.55, 0.15}, [2]float64{0.72, 0.28}, [2]float64{0.7, 0.42}, [2]float64{-0.68, 0.42})
	b.both(func() {
		b.mat = hazard
		b.slab(0.45, 0.78, [2]float64{-0.66, 0.4}, [2]float64{0.6, 0.4}, [2]float64{0.6, 0.44}, [2]float64{-0.66, 0.44})
		b.slab(0.47, 0.77, [2]float64{0.6, 0.4}, [2]float64{0.77, 0.3}, [2]float64{0.785, 0.33}, [2]float64{0.6, 0.44})
	})
	b.mat = paint
	b.box(0, 0.49, -0.06, 1.12, 0.14, 1.22)
	// Cab.
	b.mat = paint
	b.slab(-0.42, 0.42, [2]float64{0.12, 0.55}, [2]float64{0.66, 0.55}, [2]float64{0.7, 0.66}, [2]float64{0.52, 0.98}, [2]float64{0.16, 1.0})
	if b.some() {
		b.with(move(V(0, 0.83, 0.622)).mul(rotX(-29.5)), func() {
			b.mat = glass
			b.box(0, 0, 0, 0.7, 0.24, 0.02)
			b.mat = paint
			b.box(0, 0, 0.004, 0.03, 0.25, 0.024)
		})
		b.both(func() {
			b.mat = glass
			b.slab(0.418, 0.43, [2]float64{0.24, 0.72}, [2]float64{0.56, 0.72}, [2]float64{0.46, 0.91}, [2]float64{0.25, 0.92})
			b.lamp(0.3, 0.6, 0.69, 0.035, glowWarm)
			b.lamp(0.27, 1.02, 0.46, 0.026, glowWarm)
			b.mat = gunmetal
			b.rod(8, 0.012, V(0.42, 0.9, 0.5), V(0.52, 0.88, 0.54))
			b.box(0.53, 0.84, 0.54, 0.02, 0.1, 0.05)
			// Side lockers.
			b.mat = paintDark
			b.box(0.565, 0.49, -0.28, 0.03, 0.1, 0.5)
			b.mat = steel
			b.box(0.583, 0.51, -0.28, 0.01, 0.016, 0.1)
			// Outriggers.
			b.mat = hazard
			b.box(0.66, 0.5, -0.5, 0.12, 0.09, 0.09)
			b.mat = steel
			b.rod(10, 0.02, V(0.7, 0.5, -0.5), V(0.7, 0.62, -0.5))
		})
		b.mat = glowBuild // beacon
		b.at(0, 1.0, 0.3, func() {
			b.lathe(16, [2]float64{0.045, 0}, [2]float64{0.045, 0.04}, [2]float64{0.03, 0.06}, [2]float64{0, 0.065})
		})
		b.stripes(0, 0.47, 0.705, 0.86, 0.06, 0.02, 10)
		b.stripes(0, 0.49, -0.675, 1.1, 0.09, 0.02, 12)
		// Flatbed: deck plates and a load of girders.
		b.mat = deck
		b.box(0, 0.565, -0.28, 1.0, 0.02, 0.74)
		b.mat = ore
		for i := range 3 {
			b.with(move(V(0.38, 0.6+float64(i%2)*0.05, -0.42+float64(i)*0.04)).mul(rotY(90)), func() { b.box(0, 0, 0, 0.44, 0.04, 0.05) })
		}
		b.mat = armor
		b.taper(-0.36, 0.64, -0.46, 0.22, 0.14, 0.3, 0.92, 0.94, 0)
		b.exhaustAt(-0.4, 1.1, 0.06)
		b.mat = gunmetal
		b.at(-0.4, 0.56, 0.06, func() {
			b.lathe(14, [2]float64{0.04, 0}, [2]float64{0.04, 0.3}, [2]float64{0.028, 0.32}, [2]float64{0.028, 0.5}, [2]float64{0.02, 0.5}, [2]float64{0.018, 0.4}, [2]float64{0, 0.4})
		})
	}
	// Crane.
	b.group = Arm
	b.at(0, 0.57, -0.3, func() {
		b.mat = gunmetal
		b.lathe(26, [2]float64{0.24, 0}, [2]float64{0.24, 0.06}, [2]float64{0.19, 0.1}, [2]float64{0.19, 0.16}, [2]float64{0, 0.16})
		b.mat = hazard
		b.both(func() {
			b.slab(0.06, 0.1, [2]float64{-0.14, 0.12}, [2]float64{0.1, 0.12}, [2]float64{0.02, 0.34}, [2]float64{-0.12, 0.34})
		})
		b.with(move(V(0, 0.26, -0.05)).mul(rotX(-16)), func() { // boom, up and a little back
			b.mat = hazard
			b.taper(0, 0.34, 0, 0.12, 0.72, 0.16, 0.8, 0.75, 0)
			b.ram(0.03, V(0, -0.02, 0.13), V(0, 0.46, 0.09))
			if b.fine() {
				b.mat = black
				b.pipe(8, 0.013, V(0.075, 0.02, -0.02), V(0.08, 0.4, -0.05), V(0.05, 0.68, 0))
				b.mat = hazard
			}
			b.mat = dark
			b.cylX(18, 0, 0.7, 0, 0.09, 0.18)
			b.with(move(V(0, 0.7, 0)).mul(rotX(30)), func() { // jib, out over the cab
				b.mat = hazard
				b.taper(0, 0, 0.36, 0.1, 0.13, 0.74, 0.9, 0.9, 0)
				b.ram(0.024, V(0, 0.09, -0.02), V(0, 0.085, 0.4))
				b.mat = dark
				b.cylX(16, 0, -0.01, 0.76, 0.065, 0.15)
				b.with(move(V(0, -0.02, 0.77)).mul(rotX(158)), func() { b.emitter(0.095) })
			})
		})
	})
	return b.finish(aoRays(lod), 0.5)
}
