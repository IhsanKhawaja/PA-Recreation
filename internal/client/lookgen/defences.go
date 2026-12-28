package lookgen

// The defences that reach into orbit: the Skylance's fork on its slim tower,
// and the Ballista's missile on its rail.

// Skylance shoots satellites: a slim round tower on three fins, its head
// a tall fork pointing 70 degrees up with coils glowing between the prongs.
func Skylance(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.0)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(24, [2]float64{0.76, 0}, [2]float64{0.74, 0.1}, [2]float64{0.52, 0.2}, [2]float64{0.46, 0.21}, [2]float64{0, 0.21})
	})
	b.mat = gunmetal
	b.lathe(28, [2]float64{0.38, 0.26}, [2]float64{0.29, 0.36}, [2]float64{0.26, 0.6}, [2]float64{0.38, 0.7}, [2]float64{0.38, 0.75}, [2]float64{0, 0.75})
	if b.some() {
		b.mat = glow
		b.band(28, 0.275, 0.43, 0.03, 0.016)
		b.band(28, 0.268, 0.51, 0.03, 0.016)
	}
	b.round(3, func(int) { // fins
		b.mat = paint
		b.slab(-0.11, 0.11, [2]float64{0.26, 0.1}, [2]float64{0.95, 0.05}, [2]float64{0.93, 0.18}, [2]float64{0.6, 0.48}, [2]float64{0.4, 0.62}, [2]float64{0.26, 0.62})
		if !b.some() {
			return
		}
		b.mat = hazard
		b.box(0, 0.115, 0.946, 0.2, 0.05, 0.02)
		b.mat = armor
		b.both(func() {
			b.slab(0.105, 0.135, [2]float64{0.4, 0.12}, [2]float64{0.86, 0.1}, [2]float64{0.84, 0.17}, [2]float64{0.5, 0.35}, [2]float64{0.4, 0.35})
		})
		b.with(move(V(0, 0.333, 0.768)).mul(rotX(-47.7)), func() { b.seam(0.045, 0.24, glow) })
		b.with(rotY(60), func() { // a transformer between each two
			b.mat = dark
			b.taper(0, 0.25, 0.62, 0.26, 0.2, 0.2, 0.85, 0.75, 0)
			b.mat = glowWarm
			b.small(func() { b.box(0, 0.25, 0.713, 0.13, 0.028, 0.02) })
			b.mat = copper
			b.both(func() { b.pipe(8, 0.022, V(0.06, 0.32, 0.6), V(0.06, 0.4, 0.5), V(0.06, 0.62, 0.3)) })
		})
	})

	b.group = Turret
	b.mat = dark
	b.at(0, 0.75, 0, func() { b.disc(28, 0.41, 0.045) })
	b.mat = paintDark
	b.plan(0.79, 0.87, 0.95, 0, -0.06, sym([2]float64{0.2, 0.32}, [2]float64{0.42, 0.18}, [2]float64{0.42, -0.28}, [2]float64{0.26, -0.46})...)
	b.both(func() { // the cheeks the lance hangs between
		b.mat = paint
		b.slab(0.34, 0.45, [2]float64{-0.27, 0.8}, [2]float64{0.25, 0.8}, [2]float64{0.21, 0.97}, [2]float64{0.09, 1.19}, [2]float64{-0.09, 1.19}, [2]float64{-0.24, 0.98})
		if !b.some() {
			return
		}
		b.mat = armor
		b.slab(0.445, 0.48, [2]float64{-0.2, 0.83}, [2]float64{0.18, 0.83}, [2]float64{0.15, 0.95}, [2]float64{-0.17, 0.95})
		b.mat = steel
		b.cylX(18, 0.465, 1.06, 0, 0.07, 0.06)
		b.mat = glow
		b.small(func() { b.box(0.483, 0.89, -0.01, 0.012, 0.026, 0.22) })
		b.at(0.14, 0.86, -0.34, func() { b.cell(0.085, 0.24, 2) })
	})
	b.whip(-0.3, 0.86, -0.3, 0.5)

	b.group = Barrel
	b.with(move(V(0, 1.06, 0)).mul(rotX(20)), func() { // +Y along the lance
		b.mat = gunmetal
		b.cylX(18, 0, 0, 0, 0.09, 0.7)
		b.mat = paintDark // breech
		b.slab(-0.29, 0.29, [2]float64{-0.12, -0.2}, [2]float64{0.1, -0.2}, [2]float64{0.17, -0.1}, [2]float64{0.17, 0.09}, [2]float64{0.1, 0.15}, [2]float64{-0.13, 0.15}, [2]float64{-0.19, 0.08}, [2]float64{-0.19, -0.12})
		b.muzzleAt(0, 0.9, 0)
		b.both(func() { // a prong: painted root, bare tip leaning in
			b.mat = paint
			b.slab(0.155, 0.265, [2]float64{-0.11, 0.1}, [2]float64{0.11, 0.1}, [2]float64{0.125, 0.34}, [2]float64{0.075, 0.6}, [2]float64{-0.075, 0.6}, [2]float64{-0.125, 0.34})
			b.with(move(V(0.21, 0.56, 0)).mul(rotZ(9)), func() {
				b.mat = gunmetal
				b.slab(-0.038, 0.038, [2]float64{-0.062, 0}, [2]float64{0.062, 0}, [2]float64{0.055, 0.29}, [2]float64{0.02, 0.38}, [2]float64{-0.02, 0.38}, [2]float64{-0.055, 0.29})
				if b.some() {
					b.mat = glow
					b.small(func() { b.box(-0.04, 0.17, 0, 0.012, 0.27, 0.045) })
				}
			})
			if b.some() {
				b.mat = armor
				b.small(func() {
					b.with(move(V(0.265, 0.3, 0)), func() { b.box(0, 0, 0, 0.03, 0.26, 0.13) })
				})
				b.mat = hazard
				b.small(func() { b.box(0.21, 0.555, 0, 0.118, 0.03, 0.172) })
			}
		})
		if !b.some() {
			b.mat = glow
			b.lathe(12, [2]float64{0.11, 0.15}, [2]float64{0.075, 0.62}, [2]float64{0, 0.66})
			return
		}
		b.mat = copper // the coil stack
		b.lathe(16, [2]float64{0.06, 0.14}, [2]float64{0.04, 0.62}, [2]float64{0, 0.62})
		for i := range 5 {
			r := 0.118 - 0.011*float64(i)
			b.at(0, 0.185+0.09*float64(i), 0, func() {
				b.mat = glow
				b.lathe(20, [2]float64{0.03, 0}, [2]float64{r, 0.008}, [2]float64{r, 0.042}, [2]float64{0.03, 0.05})
			})
		}
		b.mat = glow
		b.at(0, 0.67, 0, func() { b.ball(14, 0.055) })
	})
	return b.finish(aoRays(lod), 0.5)
}

// Ballista launches one great missile at a time off a tilted rail, over a
// square armored base. Two more stand ready behind it, under a hoist.
func Ballista(lod int) *Model {
	b := newBuilder(lod, 0.0105)
	b.maxLen = 0.17
	b.group = Body
	b.slabFoot(2.08, 2.08)
	const c = 0.2
	b.mat = armor
	b.plan(0.05, 0.38, 0.9, 0, 0, sym([2]float64{0.94 - c, 0.94}, [2]float64{0.94, 0.94 - c}, [2]float64{0.94, c - 0.94}, [2]float64{0.94 - c, -0.94})...)
	b.round(4, func(i int) {
		b.with(rotY(45), func() { // corner bastions
			b.mat = paint
			b.slab(-0.27, 0.27, [2]float64{0.72, 0.06}, [2]float64{1.24, 0.05}, [2]float64{1.22, 0.24}, [2]float64{1.06, 0.48}, [2]float64{0.8, 0.52}, [2]float64{0.72, 0.52})
			if !b.some() {
				return
			}
			b.hazards(0, 0.13, 1.236, 0.48, 0.06, 0.014, 7)
			b.with(move(V(0, 0.36, 1.143)).mul(rotX(-33.7)), func() { b.seam(0.28, 0.05, glow) })
			b.mat = armor
			b.both(func() {
				b.slab(0.265, 0.3, [2]float64{0.8, 0.1}, [2]float64{1.12, 0.1}, [2]float64{1.1, 0.22}, [2]float64{1.0, 0.38}, [2]float64{0.8, 0.38})
			})
		})
		if !b.some() {
			return
		}
		b.with(move(V(0, 0.21, 0.925)).mul(rotX(-15.8)), func() { // the wall between them
			if i == 0 { // a blast door
				b.mat = dark
				b.small(func() { b.box(0, 0, 0, 0.42, 0.24, 0.03) })
				b.at(0, 0.05, 0.018, func() { b.ports(3, 0.1, 0.06, 0.035) })
				b.hazards(0, -0.08, 0.018, 0.38, 0.045, 0.012, 7)
				return
			}
			b.with(rotX(90), func() { b.louvre(0, 0, 0, 0.42, 0.2) })
		})
	})
	b.mat = gunmetal
	b.at(0, 0.36, 0, func() {
		b.lathe(32, [2]float64{0.74, 0}, [2]float64{0.74, 0.08}, [2]float64{0.68, 0.13}, [2]float64{0, 0.13})
		if b.some() {
			b.mat = glow
			b.ring(32, 0.74, 0.03, 0.03, 0.008)
		}
	})

	b.group = Turret
	b.mat = dark
	b.at(0, 0.48, 0, func() { b.disc(32, 0.62, 0.05) })
	b.mat = paintDark
	b.plan(0.52, 0.63, 0.96, 0, -0.1, sym([2]float64{0.36, 0.52}, [2]float64{0.58, 0.32}, [2]float64{0.62, -0.5}, [2]float64{0.5, -0.92})...)
	b.both(func() { // the towers the rail swings between
		b.mat = paint
		b.slab(0.36, 0.53, [2]float64{-0.34, 0.6}, [2]float64{0.38, 0.6}, [2]float64{0.33, 0.82}, [2]float64{0.13, 1.17}, [2]float64{-0.13, 1.17}, [2]float64{-0.32, 0.9})
		b.mat = steel
		b.cylX(20, 0.52, 1.02, 0, 0.095, 0.1)
		if !b.some() {
			return
		}
		b.mat = armor
		b.slab(0.525, 0.57, [2]float64{-0.27, 0.64}, [2]float64{0.31, 0.64}, [2]float64{0.27, 0.8}, [2]float64{0.18, 0.88}, [2]float64{-0.2, 0.88}, [2]float64{-0.27, 0.8})
		b.mat = glow
		b.small(func() { b.box(0.574, 0.77, 0.01, 0.012, 0.03, 0.34) })
		b.mat = hazard
		b.small(func() { b.box(0.445, 0.7, 0.372, 0.13, 0.05, 0.014) })
	})
	// The magazine: a spare missile in each well.
	b.mat = paint
	b.slab(-0.6, 0.6, [2]float64{-0.95, 0.6}, [2]float64{-0.46, 0.6}, [2]float64{-0.5, 0.94}, [2]float64{-0.88, 0.94}, [2]float64{-0.95, 0.84})
	b.both(func() {
		b.at(0.35, 0.93, -0.69, func() {
			b.mat = gunmetal
			b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.2, 0.04}, [2]float64{0.165, 0.04}, [2]float64{0.165, 0.01}, [2]float64{0, 0.01})
			b.missileHead(0.14, 0.44)
		})
		if b.some() {
			b.mat = armor
			b.box(0.608, 0.76, -0.7, 0.03, 0.2, 0.3)
			b.with(move(V(0.35, 0.72, -0.952)).mul(rotY(180)), func() { b.hazards(0, 0, 0, 0.34, 0.06, 0.014, 5) })
		}
	})
	b.mat = dark // what turns the blast aside
	b.slab(-0.27, 0.27, [2]float64{-0.47, 0.62}, [2]float64{-0.26, 0.62}, [2]float64{-0.47, 0.88})
	// The hoist, a claw over each spare.
	b.mat = hazard
	b.taper(0, 1.2, -0.83, 0.13, 0.62, 0.13, 0.75, 0.75, 0.02)
	b.taper(0, 1.52, -0.77, 0.94, 0.085, 0.13, 0.96, 0.8, 0)
	if b.some() {
		b.mat = dark
		b.box(0, 1.565, -0.78, 0.24, 0.07, 0.17)
		b.mat = glowRed
		b.at(0, 1.615, -0.78, func() { b.ball(10, 0.03) })
		b.both(func() {
			b.ram(0.022, V(0.05, 1.16, -0.79), V(0.3, 1.49, -0.77))
			b.mat = gunmetal
			b.box(0.35, 1.49, -0.72, 0.1, 0.07, 0.16)
			b.mat = steel
			b.rod(8, 0.014, V(0.35, 1.47, -0.69), V(0.35, 1.4, -0.69))
			b.mat = gunmetal
			for _, x := range []float64{-0.07, 0.07} {
				b.rod(8, 0.014, V(0.35, 1.42, -0.69), V(0.35+x, 1.33, -0.69))
			}
		})
	}
	b.whip(-0.54, 0.93, -0.88, 0.55)

	b.group = Barrel
	b.with(move(V(0, 1.02, 0)).mul(rotX(45)), func() { // +Y along the rail, the missile on its -Z side
		b.mat = gunmetal
		b.cylX(20, 0, 0, 0.02, 0.085, 0.76)
		b.mat = paintDark
		b.slab(-0.27, 0.27, [2]float64{-0.03, -0.24}, [2]float64{0.08, -0.24}, [2]float64{0.14, -0.12}, [2]float64{0.14, 0.18}, [2]float64{0.08, 0.3}, [2]float64{-0.03, 0.3})
		b.both(func() {
			b.mat = armor
			b.box(0.12, 0.14, -0.03, 0.055, 1.0, 0.09)
			// Clamps that hold it.
			b.mat = paint
			for _, y := range []float64{-0.1, 0.4} {
				b.plan(y-0.055, y+0.055, 1, 0, 0, [2]float64{0.165, 0.02}, [2]float64{0.25, 0.02}, [2]float64{0.25, -0.24}, [2]float64{0.21, -0.32}, [2]float64{0.165, -0.32})
			}
			if b.some() {
				b.mat = glow
				b.small(func() {
					for _, y := range []float64{-0.1, 0.4} {
						b.box(0.252, y, -0.13, 0.012, 0.035, 0.16)
					}
				})
				b.ram(0.028, V(0.17, -0.2, 0.17), V(0.13, 0.52, 0.03))
			}
		})
		if b.some() {
			b.mat = hazard
			for i := range 5 {
				b.small(func() { b.box(0, -0.3+0.22*float64(i), -0.02, 0.2, 0.045, 0.045) })
			}
		}
		const r, l = 0.15, 1.3
		b.at(0, -0.35, -0.25, func() { b.ballistaMissile(r, l) })
		b.muzzleAt(0, l-0.35, -0.25)
	})
	return b.finish(aoRays(lod), 0.5)
}

var noseRed = Mat{Col: [3]uint8{196, 34, 24}, Rough: 0.38}

// ballistaMissile is the big missile along +Y, tail at the origin.
func (b *builder) ballistaMissile(r, l float64) {
	if b.some() {
		b.rocket(r, l, 0.65, r*1.75, noseRed)
		return
	}
	b.mat = hullGrey
	b.lathe(20, [2]float64{r * 0.7, 0}, [2]float64{r, l * 0.08}, [2]float64{r, l * 0.32})
	b.lathe(20, [2]float64{r, l * 0.46}, [2]float64{r, l * 0.7})
	b.mat = paint
	b.lathe(20, [2]float64{r, l * 0.32}, [2]float64{r, l * 0.46})
	b.with(rotY(45), func() {
		b.box(0, l*0.09, 0, r*3.5, l*0.13, r*0.14)
		b.box(0, l*0.09, 0, r*0.14, l*0.13, r*3.5)
	})
	b.mat = noseRed
	b.lathe(20, [2]float64{r, l * 0.7}, [2]float64{r * 0.76, l * 0.86}, [2]float64{0, l})
}

// missileHead is the top h of the same missile, standing in its well.
func (b *builder) missileHead(r, h float64) {
	b.mat = hullGrey
	b.lathe(20, [2]float64{r, 0}, [2]float64{r, h * 0.28})
	b.mat = noseRed
	if !b.some() {
		b.lathe(16, [2]float64{r, h * 0.28}, [2]float64{r * 0.76, h * 0.65}, [2]float64{0, h})
		return
	}
	b.lathe(20, [2]float64{r, h * 0.28}, [2]float64{r * 0.93, h * 0.47}, [2]float64{r * 0.76, h * 0.65}, [2]float64{r * 0.46, h * 0.85}, [2]float64{r * 0.16, h * 0.97}, [2]float64{0, h})
	b.mat = black
	b.ring(20, r, h*0.22, h*0.05, 0.005)
}
