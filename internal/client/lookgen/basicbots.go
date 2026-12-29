package lookgen

// The rest of the basic bots: one that throws lightning, one that shoots at
// aircraft, and one that is a bomb.

// insulator is a stack of n discs along +Y around a core, l long.
func (b *builder) insulator(r, l float64, n int) {
	old := b.mat
	b.mat = dark
	b.disc(12, r*0.55, l)
	if b.some() {
		b.mat = armor
		for i := range n {
			y, h := l*(float64(i)+0.25)/float64(n), l*0.5/float64(n)
			b.at(0, y, 0, func() {
				b.lathe(14, [2]float64{r * 0.5, 0}, [2]float64{r, h * 0.35}, [2]float64{r, h * 0.7}, [2]float64{r * 0.5, h})
			})
		}
	}
	b.mat = old
}

// Arclight throws lightning: a coil lies across its shoulders, and two
// conductors run forward from the coil's ends, like a horseshoe, to the ball
// where the arc starts.
func Arclight(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.18
	b.group = Body
	b.botLegs(legSpec{x: 0.3, hip: 0.68, knee: 0.4, kneeZ: 0.1, w: 0.25, plate: paint})
	b.mat = dark
	b.taper(0, 0.72, 0, 0.4, 0.22, 0.38, 1.25, 1.15, 0)
	// Torso: a short wedge leaning into the arc.
	b.slab(-0.31, 0.31, [2]float64{-0.26, 0.82}, [2]float64{0.22, 0.8}, [2]float64{0.33, 0.96}, [2]float64{0.3, 1.14}, [2]float64{-0.3, 1.14})
	b.mat = paint
	b.slab(-0.37, 0.37, [2]float64{-0.32, 1.04}, [2]float64{0.3, 1.0}, [2]float64{0.44, 1.12}, [2]float64{0.3, 1.32}, [2]float64{-0.1, 1.44}, [2]float64{-0.32, 1.4})
	if b.some() {
		b.both(func() {
			b.mat = armor // ribs
			for i := range 2 {
				b.box(0.15, 0.86+float64(i)*0.065, 0.27+float64(i)*0.045, 0.24, 0.04, 0.05)
			}
			b.with(move(V(0.23, 1.22, 0.385)).mul(rotX(-35)), func() {
				b.mat = paint
				b.taper(0, 0, 0, 0.24, 0.19, 0.04, 0.94, 0.8, 0)
			})
			b.lamp(0.27, 1.06, 0.36, 0.028, glowWarm)
		})
	}
	// Head: a low visor between the conductors.
	b.mat = paintDark
	b.plan(1.36, 1.55, 0.72, 0, 0.06, sym([2]float64{0.07, 0.27}, [2]float64{0.15, 0.17}, [2]float64{0.15, -0.06}, [2]float64{0.09, -0.13})...)
	b.mat = glow
	b.plan(1.425, 1.46, 0.98, 0, 0.06, sym([2]float64{0.07, 0.263}, [2]float64{0.147, 0.16}, [2]float64{0.142, 0.07})...)

	// The coil: copper windings between end plates.
	const cy, cz = 1.27, -0.36
	b.with(move(V(-0.5, cy, cz)).mul(rotZ(-90)), func() {
		b.mat = dark
		b.disc(18, 0.18, 1.0)
		b.mat = copper
		if !b.some() {
			b.at(0, 0.08, 0, func() { b.disc(24, 0.245, 0.84) })
			return
		}
		n := 7
		if !b.fine() {
			n = 5
		}
		for i := range n {
			if i == n/2 {
				continue // the saddle covers it
			}
			b.at(0, 0.06+0.88*(float64(i)+0.08)/float64(n), 0, func() {
				h := 0.88 * 0.76 / float64(n)
				b.lathe(22, [2]float64{0.18, 0}, [2]float64{0.245, h * 0.2}, [2]float64{0.255, h * 0.5}, [2]float64{0.245, h * 0.8}, [2]float64{0.18, h})
			})
		}
		b.mat = glow
		b.band(22, 0.19, 0.055, 0.02, 0.03)
		b.band(22, 0.19, 0.925, 0.02, 0.03)
	})
	b.mat = paint // a saddle holds it to the back
	b.slab(-0.11, 0.11, [2]float64{cz - 0.27, 1.04}, [2]float64{cz + 0.1, 0.96}, [2]float64{cz + 0.3, 1.45}, [2]float64{cz - 0.08, 1.56}, [2]float64{cz - 0.27, 1.42})
	if b.some() {
		b.mat = glow
		b.with(move(V(0, 1.2, cz-0.272)), func() { b.box(0, 0, 0, 0.1, 0.18, 0.014) })
	}
	b.both(func() {
		b.mat = gunmetal
		b.with(move(V(0.47, cy, cz)).mul(rotZ(-90)), func() {
			b.lathe(24, [2]float64{0, 0}, [2]float64{0.27, 0}, [2]float64{0.29, 0.03}, [2]float64{0.29, 0.1}, [2]float64{0.24, 0.15}, [2]float64{0, 0.15})
			if b.some() {
				b.mat = glow
				b.at(0, 0.145, 0, func() { b.disc(16, 0.1, 0.012) })
			}
		})
		// The conductor: straight along its side, then in toward the ball.
		b.mat = paint
		b.slab(0.53, 0.68, [2]float64{cz + 0.02, 1.13}, [2]float64{0.4, 1.02}, [2]float64{0.4, 1.19}, [2]float64{cz + 0.06, 1.38})
		b.plan(1.03, 1.18, 0.9, 0.42, 0.62, [2]float64{0.54, 0.38}, [2]float64{0.67, 0.38}, [2]float64{0.3, 0.98}, [2]float64{0.23, 0.92})
		if b.some() {
			b.mat = black
			b.box(0.605, 1.17, 0.12, 0.17, 0.21, 0.25)
			b.mat = copper
			for i := range 3 {
				b.box(0.605, 1.17, 0.04+float64(i)*0.08, 0.19, 0.23, 0.045)
			}
		}
		b.mat = steel // its tip points at the ball
		b.rod(8, 0.028, V(0.265, 1.105, 0.93), V(0.165, 1.105, 1.0))
		// Vents for stray charge stand on the coil's ends.
		if b.some() {
			b.at(0.545, cy+0.26, cz, func() { b.insulator(0.06, 0.16, 3) })
			b.mat = glow
			b.at(0.545, cy+0.45, cz, func() { b.ball(10, 0.04) })
		}
	})
	// The ball, on an insulator that slides in the chest.
	b.group = Barrel
	b.ahead(0, 1.105, 0.34, func() {
		b.insulator(0.11, 0.56, 4)
		b.mat = gunmetal
		b.at(0, 0.54, 0, func() {
			b.lathe(18, [2]float64{0, 0}, [2]float64{0.07, 0}, [2]float64{0.115, 0.04}, [2]float64{0.115, 0.08}, [2]float64{0, 0.08})
		})
		b.mat = glow
		b.at(0, 0.69, 0, func() { b.ball(16, 0.105) })
		b.muzzleAt(0, 0.79, 0)
	})
	return b.finish(aoRays(lod), 0.5)
}

// needle is a thin missile along +Y in a short sleeve, most of it showing.
func (b *builder) needle(r, l float64) {
	b.muzzleAt(0, l*1.04, 0)
	if !b.some() { // one plain spike, thick enough for its far wreck (Ruin) to keep
		b.mat = glowRed
		b.lathe(20, [2]float64{r * 1.5, 0}, [2]float64{r * 1.4, l * 0.8}, [2]float64{0, l})
		return
	}
	b.mat = dark
	b.lathe(14, [2]float64{0, 0}, [2]float64{r * 1.35, 0}, [2]float64{r * 1.35, l * 0.5}, [2]float64{0, l * 0.5})
	b.mat = armor
	b.at(0, l*0.45, 0, func() { b.disc(12, r, l*0.33) })
	b.mat = glowRed
	b.at(0, l*0.78, 0, func() {
		b.lathe(12, [2]float64{r, 0}, [2]float64{r * 0.7, l * 0.1}, [2]float64{0, l * 0.24})
	})
}

// Needler is the anti-air bot: the raider's long legs, a small body that
// looks up, and a pair of missiles on either shoulder, always half raised.
func Needler(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.2
	b.group = Body
	b.botLegs(legSpec{x: 0.23, hip: 0.8, knee: 0.48, kneeZ: 0.15, w: 0.19, plate: paint})
	b.mat = dark
	b.taper(0, 0.83, 0, 0.28, 0.18, 0.28, 1.2, 1.1, 0)
	b.taper(0, 0.99, 0, 0.32, 0.18, 0.3, 1.2, 1.2, 0)
	// Body: a wedge that leans back.
	b.mat = paint
	b.slab(-0.21, 0.21, [2]float64{-0.26, 1.04}, [2]float64{0.2, 1.02}, [2]float64{0.33, 1.14}, [2]float64{0.2, 1.42}, [2]float64{-0.12, 1.5}, [2]float64{-0.3, 1.36})
	// Two blades swept back from its shoulders steady it when it fires.
	t := 0.02
	if !b.some() {
		t = 0.05 // thick enough for its far wreck (Ruin) to keep
	}
	b.both(func() {
		b.with(move(V(0.14, 1.36, -0.24)).mul(rotY(-26)).mul(rotZ(-24)), func() {
			b.mat = paintDark
			b.slab(-t, t, [2]float64{0.06, -0.1}, [2]float64{-0.12, -0.08}, [2]float64{-0.46, 0.2}, [2]float64{-0.4, 0.27}, [2]float64{0.02, 0.12})
		})
	})
	if b.some() {
		b.both(func() {
			b.with(move(V(0.1, 1.28, 0.275)).mul(rotX(-25)), func() { // breast plates
				b.mat = paint
				b.taper(0, 0, 0, 0.17, 0.2, 0.05, 0.9, 0.8, 0)
			})
			b.mat = armor
			b.slab(0.21, 0.24, [2]float64{-0.16, 1.1}, [2]float64{0.14, 1.09}, [2]float64{0.2, 1.17}, [2]float64{0.12, 1.32}, [2]float64{-0.16, 1.34})
			b.mat = gunmetal
			b.astern(0.12, 1.2, -0.27, func() { b.engine(0.055, 0.1, engineIon) })
		})
		b.mat = glow
		b.box(0, 1.1, 0.29, 0.2, 0.02, 0.03)
	}
	// Head: one eye turned up at the sky.
	b.with(move(V(0, 1.46, 0.08)).mul(rotX(38)), func() {
		b.mat = gunmetal
		b.lathe(20, [2]float64{0.12, -0.14}, [2]float64{0.13, 0}, [2]float64{0.17, 0.06}, [2]float64{0.17, 0.14}, [2]float64{0.13, 0.17}, [2]float64{0.12, 0.13}, [2]float64{0, 0.13})
		b.mat = glow
		b.at(0, 0.125, 0, func() { b.lathe(16, [2]float64{0.11, 0}, [2]float64{0.07, 0.035}, [2]float64{0, 0.045}) })
	})
	b.whip(-0.14, 1.44, -0.18, 0.45)
	// Shoulders.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(16, 0.36, 1.3, -0.04, 0.085, 0.3)
	})
	// The launchers.
	b.group = Barrel
	b.both(func() {
		b.with(move(V(0.55, 1.32, -0.04)).mul(rotX(-42)), func() {
			b.mat = paint
			b.slab(-0.15, 0.15, [2]float64{-0.32, -0.1}, [2]float64{0.2, -0.12}, [2]float64{0.28, -0.03}, [2]float64{0.16, 0.12}, [2]float64{-0.3, 0.12})
			if b.some() {
				b.mat = armor
				b.slab(0.15, 0.175, [2]float64{-0.24, -0.06}, [2]float64{0.12, -0.07}, [2]float64{0.16, 0}, [2]float64{0.1, 0.07}, [2]float64{-0.24, 0.07})
				b.mat = hazard
				b.box(0, 0.125, -0.2, 0.24, 0.014, 0.06)
				b.mat = black // blast plate behind
				b.box(0, 0, -0.325, 0.22, 0.15, 0.02)
			}
			for _, x := range []float64{-0.07, 0.07} {
				b.ahead(x, 0.0, 0.12, func() { b.needle(0.045, 0.62) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Firecracker is a shell on legs: a fat charge, a red fuse at the nose, a
// beacon on top, and nothing that shoots. Few triangles: it comes by the
// hundred and never stays long.
func Firecracker(lod int) *Model {
	b := newBuilder(lod, 0.02)
	b.maxLen = 0.6
	b.group = Body
	// Legs: short, bent, and plain.
	b.walk = NewWalk(V(0.44, 0.72, 0), V(0.44, 0.44, 0.22), V(0.44, 0.12, 0), 0.24)
	b.legs(func(leg, shin Group) {
		b.in(leg, func() {
			b.mat = gunmetal
			if b.some() {
				b.cylX(10, 0.4, 0.72, 0, 0.14, 0.22)
			}
			b.mat = dark
			b.with(move(V(0.44, 0.72, 0)).mul(rotX(-38)), func() { b.taper(0, -0.17, 0, 0.17, 0.4, 0.2, 1.15, 1.2, 0) })
		})
		b.pivot[shin] = b.xf.at(V(0.44, 0.44, 0.22))
		b.in(shin, func() {
			b.mat = armor
			b.with(move(V(0.44, 0.44, 0.22)).mul(rotX(38)), func() { b.taper(0, -0.17, 0, 0.15, 0.42, 0.16, 1.2, 1.3, 0) })
			b.mat = paint
			b.taper(0.44, 0.06, 0.06, 0.24, 0.12, 0.4, 0.7, 0.6, -0.04)
		})
	})
	// The charge.
	b.with(move(V(0, 0.98, -0.62)).mul(rotX(84)), func() { // nose a little up
		b.mat = dark
		b.lathe(16, [2]float64{0, 0}, [2]float64{0.3, 0}, [2]float64{0.4, 0.1}, [2]float64{0.4, 0.16})
		b.mat = paint
		b.lathe(16, [2]float64{0.4, 0.14}, [2]float64{0.47, 0.2}, [2]float64{0.47, 0.58}, [2]float64{0.4, 0.58})
		b.mat = hazard
		b.lathe(16, [2]float64{0.4, 0.58}, [2]float64{0.5, 0.58}, [2]float64{0.42, 0.96}, [2]float64{0.36, 0.96})
		b.mat = black
		b.lathe(16, [2]float64{0.38, 0.95}, [2]float64{0.35, 1.06}, [2]float64{0.26, 1.16}, [2]float64{0.18, 1.18}, [2]float64{0, 1.18})
		b.mat = glowRed // the fuse
		b.at(0, 1.17, 0, func() { b.lathe(10, [2]float64{0.13, 0}, [2]float64{0.11, 0.1}, [2]float64{0, 0.14}) })
		if b.some() {
			b.mat = black // stripes on the band
			b.round(7, func(int) {
				b.with(move(V(0.452, 0.77, 0)).mul(rotZ(12)).mul(rotX(28)), func() { b.box(0, 0, 0, 0.024, 0.34, 0.11) })
			})
		}
	})
	// The beacon.
	b.mat = black
	b.at(0, 1.42, -0.22, func() {
		b.disc(10, 0.17, 0.08)
		b.mat = glowRed
		b.at(0, 0.08, 0, func() { b.lathe(10, [2]float64{0.12, 0}, [2]float64{0.11, 0.1}, [2]float64{0, 0.17}) })
	})
	b.group = Body
	b.muzzleAt(0, 0.8, 0)
	return b.finish(aoRays(lod), 0.5)
}
