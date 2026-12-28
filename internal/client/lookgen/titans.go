package lookgen

import "math"

// The titans: three machines many times the size of anything else, built one
// at a time. They wear the army's paint and its glow, but their fittings are
// small for their size (rows of cabin lights, railings, ladders, hatches), so
// that they look as big as they are.

// sharp runs f without chamfers: for things as thin as a coat of paint.
func (b *builder) sharp(f func()) {
	old := b.plain
	b.plain = true
	f()
	b.plain = old
}

// small is sharp from LOD1 on: for the many fittings that are a few pixels
// wide by then.
func (b *builder) small(f func()) {
	if b.fine() {
		f()
	} else {
		b.sharp(f)
	}
}

// ports is a row of n small lit windows along X, facing +Z, step apart. From
// further off it is one strip of light.
func (b *builder) ports(n int, step, w, h float64) {
	if !b.some() {
		return
	}
	old := b.mat
	b.mat = glowWarm
	if b.fine() {
		b.mat = black
		b.box(0, 0, 0, step*float64(n)+w*0.4, h*2, 0.006)
		b.mat = glowWarm
		b.sharp(func() {
			for i := range n {
				b.box((float64(i)-float64(n-1)/2)*step, 0, 0.003, w, h, 0.006)
			}
		})
	} else {
		b.small(func() { b.box(0, 0, 0.003, step*float64(n)-step+w, h*0.7, 0.006) })
	}
	b.mat = old
}

// plate is an armor plate w wide and h high facing +Z, t thick, bolted at the
// corners.
func (b *builder) plate(w, h, t float64) {
	b.ahead(0, 0, 0, func() {
		b.small(func() { b.taper(0, t/2, 0, w, t, h, 1-t*0.9/w, 1-t*0.9/h, 0) })
		b.bolts(0, t, 0, w-t-0.055, h-t-0.055, 0.008)
	})
}

// seam is a line of light w by h facing +Z, set in a dark frame.
func (b *builder) seam(w, h float64, m Mat) {
	old := b.mat
	b.small(func() {
		if b.some() {
			b.mat = black
			b.box(0, 0, 0, w+0.022, h+0.022, 0.012)
		}
		b.mat = m
		b.box(0, 0, 0.005, w, h, 0.014)
	})
	b.mat = old
}

// hazards is stripes, of which only the yellow ones are left at LOD1.
func (b *builder) hazards(x, y, z, w, h, t float64, n int) {
	if b.fine() {
		b.sharp(func() { b.stripes(x, y, z, w, h, t, n) })
	} else if b.some() {
		old := b.mat
		b.mat = hazard
		b.small(func() { b.box(x, y, z, w, h*0.7, t) })
		b.mat = old
	}
}

// louvre is vent, plain from LOD1 on.
func (b *builder) louvre(x, y, z, w, d float64) { b.small(func() { b.vent(x, y, z, w, d) }) }

// ring is band, a bare strip of light from LOD1 on.
func (b *builder) ring(n int, r, y, h, t float64) {
	if b.fine() {
		b.band(n, r, y, h, t)
		return
	}
	b.lathe(n, [2]float64{r + t, y}, [2]float64{r + t, y + h})
}

// cell is an energy cell standing on +Y: radius r, length l, with n rings of
// light.
func (b *builder) cell(r, l float64, n int) {
	old := b.mat
	b.mat = gunmetal
	if !b.some() {
		b.lathe(24, [2]float64{r, 0}, [2]float64{r, l * 0.25})
		b.lathe(24, [2]float64{r, l * 0.75}, [2]float64{r * 0.9, l}, [2]float64{0, l})
		b.mat = glow
		b.lathe(24, [2]float64{r, l * 0.25}, [2]float64{r, l * 0.75})
		b.mat = old
		return
	}
	b.lathe(20, [2]float64{0, 0}, [2]float64{r * 0.8, 0}, [2]float64{r, r * 0.25}, [2]float64{r, l - r*0.5}, [2]float64{r * 0.72, l}, [2]float64{0, l})
	b.mat = glow
	for i := range n {
		b.ring(20, r, l*(0.2+0.6*(float64(i)+0.5)/float64(n))-l*0.03, l*0.06, r*0.05)
	}
	if b.fine() {
		b.mat = dark
		b.at(0, l, 0, func() { b.disc(12, r*0.4, r*0.18) })
	}
	b.mat = old
}

// chimney is stack, plain from afar.
func (b *builder) chimney(x, y, z, r, h float64) {
	if b.some() {
		b.stack(x, y, z, r, h)
		return
	}
	b.mat = gunmetal
	b.at(x, y, z, func() {
		b.lathe(20, [2]float64{r * 1.2, 0}, [2]float64{r * 1.2, h}, [2]float64{0, h * 0.8})
		b.exhaustAt(0, h*1.05, 0)
	})
}

// side runs f with +Z pointing out to the right (+X) from (x, y, z), and +X
// pointing back.
func (b *builder) side(x, y, z float64, f func()) { b.with(move(V(x, y, z)).mul(rotY(90)), f) }

// Colossus is the bot titan: a fortress on two legs, each as thick as a house
// and ending in a foot like a drop hammer. It carries no gun: it walks up and
// stamps.
func Colossus(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.19
	b.wear = 0.013
	b.legs(b.colossusLeg)

	b.group = Body
	// Pelvis, slung between the hip drums.
	b.mat = dark
	b.slab(-0.35, 0.35, [2]float64{-0.3, 1.24}, [2]float64{0.26, 1.2}, [2]float64{0.36, 1.36}, [2]float64{0.3, 1.58}, [2]float64{-0.34, 1.58})
	b.mat = paint
	b.slab(-0.19, 0.19, [2]float64{0.2, 1.1}, [2]float64{0.34, 1.12}, [2]float64{0.45, 1.36}, [2]float64{0.4, 1.52}, [2]float64{0.22, 1.52})
	// Torso: a prow of armor over a dark waist.
	if b.some() {
		b.mat = gunmetal
		b.at(0, 1.54, 0, func() {
			b.lathe(32, [2]float64{0.4, 0}, [2]float64{0.4, 0.05}, [2]float64{0.36, 0.08}, [2]float64{0.36, 0.16}, [2]float64{0, 0.16})
		})
	}
	b.mat = dark
	b.frustum(1.6, sym([2]float64{0.26, 0.42}, [2]float64{0.42, 0.26}, [2]float64{0.42, -0.42}), 1.74, sym([2]float64{0.33, 0.55}, [2]float64{0.52, 0.36}, [2]float64{0.52, -0.5}))
	b.mat = paint
	b.frustum(1.74, sym([2]float64{0.33, 0.6}, [2]float64{0.55, 0.38}, [2]float64{0.55, -0.52}), 1.94, sym([2]float64{0.31, 0.58}, [2]float64{0.53, 0.36}, [2]float64{0.53, -0.5}))
	b.frustum(1.94, sym([2]float64{0.31, 0.58}, [2]float64{0.53, 0.36}, [2]float64{0.53, -0.5}), 2.12, sym([2]float64{0.21, 0.36}, [2]float64{0.4, 0.17}, [2]float64{0.4, -0.42}))
	// Shoulders: a block over each hip, wider than the legs beneath.
	b.both(func() {
		b.mat = gunmetal
		b.cylX(22, 0.6, 1.8, -0.04, 0.17, 0.4)
		b.at(0.81, 1.79, -0.04, func() {
			b.with(rotZ(-7), func() {
				b.mat = paintDark
				b.frustum(-0.12, sym([2]float64{0.15, 0.4}, [2]float64{0.24, 0.31}, [2]float64{0.24, -0.31}, [2]float64{0.15, -0.4}), 0.02, sym([2]float64{0.17, 0.45}, [2]float64{0.265, 0.355}, [2]float64{0.265, -0.355}, [2]float64{0.17, -0.45}))
				b.mat = paint
				b.frustum(0.02, sym([2]float64{0.17, 0.45}, [2]float64{0.265, 0.355}, [2]float64{0.265, -0.355}, [2]float64{0.17, -0.45}), 0.27, sym([2]float64{0.12, 0.33}, [2]float64{0.19, 0.26}, [2]float64{0.19, -0.26}, [2]float64{0.12, -0.33}))
				b.colossusShoulder()
			})
		})
	})
	b.colossusTorso()
	// Head, small and low: the cabin.
	b.mat = paintDark
	b.plan(2.08, 2.26, 0.8, 0, 0.16, sym([2]float64{0.09, 0.46}, [2]float64{0.17, 0.34}, [2]float64{0.17, 0.08}, [2]float64{0.1, 0})...)
	b.mat = glow
	b.plan(2.14, 2.175, 1, 0, 0.16, sym([2]float64{0.089, 0.452}, [2]float64{0.166, 0.336}, [2]float64{0.16, 0.2})...)
	// Back: the power plant that lifts those feet.
	b.mat = dark
	b.taper(0, 1.86, -0.62, 0.78, 0.5, 0.32, 0.9, 0.75, 0.03)
	b.both(func() {
		for i := range 2 {
			x := 0.13 + 0.2*float64(i)
			if !b.some() {
				if i == 1 {
					break
				}
				x = 0.23
			}
			b.at(x, 1.66, -0.8, func() { b.cell(0.085, 0.42, 4) })
		}
		b.chimney(0.3, 2.06, -0.58, 0.07, 0.36)
	})
	return b.unworn().finish(aoRays(lod), 0.5)
}

// colossusLeg is the right leg of a Colossus.
func (b *builder) colossusLeg(leg, shin Group) {
	const x, hip, knee, kneeZ, foot = 0.56, 1.42, 0.86, 0.17, 0.05
	b.in(leg, func() {
		b.mat = gunmetal
		b.cylX(28, x, hip, 0, 0.27, 0.42)
		b.with(move(V(x+0.21, hip, 0)).mul(rotZ(-90)), func() { // the bearing's cover, outside
			if b.some() {
				b.mat = paint
				b.lathe(28, [2]float64{0.24, 0}, [2]float64{0.24, 0.03}, [2]float64{0.17, 0.07}, [2]float64{0, 0.07})
				b.mat = glow
				b.at(0, 0.055, 0, func() {
					b.lathe(28, [2]float64{0.145, 0}, [2]float64{0.145, 0.022}, [2]float64{0.11, 0.022}, [2]float64{0.11, 0})
				})
				b.mat = steel
				b.at(0, 0.06, 0, func() { b.disc(18, 0.08, 0.04) })
				b.round(10, func(int) { b.bolt(0.2, 0.045, 0, 0.013) })
			}
		})
		ang := math.Atan2(kneeZ, hip-knee) * 180 / math.Pi
		l := math.Hypot(kneeZ, hip-knee)
		b.with(move(V(x, hip, 0)).mul(rotX(-ang)), func() {
			b.mat = dark
			b.box(0, -l*0.5, -0.02, 0.32, l, 0.34)
			b.mat = paint
			b.slab(-0.215, 0.215, [2]float64{-0.12, -l * 0.8}, [2]float64{0.18, -l * 0.86}, [2]float64{0.27, -l * 0.66}, [2]float64{0.3, -l * 0.24}, [2]float64{0.2, -l * 0.1}, [2]float64{-0.12, -l * 0.18})
			if !b.some() {
				return
			}
			b.mat = armor
			b.with(move(V(0, -l*0.45, 0.283)).mul(rotX(4)), func() { b.plate(0.3, 0.2, 0.035) })
			b.mat = paintDark
			b.side(0.21, -l*0.47, 0.07, func() {
				b.plate(0.24, 0.24, 0.03)
				b.at(0, 0.03, 0.03, func() { b.seam(0.13, 0.02, glow) })
			})
			for _, s := range []float64{-0.12, 0.12} { // the rams that lift the leg
				b.ram(0.05, V(s, -0.06, -0.27), V(s, -l+0.02, -0.23))
			}
			if b.fine() {
				b.mat = copper
				b.pipe(8, 0.014, V(0, -0.1, -0.2), V(0, -0.2, -0.26), V(0, -l+0.05, -0.2))
			}
		})
	})
	b.pivot[shin] = b.xf.at(V(x, knee, kneeZ))
	b.in(shin, func() {
		b.mat = gunmetal
		b.cylX(24, x, knee, kneeZ, 0.19, 0.48)
		if b.some() {
			b.mat = steel
			b.cylX(18, x, knee, kneeZ, 0.09, 0.53)
			b.mat = dark
			b.cylX(18, x, knee, kneeZ, 0.13, 0.5)
		}
		// Kneecap.
		b.with(move(V(x, knee+0.02, kneeZ+0.17)).mul(rotX(-6)), func() {
			b.mat = paint
			b.ahead(0, 0, 0, func() {
				b.plan(0, 0.08, 0.74, 0, 0, [2]float64{-0.12, -0.21}, [2]float64{0.12, -0.21}, [2]float64{0.21, -0.08}, [2]float64{0.16, 0.16}, [2]float64{-0.16, 0.16}, [2]float64{-0.21, -0.08})
			})
			if b.some() {
				b.at(0, 0.02, 0.078, func() { b.seam(0.15, 0.022, glow) })
			}
		})
		// Shin: a bell of armor, widening down to the foot.
		const ankle, az = 0.34, -0.02
		ang := math.Atan2(kneeZ-az, knee-ankle) * 180 / math.Pi
		l := math.Hypot(kneeZ-az, knee-ankle)
		b.with(move(V(x, knee, kneeZ)).mul(rotX(ang)), func() {
			if b.some() {
				b.mat = dark
				b.box(0, -l*0.5, 0, 0.3, l, 0.3)
			}
			b.mat = armor
			b.taper(0, -l*0.6, 0.0, 0.5, l*0.62, 0.52, 0.72, 0.72, 0.01)
			if !b.some() {
				return
			}
			b.with(move(V(0, -l*0.62, 0.225)).mul(rotX(-13)), func() {
				b.mat = paint
				b.plate(0.33, l*0.52, 0.045)
				b.mat = paintDark
				b.at(0, -0.02, 0.045, func() { b.plate(0.13, l*0.36, 0.025) })
			})
			b.side(0.213, -l*0.6, 0.01, func() {
				b.with(rotX(-12), func() {
					b.mat = paint
					b.plate(0.3, l*0.46, 0.035)
					b.at(0, 0.05, 0.036, func() { b.ports(6, 0.034, 0.016, 0.014) })
					b.hazards(0, -0.065, 0.037, 0.24, 0.035, 0.01, 8)
				})
			})
			b.side(0.215, -l*0.6, 0.01, func() { b.ladder(0.17, -0.18, 0.13, 0.03, 0.04) })
			for _, s := range []float64{-0.13, 0.13} { // hammer rams, behind
				b.ram(0.062, V(s, -0.02, -0.21), V(s, -l*0.97, -0.24))
				b.mat = hazard
				b.with(move(V(s, -l*0.42, -0.226)).mul(rotX(3)), func() { b.disc(14, 0.068, 0.03) })
			}
		})
		// The foot: an anvil with claws, a line of light all around where
		// the strike is let go.
		if b.some() {
			b.mat = gunmetal
			b.cylX(20, x, ankle, az, 0.15, 0.42)
		}
		out := func(w, z0, z1 float64) [][2]float64 {
			c := w * 0.42
			return [][2]float64{{x - w + c, z1}, {x + w - c, z1}, {x + w, z1 - c}, {x + w, z0 + c}, {x + w - c, z0}, {x - w + c, z0}, {x - w, z0 + c}, {x - w, z1 - c}}
		}
		b.mat = dark
		b.plan(0, 0.085, 1, x, foot, out(0.36, foot-0.56, foot+0.54)...)
		b.mat = glow
		b.plan(0.08, 0.115, 1, x, foot, out(0.342, foot-0.542, foot+0.522)...)
		b.mat = paint
		low := 0.11
		if b.some() {
			b.plan(0.11, 0.19, 1, x, foot, out(0.36, foot-0.56, foot+0.54)...)
			low = 0.19
		}
		b.plan(low, 0.35, 0.64, x, foot-0.05, out(0.352, foot-0.55, foot+0.53)...)
		// Claws ahead and one at the heel.
		claw := func(cx, cz, turn, w float64) {
			b.with(move(V(x+cx, 0, foot+cz)).mul(rotY(turn)), func() {
				b.mat = armor
				b.slab(-w/2, w/2, [2]float64{-0.12, 0}, [2]float64{0.17, 0}, [2]float64{0.17, 0.05}, [2]float64{0.06, 0.21}, [2]float64{-0.12, 0.25})
				if b.some() {
					b.mat = hazard
					b.with(move(V(0, 0.13, 0.118)).mul(rotX(-34)), func() { b.box(0, 0, 0, w*0.72, 0.05, 0.016) })
					b.mat = steel
					b.small(func() { b.taper(0, 0.026, 0.16, w*1.04, 0.05, 0.05, 1, 0.7, -0.008) })
				}
			})
		}
		if b.some() {
			claw(-0.215, 0.48, -14, 0.165)
			claw(0, 0.54, 0, 0.185)
			claw(0.215, 0.48, 14, 0.165)
		} else {
			claw(0, 0.52, 0, 0.55)
		}
		claw(0, -0.52, 180, 0.24)
		if !b.some() {
			return
		}
		for _, s := range []float64{-1, 1} { // springs from the shin to the toes
			b.ram(0.034, V(x+s*0.12, 0.52, 0.17), V(x+s*0.18, 0.27, 0.42))
		}
		b.both1(func(s float64) {
			b.with(move(V(x+s*0.36, 0.15, foot)).mul(rotY(s*90)), func() {
				b.mat = armor
				b.plate(0.5, 0.075, 0.022)
			})
		})
		for _, s := range []float64{-1, 1} { // louvres in the instep
			b.with(move(V(x+s*0.291, 0.272, foot-0.05)).mul(rotZ(-s*51.6)), func() {
				b.mat = black
				b.box(0, 0, 0, 0.09, 0.012, 0.3)
				b.mat = gunmetal
				if !b.fine() {
					return
				}
				for i := range 7 {
					b.box(0, 0.006, -0.126+0.042*float64(i), 0.085, 0.012, 0.016)
				}
			})
		}
		if b.fine() {
			b.mat = steel
			for _, s := range []float64{-1, 1} {
				for _, z := range []float64{-0.34, 0.34} {
					b.bolt(x+s*0.2, 0.32, foot-0.05+z*0.8, 0.014)
				}
			}
		}
	})
}

// both1 runs f for the right (1) and the left (-1) of something that is not
// in the model's middle.
func (b *builder) both1(f func(s float64)) { f(1); f(-1) }

// colossusShoulder is what lies on a shoulder block, whose middle is the
// origin.
func (b *builder) colossusShoulder() {
	if !b.some() {
		return
	}
	b.mat = armor // roof plate
	b.plan(0.265, 0.3, 0.92, 0, 0, sym([2]float64{0.1, 0.27}, [2]float64{0.155, 0.21}, [2]float64{0.155, -0.21}, [2]float64{0.1, -0.27})...)
	b.louvre(0, 0.303, -0.1, 0.17, 0.17)
	b.hazards(0, 0.3, 0.06, 0.2, 0.012, 0.045, 8)
	b.mat = dark
	b.at(0, 0.298, 0.15, func() {
		b.lathe(18, [2]float64{0.06, 0}, [2]float64{0.06, 0.018}, [2]float64{0.048, 0.026}, [2]float64{0, 0.028})
	})
	b.side(0.228, 0.145, 0, func() {
		b.with(rotX(-16.7), func() {
			b.mat = paintDark
			b.plate(0.42, 0.15, 0.03)
			b.at(0, 0.0, 0.031, func() { b.seam(0.3, 0.026, glow) })
		})
	})
	b.with(move(V(0, 0.145, 0.39)).mul(rotX(-25.6)), func() {
		b.mat = armor
		b.plate(0.2, 0.17, 0.025)
		b.at(0, 0.034, 0.025, func() { b.seam(0.12, 0.022, glowWarm) })
		b.hazards(0, -0.03, 0.026, 0.13, 0.025, 0.008, 6)
	})
	b.with(move(V(0, 0.145, -0.39)).mul(rotY(180)).mul(rotX(-25.6)), func() {
		b.mat = paintDark
		b.plate(0.2, 0.17, 0.025)
		b.mat = glowRed
		b.box(0, 0.03, 0.026, 0.08, 0.016, 0.01)
	})
	b.with(move(V(-0.185, 0.145, 0.36)).mul(rotY(-43)).mul(rotX(-20)), func() { // cabin windows on the corner
		b.ports(2, 0.03, 0.016, 0.014)
	})
	b.side(0.253, -0.05, 0, func() { b.with(rotX(10), func() { b.ports(12, 0.042, 0.02, 0.016) }) })
	// Counterweights under the block, outside the hip.
	b.mat = gunmetal
	for _, z := range []float64{-0.27, 0.27} {
		b.at(0.02, -0.34, z, func() {
			b.lathe(18, [2]float64{0, 0}, [2]float64{0.05, 0}, [2]float64{0.07, 0.03}, [2]float64{0.07, 0.24})
			b.mat = hazard
			b.band(18, 0.07, 0.1, 0.03, 0.004)
			b.mat = gunmetal
		})
	}
	b.rail(0.045, V(0.13, 0.27, 0.24), V(0.17, 0.27, 0.19), V(0.17, 0.27, -0.19), V(0.13, 0.27, -0.24))
	b.whip(0.1, 0.29, -0.24, 0.3)
}

// colossusTorso is the detail on a Colossus's trunk.
func (b *builder) colossusTorso() {
	if !b.some() {
		return
	}
	b.with(move(V(0, 1.44, 0.425)).mul(rotX(-17.4)), func() { // the belt
		b.mat = armor
		b.plate(0.33, 0.12, 0.02)
		b.hazards(0, 0.025, 0.02, 0.24, 0.03, 0.008, 8)
	})
	b.with(move(V(0, 1.24, 0.395)).mul(rotX(24.6)), func() {
		b.mat = paintDark
		b.plate(0.28, 0.19, 0.022)
		b.at(0, 0, 0.022, func() { b.seam(0.04, 0.12, glow) })
	})
	b.both(func() {
		// Breastplates, leaning apart over the light between them.
		b.with(move(V(0.165, 1.845, 0.585)).mul(rotX(-5)), func() {
			b.mat = paint
			b.plate(0.25, 0.19, 0.05)
			b.mat = paintDark
			b.at(0.02, -0.01, 0.05, func() { b.plate(0.15, 0.1, 0.02) })
		})
		b.with(move(V(0.43, 1.84, 0.48)).mul(rotY(45)).mul(rotX(-5)), func() {
			b.mat = armor
			b.plate(0.24, 0.17, 0.035)
			b.at(0, 0.035, 0.036, func() { b.ports(5, 0.036, 0.018, 0.014) })
			b.hazards(0, -0.045, 0.036, 0.18, 0.026, 0.01, 6)
		})
		b.with(move(V(0.12, 2.03, 0.475)).mul(rotX(-50.7)), func() {
			b.mat = armor
			b.plate(0.17, 0.2, 0.025)
		})
		b.with(move(V(0.39, 2.03, 0.36)).mul(rotY(45)).mul(rotX(-46)), func() {
			b.mat = paintDark
			b.plate(0.15, 0.17, 0.022)
		})
		b.with(move(V(0.466, 2.03, -0.12)).mul(rotY(90)).mul(rotX(-36)), func() {
			b.mat = paint
			b.plate(0.42, 0.15, 0.03)
			b.at(0, 0.0, 0.031, func() { b.ports(9, 0.036, 0.018, 0.014) })
		})
		b.lamp(0.23, 1.675, 0.5, 0.026, glowWarm)
		b.lamp(0.15, 1.675, 0.5, 0.026, glowWarm)
		b.mat = armor // ribs down the waist
		for i := range 3 {
			b.box(0.2, 1.6+0.045*float64(i), 0.42+0.045*float64(i), 0.14, 0.022, 0.05)
		}
		// Roof: hatches, vents, railings.
		b.louvre(0.27, 2.122, -0.14, 0.2, 0.2)
		b.mat = armor
		b.box(0.27, 2.12, -0.32, 0.2, 0.02, 0.1)
		b.rail(0.05, V(0.385, 2.12, 0.13), V(0.385, 2.12, -0.4), V(0.12, 2.12, -0.4))
		b.mat = steel
		for i := range 5 {
			b.bolt(0.355, 2.12, 0.08-0.1*float64(i), 0.01)
		}
		// Feed lines from the power plant to the hips.
		b.mat = copper
		b.pipe(10, 0.026, V(0.3, 1.66, -0.68), V(0.36, 1.5, -0.62), V(0.4, 1.42, -0.32))
		b.mat = rubber
		b.pipe(10, 0.02, V(0.2, 1.64, -0.7), V(0.22, 1.42, -0.58), V(0.22, 1.36, -0.3))
	})
	b.with(move(V(0, 1.85, 0.6)).mul(rotX(-5)), func() { b.seam(0.034, 0.17, glow) })
	b.hazards(0, 2.122, -0.02, 0.26, 0.014, 0.05, 8)
	b.mat = armor
	b.at(0, 2.115, -0.2, func() {
		b.lathe(24, [2]float64{0.11, 0}, [2]float64{0.11, 0.025}, [2]float64{0.09, 0.04}, [2]float64{0, 0.045})
	})
	b.mat = gunmetal // a mast behind the head
	b.rod(8, 0.014, V(-0.08, 2.11, -0.33), V(-0.08, 2.42, -0.35))
	b.with(move(V(-0.08, 2.38, -0.345)).mul(rotY(20)).mul(rotX(75)), func() { b.dish(0.075) })
	b.mat = glowRed
	b.at(-0.08, 2.43, -0.35, func() { b.ball(8, 0.018) })
	b.whip(0.1, 2.11, -0.34, 0.32)
	b.mat = armor // brow over the visor
	b.with(move(V(0, 2.225, 0.36)).mul(rotX(14)), func() { b.box(0, 0, 0, 0.2, 0.025, 0.16) })
	b.ladder(0, 1.62, 2.1, -0.83, 0.05)
	b.louvre(0, 2.112, -0.6, 0.3, 0.14)
}

// Behemoth is the vehicle titan: a battleship on land. Four track units carry
// a flared hull with a deck, a bow and a wheelhouse, and on it stands one
// turret as broad as the hull, with four long guns abreast.
func Behemoth(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.27
	b.wear = 0.013
	const cy, tr = 0.215, 0.195
	b.tracks(trackSpec{x: 0.81, w: 0.32, z0: 0.34, z1: 0.86, cy: cy, r: tr, wheels: 2, wheelR: 0.1})
	b.tracks(trackSpec{x: 0.81, w: 0.32, z0: -0.86, z1: -0.34, cy: cy, r: tr, wheels: 2, wheelR: 0.1})

	b.group = Body
	// Hull: narrow at the keel, flaring to the deck.
	keel := sym([2]float64{0.09, 0.93}, [2]float64{0.46, 0.44}, [2]float64{0.46, -0.76}, [2]float64{0.36, -0.86})
	rim := sym([2]float64{0.1125, 1.1625}, [2]float64{0.575, 0.55}, [2]float64{0.575, -0.95}, [2]float64{0.45, -1.075})
	b.mat = paintDark
	b.plan(0.2, 0.62, 1.25, 0, 0, keel...)
	b.mat = paint
	b.plan(0.62, 0.72, 0.97, 0, 0, rim...)
	b.both(func() {
		for _, s := range []float64{1, -1} { // over each track unit: a casemate of armor
			b.pod(s)
		}
	})
	b.behemothDeck()

	b.group = Turret
	b.at(0, 0, -1.0/6, b.behemothTurret)
	b.group = Barrel
	b.at(0, 0, -1.0/6, func() {
		b.mat = dark
		b.taper(0, 0.985, 0.56, 1.08, 0.2, 0.16, 0.96, 0.8, 0)
		b.both(func() {
			b.mat = paintDark // a cradle for each pair
			b.slab(0.075, 0.51, [2]float64{0.5, 0.885}, [2]float64{0.74, 0.9}, [2]float64{0.8, 0.95}, [2]float64{0.78, 1.06}, [2]float64{0.56, 1.115}, [2]float64{0.46, 1.115})
			if b.some() {
				b.mat = armor
				b.with(move(V(0.293, 1.09, 0.67)).mul(rotX(14)), func() { b.box(0, 0.008, 0, 0.3, 0.022, 0.18) })
				b.side(0.512, 0.99, 0.63, func() {
					b.mat = paint
					b.plate(0.22, 0.12, 0.022)
				})
				b.hazards(0.293, 1.075, 0.762, 0.36, 0.022, 0.03, 12)
				b.ram(0.026, V(0.293, 0.86, 0.5), V(0.293, 0.915, 0.86))
			}
			for _, x := range []float64{1.0 / 6, 0.42} {
				b.ahead(x, 1, 0.72, func() { b.bigGun(0.05, 0.86) })
			}
			b.mat = armor // the clamp that holds the pair in line
			if b.some() {
				b.taper(0.293, 1, 1.12, 0.4, 0.07, 0.06, 0.95, 0.85, 0)
			}
		})
	})
	return b.unworn().finish(aoRays(lod), 0.5)
}

// bigGun is a battleship's gun along +Y, bore radius r, length l.
func (b *builder) bigGun(r, l float64) {
	if b.fine() {
		b.gun(r, l, true)
		b.mat = black // cooling slots in the jacket
		b.round(8, func(int) { b.box(r*1.24, l*0.42, 0, r*0.1, l*0.05, r*0.24) })
		return
	}
	b.mat = gunmetal
	b.muzzleAt(0, l*1.02, 0)
	if !b.some() {
		b.lathe(24, [2]float64{r * 1.55, 0}, [2]float64{r * 1.1, l * 0.8}, [2]float64{r * 1.4, l}, [2]float64{0, l})
		return
	}
	b.lathe(20, [2]float64{r * 1.35, 0}, [2]float64{r * 1.25, l * 0.4}, [2]float64{r, l * 0.44}, [2]float64{r, l * 0.8})
	b.mat = dark
	b.lathe(20, [2]float64{r, l * 0.8}, [2]float64{r * 1.42, l * 0.82}, [2]float64{r * 1.42, l}, [2]float64{r * 0.72, l}, [2]float64{0, l * 0.93})
	b.mat = glow
	for i := range 3 {
		b.ring(20, r*1.3, l*(0.2+0.06*float64(i)), l*0.022, r*0.1)
	}
}

// pod is the armor over the right front (s 1) or rear (s -1) track unit.
func (b *builder) pod(s float64) {
	z := func(a float64) float64 { return s * a }
	b.mat = paint
	b.slab(0.55, 1.0, [2]float64{z(0.1), 0.44}, [2]float64{z(1.02), 0.44}, [2]float64{z(1.0), 0.5}, [2]float64{z(0.84), 0.63}, [2]float64{z(0.24), 0.66}, [2]float64{z(0.1), 0.56})
	b.mat = armor
	b.slab(0.63, 0.99, [2]float64{z(1.0), 0.43}, [2]float64{z(1.1), 0.27}, [2]float64{z(1.13), 0.3}, [2]float64{z(1.03), 0.49})
	if !b.some() {
		return
	}
	for i := range 2 { // skirts
		b.side(0.985, 0.4, z(0.37+0.45*float64(i)), func() {
			b.with(rotX(-4), func() {
				b.mat = paint
				if i == 1 {
					b.mat = paintDark
				}
				b.plate(0.42, 0.25, 0.04)
				if i == 0 {
					b.at(0, 0.05, 0.041, func() { b.ports(7, 0.04, 0.02, 0.016) })
					b.hazards(0, -0.075, 0.041, 0.34, 0.03, 0.01, 10)
				} else {
					b.at(0, 0.02, 0.041, func() { b.seam(0.24, 0.022, glow) })
				}
			})
		})
	}
	b.with(move(V(0.79, 0.565, z(0.925))).mul(rotY(90-90*s)).mul(rotX(-51)), func() { // front plate with lights
		b.mat = armor
		b.plate(0.3, 0.13, 0.022)
		if s > 0 {
			b.lamp(-0.06, 0, 0.018, 0.026, glowWarm)
			b.lamp(0.06, 0, 0.018, 0.026, glowWarm)
		} else {
			b.mat = glowRed
			b.box(0, 0.01, 0.022, 0.18, 0.022, 0.012)
		}
	})
	b.mat = armor
	b.with(move(V(0.79, 0.648, z(0.56))).mul(rotX(s*2.9)), func() {
		b.small(func() { b.taper(0, 0.012, 0, 0.34, 0.03, 0.44, 0.94, 0.95, 0) })
		b.louvre(-0.06, 0.028, z(0.1), 0.17, 0.17)
		if s > 0 {
			b.at(0.02, 0.026, -0.11, func() {
				b.lathe(22, [2]float64{0.08, 0}, [2]float64{0.08, 0.025}, [2]float64{0.064, 0.038}, [2]float64{0, 0.042})
			})
		} else {
			b.hazards(0, 0.03, 0.13, 0.28, 0.01, 0.045, 8)
		}
	})
	if s < 0 {
		b.stack(0.7, 0.62, -0.8, 0.042, 0.2)
		b.stack(0.84, 0.62, -0.8, 0.042, 0.2)
	}
	b.with(move(V(0.81, 0.375, z(1.082))).mul(rotY(90-90*s)).mul(rotX(23)), func() { // mudguard
		b.mat = paintDark
		b.at(0, 0.0, 0.006, func() { b.plate(0.28, 0.13, 0.022) })
		b.hazards(0, -0.0, 0.029, 0.2, 0.04, 0.008, 7)
	})
	b.rail(0.05, V(0.97, 0.655, z(0.25)), V(0.97, 0.645, z(0.5)), V(0.97, 0.635, z(0.78)))
}

// behemothDeck is what stands on and hangs from a Behemoth's hull.
func (b *builder) behemothDeck() {
	b.mat = gunmetal // the barbette
	b.at(0, 0.71, -1.0/6, func() {
		if !b.some() {
			return // hidden under the turret
		}
		b.lathe(40, [2]float64{0.58, 0}, [2]float64{0.58, 0.035}, [2]float64{0.52, 0.05}, [2]float64{0.52, 0.1})
		b.mat = glow
		b.band(40, 0.52, 0.055, 0.018, 0.012)
	})
	// Wheelhouse in the bow.
	b.mat = paint
	b.plan(0.7, 0.86, 0.84, 0, 0.74, sym([2]float64{0.1, 0.92}, [2]float64{0.24, 0.8}, [2]float64{0.24, 0.62})...)
	b.mat = glass
	b.plan(0.79, 0.825, 1, 0, 0.74, sym([2]float64{0.093, 0.899}, [2]float64{0.222, 0.788}, [2]float64{0.216, 0.66})...)
	// Ram on the bow.
	b.mat = armor
	b.slab(-0.075, 0.075, [2]float64{0.86, 0.2}, [2]float64{1.0, 0.18}, [2]float64{1.22, 0.4}, [2]float64{1.235, 0.66}, [2]float64{1.1, 0.68})
	if !b.some() {
		return
	}
	b.mat = glowWarm // light behind the wheelhouse's panes
	for i := range 5 {
		b.small(func() { b.box(-0.068+0.034*float64(i), 0.807, 0.9, 0.02, 0.016, 0.008) })
	}
	b.mat = armor
	b.box(0, 0.868, 0.75, 0.26, 0.018, 0.2)
	b.whip(0.08, 0.87, 0.7, 0.3)
	b.whip(-0.08, 0.87, 0.68, 0.22)
	b.mat = hazard // warning bands on the ram
	for i := range 3 {
		b.with(move(V(0, 0.45+0.075*float64(i), 1.193+0.004*float64(i))).mul(rotX(-3)), func() {
			b.small(func() { b.box(0, 0, 0, 0.158, 0.032, 0.07) })
		})
	}
	b.with(move(V(0, 0.29, 1.11)).mul(rotX(45)), func() { // a cutting edge below
		b.mat = steel
		b.small(func() { b.box(0, 0, 0, 0.05, 0.3, 0.05) })
	})
	b.both(func() {
		// Bow flank: anchor, chain pipe, portholes.
		b.with(move(V(0.32, 0.5, 0.79)).mul(rotY(52.9)).mul(rotX(23)), func() {
			b.mat = paint
			b.plate(0.42, 0.2, 0.03)
			b.at(0, 0.04, 0.031, func() { b.ports(9, 0.038, 0.018, 0.016) })
			if b.fine() {
				b.mat = gunmetal
				b.rod(8, 0.014, V(0.02, -0.01, 0.045), V(0.02, -0.12, 0.045))
				b.rod(8, 0.014, V(-0.035, -0.09, 0.045), V(0.02, -0.125, 0.045))
				b.rod(8, 0.014, V(0.075, -0.09, 0.045), V(0.02, -0.125, 0.045))
			}
		})
		// Amidships, between the track units: the engine room's side.
		b.side(0.52, 0.42, 0, func() {
			b.mat = gunmetal
			b.box(0, 0, 0, 0.2, 0.3, 0.12)
			b.mat = black
			b.box(0, 0.0, 0.062, 0.16, 0.26, 0.01)
			b.mat = glowBuild
			b.small(func() {
				for i := range 4 {
					b.box(0, -0.09+0.06*float64(i), 0.068, 0.13, 0.018, 0.01)
				}
			})
			b.ladder(0.13, -0.16, 0.24, 0.09, 0.045)
		})
		// Deck fittings.
		b.mat = deck
		b.box(0.42, 0.722, 0.34, 0.2, 0.012, 0.32)
		b.mat = armor
		b.taper(0.44, 0.745, 0.38, 0.1, 0.05, 0.18, 0.9, 0.95, 0)
		b.mat = gunmetal // bollards
		for _, z := range []float64{0.93, 0.99} {
			b.at(0.12, 0.715, z, func() {
				b.lathe(10, [2]float64{0.016, 0}, [2]float64{0.016, 0.03}, [2]float64{0.022, 0.034}, [2]float64{0, 0.044})
			})
		}
		b.louvre(0.2, 0.727, -0.9, 0.24, 0.2)
		b.mat = armor
		b.box(0.41, 0.724, -0.88, 0.1, 0.02, 0.16)
		b.rail(0.05, V(0.1, 0.72, 1.1), V(0.33, 0.72, 0.8), V(0.55, 0.72, 0.51), V(0.55, 0.72, 0.2))
		b.rail(0.05, V(0.545, 0.72, -0.72), V(0.545, 0.72, -0.9), V(0.43, 0.72, -1.03), V(0.06, 0.72, -1.03))
	})
	// Stern: two great louvres and a name board of light.
	b.with(move(V(0, 0.46, -1.01)).mul(rotY(180)).mul(rotX(27)), func() {
		b.mat = dark
		b.plate(0.62, 0.3, 0.03)
		b.both1(func(s float64) {
			b.mat = black
			b.box(s*0.15, -0.02, 0.032, 0.25, 0.2, 0.01)
			b.mat = furnace
			b.box(s*0.15, -0.02, 0.034, 0.22, 0.17, 0.01)
			b.mat = gunmetal
			b.small(func() {
				for i := range 5 {
					b.box(s*0.15, -0.09+0.036*float64(i), 0.042, 0.25, 0.016, 0.02)
				}
			})
		})
	})
	b.with(move(V(0, 0.67, -1.066)).mul(rotY(180)), func() { b.ports(14, 0.04, 0.02, 0.018) })
	b.hazards(0, 0.725, -0.76, 0.5, 0.01, 0.04, 14)
}

// behemothTurret is the turret without its guns, about its own pivot.
func (b *builder) behemothTurret() {
	b.mat = gunmetal
	if b.some() {
		b.at(0, 0.775, 0, func() {
			b.lathe(40, [2]float64{0.6, 0}, [2]float64{0.6, 0.025}, [2]float64{0.55, 0.045}, [2]float64{0, 0.045})
		})
	}
	b.mat = paint
	b.frustum(0.8, sym([2]float64{0.36, 0.56}, [2]float64{0.64, 0.22}, [2]float64{0.64, -0.36}, [2]float64{0.42, -0.62}), 0.99,
		sym([2]float64{0.36, 0.54}, [2]float64{0.62, 0.2243}, [2]float64{0.62, -0.35}, [2]float64{0.4, -0.61}))
	b.frustum(0.99, sym([2]float64{0.34, 0.5}, [2]float64{0.6, 0.1843}, [2]float64{0.6, -0.34}, [2]float64{0.38, -0.6}), 1.16,
		sym([2]float64{0.26, 0.26}, [2]float64{0.44, 0.0414}, [2]float64{0.44, -0.26}, [2]float64{0.28, -0.4491}))
	b.mat = paintDark // the bustle, where the shells wait
	b.taper(0, 0.96, -0.7, 0.76, 0.24, 0.24, 0.94, 0.85, 0.01)
	if b.some() {
		b.with(move(V(0, 0.96, -0.808)).mul(rotY(180)).mul(rotX(-6)), func() {
			b.mat = armor
			b.plate(0.56, 0.17, 0.03)
			b.both1(func(s float64) {
				b.at(s*0.13, 0, 0.03, func() {
					b.ahead(0, 0, 0, func() { b.louvre(0, 0.004, 0, 0.2, 0.11) })
				})
			})
		})
	}
	// Command tower: two decks of windows and a range finder across them.
	b.at(0, 0, -0.24, func() {
		b.mat = armor
		b.plan(1.15, 1.32, 0.88, 0, 0, sym([2]float64{0.1, 0.24}, [2]float64{0.22, 0.12}, [2]float64{0.22, -0.12}, [2]float64{0.12, -0.2})...)
		b.mat = paint
		b.plan(1.32, 1.45, 0.86, 0, 0, sym([2]float64{0.1, 0.23}, [2]float64{0.21, 0.12}, [2]float64{0.21, -0.12}, [2]float64{0.12, -0.19})...)
		b.mat = glow
		b.plan(1.345, 1.378, 1, 0, 0, sym([2]float64{0.099, 0.2305}, [2]float64{0.209, 0.1205}, [2]float64{0.207, 0.0})...)
		b.mat = gunmetal
		b.cylX(16, 0, 1.49, 0.02, 0.035, 0.78)
		if b.some() {
			b.both(func() {
				b.mat = paintDark
				b.box(0.36, 1.49, 0.02, 0.1, 0.1, 0.12)
				b.lamp(0.36, 1.49, 0.075, 0.03, glow)
			})
			b.mat = armor
			b.taper(0, 1.485, 0.0, 0.18, 0.11, 0.2, 0.85, 0.85, 0)
			b.mat = gunmetal
			b.rod(10, 0.018, V(0, 1.5, -0.06), V(0, 1.92, -0.08))
			b.rod(6, 0.008, V(-0.12, 1.74, -0.07), V(0.12, 1.74, -0.07))
			b.rod(6, 0.008, V(-0.08, 1.82, -0.075), V(0.08, 1.82, -0.075))
			b.mat = glowRed
			b.at(0, 1.935, -0.08, func() { b.ball(8, 0.02) })
			b.with(move(V(0, 1.63, 0.0)).mul(rotY(-24)).mul(rotX(72)), func() { b.dish(0.11) })
			b.at(0, 1.25, 0.222, func() { b.with(rotX(-8), func() { b.ports(4, 0.04, 0.02, 0.018) }) })
			b.both(func() {
				b.with(move(V(0.155, 1.25, 0.172)).mul(rotY(45)).mul(rotX(-8)), func() { b.ports(4, 0.034, 0.018, 0.018) })
				b.side(0.21, 1.25, 0, func() { b.with(rotX(-8), func() { b.ports(5, 0.04, 0.02, 0.018) }) })
			})
		}
	})
	b.both(func() {
		for i := range 2 { // energy cells on the bustle
			x := 0.12 + 0.17*float64(i)
			if !b.some() {
				if i == 1 {
					break
				}
				x = 0.2
			}
			b.at(x, 1.07, -0.7, func() { b.cell(0.07, 0.24, 3) })
		}
		if !b.some() {
			return
		}
		// Cheeks standing off the front corners.
		b.with(move(V(0.51, 0.9, 0.4)).mul(rotY(39.5)), func() {
			b.mat = paintDark
			b.plate(0.36, 0.17, 0.05)
			b.at(0, 0.0, 0.051, func() { b.seam(0.22, 0.024, glow) })
		})
		b.side(0.63, 0.9, -0.07, func() {
			b.mat = armor
			b.plate(0.5, 0.15, 0.035)
			b.at(0, 0.025, 0.036, func() { b.ports(11, 0.038, 0.018, 0.016) })
			b.hazards(0, -0.04, 0.036, 0.4, 0.022, 0.01, 14)
		})
		b.with(move(V(0.525, 0.9, -0.485)).mul(rotY(130.2)), func() {
			b.mat = paint
			b.plate(0.26, 0.15, 0.03)
			b.mat = glowRed
			b.box(0, 0.03, 0.03, 0.12, 0.018, 0.012)
		})
		b.side(0.52, 1.08, -0.09, func() { // sloping roof edge
			b.with(rotX(-43), func() {
				b.mat = paintDark
				b.plate(0.34, 0.17, 0.028)
				b.at(0.02, 0, 0.028, func() { b.with(rotX(90), func() { b.louvre(0, 0, 0, 0.2, 0.1) }) })
			})
		})
		b.with(move(V(0.155, 1.085, 0.38)).mul(rotX(-54.7)), func() {
			b.mat = armor
			b.plate(0.2, 0.22, 0.026)
		})
		b.mat = armor // roof
		b.at(0.33, 1.16, -0.02, func() {
			b.lathe(22, [2]float64{0.075, 0}, [2]float64{0.075, 0.025}, [2]float64{0.06, 0.038}, [2]float64{0, 0.042})
		})
		b.louvre(0.34, 1.163, -0.22, 0.14, 0.14)
		b.rail(0.045, V(0.25, 1.16, 0.23), V(0.42, 1.16, 0.03), V(0.42, 1.16, -0.25), V(0.3, 1.16, -0.4))
		b.ladder(0.33, 0.86, 1.1, -0.83, 0.05)
	})
	if b.some() {
		b.hazards(0, 1.163, 0.17, 0.4, 0.01, 0.045, 12)
		b.whip(-0.4, 1.16, -0.24, 0.4)
	}
}

// Thunderhead is the air titan: a ring of armor around one enormous lift fan,
// with a caged storm in the middle, a crown of electrodes leaning over it,
// and below it the emitter that lets the storm out.
func Thunderhead(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.19
	b.wear = 0.013
	b.group = Body
	// The ring.
	b.mat = paintDark
	if !b.some() {
		b.mat = paint
		b.lathe(48, [2]float64{0.57, 0.48}, [2]float64{0.86, 0.48}, [2]float64{0.84, 0.76}, [2]float64{0.6, 0.78}, [2]float64{0.57, 0.48})
	} else {
		b.lathe(48, [2]float64{0.57, 0.46}, [2]float64{0.78, 0.42}, [2]float64{0.86, 0.52}, [2]float64{0.86, 0.66}, [2]float64{0.8, 0.74}, [2]float64{0.64, 0.76}, [2]float64{0.57, 0.7}, [2]float64{0.57, 0.46})
		b.mat = armor
		b.lathe(48, [2]float64{0.555, 0.6}, [2]float64{0.6, 0.6}, [2]float64{0.625, 0.785}, [2]float64{0.59, 0.785}, [2]float64{0.555, 0.68}, [2]float64{0.555, 0.6})
		b.mat = glow // facing the fan
		b.lathe(48, [2]float64{0.55, 0.66}, [2]float64{0.55, 0.635})
		b.round(12, func(i int) { // its armor, sector by sector
			if i == 0 || i == 6 {
				return // bow and stern stand here
			}
			s, c := math.Sincos(12.5 * math.Pi / 180)
			b.mat = paint
			if i%3 == 1 {
				b.mat = armor
			}
			b.plan(0.735, 0.815, 0.93, 0, 0.74, [2]float64{-0.63 * s, 0.63 * c}, [2]float64{0.63 * s, 0.63 * c}, [2]float64{0.85 * s, 0.85 * c}, [2]float64{-0.85 * s, 0.85 * c})
			switch i % 3 {
			case 1:
				b.hazards(0, 0.816, 0.785, 0.24, 0.01, 0.03, 8)
			case 0:
				b.louvre(0, 0.815, 0.72, 0.19, 0.12)
			default:
				b.mat = paintDark
				b.small(func() { b.box(0, 0.82, 0.72, 0.18, 0.02, 0.1) })
			}
			b.with(rotY(15), func() {
				b.mat = glow
				b.small(func() { b.box(0, 0.75, 0.72, 0.024, 0.02, 0.16) })
			})
			b.bolts(0, 0.815, 0.73, 0.2, 0.17, 0.009)
			if i%3 != 0 { // plates on the outer wall too, and a window row
				b.at(0, 0.59, 0.845, func() {
					b.mat = armor
					b.plate(0.36, 0.12, 0.03)
					b.at(0, 0, 0.031, func() { b.ports(7, 0.04, 0.02, 0.016) })
				})
			}
		})
	}
	b.both(b.stormNacelle)
	b.stormBow()
	b.stormStern()

	// The crown: electrodes bending in over the fan.
	for i := range 6 {
		b.with(rotY(90+60*float64(i)), func() {
			b.mat = dark
			b.slab(-0.05, 0.05, [2]float64{0.68, 0.74}, [2]float64{0.86, 0.74}, [2]float64{0.8, 1.02}, [2]float64{0.7, 1.02})
			b.mat = paint
			b.slab(-0.036, 0.036, [2]float64{0.69, 1.0}, [2]float64{0.81, 1.0}, [2]float64{0.66, 1.235}, [2]float64{0.58, 1.19})
			if !b.some() {
				b.mat = glow
				b.box(0, 1.23, 0.55, 0.05, 0.05, 0.14)
				return
			}
			b.mat = gunmetal
			b.slab(-0.022, 0.022, [2]float64{0.6, 1.19}, [2]float64{0.66, 1.23}, [2]float64{0.42, 1.3}, [2]float64{0.41, 1.27})
			b.mat = glow
			b.at(0, 1.283, 0.4, func() { b.ball(12, 0.036) })
			b.small(func() {
				b.with(move(V(0, 0.88, 0.681)).mul(rotX(4)), func() { b.box(0, 0, 0, 0.03, 0.2, 0.02) })
			})
			// Insulators.
			b.mat = copper
			for k := range 3 {
				t := (float64(k) + 0.8) / 3.6
				b.with(move(V(0, 1.21+0.07*t, 0.62-0.2*t)).mul(rotX(-72)), func() { b.at(0, -0.008, 0, func() { b.disc(12, 0.044-0.006*float64(k), 0.016) }) })
			}
			b.mat = armor
			b.box(0, 1.0, 0.75, 0.125, 0.04, 0.15)
		})
	}

	// The storm: a sphere of light on the hub, in a cage.
	b.mat = dark
	b.lathe(24, [2]float64{0.26, 0.44}, [2]float64{0.26, 0.5}, [2]float64{0.19, 0.54}, [2]float64{0.19, 0.72}, [2]float64{0.15, 0.76}, [2]float64{0, 0.76})
	b.mat = glow
	b.at(0, 0.9, 0, func() { b.ball(20, 0.17) })
	if b.some() {
		b.mat = gunmetal
		for i := range 3 {
			b.with(move(V(0, 0.9, 0)).mul(rotY(60*float64(i)+30)), func() {
				n := 14
				if !b.fine() {
					n = 7
				}
				for k := range n {
					a0, a1 := (float64(k)/float64(n)*250-35)*math.Pi/180, (float64(k+1)/float64(n)*250-35)*math.Pi/180
					b.rod(6, 0.012, V(0.2*math.Cos(a0), 0.2*math.Sin(a0), 0), V(0.2*math.Cos(a1), 0.2*math.Sin(a1), 0))
				}
			})
		}
		b.mat = armor
		b.at(0, 1.095, 0, func() {
			b.lathe(14, [2]float64{0.05, 0}, [2]float64{0.05, 0.02}, [2]float64{0.02, 0.05}, [2]float64{0, 0.12})
		})
		b.mat = copper
		for i := range 3 {
			b.ring(24, 0.19, 0.56+0.05*float64(i), 0.025, 0.012)
		}
		b.mat = dark // spokes that carry the hub
		b.round(6, func(int) { b.box(0.42, 0.46, 0, 0.36, 0.05, 0.05) })
	}
	// The fan, in two layers that turn against each other.
	for i, y := range []float64{0.65, 0.54} {
		g := Rotor + Group(i)
		b.pivot[g] = V(0, y, 0)
		n := 11 - 2*i
		if !b.some() {
			if i == 1 {
				break
			}
			n = 5
		}
		b.in(g, func() {
			b.at(0, y, 0, func() {
				b.mat = gunmetal
				if b.some() {
					b.lathe(24, [2]float64{0.2, -0.03}, [2]float64{0.225, -0.03}, [2]float64{0.225, 0.03}, [2]float64{0.2, 0.03})
				}
				b.round(n, func(int) {
					b.mat = dark
					w := 0.13
					if !b.some() {
						w = 0.26
					}
					b.with(move(V(0.375, 0, 0)).mul(rotX(26-52*float64(i))), func() {
						b.box(0, 0, 0, 0.32, 0.014, w)
						if b.fine() {
							b.mat = hazard
							b.box(0.14, 0, 0, 0.024, 0.017, w*1.02)
						}
					})
				})
			})
		})
	}
	b.stormBelly()
	return b.unworn().finish(aoRays(lod), 0.45)
}

// stormNacelle is the long engine on the right of a Thunderhead.
func (b *builder) stormNacelle() {
	b.mat = paint
	b.slab(0.77, 1.05, [2]float64{-0.56, 0.5}, [2]float64{0.4, 0.46}, [2]float64{0.6, 0.55}, [2]float64{0.56, 0.68}, [2]float64{0.34, 0.8}, [2]float64{-0.4, 0.82}, [2]float64{-0.58, 0.74})
	b.astern(0.91, 0.62, -0.56, func() { b.jet(0.115, 0.17, engineIon) })
	if !b.some() {
		return
	}
	b.mat = dark // intake
	b.with(move(V(0.91, 0.615, 0.585)).mul(rotX(-12)), func() {
		b.plate(0.22, 0.11, 0.03)
		b.mat = black
		b.box(0, 0, 0.032, 0.17, 0.06, 0.01)
		b.mat = gunmetal
		b.small(func() {
			for i := range 5 {
				b.box(-0.064+0.032*float64(i), 0, 0.038, 0.01, 0.07, 0.012)
			}
		})
	})
	b.with(move(V(0.91, 0.752, 0.455)).mul(rotX(-61.4)), func() {
		b.mat = armor
		b.plate(0.2, 0.2, 0.022)
		b.lamp(-0.05, -0.05, 0.02, 0.018, glowWarm)
		b.lamp(0.05, -0.05, 0.02, 0.018, glowWarm)
	})
	b.side(1.045, 0.66, 0.02, func() {
		b.mat = paintDark
		b.plate(0.7, 0.13, 0.026)
		b.at(-0.1, 0.02, 0.027, func() { b.ports(10, 0.04, 0.02, 0.016) })
		b.at(0.22, 0.02, 0.027, func() { b.seam(0.14, 0.022, glow) })
		b.hazards(0, -0.04, 0.027, 0.5, 0.018, 0.008, 16)
	})
	// Storm cells lying along its back.
	b.mat = armor
	b.box(0.92, 0.815, -0.02, 0.2, 0.03, 0.66)
	for i := range 2 {
		b.ahead(0.92, 0.86, -0.32+0.33*float64(i), func() { b.cell(0.062, 0.29, 4) })
	}
	b.mat = gunmetal
	for i := range 3 {
		b.box(0.92, 0.85, -0.335+0.325*float64(i), 0.16, 0.08, 0.03)
	}
	b.mat = armor // a fin at the tail
	b.slab(0.99, 1.02, [2]float64{-0.62, 0.78}, [2]float64{-0.36, 0.8}, [2]float64{-0.56, 1.0}, [2]float64{-0.68, 1.0})
	b.mat = glowRed
	b.at(1.005, 1.01, -0.64, func() { b.ball(8, 0.014) })
}

// stormBow is the bridge at the front of a Thunderhead.
func (b *builder) stormBow() {
	b.mat = paintDark
	b.plan(0.42, 0.6, 1.12, 0, 0.7, sym([2]float64{0.1, 1.1}, [2]float64{0.33, 0.8}, [2]float64{0.33, 0.6})...)
	b.mat = paint
	b.plan(0.6, 0.82, 0.78, 0, 0.68, sym([2]float64{0.112, 1.148}, [2]float64{0.37, 0.812}, [2]float64{0.37, 0.6})...)
	b.mat = armor
	b.plan(0.81, 0.95, 0.86, 0, 0.7, sym([2]float64{0.08, 0.92}, [2]float64{0.2, 0.77}, [2]float64{0.2, 0.6})...)
	b.mat = glow
	b.plan(0.855, 0.895, 1, 0, 0.7, sym([2]float64{0.078, 0.911}, [2]float64{0.194, 0.766}, [2]float64{0.19, 0.68})...)
	if !b.some() {
		return
	}
	b.mat = paintDark
	b.plan(0.95, 0.975, 0.9, 0, 0.7, sym([2]float64{0.08, 0.905}, [2]float64{0.19, 0.767}, [2]float64{0.19, 0.6})...)
	b.with(move(V(0, 0.976, 0.74)).mul(rotY(30)).mul(rotX(40)), func() { b.dish(0.07) })
	b.whip(0.13, 0.97, 0.64, 0.24)
	b.whip(-0.13, 0.97, 0.64, 0.3)
	b.mat = steel
	b.ahead(0.03, 0.5, 1.12, func() { b.disc(8, 0.008, 0.16) })
	b.ahead(-0.03, 0.5, 1.12, func() { b.disc(8, 0.008, 0.11) })
	b.at(0, 0.56, 1.135, func() { b.with(rotX(15), func() { b.ports(4, 0.034, 0.02, 0.016) }) })
	b.with(move(V(0, 0.71, 1.1)).mul(rotX(-25)), func() {
		b.mat = armor
		b.plate(0.17, 0.17, 0.02)
		b.hazards(0, -0.035, 0.02, 0.12, 0.024, 0.008, 6)
		b.at(0, 0.03, 0.02, func() { b.seam(0.1, 0.02, glowWarm) })
	})
	b.both(func() {
		b.with(move(V(0.2335, 0.51, 0.998)).mul(rotY(37.5)).mul(rotX(10)), func() {
			b.at(0, 0.025, 0, func() { b.ports(8, 0.038, 0.02, 0.016) })
			b.lamp(-0.08, -0.045, 0, 0.018, glowWarm)
			b.lamp(0.08, -0.045, 0, 0.018, glowWarm)
		})
		b.with(move(V(0.216, 0.71, 0.93)).mul(rotY(37.5)).mul(rotX(-20)), func() {
			b.mat = paint
			b.plate(0.28, 0.17, 0.024)
			b.mat = paintDark
			b.at(0, 0, 0.024, func() { b.plate(0.17, 0.09, 0.014) })
		})
	})
}

// stormStern is the main engine block at the back of a Thunderhead.
func (b *builder) stormStern() {
	b.mat = paintDark
	b.slab(-0.36, 0.36, [2]float64{-0.6, 0.44}, [2]float64{-0.96, 0.48}, [2]float64{-1.0, 0.7}, [2]float64{-0.8, 0.88}, [2]float64{-0.6, 0.86})
	b.both(func() {
		b.astern(0.185, 0.61, -0.95, func() { b.jet(0.14, 0.17, engineIon) })
		b.with(move(V(0.4, 0.62, -0.84)).mul(rotZ(-24)), func() { // tail
			b.mat = paint
			b.slab(-0.022, 0.022, [2]float64{-0.24, 0}, [2]float64{0.16, 0}, [2]float64{-0.12, 0.5}, [2]float64{-0.28, 0.5})
			b.mat = glow
			b.box(0, 0.47, -0.19, 0.05, 0.018, 0.12)
			if b.some() {
				b.mat = paintDark
				b.slab(-0.028, 0.028, [2]float64{-0.23, 0.06}, [2]float64{-0.1, 0.06}, [2]float64{-0.16, 0.4}, [2]float64{-0.25, 0.4})
			}
		})
		if b.some() {
			b.mat = armor
			b.with(move(V(0.18, 0.79, -0.9)).mul(rotY(180)).mul(rotX(-48)), func() { b.plate(0.26, 0.2, 0.026) })
			b.louvre(0.17, 0.873, -0.7, 0.22, 0.12)
			b.mat = copper
			b.pipe(10, 0.02, V(0.36, 0.66, -0.7), V(0.46, 0.66, -0.7), V(0.6, 0.72, -0.56))
		}
	})
	if b.some() {
		b.hazards(0, 0.882, -0.79, 0.5, 0.012, 0.03, 14)
	}
}

// stormBelly is the emitter under a Thunderhead and the four claws around it,
// which are also what it lands on.
func (b *builder) stormBelly() {
	b.mat = gunmetal
	if b.some() {
		b.lathe(28, [2]float64{0, 0.17}, [2]float64{0.07, 0.17}, [2]float64{0.1, 0.2}, [2]float64{0.1, 0.24}, [2]float64{0.16, 0.28}, [2]float64{0.19, 0.36}, [2]float64{0.3, 0.4}, [2]float64{0.3, 0.45}, [2]float64{0, 0.45})
		b.mat = glow
		b.ring(28, 0.1, 0.205, 0.022, 0.014)
		b.ring(28, 0.165, 0.29, 0.022, 0.02)
		b.ring(28, 0.185, 0.335, 0.022, 0.02)
		b.mat = copper
		b.round(4, func(int) { b.pipe(8, 0.018, V(0.3, 0.42, 0), V(0.24, 0.27, 0), V(0.1, 0.22, 0)) })
	} else {
		b.lathe(28, [2]float64{0, 0.17}, [2]float64{0.1, 0.2}, [2]float64{0.3, 0.42}, [2]float64{0.3, 0.46})
	}
	b.mat = glow
	b.at(0, 0.15, 0, func() { b.ball(16, 0.075) })
	b.muzzleAt(0, 0.07, 0)
	b.round(4, func(int) {
		b.with(rotY(45), func() {
			b.mat = paint
			b.slab(-0.05, 0.05, [2]float64{0.62, 0.46}, [2]float64{0.8, 0.46}, [2]float64{0.7, 0.2}, [2]float64{0.6, 0.2})
			b.mat = armor
			b.slab(-0.036, 0.036, [2]float64{0.61, 0.23}, [2]float64{0.7, 0.23}, [2]float64{0.55, 0}, [2]float64{0.46, 0})
			if b.some() {
				b.mat = steel
				b.with(move(V(-0.06, 0.215, 0.65)).mul(rotZ(-90)), func() { b.disc(14, 0.05, 0.12) })
				b.ram(0.022, V(0, 0.42, 0.56), V(0, 0.12, 0.56))
				b.mat = glow
				b.small(func() { b.with(move(V(0, 0.33, 0.602)).mul(rotX(4)), func() { b.box(0, 0, 0, 0.03, 0.14, 0.02) }) })
			}
		})
	})
}
