package lookgen

// The satellites and platforms of the orbital layer. Like the first ones
// (orbital.go) they float: the middle of each hangs at about y 0.45, solar
// wings reach out along X, and engines sit at the back.

const satY = 0.45

// drum is an upright satellite body: a painted can of radius r from y0 to y1
// with chamfered rims, plated and lit all round.
func (b *builder) drum(r, y0, y1 float64, n int) {
	h := y1 - y0
	b.mat = paint
	b.at(0, y0, 0, func() {
		b.lathe(36, [2]float64{0, 0}, [2]float64{r * 0.72, 0}, [2]float64{r, h * 0.18}, [2]float64{r, h * 0.82}, [2]float64{r * 0.72, h}, [2]float64{0, h})
	})
	if !b.some() {
		return
	}
	b.at(0, (y0+y1)/2, 0, func() {
		b.round(n, func(i int) {
			b.mat = armor
			if i%2 == 0 {
				b.mat = paintDark
			}
			w := 4.4 * r / float64(n)
			b.box(0, 0, r*0.985, w, h*0.5, r*0.07)
			if i%2 == 0 {
				b.mat = glow
				b.box(0, 0, r*1.025, w*0.55, h*0.05, r*0.02)
			}
		})
	})
}

// wings are a pair of solar wings on a boom, from x0 out to x1, w deep.
func (b *builder) wings(x0, x1, y, z, w float64, n int) {
	b.both(func() {
		b.fold(Joint{Slide: V(-0.4*x0, 0, 0), From: 0.08, Till: 0.3}, func() {
			b.mat = gunmetal
			b.rod(10, 0.03, V(x0*0.4, y, z), V(x0+0.06, y, z))
			if b.some() {
				b.cylX(14, x0-0.02, y, z, 0.05, 0.05)
			}
			b.with(move(V(x0, y, z)).mul(rotX(8)), func() { b.leaf(0, x1-x0, 0, 0, w, n, 0.18, 0.66) })
		})
	})
}

// Probe is the small eye that goes ahead: a lens in front of a tank.
func Probe(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.14
	b.group = Body
	b.noseUp()
	b.ahead(0, satY, -0.5, func() { // +Y forward
		b.mat = paint
		b.lathe(28, [2]float64{0, 0}, [2]float64{0.16, 0}, [2]float64{0.26, 0.12}, [2]float64{0.26, 0.6}, [2]float64{0.2, 0.7}, [2]float64{0, 0.7})
		b.mat = dark
		b.at(0, 0.68, 0, func() {
			b.lathe(28, [2]float64{0.2, 0}, [2]float64{0.24, 0.05}, [2]float64{0.24, 0.3}, [2]float64{0.2, 0.32}, [2]float64{0.18, 0.2}, [2]float64{0, 0.2})
		})
		b.mat = glow
		b.at(0, 0.87, 0, func() {
			b.lathe(24, [2]float64{0.17, 0}, [2]float64{0.13, 0.06}, [2]float64{0, 0.09})
		})
		if b.some() {
			b.mat = foil
			b.band(28, 0.26, 0.2, 0.1, 0.012)
			b.mat = hazard
			b.band(28, 0.26, 0.46, 0.03, 0.014)
			b.mat = armor
			b.round(3, func(int) { b.box(0, 0.42, 0.27, 0.1, 0.36, 0.04) })
		}
	})
	b.astern(0, satY, -0.46, func() { b.engine(0.13, 0.2, engineIon) })
	b.wings(0.4, 0.98, satY, -0.2, 0.34, 3)
	b.whip(0.1, satY+0.22, -0.1, 0.5)
	b.whip(-0.1, satY+0.22, -0.1, 0.35)
	return b.finish(aoRays(lod), 0.4)
}

// Watcher is the radar satellite: a drum with a wide dish turned to the
// ground and a small one that listens along the orbit.
func Watcher(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.14
	b.group = Body
	b.drum(0.36, satY, satY+0.4, 6)
	b.with(move(V(0, satY+0.02, 0)).mul(rotX(180)), func() {
		b.mat = gunmetal
		b.lathe(20, [2]float64{0.16, 0}, [2]float64{0.1, 0.08}, [2]float64{0, 0.08})
		b.at(0, 0.05, 0, func() { b.umbrella(0.62, 0.5, 0.45, 0.8) })
	})
	b.fold(Joint{Slide: V(0, -0.2, 0), From: 0.5, Till: 0.7}, func() {
		b.mat = gunmetal
		b.rod(12, 0.04, V(0, satY+0.38, 0), V(0, satY+0.62, 0))
		b.fold(Joint{At: V(0, satY+0.6, 0.02), Axis: V(1, 0, 0), Fold: -62, From: 0.62, Till: 0.92}, func() {
			b.with(move(V(0, satY+0.6, 0.02)).mul(rotX(62)), func() { b.umbrella(0.3, 0.6, 0.66, 0.88) })
		})
	})
	b.wings(0.5, 1.5, satY+0.22, 0, 0.44, 5)
	b.astern(0, satY+0.2, -0.34, func() { b.engine(0.1, 0.16, engineIon) })
	return b.finish(aoRays(lod), 0.45)
}

// WatchTower is the advanced radar satellite: three great dishes around a
// long spine, one down and two out.
func WatchTower(lod int) *Model {
	b := newBuilder(lod, 0.008)
	b.maxLen = 0.13
	b.group = Body
	b.drum(0.28, satY-0.08, satY+0.62, 8)
	b.mat = gunmetal
	b.at(0, satY+0.6, 0, func() {
		b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.12, 0.08}, [2]float64{0.08, 0.3}, [2]float64{0.03, 0.62}, [2]float64{0, 0.64})
		if b.some() {
			b.mat = glowRed
			b.at(0, 0.64, 0, func() { b.ball(10, 0.035) })
			b.mat = hazard
			b.band(20, 0.085, 0.26, 0.04, 0.014)
		}
	})
	b.with(move(V(0, satY-0.06, 0)).mul(rotX(180)), func() { b.dish(0.5) })
	b.round(3, func(int) {
		b.mat = gunmetal
		b.rod(14, 0.045, V(0, satY+0.3, 0.24), V(0, satY+0.38, 0.58))
		if b.some() {
			b.mat = foil
			b.at(0, satY+0.3, 0.42, func() { b.ball(16, 0.085) })
		}
		b.with(move(V(0, satY+0.38, 0.55)).mul(rotX(74)), func() { b.dish(0.46) })
		b.with(rotY(60), func() { // a solar leaf between each two
			b.with(rotY(-90), func() {
				b.mat = gunmetal
				b.rod(10, 0.028, V(0.2, satY+0.2, 0), V(0.46, satY+0.2, 0))
				b.panels(0.44, 1.24, satY+0.2, 0, 0.36, 4)
			})
		})
	})
	return b.finish(aoRays(lod), 0.45)
}

// SunCatcher is the solar array: a slim power core between four long wings.
func SunCatcher(lod int) *Model {
	b := newBuilder(lod, 0.008)
	b.maxLen = 0.13
	b.group = Body
	b.ahead(0, satY, -0.7, func() {
		b.mat = paint
		b.lathe(28, [2]float64{0, 0}, [2]float64{0.1, 0}, [2]float64{0.16, 0.08}, [2]float64{0.16, 1.3}, [2]float64{0.1, 1.4}, [2]float64{0, 1.4})
		if b.some() {
			b.mat = foil
			b.band(28, 0.16, 0.5, 0.14, 0.02)
			b.band(28, 0.16, 0.78, 0.14, 0.02)
			b.mat = glowWarm
			b.band(28, 0.16, 0.68, 0.05, 0.012)
			b.mat = dark
			b.band(28, 0.16, 0.12, 0.06, 0.016)
			b.band(28, 0.16, 1.2, 0.06, 0.016)
		}
	})
	b.at(0, satY+0.13, 0, func() { // the converter on top
		b.mat = armor
		b.taper(0, 0.05, 0, 0.26, 0.12, 0.36, 0.7, 0.8, 0)
		if b.some() {
			b.mat = glow
			b.box(0, 0.113, 0, 0.05, 0.012, 0.22)
		}
	})
	b.wings(0.28, 1.62, satY, 0.4, 0.62, 7)
	b.wings(0.28, 1.62, satY, -0.4, 0.62, 7)
	b.astern(0, satY, -0.68, func() { b.engine(0.09, 0.14, engineIon) })
	return b.finish(aoRays(lod), 0.4)
}

// Orbitwright is the orbital fabricator: a cab with two arms that reach down.
func Orbitwright(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.14
	b.group = Body
	const y = satY + 0.1
	b.mat = paint
	b.plan(y-0.2, y+0.2, 0.86, 0, 0, sym([2]float64{0.24, 0.46}, [2]float64{0.4, 0.2}, [2]float64{0.4, -0.3}, [2]float64{0.28, -0.46})...)
	b.mat = foil
	b.both(func() {
		b.ahead(0.44, y-0.02, -0.4, func() {
			b.lathe(20, [2]float64{0, 0}, [2]float64{0.09, 0.03}, [2]float64{0.12, 0.1}, [2]float64{0.12, 0.42}, [2]float64{0.09, 0.5}, [2]float64{0, 0.52})
		})
	})
	if b.some() {
		b.mat = glass
		b.slab(-0.16, 0.16, [2]float64{0.36, y + 0.05}, [2]float64{0.47, y - 0.02}, [2]float64{0.4, y + 0.16}, [2]float64{0.3, y + 0.21})
		b.mat = hazard
		b.box(0, y+0.202, -0.1, 0.4, 0.02, 0.08)
		b.mat = armor
		b.box(0, y+0.21, -0.28, 0.34, 0.06, 0.2)
		b.mat = glowBuild
		b.box(0, y+0.245, -0.28, 0.18, 0.015, 0.05)
	}
	b.both(func() { // arms, out in front and down
		sh, el, wr := V(0.26, y-0.12, 0.3), V(0.36, y+0.1, 0.72), V(0.2, y-0.2, 0.98)
		b.fold(Joint{At: sh, Axis: V(1, 0, 0), Fold: -128, From: 0.5, Till: 0.8}, func() {
			b.mat = gunmetal
			b.rod(12, 0.045, sh, el)
			b.mat = hazard
			b.at(el.X, el.Y, el.Z, func() { b.ball(16, 0.06) })
			b.fold(Joint{At: el, Axis: V(1, 0, 0), Fold: 100, From: 0.66, Till: 0.95}, func() {
				b.mat = gunmetal
				b.rod(12, 0.036, el, wr)
				b.with(move(wr).mul(rotX(150)), func() { b.emitter(0.055) })
			})
		})
	})
	b.wings(0.62, 1.3, y+0.08, -0.12, 0.42, 4)
	b.astern(0, y, -0.4, func() { b.engine(0.13, 0.2, engineIon) })
	b.whip(0.2, y+0.2, -0.3, 0.45)
	return b.finish(aoRays(lod), 0.4)
}

// StarYard is the orbital factory: a ring of docks around a core, with an arm
// over each opening. What it builds drops out of the middle of the ring.
func StarYard(lod int) *Model {
	b := newBuilder(lod, 0.006)
	b.maxLen = 0.12
	b.group = Body
	const y = 0.32
	b.mat = armor
	b.at(0, y-0.1, 0, func() { // the ring, square in section
		b.lathe(48, [2]float64{0.7, 0}, [2]float64{0.92, 0}, [2]float64{0.98, 0.06}, [2]float64{0.98, 0.18}, [2]float64{0.92, 0.24}, [2]float64{0.7, 0.24}, [2]float64{0.66, 0.18}, [2]float64{0.66, 0.06}, [2]float64{0.7, 0})
	})
	b.drum(0.25, y-0.14, y+0.3, 6)
	b.round(6, func(i int) {
		b.mat = gunmetal // spokes
		b.box(0, y+0.02, 0.45, 0.07, 0.07, 0.46)
		if b.some() {
			b.mat = paint
			b.box(0, y+0.15, 0.82, 0.3, 0.07, 0.2)
			b.mat = glow
			b.box(0, y+0.02, 0.985, 0.2, 0.035, 0.02)
			b.with(rotY(30), func() {
				b.mat = paintDark
				b.taper(0, y+0.02, 0.965, 0.32, 0.17, 0.09, 0.9, 0.8, 0)
				b.stripes(0, y+0.145, 0.82, 0.3, 0.02, 0.1, 6)
			})
		}
		if i%2 == 1 { // an arm with a welder, folded over the opening
			b.mat = hazard
			b.at(0, y+0.2, 0.8, func() {
				b.lathe(18, [2]float64{0.08, 0}, [2]float64{0.08, 0.07}, [2]float64{0.05, 0.1}, [2]float64{0, 0.1})
			})
			el, wr := V(0, y+0.55, 0.7), V(0, y+0.42, 0.42)
			b.mat = gunmetal
			b.rod(12, 0.036, V(0, y+0.26, 0.8), el)
			b.rod(12, 0.03, el, wr)
			b.mat = hazard
			b.at(el.X, el.Y, el.Z, func() { b.ball(14, 0.046) })
			b.with(move(wr).mul(rotX(180)), func() { b.emitter(0.034) })
		}
	})
	b.mat = gunmetal // the mast and its light
	b.at(0, y+0.3, 0, func() {
		b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.06, 0.06}, [2]float64{0.04, 0.24}, [2]float64{0, 0.24})
		b.mat = glowRed
		b.at(0, 0.25, 0, func() { b.ball(10, 0.032) })
	})
	b.round(4, func(int) { // solar leaves outside the ring
		b.with(rotY(45), func() {
			b.mat = gunmetal
			b.rod(10, 0.025, V(0.94, y+0.02, 0), V(1.08, y+0.02, 0))
			b.panels(1.06, 1.6, y+0.02, 0, 0.34, 3)
		})
	})
	b.with(move(V(0, y-0.12, 0)).mul(rotX(180)), func() { b.engine(0.15, 0.12, engineIon) })
	return b.finish(aoRays(lod), 0.35)
}

// Bastion is the orbital defense platform: a heavy hex plate with twin guns on
// top and a lens underneath for what is on the ground.
func Bastion(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.13
	b.group = Body
	const y = 0.36
	b.mat = armor
	b.at(0, y-0.12, 0, func() {
		b.lathe(6, [2]float64{0, 0}, [2]float64{0.56, 0}, [2]float64{0.82, 0.1}, [2]float64{0.82, 0.2}, [2]float64{0.6, 0.28}, [2]float64{0, 0.28})
	})
	b.round(6, func(i int) {
		b.mat = paint
		b.with(rotY(30), func() {
			b.taper(0, y-0.01, 0.76, 0.42, 0.17, 0.12, 0.86, 0.7, 0)
			if b.some() {
				b.mat = glow
				b.box(0, y-0.01, 0.823, 0.22, 0.025, 0.012)
			}
		})
		if i%2 == 0 {
			b.with(rotY(30), func() { // fuel and power between the leaves
				b.mat = gunmetal
				b.rod(10, 0.03, V(0, y, 0.74), V(0, y, 0.95))
				b.with(rotY(-90), func() { b.panels(0.94, 1.5, y, 0, 0.4, 3) })
			})
		} else if b.some() {
			b.mat = foil
			b.at(0, y-0.02, 0.9, func() { b.ball(16, 0.1) })
		}
	})
	b.with(move(V(0, y-0.1, 0)).mul(rotX(180)), func() {
		b.mat = dark
		b.lathe(32, [2]float64{0.3, 0}, [2]float64{0.26, 0.12}, [2]float64{0.26, 0.2}, [2]float64{0.21, 0.2}, [2]float64{0.18, 0.12}, [2]float64{0, 0.12})
		b.mat = glow
		b.at(0, 0.12, 0, func() { b.lathe(24, [2]float64{0.17, 0}, [2]float64{0.1, 0.05}, [2]float64{0, 0.07}) })
	})
	b.group = Turret
	b.mat = dark
	b.at(0, y+0.15, 0, func() { b.disc(28, 0.34, 0.05) })
	b.mat = paint
	b.plan(y+0.2, y+0.44, 0.8, 0, -0.04, sym([2]float64{0.16, 0.3}, [2]float64{0.32, 0.12}, [2]float64{0.32, -0.24}, [2]float64{0.18, -0.36})...)
	if b.some() {
		b.mat = paintDark
		b.box(0, y+0.45, -0.08, 0.26, 0.05, 0.26)
		b.mat = glowRed
		b.box(0, y+0.36, 0.215, 0.12, 0.03, 0.03)
	}
	b.both(func() {
		b.mat = armor
		b.box(0.34, y+0.32, 0, 0.12, 0.2, 0.34)
	})
	b.group = Barrel
	b.both(func() {
		b.at(0.34, y+0.34, 0.1, func() { b.with(rotX(90), func() { b.gun(0.045, 0.68, true) }) })
	})
	b.group = Body
	return b.finish(aoRays(lod), 0.4)
}

// LongLance is the railgun satellite: two rails longer than its hull.
func LongLance(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.13
	b.group = Body
	b.mat = paint
	b.plan(satY-0.17, satY+0.17, 0.88, 0, 0, sym([2]float64{0.18, 0.2}, [2]float64{0.32, 0}, [2]float64{0.32, -0.5}, [2]float64{0.2, -0.72})...)
	if b.some() {
		b.both(func() {
			b.mat = armor
			b.slab(0.29, 0.34, [2]float64{-0.46, satY - 0.09}, [2]float64{-0.02, satY - 0.09}, [2]float64{-0.08, satY + 0.1}, [2]float64{-0.46, satY + 0.1})
			b.mat = copper
			b.pipe(8, 0.018, V(0.1, satY+0.16, -0.5), V(0.12, satY+0.24, -0.2), V(0.1, satY+0.14, 0.24))
		})
		b.mat = foil
		b.at(0, satY-0.2, -0.36, func() { b.ball(20, 0.14) })
		b.mat = glow
		b.box(0, satY+0.155, -0.42, 0.18, 0.02, 0.26)
	}
	b.group = Barrel
	b.both(func() {
		b.mat = gunmetal
		b.box(0.075, satY, 0.86, 0.05, 0.13, 1.5)
		b.mat = paintDark
		b.box(0.1, satY, 0.4, 0.08, 0.19, 0.5)
	})
	b.mat = glow
	b.box(0, satY, 0.8, 0.045, 0.03, 1.36)
	if b.some() {
		b.mat = dark
		for i := range 5 {
			b.box(0, satY, 0.72+0.19*float64(i), 0.24, 0.17, 0.05)
		}
		b.mat = hazard
		b.box(0, satY, 1.6, 0.22, 0.15, 0.03)
	}
	b.muzzleAt(0, satY, 1.7)
	b.group = Body
	b.both(func() { b.astern(0.14, satY, -0.66, func() { b.engine(0.11, 0.2, engineIon) }) })
	b.wings(0.46, 1.3, satY, -0.3, 0.5, 4)
	return b.finish(aoRays(lod), 0.4)
}

// Leviathan is the orbital battleship: a long armored hull with a gun house on
// each quarter and a great lens in its belly.
func Leviathan(lod int) *Model {
	b := newBuilder(lod, 0.006)
	b.maxLen = 0.12
	b.group = Body
	const y = satY
	b.mat = paint
	b.plan(y-0.16, y+0.12, 0.92, 0, 0, sym([2]float64{0.1, 1.16}, [2]float64{0.3, 0.7}, [2]float64{0.42, 0.1}, [2]float64{0.42, -0.62}, [2]float64{0.3, -0.96})...)
	b.mat = armor
	b.plan(y+0.1, y+0.24, 0.84, 0, 0, sym([2]float64{0.12, 0.72}, [2]float64{0.26, 0.3}, [2]float64{0.28, -0.6}, [2]float64{0.2, -0.8})...)
	b.mat = dark
	b.plan(y-0.26, y-0.14, 1.12, 0, 0, sym([2]float64{0.08, 0.86}, [2]float64{0.26, 0.3}, [2]float64{0.26, -0.7}, [2]float64{0.18, -0.84})...)
	b.mat = paintDark // bridge
	b.taper(0, y+0.32, -0.42, 0.3, 0.2, 0.36, 0.7, 0.74, -0.03)
	if b.some() {
		b.mat = glowWarm
		b.box(0, y+0.35, -0.245, 0.17, 0.03, 0.02)
		b.mat = gunmetal
		b.with(move(V(0, y+0.42, -0.48)).mul(rotX(-24)), func() { b.dish(0.13) })
		b.both(func() {
			b.mat = armor
			for i := range 4 {
				b.box(0.415, y-0.01, -0.52+0.26*float64(i), 0.05, 0.16, 0.2)
			}
			b.mat = glow
			b.box(0.446, y-0.01, -0.13, 0.012, 0.022, 0.9)
			b.mat = hazard
			b.box(0.2, y+0.122, 0.62, 0.1, 0.012, 0.16)
		})
		b.whip(0.12, y+0.24, -0.66, 0.5)
		b.whip(-0.12, y+0.24, -0.66, 0.34)
	}
	b.with(move(V(0, y-0.24, 0.06)).mul(rotX(180)), func() { // the belly lens
		b.mat = gunmetal
		b.lathe(32, [2]float64{0.24, 0}, [2]float64{0.24, 0.06}, [2]float64{0.19, 0.14}, [2]float64{0.16, 0.14}, [2]float64{0.14, 0.08}, [2]float64{0, 0.08})
		b.mat = glow
		b.at(0, 0.08, 0, func() { b.lathe(24, [2]float64{0.13, 0}, [2]float64{0.08, 0.04}, [2]float64{0, 0.055}) })
	})
	b.both(func() { // engines
		b.mat = armor
		b.taper(0.36, y-0.03, -0.86, 0.22, 0.24, 0.34, 0.86, 0.9, 0)
		b.astern(0.36, y-0.03, -1.0, func() { b.engine(0.1, 0.2, engineIon) })
		b.astern(0.12, y-0.02, -0.92, func() { b.engine(0.09, 0.18, engineIon) })
		b.with(move(V(0.4, y+0.02, -0.34)).mul(rotZ(16)), func() { b.panels(0, 0.62, 0, 0, 0.42, 3) })
	})
	b.muzzleAt(0, y-0.4, 0.06)
	house := func(g Group, x, y, z float64) { // each turns, and tilts its guns
		b.group = g
		b.at(x, y+0.12, z, func() {
			b.mat = dark
			b.disc(20, 0.13, 0.03)
			b.mat = paint
			b.taper(0, 0.09, 0, 0.2, 0.12, 0.22, 0.74, 0.8, -0.02)
			b.group = g + 1
			b.both1(func(s float64) {
				b.ahead(0.045*s, 0.09, 0.09, func() { b.gun(0.018, 0.26, false) })
			})
		})
	}
	house(Turret, 0, y, 0.84)
	house(Turret2, 0, y, 0.5)
	house(Turret3, 0.31, y+0.02, -0.02)
	house(Turret4, -0.31, y+0.02, -0.02)
	return b.finish(aoRays(lod), 0.35)
}
