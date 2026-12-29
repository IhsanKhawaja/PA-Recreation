package lookgen

import "math"

// colossusLegs is how the Colossus stands: hips along both sides of the hull,
// knees above its deck, feet well out.
var colossusLegs = func() *Legs {
	l := &Legs{Thigh: 0.5, Shin: 1.12, Height: 0.18}
	for i := range NumLegs / 2 {
		c, s := deg([]float64{40, 90, 140}[i])
		hip := V(0.5, 0.96, []float64{0.52, -0.02, -0.56}[i])
		foot := V(hip.X+0.62*s, 0, hip.Z+0.62*c)
		l.Hip[i], l.Foot[i] = hip, foot
		hip.X, foot.X = -hip.X, -foot.X
		l.Hip[i+3], l.Foot[i+3] = hip, foot
	}
	return l.ready()
}()

// ColossusLegs is how the Colossus stands.
func ColossusLegs() *Legs { return colossusLegs }

// Colossus is the bot titan: a low fortress slung between six legs with their
// knees above its deck, each ending in a claw the size of a house. It carries
// no gun: it walks up, rears and stamps.
func Colossus(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.19
	b.wear = 0.013
	b.legSet = colossusLegs
	b.maxLen = 0.34 // the legs are drawn six times over
	b.in(Limb, b.colossusLimb)
	b.in(Calf, b.colossusCalf)
	if b.some() {
		b.in(Claw, b.colossusClaw)
	} else { // one part less to place for each of thousands of legs
		_, calf, claw := colossusLegs.Rest(kept)
		b.in(Calf, func() { b.with(calf.back().mul(claw), b.colossusClaw) })
	}
	b.maxLen = 0.25

	b.group = Body
	// The hull, widest where the hips are: belly, side, and a long slope up to
	// the deck.
	wide := func(xz ...[2]float64) [][2]float64 {
		for i := range xz {
			xz[i][0] *= 1.22
		}
		return sym(xz...)
	}
	keel := wide([2]float64{0.12, 0.62}, [2]float64{0.26, 0.42}, [2]float64{0.26, -0.66}, [2]float64{0.16, -0.78})
	low := wide([2]float64{0.17, 0.89}, [2]float64{0.4, 0.56}, [2]float64{0.4, -0.78}, [2]float64{0.22, -1})
	mid := wide([2]float64{0.16, 0.96}, [2]float64{0.42, 0.587}, [2]float64{0.42, -0.81}, [2]float64{0.23, -1.042})
	top := wide([2]float64{0.13, 0.45}, [2]float64{0.25, 0.278}, [2]float64{0.25, -0.64}, [2]float64{0.15, -0.762})
	b.mat = dark
	b.frustum(0.6, keel, 0.78, low)
	b.mat = armor
	b.frustum(0.78, low, 0.94, mid)
	b.mat = paintDark
	b.frustum(0.94, mid, 1.24, top)
	// The ram under the bow: a split jaw of armor.
	b.both(func() {
		b.mat = paint
		b.slab(0.025, 0.22, [2]float64{0.62, 0.58}, [2]float64{0.9, 0.46}, [2]float64{1.04, 0.64}, [2]float64{1, 0.88}, [2]float64{0.7, 0.88})
		b.mat = armor
		b.with(move(V(0.255, 0.69, 0.75)).mul(rotY(38)), func() {
			b.slab(-0.03, 0.045, [2]float64{-0.12, -0.1}, [2]float64{0.13, -0.24}, [2]float64{0.17, 0.05}, [2]float64{0.1, 0.17}, [2]float64{-0.12, 0.15})
		})
	})
	b.mat = glow
	b.box(0, 0.69, 0.9, 0.05, 0.28, 0.12)
	// Hip turrets: the legs swing round in them.
	for i := range NumLegs {
		h := colossusLegs.Hip[i]
		b.at(h.X, 0.79, h.Z, func() {
			b.mat = gunmetal
			if !b.some() {
				b.lathe(7, [2]float64{0.16, 0.26}, [2]float64{0.13, 0.34}, [2]float64{0, 0.34})
				return
			}
			if b.fine() {
				b.lathe(24, [2]float64{0.12, 0}, [2]float64{0.17, 0.03}, [2]float64{0.17, 0.075})
			}
			b.lathe(24, [2]float64{0.165, 0.265}, [2]float64{0.165, 0.3}, [2]float64{0.13, 0.33}, [2]float64{0, 0.33})
			b.mat = paintDark
			b.lathe(6, [2]float64{0.12, 0.33}, [2]float64{0.1, 0.355}, [2]float64{0, 0.355})
		})
	}
	// Cabin: low, set back on the slope, one slit all across.
	cabin := wide([2]float64{0.13, 0.56}, [2]float64{0.225, 0.4}, [2]float64{0.225, 0.0}, [2]float64{0.16, -0.08})
	roof := wide([2]float64{0.09, 0.34}, [2]float64{0.15, 0.239}, [2]float64{0.15, -0.02}, [2]float64{0.11, -0.07})
	b.mat = paintDark
	b.frustum(1.14, cabin, 1.24, wide([2]float64{0.13, 0.52}, [2]float64{0.225, 0.36}, [2]float64{0.225, 0.0}, [2]float64{0.16, -0.08}))
	b.mat = glow
	b.frustum(1.24, wide([2]float64{0.122, 0.5}, [2]float64{0.212, 0.348}, [2]float64{0.212, 0.0}, [2]float64{0.15, -0.07}), 1.275, wide([2]float64{0.115, 0.468}, [2]float64{0.2, 0.325}, [2]float64{0.2, 0.0}, [2]float64{0.142, -0.066}))
	b.mat = paint
	b.frustum(1.275, wide([2]float64{0.125, 0.48}, [2]float64{0.215, 0.328}, [2]float64{0.215, 0.0}, [2]float64{0.155, -0.075}), 1.39, roof)
	// The power plant behind it: what lifts those legs.
	b.mat = dark
	b.taper(0, 1.27, -0.43, 0.46, 0.14, 0.5, 0.86, 0.86, 0)
	b.both(func() {
		if b.some() {
			b.with(move(V(0.115, 1.325, -0.65)).mul(rotX(90)), func() { b.cell(0.07, 0.42, 5) })
		} else {
			b.mat = glow
			b.box(0.115, 1.345, -0.43, 0.1, 0.06, 0.3)
		}
		if b.fine() {
			b.chimney(0.17, 1.08, -0.84, 0.05, 0.27)
			return
		}
		b.mat = gunmetal
		b.at(0.17, 1.08, -0.84, func() {
			b.lathe(b.pick(20, 12, 6), [2]float64{0.055, 0}, [2]float64{0.055, 0.27}, [2]float64{0, 0.2})
			b.exhaustAt(0, 0.28, 0)
		})
	})
	b.colossusHull()
	return b.unworn().finish(aoRays(lod), 0.5)
}

// colossusLimb is a leg from the hip at the origin to the knee, along +Z: the
// bare machinery between the hull's armor and the leg's.
func (b *builder) colossusLimb() {
	l := colossusLegs.Thigh
	b.mat = hullGrey
	if !b.some() {
		b.slab(-0.11, 0.11, [2]float64{0, -0.13}, [2]float64{l + 0.02, -0.09}, [2]float64{l - 0.05, 0.12}, [2]float64{0.02, 0.12})
		return
	}
	b.slab(-0.105, 0.105, [2]float64{0.02, -0.13}, [2]float64{0.17, -0.18}, [2]float64{l - 0.04, -0.09}, [2]float64{l + 0.03, 0.03}, [2]float64{l - 0.05, 0.12}, [2]float64{0.1, 0.14}, [2]float64{-0.03, 0.08})
	b.mat = gunmetal
	b.cylX(20, 0, 0, 0, 0.125, 0.25)
	b.mat = steel
	b.cylX(14, 0, 0, l, 0.075, 0.35)
	b.mat = dark
	b.small(func() { b.box(0, 0.123, l*0.47, 0.11, 0.05, l*0.62) })
	b.both1(func(s float64) {
		b.with(move(V(s*0.107, 0, l*0.46)).mul(rotY(s*90)), func() {
			b.mat = armor
			b.at(-s*0.03, -0.02, 0, func() { b.plate(0.26, 0.17, 0.024) })
			b.mat = glow
			b.ahead(-s*0.05, -0.02, 0.022, func() {
				b.lathe(16, [2]float64{0.045, 0}, [2]float64{0.045, 0.014}, [2]float64{0.03, 0.014}, [2]float64{0.03, 0})
			})
			if b.fine() {
				b.mat = steel
				b.ahead(-s*0.05, -0.02, 0.02, func() { b.disc(10, 0.022, 0.018) })
				b.mat = black
				for i := range 4 {
					b.box(s*0.05, -0.055+0.022*float64(i), 0.025, 0.05, 0.008, 0.008)
				}
				b.mat = steel
				b.ahead(s*0.17, 0, 0, func() { b.disc(16, 0.07, 0.03); b.round(6, func(int) { b.bolt(0.05, 0.03, 0, 0.009) }) })
			}
		})
		if b.fine() {
			b.ram(0.034, V(s*0.06, -0.14, 0.06), V(s*0.06, -0.11, l-0.02)) // lifts the calf
		}
	})
	if b.fine() {
		b.mat = copper
		b.pipe(6, 0.011, V(0.034, 0.11, 0.06), V(0.034, 0.163, 0.12), V(0.034, 0.158, l-0.12), V(0.034, 0.1, l-0.05))
		b.mat = rubber
		b.pipe(6, 0.011, V(-0.034, 0.11, 0.06), V(-0.034, 0.163, 0.14), V(-0.034, 0.158, l-0.14), V(-0.034, 0.1, l-0.05))
	}
}

// colossusCalf is a leg from the knee at the origin down to the ankle, along
// -Y, its outside facing +Z: a box of a knee and a long armored blade.
func (b *builder) colossusCalf() {
	l := colossusLegs.Shin
	// The blade: narrow under the knee, swelling to the calf, in to the ankle.
	b.mat = paintDark
	if !b.some() {
		b.slab(-0.12, 0.12, [2]float64{0.02, -l}, [2]float64{0.1, -l * 0.92}, [2]float64{0.185, -l * 0.45}, [2]float64{0.13, -0.15}, [2]float64{-0.12, -0.15}, [2]float64{-0.12, -l * 0.5})
		b.mat = paint
		b.slab(-0.19, 0.19, [2]float64{-0.11, -0.19}, [2]float64{0.16, -0.23}, [2]float64{0.19, 0.06}, [2]float64{0.07, 0.17}, [2]float64{-0.11, 0.13})
		return
	}
	b.slab(-0.12, 0.12, [2]float64{-0.05, -0.18}, [2]float64{0.12, -0.2}, [2]float64{0.18, -l * 0.42}, [2]float64{0.14, -l * 0.86}, [2]float64{0.04, -l * 0.95}, [2]float64{-0.07, -l * 0.9}, [2]float64{-0.12, -l * 0.5})
	// Knee: two cheeks around the joint and a cowl over them.
	b.both1(func(s float64) {
		x0, x1 := 0.125, 0.19
		if s < 0 {
			x0, x1 = -x1, -x0
		}
		b.slab(x0, x1, [2]float64{-0.11, -0.18}, [2]float64{0.14, -0.22}, [2]float64{0.185, 0.05}, [2]float64{0.08, 0.15}, [2]float64{-0.11, 0.125})
	})
	b.slab(-0.125, 0.125, [2]float64{0.09, -0.22}, [2]float64{0.16, -0.22}, [2]float64{0.205, 0.05}, [2]float64{0.13, 0.05})
	b.slab(-0.125, 0.125, [2]float64{0.13, 0.05}, [2]float64{0.205, 0.05}, [2]float64{0.095, 0.17}, [2]float64{-0.02, 0.165}, [2]float64{-0.02, 0.11})
	b.with(move(V(0, -0.07, 0.186)).mul(rotX(9.5)), func() { // the knee's shield
		b.mat = paint
		b.plate(0.25, 0.2, 0.03)
		b.at(0, 0.04, 0.03, func() { b.seam(0.17, 0.02, glow) })
	})
	front := math.Atan2(0.06, l*0.42-0.2) * 180 / math.Pi
	b.with(move(V(0, -l*0.32, 0.153)).mul(rotX(-front)), func() { // upper guard
		b.mat = paint
		b.plate(0.2, l*0.17, 0.03)
	})
	b.with(move(V(0, -l*0.645, 0.161)).mul(rotX(5)), func() { // lower guard, a light trim down its edges
		b.mat = paint
		b.plate(0.225, l*0.4, 0.038)
		b.mat = hullGrey
		b.sharp(func() {
			b.box(0.085, 0, 0.039, 0.02, l*0.34, 0.008)
			b.box(-0.085, 0, 0.039, 0.02, l*0.34, 0.008)
			b.box(0, l*0.162, 0.039, 0.15, 0.02, 0.008)
		})
		b.at(0, l*0.05, 0.038, func() { b.seam(0.02, l*0.15, glow) })
		b.hazards(0, -l*0.13, 0.039, 0.12, 0.035, 0.01, 6)
	})
	b.both1(func(s float64) {
		b.with(move(V(s*0.122, 0, 0.02)).mul(rotY(s*90)), func() {
			b.mat = paint
			b.at(0, -l*0.36, 0, func() { b.plate(0.18, l*0.21, 0.026) })
			if b.fine() {
				b.at(0, -l*0.36, 0.027, func() { b.ports(3, 0.036, 0.018, 0.016) })
			}
			b.mat = armor
			b.at(0, -l*0.66, 0, func() {
				b.plate(0.18, l*0.33, 0.032)
				if b.fine() {
					b.mat = black
					for i := range 5 {
						b.with(move(V(0, 0.09-0.03*float64(i), 0.033)).mul(rotZ(s*28)), func() { b.box(0, 0, 0, 0.09, 0.01, 0.006) })
					}
				}
			})
		})
		b.with(move(V(s*0.19, -0.02, 0.02)).mul(rotZ(-s*90)), func() { // the joint's cover
			b.mat = armor
			b.lathe(18, [2]float64{0.08, 0}, [2]float64{0.08, 0.018}, [2]float64{0.055, 0.034}, [2]float64{0, 0.034})
			if b.fine() {
				b.round(6, func(int) { b.bolt(0.066, 0.02, 0, 0.007) })
			}
		})
		if b.fine() {
			b.ram(0.026, V(s*0.065, -l*0.2, -0.1), V(s*0.065, -l*0.93, -0.08))
			b.mat = hazard // steps up the side
			b.sharp(func() {
				for i := range 6 {
					b.box(s*0.13, -l*0.5-0.055*float64(i), 0.135, 0.05, 0.01, 0.045)
				}
			})
		}
	})
	b.mat = gunmetal
	b.cylX(14, 0, -l*0.95, 0, 0.075, 0.22)
}

// colossusClaw is a foot around the ankle at the origin, its sole Height below:
// three toes splayed outward (+Z) and a heel.
func (b *builder) colossusClaw() {
	h := colossusLegs.Height
	b.at(0, -h, 0, func() {
		if b.some() {
			b.mat = gunmetal
			b.lathe(b.pick(18, 12, 6), [2]float64{0.08, 0.02}, [2]float64{0.115, 0.05}, [2]float64{0.115, 0.11}, [2]float64{0.075, 0.18}, [2]float64{0, 0.21})
		}
		toe := func(turn, l, w float64) {
			b.with(rotY(turn), func() {
				if !b.some() {
					b.mat = paintDark
					b.slab(-w*0.6, w*0.6, [2]float64{-0.06, 0}, [2]float64{l, 0}, [2]float64{0.05, 0.19})
					return
				}
				if b.fine() {
					b.mat = dark
					b.slab(-w*0.32, w*0.32, [2]float64{0.03, 0.03}, [2]float64{l * 0.62, 0.015}, [2]float64{l * 0.55, 0.11}, [2]float64{0.05, 0.15})
				}
				b.mat = paintDark
				b.slab(-w/2, w/2, [2]float64{0.11, 0.035}, [2]float64{l * 0.72, 0.012}, [2]float64{l * 0.74, 0.1}, [2]float64{0.17, 0.19}, [2]float64{0.12, 0.17})
				b.mat = steel
				b.small(func() {
					b.slab(-w*0.38, w*0.38, [2]float64{l * 0.68, 0.0}, [2]float64{l, 0}, [2]float64{l * 0.9, 0.05}, [2]float64{l * 0.68, 0.095})
				})
				if !b.fine() {
					return
				}
				b.mat = paint
				b.with(move(V(0, 0.148, l*0.51)).mul(rotX(31)), func() { b.small(func() { b.box(0, 0, 0, w*0.66, 0.02, l*0.36) }) })
				b.mat = steel
				b.cylX(10, 0, 0.085, 0.14, 0.03, w*1.12)
			})
		}
		toe(-60, 0.33, 0.145)
		toe(0, 0.33, 0.155)
		toe(60, 0.33, 0.145)
		if b.some() {
			toe(180, 0.24, 0.13)
			b.mat = glow
			b.ring(18, 0.114, 0.07, 0.018, 0.006)
			if b.fine() {
				for _, t := range []float64{-60, 0, 60} {
					b.with(rotY(t), func() { b.ram(0.016, V(0, h+0.03, 0.05), V(0, 0.13, 0.17)) })
				}
			}
		}
	})
}

// colossusHull is the detail on a Colossus's hull.
func (b *builder) colossusHull() {
	if !b.some() {
		return
	}
	slope := func(run, rise float64) float64 { return -math.Atan2(run, rise) * 180 / math.Pi }
	// The bow's slope: a broad plate each side of a lit spine.
	bow := slope(0.51, 0.3)
	b.both(func() {
		b.with(move(V(0.092, 1.02, 0.824)).mul(rotX(bow)), func() {
			b.mat = paint
			b.plate(0.13, 0.2, 0.025)
			b.hazards(0, -0.06, 0.026, 0.085, 0.024, 0.008, 4)
		})
		// Shoulders of the hull, between the bow and the sides.
		corner := math.Atan2(0.373, 0.26*1.22) * 180 / math.Pi
		b.with(move(V(0.303, 1.07, 0.571)).mul(rotY(corner)).mul(rotX(slope(0.36, 0.3))), func() {
			b.mat = paint
			b.plate(0.33, 0.24, 0.028)
			b.at(0, 0.02, 0.028, func() { b.mat = armor; b.plate(0.17, 0.12, 0.02) })
			b.at(0, 0.02, 0.049, func() { b.ports(4, 0.034, 0.018, 0.015) })
			b.at(0, -0.09, 0.028, func() { b.seam(0.22, 0.016, glow) })
		})
		// Flanks: a row of plates above the hips.
		side := slope(0.207, 0.3)
		for i, z := range []float64{0.245, -0.02, -0.285, -0.55} {
			b.side(0.403, 1.1, z, func() {
				b.with(rotX(side), func() {
					b.mat = []Mat{paint, hullGrey, paint, hullGrey}[i]
					b.plate(0.235, 0.24, 0.03)
					if i%2 == 0 {
						b.at(0, 0.01, 0.031, func() { b.ports(5, 0.034, 0.018, 0.015) })
						return
					}
					b.ahead(0, -0.01, 0.028, func() { b.louvre(0, 0, 0, 0.15, 0.13) })
				})
			})
		}
		// The strip of light along the side, between the hips.
		for _, z := range []float64{0.24, -0.28} {
			b.side(0.503, 0.86, z, func() {
				b.with(rotX(8), func() { b.seam(0.17, 0.024, glow) })
			})
		}
		// Belly keel plates and the rams that hold the hips.
		b.mat = gunmetal
		for i := 0; b.fine() && i < NumLegs/2; i++ {
			z := colossusLegs.Hip[i].Z
			b.ram(0.04, V(0.24, 0.64, z), V(0.48, 0.78, z))
		}
		// Jaw.
		b.with(move(V(0.122, 0.76, 1.021)).mul(rotX(-9.5)), func() {
			b.mat = paintDark
			b.plate(0.17, 0.18, 0.02)
			b.hazards(0, -0.055, 0.02, 0.13, 0.024, 0.008, 5)
		})
		b.with(move(V(0.122, 0.55, 0.97)).mul(rotX(37.9)), func() { b.mat = armor; b.plate(0.17, 0.17, 0.02) })
		b.lamp(0.3, 0.87, 0.82, 0.022, glowWarm)
		b.lamp(0.36, 0.87, 0.745, 0.022, glowWarm)
		// Cabin roof.
		b.with(move(V(0.225, 1.335, 0.135)).mul(rotY(90)).mul(rotX(slope(0.08, 0.115))), func() { b.mat = armor; b.plate(0.24, 0.09, 0.016) })
		b.mat = steel
		b.bolt(0.08, 1.39, 0.2, 0.01)
		b.bolt(0.08, 1.39, 0.02, 0.01)
		// Deck behind the cabin.
		b.rail(0.045, V(0.29, 1.24, -0.14), V(0.29, 1.24, -0.62), V(0.18, 1.24, -0.74))
		if b.fine() {
			b.mat = copper
			b.pipe(9, 0.02, V(0.2, 1.31, -0.6), V(0.28, 1.28, -0.66), V(0.33, 1.17, -0.7), V(0.42, 1.03, -0.72))
			b.mat = rubber
			b.pipe(9, 0.016, V(0.1, 1.29, -0.68), V(0.1, 1.24, -0.78), V(0.1, 1.1, -0.9))
		}
		// Stern.
		b.with(move(V(0.13, 1.09, -0.902)).mul(rotY(180)).mul(rotX(slope(0.28, 0.3))), func() { b.mat = paint; b.plate(0.2, 0.2, 0.025) })
		b.mat = glowRed
		b.box(0.2, 0.86, -1.02, 0.07, 0.022, 0.03)
	})
	b.with(move(V(0, 1.03, 0.808)).mul(rotX(bow)), func() { b.seam(0.02, 0.26, glow) })
	b.with(move(V(0, 1.335, 0.415)).mul(rotX(slope(0.14, 0.115))), func() { b.mat = armor; b.plate(0.16, 0.1, 0.018) })
	b.mat = armor
	b.at(0, 1.388, 0.13, func() {
		b.lathe(20, [2]float64{0.06, 0}, [2]float64{0.06, 0.014}, [2]float64{0.046, 0.024}, [2]float64{0, 0.026})
	})
	b.hazards(0, 1.392, 0.03, 0.16, 0.012, 0.035, 6)
	b.whip(0.1, 1.38, -0.04, 0.3)
	b.whip(-0.1, 1.38, -0.04, 0.24)
	b.mat = dark // the winch under the stern
	b.cylX(18, 0, 0.74, -0.86, 0.07, 0.24)
	b.with(move(V(0, 0.86, -1.021)).mul(rotY(180)).mul(rotX(15)), func() { b.hazards(0, 0, 0.012, 0.24, 0.05, 0.01, 8) })

}

// pick is n by detail level.
func (b *builder) pick(n ...int) int { return n[b.lod] }
