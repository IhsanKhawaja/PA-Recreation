package lookgen

// The mine, the turret that throws units and the unit cannon (TT-9).

// Mine is a disc half in the ground with a trigger on top.
func Mine(lod int) *Model {
	b := newBuilder(lod, 0.03)
	b.maxLen = 0.3
	b.group = Body
	b.mat = dark
	b.lathe(20, [2]float64{0.95, -0.2}, [2]float64{0.95, 0.12}, [2]float64{0.72, 0.3}, [2]float64{0, 0.36})
	b.mat = paint
	b.at(0, 0.28, 0, func() { b.lathe(20, [2]float64{0.52, 0}, [2]float64{0.46, 0.12}, [2]float64{0, 0.14}) })
	b.mat = glowRed
	b.at(0, 0.42, 0, func() { b.lathe(12, [2]float64{0.13, 0}, [2]float64{0.13, 0.07}, [2]float64{0, 0.12}) })
	if b.some() {
		b.mat = gunmetal
		b.round(6, func(int) { b.box(0, 0.2, 0.84, 0.16, 0.08, 0.24) })
	}
	return b.finish(aoRays(lod), 0.4)
}

// Slinger is a turret with a long open rail that throws a small bot at a time.
func Slinger(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.17
	b.group = Body
	b.plinth(1.02)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(8, [2]float64{0.9, 0}, [2]float64{0.86, 0.16}, [2]float64{0.62, 0.26}, [2]float64{0, 0.26})
	})
	b.round(4, func(int) {
		b.with(rotY(45), func() {
			b.mat = paint
			b.slab(-0.13, 0.13, [2]float64{0.55, 0.12}, [2]float64{0.98, 0.06}, [2]float64{0.98, 0.18}, [2]float64{0.66, 0.42}, [2]float64{0.55, 0.42})
			if b.some() {
				b.mat = hazard
				b.box(0, 0.12, 0.985, 0.24, 0.06, 0.016)
			}
		})
	})
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.31, 0, func() {
		b.lathe(36, [2]float64{0.58, 0}, [2]float64{0.58, 0.06}, [2]float64{0.5, 0.1}, [2]float64{0, 0.1})
	})
	b.mat = paintDark
	b.plan(0.4, 0.5, 0.94, 0, 0, sym([2]float64{0.3, 0.42}, [2]float64{0.48, 0.2}, [2]float64{0.48, -0.44}, [2]float64{0.32, -0.6})...)
	const ty, tz = 0.74, -0.22
	b.both(func() {
		b.mat = paint
		b.slab(0.3, 0.42, [2]float64{-0.46, 0.48}, [2]float64{0.3, 0.48}, [2]float64{0.1, 0.8}, [2]float64{-0.26, 0.94}, [2]float64{-0.46, 0.74})
		b.mat = steel
		b.cylX(20, 0.39, ty, tz, 0.1, 0.12)
		if b.some() {
			b.mat = glow
			b.box(0.424, 0.56, -0.08, 0.012, 0.026, 0.34)
		}
	})
	if b.some() { // the rack of folded bots behind
		b.mat = dark
		b.box(0, 0.62, -0.6, 0.5, 0.26, 0.2)
		b.mat = paint
		for i := range 3 {
			b.at(-0.16+0.16*float64(i), 0.78, -0.6, func() { b.ball(12, 0.07) })
		}
	}
	b.group = Barrel
	b.with(move(V(0, ty, tz)).mul(rotX(-38)), func() {
		b.both(func() {
			b.mat = gunmetal
			b.box(0.15, 0.02, 0.5, 0.08, 0.13, 1.5)
			b.mat = hazard
			b.box(0.15, 0.03, 1.22, 0.1, 0.15, 0.08)
			if b.some() {
				b.mat = glow
				b.box(0.108, 0.07, 0.5, 0.012, 0.03, 1.3)
			}
		})
		b.mat = dark
		for i := range 4 {
			b.box(0, -0.05, -0.08+0.4*float64(i), 0.34, 0.05, 0.08)
		}
		b.mat = armor // the sled, with the next one on it
		b.box(0, 0.05, -0.12, 0.22, 0.06, 0.26)
		b.mat = paint
		b.at(0, 0.16, -0.12, func() { b.ball(16, 0.1) })
		b.muzzleAt(0, 0.16, 1.26)
	})
	return b.finish(aoRays(lod), 0.5)
}

// UnitCannon is a factory in the foot of a huge barrel that points at the sky.
func UnitCannon(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.18
	b.group = Body
	b.plinth(1.04)
	b.mat = armor
	b.at(0, 0.04, 0, func() {
		b.lathe(12, [2]float64{0.95, 0}, [2]float64{0.95, 0.12}, [2]float64{0.78, 0.24}, [2]float64{0.46, 0.3}, [2]float64{0, 0.3})
	})
	b.round(6, func(i int) {
		b.mat = paint // buttresses up to the barrel's collar
		b.slab(-0.1, 0.1, [2]float64{0.3, 0.2}, [2]float64{0.98, 0.04}, [2]float64{0.98, 0.18}, [2]float64{0.52, 0.72}, [2]float64{0.3, 0.86})
		if b.some() {
			b.mat = hazard
			b.box(0, 0.11, 0.985, 0.18, 0.06, 0.016)
			b.mat = glow
			b.with(move(V(0, 0.47, 0.745)).mul(rotX(-40.4)), func() { b.box(0, 0, 0, 0.04, 0.34, 0.014) })
		}
		b.with(rotY(30), func() {
			if i%2 == 0 { // doors where the bots are put together
				b.mat = dark
				b.box(0, 0.24, 0.66, 0.4, 0.34, 0.34)
				b.mat = paintDark
				b.box(0, 0.43, 0.66, 0.46, 0.05, 0.4)
				b.mat = glowBuild
				b.box(0, 0.22, 0.835, 0.28, 0.2, 0.014)
				b.with(move(V(0, 0.36, 0.84)).mul(rotX(140)), func() { b.emitter(0.022) })
			} else if b.some() {
				b.mat = dark
				b.box(0, 0.22, 0.72, 0.34, 0.1, 0.24)
				for k := -1; k <= 1; k++ {
					b.at(0.11*float64(k), 0.27, 0.72, func() { b.shell(0.045, 0.22) })
				}
			}
		})
	})
	b.at(0, 0.3, 0, func() {
		b.mat = gunmetal // the barrel, hollow at the top
		b.lathe(32, [2]float64{0.38, 0}, [2]float64{0.36, 0.4}, [2]float64{0.3, 0.5}, [2]float64{0.27, 1.18}, [2]float64{0.34, 1.22}, [2]float64{0.34, 1.36}, [2]float64{0.24, 1.36}, [2]float64{0.22, 1.1}, [2]float64{0, 1.1})
		b.mat = paint
		b.band(32, 0.375, 0.3, 0.12, 0.012)
		b.band(32, 0.34, 1.25, 0.08, 0.012)
		b.mat = glow
		for i := range 4 {
			b.band(32, 0.302-0.007*float64(i), 0.54+0.16*float64(i), 0.03, 0.006)
		}
	})
	if b.some() {
		b.round(3, func(int) { // pistons along the barrel
			b.with(rotY(60), func() {
				b.mat = steel
				b.rod(12, 0.036, V(0, 0.72, 0.42), V(0, 1.44, 0.31))
				b.mat = armor
				b.rod(12, 0.055, V(0, 0.6, 0.44), V(0, 1.04, 0.38))
			})
		})
		b.whip(0.6, 0.3, -0.5, 0.5)
	}
	return b.finish(aoRays(lod), 0.5)
}
