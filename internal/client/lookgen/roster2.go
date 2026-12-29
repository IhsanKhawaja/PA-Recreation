package lookgen

// More of the ground roster: a wall, a light tower, the jammers, a flak tank,
// a rolling bomb and the commander's right hand.

// chassis is a tracked hull with fenders, skirts and lights, its deck at y 0.56.
func (b *builder) chassis() {
	b.tracks(trackSpec{x: 0.62, w: 0.26, z0: -0.7, z1: 0.72, cy: 0.205, r: 0.18, wheels: 5, wheelR: 0.125})
	b.group = Body
	b.mat = dark
	b.slab(-0.47, 0.47, [2]float64{-0.84, 0.18}, [2]float64{0.68, 0.15}, [2]float64{0.94, 0.33}, [2]float64{0.9, 0.42}, [2]float64{-0.9, 0.42})
	b.mat = armor
	b.both(func() {
		b.slab(0.46, 0.78, [2]float64{-0.87, 0.415}, [2]float64{0.8, 0.415}, [2]float64{0.8, 0.45}, [2]float64{-0.87, 0.45})
		b.slab(0.48, 0.77, [2]float64{0.8, 0.415}, [2]float64{0.98, 0.3}, [2]float64{0.995, 0.33}, [2]float64{0.8, 0.45})
	})
	b.mat = paint
	b.slab(-0.58, 0.58, [2]float64{-0.88, 0.43}, [2]float64{0.92, 0.43}, [2]float64{0.58, 0.58}, [2]float64{-0.76, 0.6}, [2]float64{-0.88, 0.55})
	if !b.some() {
		return
	}
	b.both(func() {
		for i := range 3 {
			b.mat = paint
			if i == 1 {
				b.mat = paintDark
			}
			b.with(move(V(0.785, 0.34, -0.54+float64(i)*0.54)).mul(rotZ(4)), func() {
				b.slab(0, 0.034, [2]float64{-0.25, -0.12}, [2]float64{0.22, -0.12}, [2]float64{0.26, -0.07}, [2]float64{0.26, 0.11}, [2]float64{-0.25, 0.11})
			})
		}
		b.lamp(0.61, 0.485, 0.84, 0.03, glowWarm)
		b.mat = glowRed
		b.box(0.63, 0.49, -0.9, 0.09, 0.026, 0.02)
		b.mat = gunmetal
		b.astern(0.42, 0.5, -0.87, func() {
			b.lathe(14, [2]float64{0, 0}, [2]float64{0.045, 0}, [2]float64{0.045, 0.12}, [2]float64{0.034, 0.12}, [2]float64{0.032, 0.05}, [2]float64{0, 0.05})
			b.exhaustAt(0, 0.13, 0)
		})
	})
	b.vent(0, 0.595, -0.6, 0.66, 0.2)
}

// Rampart is one length of wall along Z, which is the way a line of them runs:
// each meets the next.
func Rampart(lod int) *Model {
	b := newBuilder(lod, 0.014)
	b.maxLen = 0.18
	b.group = Body
	b.mat = concrete
	b.box(0, -0.1, 0, 0.86, 0.5, 2.12)
	b.mat = armor
	b.taper(0, 0.62, 0, 0.62, 0.96, 2.08, 0.62, 1, 0)
	b.mat = paintDark
	b.box(0, 1.13, 0, 0.44, 0.08, 2.1)
	b.both(func() {
		b.mat = paint
		for i := range 3 {
			b.with(move(V(0.29, 0.62, -0.68+0.68*float64(i))).mul(rotZ(7)), func() {
				b.box(0, 0, 0, 0.09, 0.62, 0.56)
				if b.some() {
					b.mat = steel
					for _, z := range []float64{-0.21, 0.21} {
						for _, y := range []float64{-0.23, 0.23} {
							b.with(move(V(0.045, y, z)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.022) })
						}
					}
					b.mat = paint
				}
			})
		}
		if b.some() {
			b.mat = hazard
			b.with(move(V(0.375, 0.2, 0)).mul(rotZ(7)), func() { b.box(0, 0, 0, 0.02, 0.07, 1.96) })
			b.mat = glowWarm
			b.box(0.226, 1.13, 0, 0.012, 0.03, 0.34)
		}
	})
	return b.finish(aoRays(lod), 0.4)
}

// Sentry is the light laser tower: one gun on a post.
func Sentry(lod int) *Model {
	b := newBuilder(lod, 0.014)
	b.maxLen = 0.16
	b.group = Body
	b.plinth(0.9)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(6, [2]float64{0.74, 0}, [2]float64{0.7, 0.14}, [2]float64{0.36, 0.3}, [2]float64{0, 0.3})
	})
	b.mat = gunmetal
	b.at(0, 0.32, 0, func() {
		b.lathe(26, [2]float64{0.24, 0}, [2]float64{0.19, 0.08}, [2]float64{0.19, 0.5}, [2]float64{0.3, 0.6}, [2]float64{0.3, 0.66}, [2]float64{0, 0.66})
		if b.some() {
			b.mat = glow
			b.band(26, 0.19, 0.24, 0.03, 0.012)
		}
	})
	b.round(3, func(int) {
		b.mat = paint
		b.slab(-0.07, 0.07, [2]float64{0.2, 0.12}, [2]float64{0.74, 0.1}, [2]float64{0.72, 0.2}, [2]float64{0.3, 0.62}, [2]float64{0.2, 0.62})
		if b.some() {
			b.mat = hazard
			b.box(0, 0.15, 0.75, 0.13, 0.05, 0.02)
		}
	})
	b.group = Turret
	b.mat = dark
	b.at(0, 0.98, 0, func() { b.disc(24, 0.26, 0.05) })
	b.mat = paint
	b.plan(1.02, 1.32, 0.86, 0, -0.04, sym([2]float64{0.16, 0.36}, [2]float64{0.29, 0.16}, [2]float64{0.29, -0.28}, [2]float64{0.18, -0.42})...)
	if b.some() {
		b.both(func() {
			b.mat = armor
			b.box(0.3, 1.17, -0.08, 0.05, 0.18, 0.32)
			b.mat = glow
			b.box(0.328, 1.17, -0.08, 0.01, 0.024, 0.2)
		})
		b.mat = gunmetal
		b.at(0, 1.3, -0.24, func() { b.disc(16, 0.09, 0.06) })
	}
	b.whip(0.16, 1.3, -0.28, 0.4)
	b.group = Barrel
	b.at(0, 1.17, 0.26, func() { b.with(rotX(90), func() { b.gun(0.06, 0.86, true) }) })
	return b.finish(aoRays(lod), 0.5)
}

// shroud is the head of both jammers: a ring of black fins around a lit core.
func (b *builder) shroud(r, h float64, n int) {
	b.mat = gunmetal
	b.lathe(24, [2]float64{0, 0}, [2]float64{r * 0.7, 0}, [2]float64{r * 0.8, h * 0.08}, [2]float64{r * 0.42, h * 0.16}, [2]float64{r * 0.34, h * 0.8}, [2]float64{r * 0.6, h * 0.9}, [2]float64{r * 0.5, h}, [2]float64{0, h})
	b.mat = Mat{Col: [3]uint8{190, 120, 255}, Rough: 0.4, Emit: 5}
	for i := range 3 {
		b.band(22, r*0.37, h*(0.3+0.16*float64(i)), h*0.05, r*0.05)
	}
	b.round(n, func(int) {
		b.mat = black
		b.slab(-r*0.05, r*0.05, [2]float64{r * 0.6, h * 0.06}, [2]float64{r, h * 0.2}, [2]float64{r * 0.96, h * 0.86}, [2]float64{r * 0.62, h * 1.06}, [2]float64{r * 0.72, h * 0.5})
	})
}

// Veil is the mobile jammer.
func Veil(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.chassis()
	b.mat = paintDark
	b.taper(0, 0.64, 0.42, 0.7, 0.14, 0.4, 0.84, 0.7, -0.03)
	b.mat = dark
	b.at(0, 0.57, -0.16, func() { b.disc(28, 0.44, 0.08) })
	b.group = Rotor
	b.pivot[Rotor] = V(0, 0.65, -0.16)
	b.at(0, 0.65, -0.16, func() { b.shroud(0.4, 0.72, 8) })
	b.group = Body
	b.whip(0.4, 0.58, -0.6, 0.5)
	return b.finish(aoRays(lod), 0.45)
}

// VeilTower is the jamming station.
func VeilTower(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.0)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(8, [2]float64{0.88, 0}, [2]float64{0.84, 0.18}, [2]float64{0.6, 0.36}, [2]float64{0.56, 0.6}, [2]float64{0.62, 0.66}, [2]float64{0.62, 0.74}, [2]float64{0, 0.74})
	})
	b.round(4, func(int) {
		b.mat = paint
		b.slab(-0.13, 0.13, [2]float64{0.54, 0.1}, [2]float64{0.92, 0.08}, [2]float64{0.9, 0.22}, [2]float64{0.66, 0.7}, [2]float64{0.54, 0.7})
		if b.some() {
			b.mat = hazard
			b.box(0, 0.14, 0.925, 0.24, 0.05, 0.02)
			b.with(rotY(45), func() {
				b.mat = dark
				b.taper(0, 0.27, 0.72, 0.34, 0.3, 0.24, 0.9, 0.8, -0.02)
				b.mat = glowWarm
				b.box(0, 0.3, 0.845, 0.2, 0.03, 0.012)
			})
		}
	})
	b.group = Rotor
	b.pivot[Rotor] = V(0, 0.8, 0)
	b.at(0, 0.8, 0, func() { b.shroud(0.6, 1.1, 10) })
	return b.finish(aoRays(lod), 0.5)
}

// Thresher is the flak tank: four short barrels in a box turret.
func Thresher(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.chassis()
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.58, -0.12, func() {
		b.lathe(30, [2]float64{0.46, 0}, [2]float64{0.46, 0.05}, [2]float64{0.4, 0.08}, [2]float64{0, 0.08})
	})
	b.mat = paint
	b.plan(0.65, 0.92, 0.88, 0, -0.2, sym([2]float64{0.18, 0.22}, [2]float64{0.4, 0.06}, [2]float64{0.4, -0.44}, [2]float64{0.26, -0.62})...)
	b.both(func() { // ammunition boxes on the sides
		b.mat = armor
		b.taper(0.5, 0.79, -0.2, 0.18, 0.26, 0.46, 0.9, 0.9, 0)
		if b.some() {
			b.mat = hazard
			b.box(0.592, 0.8, -0.2, 0.01, 0.05, 0.36)
			b.mat = black
			b.box(0.5, 0.925, -0.2, 0.12, 0.014, 0.34)
		}
	})
	b.with(move(V(0, 0.94, -0.52)).mul(rotX(-30)), func() { b.dish(0.18) })
	b.group = Barrel
	b.with(move(V(0, 0.86, 0)).mul(rotX(38)), func() {
		b.mat = gunmetal
		b.cylX(16, 0, 0, 0, 0.09, 0.62)
		b.mat = paintDark
		b.box(0, 0.06, 0, 0.52, 0.16, 0.2)
		b.both(func() {
			for i := range 2 {
				b.at(0.1+0.13*float64(i), 0.12, 0, func() { b.gun(0.036, 0.62, false) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Reckoner is a warhead on tracks.
func Reckoner(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.14
	b.tracks(trackSpec{x: 0.66, w: 0.34, z0: -0.78, z1: 0.8, cy: 0.23, r: 0.205, wheels: 6, wheelR: 0.13})
	b.group = Body
	b.mat = dark
	b.slab(-0.5, 0.5, [2]float64{-0.9, 0.2}, [2]float64{0.76, 0.17}, [2]float64{1.0, 0.36}, [2]float64{0.94, 0.48}, [2]float64{-0.96, 0.48})
	b.both(func() {
		b.mat = armor
		b.slab(0.47, 0.86, [2]float64{-0.95, 0.47}, [2]float64{0.9, 0.47}, [2]float64{0.9, 0.52}, [2]float64{-0.95, 0.52})
		b.mat = paint
		b.slab(0.52, 0.66, [2]float64{-0.86, 0.5}, [2]float64{0.6, 0.5}, [2]float64{0.42, 0.8}, [2]float64{-0.74, 0.84})
		if b.some() {
			for i := range 4 {
				b.mat = paint
				if i%2 == 1 {
					b.mat = paintDark
				}
				b.with(move(V(0.86, 0.37, -0.66+float64(i)*0.45)).mul(rotZ(4)), func() { b.box(0.02, 0, 0, 0.04, 0.26, 0.42) })
			}
			b.lamp(0.68, 0.57, 0.88, 0.035, glowRed)
		}
	})
	b.mat = paint
	b.slab(-0.52, 0.52, [2]float64{0.5, 0.5}, [2]float64{0.97, 0.5}, [2]float64{0.62, 0.74}, [2]float64{0.5, 0.74})
	// The bomb lies in the cradle, nose ahead.
	b.ahead(0, 0.82, -0.86, func() {
		b.mat = armor
		b.lathe(34, [2]float64{0, 0}, [2]float64{0.22, 0}, [2]float64{0.36, 0.14}, [2]float64{0.4, 0.3}, [2]float64{0.4, 1.08}, [2]float64{0.33, 1.36}, [2]float64{0.18, 1.54}, [2]float64{0, 1.6})
		b.mat = hazard
		b.band(34, 0.4, 0.36, 0.1, 0.012)
		b.band(34, 0.4, 0.98, 0.1, 0.012)
		b.mat = glowRed
		b.band(34, 0.4, 0.66, 0.05, 0.016)
		b.at(0, 1.58, 0, func() { b.ball(16, 0.06) })
		b.mat = dark
		b.round(4, func(int) { b.with(rotY(45), func() { b.box(0, 0.06, 0.32, 0.05, 0.3, 0.3) }) })
	})
	if b.some() {
		b.both(func() { // straps
			b.mat = gunmetal
			for _, z := range []float64{-0.36, 0.3} {
				b.rod(10, 0.04, V(0.56, 0.6, z), V(0.36, 1.0, z))
			}
		})
	}
	b.whip(0.52, 0.8, -0.7, 0.6)
	return b.finish(aoRays(lod), 0.5)
}

// Adjutant is the commander's right hand: broad, armored, a cannon for one arm
// and a build nozzle for the other.
func Adjutant(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.13
	b.group = Body
	b.botLegs(legSpec{x: 0.34, hip: 0.74, knee: 0.42, kneeZ: 0.1, w: 0.3, plate: paint})
	b.mat = dark
	b.box(0, 0.78, 0, 0.62, 0.18, 0.4)
	b.mat = paint
	b.plan(0.88, 1.42, 1.2, 0, 0, sym([2]float64{0.2, 0.34}, [2]float64{0.4, 0.2}, [2]float64{0.42, -0.2}, [2]float64{0.26, -0.34})...)
	b.mat = armor
	b.slab(-0.22, 0.22, [2]float64{0.3, 0.94}, [2]float64{0.42, 1.0}, [2]float64{0.46, 1.32}, [2]float64{0.34, 1.4})
	b.mat = paintDark // head, low between the shoulders
	b.taper(0, 1.52, 0.06, 0.3, 0.2, 0.32, 0.8, 0.8, 0)
	b.mat = glow
	b.box(0, 1.53, 0.215, 0.2, 0.045, 0.03)
	b.mat = armor // pack with two stacks
	b.taper(0, 1.18, -0.42, 0.56, 0.5, 0.24, 0.86, 0.8, 0)
	b.both(func() {
		b.mat = gunmetal
		b.at(0.18, 1.38, -0.42, func() {
			b.lathe(16, [2]float64{0.08, 0}, [2]float64{0.07, 0.22}, [2]float64{0.055, 0.22}, [2]float64{0.05, 0.1}, [2]float64{0, 0.1})
			b.exhaustAt(0, 0.23, 0)
		})
		b.mat = paint // shoulders
		b.with(move(V(0.62, 1.32, 0)).mul(rotZ(-14)), func() {
			b.taper(0, 0.04, 0, 0.36, 0.26, 0.46, 0.76, 0.8, -0.0)
			if b.some() {
				b.mat = hazard
				b.box(0, 0.175, 0, 0.2, 0.012, 0.3)
			}
		})
	})
	b.with(rotY(0), func() { // right arm: the cannon
		b.mat = gunmetal
		b.rod(14, 0.09, V(0.66, 1.28, 0), V(0.7, 0.96, 0.02))
		b.group = Barrel
		b.mat = paintDark
		b.slab(0.58, 0.84, [2]float64{-0.24, 0.82}, [2]float64{0.3, 0.82}, [2]float64{0.38, 0.92}, [2]float64{0.3, 1.04}, [2]float64{-0.24, 1.04})
		b.ahead(0.71, 0.93, 0.3, func() { b.gun(0.072, 0.72, true) })
		b.group = Body
	})
	b.group = Arm // left arm: the builder
	b.mat = gunmetal
	b.rod(14, 0.085, V(-0.66, 1.28, 0), V(-0.72, 0.98, 0.04))
	b.mat = hazard
	b.taper(-0.72, 0.94, 0.2, 0.2, 0.2, 0.44, 0.9, 0.9, 0)
	b.ahead(-0.72, 0.94, 0.42, func() { b.emitter(0.1) })
	b.group = Body
	b.whip(-0.2, 1.42, -0.5, 0.6)
	return b.finish(aoRays(lod), 0.5)
}
