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

// CannonRest is how far up the unit cannon's barrel points at rest, degrees (defs.CannonRaised).
const CannonRest = 54.5

// UnitCannon is a howitzer big enough to load with bots: a stepped barrel with
// a muzzle brake, a breech and recoil cylinders, on a mount that turns on a
// round emplacement. The bots are put together on a pad on its rim.
func UnitCannon(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.19
	b.group = Body
	b.plinth(1.06)
	b.mat = deck
	b.at(0, 0.05, 0, func() {
		b.lathe(12, [2]float64{1.0, 0}, [2]float64{1.0, 0.07}, [2]float64{0.97, 0.1}, [2]float64{0, 0.1})
	})
	b.mat = armor
	b.at(0, 0.14, 0, func() {
		b.lathe(24, [2]float64{0.7, 0}, [2]float64{0.66, 0.2}, [2]float64{0.62, 0.23}, [2]float64{0, 0.23})
	})
	b.mat = armor // the pad where a bot is put together, and a hatch to the breech
	b.at(0, 0.145, 0.8, func() {
		b.lathe(32, [2]float64{0.3, 0}, [2]float64{0.29, 0.025}, [2]float64{0, 0.025})
	})
	if b.some() {
		b.mat = glowBuild
		b.at(0, 0.152, 0.8, func() { b.lathe(32, [2]float64{0.225, 0.017}, [2]float64{0.24, 0.024}, [2]float64{0.255, 0.017}) })
		b.stripes(0, 0.156, 1.02, 0.5, 0.012, 0.05, 8)
	}
	b.both(func() { b.with(move(V(0.47, 0.14, 0.76)), func() { b.padArm(-78) }) })
	b.round(6, func(i int) { // buttresses that carry the recoil into the ground
		if i == 0 {
			return // the pad
		}
		b.mat = paint
		b.slab(-0.15, 0.15, [2]float64{0.56, 0.12}, [2]float64{1.06, 0.03}, [2]float64{1.06, 0.2}, [2]float64{0.84, 0.42}, [2]float64{0.7, 0.45}, [2]float64{0.56, 0.45})
		if !b.some() {
			return
		}
		b.mat = hazard
		b.box(0, 0.115, 1.063, 0.28, 0.055, 0.016)
		b.mat = glow
		b.with(move(V(0, 0.315, 0.957)).mul(rotX(-45)), func() { b.box(0, 0, 0, 0.06, 0.2, 0.012) })
		b.mat = armor
		b.both(func() {
			b.slab(0.15, 0.18, [2]float64{0.58, 0.1}, [2]float64{0.99, 0.08}, [2]float64{0.99, 0.17}, [2]float64{0.8, 0.35}, [2]float64{0.58, 0.35})
		})
		if i == 2 || i == 3 {
			b.with(rotY(30), func() { // charges for the next shots
				b.mat = dark
				b.box(0, 0.18, 0.83, 0.42, 0.08, 0.18)
				for k := -1; k <= 1; k++ {
					b.at(0.13*float64(k), 0.21, 0.83, func() { b.shell(0.055, 0.25) })
				}
			})
		}
	})
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.37, 0, func() {
		b.lathe(44, [2]float64{0.63, 0}, [2]float64{0.63, 0.05}, [2]float64{0.58, 0.08}, [2]float64{0, 0.08})
		if b.some() {
			b.mat = glow
			b.band(44, 0.63, 0.013, 0.022, 0.005)
		}
	})
	b.mat = paintDark
	b.plan(0.45, 0.56, 0.95, 0, 0, sym([2]float64{0.34, 0.5}, [2]float64{0.58, 0.24}, [2]float64{0.58, -0.36}, [2]float64{0.38, -0.55})...)
	const ty = 0.96 // the trunnions, right over the middle, so that it turns and tips about one point
	b.both(func() {
		b.mat = paint // cheeks
		b.slab(0.38, 0.54, [2]float64{-0.46, 0.54}, [2]float64{0.42, 0.54}, [2]float64{0.38, 0.7}, [2]float64{0.17, 1.12}, [2]float64{-0.12, 1.16}, [2]float64{-0.44, 0.8})
		b.mat = steel
		b.cylX(28, 0.46, ty, 0, 0.15, 0.24)
		if !b.some() {
			return
		}
		b.mat = dark
		b.cylX(28, 0.58, ty, 0, 0.095, 0.05)
		b.mat = armor
		b.slab(0.54, 0.575, [2]float64{-0.38, 0.56}, [2]float64{0.34, 0.56}, [2]float64{0.31, 0.68}, [2]float64{-0.36, 0.72})
		b.mat = glow
		b.box(0.578, 0.65, -0.02, 0.012, 0.026, 0.42)
		b.mat = hazard
		b.box(0.578, 0.595, -0.02, 0.012, 0.03, 0.56)
		b.mat = copper // power to the breech
		b.pipe(10, 0.024, V(0.46, 0.56, -0.47), V(0.46, 0.78, -0.48), V(0.3, 0.78, -0.42))
		b.whip(0.46, 1.14, -0.12, 0.42)
	})
	b.group = Barrel
	b.with(move(V(0, ty, 0)).mul(rotX(90-CannonRest)), func() { // +Y runs up the barrel, +Z under it
		b.mat = dark // breech block and its lock
		b.lathe(28, [2]float64{0, -0.5}, [2]float64{0.2, -0.5}, [2]float64{0.25, -0.46}, [2]float64{0.25, -0.4}, [2]float64{0.33, -0.38}, [2]float64{0.33, -0.18}, [2]float64{0.3, -0.16})
		b.mat = paint // the cradle
		b.box(0, 0.02, 0, 0.68, 0.4, 0.62)
		b.mat = gunmetal
		b.lathe(36, [2]float64{0.31, 0.2}, [2]float64{0.31, 0.44}, [2]float64{0.265, 0.5}, [2]float64{0.255, 0.92}, [2]float64{0.225, 0.98}, [2]float64{0.215, 1.34})
		b.mat = dark // the muzzle brake, and a bore a bot fits in
		b.lathe(36, [2]float64{0.215, 1.32}, [2]float64{0.32, 1.35}, [2]float64{0.32, 1.42}, [2]float64{0.235, 1.43}, [2]float64{0.235, 1.465}, [2]float64{0.32, 1.475}, [2]float64{0.32, 1.6}, [2]float64{0.3, 1.62},
			[2]float64{0.185, 1.62}, [2]float64{0.175, 1.1}, [2]float64{0, 1.1})
		b.muzzleAt(0, 1.62, 0)
		if !b.some() {
			return
		}
		b.mat = glowBuild // the charge, deep down
		b.at(0, 1.105, 0, func() { b.disc(24, 0.12, 0.01) })
		b.mat = paint
		b.band(36, 0.31, 0.24, 0.09, 0.012)
		b.band(36, 0.32, 1.5, 0.07, 0.008)
		b.mat = hazard
		b.band(36, 0.225, 1.05, 0.05, 0.006)
		b.mat = glow
		for i := range 4 {
			b.band(36, 0.262, 0.54+0.09*float64(i), 0.026, 0.008)
		}
		b.both(func() { // recoil cylinders on top, their rods up to the barrel
			b.mat = armor
			b.rod(14, 0.062, V(0.17, -0.12, -0.36), V(0.17, 0.42, -0.36))
			b.mat = steel
			b.rod(12, 0.034, V(0.17, 0.42, -0.36), V(0.17, 0.86, -0.36))
			b.mat = dark
			b.box(0.17, 0.86, -0.3, 0.12, 0.07, 0.2)
			for i := range 4 { // bolts of the breech
				b.at(0.24-0.09*float64(i), -0.5, 0.12-0.1*float64(i%2), func() { b.disc(8, 0.03, 0.03) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}
