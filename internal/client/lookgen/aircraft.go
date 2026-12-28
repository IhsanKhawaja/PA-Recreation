package lookgen

// Kite is the fighter: a needle nose, swept wings and two hot engines.
func Kite(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.6
	// Fuselage in three convex pieces.
	b.mat = paint
	nose := func(z, w, lo, hi float64) [][2]float64 {
		return [][2]float64{{-w, lo + (hi-lo)*0.4}, {-w * 0.55, lo}, {w * 0.55, lo}, {w, lo + (hi-lo)*0.4}, {w * 0.6, hi}, {-w * 0.6, hi}}
	}
	sect := func(z0 float64, a [][2]float64, z1 float64, c [][2]float64) {
		lo, hi := pts2(a, z0), pts2(c, z1)
		b.loft(lo, hi)
	}
	sect(0.42, nose(0, 0.15, y-0.11, y+0.11), 1.12, nose(0, 0.03, y-0.03, y+0.0))
	sect(-0.3, nose(0, 0.2, y-0.13, y+0.15), 0.42, nose(0, 0.15, y-0.11, y+0.11))
	b.mat = dark
	sect(-0.85, nose(0, 0.19, y-0.11, y+0.12), -0.3, nose(0, 0.2, y-0.13, y+0.15))
	// Canopy.
	b.mat = glass
	b.slab(-0.075, 0.075, [2]float64{-0.02, y + 0.13}, [2]float64{0.56, y + 0.06}, [2]float64{0.42, y + 0.16}, [2]float64{0.2, y + 0.215}, [2]float64{0.04, y + 0.2})
	// Wings: two swept panels, cranked down a touch.
	b.both(func() {
		b.mat = paint
		b.with(move(V(0.16, y-0.01, 0)).mul(rotZ(-3)), func() {
			b.plan(-0.022, 0.022, 0.95, 0.4, -0.45, [2]float64{0, 0.2}, [2]float64{0.82, -0.52}, [2]float64{0.84, -0.74}, [2]float64{0, -0.68})
			if b.some() {
				b.mat = paintDark
				b.plan(0.0, 0.028, 0.95, 0.4, -0.5, [2]float64{0.1, -0.02}, [2]float64{0.46, -0.34}, [2]float64{0.46, -0.6}, [2]float64{0.1, -0.58})
				b.mat = armor
				b.box(0.45, 0, -0.71, 0.5, 0.02, 0.07)
				b.mat = glow
				b.box(0.825, 0, -0.63, 0.012, 0.02, 0.2)
				// A missile under each wing.
				b.ahead(0.5, -0.07, -0.56, func() {
					b.mat = hullGrey
					b.lathe(14, [2]float64{0, 0}, [2]float64{0.03, 0}, [2]float64{0.03, 0.32}, [2]float64{0.018, 0.4}, [2]float64{0, 0.43})
					b.mat = glowRed
					b.band(14, 0.03, 0.27, 0.025, 0.002)
				})
				b.mat = dark
				b.box(0.5, -0.035, -0.4, 0.02, 0.05, 0.16)
			}
		})
		// Intakes beside the body.
		b.mat = armor
		b.slab(0.15, 0.27, [2]float64{-0.72, y - 0.1}, [2]float64{0.2, y - 0.09}, [2]float64{0.12, y + 0.08}, [2]float64{-0.72, y + 0.1})
		b.mat = black
		b.with(move(V(0.21, y-0.005, 0.165)).mul(rotX(-25)), func() { b.box(0, 0, 0, 0.09, 0.13, 0.02) })
		// Tail fins, canted out.
		b.mat = paint
		b.with(move(V(0.19, y+0.08, 0)).mul(rotZ(-20)), func() {
			b.slab(-0.014, 0.014, [2]float64{-0.95, 0.02}, [2]float64{-0.42, 0}, [2]float64{-0.78, 0.4}, [2]float64{-0.98, 0.4})
			b.mat = glow
			b.box(0, 0.37, -0.88, 0.032, 0.014, 0.16)
		})
		b.astern(0.12, y, -0.82, func() { b.engine(0.1, 0.24, engineIon) })
	})
	if b.some() {
		b.mat = steel
		b.ahead(0, y-0.015, 1.1, func() { b.disc(8, 0.008, 0.14) })
		b.vent(0, y+0.13, -0.55, 0.16, 0.3)
	}
	b.group = Barrel
	b.both(func() { b.ahead(0.09, y-0.12, 0.28, func() { b.gun(0.018, 0.5, false) }) })
	return b.finish(aoRays(lod), 0.4)
}

// pts2 lifts a cross-section in (x, y) to a z plane.
func pts2(xy [][2]float64, z float64) []vec3 {
	out := make([]vec3, len(xy))
	for i, p := range xy {
		out[i] = V(p[0], p[1], z)
	}
	return out
}

// Anvil is the bomber: a fat body between straight wings, four engines and a
// bomb bay.
func Anvil(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.6
	oct := func(w, h, dy float64) [][2]float64 {
		k := 0.5
		return [][2]float64{{-w, y + dy - h*k}, {-w * k, y + dy - h}, {w * k, y + dy - h}, {w, y + dy - h*k}, {w, y + dy + h*k}, {w * k, y + dy + h}, {-w * k, y + dy + h}, {-w, y + dy + h*k}}
	}
	sect := func(z0 float64, a [][2]float64, z1 float64, c [][2]float64) { b.loft(pts2(a, z0), pts2(c, z1)) }
	b.mat = paint
	sect(-0.45, oct(0.33, 0.29, 0), 0.5, oct(0.31, 0.28, 0))
	sect(-1.05, oct(0.13, 0.12, 0.09), -0.45, oct(0.33, 0.29, 0))
	b.mat = paintDark
	sect(0.5, oct(0.31, 0.28, 0), 0.92, oct(0.15, 0.13, -0.05))
	if b.some() {
		b.mat = glass // glazed nose and cockpit
		sect(0.915, oct(0.13, 0.11, -0.05), 1.0, oct(0.07, 0.06, -0.055))
		b.slab(-0.13, 0.13, [2]float64{0.42, y + 0.27}, [2]float64{0.74, y + 0.13}, [2]float64{0.66, y + 0.25}, [2]float64{0.5, y + 0.35}, [2]float64{0.42, y + 0.35})
		// Bomb bay with bombs showing.
		b.mat = black
		b.box(0, y-0.285, 0.0, 0.26, 0.02, 0.66)
		b.both(func() {
			b.mat = armor
			b.with(move(V(0.15, y-0.3, 0)).mul(rotZ(28)), func() { b.box(0.02, -0.045, 0, 0.02, 0.12, 0.64) })
		})
		for i := range 3 {
			b.ahead(0, y-0.3, -0.29+float64(i)*0.2, func() {
				b.mat = hullGrey
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.04, 0.02}, [2]float64{0.055, 0.07}, [2]float64{0.055, 0.12}, [2]float64{0, 0.17})
				b.mat = glowRed
				b.band(16, 0.055, 0.085, 0.02, 0.002)
			})
		}
		b.vent(0, y+0.29, -0.2, 0.22, 0.32)
		b.mat = hazard
		b.box(0, y+0.292, 0.12, 0.2, 0.012, 0.03)
	}
	b.both(func() {
		b.mat = paint // wing root to tip
		b.with(move(V(0.28, y+0.06, -0.05)).mul(rotZ(3)), func() {
			b.plan(-0.045, 0.045, 0.94, 0.4, 0, [2]float64{0, 0.32}, [2]float64{0.86, 0.1}, [2]float64{0.88, -0.16}, [2]float64{0, -0.3})
			if !b.some() {
				return
			}
			b.mat = armor
			b.box(0.46, 0, -0.26, 0.72, 0.03, 0.09)
			b.mat = paintDark
			b.plan(0.02, 0.052, 0.95, 0.4, 0, [2]float64{0.56, 0.15}, [2]float64{0.78, 0.09}, [2]float64{0.78, -0.13}, [2]float64{0.56, -0.17})
			b.mat = glow
			b.box(0.875, 0, -0.02, 0.014, 0.03, 0.2)
		})
		// Two engines per wing, slung under it.
		for _, x := range []float64{0.52, 0.86} {
			b.mat = armor
			b.ahead(x, y-0.03, -0.42, func() {
				b.lathe(24, [2]float64{0.08, 0}, [2]float64{0.1, 0.08}, [2]float64{0.115, 0.4}, [2]float64{0.105, 0.6}, [2]float64{0.088, 0.6}, [2]float64{0.08, 0.5}, [2]float64{0, 0.5})
				if b.fine() {
					b.mat = gunmetal
					b.at(0, 0.53, 0, func() {
						b.round(9, func(int) { b.with(move(V(0.05, 0, 0)).mul(rotX(35)), func() { b.box(0, 0, 0, 0.075, 0.006, 0.026) }) })
					})
				}
			})
			b.astern(x, y-0.03, -0.38, func() { b.engine(0.085, 0.16, engineHot) })
			b.mat = dark
			b.box(x, y+0.07, -0.08, 0.04, 0.06, 0.34)
		}
		// Tail: a raised plane with a fin at each end.
		b.mat = paint
		b.plan(y+0.12, y+0.155, 0.95, 0.2, -0.92, [2]float64{0, -0.72}, [2]float64{0.42, -0.84}, [2]float64{0.42, -1.04}, [2]float64{0, -1.06})
		b.slab(0.41, 0.445, [2]float64{-1.1, y + 0.02}, [2]float64{-0.84, y + 0.02}, [2]float64{-0.92, y + 0.42}, [2]float64{-1.1, y + 0.42})
		b.mat = glow
		b.box(0.428, y+0.39, -1.01, 0.045, 0.016, 0.12)
	})
	b.group = Barrel
	b.muzzleAt(0, y-0.35, 0)
	return b.finish(aoRays(lod), 0.45)
}

// Hoverwright is the air fabricator: four ducted rotors around a pod, with a
// build emitter underneath.
func Hoverwright(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.group = Body
	const y = 0.6
	b.mat = paint
	b.at(0, y-0.12, 0, func() {
		b.lathe(32, [2]float64{0, 0}, [2]float64{0.2, 0.0}, [2]float64{0.34, 0.06}, [2]float64{0.38, 0.13}, [2]float64{0.34, 0.24}, [2]float64{0.22, 0.33}, [2]float64{0, 0.37})
	})
	b.mat = hazard
	b.at(0, y-0.12, 0, func() { b.band(32, 0.365, 0.1, 0.06, 0.03) })
	b.mat = glass
	b.with(move(V(0, y+0.09, 0.19)).mul(rotX(44)), func() {
		b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.19, 0.06}, [2]float64{0.12, 0.13}, [2]float64{0, 0.16})
	})
	if b.some() {
		b.vent(0, y+0.215, -0.14, 0.18, 0.14)
		b.whip(0.08, y+0.2, -0.2, 0.36)
		b.both(func() {
			b.lamp(0.13, y-0.05, 0.36, 0.028, glowWarm)
			b.mat = armor
			b.pipe(10, 0.02, V(0.2, y-0.12, 0.16), V(0.26, y-0.34, 0.2), V(0.26, y-0.34, -0.2), V(0.2, y-0.12, -0.16)) // skids
		})
	}
	b.at(0, y-0.1, 0, func() { b.with(rotX(180), func() { b.emitter(0.11) }) })
	rot := [4]Group{Rotor, Rotor1, Rotor2, Rotor3}
	for i, p := range [][2]float64{{0.6, 0.6}, {-0.6, 0.6}, {0.6, -0.6}, {-0.6, -0.6}} {
		q := V(p[0], y+0.08, p[1])
		b.mat = gunmetal
		b.rod(12, 0.045, V(p[0]*0.35, y+0.02, p[1]*0.35), V(p[0]*0.72, y+0.06, p[1]*0.72))
		b.at(q.X, q.Y, q.Z, func() {
			b.mat = paint
			b.lathe(30, [2]float64{0.3, -0.07}, [2]float64{0.35, -0.07}, [2]float64{0.365, 0.0}, [2]float64{0.35, 0.07}, [2]float64{0.31, 0.07}, [2]float64{0.3, 0.0}, [2]float64{0.3, -0.07})
			b.mat = dark
			b.box(0, -0.03, 0, 0.6, 0.03, 0.035)
			b.box(0, -0.03, 0, 0.035, 0.03, 0.6)
			b.mat = gunmetal
			b.at(0, -0.05, 0, func() { b.disc(14, 0.055, 0.07) })
			b.mat = glow
			b.with(rotY(45), func() { b.box(0, 0.0, 0.362, 0.1, 0.02, 0.02) })
		})
		g := rot[i]
		b.pivot[g] = q
		b.in(g, func() {
			b.at(q.X, q.Y+0.03, q.Z, func() {
				b.mat = dark
				b.lathe(14, [2]float64{0.05, 0}, [2]float64{0.045, 0.03}, [2]float64{0, 0.045})
				n := 5
				if b.lod == LOD2 {
					n = 2
				}
				b.round(n, func(int) {
					b.with(move(V(0.16, 0.01, 0)).mul(rotX(18)), func() { b.box(0, 0, 0, 0.25, 0.01, 0.06) })
				})
			})
		})
	}
	return b.finish(aoRays(lod), 0.45)
}
