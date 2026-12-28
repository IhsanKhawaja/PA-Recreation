package lookgen

// Bots: legs, an upright body and what they carry. Hips, shoulders and gun
// lines match the primitive models (internal/client/models.go), so the
// animation rig and the sim's muzzle points still fit.

// Commander is the biggest bot: a reactor in its chest, a cannon for a right
// arm and a fabricator for a left.
func Commander(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.14
	b.group = Body
	b.botLegs(legSpec{x: 0.34, hip: 0.76, knee: 0.44, kneeZ: 0.1, w: 0.3, plate: paint})

	// Pelvis and waist.
	b.mat = dark
	b.taper(0, 0.76, 0, 0.42, 0.24, 0.42, 1.25, 1.1, 0)
	b.mat = armor
	b.taper(0, 0.72, 0.21, 0.26, 0.26, 0.08, 1.2, 0.9, 0.02)
	b.mat = gunmetal
	b.at(0, 0.86, 0, func() {
		b.lathe(28, [2]float64{0.26, 0}, [2]float64{0.26, 0.05}, [2]float64{0.21, 0.07}, [2]float64{0.21, 0.14}, [2]float64{0.25, 0.16}, [2]float64{0, 0.16})
	})
	// Torso: a wedge that widens to the shoulders.
	b.mat = dark
	b.taper(0, 1.14, 0, 0.72, 0.34, 0.5, 1.4, 1.3, 0)
	b.mat = paint
	b.taper(0, 1.42, 0.0, 1.06, 0.36, 0.72, 0.84, 0.8, -0.03)
	if b.some() {
		b.both(func() {
			// Chest plates angled around the reactor.
			b.with(move(V(0.3, 1.3, 0.36)).mul(rotY(14)).mul(rotX(-9)), func() {
				b.mat = paint
				b.slab(-0.17, 0.2, [2]float64{0, -0.2}, [2]float64{0.06, -0.15}, [2]float64{0.09, 0.12}, [2]float64{0.05, 0.19}, [2]float64{0, 0.19})
				b.mat = steel
				b.with(move(V(0.13, 0.1, 0.09)).mul(rotX(80)), func() { b.bolt(0, 0, 0, 0.012) })
				b.with(move(V(0.13, -0.1, 0.066)).mul(rotX(100)), func() { b.bolt(0, 0, 0, 0.012) })
			})
			// Ribs below them.
			b.mat = armor
			for i := range 3 {
				b.with(move(V(0.17, 1.02+float64(i)*0.055, 0.29+float64(i)*0.012)).mul(rotY(12)), func() { b.box(0, 0, 0, 0.26, 0.036, 0.05) })
			}
			// Flank vents and shoulder joints.
			b.mat = dark
			b.with(move(V(0.5, 1.24, -0.02)).mul(rotZ(-14)), func() { b.box(0, 0, 0, 0.05, 0.2, 0.3) })
			b.mat = glow
			for i := range 3 {
				b.with(move(V(0.528, 1.18+float64(i)*0.05, -0.02)).mul(rotZ(-14)), func() { b.box(0, 0, 0, 0.012, 0.014, 0.22) })
			}
		})
		b.ahead(0, 1.3, 0.35, func() { // the reactor
			b.mat = gunmetal
			b.lathe(28, [2]float64{0.15, 0}, [2]float64{0.15, 0.08}, [2]float64{0.13, 0.11}, [2]float64{0.105, 0.11}, [2]float64{0.1, 0.08}, [2]float64{0, 0.08})
			b.mat = glow
			b.at(0, 0.075, 0, func() { b.lathe(24, [2]float64{0.08, 0}, [2]float64{0.07, 0.03}, [2]float64{0, 0.045}) })
			b.mat = dark
			b.round(3, func(int) { b.box(0.055, 0.1, 0, 0.11, 0.02, 0.018) })
		})
	}
	// Head: a low helmet with a visor.
	b.mat = gunmetal
	b.at(0, 1.58, 0.02, func() { b.disc(20, 0.16, 0.1) })
	b.mat = paint
	b.plan(1.68, 1.9, 0.72, 0, 0.02, sym([2]float64{0.1, 0.29}, [2]float64{0.19, 0.16}, [2]float64{0.19, -0.12}, [2]float64{0.12, -0.22})...)
	b.mat = glow
	b.plan(1.755, 1.79, 0.985, 0, 0.02, sym([2]float64{0.1, 0.287}, [2]float64{0.19, 0.158}, [2]float64{0.18, 0.05})...)
	if b.some() {
		b.mat = armor
		b.taper(0, 1.7, 0.27, 0.16, 0.09, 0.08, 0.8, 0.7, 0)
		b.box(0, 1.9, 0.0, 0.05, 0.05, 0.32)
		b.both(func() {
			b.mat = armor
			b.cylX(16, 0.2, 1.76, -0.03, 0.06, 0.06)
			b.whip(0.21, 1.78, -0.1, 0.42)
		})
	}
	// Shoulders: big layered pauldrons.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(20, 0.6, 1.5, 0, 0.13, 0.32)
		b.with(move(V(0.78, 1.56, 0)).mul(rotZ(-12)), func() {
			b.mat = paint
			b.plan(-0.02, 0.2, 0.7, 0, 0, sym([2]float64{0.14, 0.32}, [2]float64{0.23, 0.17}, [2]float64{0.23, -0.17}, [2]float64{0.14, -0.32})...)
			if b.some() {
				b.mat = armor
				b.plan(-0.09, -0.02, 1.0, 0, 0, sym([2]float64{0.15, 0.34}, [2]float64{0.25, 0.18}, [2]float64{0.25, -0.18}, [2]float64{0.15, -0.34})...)
				b.mat = paintDark
				b.box(0, 0.205, 0, 0.14, 0.02, 0.26)
				b.bolts(0, 0.12, 0, 0.34, 0.24, 0.013)
				b.mat = glow
				b.box(0.215, 0.09, 0, 0.012, 0.022, 0.14)
			}
		})
	})
	// Backpack: power plant and two exhaust stacks.
	b.mat = dark
	b.taper(0, 1.34, -0.5, 0.78, 0.6, 0.34, 0.86, 0.8, 0.03)
	if b.some() {
		b.mat = armor
		b.taper(0, 1.36, -0.69, 0.44, 0.42, 0.08, 0.9, 0.8, 0)
		b.mat = glowBuild
		for i := range 4 {
			b.box(0, 1.24+float64(i)*0.07, -0.735, 0.26, 0.018, 0.012)
		}
		b.both(func() {
			b.mat = gunmetal
			b.with(move(V(0.27, 1.5, -0.55)).mul(rotX(-14)), func() {
				b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.1, 0.12}, [2]float64{0.075, 0.15}, [2]float64{0.075, 0.42}, [2]float64{0.09, 0.44}, [2]float64{0.09, 0.5}, [2]float64{0.066, 0.5}, [2]float64{0.062, 0.36}, [2]float64{0, 0.36})
				b.mat = hazard
				b.band(20, 0.075, 0.24, 0.05, 0.004)
				b.exhaustAt(0, 0.52, 0)
			})
			b.mat = copper
			b.pipe(10, 0.018, V(0.33, 1.1, -0.56), V(0.45, 1.1, -0.45), V(0.45, 1.3, -0.3))
			b.mat = armor
			b.with(move(V(0.4, 1.3, -0.5)).mul(rotZ(-3)), func() { b.box(0, 0, 0, 0.04, 0.4, 0.24) })
		})
	}

	// Right arm: the cannon. The upper arm belongs to the body.
	b.mat = gunmetal
	b.rod(16, 0.09, V(0.78, 1.5, 0), V(0.8, 1.1, -0.04))
	b.mat = armor
	b.taper(0.8, 1.27, -0.02, 0.22, 0.26, 0.24, 1.15, 1.1, 0)
	b.mat = gunmetal
	b.cylX(18, 0.78, 1.0, -0.04, 0.12, 0.27)
	b.group = Barrel
	b.at(0.78, 0.78, 0, func() {
		b.mat = paint
		b.slab(-0.15, 0.15, [2]float64{-0.24, -0.1}, [2]float64{0.18, -0.13}, [2]float64{0.3, -0.04}, [2]float64{0.26, 0.11}, [2]float64{0.05, 0.2}, [2]float64{-0.2, 0.18})
		if b.some() {
			b.mat = dark
			b.slab(-0.17, 0.17, [2]float64{-0.12, -0.06}, [2]float64{0.12, -0.08}, [2]float64{0.12, 0.06}, [2]float64{-0.12, 0.08})
			b.mat = glow
			b.box(0.173, 0, 0, 0.01, 0.03, 0.18)
			b.box(-0.173, 0, 0, 0.01, 0.03, 0.18)
			b.mat = copper
			b.pipe(10, 0.018, V(0.1, 0.17, -0.1), V(0.1, 0.21, 0.02), V(0.07, 0.1, 0.3))
		}
		b.ahead(0, 0, 0.22, func() { b.gun(0.068, 0.62, true) })
	})
	// Left arm: the fabricator, swinging from the shoulder.
	b.group = Arm
	b.with(flipX(), func() {
		b.mat = gunmetal
		b.rod(16, 0.09, V(0.78, 1.5, 0), V(0.8, 1.1, -0.04))
		b.mat = armor
		b.taper(0.8, 1.27, -0.02, 0.22, 0.26, 0.24, 1.15, 1.1, 0)
		b.mat = gunmetal
		b.cylX(18, 0.78, 1.0, -0.04, 0.12, 0.27)
		b.with(move(V(0.78, 0.98, -0.02)).mul(rotX(52)), func() {
			b.mat = paint
			b.taper(0, 0, 0.24, 0.26, 0.24, 0.42, 0.85, 0.85, 0)
			b.mat = hazard
			b.box(0, 0.0, 0.42, 0.27, 0.06, 0.05)
			b.ram(0.022, V(0, 0.14, 0.02), V(0, 0.13, 0.42))
			b.ahead(0, 0, 0.42, func() { b.emitter(0.085) })
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Rigger is the bot fabricator: a round shell with one big eye and two long
// arms ending in build emitters.
func Rigger(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.16
	b.group = Body
	b.botLegs(legSpec{x: 0.29, hip: 0.62, knee: 0.36, kneeZ: 0.1, w: 0.22, plate: hazard})
	b.mat = dark
	b.at(0, 0.56, 0, func() {
		b.lathe(30, [2]float64{0, 0}, [2]float64{0.28, 0}, [2]float64{0.42, 0.1}, [2]float64{0.5, 0.2}, [2]float64{0.5, 0.26}, [2]float64{0, 0.26})
	})
	b.mat = paint
	b.at(0, 0.82, 0, func() {
		b.lathe(34, [2]float64{0.53, 0}, [2]float64{0.57, 0.05}, [2]float64{0.56, 0.18}, [2]float64{0.5, 0.33}, [2]float64{0.38, 0.45}, [2]float64{0.24, 0.51}, [2]float64{0, 0.53})
	})
	if b.some() {
		b.at(0, 0.78, 0, func() {
			b.mat = gunmetal
			b.band(34, 0.5, 0, 0.05, 0.05)
		})
		b.mat = hazard
		b.at(0, 1.29, 0, func() {
			b.lathe(28, [2]float64{0.3, 0}, [2]float64{0.29, 0.035}, [2]float64{0.22, 0.06}, [2]float64{0, 0.07})
		})
		b.mat = black
		b.at(0, 1.33, 0, func() {
			b.round(4, func(int) { b.box(0.17, 0.01, 0, 0.13, 0.03, 0.04) })
		})
		// Tool lockers around the back.
		for _, a := range []float64{140, 180, 220} {
			b.with(rotY(a), func() {
				b.mat = armor
				b.taper(0, 0.96, 0.56, 0.24, 0.24, 0.16, 0.9, 0.7, 0)
				b.mat = steel
				b.box(0, 0.98, 0.645, 0.08, 0.02, 0.012)
			})
		}
	}
	// The eye.
	b.with(move(V(0, 1.0, 0.44)).mul(rotX(82)), func() {
		b.mat = gunmetal
		b.lathe(26, [2]float64{0.22, 0}, [2]float64{0.22, 0.1}, [2]float64{0.19, 0.14}, [2]float64{0.15, 0.14}, [2]float64{0.14, 0.1}, [2]float64{0, 0.1})
		b.mat = glow
		b.at(0, 0.09, 0, func() {
			b.lathe(22, [2]float64{0.13, 0}, [2]float64{0.11, 0.03}, [2]float64{0.055, 0.045}, [2]float64{0, 0.045})
		})
		b.mat = glass
		b.at(0, 0.13, 0, func() { b.lathe(14, [2]float64{0.055, 0}, [2]float64{0.04, 0.018}, [2]float64{0, 0.024}) })
	})
	b.whip(0.2, 1.24, -0.2, 0.5)
	b.whip(-0.24, 1.22, -0.18, 0.34)
	// Arms, from the shoulders up, out and down to the work.
	b.group = Arm
	b.both(func() {
		b.mat = gunmetal
		b.cylX(18, 0.56, 1.1, 0.08, 0.1, 0.16)
		b.mat = hazard
		el := V(0.74, 1.52, 0.24)
		b.rod(14, 0.055, V(0.62, 1.1, 0.08), el)
		b.ram(0.024, V(0.58, 1.12, 0.17), V(0.7, 1.46, 0.31))
		b.mat = dark
		b.cylX(16, 0.74, 1.52, 0.24, 0.08, 0.14)
		b.with(move(el).mul(rotX(6)), func() {
			b.mat = hazard
			b.taper(0, 0, 0.17, 0.085, 0.09, 0.28, 0.9, 0.95, 0)
			b.mat = black
			if b.some() {
				b.pipe(8, 0.012, V(0.05, 0.03, 0.02), V(0.07, 0.06, 0.16), V(0.04, 0.03, 0.32))
			}
			b.ahead(0, 0, 0.3, func() { b.emitter(0.075) })
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Scrapper is the raider: long backward-leaning legs, a narrow body bent
// into its run, and one long gun at its side.
func Scrapper(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.xf = grow(1.5) // the client draws raiders bigger than they are (visualScale)
	b.maxLen = 0.2
	b.group = Body
	b.botLegs(legSpec{x: 0.21, hip: 0.86, knee: 0.52, kneeZ: 0.16, w: 0.18, plate: paint})
	b.mat = dark
	b.taper(0, 0.88, 0, 0.26, 0.16, 0.26, 1.2, 1.1, 0)
	b.with(move(V(0, 0.95, 0)).mul(rotX(12)), func() {
		b.mat = dark
		b.taper(0, 0.12, 0, 0.32, 0.22, 0.3, 1.25, 1.25, 0)
		b.mat = paint
		b.slab(-0.23, 0.23, [2]float64{-0.22, 0.14}, [2]float64{0.2, 0.12}, [2]float64{0.32, 0.26}, [2]float64{0.2, 0.5}, [2]float64{-0.12, 0.54}, [2]float64{-0.24, 0.42})
		if b.some() {
			b.both(func() {
				b.mat = armor
				b.slab(0.23, 0.26, [2]float64{-0.12, 0.2}, [2]float64{0.16, 0.2}, [2]float64{0.2, 0.3}, [2]float64{0.1, 0.42}, [2]float64{-0.1, 0.42})
				b.mat = glow
				b.box(0.1, 0.24, 0.296, 0.09, 0.016, 0.02)
				b.mat = gunmetal // boosters on its back
				b.with(move(V(0.11, 0.36, -0.24)).mul(rotX(-120)), func() { b.engine(0.07, 0.18, engineIon) })
			})
			b.vent(0, 0.535, 0.02, 0.24, 0.16)
		}
		// Head: a sensor block between the shoulders.
		b.mat = gunmetal
		b.at(0, 0.5, 0.12, func() { b.disc(16, 0.09, 0.07) })
		b.mat = paintDark
		b.slab(-0.12, 0.12, [2]float64{-0.06, 0.56}, [2]float64{0.26, 0.56}, [2]float64{0.33, 0.62}, [2]float64{0.24, 0.72}, [2]float64{-0.04, 0.72})
		b.mat = glow
		b.with(move(V(0, 0.63, 0.313)).mul(rotX(-10)), func() { b.box(0, 0, 0, 0.17, 0.03, 0.03) })
	})
	b.whip(-0.1, 1.62, 0.05, 0.42)
	// Left arm: a small shield.
	b.with(flipX(), func() {
		b.mat = gunmetal
		b.rod(12, 0.045, V(0.24, 1.36, 0.06), V(0.38, 1.18, 0.12))
		b.mat = paint
		b.with(move(V(0.42, 1.14, 0.18)).mul(rotZ(4)), func() {
			b.slab(0, 0.045, [2]float64{-0.12, -0.12}, [2]float64{0.08, -0.22}, [2]float64{0.2, -0.06}, [2]float64{0.16, 0.2}, [2]float64{-0.12, 0.2})
			if b.some() {
				b.mat = armor
				b.box(0.05, 0.02, 0.04, 0.012, 0.18, 0.05)
			}
		})
	})
	// Right arm and the long gun.
	b.mat = gunmetal
	b.rod(12, 0.045, V(0.24, 1.36, 0.06), V(0.4, 1.24, 0.06))
	b.group = Barrel
	b.at(0.4, 1.2, 0, func() {
		b.mat = paintDark
		b.slab(-0.055, 0.055, [2]float64{-0.26, -0.05}, [2]float64{0.28, -0.07}, [2]float64{0.36, 0.0}, [2]float64{0.3, 0.07}, [2]float64{-0.2, 0.09})
		if b.some() {
			b.mat = dark
			b.taper(0, -0.12, 0.05, 0.06, 0.12, 0.1, 1.1, 1.2, 0.02)
			b.mat = glow
			b.box(0.058, 0.01, 0.1, 0.008, 0.014, 0.26)
			b.mat = black
			b.box(0, 0.11, 0.0, 0.03, 0.035, 0.14)
		}
		b.ahead(0, 0, 0.3, func() { b.gun(0.034, 0.75, true) })
	})
	return b.finish(aoRays(lod), 0.6)
}

// Lobber is the heavy bot: squat, wide, two cannons on its shoulders.
func Lobber(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.15
	b.group = Body
	b.botLegs(legSpec{x: 0.38, hip: 0.7, knee: 0.42, kneeZ: 0.1, w: 0.3, plate: paint})
	b.mat = dark
	b.taper(0, 0.72, 0, 0.5, 0.22, 0.44, 1.3, 1.1, 0)
	b.mat = paint
	b.slab(-0.46, 0.46, [2]float64{-0.4, 0.8}, [2]float64{0.3, 0.78}, [2]float64{0.48, 0.94}, [2]float64{0.3, 1.24}, [2]float64{-0.26, 1.32}, [2]float64{-0.44, 1.14})
	if b.some() {
		b.both(func() {
			b.with(move(V(0.22, 1.09, 0.41)).mul(rotX(-59)), func() {
				b.mat = paint
				b.box(0, 0.02, 0, 0.36, 0.035, 0.26)
				b.bolts(0, 0.036, 0, 0.29, 0.19, 0.013)
			})
			b.mat = armor
			b.taper(0.47, 1.0, -0.02, 0.06, 0.26, 0.5, 0.8, 0.8, 0)
			b.lamp(0.34, 0.88, 0.44, 0.035, glowWarm)
			b.vent(0.23, 1.3, -0.1, 0.24, 0.22)
			b.mat = gunmetal
			b.astern(0.24, 1.0, -0.42, func() { b.engine(0.08, 0.12, engineHot) })
		})
		b.mat = glow
		b.with(move(V(0, 0.95, 0.485)), func() { b.box(0, 0, 0, 0.3, 0.022, 0.012) })
	}
	// Dome sensor.
	b.mat = paintDark
	b.at(0, 1.28, 0.02, func() {
		b.lathe(28, [2]float64{0.25, 0}, [2]float64{0.25, 0.04}, [2]float64{0.2, 0.12}, [2]float64{0.1, 0.17}, [2]float64{0, 0.18})
		b.mat = glow
		b.with(move(V(0, 0.07, 0.215)).mul(rotX(-20)), func() { b.box(0, 0, 0, 0.16, 0.035, 0.03) })
	})
	b.whip(-0.3, 1.26, -0.28, 0.55)
	// Shoulder mounts, and the cannons that slide in them.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(20, 0.52, 1.12, 0, 0.13, 0.2)
		b.mat = armor
		b.slab(0.56, 0.84, [2]float64{-0.32, 1.02}, [2]float64{0.24, 1.0}, [2]float64{0.3, 1.1}, [2]float64{0.26, 1.34}, [2]float64{-0.24, 1.36}, [2]float64{-0.34, 1.26})
		b.mat = paint
		b.slab(0.84, 0.88, [2]float64{-0.26, 1.06}, [2]float64{0.18, 1.04}, [2]float64{0.24, 1.14}, [2]float64{0.18, 1.3}, [2]float64{-0.22, 1.31})
		if b.some() {
			b.mat = dark
			b.at(0.7, 1.35, -0.1, func() {
				b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.1, 0.1}, [2]float64{0.08, 0.13}, [2]float64{0, 0.13})
			}) // shell drum
			b.mat = hazard
			b.box(0.7, 1.365, 0.14, 0.2, 0.012, 0.05)
			b.mat = glow
			b.box(0.884, 1.17, -0.02, 0.01, 0.02, 0.22)
		}
	})
	b.group = Barrel
	b.both(func() { b.ahead(0.7, 1.18, 0.2, func() { b.gun(0.095, 0.8, true) }) })
	return b.finish(aoRays(lod), 0.5)
}
