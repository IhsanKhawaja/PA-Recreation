package lookgen

// The two bots that put the army back together, and the rig over a gas giant.

// mender is what the two bots share: a wedge of a body leaning into its walk
// with a drum of wire on its back and work lights in front. w is how wide it
// is, arms how many welders it has on each side.
func mender(lod int, w float64, arms int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.16
	b.group = Body
	b.botLegs(legSpec{x: w * 0.62, hip: 0.66, knee: 0.38, kneeZ: 0.12, w: w * 0.5, plate: paintDark})
	b.mat = dark
	b.box(0, 0.68, 0, w*1.3, 0.14, 0.4)
	b.mat = paint
	b.slab(-w, w, [2]float64{-0.36, 0.74}, [2]float64{0.3, 0.74}, [2]float64{0.52, 0.94}, [2]float64{0.4, 1.2}, [2]float64{-0.14, 1.34}, [2]float64{-0.42, 1.22})
	b.mat = armor // the wire drum
	b.cylX(26, 0, 1.12, -0.46, 0.27, w*1.5)
	if b.some() {
		b.mat = copper
		b.cylX(26, 0, 1.12, -0.46, 0.285, w*1.05)
		b.mat = gunmetal
		b.both(func() {
			b.cylX(18, w*0.77, 1.12, -0.46, 0.12, 0.06)
			b.slab(w*0.98, w*1.06, [2]float64{-0.24, 0.84}, [2]float64{0.3, 0.84}, [2]float64{0.24, 1.12}, [2]float64{-0.18, 1.18})
		})
		b.mat = hazard
		b.with(move(V(0, 1.283, 0.12)).mul(rotX(14.5)), func() { b.box(0, 0, 0, w*1.2, 0.02, 0.09) })
		b.mat = glass
		b.with(move(V(0, 1.07, 0.465)).mul(rotX(-25)), func() { b.box(0, 0, 0, w*1.1, 0.14, 0.03) })
	}
	b.both(func() { b.lamp(w*0.6, 0.86, 0.45, 0.07, glowWarm) })
	b.whip(w*0.7, 1.24, -0.2, 0.42)
	b.group = Arm
	b.both(func() {
		for i := range arms {
			z, k := 0.1-0.3*float64(i), 1-0.18*float64(i)
			sh, el, wr := V(w*1.12, 1.06, z), V(w*1.55, 1.42*k+0.1, z+0.14), V(w*1.2, 1.0*k, z+0.62)
			b.mat = gunmetal
			b.cylX(16, w*1.08, 1.06, z, 0.085, 0.14)
			b.rod(12, 0.045, sh, el)
			b.mat = hazard
			b.at(el.X, el.Y, el.Z, func() { b.ball(14, 0.062) })
			b.mat = gunmetal
			b.rod(12, 0.036, el, wr)
			b.with(move(wr).mul(rotX(120)), func() { b.emitter(0.055) })
		}
	})
	return b.finish(aoRays(lod), 0.5)
}

// Welder heals what is damaged around it.
func Welder(lod int) *Model { return mender(lod, 0.36, 1) }

// Overhauler is its big sister with four arms.
func Overhauler(lod int) *Model { return mender(lod, 0.42, 2) }

// Skimrig floats over a gas giant: a ring of tanks around a pump whose hose
// hangs into the clouds.
func Skimrig(lod int) *Model {
	b := newBuilder(lod, 0.008)
	b.maxLen = 0.13
	b.group = Body
	const y = 0.5
	b.drum(0.3, y-0.16, y+0.36, 6)
	b.mat = gunmetal
	b.at(0, y+0.36, 0, func() {
		b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.13, 0.08}, [2]float64{0.13, 0.2}, [2]float64{0.17, 0.24}, [2]float64{0.17, 0.3}, [2]float64{0, 0.3})
		b.mat = glowWarm // the flare
		b.at(0, 0.29, 0, func() { b.disc(20, 0.12, 0.03) })
	})
	b.round(4, func(i int) {
		b.with(rotY(45), func() {
			b.mat = gunmetal
			b.box(0, y+0.06, 0.42, 0.08, 0.08, 0.4)
			b.mat = foil
			b.at(0, y-0.18, 0.74, func() {
				b.lathe(26, [2]float64{0, 0}, [2]float64{0.15, 0.04}, [2]float64{0.2, 0.12}, [2]float64{0.2, 0.42}, [2]float64{0.15, 0.5}, [2]float64{0, 0.54})
			})
			if b.some() {
				b.mat = paintDark
				b.at(0, y-0.02, 0.74, func() { b.band(26, 0.2, 0, 0.14, 0.02) })
				b.mat = gunmetal
				b.pipe(8, 0.024, V(0, y+0.36, 0.74), V(0, y+0.44, 0.6), V(0, y+0.3, 0.28))
			}
		})
		b.mat = gunmetal
		b.with(rotY(-90), func() {
			b.rod(10, 0.028, V(0.28, y+0.12, 0), V(0.62, y+0.12, 0))
			b.panels(0.6, 1.3, y+0.12, 0, 0.36, 4)
		})
	})
	b.with(move(V(0, y-0.14, 0)).mul(rotX(180)), func() { // the hose
		b.mat = dark
		b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.16, 0.1}, [2]float64{0.08, 0.16}, [2]float64{0.08, 1.5}, [2]float64{0.16, 1.62}, [2]float64{0.13, 1.7}, [2]float64{0, 1.66})
		if b.some() {
			b.mat = hazard
			for i := range 6 {
				b.band(18, 0.08, 0.32+0.2*float64(i), 0.05, 0.014)
			}
		}
	})
	return b.finish(aoRays(lod), 0.4)
}
