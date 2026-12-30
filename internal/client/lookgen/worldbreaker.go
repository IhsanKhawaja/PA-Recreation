package lookgen

import "math"

// BombDrop is how far the Worldbreaker's bomb (group Arm) falls to be out of
// sight in the shaft, in the unit frame.
const BombDrop = 1.7

var magma = Mat{Col: [3]uint8{255, 96, 30}, Rough: 0.6, Emit: 5}

// Worldbreaker is the last titan: a drill tower over a shaft that goes down to
// the core. Six pylons lean in to a crown, from which hangs the bomb, and three
// rings turn around it, faster and faster until it falls.
func Worldbreaker(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.27
	b.wear = 0.013
	b.group = Body
	hex := func(r float64) [][2]float64 {
		var out [][2]float64
		for i := range 6 {
			s, c := math.Sincos((float64(i)*60 + 30) * math.Pi / 180)
			out = append(out, [2]float64{r * s, r * c})
		}
		return out
	}
	b.plinth(1.09)
	b.mat = armor
	b.plan(0.03, 0.15, 0.95, 0, 0, hex(1.03)...)
	b.mat = paintDark
	b.plan(0.15, 0.27, 0.9, 0, 0, hex(0.93)...)
	b.shaft()
	b.round(6, func(i int) {
		b.with(rotY(30), func() { b.pylon(i) })
		b.deckSide(i)
	})
	b.crown()
	b.in(Arm, b.coreBomb)
	b.breakerRings()
	return b.unworn().finish(aoRays(lod), 0.5)
}

// shaft is the hole in the middle of a Worldbreaker, with fire at its bottom.
func (b *builder) shaft() {
	b.mat = gunmetal
	b.lathe(40, [2]float64{0.52, 0.26}, [2]float64{0.52, 0.32}, [2]float64{0.43, 0.42}, [2]float64{0.35, 0.42}, [2]float64{0.33, 0.4})
	b.mat = black
	b.lathe(40, [2]float64{0.33, 0.4}, [2]float64{0.3, 0.1})
	b.mat = magma
	b.at(0, 0.09, 0, func() { b.disc(24, 0.31, 0.02) })
	if !b.some() {
		return
	}
	b.mat = magma
	for i := range 2 {
		y := 0.17 + 0.09*float64(i)
		b.lathe(32, [2]float64{0.305 + 0.01*float64(i), y + 0.014}, [2]float64{0.295 + 0.01*float64(i), y})
	}
	if b.fine() {
		b.sharp(func() {
			for i := range 36 { // the mouth, striped
				b.mat = hazard
				if i%2 == 1 {
					b.mat = black
				}
				b.with(rotY(float64(i)*10), func() { b.box(0, 0.422, 0.39, 0.066, 0.008, 0.06) })
			}
		})
	}
}

// pylon is one of the six, standing on the hexagon's corner at +Z.
func (b *builder) pylon(i int) {
	b.mat = dark
	b.slab(-0.13, 0.13, [2]float64{0.68, 0.14}, [2]float64{1.04, 0.1}, [2]float64{1.04, 0.24}, [2]float64{0.94, 0.42}, [2]float64{0.7, 0.42})
	b.mat = paint
	b.slab(-0.095, 0.095, [2]float64{0.72, 0.38}, [2]float64{0.95, 0.38}, [2]float64{0.86, 1.08}, [2]float64{0.7, 1.08})
	b.mat = armor
	b.slab(-0.115, 0.115, [2]float64{0.665, 1.02}, [2]float64{0.9, 1.02}, [2]float64{0.83, 1.24}, [2]float64{0.64, 1.2})
	b.mat = paint
	b.slab(-0.08, 0.08, [2]float64{0.645, 1.17}, [2]float64{0.825, 1.2}, [2]float64{0.5, 1.8}, [2]float64{0.37, 1.73})
	if !b.some() {
		b.mat = glow
		b.box(0, 0.74, 0.92, 0.05, 0.5, 0.03)
		return
	}
	// Outside: a strip of light, cabins with lit windows, and a plate.
	b.with(move(V(0, 0.74, 0.905)).mul(rotX(-7.3)), func() {
		b.mat = armor
		b.plate(0.12, 0.6, 0.024)
		b.at(0, 0, 0.025, func() { b.seam(0.03, 0.46, glow) })
	})
	b.at(0, 0.21, 1.04, func() { b.ports(5, 0.038, 0.02, 0.016) })
	b.with(move(V(0, 1.5, 0.668)).mul(rotX(-28.4)), func() {
		b.mat = paintDark
		b.plate(0.1, 0.42, 0.02)
		b.at(0, 0.1, 0.021, func() { b.seam(0.022, 0.14, glow) })
		b.hazards(0, -0.12, 0.021, 0.08, 0.05, 0.008, 5)
	})
	b.both(func() {
		b.side(0.094, 0.72, 0.82, func() {
			b.mat = paintDark
			b.plate(0.12, 0.5, 0.016)
			for k := range 3 {
				b.at(0, 0.15-0.15*float64(k), 0.017, func() { b.ports(2, 0.036, 0.02, 0.016) })
			}
		})
		b.mat = steel // the joint
		b.cylX(14, 0.115, 1.115, 0.77, 0.06, 0.03)
		b.ram(0.022, V(0.06, 0.62, 0.71), V(0.06, 1.1, 0.67))
	})
	b.mat = dark // the arms that hold the rings
	for k, y := range []float64{0.66, 0.94, 1.22} {
		b.small(func() { b.box(0, y, 0.655-0.02*float64(k), 0.06, 0.05, 0.1) })
		b.mat = glow
		b.small(func() { b.box(0, y, 0.6-0.02*float64(k), 0.04, 0.022, 0.02) })
		b.mat = dark
	}
	b.mat = copper
	b.pipe(8, 0.016, V(0.05, 0.4, 0.69), V(0.05, 0.5, 0.64), V(0.05, 0.9, 0.64), V(0.05, 1.02, 0.67))
	b.pipe(8, 0.016, V(-0.05, 0.4, 0.69), V(-0.05, 0.5, 0.64), V(-0.05, 0.9, 0.64), V(-0.05, 1.02, 0.67))
	if i%2 == 0 {
		b.ladder(0.075, 0.42, 1.02, 0.95, 0.05)
		b.whip(0.06, 1.24, 0.78, 0.3)
	}
}

// deckSide is one side of the hexagon: energy cells, vents and a rail.
func (b *builder) deckSide(i int) {
	if i%2 == 0 { // three great cells feed the rings
		b.mat = armor
		b.box(0, 0.29, 0.68, 0.36, 0.06, 0.2)
		b.both(func() { b.at(0.085, 0.31, 0.68, func() { b.cell(0.07, 0.36, 4) }) })
		if b.some() {
			b.mat = copper
			b.pipe(8, 0.02, V(0, 0.34, 0.62), V(0, 0.4, 0.55), V(0, 0.36, 0.48))
		}
	} else {
		b.mat = paint
		b.taper(0, 0.33, 0.68, 0.34, 0.14, 0.2, 0.86, 0.7, 0)
		if b.some() {
			b.louvre(0, 0.402, 0.68, 0.24, 0.11)
			b.with(move(V(0, 0.335, 0.768)).mul(rotX(-12)), func() { b.ports(6, 0.04, 0.02, 0.016) })
		}
	}
	if !b.some() {
		return
	}
	b.at(0, 0.09, 0.868, func() {
		b.mat = paint
		b.plate(0.56, 0.08, 0.02)
		b.at(0, 0, 0.021, func() { b.ports(11, 0.042, 0.02, 0.016) })
	})
	b.hazards(0, 0.152, 0.825, 0.62, 0.008, 0.04, 18)
	b.rail(0.06, V(-0.42, 0.15, 0.845), V(-0.14, 0.15, 0.845), V(0.14, 0.15, 0.845), V(0.42, 0.15, 0.845))
	b.lamp(-0.36, 0.22, 0.78, 0.018, glowWarm)
	b.lamp(0.36, 0.22, 0.78, 0.018, glowWarm)
}

// crown is what holds the bomb: a heavy ring where the pylons meet, with a mast.
func (b *builder) crown() {
	b.mat = paintDark
	b.lathe(36, [2]float64{0.3, 1.66}, [2]float64{0.47, 1.68}, [2]float64{0.53, 1.76}, [2]float64{0.5, 1.88}, [2]float64{0.36, 1.94}, [2]float64{0.24, 1.94}, [2]float64{0.22, 1.7}, [2]float64{0.3, 1.66})
	b.mat = armor
	b.lathe(28, [2]float64{0.245, 1.9}, [2]float64{0.245, 1.99}, [2]float64{0.17, 2.05}, [2]float64{0, 2.05})
	if !b.some() {
		b.mat = glowRed
		b.ring(24, 0.5, 1.8, 0.04, 0.02)
		return
	}
	b.mat = glowRed // the warning everybody sees
	b.ring(36, 0.505, 1.8, 0.028, 0.014)
	b.mat = gunmetal
	b.at(0, 2.05, 0, func() {
		b.lathe(12, [2]float64{0.05, 0}, [2]float64{0.05, 0.06}, [2]float64{0.022, 0.1}, [2]float64{0.016, 0.4}, [2]float64{0, 0.4})
	})
	b.mat = glowRed
	b.at(0, 2.47, 0, func() { b.ball(10, 0.026) })
	b.round(6, func(i int) {
		b.with(move(V(0, 1.915, 0.43)).mul(rotX(23)), func() {
			b.mat = paint
			b.small(func() { b.box(0, 0.006, 0, 0.26, 0.03, 0.11) })
			if i%2 == 0 {
				b.hazards(0, 0.024, 0.02, 0.2, 0.008, 0.03, 8)
			}
		})
		b.at(0, 1.99, 0.17, func() { b.whip(0, 0, 0, 0.16+0.05*float64(i%3)) })
	})
}

// coreBomb hangs over the shaft, point down. It is a group of its own, since it falls.
func (b *builder) coreBomb() {
	b.pivot[Arm] = V(0, 1.2, 0)
	b.mat = gunmetal
	b.lathe(28, [2]float64{0, 0.5}, [2]float64{0.03, 0.54}, [2]float64{0.13, 0.76}, [2]float64{0.175, 0.92})
	b.mat = paint
	b.lathe(28, [2]float64{0.175, 0.92}, [2]float64{0.195, 1.02}, [2]float64{0.195, 1.36})
	b.mat = armor
	b.lathe(28, [2]float64{0.195, 1.36}, [2]float64{0.17, 1.48}, [2]float64{0.1, 1.56}, [2]float64{0.1, 1.72}, [2]float64{0, 1.72})
	b.mat = magma
	b.ring(28, 0.176, 0.915, 0.03, 0.014)
	if b.some() {
		b.mat = black
		b.ring(28, 0.195, 1.07, 0.05, 0.006)
		b.mat = magma
		b.ring(28, 0.192, 1.31, 0.018, 0.012)
	}
	b.round(4, func(int) {
		b.mat = armor
		b.slab(-0.012, 0.012, [2]float64{0.16, 1.24}, [2]float64{0.26, 1.42}, [2]float64{0.26, 1.58}, [2]float64{0.14, 1.52})
		if b.some() { // the flutes of its point
			b.mat = steel
			b.with(move(V(0, 0.73, 0.13)).mul(rotX(22)), func() { b.small(func() { b.box(0, 0, 0, 0.03, 0.3, 0.03) }) })
		}
	})
}

// breakerRings are the three rings around the bomb, each with its magnets.
func (b *builder) breakerRings() {
	for i, y := range []float64{0.94, 0.66, 1.22} {
		g := Rotor + Group(i)
		b.pivot[g] = V(0, y, 0)
		r := []float64{0.5, 0.52, 0.44}[i]
		n := []int{6, 9, 6}[i]
		if !b.some() && i > 0 {
			continue
		}
		b.in(g, func() {
			b.at(0, y, 0, func() {
				b.mat = gunmetal
				b.lathe(40, [2]float64{r - 0.07, -0.03}, [2]float64{r, -0.03}, [2]float64{r, 0.03}, [2]float64{r - 0.07, 0.03}, [2]float64{r - 0.07, -0.03})
				b.mat = glow
				b.lathe(40, [2]float64{r - 0.072, 0.014}, [2]float64{r - 0.072, -0.014})
				b.round(n, func(k int) {
					b.mat = armor
					if k%3 == 0 {
						b.mat = paint
					}
					b.small(func() { b.taper(0, 0, r-0.03, 0.15, 0.1, 0.11, 0.86, 0.86, 0) })
					b.mat = glow
					b.small(func() { b.box(0, 0, r-0.09, 0.07, 0.03, 0.02) })
				})
			})
		})
	}
}
