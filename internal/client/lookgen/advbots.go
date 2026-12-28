package lookgen

// The second tier of the bot family: three bots, the factory that makes them,
// and the big economy buildings. Each keeps its basic sibling's language with
// more mass, doubled fittings and more light.

// Foreman is the advanced bot fabricator: the Rigger's round shell grown
// broad, with armored shoulders, tanks on its back and two heavy loader arms.
func Foreman(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.17
	b.group = Body
	b.botLegs(legSpec{x: 0.35, hip: 0.66, knee: 0.39, kneeZ: 0.1, w: 0.29, plate: hazard})
	b.mat = dark
	b.at(0, 0.56, 0, func() {
		b.lathe(30, [2]float64{0, 0}, [2]float64{0.32, 0}, [2]float64{0.5, 0.12}, [2]float64{0.58, 0.24}, [2]float64{0.58, 0.32}, [2]float64{0, 0.32})
	})
	b.mat = paint
	b.at(0, 0.88, 0, func() {
		b.lathe(34, [2]float64{0.61, 0}, [2]float64{0.66, 0.05}, [2]float64{0.65, 0.22}, [2]float64{0.58, 0.39}, [2]float64{0.44, 0.52}, [2]float64{0.28, 0.58}, [2]float64{0, 0.6})
	})
	if b.some() {
		b.at(0, 0.83, 0, func() {
			b.mat = gunmetal
			b.band(34, 0.58, 0, 0.055, 0.06)
			b.mat = glow
			b.band(34, 0.638, 0.02, 0.018, 0.006)
		})
		b.mat = hazard
		b.at(0, 1.43, 0, func() {
			b.lathe(28, [2]float64{0.35, 0}, [2]float64{0.34, 0.035}, [2]float64{0.26, 0.06}, [2]float64{0, 0.07})
		})
		b.mat = black
		b.at(0, 1.47, 0, func() {
			b.round(6, func(int) { b.box(0.2, 0.01, 0, 0.14, 0.03, 0.04) })
		})
		b.both(func() { b.lamp(0.33, 1.1, 0.54, 0.05, glowWarm) })
	}
	// The eye, under a brow.
	b.with(move(V(0, 1.06, 0.52)).mul(rotX(82)), func() {
		b.mat = gunmetal
		b.lathe(26, [2]float64{0.25, 0}, [2]float64{0.25, 0.12}, [2]float64{0.215, 0.16}, [2]float64{0.17, 0.16}, [2]float64{0.16, 0.12}, [2]float64{0, 0.12})
		b.mat = glow
		b.at(0, 0.11, 0, func() {
			b.lathe(22, [2]float64{0.15, 0}, [2]float64{0.13, 0.035}, [2]float64{0.065, 0.05}, [2]float64{0, 0.05})
		})
		b.mat = glass
		b.at(0, 0.155, 0, func() { b.lathe(14, [2]float64{0.065, 0}, [2]float64{0.045, 0.02}, [2]float64{0, 0.028}) })
	})
	if b.some() {
		b.mat = armor
		b.with(move(V(0, 1.31, 0.6)).mul(rotX(14)), func() { b.taper(0, 0, 0, 0.5, 0.06, 0.26, 0.86, 0.9, -0.01) })
	}
	// Back: a frame with two feedstock tanks.
	b.mat = dark
	b.taper(0, 1.02, -0.66, 0.8, 0.56, 0.3, 0.86, 0.8, 0.03)
	b.both(func() {
		b.at(0.24, 0.76, -0.86, func() {
			b.mat = armor
			b.lathe(22, [2]float64{0, 0}, [2]float64{0.12, 0}, [2]float64{0.17, 0.05}, [2]float64{0.17, 0.56}, [2]float64{0.12, 0.64}, [2]float64{0.05, 0.66}, [2]float64{0, 0.66})
			if b.some() {
				b.mat = hazard
				b.band(22, 0.17, 0.12, 0.05, 0.006)
				b.band(22, 0.17, 0.44, 0.05, 0.006)
				b.mat = glowBuild
				b.box(0, 0.31, -0.172, 0.03, 0.18, 0.012)
				b.mat = copper
				b.pipe(8, 0.018, V(0, 0.64, 0), V(0, 0.7, 0.02), V(0.02, 0.6, 0.24))
			}
		})
	})
	b.whip(0.36, 1.34, -0.3, 0.5)
	b.whip(-0.36, 1.34, -0.3, 0.36)
	// Shoulders, with armor over the arms' roots.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(20, 0.7, 1.12, 0, 0.14, 0.26)
		b.with(move(V(0.84, 1.24, -0.03)).mul(rotZ(-10)), func() {
			b.mat = paint
			b.plan(0, 0.17, 0.72, 0, -0.02, sym([2]float64{0.13, 0.2}, [2]float64{0.19, 0.08}, [2]float64{0.19, -0.18}, [2]float64{0.12, -0.27})...)
			if b.some() {
				b.mat = armor
				b.plan(-0.06, 0, 1, 0, 0, sym([2]float64{0.14, 0.21}, [2]float64{0.205, 0.08}, [2]float64{0.205, -0.19}, [2]float64{0.13, -0.29})...)
				b.mat = hazard
				b.box(0, 0.172, -0.05, 0.16, 0.014, 0.07)
			}
		})
	})
	// Arms: a boom of two beams up to the elbow, a forearm down to the work.
	b.group = Arm
	b.both(func() {
		b.with(move(V(0.85, 1.12, 0)).mul(rotX(-36)), func() {
			b.mat = dark
			b.cylX(18, 0, 0, 0, 0.125, 0.27)
			b.mat = hazard
			for _, x := range []float64{-0.085, 0.085} {
				b.taper(x, 0, 0.27, 0.05, 0.14, 0.48, 1, 0.92, 0)
			}
			b.ram(0.035, V(0, 0.0, 0.1), V(0, 0.02, 0.46))
			b.mat = gunmetal
			b.cylX(18, 0, 0, 0.5, 0.105, 0.26)
			b.mat = steel
			b.cylX(12, 0, 0, 0.5, 0.05, 0.28)
			b.with(move(V(0, 0, 0.5)).mul(rotX(64)), func() {
				b.mat = hazard
				b.taper(0, 0, 0.2, 0.15, 0.17, 0.3, 0.86, 0.95, 0)
				if b.some() {
					b.mat = paint
					b.taper(0, 0.085, 0.2, 0.17, 0.05, 0.22, 0.8, 0.8, 0)
					b.mat = black
					b.pipe(8, 0.016, V(0.09, 0.02, 0.02), V(0.11, 0.05, 0.18), V(0.08, 0.03, 0.34))
				}
				b.ahead(0, 0, 0.34, func() { b.emitter(0.105) })
			})
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// quickGun is a short-cycle cannon barrel along +Y: a cooling sleeve with
// one lit ring and a plain brake, light enough to mount four on a bot.
func (b *builder) quickGun(r, l float64) {
	b.mat = gunmetal
	b.muzzleAt(0, l*1.01, 0)
	if !b.some() {
		b.lathe(18, [2]float64{r * 1.4, 0}, [2]float64{r * 1.1, l}, [2]float64{0, l})
		return
	}
	b.lathe(18, [2]float64{r * 1.5, 0}, [2]float64{r * 1.5, l * 0.36}, [2]float64{r, l * 0.42}, [2]float64{r, l * 0.84})
	b.mat = dark
	b.lathe(18, [2]float64{r, l * 0.82}, [2]float64{r * 1.4, l * 0.84}, [2]float64{r * 1.4, l * 0.98}, [2]float64{r * 0.75, l})
	b.mat = black
	b.lathe(18, [2]float64{r * 0.75, l}, [2]float64{r * 0.7, l * 0.93}, [2]float64{0, l * 0.93})
	b.mat = glow
	b.band(18, r*1.5, l*0.25, l*0.03, r*0.08)
	if b.fine() {
		b.band(18, r*1.5, l*0.31, l*0.02, r*0.08)
		b.mat = black
		b.round(6, func(int) { b.box(r*1.48, l*0.13, 0, r*0.1, l*0.14, r*0.3) })
	}
}

// Mauler is the assault bot: a barrel chest on thick legs, slab shoulders,
// and a pair of quick cannons for each forearm, fed by belts from its back.
func Mauler(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.2
	b.group = Body
	b.botLegs(legSpec{x: 0.34, hip: 0.74, knee: 0.43, kneeZ: 0.11, w: 0.31, plate: paint})
	b.mat = dark
	b.taper(0, 0.78, 0, 0.44, 0.24, 0.44, 1.25, 1.1, 0)
	b.mat = armor
	b.taper(0, 0.74, 0.22, 0.24, 0.26, 0.08, 1.3, 0.9, 0.02)
	b.mat = gunmetal
	b.at(0, 0.88, 0, func() {
		b.lathe(24, [2]float64{0.29, 0}, [2]float64{0.29, 0.05}, [2]float64{0.24, 0.07}, [2]float64{0.24, 0.14}, [2]float64{0, 0.14})
	})
	// Torso.
	b.mat = dark
	b.slab(-0.36, 0.36, [2]float64{-0.32, 0.97}, [2]float64{0.26, 0.95}, [2]float64{0.4, 1.12}, [2]float64{0.36, 1.3}, [2]float64{-0.36, 1.3})
	b.mat = paint
	b.slab(-0.47, 0.47, [2]float64{-0.36, 1.16}, [2]float64{0.34, 1.12}, [2]float64{0.5, 1.22}, [2]float64{0.42, 1.42}, [2]float64{0.16, 1.54}, [2]float64{-0.28, 1.54}, [2]float64{-0.42, 1.4})
	if b.some() {
		b.both(func() {
			b.with(move(V(0.24, 1.325, 0.475)).mul(rotX(-21)), func() { // chest plates
				b.mat = paint
				b.taper(0, 0, 0, 0.4, 0.17, 0.05, 0.94, 0.8, 0)
				b.mat = steel
				for _, x := range []float64{-0.16, 0.16} {
					b.with(move(V(x, 0.05, 0.024)).mul(rotX(90)), func() { b.bolt(0, 0, 0, 0.013) })
				}
			})
			b.mat = armor // ribs
			for i := range 2 {
				b.box(0.17, 1.0+float64(i)*0.06, 0.3+float64(i)*0.05, 0.28, 0.04, 0.05)
			}
			b.lamp(0.3, 1.17, 0.45, 0.035, glowWarm)
			b.vent(0.25, 1.54, -0.1, 0.24, 0.24)
		})
		b.mat = glow
		b.with(move(V(0, 1.31, 0.475)).mul(rotX(-21)), func() { b.box(0, 0, 0, 0.035, 0.18, 0.03) })
	}
	// Head, sunk between the shoulders.
	b.mat = paintDark
	b.plan(1.5, 1.7, 0.74, 0, 0.1, sym([2]float64{0.08, 0.36}, [2]float64{0.17, 0.24}, [2]float64{0.17, -0.02}, [2]float64{0.1, -0.1})...)
	b.mat = glow
	b.plan(1.57, 1.61, 0.98, 0, 0.1, sym([2]float64{0.08, 0.35}, [2]float64{0.168, 0.225}, [2]float64{0.16, 0.12})...)
	if b.some() {
		b.mat = armor
		b.box(0, 1.705, 0.08, 0.06, 0.035, 0.26)
	}
	// Shoulders: thick plates over the arms, the outer one lower.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(20, 0.6, 1.36, 0, 0.15, 0.4)
		b.with(move(V(0.8, 1.42, 0)).mul(rotZ(-9)), func() {
			b.mat = paint
			b.plan(-0.02, 0.21, 0.74, 0, 0, sym([2]float64{0.17, 0.38}, [2]float64{0.26, 0.22}, [2]float64{0.26, -0.22}, [2]float64{0.17, -0.38})...)
			if b.some() {
				b.mat = armor
				b.plan(-0.08, -0.02, 1, 0, 0, sym([2]float64{0.18, 0.4}, [2]float64{0.28, 0.23}, [2]float64{0.28, -0.23}, [2]float64{0.18, -0.4})...)
				b.mat = paintDark
				b.box(0, 0.214, 0, 0.18, 0.024, 0.34)
				b.stripes(0, 0.23, 0.0, 0.17, 0.012, 0.07, 4)
				b.mat = glow
				b.box(0.236, 0.09, 0, 0.012, 0.024, 0.2)
			}
		})
		b.mat = gunmetal
		b.rod(14, 0.095, V(0.82, 1.36, 0), V(0.84, 1.04, -0.02))
		if b.some() {
			b.mat = armor
			b.taper(0.835, 1.23, -0.02, 0.22, 0.2, 0.24, 1.1, 1.1, 0)
		}
	})
	// Back: magazines, belts and two exhausts.
	b.mat = dark
	b.taper(0, 1.28, -0.5, 0.86, 0.46, 0.28, 0.9, 0.8, 0.03)
	b.both(func() {
		b.mat = armor
		b.taper(0.29, 1.27, -0.66, 0.34, 0.4, 0.24, 0.9, 0.8, 0.02)
		if b.some() {
			b.mat = hazard
			b.box(0.29, 1.38, -0.745, 0.24, 0.04, 0.05)
			b.mat = copper
			b.pipe(10, 0.036, V(0.4, 1.14, -0.62), V(0.7, 1.02, -0.56), V(0.84, 0.99, -0.3))
			b.mat = gunmetal
			b.with(move(V(0.1, 1.44, -0.55)).mul(rotX(-16)), func() {
				b.lathe(16, [2]float64{0.065, 0}, [2]float64{0.065, 0.2}, [2]float64{0.075, 0.22}, [2]float64{0.075, 0.27}, [2]float64{0.055, 0.27}, [2]float64{0.05, 0.18}, [2]float64{0, 0.18})
				b.exhaustAt(0, 0.29, 0)
			})
		}
	})
	b.whip(-0.36, 1.5, -0.36, 0.5)
	// Forearms: twin cannons.
	b.group = Barrel
	b.both(func() {
		b.at(0.84, 0.98, 0, func() {
			b.mat = paint
			b.slab(-0.19, 0.19, [2]float64{-0.34, -0.08}, [2]float64{0.16, -0.12}, [2]float64{0.3, -0.05}, [2]float64{0.28, 0.08}, [2]float64{0.1, 0.13}, [2]float64{-0.28, 0.13})
			if b.some() {
				b.mat = dark
				b.slab(-0.205, 0.205, [2]float64{-0.2, -0.05}, [2]float64{0.06, -0.07}, [2]float64{0.1, 0.05}, [2]float64{-0.2, 0.08})
				b.mat = glow
				b.box(0.208, 0, -0.06, 0.012, 0.03, 0.2)
				b.mat = gunmetal // ammunition drum below
				b.cylX(18, 0, -0.14, -0.04, 0.1, 0.24)
				b.mat = hazard
				b.box(0, 0.135, 0.06, 0.26, 0.014, 0.06)
			}
			b.mat = armor // the block both barrels sit in
			b.taper(0, 0, 0.32, 0.31, 0.15, 0.12, 0.95, 0.9, 0)
			for _, x := range []float64{-0.085, 0.085} {
				b.ahead(x, 0, 0.36, func() { b.quickGun(0.05, 0.8) })
			}
			if b.some() {
				b.mat = armor
				b.box(0, 0, 0.88, 0.27, 0.05, 0.06)
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// Longshot is the sniper: thin legs, a narrow body, a rifle longer than it is
// tall along its right shoulder, and a sensor mast over its left.
func Longshot(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.xf = grow(1.2) // drawn bigger than it is (the client's visualScale), so its rifle shows
	b.maxLen = 0.2
	b.group = Body
	b.botLegs(legSpec{x: 0.18, hip: 0.92, knee: 0.55, kneeZ: 0.2, w: 0.15, plate: paint})
	b.mat = dark
	b.taper(0, 0.94, 0, 0.2, 0.15, 0.2, 1.2, 1.1, 0)
	b.mat = gunmetal
	b.rod(16, 0.075, V(0, 0.98, 0), V(0, 1.14, 0.02))
	b.with(move(V(0, 1.02, 0)).mul(rotX(8)), func() {
		b.mat = paint
		b.slab(-0.155, 0.155, [2]float64{-0.12, 0.1}, [2]float64{0.11, 0.1}, [2]float64{0.22, 0.27}, [2]float64{0.2, 0.46}, [2]float64{0.04, 0.54}, [2]float64{-0.14, 0.54}, [2]float64{-0.22, 0.36})
		if b.some() {
			b.mat = armor
			b.with(move(V(0, 0.17, 0.2)).mul(rotX(34)), func() { b.taper(0, 0, 0, 0.16, 0.17, 0.03, 1.3, 1, 0) })
			b.mat = glow
			b.with(move(V(0, 0.36, 0.212)).mul(rotX(-14)), func() { b.box(0, 0, 0, 0.03, 0.15, 0.016) })
			b.both(func() {
				b.mat = armor
				b.slab(0.155, 0.18, [2]float64{-0.12, 0.2}, [2]float64{0.14, 0.2}, [2]float64{0.16, 0.3}, [2]float64{0.08, 0.42}, [2]float64{-0.1, 0.42})
			})
		}
		// Head: one big scope.
		b.mat = gunmetal
		b.at(-0.02, 0.52, 0.06, func() { b.disc(14, 0.07, 0.08) })
		b.mat = paintDark
		b.slab(-0.12, 0.08, [2]float64{-0.1, 0.58}, [2]float64{0.2, 0.58}, [2]float64{0.24, 0.63}, [2]float64{0.18, 0.72}, [2]float64{-0.08, 0.72})
		b.ahead(-0.02, 0.65, 0.2, func() {
			b.mat = dark
			b.lathe(18, [2]float64{0.07, 0}, [2]float64{0.07, 0.1}, [2]float64{0.055, 0.12}, [2]float64{0.05, 0.08}, [2]float64{0, 0.08})
			b.mat = glow
			b.at(0, 0.07, 0, func() { b.disc(14, 0.046, 0.03) })
		})
	})
	// Radiator blades folded back from its shoulders, three a side.
	b.both(func() {
		b.with(move(V(0.1, 1.42, -0.17)).mul(rotY(-24)).mul(rotX(-20)), func() {
			n := 3
			if !b.some() {
				n = 1
			}
			for i := range n {
				f := float64(i)
				b.with(move(V(f*0.012, -f*0.12, 0)).mul(rotX(-12*f)), func() {
					b.mat = paint
					b.slab(-0.014, 0.014, [2]float64{0.02, -0.05}, [2]float64{-0.3 + 0.05*f, -0.035}, [2]float64{-0.36 + 0.05*f, 0.03}, [2]float64{-0.1, 0.06}, [2]float64{0.02, 0.05})
					if b.some() {
						b.mat = glow
						b.box(0, -0.048, -0.13, 0.012, 0.012, 0.2)
					}
				})
			}
		})
	})
	// Mast.
	b.mat = gunmetal
	mast := 0.012 // thin from far away: its wreck (Ruin) loses it
	if b.some() {
		mast = 0.026
	}
	b.rod(10, mast, V(-0.15, 1.4, -0.2), V(-0.17, 1.86, -0.24))
	if b.some() {
		b.mat = steel
		b.rod(8, 0.016, V(-0.17, 1.84, -0.24), V(-0.18, 2.08, -0.255))
	}
	b.at(-0.18, 2.1, -0.25, func() {
		b.mat = paintDark
		b.taper(0, 0, 0, 0.34, 0.09, 0.07, 0.94, 0.8, 0)
		b.mat = glow
		b.box(0, 0, 0.038, 0.26, 0.026, 0.012)
		if b.some() {
			b.mat = glowRed
			b.at(0, 0.065, 0, func() { b.ball(10, 0.022) })
			b.with(move(V(0, -0.14, 0.03)).mul(rotX(78)), func() { b.dish(0.1) })
		}
	})
	// Arms: a mount on the right shoulder, the left hand under the fore-end.
	b.mat = gunmetal
	b.rod(12, 0.05, V(0.16, 1.4, 0.03), V(0.29, 1.38, 0.03))
	b.rod(12, 0.036, V(0.27, 1.36, 0.0), V(0.3, 1.26, 0.0))
	b.rod(12, 0.042, V(-0.18, 1.42, 0.05), V(-0.3, 1.2, 0.2))
	b.rod(10, 0.034, V(-0.3, 1.2, 0.2), V(0.27, 1.32, 0.52))
	b.mat = paint
	b.with(move(V(-0.23, 1.42, 0.04)).mul(rotZ(18)), func() { b.taper(0, 0, 0, 0.14, 0.2, 0.26, 0.7, 0.8, 0) })
	b.mat = dark
	b.at(-0.3, 1.2, 0.2, func() { b.ball(10, 0.052) })
	// The rifle.
	b.group = Barrel
	b.at(0.3, 1.38, 0, func() {
		b.mat = paintDark
		b.slab(-0.06, 0.06, [2]float64{-0.42, -0.06}, [2]float64{0.3, -0.08}, [2]float64{0.42, -0.02}, [2]float64{0.36, 0.06}, [2]float64{-0.36, 0.09}, [2]float64{-0.44, 0.04})
		b.mat = armor // fore-end
		b.taper(0, -0.01, 0.55, 0.085, 0.1, 0.36, 0.8, 0.94, 0)
		b.ahead(0, 0, 0.36, func() {
			b.mat = gunmetal
			b.lathe(18, [2]float64{0.046, 0}, [2]float64{0.042, 0.4}, [2]float64{0.032, 0.44}, [2]float64{0.028, 0.8})
			b.mat = dark
			b.lathe(18, [2]float64{0.028, 0.78}, [2]float64{0.056, 0.79}, [2]float64{0.056, 0.85}, [2]float64{0.034, 0.855}, [2]float64{0.034, 0.875}, [2]float64{0.056, 0.88}, [2]float64{0.056, 0.94}, [2]float64{0, 0.94})
			b.muzzleAt(0, 0.94, 0)
		})
		if b.some() {
			b.mat = dark // rails beside the barrel, lit from within
			for _, s := range []float64{-1, 1} {
				b.box(s*0.05, 0.012, 0.86, 0.016, 0.05, 0.44)
				b.mat = glow
				b.box(s*0.06, 0.012, 0.8, 0.008, 0.014, 0.26)
				b.mat = dark
			}
			b.mat = gunmetal // the power cell behind
			b.astern(0, 0.01, -0.4, func() {
				b.lathe(18, [2]float64{0.05, 0}, [2]float64{0.07, 0.03}, [2]float64{0.07, 0.4}, [2]float64{0.045, 0.45}, [2]float64{0, 0.45})
				b.mat = glow
				b.band(18, 0.07, 0.08, 0.03, 0.004)
				b.band(18, 0.07, 0.16, 0.03, 0.004)
				b.band(18, 0.07, 0.24, 0.03, 0.004)
			})
			b.mat = dark // sight
			b.ahead(0, 0.13, -0.16, func() {
				b.lathe(14, [2]float64{0, 0}, [2]float64{0.03, 0}, [2]float64{0.03, 0.26}, [2]float64{0.042, 0.29}, [2]float64{0.042, 0.36}, [2]float64{0.03, 0.36}, [2]float64{0, 0.35})
			})
			b.mat = steel
			b.box(0, 0.09, -0.08, 0.03, 0.04, 0.04)
			b.box(0, 0.09, 0.1, 0.03, 0.04, 0.04)
			b.mat = hazard
			b.box(0, -0.01, 0.38, 0.1, 0.06, 0.03)
		}
	})
	return b.finish(aoRays(lod), 0.5)
}

// AdvBotFactory is a double gate: two long halls joined by two lintels, and a
// crane with four builder arms that runs on rails between them.
func AdvBotFactory(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.24
	b.wear = 0.016
	b.group = Body
	b.slabFoot(2.04, 2.04)
	b.mat = dark
	b.box(0, 0.09, 0, 1.88, 0.06, 1.88)
	b.mat = armor
	b.at(0, 0.11, 0.1, func() {
		b.lathe(36, [2]float64{0.46, 0}, [2]float64{0.46, 0.035}, [2]float64{0.43, 0.05}, [2]float64{0, 0.05})
	})
	if b.some() {
		b.mat = glowBuild
		b.at(0, 0.135, 0.1, func() {
			b.lathe(36, [2]float64{0.36, 0.024}, [2]float64{0.385, 0.032}, [2]float64{0.41, 0.024})
			b.lathe(24, [2]float64{0.2, 0.024}, [2]float64{0.215, 0.03}, [2]float64{0.23, 0.024})
		})
		b.stripes(0, 0.125, 0.89, 1.1, 0.02, 0.07, 14)
		b.both(func() { // runway lights
			b.mat = glow
			for i := range 3 {
				b.box(0.4, 0.125, 0.62+float64(i)*0.09, 0.05, 0.014, 0.03)
			}
		})
	}
	b.both(func() {
		// Halls: heavy below, a dark clerestory above.
		b.mat = paint
		b.taper(0.76, 0.66, -0.1, 0.42, 1.12, 1.34, 0.84, 0.92, 0)
		b.mat = paintDark
		b.taper(0.75, 1.38, -0.1, 0.33, 0.34, 1.12, 0.88, 0.94, 0)
		// Front buttresses.
		b.mat = armor
		b.slab(0.55, 0.98, [2]float64{0.5, 0.1}, [2]float64{0.8, 0.1}, [2]float64{0.74, 0.5}, [2]float64{0.54, 0.92}, [2]float64{0.5, 0.92})
		if !b.some() {
			return
		}
		for i := range 3 {
			b.with(move(V(0.952, 0.6, -0.52+float64(i)*0.4)).mul(rotZ(3.4)), func() {
				b.mat = paint
				b.slab(-0.005, 0.028, [2]float64{-0.17, -0.4}, [2]float64{0.17, -0.4}, [2]float64{0.17, 0.32}, [2]float64{0.12, 0.38}, [2]float64{-0.12, 0.38}, [2]float64{-0.17, 0.32})
				b.mat = paintDark
				b.box(0.028, 0.02, 0, 0.012, 0.42, 0.2)
				b.mat = glow
				b.box(0.036, 0.02, 0, 0.01, 0.34, 0.03)
			})
		}
		b.mat = armor // ribs between the plates
		for i := range 4 {
			b.with(move(V(0.955, 0.6, -0.72+float64(i)*0.4)).mul(rotZ(3.4)), func() { b.box(0, 0, 0, 0.09, 0.98, 0.04) })
		}
		b.mat = glowWarm // clerestory windows
		for i := range 5 {
			b.with(move(V(0.905, 1.39, -0.5+float64(i)*0.2)).mul(rotZ(3.4)), func() { b.box(0, 0, 0, 0.012, 0.1, 0.11) })
		}
		b.mat = dark // inner face, with lit racks
		b.box(0.545, 0.64, -0.08, 0.035, 0.94, 1.0)
		b.mat = glowBuild
		for i := range 4 {
			for _, z := range []float64{-0.33, 0.15} {
				b.box(0.525, 0.32+float64(i)*0.2, z, 0.012, 0.03, 0.38)
			}
		}
		b.mat = steel // crane rail
		b.box(0.55, 1.26, -0.02, 0.06, 0.05, 1.16)
		if b.fine() {
			b.mat = gunmetal
			for i := range 4 {
				b.taper(0.565, 1.2, -0.5+float64(i)*0.32, 0.03, 0.09, 0.05, 2.4, 1, 0)
			}
		}
		// Twin round ports on the front.
		for i := range 2 {
			b.ahead(0.76, 1.08+float64(i)*0.27, 0.51-float64(i)*0.06, func() {
				b.mat = gunmetal
				b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.1, 0.05}, [2]float64{0.075, 0.05}, [2]float64{0.07, 0.03}, [2]float64{0, 0.03})
			})
			b.mat = glow
			b.box(0.76, 1.08+float64(i)*0.27, 0.55-float64(i)*0.06, 0.1, 0.022, 0.014)
		}
		b.mat = copper
		b.pipe(10, 0.02, V(0.66, 0.12, -0.84), V(0.66, 1.3, -0.84), V(0.62, 1.5, -0.72))
		b.mat = steel
		b.pipe(8, 0.014, V(0.73, 0.12, -0.84), V(0.73, 1.2, -0.84), V(0.73, 1.4, -0.7))
		// Stacks along the ridge.
		for i := range 2 {
			b.at(0.77, 1.53, -0.56+float64(i)*0.24, func() {
				b.mat = gunmetal
				b.lathe(18, [2]float64{0.085, 0}, [2]float64{0.085, 0.05}, [2]float64{0.062, 0.07}, [2]float64{0.062, 0.34}, [2]float64{0.075, 0.36}, [2]float64{0.075, 0.41}, [2]float64{0.054, 0.41}, [2]float64{0.05, 0.3}, [2]float64{0, 0.3})
				b.exhaustAt(0, 0.43, 0)
				b.mat = hazard
				b.band(18, 0.062, 0.2, 0.05, 0.004)
			})
		}
		b.vent(0.75, 1.55, 0.24, 0.2, 0.3)
	})
	b.with(rotY(90), func() { b.ladder(0.72, 0.12, 1.2, 0.95, 0.1) })
	// Front lintel.
	b.mat = paint
	b.slab(-0.8, 0.8, [2]float64{0.2, 1.5}, [2]float64{0.52, 1.5}, [2]float64{0.6, 1.58}, [2]float64{0.54, 1.8}, [2]float64{0.26, 1.82}, [2]float64{0.18, 1.72})
	// Rear lintel, carrying the control room.
	b.slab(-0.8, 0.8, [2]float64{-0.72, 1.5}, [2]float64{-0.36, 1.5}, [2]float64{-0.34, 1.7}, [2]float64{-0.4, 1.78}, [2]float64{-0.68, 1.78}, [2]float64{-0.76, 1.66})
	b.mat = paintDark
	b.taper(0, 1.86, -0.52, 0.6, 0.2, 0.34, 0.86, 0.8, -0.02)
	b.mat = glowWarm
	b.with(move(V(0, 1.88, -0.36)).mul(rotX(-12)), func() { b.box(0, 0, 0, 0.46, 0.06, 0.02) })
	if b.some() {
		b.with(move(V(0, 1.69, 0.576)).mul(rotX(-15)), func() {
			b.stripes(0, 0.01, 0, 1.1, 0.08, 0.014, 16)
			b.mat = glow
			b.box(0, -0.07, 0.004, 1.3, 0.02, 0.012)
		})
		b.mat = armor
		b.both(func() {
			b.slab(0.62, 0.7, [2]float64{0.17, 1.49}, [2]float64{0.55, 1.49}, [2]float64{0.625, 1.58}, [2]float64{0.56, 1.83}, [2]float64{0.25, 1.84}, [2]float64{0.16, 1.73})
			b.vent(0.3, 1.81, 0.4, 0.34, 0.2)
			b.mat = glowWarm // floodlights under the gate
			b.box(0.25, 1.49, 0.42, 0.24, 0.02, 0.06)
			b.mat = armor
		})
		b.mat = gunmetal // ridge beams tie the two together
		b.both(func() {
			b.box(0.62, 1.66, -0.08, 0.06, 0.08, 0.56)
		})
		b.with(move(V(-0.52, 1.78, -0.54)).mul(rotY(-30)).mul(rotX(45)), func() { b.dish(0.15) })
		b.whip(0.46, 1.78, -0.6, 0.5)
		b.whip(0.54, 1.78, -0.52, 0.36)
		// Back: a wall with a parts hopper and the power unit.
		b.mat = armor
		b.taper(0, 0.56, -0.74, 1.02, 0.88, 0.3, 0.92, 0.7, 0.03)
		b.mat = gunmetal
		b.taper(0, 1.06, -0.72, 0.7, 0.16, 0.26, 1.15, 1.2, 0)
		b.both(func() {
			b.mat = dark
			b.box(0.25, 0.4, -0.895, 0.36, 0.4, 0.04)
			b.mat = glowBuild
			for i := range 3 {
				b.box(0.25, 0.29+float64(i)*0.11, -0.917, 0.28, 0.03, 0.01)
			}
		})
	}
	// The crane.
	b.group = Arm
	b.mat = hazard
	b.box(0, 1.33, 0.01, 1.06, 0.09, 0.07)
	b.box(0, 1.33, 0.19, 1.06, 0.09, 0.07)
	b.mat = gunmetal
	b.both(func() { b.box(0.5, 1.33, 0.1, 0.09, 0.12, 0.34) })
	if b.some() {
		b.mat = dark
		b.taper(0, 1.36, 0.1, 0.3, 0.14, 0.26, 0.85, 0.85, 0)
		b.mat = glowBuild
		b.box(0, 1.433, 0.1, 0.16, 0.012, 0.05)
	}
	b.both(func() {
		b.with(move(V(0.41, 1.26, 0.2)).mul(rotZ(-24)).mul(rotX(62)), func() { b.factoryArm(0.46, 42, 1.15) })
		b.with(move(V(0.41, 1.26, 0)).mul(rotY(180)).mul(rotZ(24)).mul(rotX(62)), func() { b.factoryArm(0.46, 42, 1.15) })
	})
	return b.finish(aoRays(lod), 0.45)
}

// AdvExtractor is a drilling tower: four tall buttresses around a molten
// shaft, a bucket wheel, and a second head turning against it.
func AdvExtractor(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.18
	b.group = Body
	b.plinth(1.06)
	b.mat = dark
	b.at(0, 0.05, 0, func() {
		b.lathe(36, [2]float64{0.98, 0}, [2]float64{0.96, 0.07}, [2]float64{0.7, 0.09}, [2]float64{0, 0.09})
	})
	const slope = 25.2 // degrees the buttresses' outer faces lean in
	for i := range 4 {
		b.with(rotY(45+90*float64(i)), func() {
			b.mat = paint
			b.slab(-0.14, 0.14, [2]float64{0.38, 0.1}, [2]float64{0.98, 0.1}, [2]float64{0.96, 0.34}, [2]float64{0.64, 1.02}, [2]float64{0.38, 1.02})
			if b.some() {
				b.mat = armor
				b.slab(-0.17, 0.17, [2]float64{0.7, 0.08}, [2]float64{1.02, 0.08}, [2]float64{1.01, 0.3}, [2]float64{0.76, 0.3})
				b.with(move(V(0, 0.7, 0.794)).mul(rotX(-slope)), func() {
					b.mat = dark
					b.box(0, 0, 0, 0.15, 0.5, 0.02)
					b.mat = glow
					b.box(0, 0, 0.01, 0.07, 0.42, 0.014)
				})
				b.bolts(0, 0.3, 0.9, 0.24, 0.12, 0.016)
			}
		})
	}
	// The shaft, with molten metal behind its grating.
	b.mat = gunmetal
	b.at(0, 0.1, 0, func() {
		b.lathe(30, [2]float64{0.46, 0}, [2]float64{0.46, 0.1}, [2]float64{0.36, 0.15}, [2]float64{0.36, 0.8}, [2]float64{0.44, 0.86}, [2]float64{0.44, 0.95}, [2]float64{0, 0.95})
		if b.some() {
			b.mat = engineHot
			for i := range 5 {
				b.band(30, 0.362, 0.2+float64(i)*0.115, 0.055, 0.005)
			}
		}
	})
	b.mat = paint // the collar
	b.at(0, 1.02, 0, func() {
		b.lathe(32, [2]float64{0.48, 0}, [2]float64{0.6, 0.05}, [2]float64{0.6, 0.13}, [2]float64{0.48, 0.18}, [2]float64{0, 0.18})
		if b.some() {
			b.mat = glow
			b.band(32, 0.598, 0.075, 0.03, 0.006)
		}
	})
	b.mat = gunmetal
	b.at(0, 1.15, 0, func() {
		b.lathe(26, [2]float64{0.24, 0}, [2]float64{0.24, 0.3}, [2]float64{0.19, 0.34}, [2]float64{0.19, 0.66}, [2]float64{0, 0.66})
	})
	b.mat = paint // the cap
	b.at(0, 1.78, 0, func() {
		b.lathe(30, [2]float64{0.3, 0}, [2]float64{0.4, 0.06}, [2]float64{0.4, 0.14}, [2]float64{0.32, 0.24}, [2]float64{0.17, 0.31}, [2]float64{0.1, 0.43}, [2]float64{0, 0.45})
		if b.some() {
			b.mat = hazard
			b.band(30, 0.398, 0.075, 0.045, 0.007)
		}
		b.mat = glowRed
		b.at(0, 0.46, 0, func() { b.ball(10, 0.034) })
	})
	// Ore bins left and right, furnace doors front and back.
	b.both(func() {
		b.mat = armor
		b.taper(0.76, 0.26, 0, 0.32, 0.28, 0.42, 1.12, 1.08, 0)
		if b.some() {
			b.mat = ore
			b.box(0.76, 0.41, -0.09, 0.24, 0.05, 0.16)
			b.box(0.76, 0.41, 0.1, 0.24, 0.05, 0.16)
			b.box(0.77, 0.455, -0.01, 0.2, 0.05, 0.14)
			b.mat = copper
			b.pipe(10, 0.04, V(0.36, 0.76, 0), V(0.72, 0.76, 0), V(0.75, 0.44, 0))
			b.mat = hazard
			b.box(0.935, 0.3, 0, 0.012, 0.05, 0.34)
		}
	})
	if b.some() {
		for _, a := range []float64{0, 180} {
			b.with(rotY(a), func() {
				b.mat = dark
				b.taper(0, 0.28, 0.5, 0.34, 0.32, 0.24, 0.8, 0.8, -0.03)
				b.mat = engineHot
				b.box(0, 0.25, 0.617, 0.18, 0.12, 0.012)
				b.stripes(0, 0.142, 0.8, 0.4, 0.012, 0.06, 6)
			})
		}
	}
	// The bucket wheel.
	b.in(Rotor, func() {
		b.at(0, 1.33, 0, func() {
			b.mat = dark
			b.lathe(26, [2]float64{0.25, -0.08}, [2]float64{0.33, -0.06}, [2]float64{0.33, 0.06}, [2]float64{0.25, 0.08})
			n := 6
			if !b.some() {
				n = 4
			}
			b.mat = hazard
			b.lathe(32, [2]float64{0.6, -0.04}, [2]float64{0.67, -0.04}, [2]float64{0.67, 0.04}, [2]float64{0.6, 0.04}, [2]float64{0.6, -0.04})
			b.round(n, func(int) {
				b.mat = hazard
				b.taper(0, 0, 0.46, 0.09, 0.07, 0.32, 0.8, 1, 0)
				b.mat = gunmetal
				b.taper(0, -0.02, 0.73, 0.2, 0.2, 0.15, 0.8, 0.7, -0.02)
				if b.some() {
					b.mat = steel
					b.box(0.08, -0.13, 0.75, 0.04, 0.05, 0.14)
				}
			})
		})
	})
	// The upper head.
	b.in(Rotor1, func() {
		b.at(0, 1.64, 0, func() {
			b.mat = dark
			b.lathe(22, [2]float64{0.2, -0.09}, [2]float64{0.27, -0.07}, [2]float64{0.27, 0.07}, [2]float64{0.2, 0.09})
			b.round(4, func(int) {
				b.mat = hazard
				b.taper(0, 0, 0.36, 0.1, 0.1, 0.26, 0.8, 0.95, 0)
				if b.some() {
					b.mat = gunmetal
					b.taper(0, -0.02, 0.5, 0.15, 0.15, 0.09, 0.8, 0.7, 0)
				}
			})
		})
	})
	return b.finish(aoRays(lod), 0.5)
}

// AdvGenerator is the advanced energy plant: a fusion core as wide as a tank
// held between four claws, a coil ring around it, and solar petals below.
func AdvGenerator(lod int) *Model {
	b := newBuilder(lod, 0.0105)
	b.maxLen = 0.24
	b.group = Body
	b.slabFoot(1.92, 1.92)
	b.mat = dark
	b.box(0, 0.1, 0, 1.76, 0.08, 1.76)
	b.mat = armor
	b.plan(0.13, 0.3, 0.9, 0, 0, sym([2]float64{0.3, 0.72}, [2]float64{0.72, 0.3}, [2]float64{0.72, -0.3}, [2]float64{0.3, -0.72})...)
	b.mat = paint
	b.at(0, 0.28, 0, func() {
		b.lathe(32, [2]float64{0.54, 0}, [2]float64{0.54, 0.1}, [2]float64{0.42, 0.2}, [2]float64{0.38, 0.44}, [2]float64{0.46, 0.54}, [2]float64{0.46, 0.64}, [2]float64{0.34, 0.68}, [2]float64{0, 0.6})
		if b.some() {
			b.mat = glow
			for i := range 3 {
				b.band(32, 0.4, 0.26+float64(i)*0.07, 0.026, 0.008)
			}
		}
	})
	// The core.
	b.at(0, 1.28, 0, func() {
		b.mat = Mat{Col: [3]uint8{120, 226, 255}, Rough: 0.3, Emit: 1.9}
		b.ball(30, 0.4)
		if b.some() { // two bands hold it, crossing at the top
			b.mat = dark
			for _, a := range []float64{0, 90} {
				b.with(rotY(a).mul(rotX(90)), func() {
					b.at(0, -0.022, 0, func() {
						b.lathe(36, [2]float64{0.392, 0}, [2]float64{0.418, 0}, [2]float64{0.418, 0.044}, [2]float64{0.392, 0.044}, [2]float64{0.392, 0})
					})
				})
			}
		}
		b.mat = gunmetal // the coil ring
		b.at(0, -0.06, 0, func() {
			b.lathe(36, [2]float64{0.47, 0}, [2]float64{0.56, 0}, [2]float64{0.58, 0.03}, [2]float64{0.58, 0.09}, [2]float64{0.56, 0.12}, [2]float64{0.47, 0.12}, [2]float64{0.47, 0})
		})
		if b.some() {
			b.mat = copper
			n := 16
			if !b.fine() {
				n = 8
			}
			b.round(n, func(int) { b.box(0, 0, 0.527, 0.075, 0.145, 0.125) })
		}
	})
	b.round(4, func(int) {
		b.with(rotY(45), func() { // claws
			b.mat = paint
			b.slab(-0.11, 0.11, [2]float64{0.62, 0.12}, [2]float64{1.1, 0.12}, [2]float64{1.08, 0.42}, [2]float64{0.84, 1.14}, [2]float64{0.66, 1.14})
			b.slab(-0.095, 0.095, [2]float64{0.64, 1.1}, [2]float64{0.84, 1.1}, [2]float64{0.77, 1.5}, [2]float64{0.6, 1.5})
			b.mat = paintDark
			b.slab(-0.08, 0.08, [2]float64{0.59, 1.47}, [2]float64{0.77, 1.49}, [2]float64{0.52, 1.88}, [2]float64{0.3, 1.94}, [2]float64{0.28, 1.8})
			if b.some() {
				b.mat = armor
				b.slab(-0.14, 0.14, [2]float64{0.84, 0.1}, [2]float64{1.14, 0.1}, [2]float64{1.12, 0.36}, [2]float64{0.9, 0.36})
				b.box(0, 1.12, 0.745, 0.26, 0.07, 0.24)
				b.mat = glow
				b.with(move(V(0, 0.79, 0.962)).mul(rotX(-18.4)), func() { b.box(0, 0, 0, 0.08, 0.46, 0.014) })
				b.with(move(V(0, 1.69, 0.65)).mul(rotX(-32.7)), func() { b.box(0, 0, 0, 0.05, 0.3, 0.014) })
				b.mat = gunmetal // the points that hold the field
				b.with(move(V(0, 1.79, 0.38)).mul(rotX(218)), func() {
					b.lathe(14, [2]float64{0.07, -0.02}, [2]float64{0.07, 0.05}, [2]float64{0.035, 0.12}, [2]float64{0, 0.12})
					b.mat = glow
					b.at(0, 0.12, 0, func() { b.ball(10, 0.032) })
				})
				b.bolts(0, 0.36, 1.0, 0.2, 0.14, 0.013)
			}
		})
		// Petals.
		b.mat = gunmetal
		b.rod(10, 0.035, V(0, 0.2, 0.66), V(0, 0.48, 0.84))
		b.with(move(V(0, 0.53, 0.85)).mul(rotX(-42)), func() {
			b.mat = armor
			b.box(0, 0, 0, 0.78, 0.035, 0.66)
			b.mat = solar
			if !b.some() {
				b.box(0, 0.022, 0, 0.72, 0.012, 0.6)
				return
			}
			for i := range 4 {
				for k := range 3 {
					b.box(-0.27+float64(i)*0.18, 0.022, -0.2+float64(k)*0.2, 0.168, 0.012, 0.186)
				}
			}
			b.mat = paint
			b.both(func() { b.box(0.4, 0, 0, 0.035, 0.065, 0.66) })
			b.box(0, 0, 0.345, 0.8, 0.065, 0.035)
		})
		if b.some() {
			b.mat = copper
			for _, x := range []float64{-0.2, 0.2} {
				b.pipe(10, 0.026, V(x, 0.14, 0.86), V(x, 0.34, 0.66), V(x, 0.36, 0.42))
			}
			b.stripes(0, 0.142, 0.83, 0.5, 0.012, 0.05, 6)
		}
	})
	return b.finish(aoRays(lod), 0.5)
}
