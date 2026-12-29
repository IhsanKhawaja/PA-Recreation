package lookgen

// The carrier and its drones (TT-13).

// Aerie is a flat deck with rows of drones on it, catapults over the bow and an
// island to one side.
func Aerie(lod int) *Model {
	b := newBuilder(lod, 0.0055)
	b.maxLen = 0.18
	b.group = Body
	const h = 0.24
	b.capitalHull(0.62, -1.16, 1.12, h, 0.5, 0.03)
	b.mat = armor // the flight deck, wider than the hull, with an angled lane
	b.plan(h+0.05, h+0.1, 1.03, 0, 0, [2]float64{-0.2, 1.1}, [2]float64{0.2, 1.1}, [2]float64{0.36, 0.72}, [2]float64{0.42, -0.2}, [2]float64{0.42, -0.86}, [2]float64{0.3, -1.1}, [2]float64{-0.36, -1.1}, [2]float64{-0.5, -0.6}, [2]float64{-0.5, 0.3}, [2]float64{-0.34, 0.76})
	const d = h + 0.1
	b.mat = deck
	b.plan(d, d+0.008, 1, 0, 0, [2]float64{-0.17, 1.08}, [2]float64{0.17, 1.08}, [2]float64{0.33, 0.7}, [2]float64{0.39, -0.2}, [2]float64{0.39, -0.84}, [2]float64{0.28, -1.07}, [2]float64{-0.34, -1.07}, [2]float64{-0.47, -0.58}, [2]float64{-0.47, 0.28}, [2]float64{-0.31, 0.74})
	b.both(func() { // the catapults
		b.mat = dark
		b.box(0.1, d+0.01, 0.66, 0.06, 0.012, 0.78)
		b.mat = glow
		b.box(0.1, d+0.018, 0.66, 0.014, 0.006, 0.74)
	})
	if b.some() {
		b.mat = hazard
		b.box(0, d+0.011, 1.06, 0.3, 0.006, 0.02)
		b.box(-0.2, d+0.011, -0.4, 0.014, 0.006, 1.1)
		b.mat = glowWarm
		for i := range 8 {
			z := 0.55 - 0.2*float64(i)
			b.box(-0.45, d+0.012, z*0.8-0.1, 0.016, 0.01, 0.03)
			b.box(0.375, d+0.012, z*0.8-0.3, 0.016, 0.01, 0.03)
		}
	}
	b.mat = paint // the island
	b.plan(d, d+0.2, 0.92, 0.31, -0.16, [2]float64{0.27, 0.12}, [2]float64{0.35, 0.12}, [2]float64{0.39, 0.02}, [2]float64{0.39, -0.36}, [2]float64{0.35, -0.44}, [2]float64{0.25, -0.44}, [2]float64{0.23, -0.36}, [2]float64{0.23, 0.02})
	b.mat = armor
	b.plan(d+0.2, d+0.3, 0.9, 0.31, -0.08, [2]float64{0.27, 0.08}, [2]float64{0.35, 0.08}, [2]float64{0.38, 0}, [2]float64{0.38, -0.2}, [2]float64{0.24, -0.2}, [2]float64{0.24, 0})
	if b.some() {
		b.mat = glass
		b.box(0.31, d+0.26, 0.055, 0.1, 0.035, 0.04)
		b.mat = glow
		b.box(0.2285, d+0.13, -0.18, 0.012, 0.018, 0.3)
		b.mat = dark
		b.taper(0.32, d+0.23, -0.34, 0.1, 0.1, 0.14, 0.8, 0.8, -0.02)
	}
	b.at(0.31, 0, 0, func() { b.shipMast(d+0.3, -0.1, 0.26) })
	n := b.pick(4, 4, 2)
	for i := range n { // drones on the deck, noses to the lane
		b.with(move(V(-0.34, d+0.03, 0.18-0.26*float64(i))).mul(rotY(35)), func() { b.gadfly(0.09) })
		b.with(move(V(0.1, d+0.03, -0.36-0.19*float64(i))).mul(rotY(-20)), func() { b.gadfly(0.09) })
	}
	return b.finish(aoRays(lod), 0.4)
}

// gadfly is the drone, k its half length, about its own middle.
func (b *builder) gadfly(k float64) {
	b.mat = paint
	b.plan(-0.12*k, 0.14*k, 0.6, 0, 0, sym([2]float64{0.1 * k, k}, [2]float64{0.26 * k, 0.2 * k}, [2]float64{0.2 * k, -0.7 * k})...)
	b.both(func() {
		b.mat = paintDark
		b.plan(-0.03*k, 0.03*k, 0.96, 0.4*k, -0.2*k, [2]float64{0.2 * k, 0.3 * k}, [2]float64{0.95 * k, -0.35 * k}, [2]float64{0.95 * k, -0.62 * k}, [2]float64{0.18 * k, -0.4 * k})
	})
	b.mat = glow
	b.box(0, 0.02*k, 0.93*k, 0.12*k, 0.06*k, 0.1*k)
	b.box(0, 0.02*k, -0.72*k, 0.26*k, 0.12*k, 0.06*k)
}

// Gadfly is the drone in flight.
func Gadfly(lod int) *Model {
	b := newBuilder(lod, 0.02)
	b.maxLen = 0.24
	b.group = Body
	const y = 0.5
	b.at(0, y, 0, func() {
		b.gadfly(0.95)
		b.both(func() {
			b.mat = gunmetal // two small missiles and a torpedo between them
			b.ahead(0.52, -0.1, -0.24, func() {
				b.lathe(12, [2]float64{0, 0}, [2]float64{0.05, 0}, [2]float64{0.05, 0.4}, [2]float64{0, 0.52})
				b.muzzleAt(0, 0.54, 0)
			})
		})
		b.mat = dark
		b.ahead(0, -0.17, -0.42, func() {
			b.lathe(14, [2]float64{0, 0}, [2]float64{0.07, 0}, [2]float64{0.075, 0.6}, [2]float64{0.05, 0.72}, [2]float64{0, 0.74})
		})
		b.astern(0, 0.01, -0.62, func() { b.engine(0.12, 0.2, engineIon) })
		if b.some() {
			b.mat = paintDark
			b.slab(-0.02, 0.02, [2]float64{-0.3, 0.1}, [2]float64{-0.62, 0.1}, [2]float64{-0.72, 0.4}, [2]float64{-0.56, 0.4})
		}
	})
	return b.finish(aoRays(lod), 0.4)
}
