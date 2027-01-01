package lookgen

import "math"

// The inside of a Planet Engine's bell, in the unit frame: from the throat to the mouth, and how
// wide it is at each. The fire starts there (engineburn.go in the client).
const (
	BellFoot  = 0.66
	BellLip   = 2.12
	BellNeck  = 0.15
	BellMouth = 0.68
	BellCurve = 0.56 // 1: a cone
)

// BellRadius is how wide the bell is inside at height y.
func BellRadius(y float64) float64 {
	t := math.Min(math.Max((y-BellFoot)/(BellLip-BellFoot), 0), 1)
	return BellNeck + (BellMouth-BellNeck)*math.Pow(t, BellCurve)
}

var (
	nickel   = Mat{Col: [3]uint8{192, 190, 184}, Metal: 0.2, Rough: 0.42}
	tempered = Mat{Col: [3]uint8{146, 104, 74}, Metal: 0.45, Rough: 0.4} // steel that was hot once
	blued    = Mat{Col: [3]uint8{88, 98, 124}, Metal: 0.4, Rough: 0.4}
	scorched = Mat{Col: [3]uint8{74, 62, 54}, Metal: 0.2, Rough: 0.6}
	ceramic  = Mat{Col: [3]uint8{34, 32, 33}, Metal: 0, Rough: 0.9}
)

// PlanetEngine pushes a moon or an asteroid out of its orbit: a rocket engine as high as a tower that
// stands on its head, its bell to the sky. Four buttresses, anchored deep in the rock, carry the ring
// that takes the thrust; between them stand the pumps and the tanks.
func PlanetEngine(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.27
	b.wear = 0.013
	b.group = Body
	b.plinth(1.12)
	b.mat = armor
	b.at(0, 0.03, 0, func() {
		b.lathe(8, [2]float64{1.04, 0}, [2]float64{1.04, 0.05}, [2]float64{0.98, 0.1}, [2]float64{0.6, 0.1})
	})
	b.mat = dark
	b.at(0, 0.1, 0, func() {
		b.lathe(36, [2]float64{0.66, 0}, [2]float64{0.62, 0.1}, [2]float64{0.4, 0.13}, [2]float64{0, 0.13})
	})
	b.chamber()
	b.bell()
	b.thrustRing()
	b.with(rotY(45), func() {
		b.round(4, func(i int) { b.buttress(i) })
	})
	b.round(4, func(i int) {
		if i%2 == 0 {
			b.turbopump(i)
		} else {
			b.tankRow()
		}
		b.apron(i)
	})
	return b.unworn().finish(aoRays(lod), 0.5)
}

// torus is a pipe r thick laid in a ring of radius R at height y.
func (b *builder) torus(n, k int, R, y, r float64) {
	switch b.lod {
	case LOD1:
		k = max(5, k*2/3)
	case LOD2:
		k = 4
	}
	var prof [][2]float64
	for i := range k + 1 {
		s, c := math.Sincos(2 * math.Pi * (float64(i) + 0.5) / float64(k))
		prof = append(prof, [2]float64{R + r*s, y - r*c})
	}
	b.lathe(n, prof...)
}

// chamber is where it burns, under the bell: a thick bottle with its injector head at the bottom.
func (b *builder) chamber() {
	b.mat = gunmetal
	b.lathe(32, [2]float64{0.4, 0.2}, [2]float64{0.42, 0.28}, [2]float64{0.33, 0.31}, [2]float64{0.33, 0.46}, [2]float64{0.3, 0.54}, [2]float64{0.19, 0.645}, [2]float64{0.185, 0.68})
	if !b.some() {
		return
	}
	b.mat = dark
	b.ring(32, 0.33, 0.355, 0.035, 0.022)
	b.ring(32, 0.325, 0.43, 0.035, 0.022)
	b.mat = copper // what cools the throat comes in here
	b.torus(32, 10, 0.255, 0.665, 0.052)
	if !b.fine() {
		return
	}
	b.mat = steel
	b.round(16, func(int) { b.bolt(0.385, 0.285, 0, 0.014) })
	b.mat = copper
	b.round(12, func(int) { b.pipe(6, 0.011, V(0, 0.28, 0.37), V(0, 0.5, 0.355), V(0, 0.64, 0.28)) })
}

// bell is the nozzle, with two walls.
func (b *builder) bell() {
	const wall = 0.035
	n := 9
	if b.lod == LOD2 {
		n = 4
	}
	at := func(t, out float64) [2]float64 {
		y := BellFoot + (BellLip-BellFoot)*t
		return [2]float64{BellRadius(y) + out, y}
	}
	// Outside, in three pieces: what was close to the fire has changed its color.
	piece := func(m Mat, t0, t1 float64, k int, out float64) {
		b.mat = m
		var p [][2]float64
		for i := range k + 1 {
			p = append(p, at(t0+(t1-t0)*float64(i)/float64(k), out))
		}
		b.lathe(48, p...)
	}
	piece(tempered, 0, 0.22, max(2, n/3), wall)
	piece(blued, 0.22, 0.42, max(1, n/4), wall)
	piece(nickel, 0.42, 0.68, max(1, n/4), wall)
	piece(paint, 0.68, 0.86, max(1, n/5), wall)
	piece(nickel, 0.86, 1, 1, wall)
	// The lip, and down the inside: burnt at the top, lined with black brick below.
	b.mat = dark
	b.lathe(48, at(0.965, wall+0.002), [2]float64{BellMouth + 0.062, BellLip - 0.035}, [2]float64{BellMouth + 0.062, BellLip + 0.015}, [2]float64{BellMouth + 0.01, BellLip + 0.025}, [2]float64{BellMouth, BellLip})
	inside := func(m Mat, t0, t1 float64, k int) {
		b.mat = m
		var p [][2]float64
		for i := range k + 1 {
			p = append(p, at(t0+(t1-t0)*float64(i)/float64(k), 0))
		}
		b.lathe(48, p...)
	}
	inside(scorched, 1, 0.55, max(2, n/2))
	inside(ceramic, 0.55, 0, max(3, n/2))
	b.mat = black
	b.at(0, BellFoot, 0, func() { b.lathe(24, [2]float64{BellNeck, 0.004}, [2]float64{0, 0.004}) })
	if !b.some() {
		return
	}
	// Its stiffening hoops, and the pipes in which the fuel cools it on its way down.
	b.mat = dark
	for i, t := range []float64{0.28, 0.42, 0.55, 0.68, 0.86} {
		p := at(t, wall-0.004)
		b.ring(48, p[0], p[1]-0.014, 0.028, 0.02+0.002*float64(i))
	}
	b.mat = copper
	b.torus(48, 10, BellMouth+0.042, BellLip-0.1, 0.044)
	line := func(r float64, k int) {
		var p []vec3
		for i := range k + 1 {
			q := at(0.93-0.9*float64(i)/float64(k), wall+r*0.9)
			p = append(p, V(0, q[1], q[0]))
		}
		for i := 1; i < len(p); i++ {
			b.rod(5, r, p[i-1], p[i])
		}
	}
	if b.fine() {
		b.mat = steel
		b.round(32, func(i int) {
			if i%4 != 0 {
				line(0.009, 5)
			}
		})
		b.mat = copper
		b.round(8, func(int) { line(0.022, 6) })
		b.mat = black // the bricks' seams
		for _, t := range []float64{0.12, 0.26, 0.4, 0.55, 0.7, 0.85} {
			p := at(t, -0.004)
			b.sharp(func() {
				b.lathe(48, [2]float64{p[0] + 0.006, p[1] + 0.006}, [2]float64{p[0], p[1]}, [2]float64{p[0], p[1] - 0.006})
			})
		}
		b.round(24, func(i int) { // and the lip's clamps, striped
			b.mat = hazard
			if i%2 == 1 {
				b.mat = black
			}
			b.box(0, BellLip-0.01, BellMouth+0.064, 0.1, 0.034, 0.02)
		})
	} else {
		b.mat = copper
		b.sharp(func() { b.round(8, func(int) { line(0.02, 3) }) })
		b.mat = hazard
		b.ring(48, BellMouth+0.062, BellLip-0.027, 0.034, 0.008)
	}
}

// thrustRing holds the bell and takes what it pushes: a heavy ring, its armor in the army's color.
func (b *builder) thrustRing() {
	b.mat = gunmetal
	b.lathe(40, [2]float64{0.56, 1.06}, [2]float64{0.74, 1.06}, [2]float64{0.78, 1.1}, [2]float64{0.78, 1.26}, [2]float64{0.74, 1.3}, [2]float64{0.58, 1.3}, [2]float64{0.55, 1.26}, [2]float64{0.55, 1.1}, [2]float64{0.56, 1.06})
	b.round(4, func(i int) { // over the pumps and the tanks
		b.mat = paint
		for _, a := range []float64{-20, 0, 20} {
			b.with(rotY(a), func() {
				b.at(0, 1.18, 0.785, func() {
					b.ahead(0, 0, 0, func() { b.small(func() { b.taper(0, 0.02, 0, 0.255, 0.05, 0.2, 0.9, 0.82, 0) }) })
					if b.some() && a == 0 {
						b.at(0, 0, 0.046, func() { b.seam(0.13, 0.026, glow) })
					}
					if a != 0 {
						b.hazards(0, -0.068, 0.04, 0.2, 0.026, 0.008, 7)
					}
				})
			})
		}
	})
	if !b.some() {
		return
	}
	b.mat = dark // what it holds the bell with: two rams each, which aim it
	b.round(8, func(i int) {
		b.with(rotY(22.5), func() {
			b.small(func() { b.box(0, 1.315, 0.66, 0.1, 0.05, 0.1) })
			b.ram(0.02, V(0, 1.33, 0.67), V(0, 1.7, BellRadius(1.7)+0.05))
			b.small(func() { b.box(0, 1.7, BellRadius(1.7)+0.05, 0.07, 0.05, 0.05) })
			b.ram(0.02, V(0, 1.06, 0.62), V(0, 0.84, BellRadius(0.84)+0.05))
		})
	})
	b.rail(0.055, func() (out []vec3) {
		for i := range 21 {
			s, c := math.Sincos(float64(i) * math.Pi / 10)
			out = append(out, V(0.735*s, 1.3, 0.735*c))
		}
		return out
	}()...)
}

// buttress is one of the four, standing out at +Z.
func (b *builder) buttress(i int) {
	b.mat = dark // its foot, in the rock
	b.slab(-0.19, 0.19, [2]float64{0.6, 0.06}, [2]float64{1.08, -0.1}, [2]float64{1.1, 0.06}, [2]float64{1.06, 0.2}, [2]float64{0.92, 0.27}, [2]float64{0.6, 0.27})
	b.mat = paint
	b.slab(-0.12, 0.12, [2]float64{0.66, 0.2}, [2]float64{1.03, 0.2}, [2]float64{0.95, 0.72}, [2]float64{0.84, 1.06}, [2]float64{0.66, 1.06})
	b.mat = armor // its head, around the ring
	b.slab(-0.15, 0.15, [2]float64{0.62, 1.0}, [2]float64{0.87, 1.0}, [2]float64{0.93, 1.07}, [2]float64{0.9, 1.34}, [2]float64{0.82, 1.42}, [2]float64{0.66, 1.38})
	b.mat = paintDark // a horn above it
	b.slab(-0.07, 0.07, [2]float64{0.74, 1.36}, [2]float64{0.89, 1.32}, [2]float64{0.93, 1.66}, [2]float64{0.88, 1.74}, [2]float64{0.84, 1.66})
	if !b.some() {
		b.mat = glow
		b.with(move(V(0, 0.66, 0.965)).mul(rotX(-9)), func() { b.box(0, 0, 0, 0.05, 0.42, 0.03) })
		b.mat = glowRed
		b.box(0, 1.74, 0.88, 0.05, 0.04, 0.05)
		return
	}
	// The outside: a shield with a strip of light, hazard stripes under it.
	b.with(move(V(0, 0.48, 0.992)).mul(rotX(-8.7)), func() {
		b.mat = armor
		b.plate(0.17, 0.46, 0.03)
		b.at(0, 0.05, 0.031, func() { b.seam(0.032, 0.26, glow) })
		b.hazards(0, -0.16, 0.031, 0.13, 0.05, 0.008, 5)
	})
	b.with(move(V(0, 0.9, 0.9)).mul(rotX(-17.9)), func() {
		b.mat = paintDark
		b.plate(0.17, 0.24, 0.026)
		b.at(0, 0, 0.027, func() { b.ports(3, 0.04, 0.022, 0.018) })
	})
	b.with(move(V(0, 1.2, 0.917)).mul(rotX(-6.3)), func() {
		b.mat = paint
		b.plate(0.24, 0.2, 0.024)
		b.hazards(0, -0.062, 0.025, 0.19, 0.028, 0.008, 7)
	})
	b.both(func() {
		// Its sides: ribs, a brace down to the foot, pipes along it.
		b.side(0.12, 0.62, 0.84, func() {
			b.mat = paintDark
			b.plate(0.2, 0.62, 0.016)
			b.at(0, 0.18, 0.017, func() { b.ports(3, 0.04, 0.022, 0.016) })
			b.louvreUp(0, -0.1, 0.017, 0.13, 0.2)
		})
		b.mat = gunmetal
		b.rod(10, 0.03, V(0.17, 0.24, 0.98), V(0.135, 1.03, 0.83))
		b.mat = steel
		b.small(func() { b.box(0.165, 0.25, 0.98, 0.07, 0.07, 0.1) })
		b.mat = dark // the piles that go down into the rock
		b.at(0.14, 0.13, 1.0, func() {
			b.with(rotX(14), func() {
				b.disc(12, 0.038, 0.11)
				b.mat = steel
				b.at(0, 0.11, 0, func() { b.disc(8, 0.022, 0.03) })
			})
		})
	})
	b.hazards(0, 0.235, 1.03, 0.3, 0.008, 0.05, 8)
	b.mat = glowRed // the beacon on its horn
	b.at(0, 1.755, 0.882, func() { b.ball(10, 0.022) })
	// Struts to the next one: the cross that keeps the four from leaning.
	b.mat = armor
	next := func(x, y, z float64) vec3 { return rotY(90).at(V(x, y, z)) }
	b.rod(8, 0.022, V(0.12, 0.34, 0.84), next(-0.14, 1.04, 0.76))
	b.rod(8, 0.022, next(-0.12, 0.34, 0.84), V(0.14, 1.04, 0.76))
	if b.fine() {
		b.mat = copper
		b.both(func() {
			b.pipe(8, 0.013, V(0.08, 0.27, 0.66), V(0.08, 0.5, 0.645), V(0.08, 0.95, 0.645), V(0.08, 1.04, 0.66))
		})
		b.ladder(0, 1.44, 1.64, 0.94, 0.05)
		b.lamp(0.11, 1.4, 0.87, 0.016, glowWarm)
		b.lamp(-0.11, 1.4, 0.87, 0.016, glowWarm)
	}
}

// louvreUp is a grille w by h facing +Z.
func (b *builder) louvreUp(x, y, z, w, h float64) {
	b.ahead(x, y, z-0.006, func() { b.louvre(0, 0, 0, w, h) })
}

// turbopump is one of the two that force the fuel into the chamber, at +Z: a great snail with its
// turbine on one side, and pipes as thick as a tank.
func (b *builder) turbopump(i int) {
	b.mat = armor
	b.small(func() { b.box(0, 0.18, 0.72, 0.56, 0.12, 0.3) })
	b.mat = gunmetal
	b.with(move(V(-0.06, 0.4, 0.72)).mul(rotZ(-90)), func() { // the snail
		b.lathe(24, [2]float64{0.1, -0.02}, [2]float64{0.17, 0.0}, [2]float64{0.19, 0.06}, [2]float64{0.17, 0.12}, [2]float64{0.1, 0.14}, [2]float64{0, 0.14})
		b.mat = paint
		b.at(0, -0.15, 0, func() {
			b.lathe(20, [2]float64{0, 0}, [2]float64{0.1, 0}, [2]float64{0.13, 0.03}, [2]float64{0.13, 0.14})
		})
		b.mat = dark
		b.at(0, 0.14, 0, func() {
			b.lathe(18, [2]float64{0.085, 0}, [2]float64{0.085, 0.08}, [2]float64{0.06, 0.11}, [2]float64{0, 0.11})
		})
	})
	b.mat = copper
	b.pipe(12, 0.055, V(0, 0.56, 0.72), V(0, 0.68, 0.64), V(0, 0.68, 0.3))
	b.pipe(12, 0.05, V(0.2, 0.4, 0.72), V(0.3, 0.4, 0.66), V(0.27, 0.26, 0.44), V(0.2, 0.27, 0.36))
	if !b.some() {
		return
	}
	b.mat = steel
	for _, z := range []float64{0.36, 0.46, 0.56} { // its flanges
		b.small(func() { b.ahead(0, 0.68, z, func() { b.disc(14, 0.07, 0.018) }) })
	}
	b.mat = glow // what turns behind a window
	b.cylX(18, -0.1, 0.4, 0.72, 0.134, 0.02)
	b.at(-0.06, 0.18, 0.872, func() { b.ports(6, 0.045, 0.024, 0.018) })
	b.hazards(0, 0.242, 0.85, 0.5, 0.008, 0.03, 14)
	b.both(func() {
		b.mat = dark
		b.small(func() { b.box(0.12, 0.29, 0.72, 0.05, 0.14, 0.2) })
	})
	if b.fine() {
		b.mat = steel
		b.round(1, func(int) {
			for k := range 10 {
				s, c := math.Sincos(float64(k) * math.Pi / 5)
				b.with(move(V(0.072, 0.4+0.135*s, 0.72+0.135*c)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.011) })
			}
		})
		b.mat = black
		b.pipe(6, 0.009, V(-0.2, 0.24, 0.84), V(-0.24, 0.3, 0.82), V(-0.24, 0.42, 0.78), V(-0.2, 0.46, 0.74))
		b.whip(0.24, 0.24, 0.8, 0.26)
	}
}

// tankRow is one of the two rows of tanks, at +Z.
func (b *builder) tankRow() {
	b.mat = armor
	b.small(func() { b.box(0, 0.16, 0.74, 0.66, 0.08, 0.26) })
	tank := func(x, z, r, h float64, m Mat) {
		b.at(x, 0.2, z, func() {
			b.mat = m
			b.lathe(22, [2]float64{0, 0}, [2]float64{r * 0.86, 0}, [2]float64{r, r * 0.25}, [2]float64{r, h - r*0.6}, [2]float64{r * 0.84, h - r*0.24}, [2]float64{r * 0.45, h}, [2]float64{0, h})
			if b.some() {
				b.mat = dark
				b.ring(22, r, h*0.24, 0.022, 0.01)
				b.ring(22, r, h*0.62, 0.022, 0.01)
				b.mat = gunmetal
				b.small(func() { b.at(0, h-0.01, 0, func() { b.disc(10, r*0.3, 0.05) }) })
			}
		})
	}
	tank(0, 0.76, 0.125, 0.62, paint)
	b.both(func() { tank(0.235, 0.74, 0.1, 0.5, hullGrey) })
	b.mat = copper
	b.pipe(10, 0.03, V(0, 0.86, 0.76), V(0, 0.92, 0.7), V(0, 0.84, 0.5), V(0, 0.68, 0.32))
	if !b.some() {
		return
	}
	b.both(func() {
		b.pipe(8, 0.02, V(0.235, 0.73, 0.74), V(0.235, 0.78, 0.7), V(0.1, 0.8, 0.6), V(0.02, 0.84, 0.5))
	})
	b.at(0, 0.5, 0.885, func() { b.seam(0.03, 0.2, glow) })
	b.hazards(0, 0.204, 0.855, 0.62, 0.008, 0.03, 16)
	if b.fine() {
		b.both(func() {
			b.at(0.235, 0.46, 0.842, func() {
				b.mat = black
				b.box(0, 0, 0, 0.05, 0.1, 0.008)
				b.mat = glowBuild
				b.box(0, -0.02, 0.003, 0.026, 0.05, 0.008)
			})
		})
		b.ladder(0.125, 0.2, 0.74, 0.85, 0.05)
	}
}

// apron is the edge of the deck in front of a side.
func (b *builder) apron(i int) {
	if !b.some() {
		return
	}
	b.at(0, 0.06, 0.965, func() {
		b.mat = paintDark
		b.plate(0.62, 0.07, 0.02)
		b.at(0, 0, 0.021, func() { b.ports(11, 0.045, 0.022, 0.016) })
	})
	b.rail(0.06, V(-0.4, 0.13, 0.93), V(-0.14, 0.13, 0.95), V(0.14, 0.13, 0.95), V(0.4, 0.13, 0.93))
	b.lamp(-0.36, 0.19, 0.9, 0.017, glowWarm)
	b.lamp(0.36, 0.19, 0.9, 0.017, glowWarm)
}
