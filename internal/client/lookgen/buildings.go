package lookgen

import "math"

// Extractor is the metal extractor: a drill head turning over a glowing shaft.
func Extractor(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.02)
	b.mat = dark
	b.at(0, 0.05, 0, func() {
		b.lathe(36, [2]float64{0.9, 0}, [2]float64{0.88, 0.07}, [2]float64{0.62, 0.09}, [2]float64{0, 0.09})
	})
	// Four braced legs around the shaft.
	for i := range 4 {
		b.with(rotY(45+90*float64(i)), func() {
			b.mat = paint
			b.slab(-0.11, 0.11, [2]float64{0.42, 0.1}, [2]float64{0.86, 0.1}, [2]float64{0.84, 0.26}, [2]float64{0.5, 0.62}, [2]float64{0.4, 0.62})
			if b.some() {
				b.mat = armor
				b.slab(-0.13, 0.13, [2]float64{0.62, 0.08}, [2]float64{0.9, 0.08}, [2]float64{0.89, 0.2}, [2]float64{0.66, 0.2})
				b.mat = glow
				b.with(move(V(0, 0.45, 0.688)).mul(rotX(-46.6)), func() { b.box(0, 0, 0, 0.09, 0.2, 0.012) })
				b.ram(0.026, V(0, 0.2, 0.5), V(0, 0.7, 0.3))
				b.bolts(0, 0.2, 0.78, 0.18, 0.12, 0.014)
			}
		})
	}
	b.mat = gunmetal
	b.at(0, 0.1, 0, func() {
		b.lathe(30, [2]float64{0.36, 0}, [2]float64{0.36, 0.08}, [2]float64{0.3, 0.12}, [2]float64{0.3, 0.42}, [2]float64{0.34, 0.45}, [2]float64{0.34, 0.54}, [2]float64{0.2, 0.58}, [2]float64{0.2, 1.1}, [2]float64{0.26, 1.13}, [2]float64{0.26, 1.2}, [2]float64{0, 1.2})
		if b.some() {
			b.mat = engineHot // molten metal behind the grating
			for i := range 3 {
				b.band(30, 0.302, 0.17+float64(i)*0.08, 0.035, 0.004)
			}
			b.mat = hazard
			b.band(30, 0.34, 0.47, 0.04, 0.006)
		}
	})
	b.mat = paint // the cap
	b.at(0, 1.3, 0, func() {
		b.lathe(30, [2]float64{0.3, 0}, [2]float64{0.36, 0.05}, [2]float64{0.3, 0.16}, [2]float64{0.14, 0.24}, [2]float64{0.08, 0.36}, [2]float64{0, 0.38})
		b.mat = glowRed
		b.at(0, 0.39, 0, func() { b.ball(10, 0.028) })
	})
	if b.some() {
		b.mat = copper
		b.pipe(10, 0.03, V(0.28, 0.4, 0.1), V(0.56, 0.4, 0.1), V(0.56, 0.12, 0.1), V(0.78, 0.12, 0.1))
		b.mat = ore // ingots by the outlet
		b.box(0.72, 0.15, -0.12, 0.12, 0.05, 0.2)
		b.box(0.72, 0.2, -0.12, 0.1, 0.05, 0.16)
	}
	// The turning head: four arms with scoops, and counterweights.
	b.in(Rotor, func() {
		b.at(0, 0.82, 0, func() {
			b.mat = dark
			b.lathe(26, [2]float64{0.21, -0.1}, [2]float64{0.29, -0.08}, [2]float64{0.29, 0.08}, [2]float64{0.21, 0.1})
			b.round(4, func(i int) {
				b.mat = hazard
				b.taper(0, 0, 0.42, 0.1, 0.12, 0.36, 0.8, 0.95, 0)
				if b.some() {
					b.mat = gunmetal
					b.taper(0, -0.06, 0.6, 0.18, 0.2, 0.12, 0.7, 0.6, -0.02)
					b.mat = steel
					b.box(0, -0.17, 0.62, 0.17, 0.035, 0.05)
				}
			})
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Generator is the energy plant: a caged fusion core between solar petals.
func Generator(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.group = Body
	b.slabFoot(1.66, 1.66)
	b.mat = dark
	b.box(0, 0.1, 0, 1.5, 0.08, 1.5)
	b.mat = armor
	b.taper(0, 0.2, 0, 1.0, 0.14, 1.0, 0.86, 0.86, 0)
	b.mat = paint
	b.at(0, 0.26, 0, func() {
		b.lathe(32, [2]float64{0.42, 0}, [2]float64{0.42, 0.1}, [2]float64{0.33, 0.2}, [2]float64{0.3, 0.72}, [2]float64{0.36, 0.8}, [2]float64{0.36, 0.9}, [2]float64{0.22, 0.95}, [2]float64{0, 0.95})
		if b.some() {
			b.mat = glow
			for i := range 4 {
				b.band(32, 0.315, 0.3+float64(i)*0.1, 0.022, 0.006)
			}
			b.mat = gunmetal
			b.round(4, func(int) { b.with(rotY(45), func() { b.taper(0.345, 0.45, 0, 0.07, 0.62, 0.1, 0.8, 0.8, 0) }) })
		}
	})
	// The core in its cage.
	b.at(0, 1.48, 0, func() {
		b.mat = Mat{Col: [3]uint8{120, 226, 255}, Rough: 0.3, Emit: 3.2}
		b.ball(28, 0.235)
		b.mat = gunmetal
		n := 3
		if !b.some() {
			n = 2
		}
		for i := range n {
			b.with(rotY(float64(i)*180/float64(n)).mul(rotX(90)), func() {
				b.at(0, -0.025, 0, func() {
					b.lathe(30, [2]float64{0.27, 0}, [2]float64{0.31, 0}, [2]float64{0.31, 0.05}, [2]float64{0.27, 0.05}, [2]float64{0.27, 0})
				})
			})
		}
		b.mat = paintDark
		b.at(0, 0.27, 0, func() {
			b.lathe(18, [2]float64{0.1, 0}, [2]float64{0.1, 0.04}, [2]float64{0.05, 0.09}, [2]float64{0, 0.1})
		})
	})
	b.round(4, func(int) { // petals
		b.mat = gunmetal
		b.rod(10, 0.035, V(0, 0.3, 0.48), V(0, 0.62, 0.72))
		b.with(move(V(0, 0.76, 0.8)).mul(rotX(-62)), func() {
			b.mat = armor
			b.box(0, 0, 0, 0.94, 0.035, 0.9)
			b.mat = solar
			if !b.some() {
				b.box(0, 0.022, 0, 0.88, 0.012, 0.84)
				return
			}
			for i := range 4 {
				for k := range 4 {
					b.box(-0.33+float64(i)*0.22, 0.022, -0.315+float64(k)*0.21, 0.205, 0.012, 0.195)
				}
			}
			b.mat = paint
			b.both(func() { b.box(0.475, 0, 0, 0.03, 0.06, 0.9) })
			b.mat = dark
			b.box(0, -0.03, 0, 0.5, 0.04, 0.12)
		})
		if b.some() {
			b.mat = copper
			b.pipe(10, 0.024, V(0.14, 0.13, 0.7), V(0.14, 0.3, 0.55), V(0.14, 0.3, 0.38))
			b.stripes(0.0, 0.142, 0.7, 0.5, 0.012, 0.05, 6)
		}
	})
	return b.finish(aoRays(lod), 0.5)
}

// MetalStore is a banded silo.
func MetalStore(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.group = Body
	b.plinth(1.02)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(40, [2]float64{0.86, 0}, [2]float64{0.86, 0.06}, [2]float64{0.8, 0.09}, [2]float64{0.8, 0.88}, [2]float64{0.74, 0.97}, [2]float64{0.4, 1.06}, [2]float64{0, 1.06})
		b.mat = paint
		b.band(40, 0.8, 0.14, 0.17, 0.05)
		b.band(40, 0.8, 0.62, 0.17, 0.05)
	})
	b.mat = paintDark
	b.at(0, 1.08, 0, func() {
		b.lathe(28, [2]float64{0.36, 0}, [2]float64{0.36, 0.07}, [2]float64{0.28, 0.12}, [2]float64{0, 0.13})
	})
	if b.some() {
		b.round(10, func(i int) { // buttresses, with gauges between some
			b.mat = gunmetal
			b.box(0, 0.5, 0.82, 0.07, 0.84, 0.07)
			b.mat = steel
			b.with(move(V(0, 0.27, 0.855)).mul(rotX(90)), func() { b.bolt(0, 0, 0, 0.016) })
			b.with(move(V(0, 0.76, 0.855)).mul(rotX(90)), func() { b.bolt(0, 0, 0, 0.016) })
			if i%5 == 0 {
				b.with(rotY(18), func() {
					b.mat = black
					b.box(0, 0.5, 0.81, 0.22, 0.22, 0.03)
					b.mat = glowWarm
					for k := range 4 {
						b.box(0, 0.425+float64(k)*0.05, 0.828, 0.16, 0.026, 0.01)
					}
				})
			}
		})
		b.with(rotY(126), func() { b.ladder(0, 0.08, 1.0, 0.875, 0.14) })
		b.with(rotY(234), func() { // loading hatch with spilled ingots
			b.mat = dark
			b.box(0, 0.24, 0.83, 0.34, 0.3, 0.08)
			b.stripes(0, 0.41, 0.85, 0.36, 0.04, 0.07, 6)
			b.mat = ore
			for k := range 5 {
				b.with(move(V(-0.12+float64(k%3)*0.12, 0.08+0.05*float64(k/3), 0.92)).mul(rotY(float64(k)*7)), func() { b.taper(0, 0, 0, 0.1, 0.05, 0.13, 0.8, 0.86, 0) })
			}
		})
		var pts []vec3
		for i := range 13 {
			a := 2 * math.Pi * float64(i) / 12
			pts = append(pts, V(0.66*math.Cos(a), 1.0, 0.66*math.Sin(a)))
		}
		b.rail(0.1, pts...)
		b.mat = gunmetal
		b.at(0.0, 1.2, 0, func() {
			b.round(3, func(int) { b.box(0.1, 0.02, 0, 0.18, 0.04, 0.03) })
			b.disc(16, 0.05, 0.06)
		})
	}
	return b.finish(aoRays(lod), 0.5)
}

// EnergyStore is a stack of glowing cells in a frame.
func EnergyStore(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.group = Body
	b.slabFoot(1.56, 1.56)
	b.mat = dark
	b.box(0, 0.1, 0, 1.38, 0.08, 1.38)
	b.mat = paint
	b.at(0, 0.13, 0, func() {
		b.lathe(32, [2]float64{0.52, 0}, [2]float64{0.52, 0.12}, [2]float64{0.42, 0.22}, [2]float64{0, 0.22})
	})
	b.at(0, 0.34, 0, func() { // the central cell
		b.mat = Mat{Col: [3]uint8{104, 214, 255}, Rough: 0.25, Emit: 2.0}
		b.lathe(28, [2]float64{0.25, 0}, [2]float64{0.25, 1.2}, [2]float64{0, 1.2})
		b.mat = gunmetal
		n := 5
		if !b.some() {
			n = 3
		}
		for i := range n {
			b.band(28, 0.25, 0.06+1.0*float64(i)/float64(n-1), 0.07, 0.07)
		}
	})
	b.mat = paint
	b.at(0, 1.5, 0, func() {
		b.lathe(32, [2]float64{0.42, 0}, [2]float64{0.46, 0.05}, [2]float64{0.46, 0.13}, [2]float64{0.3, 0.2}, [2]float64{0, 0.2})
		b.mat = glow
		b.at(0, 0.18, 0, func() {
			b.lathe(24, [2]float64{0.24, 0}, [2]float64{0.2, 0.12}, [2]float64{0.1, 0.19}, [2]float64{0, 0.2})
		})
	})
	b.round(4, func(i int) {
		b.with(rotY(45), func() { // corner posts
			b.mat = armor
			b.taper(0, 0.82, 0.5, 0.13, 1.42, 0.13, 0.8, 0.8, -0.06)
			if b.some() {
				b.mat = hazard
				b.box(0, 0.32, 0.52, 0.145, 0.06, 0.15)
			}
		})
		// Side capacitors.
		b.at(0, 0.14, 0.58, func() {
			b.mat = dark
			b.lathe(22, [2]float64{0.17, 0}, [2]float64{0.17, 0.08}, [2]float64{0.13, 0.11}, [2]float64{0.13, 0.5}, [2]float64{0.15, 0.53}, [2]float64{0.15, 0.6}, [2]float64{0.08, 0.66}, [2]float64{0, 0.66})
			if b.some() {
				b.mat = glow
				for k := range 3 {
					b.band(22, 0.13, 0.17+float64(k)*0.11, 0.045, 0.004)
				}
				b.mat = copper
				b.pipe(10, 0.02, V(0, 0.64, 0), V(0, 0.8, 0), V(0, 0.8, -0.3))
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// LaserTower is the ground turret: an armored drum with one long cannon.
func LaserTower(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.0)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(8, [2]float64{0.86, 0}, [2]float64{0.86, 0.12}, [2]float64{0.56, 0.34}, [2]float64{0.5, 0.36}, [2]float64{0, 0.36})
	})
	b.mat = gunmetal
	b.at(0, 0.4, 0, func() {
		b.lathe(32, [2]float64{0.48, 0}, [2]float64{0.44, 0.06}, [2]float64{0.4, 0.3}, [2]float64{0.5, 0.36}, [2]float64{0.5, 0.42}, [2]float64{0, 0.42})
		if b.some() {
			b.mat = glow
			b.band(32, 0.42, 0.13, 0.03, 0.012)
			b.band(32, 0.41, 0.2, 0.03, 0.012)
		}
	})
	if b.some() {
		b.round(4, func(int) {
			b.with(rotY(45), func() {
				b.mat = paint
				b.slab(-0.13, 0.13, [2]float64{0.44, 0.1}, [2]float64{0.9, 0.08}, [2]float64{0.88, 0.2}, [2]float64{0.52, 0.52}, [2]float64{0.42, 0.52})
				b.bolts(0, 0.0, 0, 0, 0, 0)
				b.mat = hazard
				b.box(0, 0.13, 0.91, 0.24, 0.05, 0.02)
			})
		})
		b.mat = copper
		b.pipe(10, 0.03, V(0, 0.12, -0.84), V(0, 0.3, -0.66), V(0, 0.62, -0.42))
	}
	b.group = Turret
	b.mat = dark
	b.at(0, 0.82, 0, func() { b.disc(28, 0.42, 0.05) })
	b.mat = paint
	b.plan(0.86, 1.06, 1.04, 0, -0.05, sym([2]float64{0.24, 0.46}, [2]float64{0.42, 0.24}, [2]float64{0.42, -0.32}, [2]float64{0.28, -0.54})...)
	b.plan(1.06, 1.3, 0.76, 0, -0.08, sym([2]float64{0.25, 0.48}, [2]float64{0.436, 0.25}, [2]float64{0.436, -0.33}, [2]float64{0.29, -0.56})...)
	if b.some() {
		b.both(func() {
			b.mat = armor
			b.slab(0.43, 0.49, [2]float64{-0.32, 0.9}, [2]float64{0.18, 0.9}, [2]float64{0.24, 1.0}, [2]float64{0.12, 1.2}, [2]float64{-0.26, 1.2})
			b.mat = glow
			b.box(0.493, 1.05, -0.05, 0.01, 0.026, 0.26)
			b.mat = gunmetal // coolant tanks behind
			b.at(0.2, 0.92, -0.58, func() {
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.08, 0.02}, [2]float64{0.08, 0.26}, [2]float64{0, 0.3})
			})
		})
		b.mat = armor
		b.box(0, 1.31, -0.14, 0.34, 0.04, 0.32)
		b.vent(0, 1.335, -0.2, 0.24, 0.16)
		b.mat = dark
		b.taper(0.2, 1.33, 0.1, 0.12, 0.12, 0.16, 0.85, 0.85, 0)
		b.mat = glowRed
		b.box(0.2, 1.335, 0.182, 0.07, 0.04, 0.012)
		b.whip(-0.22, 1.28, -0.3, 0.45)
	}
	b.group = Barrel
	b.mat = dark
	b.taper(0, 1.05, 0.44, 0.3, 0.26, 0.16, 0.85, 0.8, 0)
	b.both(func() { // rails above and below the barrel
		b.mat = armor
		b.taper(0.09, 1.05, 0.68, 0.035, 0.11, 0.5, 0.7, 0.9, 0)
	})
	b.ahead(0, 1.05, 0.45, func() { b.gun(0.06, 0.82, true) })
	return b.finish(aoRays(lod), 0.5)
}

// Flak is the anti-air turret: twin long guns on a bunker, resting low.
func Flak(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.04)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(12, [2]float64{0.96, 0}, [2]float64{0.94, 0.1}, [2]float64{0.76, 0.26}, [2]float64{0.7, 0.28}, [2]float64{0, 0.28})
	})
	b.mat = paint
	b.at(0, 0.32, 0, func() {
		b.lathe(32, [2]float64{0.66, 0}, [2]float64{0.66, 0.1}, [2]float64{0.58, 0.18}, [2]float64{0.56, 0.3}, [2]float64{0.5, 0.32}, [2]float64{0, 0.32})
		if b.some() {
			b.mat = glow
			b.band(32, 0.565, 0.2, 0.03, 0.01)
		}
	})
	if b.some() {
		b.round(6, func(i int) {
			b.with(move(V(0, 0.2, 0.84)).mul(rotX(-48)), func() { // ammunition hatches around the skirt
				b.mat = dark
				b.box(0, 0, 0, 0.26, 0.17, 0.05)
				b.mat = hazard
				b.box(0, 0.0, 0.026, 0.2, 0.025, 0.012)
			})
		})
	}
	b.group = Turret
	b.mat = dark
	b.at(0, 0.64, 0, func() { b.disc(28, 0.46, 0.06) })
	b.mat = paintDark
	b.plan(0.69, 0.94, 0.86, 0, -0.06, sym([2]float64{0.17, 0.34}, [2]float64{0.24, 0.2}, [2]float64{0.24, -0.34}, [2]float64{0.18, -0.46})...)
	b.both(func() {
		b.mat = paint
		b.slab(0.44, 0.54, [2]float64{-0.3, 0.69}, [2]float64{0.24, 0.69}, [2]float64{0.2, 0.96}, [2]float64{0.06, 1.1}, [2]float64{-0.14, 1.1}, [2]float64{-0.26, 0.94})
		b.mat = steel
		b.cylX(20, 0.5, 0.95, 0, 0.09, 0.12)
		if b.some() {
			b.mat = armor
			b.at(0.34, 0.7, -0.32, func() { b.disc(20, 0.1, 0.22) }) // drums
			b.mat = glow
			b.box(0.545, 0.8, -0.02, 0.01, 0.024, 0.24)
		}
	})
	b.with(move(V(0, 0.98, 0.12)), func() { // sensor
		b.mat = gunmetal
		b.lathe(22, [2]float64{0.13, -0.05}, [2]float64{0.13, 0.03}, [2]float64{0.09, 0.05}, [2]float64{0, 0.05})
		b.mat = glow
		b.at(0, 0.06, 0, func() { b.ball(20, 0.095) })
	})
	b.with(move(V(0, 0.92, -0.42)).mul(rotX(-50)), func() { b.dish(0.2) })
	b.group = Barrel
	b.with(move(V(0, 0.95, 0)).mul(rotX(-30)), func() {
		b.mat = dark
		b.cylX(20, 0, 0, 0, 0.075, 0.86)
		b.both(func() {
			b.mat = armor
			b.slab(0.22, 0.38, [2]float64{-0.3, -0.09}, [2]float64{0.3, -0.09}, [2]float64{0.36, 0.0}, [2]float64{0.28, 0.1}, [2]float64{-0.26, 0.11})
			b.ahead(0.3, 0, 0.32, func() { b.gun(0.05, 0.86, true) })
			b.ram(0.024, V(0.3, -0.13, 0.0), V(0.3, -0.075, 0.44))
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// factoryArm is a two-part builder arm hanging from the roof at the origin:
// a shoulder on X, an upper arm of length l along +Z, a forearm turned down
// by bend degrees, and an emitter.
func (b *builder) factoryArm(l, bend, k float64) {
	b.mat = dark
	b.cylX(18, 0, 0, 0, 0.062*k, 0.15*k)
	b.mat = steel
	b.cylX(14, 0, 0, 0, 0.03*k, 0.17*k)
	b.mat = hazard
	b.taper(0, 0, l/2, 0.09*k, 0.085*k, l*0.88, 0.8, 0.95, 0)
	b.ram(0.02*k, V(0, 0.062*k, 0.02), V(0, 0.062*k, l*0.8))
	b.mat = dark
	b.with(move(V(0, 0, l)), func() {
		b.cylX(16, 0, 0, 0, 0.05*k, 0.11*k)
		b.with(rotX(bend), func() {
			b.mat = hazard
			b.taper(0, 0, l*0.36, 0.065*k, 0.06*k, l*0.66, 0.85, 0.9, 0)
			b.ahead(0, 0, l*0.66, func() { b.emitter(0.042 * k) })
		})
	})
}

// BotFactory is a tall gate with two builder arms under its lintel.
func BotFactory(lod int) *Model {
	b := newBuilder(lod, 0.0095)
	b.maxLen = 0.16
	b.wear = 0.018
	b.group = Body
	b.slabFoot(1.9, 1.9)
	b.mat = dark
	b.box(0, 0.09, 0, 1.72, 0.06, 1.72)
	b.mat = armor
	b.at(0, 0.11, 0.1, func() {
		b.lathe(36, [2]float64{0.46, 0}, [2]float64{0.46, 0.03}, [2]float64{0.43, 0.045}, [2]float64{0, 0.045})
	}) // build pad
	if b.some() {
		b.mat = glowBuild
		b.at(0, 0.13, 0.1, func() { b.lathe(36, [2]float64{0.36, 0.024}, [2]float64{0.385, 0.03}, [2]float64{0.41, 0.024}) })
		b.stripes(0, 0.125, 0.83, 1.2, 0.02, 0.07, 14)
		b.mat = black
		for i := range 3 {
			b.box(0, 0.123, 0.58+float64(i)*0.08, 0.8, 0.012, 0.012)
		}
	}
	b.both(func() {
		// Towers.
		b.mat = paint
		b.taper(0.7, 0.62, -0.04, 0.36, 1.04, 0.72, 0.84, 0.86, -0.02)
		b.mat = paintDark
		b.taper(0.69, 1.3, -0.055, 0.28, 0.34, 0.58, 0.9, 0.88, 0)
		if !b.some() {
			return
		}
		b.mat = armor
		b.slab(0.52, 0.9, [2]float64{0.28, 0.1}, [2]float64{0.5, 0.1}, [2]float64{0.44, 0.44}, [2]float64{0.28, 0.72})
		for i := range 2 {
			b.with(move(V(0.872, 0.42+float64(i)*0.4, -0.05)).mul(rotZ(3)), func() {
				b.mat = paint
				b.slab(-0.005, 0.025, [2]float64{-0.27, -0.17}, [2]float64{0.27, -0.17}, [2]float64{0.27, 0.13}, [2]float64{0.22, 0.17}, [2]float64{-0.27, 0.17})
				b.mat = steel
				for _, y := range []float64{-0.12, 0.12} {
					for _, z := range []float64{-0.2, 0.2} {
						b.with(move(V(0.024, y, z)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.01) })
					}
				}
			})
		}
		b.mat = glowWarm // windows
		for i := range 3 {
			b.with(move(V(0.83, 1.3, -0.22+float64(i)*0.16)).mul(rotZ(3)), func() { b.box(0, 0, 0, 0.012, 0.08, 0.07) })
		}
		b.mat = dark // the inner face, with lit racks
		b.box(0.515, 0.66, -0.04, 0.03, 0.9, 0.52)
		b.mat = glowBuild
		for i := range 4 {
			b.box(0.497, 0.34+float64(i)*0.2, -0.04, 0.012, 0.03, 0.4)
		}
		b.mat = copper
		b.pipe(10, 0.018, V(0.6, 0.12, -0.45), V(0.6, 1.2, -0.45), V(0.3, 1.45, -0.32))
		b.mat = steel
		b.pipe(10, 0.012, V(0.66, 0.12, -0.45), V(0.66, 1.1, -0.45), V(0.66, 1.3, -0.36))
		b.ahead(0.7, 1.3, 0.21, func() {
			b.lathe(20, [2]float64{0.09, 0}, [2]float64{0.09, 0.03}, [2]float64{0.07, 0.03}, [2]float64{0.065, 0.01}, [2]float64{0, 0.01})
		})
		b.mat = glow
		b.box(0.7, 1.3, 0.228, 0.09, 0.018, 0.012)
		// Stacks on top.
		b.mat = gunmetal
		b.at(0.72, 1.46, -0.16, func() {
			b.lathe(20, [2]float64{0.07, 0}, [2]float64{0.07, 0.05}, [2]float64{0.052, 0.07}, [2]float64{0.052, 0.3}, [2]float64{0.062, 0.32}, [2]float64{0.062, 0.36}, [2]float64{0.045, 0.36}, [2]float64{0.042, 0.26}, [2]float64{0, 0.26})
			b.exhaustAt(0, 0.38, 0)
			b.mat = hazard
			b.band(20, 0.052, 0.18, 0.04, 0.003)
		})
	})
	b.with(rotY(90), func() { b.ladder(0.2, 0.12, 1.1, 0.9, 0.1) })
	// Lintel.
	b.mat = paint
	b.slab(-0.74, 0.74, [2]float64{-0.32, 1.42}, [2]float64{0.26, 1.42}, [2]float64{0.33, 1.5}, [2]float64{0.28, 1.68}, [2]float64{-0.26, 1.7}, [2]float64{-0.34, 1.6})
	if b.some() {
		b.mat = dark
		b.box(0, 1.41, 0, 1.0, 0.04, 0.4)
		b.mat = glowWarm
		b.both(func() { b.box(0.2, 1.386, -0.08, 0.2, 0.012, 0.05) })
		b.with(move(V(0, 1.59, 0.312)).mul(rotX(-15.5)), func() { b.stripes(0, 0, 0, 0.9, 0.06, 0.012, 14) })
		b.vent(0, 1.7, -0.05, 0.5, 0.26)
		b.both(func() { b.vent(0.45, 1.7, -0.05, 0.2, 0.2) })
		b.with(move(V(-0.5, 1.7, -0.14)).mul(rotY(-30)).mul(rotX(45)), func() { b.dish(0.12) })
		b.whip(0.2, 1.69, -0.2, 0.5)
		// Back: parts hopper and power unit.
		b.mat = armor
		b.taper(0, 0.42, -0.62, 0.62, 0.62, 0.4, 0.8, 0.7, 0.04)
		b.mat = dark
		b.box(0, 0.3, -0.84, 0.36, 0.26, 0.04)
		b.mat = glowBuild
		b.box(0, 0.3, -0.862, 0.26, 0.04, 0.01)
		b.mat = gunmetal
		b.taper(0, 0.78, -0.6, 0.4, 0.14, 0.26, 1.2, 1.2, 0)
	}
	b.group = Arm
	b.both(func() {
		b.with(move(V(0.3, 1.36, 0.1)).mul(rotZ(-24)).mul(rotX(64)), func() { b.factoryArm(0.44, 34, 1.15) })
	})
	return b.finish(aoRays(lod), 0.45)
}

// AirFactory is a landing pad with a control tower, a hangar and a builder.
func AirFactory(lod int) *Model {
	b := newBuilder(lod, 0.0095)
	b.maxLen = 0.17
	b.wear = 0.018
	b.group = Body
	b.plinth(1.06)
	b.mat = deck
	b.at(0, 0.05, 0, func() {
		b.lathe(48, [2]float64{1.0, 0}, [2]float64{1.0, 0.07}, [2]float64{0.96, 0.1}, [2]float64{0, 0.1})
	})
	b.mat = hullGrey // pad markings
	b.at(0.02, 0.15, 0.16, func() {
		b.lathe(44, [2]float64{0.55, 0}, [2]float64{0.57, 0.006}, [2]float64{0.6, 0.006}, [2]float64{0.62, 0})
		b.mat = paint
		b.lathe(40, [2]float64{0.34, 0}, [2]float64{0.33, 0.008}, [2]float64{0, 0.008})
		if b.some() {
			b.mat = hullGrey
			b.both(func() { b.box(0.13, 0.012, 0, 0.05, 0.01, 0.36) })
			b.box(0, 0.012, 0, 0.22, 0.01, 0.05)
			b.round(16, func(i int) {
				b.mat = glowBuild
				if i%4 == 0 {
					b.mat = glow
				}
				b.at(0.68, -0.005, 0, func() { b.lathe(8, [2]float64{0.022, 0}, [2]float64{0.016, 0.02}, [2]float64{0, 0.022}) })
			})
		}
	})
	if b.some() {
		b.round(14, func(i int) {
			if i >= 5 && i <= 9 {
				return // the hangar side
			}
			b.mat = hazard
			if i%2 == 0 {
				b.mat = armor
			}
			b.box(0, 0.12, 0.985, 0.4, 0.05, 0.04)
		})
	}
	// Hangar along the back.
	b.at(-0.16, 0, -0.62, func() {
		b.mat = paint
		b.both(func() {
			b.slab(0.4, 0.5, [2]float64{-0.27, 0.12}, [2]float64{0.3, 0.12}, [2]float64{0.26, 0.56}, [2]float64{-0.27, 0.56})
		})
		b.slab(-0.42, 0.42, [2]float64{-0.28, 0.12}, [2]float64{-0.2, 0.12}, [2]float64{-0.2, 0.56}, [2]float64{-0.28, 0.56})
		b.slab(-0.52, 0.52, [2]float64{-0.32, 0.54}, [2]float64{0.31, 0.54}, [2]float64{0.26, 0.64}, [2]float64{0.02, 0.72}, [2]float64{-0.26, 0.64})
		if !b.some() {
			return
		}
		b.mat = dark
		b.box(0, 0.34, -0.17, 0.78, 0.42, 0.04)
		b.box(0, 0.155, 0.04, 0.8, 0.02, 0.5)
		b.mat = glowWarm
		for i := range 3 {
			b.box(-0.24+float64(i)*0.24, 0.525, 0.1, 0.14, 0.014, 0.05)
		}
		b.mat = glowBuild
		b.box(0, 0.3, -0.145, 0.56, 0.026, 0.012)
		b.stripes(0, 0.575, 0.305, 0.9, 0.045, 0.02, 14)
		b.both(func() {
			b.mat = glowBuild
			b.box(0.395, 0.34, 0.24, 0.012, 0.36, 0.02)
			b.vent(0.24, 0.665, -0.12, 0.24, 0.16)
			b.with(move(V(0.505, 0.34, 0)).mul(rotZ(0)), func() {
				b.mat = armor
				b.box(0.01, 0, 0.0, 0.03, 0.3, 0.42)
				b.mat = paintDark
				b.box(0.026, 0, 0.0, 0.02, 0.18, 0.3)
			})
		})
		b.mat = paint // a spare wing waiting inside
		b.plan(0.24, 0.27, 0.95, 0, 0, [2]float64{-0.3, 0.12}, [2]float64{0.3, 0.02}, [2]float64{0.3, -0.06}, [2]float64{-0.3, -0.1})
	})
	// Control tower.
	b.at(0.72, 0.12, -0.6, func() {
		b.mat = armor
		b.lathe(20, [2]float64{0.17, 0}, [2]float64{0.16, 0.06}, [2]float64{0.105, 0.14}, [2]float64{0.1, 1.08}, [2]float64{0.17, 1.2}, [2]float64{0, 1.2})
		b.mat = paint
		b.at(0, 1.2, 0, func() {
			b.lathe(8, [2]float64{0.2, 0}, [2]float64{0.24, 0.05}, [2]float64{0.24, 0.08}, [2]float64{0, 0.08})
		})
		b.mat = glass
		b.at(0, 1.27, 0, func() { b.lathe(8, [2]float64{0.22, 0}, [2]float64{0.27, 0.15}, [2]float64{0, 0.15}) })
		b.mat = paint
		b.at(0, 1.42, 0, func() {
			b.lathe(8, [2]float64{0.29, 0}, [2]float64{0.29, 0.04}, [2]float64{0.18, 0.1}, [2]float64{0, 0.11})
		})
		if b.some() {
			b.mat = glow
			b.at(0, 1.27, 0, func() {
				b.lathe(8, [2]float64{0.21, -0.003}, [2]float64{0.232, 0.004}, [2]float64{0.232, 0.018}, [2]float64{0.21, 0.02})
			})
			b.round(3, func(int) { b.mat = paintDark; b.box(0, 0.6, 0.1, 0.05, 0.9, 0.05) })
			b.with(move(V(0, 1.52, 0)).mul(rotX(40)), func() { b.dish(0.13) })
			b.whip(0.12, 1.5, -0.1, 0.4)
			b.ladder(0, 0.1, 1.15, 0.135, 0.09)
		}
	})
	// Two builder arms that reach over the pad.
	b.with(move(V(-0.84, 0.15, -0.12)), func() { b.padArm(62) })
	b.with(move(V(0.8, 0.15, 0.02)), func() { b.padArm(-68) })
	return b.finish(aoRays(lod), 0.45)
}

// padArm is a builder arm standing on a pedestal and leaning toward heading
// yaw (degrees, + = toward +X).
func (b *builder) padArm(yaw float64) {
	b.mat = gunmetal
	b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.1, 0.05}, [2]float64{0.075, 0.08}, [2]float64{0.075, 0.2}, [2]float64{0, 0.2})
	b.with(move(V(0, 0.2, 0)).mul(rotY(yaw)).mul(rotX(-52)), func() { b.factoryArm(0.36, 78, 1.1) })
}

// NavalFactory is a dry dock open to the sea, with a gantry crane that runs
// along it.
func NavalFactory(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.18
	b.wear = 0.017
	b.group = Body
	// Piers and the head of the dock, standing in deep water.
	b.mat = concrete
	b.box(0, -0.02, -0.8, 1.96, 0.56, 0.4)
	b.both(func() { b.box(0.76, -0.05, 0.1, 0.42, 0.5, 1.78) })
	b.mat = deck
	b.box(0, 0.27, -0.8, 1.9, 0.03, 0.36)
	b.both(func() { b.box(0.76, 0.205, 0.1, 0.38, 0.02, 1.72) })
	if b.some() {
		b.both(func() {
			b.mat = steel // gantry rails
			b.box(0.7, 0.225, 0.12, 0.025, 0.02, 1.6)
			b.box(0.84, 0.225, 0.12, 0.025, 0.02, 1.6)
			b.mat = hazard
			b.box(0.565, 0.2, 0.12, 0.03, 0.03, 1.72)
			b.mat = rubber
			for i := range 6 {
				b.box(0.54, 0.04, -0.5+float64(i)*0.26, 0.05, 0.22, 0.1)
				b.box(0.98, 0.04, -0.5+float64(i)*0.26, 0.05, 0.22, 0.1)
			}
			b.mat = glowBuild
			for i := range 5 {
				b.box(0.55, 0.16, -0.36+float64(i)*0.26, 0.02, 0.03, 0.1)
			}
			b.mat = glowRed
			b.at(0.92, 0.22, 0.94, func() { b.lathe(12, [2]float64{0.03, 0}, [2]float64{0.025, 0.05}, [2]float64{0, 0.07}) })
			b.at(-0.92+0.92*2-0.24, 0.22, 0.94, func() {
				b.mat = steel
				b.lathe(12, [2]float64{0.03, 0}, [2]float64{0.022, 0.03}, [2]float64{0.035, 0.05}, [2]float64{0, 0.06})
			})
			b.rail(0.09, V(0.93, 0.215, -0.55), V(0.93, 0.215, -0.1), V(0.93, 0.215, 0.35), V(0.93, 0.215, 0.8))
			// Containers on the pier.
			b.mat = paint
			b.taper(0.89, 0.27, -0.3, 0.09, 0.1, 0.24, 0.98, 0.98, 0)
		})
		b.mat = black
		b.box(0, -0.02, -0.595, 1.1, 0.4, 0.03)
		b.mat = glowBuild
		b.box(0, 0.12, -0.577, 0.8, 0.03, 0.012)
	}
	// Workshop with a sawtooth roof.
	b.mat = paint
	b.box(0.12, 0.48, -0.82, 1.0, 0.4, 0.28)
	b.mat = armor
	for i := range 4 {
		x := -0.255 + float64(i)*0.25
		b.with(move(V(x, 0, -0.82)).mul(rotY(90)), func() {
			b.slab(-0.14, 0.14, [2]float64{-0.12, 0.68}, [2]float64{0.12, 0.68}, [2]float64{0.12, 0.7}, [2]float64{-0.1, 0.82}, [2]float64{-0.12, 0.82})
		})
	}
	if b.some() {
		b.mat = glowWarm
		for i := range 6 {
			b.box(-0.28+float64(i)*0.16, 0.56, -0.677, 0.1, 0.06, 0.012)
		}
		b.mat = dark
		b.box(0.12, 0.38, -0.675, 0.4, 0.2, 0.012)
		b.stripes(0.12, 0.49, -0.672, 0.42, 0.025, 0.016, 8)
	}
	// Control tower at the corner.
	b.at(-0.7, 0.28, -0.8, func() {
		b.mat = paint
		b.taper(0, 0.36, 0, 0.34, 0.72, 0.32, 0.82, 0.86, 0)
		b.mat = glass
		b.taper(0, 0.79, 0, 0.32, 0.13, 0.32, 1.1, 1.1, 0)
		b.mat = paint
		b.box(0, 0.88, 0, 0.42, 0.05, 0.4)
		if b.some() {
			b.mat = armor
			b.with(move(V(0, 0.4, 0.158)).mul(rotX(-2)), func() { b.box(0, 0, 0, 0.18, 0.42, 0.02) })
			b.mat = glow
			for i := range 3 {
				b.box(0, 0.28+float64(i)*0.12, 0.172, 0.12, 0.02, 0.012)
			}
			b.with(move(V(0.08, 0.92, 0)).mul(rotX(48)), func() { b.dish(0.12) })
			b.whip(-0.12, 0.9, -0.1, 0.4)
		}
	})
	b.mat = gunmetal
	b.at(0.5, 0.7, -0.9, func() {
		b.lathe(18, [2]float64{0.07, 0}, [2]float64{0.055, 0.34}, [2]float64{0.064, 0.36}, [2]float64{0.064, 0.4}, [2]float64{0.046, 0.4}, [2]float64{0.044, 0.3}, [2]float64{0, 0.3})
		b.exhaustAt(0, 0.42, 0)
	})
	// Gantry crane.
	b.group = Arm
	b.at(0, 0, 0.2, func() {
		b.both(func() {
			b.mat = dark
			b.box(0.77, 0.27, 0, 0.2, 0.07, 0.4)
			b.mat = paint
			b.rod(12, 0.036, V(0.77, 0.29, 0.16), V(0.75, 1.14, 0.05))
			b.rod(12, 0.036, V(0.77, 0.29, -0.16), V(0.75, 1.14, -0.05))
			if b.some() {
				b.mat = armor
				b.rod(8, 0.018, V(0.765, 0.6, 0.12), V(0.765, 0.6, -0.12))
				b.rod(8, 0.014, V(0.765, 0.6, 0.12), V(0.755, 0.9, -0.08))
			}
		})
		b.mat = paint
		b.slab(-0.86, 0.86, [2]float64{-0.1, 1.12}, [2]float64{0.1, 1.12}, [2]float64{0.08, 1.28}, [2]float64{-0.08, 1.28})
		b.stripes(0, 1.2, 0.092, 1.3, 0.05, 0.014, 18)
		b.both(func() {
			b.at(0.28, 0, 0, func() {
				b.mat = dark
				b.box(0, 1.09, 0, 0.2, 0.08, 0.26)
				b.mat = black
				b.rod(6, 0.008, V(0.05, 1.06, 0), V(0.05, 0.86, 0))
				b.rod(6, 0.008, V(-0.05, 1.06, 0), V(-0.05, 0.86, 0))
				b.mat = hazard
				b.box(0, 0.84, 0, 0.16, 0.06, 0.1)
				b.with(move(V(0, 0.81, 0)).mul(rotX(180)), func() { b.emitter(0.055) })
			})
		})
		if b.some() {
			b.mat = hullGrey
			b.taper(0.62, 1.0, 0.12, 0.16, 0.14, 0.14, 1.1, 1.1, 0)
			b.mat = glass
			b.box(0.62, 1.01, 0.196, 0.13, 0.08, 0.012)
			b.mat = glowRed
			b.both(func() { b.at(0.82, 1.28, 0, func() { b.ball(8, 0.018) }) })
		}
	})
	return b.finish(aoRays(lod), 0.4)
}

// Launcher is the orbital launcher: a rocket on its pad, held by a tower.
func Launcher(lod int) *Model {
	b := newBuilder(lod, 0.0095)
	b.maxLen = 0.16
	b.wear = 0.018
	b.group = Body
	b.plinth(1.05)
	b.mat = deck
	b.at(0, 0.05, 0, func() {
		b.lathe(8, [2]float64{0.98, 0}, [2]float64{0.98, 0.08}, [2]float64{0.94, 0.11}, [2]float64{0, 0.11})
	})
	b.mat = paint
	b.at(0, 0.15, 0, func() {
		b.lathe(36, [2]float64{0.56, 0}, [2]float64{0.52, 0.16}, [2]float64{0.46, 0.2}, [2]float64{0.32, 0.2}, [2]float64{0.3, 0.06}, [2]float64{0, 0.06})
	})
	b.with(rotY(45), func() {
		b.round(4, func(int) { // flame trenches and hold-down clamps
			b.mat = concrete
			b.slab(-0.2, 0.2, [2]float64{0.5, 0.14}, [2]float64{0.94, 0.12}, [2]float64{0.94, 0.18}, [2]float64{0.56, 0.32}, [2]float64{0.5, 0.32})
			if b.some() {
				b.mat = black
				b.with(move(V(0, 0.262, 0.76)).mul(rotX(20.5)), func() { b.box(0, 0, 0, 0.28, 0.012, 0.32) })
				b.mat = hazard
				b.slab(-0.04, 0.04, [2]float64{0.18, 0.4}, [2]float64{0.4, 0.34}, [2]float64{0.42, 0.42}, [2]float64{0.2, 0.52})
			}
		})
	})
	// The rocket.
	b.at(0, 0.34, 0, func() {
		b.mat = hullGrey
		b.lathe(30, [2]float64{0.17, 0}, [2]float64{0.2, 0.05}, [2]float64{0.2, 0.66}, [2]float64{0.17, 0.72}, [2]float64{0.17, 1.02})
		b.mat = paint
		b.lathe(30, [2]float64{0.17, 1.02}, [2]float64{0.21, 1.06}, [2]float64{0.205, 1.2}, [2]float64{0.15, 1.4}, [2]float64{0.07, 1.54}, [2]float64{0, 1.6})
		if b.some() {
			b.mat = black
			b.band(30, 0.2, 0.18, 0.07, 0.003)
			b.mat = paint
			b.band(30, 0.2, 0.5, 0.1, 0.004)
			b.mat = glow
			b.band(30, 0.17, 0.86, 0.02, 0.004)
			b.with(rotX(180), func() { b.engine(0.13, 0.13, engineHot) })
		}
		b.round(4, func(int) { // strap-on boosters and fins
			b.at(0, 0, 0.27, func() {
				b.mat = hullGrey
				b.lathe(18, [2]float64{0.055, 0}, [2]float64{0.07, 0.03}, [2]float64{0.07, 0.46}, [2]float64{0.035, 0.58}, [2]float64{0, 0.61})
				if b.some() {
					b.mat = hazard
					b.band(18, 0.07, 0.36, 0.03, 0.002)
					b.mat = paintDark
					b.slab(-0.008, 0.008, [2]float64{0.06, 0.0}, [2]float64{0.17, -0.02}, [2]float64{0.16, 0.06}, [2]float64{0.06, 0.2})
				}
			})
		})
	})
	// Service tower with swing arms.
	b.at(0.56, 0.14, -0.1, func() {
		n := 7
		if !b.some() {
			n = 1
		}
		h := 1.78
		b.mat = armor
		for _, x := range []float64{-0.1, 0.1} {
			for _, z := range []float64{-0.1, 0.1} {
				b.rod(8, 0.018, V(x, 0, z), V(x, h, z))
			}
		}
		for i := range n {
			y0, y1 := h*float64(i)/float64(n), h*float64(i+1)/float64(n)
			b.mat = armor
			b.box(0, y1, 0, 0.24, 0.02, 0.24)
			b.mat = gunmetal
			s := 0.1
			if i%2 == 1 {
				s = -0.1
			}
			for _, z := range []float64{-0.1, 0.1} {
				b.rod(6, 0.009, V(-s, y0, z), V(s, y1, z))
			}
			for _, x := range []float64{-0.1, 0.1} {
				b.rod(6, 0.009, V(x, y0, s), V(x, y1, -s))
			}
		}
		b.mat = hazard
		for _, y := range []float64{0.62, 1.18, 1.5} {
			b.taper(-0.22, y, 0.06, 0.26, 0.06, 0.09, 0.96, 0.8, 0)
		}
		b.mat = paint
		b.box(0, h+0.05, 0, 0.28, 0.08, 0.28)
		if b.some() {
			b.mat = copper
			b.pipe(8, 0.014, V(0.125, 0, 0.05), V(0.125, h-0.1, 0.05))
			b.mat = glowRed
			b.at(0, h+0.32, 0, func() { b.ball(10, 0.022) })
			b.mat = gunmetal
			b.rod(8, 0.01, V(0, h+0.08, 0), V(0, h+0.32, 0))
			b.mat = glowWarm
			for i := range 3 {
				b.box(-0.118, 0.4+float64(i)*0.5, -0.05, 0.012, 0.05, 0.08)
			}
		}
	})
	// Fuel farm.
	b.both(func() {
		b.at(0.36, 0.26, -0.72, func() {
			b.mat = foil
			b.ball(24, 0.13)
			b.mat = gunmetal
			b.at(0, -0.13, 0, func() { b.lathe(14, [2]float64{0.08, 0}, [2]float64{0.09, 0.05}, [2]float64{0, 0.05}) })
		})
	})
	if b.some() {
		b.mat = copper
		b.pipe(10, 0.02, V(0.36, 0.26, -0.6), V(0.3, 0.2, -0.46), V(0.18, 0.24, -0.3))
		b.pipe(10, 0.02, V(-0.36, 0.26, -0.6), V(-0.3, 0.2, -0.46), V(-0.18, 0.24, -0.3))
		b.stripes(0, 0.165, 0.85, 0.6, 0.012, 0.06, 10)
	}
	b.with(move(V(-0.7, 0.16, 0.42)), func() { b.padArm(125) })
	b.with(move(V(0.42, 0.16, 0.72)), func() { b.padArm(-148) })
	return b.finish(aoRays(lod), 0.45)
}

// MetalSpot is a deposit: a ring of ore crystals and slag around a seam. It
// lies flat, so an extractor covers it.
func MetalSpot(lod int) *Mesh {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.2
	h := func(i int) float64 { return Hash3(int32(i), 41, 7) }
	b.mat = Mat{Col: [3]uint8{84, 78, 72}, Rough: 0.9}
	b.lathe(20, [2]float64{0.96, -0.12}, [2]float64{0.86, 0.02}, [2]float64{0.6, 0.05}, [2]float64{0.3, 0.02}, [2]float64{0, 0.03})
	n := 16
	if !b.some() {
		n = 9
	}
	for i := range n {
		a := 2 * math.Pi * (float64(i) + 0.6*h(i)) / float64(n)
		r := 0.28 + 0.5*h(i+50)
		tall := 0.1 + 0.2*h(i+90)*(1.1-r)
		w := 0.07 + 0.08*h(i+130)
		b.mat = Mat{Col: [3]uint8{uint8(170 + 40*h(i+7)), uint8(176 + 30*h(i+7)), 186}, Metal: 1, Rough: 0.28}
		if i%4 == 3 {
			b.mat = Mat{Col: [3]uint8{110, 104, 98}, Rough: 0.85}
		}
		b.with(move(V(r*math.Cos(a), -0.02, r*math.Sin(a))).mul(rotY(360*h(i+170))).mul(rotX(30*(h(i+210)-0.3))).mul(rotZ(30*(h(i+250)-0.5))), func() {
			b.plan(0, tall, 0.35, 0.01, 0.0, [2]float64{w, 0}, [2]float64{w * 0.4, w * 0.8}, [2]float64{-w * 0.6, w * 0.7}, [2]float64{-w, 0}, [2]float64{-w * 0.5, -w * 0.8}, [2]float64{w * 0.6, -w * 0.7})
		})
	}
	b.mat = Mat{Col: [3]uint8{120, 210, 255}, Rough: 0.3, Emit: 0.7}
	b.at(0, 0.0, 0, func() { b.lathe(10, [2]float64{0.15, 0}, [2]float64{0.12, 0.05}, [2]float64{0, 0.07}) })
	m := b.finish(aoRays(lod), 0.4)
	return &m.Groups[Body]
}
