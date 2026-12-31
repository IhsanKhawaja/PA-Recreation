package lookgen

// panels is a solar wing along +X from x0 to x1, w deep, in n cells.
func (b *builder) panels(x0, x1, y, z, w float64, n int) {
	b.mat = gunmetal
	b.box((x0+x1)/2, y, z, x1-x0, 0.018, w)
	b.mat = solar
	l := (x1 - x0) / float64(n)
	if !b.some() {
		b.box((x0+x1)/2, y+0.012, z, (x1-x0)*0.97, 0.01, w*0.94)
		return
	}
	for i := range n {
		for k := range 2 {
			b.box(x0+l*(float64(i)+0.5), y+0.012, z+w*(float64(k)*0.5-0.25), l*0.92, 0.01, w*0.46)
		}
	}
}

// Dart is the orbital fighter: a gun pod between two solar wings.
func Dart(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.14
	b.group = Body
	b.noseUp()
	const y = 0.45
	b.mat = paint
	oct := func(w, h, dy float64) [][2]float64 {
		return [][2]float64{{-w, y + dy - h*0.45}, {-w * 0.5, y + dy - h}, {w * 0.5, y + dy - h}, {w, y + dy - h*0.45}, {w, y + dy + h*0.45}, {w * 0.5, y + dy + h}, {-w * 0.5, y + dy + h}, {-w, y + dy + h*0.45}}
	}
	b.loft(pts2(oct(0.32, 0.22, 0), -0.4), pts2(oct(0.36, 0.25, 0), 0.1))
	b.loft(pts2(oct(0.36, 0.25, 0), 0.1), pts2(oct(0.15, 0.12, -0.03), 0.66))
	b.mat = foil
	b.loft(pts2(oct(0.24, 0.17, 0), -0.58), pts2(oct(0.32, 0.22, 0), -0.4))
	if b.some() {
		b.mat = glass
		b.slab(-0.12, 0.12, [2]float64{0.08, y + 0.24}, [2]float64{0.5, y + 0.12}, [2]float64{0.38, y + 0.22}, [2]float64{0.18, y + 0.31}, [2]float64{0.08, y + 0.3})
		b.both(func() {
			b.mat = armor
			b.slab(0.34, 0.39, [2]float64{-0.34, y - 0.1}, [2]float64{0.08, y - 0.1}, [2]float64{0.02, y + 0.1}, [2]float64{-0.34, y + 0.1})
			b.mat = glow
			b.box(0.394, y, -0.14, 0.01, 0.022, 0.24)
			b.mat = foil // propellant tanks
			b.ahead(0.17, y-0.24, -0.42, func() {
				b.lathe(18, [2]float64{0, 0}, [2]float64{0.06, 0.02}, [2]float64{0.075, 0.06}, [2]float64{0.075, 0.26}, [2]float64{0.06, 0.3}, [2]float64{0, 0.32})
			})
			b.mat = gunmetal // thruster quads
			for _, z := range []float64{-0.36, 0.34} {
				b.with(move(V(0.26, y+0.17, z)).mul(rotZ(-45)), func() {
					b.box(0, 0, 0, 0.06, 0.05, 0.06)
					b.lathe(10, [2]float64{0, 0.02}, [2]float64{0.014, 0.03}, [2]float64{0.028, 0.07}, [2]float64{0.022, 0.07}, [2]float64{0, 0.04})
				})
			}
		})
	}
	b.astern(0, y, -0.56, func() { b.engine(0.15, 0.24, engineIon) })
	b.both(func() {
		b.fold(Joint{Slide: V(-0.12, 0, 0), From: 0.1, Till: 0.3}, func() {
			b.mat = gunmetal
			b.rod(10, 0.03, V(0.3, y, -0.05), V(0.52, y, -0.05))
			b.with(move(V(0.5, y, -0.05)).mul(rotZ(7)), func() { b.leaf(0, 0.78, 0, 0, 0.52, 5, 0.2, 0.8) })
		})
	})
	b.group = Barrel
	b.both(func() { b.ahead(0.09, y-0.13, 0.42, func() { b.gun(0.028, 0.46, true) }) })
	return b.finish(aoRays(lod), 0.4)
}

// Sunlance is the laser satellite: a lens the size of a house hanging under
// a power core, with long solar wings.
func Sunlance(lod int) *Model {
	b := newBuilder(lod, 0.008)
	b.maxLen = 0.13
	b.group = Body
	const y = 0.45
	b.mat = paint
	b.at(0, y, 0, func() {
		b.lathe(40, [2]float64{0.3, 0}, [2]float64{0.46, 0.03}, [2]float64{0.5, 0.09}, [2]float64{0.5, 0.36}, [2]float64{0.44, 0.44}, [2]float64{0.3, 0.5}, [2]float64{0, 0.5})
	})
	b.with(move(V(0, y+0.03, 0)).mul(rotX(180)), func() { // the lens assembly, looking down
		b.mat = dark
		b.lathe(40, [2]float64{0.36, 0}, [2]float64{0.38, 0.1}, [2]float64{0.31, 0.2}, [2]float64{0.31, 0.34}, [2]float64{0.35, 0.36}, [2]float64{0.35, 0.42}, [2]float64{0.29, 0.42}, [2]float64{0.26, 0.3}, [2]float64{0, 0.3})
		b.mat = glow
		b.at(0, 0.3, 0, func() {
			b.lathe(32, [2]float64{0.24, 0}, [2]float64{0.2, 0.05}, [2]float64{0.1, 0.085}, [2]float64{0, 0.09})
		})
		if b.some() {
			for i := range 3 {
				b.band(40, 0.31, 0.215+float64(i)*0.04, 0.014, 0.004)
			}
			b.mat = hazard
			b.round(6, func(int) { b.taper(0.36, 0.3, 0, 0.04, 0.3, 0.07, 0.8, 0.8, 0) })
		}
		b.muzzleAt(0, 0.45, 0)
	})
	if b.some() {
		b.at(0, y, 0, func() {
			b.round(8, func(i int) { // hull plates, every other one lit
				b.mat = armor
				if i%2 == 0 {
					b.mat = paintDark
				}
				b.box(0, 0.225, 0.497, 0.27, 0.22, 0.03)
				b.mat = glow
				if i%2 == 0 {
					b.box(0, 0.225, 0.515, 0.17, 0.02, 0.01)
				}
			})
			b.mat = foil
			b.round(4, func(int) {
				b.with(rotY(45), func() {
					b.at(0.22, 0.46, 0, func() {
						b.lathe(18, [2]float64{0.08, 0}, [2]float64{0.085, 0.05}, [2]float64{0.06, 0.12}, [2]float64{0, 0.14})
					})
				})
			})
		})
	}
	b.mat = gunmetal
	b.at(0, y+0.48, 0, func() {
		b.lathe(24, [2]float64{0.14, 0}, [2]float64{0.12, 0.06}, [2]float64{0.06, 0.09}, [2]float64{0.06, 0.16}, [2]float64{0, 0.16})
		b.with(move(V(0, 0.15, 0)).mul(rotX(-18)), func() { b.umbrella(0.28, 0.45, 0.6, 0.9) })
	})
	b.both(func() {
		b.fold(Joint{Slide: V(-0.16, 0, 0), From: 0.05, Till: 0.22}, func() {
			b.mat = gunmetal
			b.rod(12, 0.035, V(0.46, y+0.27, 0), V(0.66, y+0.27, 0))
			b.cylX(16, 0.58, y+0.27, 0, 0.055, 0.06)
			if b.some() { // the struts along the wing grow with it
				b.fold(Joint{At: V(0.66, y+0.27, 0), Shrink: V(0.04, 1, 0.6), From: 0.14, Till: 0.72}, func() {
					b.pipe(8, 0.01, V(0.66, y+0.27, 0), V(0.72, y+0.27, 0.3), V(1.84, y+0.27, 0.3))
					b.pipe(8, 0.01, V(0.66, y+0.27, 0), V(0.72, y+0.27, -0.3), V(1.84, y+0.27, -0.3))
				})
			}
			b.with(move(V(0.66, y+0.27, 0)).mul(rotX(8)), func() { b.leaf(0, 1.16, 0, 0, 0.58, 7, 0.14, 0.72) })
		})
	})
	return b.finish(aoRays(lod), 0.4)
}

// Lander is the capsule that carries a fabricator to another world.
func Lander(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.14
	b.group = Body
	b.mat = paint
	b.at(0, 0.46, 0, func() {
		b.lathe(36, [2]float64{0.5, 0}, [2]float64{0.52, 0.05}, [2]float64{0.4, 0.4}, [2]float64{0.24, 0.66}, [2]float64{0.2, 0.7}, [2]float64{0, 0.7})
	})
	b.mat = dark
	b.at(0, 0.36, 0, func() {
		b.lathe(36, [2]float64{0, 0}, [2]float64{0.36, 0}, [2]float64{0.52, 0.09}, [2]float64{0, 0.09})
	})
	b.with(move(V(0, 0.38, 0)).mul(rotX(180)), func() {
		b.round(3, func(int) { b.at(0.17, 0, 0, func() { b.engine(0.1, 0.18, engineHot) }) })
	})
	b.mat = armor // docking collar
	b.at(0, 1.15, 0, func() {
		b.lathe(24, [2]float64{0.18, 0}, [2]float64{0.18, 0.05}, [2]float64{0.14, 0.08}, [2]float64{0.14, 0.11}, [2]float64{0.1, 0.11}, [2]float64{0.09, 0.06}, [2]float64{0, 0.06})
	})
	if b.some() {
		b.at(0, 0.46, 0, func() {
			b.round(6, func(i int) {
				if i%2 == 0 { // foil-wrapped tanks between the legs
					b.mat = foil
					b.at(0, 0.05, 0.47, func() { b.ball(20, 0.12) })
				} else {
					b.mat = armor
					b.with(move(V(0, 0.22, 0.475)).mul(rotX(-19)), func() { b.box(0, 0, 0, 0.26, 0.26, 0.03) })
				}
			})
			b.with(rotY(180), func() { b.ladder(0, -0.35, 0.05, 0.54, 0.12) })
			b.with(rotY(60), func() {
				b.with(move(V(0, 0.46, 0.38)).mul(rotX(-32)), func() {
					b.mat = gunmetal
					b.box(0, 0, 0, 0.2, 0.16, 0.03)
					b.mat = glowWarm
					b.box(0, 0, 0.012, 0.15, 0.11, 0.02)
				})
			})
		})
	}
	b.round(3, func(i int) { // legs
		knee, foot := V(0.72, 0.34, 0), V(0.86, 0.04, 0)
		b.fold(Joint{At: V(0.38, 0.46, 0), Axis: V(0, 0, 1), Fold: 128, From: 0.15 + 0.12*float64(i), Till: 0.55 + 0.12*float64(i)}, func() {
			b.mat = gunmetal
			b.rod(12, 0.035, V(0.4, 0.5, 0), knee)
			b.both(func() {})
			b.rod(10, 0.024, V(0.36, 0.42, 0.14), knee)
			b.rod(10, 0.024, V(0.36, 0.42, -0.14), knee)
			b.fold(Joint{At: knee, Axis: V(0, 0, 1), Fold: 45, From: 0.4 + 0.12*float64(i), Till: 0.72 + 0.12*float64(i)}, func() {
				b.mat = steel
				b.rod(10, 0.026, knee, foot)
				b.mat = hazard
				b.at(foot.X, 0, 0, func() {
					b.lathe(18, [2]float64{0.09, 0}, [2]float64{0.1, 0.02}, [2]float64{0.05, 0.05}, [2]float64{0, 0.06})
				})
			})
		})
	})
	b.whip(0.08, 1.24, 0, 0.32)
	return b.finish(aoRays(lod), 0.45)
}
