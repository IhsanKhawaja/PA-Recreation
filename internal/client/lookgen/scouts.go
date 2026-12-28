package lookgen

import "math"

// Gnat is the air scout: a dart on wings swept forward, one big engine, a
// glass eye for a nose and a sensor disc on its back.
func Gnat(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.18
	b.group = Body
	const y = 0.6
	oct := func(w, lo, hi float64) [][2]float64 {
		return [][2]float64{{-w, y + lo*0.4}, {-w * 0.5, y + lo}, {w * 0.5, y + lo}, {w, y + lo*0.4}, {w, y + hi*0.4}, {w * 0.5, y + hi}, {-w * 0.5, y + hi}, {-w, y + hi*0.4}}
	}
	sect := func(z0 float64, a [][2]float64, z1 float64, c [][2]float64) { b.loft(pts2(a, z0), pts2(c, z1)) }
	b.mat = paint
	sect(0.05, oct(0.2, -0.15, 0.16), 0.66, oct(0.115, -0.11, 0.09))
	sect(-0.52, oct(0.17, -0.14, 0.15), 0.05, oct(0.2, -0.15, 0.16))
	b.mat = dark
	sect(-0.72, oct(0.14, -0.13, 0.13), -0.52, oct(0.17, -0.14, 0.15))
	// The eye: a glass ball in a collar, with a lit iris.
	b.ahead(0, y-0.01, 0.62, func() {
		b.mat = gunmetal
		b.lathe(24, [2]float64{0.1, 0}, [2]float64{0.14, 0.02}, [2]float64{0.14, 0.1}, [2]float64{0.115, 0.13}, [2]float64{0, 0.13})
		b.mat = glow
		b.band(24, 0.137, 0.045, 0.03, 0.006)
		b.mat = glass
		b.lathe(24, [2]float64{0.115, 0.12}, [2]float64{0.108, 0.17}, [2]float64{0.08, 0.215}, [2]float64{0.045, 0.235}, [2]float64{0, 0.235})
		if b.some() {
			b.mat = glow
			b.at(0, 0.226, 0, func() { b.disc(16, 0.055, 0.014) })
		}
	})
	b.astern(0, y, -0.68, func() { b.engine(0.135, 0.26, engineIon) })
	b.both(func() {
		// Wing, swept forward, with a pod at the tip.
		b.mat = paint
		b.at(0.14, y-0.06, 0, func() { // low on the body
			b.plan(-0.03, 0.03, 0.95, 0.4, -0.1, [2]float64{0, -0.02}, [2]float64{0.78, 0.4}, [2]float64{0.8, 0.14}, [2]float64{0, -0.52})
			if b.some() {
				b.mat = paintDark
				b.plan(0.0, 0.037, 0.95, 0.35, -0.1, [2]float64{0.12, -0.04}, [2]float64{0.5, 0.17}, [2]float64{0.5, -0.06}, [2]float64{0.12, -0.33})
				b.mat = armor // flap along the back edge
				b.with(move(V(0.44, 0, -0.155)).mul(rotY(-39.5)), func() { b.box(0, 0, 0, 0.62, 0.026, 0.07) })
			}
			b.ahead(0.8, 0, 0.0, func() {
				b.mat = armor
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.028, 0.02}, [2]float64{0.045, 0.12}, [2]float64{0.045, 0.44}, [2]float64{0.03, 0.5}, [2]float64{0, 0.52})
				if b.some() {
					b.mat = glow
					b.band(16, 0.045, 0.36, 0.035, 0.004)
				}
			})
		})
		// Intakes under the wing roots.
		b.mat = armor
		b.slab(0.13, 0.25, [2]float64{-0.56, y - 0.12}, [2]float64{0.2, y - 0.12}, [2]float64{0.12, y + 0.02}, [2]float64{-0.56, y + 0.02})
		if b.some() {
			b.mat = black
			b.with(move(V(0.19, y-0.05, 0.166)).mul(rotX(-30)), func() { b.box(0, 0, 0, 0.09, 0.11, 0.02) })
		}
		// Tail fins, canted out.
		b.mat = paint
		b.with(move(V(0.11, y+0.08, 0)).mul(rotZ(-38)), func() {
			b.slab(-0.018, 0.018, [2]float64{-0.76, 0}, [2]float64{-0.4, 0}, [2]float64{-0.72, 0.4}, [2]float64{-0.9, 0.4})
			if b.some() {
				b.mat = glow
				b.box(0, 0.37, -0.8, 0.042, 0.018, 0.13)
			}
		})
	})
	// The sensor disc on its pylon.
	b.mat = dark
	b.slab(-0.035, 0.035, [2]float64{-0.36, y + 0.12}, [2]float64{0.1, y + 0.12}, [2]float64{0.0, y + 0.27}, [2]float64{-0.28, y + 0.27})
	b.at(0, y+0.245, -0.13, func() {
		b.mat = hullGrey
		b.lathe(32, [2]float64{0, 0}, [2]float64{0.2, 0}, [2]float64{0.31, 0.03}, [2]float64{0.32, 0.05}, [2]float64{0.31, 0.07}, [2]float64{0.17, 0.105}, [2]float64{0, 0.115})
		b.mat = paint
		b.at(0, 0.085, 0, func() { b.lathe(24, [2]float64{0.14, 0}, [2]float64{0.13, 0.034}, [2]float64{0, 0.042}) })
		if b.some() {
			b.mat = glow
			b.band(32, 0.315, 0.038, 0.024, 0.008)
			b.mat = glowRed
			b.at(0, 0.125, 0, func() { b.ball(8, 0.024) })
		}
	})
	if b.some() {
		b.vent(0, y+0.148, -0.46, 0.12, 0.09)
		b.mat = steel // probes beside the eye
		b.both(func() { b.ahead(0.1, y-0.09, 0.5, func() { b.disc(8, 0.01, 0.42) }) })
	}
	return b.finish(aoRays(lod), 0.4)
}

// Minnow is the naval scout: a narrow hull skimming between two floats, with
// a raked cabin, a twin gun forward and two water jets.
func Minnow(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.24
	b.group = Body
	b.shipHull(0.44, -0.94, 1.14, 0.29)
	const d = 0.3
	b.both(func() {
		// Float: a small hull of its own.
		const fx = 0.6
		line := func(k, z1 float64) [][2]float64 {
			w := 0.09 * k
			return [][2]float64{{fx, z1}, {fx + w*0.8, z1 - 0.26}, {fx + w, z1 - 0.5}, {fx + w*0.8, -0.98}, {fx - w*0.8, -0.98}, {fx - w, z1 - 0.5}, {fx - w*0.8, z1 - 0.26}}
		}
		put := func(y0, y1 float64, a, c [][2]float64) {
			lo, hi := make([]vec3, len(a)), make([]vec3, len(a))
			for i := range a {
				lo[i], hi[i] = V(a[i][0], y0, a[i][1]), V(c[i][0], y1, c[i][1])
			}
			b.loft(lo, hi)
		}
		if b.some() {
			b.mat = black
			put(-0.14, 0.04, line(0.6, 0.14), line(0.9, 0.24))
			b.mat = paint
			put(0.04, 0.19, line(0.92, 0.24), line(1, 0.32))
			b.mat = paintDark
			b.plan(0.19, 0.225, 0.72, fx, -0.45, line(0.95, 0.29)...)
		} else {
			b.mat = paint
			put(-0.06, 0.21, line(0.8, 0.2), line(1, 0.32))
		}
		// The wing that carries it.
		b.mat = paint
		b.loft([]vec3{V(0.12, 0.17, 0.3), V(0.56, 0.12, -0.18), V(0.56, 0.12, -0.72), V(0.12, 0.17, -0.8)},
			[]vec3{V(0.12, 0.285, 0.26), V(0.56, 0.215, -0.22), V(0.56, 0.215, -0.7), V(0.12, 0.285, -0.78)})
		// Water jet beside the stern.
		if !b.some() {
			return
		}
		b.mat = armor
		b.taper(0.15, d+0.05, -0.68, 0.13, 0.12, 0.46, 0.8, 0.85, 0)
		b.astern(0.15, 0.2, -0.9, func() { b.engine(0.072, 0.17, engineIon) })
		b.mat = black
		b.with(move(V(0.15, d+0.05, -0.435)).mul(rotX(-6)), func() { b.box(0, 0, 0, 0.09, 0.07, 0.02) })
		b.vent(0.15, d+0.112, -0.7, 0.08, 0.26)
		b.with(move(V(0.4, 0.253, -0.36)).mul(rotZ(-8.3)), func() {
			b.mat = paintDark
			b.plan(-0.004, 0.01, 0.95, 0, 0, [2]float64{-0.13, 0.24}, [2]float64{0.13, -0.02}, [2]float64{0.13, -0.28}, [2]float64{-0.13, -0.32})
			b.mat = hazard
			b.box(0, 0.006, -0.36, 0.26, 0.012, 0.035)
		})
		if !b.fine() {
			return
		}
		b.mat = glow // running light along the float
		b.box(0.69, 0.12, -0.42, 0.01, 0.022, 0.32)
		b.mat = gunmetal
		b.box(fx, 0.23, -0.55, 0.05, 0.03, 0.2)
	})
	// Cabin: low, all windscreen in front.
	b.mat = hullGrey
	b.slab(-0.155, 0.155, [2]float64{-0.42, d}, [2]float64{0.24, d}, [2]float64{0.12, d + 0.07}, [2]float64{-0.4, d + 0.07})
	b.mat = glass
	b.loft([]vec3{V(-0.14, d+0.06, -0.3), V(0.14, d+0.06, -0.3), V(0.14, d+0.06, 0.02), V(0.07, d+0.06, 0.14), V(-0.07, d+0.06, 0.14), V(-0.14, d+0.06, 0.02)},
		[]vec3{V(-0.11, d+0.18, -0.3), V(0.11, d+0.18, -0.3), V(0.11, d+0.18, -0.09), V(0.055, d+0.18, -0.03), V(-0.055, d+0.18, -0.03), V(-0.11, d+0.18, -0.09)})
	b.mat = paint
	b.plan(d+0.175, d+0.215, 0.85, 0, -0.2, sym([2]float64{0.065, 0.0}, [2]float64{0.125, -0.075}, [2]float64{0.125, -0.4}, [2]float64{0.1, -0.44})...)
	b.taper(0, d+0.1, -0.37, 0.27, 0.16, 0.14, 0.9, 0.8, 0.01)
	guns := []float64{-0.045, 0.045}
	if !b.some() {
		b.shipTurret(Turret, 0, d, 0.46, 0.15, 0.036, 0.34, false, 0)
		return b.finish(aoRays(lod), 0.4)
	}
	// A swept arch behind it carries the radar.
	b.both(func() {
		b.mat = paint
		b.with(move(V(0.15, d+0.05, -0.46)).mul(rotZ(14)), func() {
			b.slab(-0.016, 0.016, [2]float64{-0.07, 0}, [2]float64{0.09, 0}, [2]float64{-0.12, 0.27}, [2]float64{-0.2, 0.27})
		})
	})
	b.box(0, d+0.32, -0.62, 0.21, 0.035, 0.09)
	b.mat = dark
	b.at(0, d+0.335, -0.62, func() { b.disc(14, 0.03, 0.04) })
	b.mat = hullGrey
	b.box(0, d+0.39, -0.62, 0.3, 0.045, 0.05)
	b.mat = glow
	b.box(0, d+0.39, -0.592, 0.24, 0.018, 0.008)
	if b.fine() {
		b.whip(0.09, d+0.33, -0.63, 0.34)
		b.both(func() {
			b.lamp(0.09, d+0.235, -0.12, 0.02, glowWarm)
			b.mat = hazard
			b.box(0.158, d+0.035, -0.1, 0.008, 0.02, 0.3)
			b.mat = gunmetal
			b.box(0.116, 0.215, 0.76, 0.02, 0.06, 0.04)
		})
		b.mat = armor
		b.box(0, d+0.02, 0.82, 0.12, 0.02, 0.1)
		b.mat = dark
		b.box(0, d+0.02, -0.72, 0.13, 0.02, 0.3)
	}
	b.shipTurret(Turret, 0, d, 0.46, 0.15, 0.022, 0.34, false, guns...)
	return b.finish(aoRays(lod), 0.4)
}

// AdvRadar is the advanced radar: two great reflectors back to back on an
// armored tower, a dome between them, and the coils that feed it.
func AdvRadar(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.2
	b.group = Body
	b.plinth(1.05)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.with(rotY(22.5), func() {
			b.lathe(8, [2]float64{1.0, 0}, [2]float64{0.98, 0.12}, [2]float64{0.78, 0.26}, [2]float64{0.74, 0.27}, [2]float64{0, 0.27})
		})
	})
	b.mat = dark
	b.at(0, 0.31, 0, func() { b.disc(32, 0.6, 0.05) })
	b.mat = paint // the tower
	b.at(0, 0.35, 0, func() {
		b.lathe(32, [2]float64{0.52, 0}, [2]float64{0.5, 0.12}, [2]float64{0.36, 0.3}, [2]float64{0.31, 0.32}, [2]float64{0, 0.32})
	})
	b.mat = gunmetal
	b.at(0, 0.66, 0, func() {
		b.lathe(28, [2]float64{0.29, 0}, [2]float64{0.25, 0.4}, [2]float64{0.38, 0.5}, [2]float64{0.38, 0.58}, [2]float64{0, 0.58})
		if b.some() {
			b.mat = glow
			b.band(28, 0.285, 0.07, 0.035, 0.014)
			b.band(28, 0.275, 0.16, 0.035, 0.014)
			b.band(28, 0.265, 0.25, 0.035, 0.014)
			b.band(28, 0.378, 0.53, 0.03, 0.012)
		}
	})
	b.round(4, func(i int) { // buttresses
		b.mat = paint
		b.slab(-0.1, 0.1, [2]float64{0.94, 0.1}, [2]float64{0.36, 0.3}, [2]float64{0.24, 1.02}, [2]float64{0.34, 1.06}, [2]float64{0.7, 0.66}, [2]float64{0.92, 0.3})
		if !b.some() {
			return
		}
		b.mat = armor
		b.slab(-0.13, 0.13, [2]float64{0.99, 0.08}, [2]float64{0.74, 0.12}, [2]float64{0.74, 0.36}, [2]float64{0.93, 0.32})
		b.mat = hazard
		b.box(0, 0.19, 0.965, 0.2, 0.05, 0.03)
		b.mat = glow
		b.with(move(V(0, 0.862, 0.523)).mul(rotX(-42)), func() { b.box(0, 0, 0, 0.05, 0.36, 0.02) })
	})
	b.with(rotY(45), func() {
		b.round(4, func(i int) {
			if i%2 == 0 { // a pair of coils
				for _, x := range []float64{-0.15, 0.15} {
					b.at(x, 0.3, 0.66, func() {
						if !b.some() {
							b.mat = glow
							b.disc(20, 0.11, 0.44)
							return
						}
						b.mat = gunmetal
						b.lathe(20, [2]float64{0.125, 0}, [2]float64{0.125, 0.06}, [2]float64{0.09, 0.08}, [2]float64{0.09, 0.36}, [2]float64{0.12, 0.38}, [2]float64{0.12, 0.44}, [2]float64{0.06, 0.49}, [2]float64{0, 0.49})
						b.mat = glow
						for k := range 3 {
							b.band(16, 0.09, 0.115+0.085*float64(k), 0.05, 0.018)
						}
					})
				}
				if b.some() {
					b.mat = copper
					for _, x := range []float64{-1, 1} { // not both: that mirrors the whole model
						b.pipe(8, 0.022, V(0.15*x, 0.76, 0.66), V(0.15*x, 0.84, 0.6), V(0.12*x, 0.84, 0.36), V(0.1*x, 0.78, 0.22))
					}
				}
				return
			}
			// An equipment house with a small dish looking out.
			b.mat = paintDark
			b.taper(0, 0.42, 0.66, 0.46, 0.3, 0.3, 0.86, 0.8, -0.02)
			b.with(move(V(0, 0.6, 0.66)).mul(rotX(42)), func() { b.dish(0.2) })
			if b.some() {
				b.mat = dark
				b.box(0, 0.4, 0.808, 0.3, 0.12, 0.02)
				b.mat = glowWarm
				b.box(0, 0.42, 0.82, 0.24, 0.03, 0.012)
				b.whip(0.17, 0.56, 0.58, 0.42)
				b.whip(-0.17, 0.56, 0.58, 0.42)
			}
		})
	})
	b.in(Rotor, func() {
		b.at(0, 1.24, 0, func() {
			b.mat = dark
			b.disc(28, 0.44, 0.09)
			b.mat = paint
			b.plan(0.09, 0.44, 0.86, 0, 0, sym([2]float64{0.18, 0.26}, [2]float64{0.3, 0.12}, [2]float64{0.3, -0.12}, [2]float64{0.18, -0.26})...)
			b.mat = armor
			b.taper(0, 0.62, 0, 0.26, 0.4, 0.2, 0.8, 0.8, 0)
			if b.some() {
				b.mat = glow
				b.both(func() { b.box(0.283, 0.27, 0, 0.012, 0.05, 0.16) })
			}
			// The dome on top.
			b.at(0, 0.82, 0, func() {
				b.mat = gunmetal
				b.lathe(24, [2]float64{0.16, 0}, [2]float64{0.18, 0.02}, [2]float64{0.18, 0.05}, [2]float64{0, 0.05})
				b.mat = hullGrey
				b.lathe(24, [2]float64{0.155, 0.05}, [2]float64{0.17, 0.1}, [2]float64{0.155, 0.17}, [2]float64{0.105, 0.225}, [2]float64{0.05, 0.248}, [2]float64{0, 0.252})
				if b.some() {
					b.mat = glowRed
					b.at(0, 0.265, 0, func() { b.ball(8, 0.026) })
				}
			})
			n := [NumLODs]int{7, 5, 3}[lod]
			const wide, rad, mid = 92.0, 1.18, 1.36 // the arc in degrees, its radius and its center
			for side := range 2 {
				b.with(rotY(180*float64(side)), func() {
					b.mat = gunmetal
					if b.some() {
						b.both(func() {
							b.rod(8, 0.045, V(0.2, 0.3, 0.1), V(0.5, 0.36, 0.295))
							b.rod(8, 0.035, V(0.1, 0.72, 0.05), V(0.5, 0.78, 0.258))
						})
					}
					for i := range n {
						a := (float64(i) - float64(n-1)/2) * wide / float64(n)
						s, c := math.Sincos(a * math.Pi / 180)
						b.with(move(V(rad*s, 0.56, mid-rad*c)).mul(rotY(-a)).mul(rotX(-6)), func() {
							w := rad * wide / float64(n) * math.Pi / 180 * 1.03
							b.mat = paint
							b.box(0, 0, 0, w, 0.7, 0.045)
							if !b.some() {
								return
							}
							b.mat = armor // rims
							b.box(0, 0.35, 0.012, w, 0.05, 0.075)
							b.box(0, -0.35, 0.012, w, 0.05, 0.075)
							b.mat = steel
							ribs := 3
							if b.fine() {
								ribs = 5
							}
							for k := range ribs {
								b.box(0, 0.44*(float64(k)/float64(ribs-1)-0.5), 0.032, w, 0.022, 0.02)
							}
							b.mat = dark
							b.box(0, 0, -0.036, 0.04, 0.66, 0.035)
							if i == 0 || i == n-1 {
								b.mat = glow
								b.box(0, 0, 0.032, 0.03, 0.56, 0.024)
							}
						})
					}
					// The feed horns in front of it.
					b.mat = gunmetal
					b.rod(8, 0.035, V(0, 0.16, 0.2), V(0, 0.4, 0.8))
					b.mat = dark
					b.box(0, 0.45, 0.82, 0.44, 0.13, 0.11)
					b.mat = glow
					b.box(0, 0.45, 0.76, 0.36, 0.06, 0.014)
				})
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}
