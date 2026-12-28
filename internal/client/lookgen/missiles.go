package lookgen

// The strategic missiles, and what launches them: an open silo for the one
// that kills planets, a battery of three tubes for those that stop it.

// rimLids runs f for each of the silo's six blast doors, +Z pointing out from
// the hinge along the door and +Y up from its inner face.
func (b *builder) rimLids(f func(i int)) {
	b.round(6, func(i int) {
		b.with(move(V(0, 0.9, 0.5)).mul(rotX(-34)), func() { f(i) })
	})
}

// DoomsdaySilo is the nuclear missile launcher: a round fortress about an
// open shaft, six blast doors standing open around its mouth like petals. The
// shaft stays empty: the game stands the missile in it.
func DoomsdaySilo(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.21
	b.group = Body
	b.plinth(1.07)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(24, [2]float64{1.0, 0}, [2]float64{1.0, 0.1}, [2]float64{0.9, 0.2}, [2]float64{0.7, 0.23}, [2]float64{0.4, 0.23})
	})
	// The shaft.
	b.mat = gunmetal
	b.lathe(36, [2]float64{0.52, 0.26}, [2]float64{0.52, 0.46}, [2]float64{0.455, 0.52}, [2]float64{0.455, 0.8}, [2]float64{0.5, 0.84}, [2]float64{0.5, 0.95}, [2]float64{0.375, 0.95}, [2]float64{0.36, 0.93})
	b.mat = black
	b.lathe(36, [2]float64{0.36, 0.93}, [2]float64{0.36, 0.08}, [2]float64{0, 0.08})
	b.muzzleAt(0, 1, 0)
	if b.some() {
		b.mat = glowRed // the warning ring under the rim
		b.ring(36, 0.455, 0.735, 0.03, 0.012)
	}
	if b.fine() {
		b.sharp(func() {
			for i := range 36 { // the mouth, striped
				b.mat = hazard
				if i%2 == 1 {
					b.mat = black
				}
				b.with(rotY(float64(i)*10), func() { b.box(0, 0.952, 0.437, 0.072, 0.008, 0.085) })
			}
		})
	}
	b.rimLids(func(int) {
		b.mat = paint
		b.plan(-0.075, 0, 0.93, 0, 0.2, [2]float64{-0.255, 0.01}, [2]float64{0.255, 0.01}, [2]float64{0.255, 0.16}, [2]float64{0.13, 0.42}, [2]float64{-0.13, 0.42}, [2]float64{-0.255, 0.16})
		if !b.some() {
			return
		}
		b.mat = dark // the inner face, blackened
		b.small(func() {
			b.plan(0, 0.014, 0.96, 0, 0.15, [2]float64{-0.2, 0.05}, [2]float64{0.2, 0.05}, [2]float64{0.2, 0.16}, [2]float64{0.142, 0.275}, [2]float64{-0.142, 0.275}, [2]float64{-0.2, 0.16})
		})
		b.hazards(0, 0.006, 0.345, 0.25, 0.012, 0.055, 7)
		b.mat = steel
		b.both1(func(s float64) { b.cylX(12, 0.17*s, -0.035, 0, 0.045, 0.1) })
		if !b.fine() {
			return
		}
		b.mat = gunmetal
		b.both1(func(s float64) { b.box(0.085*s, 0.018, 0.15, 0.024, 0.02, 0.17) })
		b.box(0, 0.018, 0.09, 0.3, 0.02, 0.022)
		b.mat = armor
		b.plan(-0.09, -0.074, 1, 0, 0.2, [2]float64{0.17, 0.07}, [2]float64{0.17, 0.17}, [2]float64{0.09, 0.32}, [2]float64{-0.09, 0.32}, [2]float64{-0.17, 0.17}, [2]float64{-0.17, 0.07})
	})
	// The buttresses, one between each two doors, and the rams that hold the
	// doors.
	b.round(6, func(i int) {
		b.with(rotY(30), func() {
			b.mat = paint
			b.slab(-0.1, 0.1, [2]float64{0.44, 0.1}, [2]float64{1.07, 0.04}, [2]float64{1.07, 0.24}, [2]float64{0.7, 0.82}, [2]float64{0.6, 0.88}, [2]float64{0.44, 0.88})
			if !b.some() {
				return
			}
			b.mat = armor
			b.both1(func(s float64) {
				b.slab(0.1175*s-0.0175, 0.1175*s+0.0175, [2]float64{0.5, 0.2}, [2]float64{1.02, 0.1}, [2]float64{1.02, 0.2}, [2]float64{0.74, 0.64}, [2]float64{0.5, 0.64})
			})
			b.hazards(0, 0.13, 1.072, 0.19, 0.07, 0.014, 5)
			b.with(move(V(0, 0.53, 0.885)).mul(rotX(-32.5)), func() { b.seam(0.05, 0.3, glow) })
			b.mat = dark // a beacon on its head
			b.at(0, 0.87, 0.55, func() { b.disc(14, 0.045, 0.025) })
			b.mat = glowRed
			b.at(0, 0.91, 0.55, func() { b.ball(12, 0.032) })
		})
		b.both1(func(s float64) { b.ram(0.026, V(0.13*s, 0.42, 0.6), V(0.13*s, 0.94, 0.665)) })
	})
	// What stands in the bays between them.
	b.round(6, func(i int) {
		if i == 3 {
			return // the gantry's
		}
		switch i % 3 {
		case 0: // the bunker door
			b.mat = hullGrey
			b.taper(0, 0.36, 0.76, 0.4, 0.24, 0.3, 0.9, 0.82, 0)
			b.at(0, 0.35, 0.895, func() { b.ports(4, 0.075, 0.05, 0.05) })
			if b.some() {
				b.louvre(0, 0.485, 0.76, 0.26, 0.17)
			}
		case 1: // fuel
			if !b.some() {
				b.mat = foil
				b.box(0, 0.36, 0.8, 0.4, 0.2, 0.2)
				return
			}
			b.both1(func(s float64) {
				b.at(0.105*s, 0.24, 0.81, func() {
					b.mat = foil
					b.lathe(20, [2]float64{0.06, 0}, [2]float64{0.09, 0.03}, [2]float64{0.09, 0.24}, [2]float64{0.06, 0.29}, [2]float64{0, 0.3})
					b.mat = dark
					b.ring(20, 0.09, 0.055, 0.025, 0.005)
					b.ring(20, 0.09, 0.19, 0.025, 0.005)
				})
				b.mat = copper
				b.pipe(8, 0.018, V(0.105*s, 0.52, 0.81), V(0.105*s, 0.6, 0.76), V(0.09*s, 0.6, 0.45))
			})
		case 2: // the flame duct
			b.mat = dark
			b.slab(-0.2, 0.2, [2]float64{0.5, 0.24}, [2]float64{1.0, 0.12}, [2]float64{1.0, 0.24}, [2]float64{0.72, 0.5}, [2]float64{0.5, 0.5})
			if b.some() {
				b.with(move(V(0, 0.375, 0.862)).mul(rotX(42.9)), func() {
					b.louvre(0, 0, 0, 0.32, 0.31)
					b.mat = hazard
					b.small(func() { b.box(0, 0.006, 0.172, 0.36, 0.014, 0.02) })
				})
			}
		}
	})
	b.siloGantry()
	return b.finish(aoRays(lod), 0.42)
}

// siloGantry is the tower behind the shaft: its arm reaches over a door to
// feed and build the missile.
func (b *builder) siloGantry() {
	const h, w = 1.5, 0.095
	b.with(move(V(0, 0.2, -0.93)), func() {
		b.mat = concrete
		b.box(0, 0.0, 0, 0.32, 0.2, 0.3)
		if !b.some() {
			b.mat = armor
			b.box(0, h/2, 0, 0.2, h, 0.16)
		} else {
			b.mat = armor
			b.both(func() {
				b.rod(8, 0.02, V(w, 0.05, w*0.8), V(w, h, w*0.8))
				b.rod(8, 0.02, V(w, 0.05, -w*0.8), V(w, h, -w*0.8))
			})
			const n = 7
			for i := range n {
				y0, y1, s := h*float64(i)/n+0.05, h*float64(i+1)/n, w
				if i%2 == 1 {
					s = -w
				}
				b.mat = armor
				b.small(func() { b.box(0, y1, 0, 0.225, 0.02, 0.185) })
				b.mat = gunmetal
				b.rod(6, 0.009, V(-s, y0, w*0.8), V(s, y1, w*0.8))
				b.rod(6, 0.009, V(-s, y0, -w*0.8), V(s, y1, -w*0.8))
				b.both(func() { b.rod(6, 0.009, V(w, y0, s*0.8), V(w, y1, -s*0.8)) })
			}
			b.mat = copper
			b.pipe(10, 0.022, V(0.05, 0.05, 0), V(0.05, h-0.16, 0), V(0.05, h-0.16, 0.5))
		}
		b.mat = hazard // the arm
		b.taper(0, h-0.06, 0.24, 0.12, 0.11, 0.68, 0.9, 0.94, 0)
		b.mat = paint
		b.taper(0, h+0.06, -0.01, 0.27, 0.13, 0.25, 0.86, 0.86, 0)
		if !b.some() {
			return
		}
		b.mat = dark
		b.box(0, h+0.055, -0.2, 0.18, 0.12, 0.14)
		b.both(func() { // the yoke, an emitter at each end
			b.mat = gunmetal
			b.pipe(10, 0.024, V(0, h-0.07, 0.56), V(0.21, h-0.09, 0.6), V(0.27, h-0.12, 0.72))
			b.with(move(V(0.27, h-0.12, 0.72)).mul(rotY(-55)).mul(rotX(138)), func() { b.emitter(0.036) })
		})
		b.at(0, h+0.06, 0.12, func() { b.ports(3, 0.07, 0.045, 0.04) })
		b.mat = gunmetal
		b.rod(6, 0.009, V(0.08, h+0.12, -0.06), V(0.08, h+0.27, -0.06))
		b.mat = glowRed
		b.at(0.08, h+0.28, -0.06, func() { b.ball(10, 0.022) })
		b.whip(-0.08, h+0.12, -0.06, 0.32)
	})
}

// rocket is what the missiles share: r thick and l long, standing on its
// bell, the nose of its own material from sh on.
func (b *builder) rocket(r, l, sh, fin float64, nose Mat) {
	bell := l * 0.09
	b.mat = gunmetal
	b.lathe(24, [2]float64{r * 0.3, l * 0.05}, [2]float64{r * 0.62, 0}, [2]float64{r * 0.7, 0}, [2]float64{r * 0.42, bell})
	b.mat = engineHot
	b.at(0, l*0.035, 0, func() { b.with(rotX(180), func() { b.disc(18, r*0.42, 0.012) }) })
	b.mat = dark
	b.lathe(28, [2]float64{0, bell * 0.7}, [2]float64{r * 0.86, bell * 0.7}, [2]float64{r, bell * 1.1}, [2]float64{r, l * 0.16})
	b.mat = hullGrey
	b.lathe(28, [2]float64{r, l * 0.16}, [2]float64{r, l * 0.27})
	b.mat = paint
	b.lathe(28, [2]float64{r, l * 0.27}, [2]float64{r, l * 0.4})
	b.mat = hullGrey
	b.lathe(28, [2]float64{r, l * 0.4}, [2]float64{r, l * 0.6})
	b.mat = paint
	b.lathe(28, [2]float64{r, l * 0.6}, [2]float64{r, l * sh})
	// A nose that swells to a point: straight pieces along an ogive.
	b.mat = nose
	b.lathe(28, [2]float64{r, l * sh}, [2]float64{r * 0.93, l * (sh + (1-sh)*0.26)}, [2]float64{r * 0.76, l * (sh + (1-sh)*0.52)}, [2]float64{r * 0.46, l * (sh + (1-sh)*0.79)}, [2]float64{r * 0.16, l * (sh + (1-sh)*0.96)}, [2]float64{0, l})
	b.round(4, func(int) {
		b.with(rotY(45), func() {
			b.mat = paint
			b.slab(-r*0.05, r*0.05, [2]float64{r * 0.9, l * 0.05}, [2]float64{fin, l * 0.015}, [2]float64{fin, l * 0.12}, [2]float64{r * 0.9, l * 0.25})
			if b.some() {
				b.mat = paintDark
				b.slab(-r*0.035, r*0.035, [2]float64{r * 0.95, l * 0.52}, [2]float64{r + (fin-r)*0.8, l * 0.51}, [2]float64{r + (fin-r)*0.8, l * 0.55}, [2]float64{r * 0.95, l * 0.62})
			}
		})
	})
	b.exhaustAt(0, 0, 0)
	if !b.some() {
		return
	}
	b.mat = black
	b.ring(28, r, l*0.262, l*0.012, r*0.012)
	b.ring(28, r, l*0.4, l*0.012, r*0.012)
	b.ring(28, r, l*0.592, l*0.012, r*0.012)
	if b.fine() {
		b.both(func() { // cable ducts up its flanks
			b.mat = armor
			b.box(r, l*0.38, 0, r*0.14, l*0.46, r*0.2)
			b.mat = steel
			for i := range 5 {
				b.with(move(V(r*1.06, l*(0.18+0.1*float64(i)), 0)).mul(rotZ(-90)), func() { b.disc(6, r*0.045, r*0.04) })
			}
		})
	}
}

// DoomsdayMissile is the planet killer, standing on its engine.
func DoomsdayMissile(lod int) *Model {
	b := newBuilder(lod, 0.018)
	b.maxLen = 0.45
	b.group = Body
	const r, l = 0.56, 3.6
	red := Mat{Col: [3]uint8{196, 34, 24}, Rough: 0.38}
	b.rocket(r, l, 0.68, 0.75, red)
	if b.some() {
		b.mat = black // the collar under the warhead, striped
		b.ring(28, r, l*0.645, l*0.036, 0.014)
		if b.fine() {
			b.mat = hazard
			b.sharp(func() {
				b.round(12, func(int) {
					b.with(move(V(0, l*0.663, r+0.012)).mul(rotZ(24)), func() { b.box(0, 0, 0, 0.13, l*0.031, 0.02) })
				})
			})
		}
		b.mat = glowRed
		b.ring(28, r*0.955, l*0.745, l*0.008, 0.016)
		b.round(4, func(int) { // sighting marks, and lit hatches below
			b.at(0, l*0.5, r-0.004, func() {
				b.mat = dark
				b.small(func() { b.box(0, 0, 0, 0.2, 0.26, 0.03) })
				b.mat = glowWarm
				b.small(func() { b.box(0, 0.06, 0.012, 0.11, 0.035, 0.03) })
			})
		})
	}
	return b.finish(aoRays(lod), 0.6)
}

// DoomsdayCrosser is the one for other planets: a slimmer core with a white and
// violet nose, on four boosters that lift it out to orbit.
func DoomsdayCrosser(lod int) *Model {
	b := newBuilder(lod, 0.018)
	b.maxLen = 0.45
	b.group = Body
	const r, l = 0.42, 3.75
	violet := Mat{Col: [3]uint8{112, 58, 196}, Rough: 0.35}
	b.rocket(r, l, 0.74, 0.5, violet)
	b.round(4, func(int) {
		b.at(0, 0, r+0.17, func() {
			b.mat = gunmetal
			b.lathe(16, [2]float64{0.07, 0.05}, [2]float64{0.13, 0}, [2]float64{0.14, 0}, [2]float64{0.09, 0.16})
			b.mat = hullGrey
			b.lathe(18, [2]float64{0, 0.12}, [2]float64{0.155, 0.12}, [2]float64{0.155, 1.0})
			b.mat = paint
			b.lathe(18, [2]float64{0.155, 1.0}, [2]float64{0.155, 1.3})
			b.mat = hullGrey
			b.lathe(18, [2]float64{0.155, 1.3}, [2]float64{0.155, 1.62}, [2]float64{0.11, 1.86}, [2]float64{0, 2.04})
			if b.some() {
				b.mat = black
				b.ring(18, 0.155, 0.98, 0.04, 0.008)
				b.mat = dark // what holds it to the core
				b.small(func() {
					b.box(0, 0.4, -0.16, 0.12, 0.08, 0.1)
					b.box(0, 1.45, -0.16, 0.12, 0.08, 0.1)
				})
			}
		})
	})
	if b.some() {
		b.mat = black // the collar under the warhead, striped
		b.ring(28, r, l*0.695, l*0.036, 0.012)
		if b.fine() {
			b.mat = hazard
			b.sharp(func() {
				b.round(10, func(int) {
					b.with(move(V(0, l*0.713, r+0.01)).mul(rotZ(24)), func() { b.box(0, 0, 0, 0.11, l*0.031, 0.018) })
				})
			})
		}
		b.mat = glow
		b.ring(28, r*0.95, l*0.8, l*0.008, 0.014)
		b.ring(28, r, l*0.56, l*0.01, 0.012)
	}
	return b.finish(aoRays(lod), 0.6)
}

// Interceptor is the missile that stops them: a needle with steering jets.
func Interceptor(lod int) *Model {
	b := newBuilder(lod, 0.014)
	b.maxLen = 0.45
	b.group = Body
	const r, l = 0.3, 3.4
	b.rocket(r, l, 0.72, 0.62, hullGrey)
	if b.some() {
		b.mat = glow
		b.ring(28, r, l*0.7, l*0.014, 0.012)
		b.mat = black // the seeker's window
		b.at(0, l*0.965, 0, func() { b.ball(12, r*0.2) })
		b.round(4, func(int) {
			b.mat = dark
			b.with(move(V(0, l*0.665, r-0.01)).mul(rotX(90)), func() { b.disc(10, 0.05, 0.03) })
		})
	}
	return b.finish(aoRays(lod), 0.6)
}

// AegisBattery is the anti-nuke launcher: three canisters aslant in a wedge
// of armor, their lids thrown back, and the radar that finds their target
// under a white dome behind.
func AegisBattery(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.17
	b.group = Body
	b.slabFoot(2.12, 2.12)
	const c = 0.24
	b.mat = armor
	b.plan(0.05, 0.3, 0.95, 0, 0, sym([2]float64{1 - c, 1.0}, [2]float64{1.0, 1 - c}, [2]float64{1.0, c - 1}, [2]float64{1 - c, -1.0})...)
	// The wedge.
	b.mat = paint
	b.slab(-0.84, 0.84, [2]float64{-0.12, 0.28}, [2]float64{0.9, 0.28}, [2]float64{0.9, 0.42}, [2]float64{0.24, 0.976}, [2]float64{-0.02, 0.976}, [2]float64{-0.12, 0.8})
	b.both(func() {
		b.mat = armor // its cheeks
		b.slab(0.84, 0.92, [2]float64{-0.06, 0.28}, [2]float64{0.84, 0.28}, [2]float64{0.84, 0.37}, [2]float64{0.24, 0.87}, [2]float64{0.02, 0.87}, [2]float64{-0.06, 0.72})
		if !b.some() {
			return
		}
		b.with(move(V(0.921, 0.5, 0.26)).mul(rotY(90)), func() { b.seam(0.42, 0.04, glow) })
		b.with(move(V(0.921, 0.36, 0.35)).mul(rotY(90)), func() { b.hazards(0, 0, 0, 0.8, 0.055, 0.012, 11) })
	})
	b.with(move(V(0, 0.698, 0.57)).mul(rotX(40)), func() { // +Y out of the slope, -Z up along it
		for i := -1; i <= 1; i++ {
			b.at(0.53*float64(i), 0, 0, func() { b.canister(0.215, 0.24) })
		}
		if b.some() {
			b.both(func() {
				b.mat = dark
				b.small(func() { b.box(0.265, 0.02, 0.0, 0.05, 0.04, 0.62) })
				b.mat = glow
				b.small(func() { b.box(0.265, 0.042, 0.0, 0.02, 0.012, 0.5) })
			})
		}
	})
	if b.some() {
		b.hazards(0, 0.35, 0.903, 1.6, 0.06, 0.014, 19)
		b.with(move(V(0, 0.175, 0.977)).mul(rotX(-11)), func() { // the front: two hatches and a strip of windows
			b.ports(5, 0.09, 0.06, 0.045)
			b.both(func() {
				b.at(0.5, 0, 0, func() {
					b.mat = hullGrey
					b.plate(0.3, 0.17, 0.02)
				})
			})
		})
	}
	// The radar.
	b.at(0, 0.28, -0.56, func() {
		b.mat = paintDark
		b.lathe(8, [2]float64{0.42, 0}, [2]float64{0.42, 0.16}, [2]float64{0.34, 0.34}, [2]float64{0, 0.34})
		b.mat = gunmetal
		b.at(0, 0.34, 0, func() { b.lathe(32, [2]float64{0.33, 0}, [2]float64{0.33, 0.07}, [2]float64{0, 0.07}) })
		b.mat = hullGrey
		b.at(0, 0.62, 0, func() {
			b.lathe(32, [2]float64{0.29, -0.23}, [2]float64{0.35, -0.12}, [2]float64{0.37, 0}, [2]float64{0.35, 0.12}, [2]float64{0.29, 0.23}, [2]float64{0.2, 0.311}, [2]float64{0.1, 0.356}, [2]float64{0, 0.37})
			if b.some() {
				b.mat = paint
				b.ring(32, 0.364, -0.055, 0.075, 0.008)
				b.mat = glow
				b.ring(32, 0.36, 0.045, 0.02, 0.008)
				b.mat = glowRed
				b.at(0, 0.38, 0, func() { b.ball(10, 0.028) })
			}
		})
	})
	b.both(func() {
		// Power beside the dome, and an emitter that makes the interceptors.
		if !b.some() {
			b.mat = glow
			b.box(0.72, 0.45, -0.63, 0.18, 0.34, 0.5)
			return
		}
		for i := range 2 {
			b.at(0.72, 0.29, -0.78+0.3*float64(i), func() { b.cell(0.1, 0.34, 3) })
		}
		b.mat = dark
		b.box(0.72, 0.32, -0.63, 0.3, 0.07, 0.62)
		b.mat = copper
		b.pipe(8, 0.018, V(0.62, 0.36, -0.63), V(0.5, 0.36, -0.63), V(0.38, 0.4, -0.6))
		b.mat = gunmetal
		b.at(0.9, 0.24, 0.93, func() {
			b.lathe(16, [2]float64{0.07, 0}, [2]float64{0.07, 0.08}, [2]float64{0.045, 0.11}, [2]float64{0.045, 0.2}, [2]float64{0, 0.2})
		})
		b.mat = hazard
		b.rod(10, 0.028, V(0.9, 0.42, 0.93), V(0.93, 0.8, 0.98))
		b.mat = gunmetal
		b.at(0.93, 0.8, 0.98, func() { b.ball(12, 0.045) })
		b.with(move(V(0.93, 0.8, 0.98)).mul(rotY(-125)).mul(rotX(72)), func() { b.emitter(0.04) })
	})
	if b.some() {
		b.whip(0.3, 0.976, 0.02, 0.45)
		b.louvre(0, 0.31, -0.94, 0.5, 0.08)
	}
	return b.finish(aoRays(lod), 0.42)
}

// canister is a launch tube standing l out of its armor on +Y, its lid open
// toward -Z.
func (b *builder) canister(r, l float64) {
	b.mat = gunmetal
	b.lathe(28, [2]float64{r * 1.12, -0.03}, [2]float64{r * 1.12, l * 0.3}, [2]float64{r, l * 0.4}, [2]float64{r, l}, [2]float64{r * 0.8, l}, [2]float64{r * 0.77, l * 0.9})
	b.mat = black
	b.lathe(28, [2]float64{r * 0.77, l * 0.9}, [2]float64{r * 0.77, 0.02}, [2]float64{0, 0.02})
	if b.some() {
		b.mat = glow
		b.ring(28, r, l*0.62, l*0.1, 0.008)
		b.mat = hazard
		b.ring(28, r, l*0.84, l*0.14, 0.006)
		b.mat = steel
		b.cylX(12, 0, l*0.95, -r*1.1, 0.032, r*0.9)
	}
	b.with(move(V(0, l, -r*1.12)).mul(rotX(-104)).mul(move(V(0, 0, r*1.08))), func() { // -Y was the inner face when shut
		b.mat = paint
		b.lathe(28, [2]float64{0, 0}, [2]float64{r * 0.96, 0}, [2]float64{r * 1.04, 0.02}, [2]float64{r * 1.04, 0.045}, [2]float64{r * 0.8, 0.075}, [2]float64{0, 0.075})
		if b.some() {
			b.mat = dark
			b.with(rotX(180), func() { b.disc(28, r*0.76, 0.02) })
			b.mat = hazard
			b.small(func() { b.box(0, 0.076, 0, r*1.1, 0.012, r*0.2) })
		}
	})
}
