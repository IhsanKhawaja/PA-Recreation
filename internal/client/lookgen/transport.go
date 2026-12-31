package lookgen

// Transport is the orbital transport: a flying crane. A spine with the crew
// and the tanks runs over an open bay, and two frames reach down around the
// cargo, which hangs from it between clamps. A light tank (radius 6 against
// its 7) fits.
func Transport(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.15
	b.group = Body
	b.noseUp()
	const y = 1.16          // the spine; the bay is below 0.87
	arm := func(f func()) { // each side is folded in at the spine, and its legs against it
		b.fold(Joint{Name: "arm", At: V(0.24, y-0.02, 0), Axis: V(0, 0, 1), Fold: -84, From: 0.1, Till: 0.62}, f)
	}
	leg := func(f func()) {
		arm(func() {
			b.fold(Joint{Name: "leg", At: V(0.87, y-0.1, 0), Axis: V(0, 0, 1), Fold: -92, From: 0.36, Till: 0.94}, f)
		})
	}
	b.mat = paint
	b.sect(-0.62, octo(0.25, 0.15, y), 0.5, octo(0.27, 0.16, y))
	b.sect(0.5, octo(0.27, 0.16, y), 0.92, octo(0.17, 0.1, y-0.05))
	b.mat = dark
	b.sect(-0.86, octo(0.18, 0.12, y), -0.62, octo(0.25, 0.15, y))
	b.mat = glass
	b.slab(-0.14, 0.14, [2]float64{0.54, y + 0.1}, [2]float64{0.9, y - 0.02}, [2]float64{0.84, y + 0.06}, [2]float64{0.7, y + 0.15}, [2]float64{0.54, y + 0.19})
	b.mat = gunmetal // the hoist under the spine
	b.box(0, y-0.18, -0.02, 0.3, 0.07, 1.0)
	b.both(func() { // main engines
		b.astern(0.1, y, -0.84, func() { b.engine(0.095, 0.24, engineIon) })
	})
	for _, z := range []float64{-0.46, 0.46} {
		b.both(func() { // the frames: a shoulder, a leg, and a clamp at its foot
			b.mat = paintDark
			frame := func(d float64, pts ...[2]float64) { b.loft(pts2(pts, z-d), pts2(pts, z+d)) }
			arm(func() {
				frame(0.11, [2]float64{0.2, y - 0.1}, [2]float64{0.84, y - 0.16}, [2]float64{0.93, y - 0.08}, [2]float64{0.86, y + 0.02}, [2]float64{0.2, y + 0.12})
			})
			leg(func() {
				b.mat = armor
				frame(0.1, [2]float64{0.78, 0.3}, [2]float64{0.89, 0.3}, [2]float64{0.95, y - 0.12}, [2]float64{0.8, y - 0.12})
				b.mat = hazard
				b.with(move(V(0.83, 0.25, z)), func() {
					b.loft(pts2([][2]float64{{-0.05, -0.1}, {0.07, -0.1}, {0.09, 0.09}, {-0.03, 0.09}}, -0.13), pts2([][2]float64{{-0.05, -0.1}, {0.07, -0.1}, {0.09, 0.09}, {-0.03, 0.09}}, 0.13))
				})
			})
			arm(func() { // engine pods on the shoulders
				b.mat = gunmetal
				b.taper(0.95, y-0.06, z-0.02, 0.14, 0.09, 0.17, 1, 0.7, 0)
				b.mat = paint
				b.at(1.1, y-0.06, z, func() {
					b.ahead(0, 0, -0.2, func() {
						b.lathe(22, [2]float64{0.09, 0}, [2]float64{0.14, 0.05}, [2]float64{0.145, 0.3}, [2]float64{0.1, 0.42}, [2]float64{0, 0.45})
					})
					b.astern(0, 0, -0.19, func() { b.engine(0.105, 0.17, engineIon) })
				})
			})
		})
	}
	if !b.some() {
		b.mat = armor
		b.both(func() { leg(func() { b.box(0.92, 0.5, 0, 0.04, 0.26, 0.76) }) })
		return b.finish(aoRays(lod), 0.45)
	}
	for _, z := range []float64{-0.46, 0.46} {
		b.both(func() {
			leg(func() {
				b.mat = black // pads that grip the cargo
				b.box(0.765, 0.25, z, 0.035, 0.15, 0.2)
				b.mat = glow
				b.box(0.927, 0.27, z, 0.012, 0.03, 0.17)
				b.ram(0.03, V(0.52, y-0.13, z+0.02), V(0.81, 0.5, z+0.02))
			})
			arm(func() {
				b.mat = glow
				b.box(0.888, y-0.02, z+0.118, 0.05, 0.03, 0.012)
				b.mat = steel
				b.with(move(V(0.88, y-0.1, z)), func() { b.with(rotX(90), func() { b.at(0, -0.125, 0, func() { b.disc(14, 0.045, 0.25) }) }) })
				b.at(1.1, y-0.06, z, func() { // pods: an intake band and a light
					b.mat = hazard
					b.ahead(0, 0, 0.0, func() { b.band(22, 0.145, 0, 0.04, 0.004) })
					b.mat = glowRed
					b.box(0.146, 0, 0.07, 0.012, 0.02, 0.05)
				})
			})
		})
	}
	b.both(func() {
		// The bay's sides: two rails and an armored panel between the legs.
		leg(func() {
			b.mat = armor
			b.box(0.925, 0.56, 0, 0.035, 0.26, 0.66)
			b.mat = paint
			b.box(0.945, 0.56, 0, 0.02, 0.16, 0.5)
			b.mat = gunmetal
			b.rod(10, 0.024, V(0.9, 0.76, -0.44), V(0.9, 0.76, 0.44))
			b.rod(10, 0.024, V(0.87, 0.36, -0.44), V(0.87, 0.36, 0.44))
		})
		b.mat = glowWarm // lights that shine into the bay
		b.box(0.24, y-0.165, 0.24, 0.1, 0.012, 0.05)
		b.box(0.24, y-0.165, -0.24, 0.1, 0.012, 0.05)
		// Propellant along the spine.
		b.mat = foil
		b.ahead(0.37, y+0.13, -0.36, func() {
			b.lathe(20, [2]float64{0, 0}, [2]float64{0.075, 0.02}, [2]float64{0.105, 0.07}, [2]float64{0.105, 0.65}, [2]float64{0.075, 0.7}, [2]float64{0, 0.72})
			b.mat = dark
			b.band(20, 0.105, 0.14, 0.035, 0.006)
			b.band(20, 0.105, 0.54, 0.035, 0.006)
		})
		b.mat = copper
		b.pipe(8, 0.016, V(0.37, y+0.13, -0.36), V(0.37, y+0.13, -0.5), V(0.2, y+0.04, -0.66))
		b.mat = armor // cheek plates
		b.with(move(V(0.262, y, 0.36)), func() { b.box(0, 0, 0, 0.03, 0.13, 0.2) })
		b.mat = gunmetal // thruster quads
		b.with(move(V(0.17, y-0.04, 0.8)).mul(rotZ(-60)), func() {
			b.box(0, 0, 0, 0.07, 0.05, 0.07)
			b.lathe(10, [2]float64{0, 0.02}, [2]float64{0.014, 0.03}, [2]float64{0.028, 0.07}, [2]float64{0.022, 0.07}, [2]float64{0, 0.04})
		})
		b.lamp(0.08, y-0.06, 0.915, 0.026, glowWarm)
	})
	for _, z := range []float64{-0.3, 0, 0.26} { // hoist hooks over the cargo
		b.mat = steel
		b.rod(8, 0.02, V(0, y-0.2, z), V(0, y-0.27, z))
		b.mat = hazard
		b.taper(0, y-0.285, z, 0.12, 0.05, 0.08, 1.3, 1.1, 0)
	}
	b.mat = paintDark // the back: a hatch, a grille and a dish
	b.box(0, y+0.165, 0.28, 0.26, 0.03, 0.26)
	b.vent(0, y+0.15, -0.44, 0.22, 0.2)
	b.mat = gunmetal
	b.rod(10, 0.025, V(0, y+0.14, -0.12), V(0, y+0.26, -0.12))
	b.with(move(V(0, y+0.25, -0.12)).mul(rotX(-30)), func() { b.dish(0.16) })
	b.whip(0.1, y+0.17, 0.2, 0.3)
	return b.finish(aoRays(lod), 0.45)
}
