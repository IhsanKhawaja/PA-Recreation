package lookgen

// Corona is the orbital titan: a great ring of eight armored blocks around a
// drum, solar petals between them, and a gate of light in its belly.
func Corona(lod int) *Model {
	b := newBuilder(lod, 0.0065)
	b.maxLen = 0.12
	b.group = Body
	const y = satY
	b.drum(0.32, y-0.12, y+0.26, 8)
	b.mat = gunmetal
	b.at(0, y+0.25, 0, func() {
		b.lathe(28, [2]float64{0.24, 0}, [2]float64{0.18, 0.08}, [2]float64{0.18, 0.14}, [2]float64{0.1, 0.18}, [2]float64{0, 0.18})
	})
	if b.some() {
		b.with(move(V(0, y+0.42, -0.02)).mul(rotX(-30)), func() { b.dish(0.16) })
		b.whip(0.12, y+0.36, -0.1, 0.4)
	}
	b.with(move(V(0, y-0.11, 0)).mul(rotX(180)), func() { // the gate in the belly
		b.mat = gunmetal
		b.lathe(36, [2]float64{0.3, 0}, [2]float64{0.32, 0.08}, [2]float64{0.27, 0.2}, [2]float64{0.22, 0.2}, [2]float64{0.19, 0.08}, [2]float64{0, 0.08})
		b.mat = glow
		b.at(0, 0.08, 0, func() { b.lathe(28, [2]float64{0.17, 0}, [2]float64{0.1, 0.05}, [2]float64{0, 0.07}) })
		if b.some() {
			b.mat = hazard
			b.band(36, 0.318, 0.06, 0.03, 0.008)
		}
	})
	b.round(8, func(i int) {
		b.at(0, 0, 0.72, func() { // a block of the ring
			b.mat = armor
			b.taper(0, y, 0, 0.585, 0.15, 0.2, 0.98, 0.9, 0)
			b.mat = paint
			b.taper(0, y+0.1, 0, 0.5, 0.09, 0.22, 0.86, 0.74, 0)
			b.taper(0, y, 0.09, 0.46, 0.15, 0.1, 0.92, 0.8, 0)
			if !b.some() {
				return
			}
			b.mat = glow
			b.box(0, y, 0.142, 0.3, 0.024, 0.012)
			b.mat = dark
			b.box(0, y-0.085, 0, 0.36, 0.04, 0.13)
			if i%2 == 0 {
				b.mat = hazard
				b.box(0.17, y+0.146, 0, 0.05, 0.01, 0.13)
			}
		})
		if i%2 == 0 { // a spoke, and an engine outside it
			b.mat = dark
			b.box(0, y+0.02, 0.46, 0.1, 0.1, 0.36)
			b.mat = gunmetal
			b.both(func() { b.rod(8, 0.018, V(0.07, y+0.05, 0.28), V(0.09, y+0.05, 0.64)) })
			return
		}
		b.with(move(V(0, y+0.02, 0.86)).mul(rotX(-6)), func() { // a petal
			b.mat = gunmetal
			b.rod(8, 0.02, V(0, 0, 0), V(0, 0, 0.14))
			b.mat = armor
			b.plan(-0.014, 0.01, 0.97, 0, 0.4, sym([2]float64{0.12, 0.1}, [2]float64{0.22, 0.26}, [2]float64{0.16, 0.66}, [2]float64{0.05, 0.74})...)
			b.mat = glass
			for k := range 4 {
				if !b.some() && k > 0 {
					break
				}
				w := 0.36 - 0.04*float64(k)
				z, l := 0.24+0.12*float64(k), 0.1
				if !b.some() {
					z, l, w = 0.42, 0.44, 0.26
				}
				b.box(0, 0.014, z, w, 0.01, l)
			}
		})
	})
	b.group = Turret // the two beams, on a ring under the drum
	b.mat = dark
	b.at(0, y-0.18, 0, func() {
		b.lathe(30, [2]float64{0.33, 0}, [2]float64{0.37, 0.02}, [2]float64{0.37, 0.07}, [2]float64{0.33, 0.09}, [2]float64{0.33, 0})
	})
	b.group = Barrel // they tilt as a whole
	b.both(func() {
		b.mat = paintDark
		b.taper(0.24, y-0.15, 0.3, 0.12, 0.12, 0.18, 0.86, 0.9, 0)
	})
	b.both(func() { b.ahead(0.24, y-0.15, 0.36, func() { b.gun(0.03, 0.26, true) }) })
	return b.finish(aoRays(lod), 0.5)
}
