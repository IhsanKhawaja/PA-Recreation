package lookgen

// More aircraft, a boat that heals and a missile bot (TT-7).

// Stork carries one land unit under its belly: a long spine between four
// fans, with clamps that reach down.
func Stork(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.62
	b.mat = paint
	b.sect(-0.62, octo(0.15, 0.11, y+0.06), 0.42, octo(0.19, 0.14, y+0.05))
	b.sect(0.42, octo(0.19, 0.14, y+0.05), 0.86, octo(0.1, 0.07, y-0.02))
	b.mat = dark
	b.sect(-0.98, octo(0.05, 0.045, y+0.13), -0.62, octo(0.13, 0.095, y+0.06))
	b.mat = paintDark // tail
	b.slab(-0.018, 0.018, [2]float64{-1.02, y + 0.14}, [2]float64{-0.72, y + 0.14}, [2]float64{-0.92, y + 0.46}, [2]float64{-1.04, y + 0.46})
	b.mat = glass
	b.slab(-0.095, 0.095, [2]float64{0.4, y + 0.14}, [2]float64{0.74, y + 0.02}, [2]float64{0.66, y + 0.12}, [2]float64{0.48, y + 0.21}, [2]float64{0.4, y + 0.21})
	b.both(func() {
		b.mat = armor // the beams that hold the fans
		for _, z := range []float64{0.36, -0.42} {
			b.taper(0.4, y+0.03, z, 0.62, 0.07, 0.12, 0.92, 0.9, 0)
		}
		b.mat = paint
		b.with(move(V(0.05, y+0.14, 0)).mul(rotZ(-5)), func() {
			b.plan(-0.014, 0.014, 0.94, 0.12, -0.9, [2]float64{0, -0.76}, [2]float64{0.32, -0.88}, [2]float64{0.32, -1.0}, [2]float64{0, -0.98})
		})
		b.mat = gunmetal // the clamps
		for _, z := range []float64{0.2, -0.26} {
			top, el, tip := V(0.12, y-0.07, z), V(0.36, y-0.18, z), V(0.3, y-0.42, z)
			b.rod(10, 0.034, top, el)
			b.rod(10, 0.028, el, tip)
			b.mat = hazard
			b.at(el.X, el.Y, el.Z, func() { b.ball(12, 0.046) })
			b.mat = black
			b.box(0.27, y-0.43, z, 0.08, 0.05, 0.12)
			b.mat = gunmetal
		}
	})
	b.mat = hazard
	b.box(0, y-0.095, 0, 0.16, 0.035, 0.7)
	if b.some() {
		b.mat = steel // the hoist
		b.cylX(16, 0, y-0.115, -0.03, 0.05, 0.24)
		b.mat = armor
		b.box(0, y+0.2, -0.05, 0.14, 0.04, 0.5)
		b.mat = glow
		b.box(0, y+0.225, 0.02, 0.05, 0.012, 0.26)
		b.lamp(0, y-0.05, 0.84, 0.03, glowWarm)
		b.whip(0.06, y+0.18, -0.4, 0.3)
	}
	for i, p := range [][2]float64{{0.72, 0.36}, {-0.72, 0.36}, {0.72, -0.42}, {-0.72, -0.42}} {
		b.at(p[0], y+0.06, p[1], func() { b.liftFan(Rotor+Group(i), 0.29, 6) })
	}
	return b.finish(aoRays(lod), 0.35)
}

// Sunwing is a drone that is nearly all solar panel, with one short beam.
func Sunwing(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.6
	b.mat = paint
	b.sect(-0.34, octo(0.1, 0.075, y), 0.3, octo(0.13, 0.095, y))
	b.sect(0.3, octo(0.13, 0.095, y), 0.68, octo(0.05, 0.035, y-0.03))
	b.mat = dark
	b.sect(-0.86, octo(0.035, 0.03, y+0.03), -0.34, octo(0.08, 0.06, y))
	b.both(func() {
		b.with(move(V(0.1, y+0.02, 0)).mul(rotZ(4)), func() {
			b.mat = armor
			b.plan(-0.018, 0.012, 0.97, 0.5, 0, [2]float64{0, -0.25}, [2]float64{0.95, -0.2}, [2]float64{0.95, 0.16}, [2]float64{0, 0.27})
			b.mat = glass
			n := 5
			if !b.some() {
				n = 1
			}
			w := 0.82 / float64(n)
			for i := range n {
				x := 0.1 + w*(float64(i)+0.5)
				b.box(x, 0.018, -0.01, w-0.025, 0.012, 0.32-0.05*x)
			}
			b.mat = paint
			b.box(0.965, 0.0, -0.02, 0.04, 0.08, 0.42)
			b.mat = glow
			b.box(0.988, 0.0, -0.02, 0.01, 0.03, 0.28)
		})
		b.mat = paintDark // a V tail
		b.with(move(V(0.03, y+0.04, 0)).mul(rotZ(-42)), func() {
			b.slab(-0.011, 0.011, [2]float64{-0.9, 0}, [2]float64{-0.66, 0}, [2]float64{-0.8, 0.28}, [2]float64{-0.92, 0.28})
		})
	})
	b.astern(0, y+0.03, -0.84, func() { b.jet(0.05, 0.1, engineIon) })
	b.mat = gunmetal
	b.at(0, y-0.1, 0.3, func() { b.ball(16, 0.06) })
	b.group = Barrel
	b.ahead(0, y-0.1, 0.32, func() { b.gun(0.024, 0.24, true) })
	return b.finish(aoRays(lod), 0.35)
}

// Shrike is a strafer: a dart with its wings swept forward and a gun under
// each wing root.
func Shrike(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.6
	b.mat = paint
	b.sect(-0.5, octo(0.17, 0.12, y+0.02), 0.3, octo(0.16, 0.12, y+0.02))
	b.sect(0.3, octo(0.16, 0.12, y+0.02), 1.0, octo(0.035, 0.025, y-0.05))
	b.mat = dark
	b.sect(-0.82, octo(0.13, 0.09, y+0.04), -0.5, octo(0.17, 0.12, y+0.02))
	b.mat = glass
	b.slab(-0.075, 0.075, [2]float64{0.12, y + 0.13}, [2]float64{0.62, y + 0.02}, [2]float64{0.5, y + 0.13}, [2]float64{0.32, y + 0.21}, [2]float64{0.12, y + 0.22})
	b.mat = armor
	b.slab(-0.07, 0.07, [2]float64{-0.6, y + 0.12}, [2]float64{0.12, y + 0.13}, [2]float64{0.12, y + 0.22}, [2]float64{-0.5, y + 0.18})
	b.both(func() {
		b.with(move(V(0.14, y+0.01, 0)).mul(rotZ(-4)), func() {
			b.mat = paint // swept forward
			b.plan(-0.022, 0.022, 0.95, 0.4, -0.1, [2]float64{0, -0.55}, [2]float64{0.78, 0.16}, [2]float64{0.84, 0.42}, [2]float64{0.7, 0.4}, [2]float64{0, 0.06})
			b.mat = paintDark
			b.plan(0.004, 0.03, 0.95, 0.3, -0.12, [2]float64{0.08, -0.4}, [2]float64{0.52, 0.0}, [2]float64{0.52, 0.2}, [2]float64{0.08, 0.02})
			b.mat = glow
			b.with(move(V(0.812, 0, 0.29)).mul(rotY(13)), func() { b.box(0, 0, 0, 0.014, 0.022, 0.2) })
		})
		b.mat = paint // fins
		b.with(move(V(0.14, y+0.1, 0)).mul(rotZ(-28)), func() {
			b.slab(-0.014, 0.014, [2]float64{-0.86, 0}, [2]float64{-0.46, 0}, [2]float64{-0.76, 0.34}, [2]float64{-0.92, 0.34})
		})
		b.mat = armor // intakes
		b.slab(0.155, 0.255, [2]float64{-0.62, y - 0.08}, [2]float64{0.18, y - 0.06}, [2]float64{0.08, y + 0.07}, [2]float64{-0.62, y + 0.09})
		b.mat = black
		b.with(move(V(0.205, y+0.005, 0.14)).mul(rotX(-34)), func() { b.box(0, 0, 0, 0.08, 0.11, 0.02) })
		b.mat = dark // gun pods
		b.taper(0.3, y-0.1, 0.08, 0.13, 0.12, 0.44, 0.84, 0.86, 0)
		b.astern(0.1, y+0.04, -0.78, func() { b.jet(0.085, 0.2, engineIon) })
	})
	b.group = Barrel
	b.both(func() { b.ahead(0.3, y-0.1, 0.27, func() { b.rotary(0.045, 0.42) }) })
	return b.finish(aoRays(lod), 0.35)
}

// Harrier lobs one big missile from far off: a broad flying wing with the
// next round showing in its belly.
func Harrier(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.62
	b.mat = paint
	b.plan(y-0.05, y+0.1, 0.86, 0, -0.08, sym([2]float64{0.12, 0.8}, [2]float64{0.42, 0.18}, [2]float64{0.5, -0.36}, [2]float64{0.3, -0.62})...)
	b.mat = paintDark
	b.plan(y+0.1, y+0.17, 0.78, 0, -0.06, sym([2]float64{0.08, 0.5}, [2]float64{0.22, 0.1}, [2]float64{0.24, -0.4})...)
	b.mat = glass
	b.slab(-0.07, 0.07, [2]float64{0.3, y + 0.1}, [2]float64{0.62, y + 0.06}, [2]float64{0.5, y + 0.16}, [2]float64{0.34, y + 0.2})
	b.both(func() {
		b.mat = paint
		b.with(move(V(0.38, y+0.02, 0)).mul(rotZ(-5)), func() {
			b.plan(-0.026, 0.026, 0.95, 0.35, -0.3, [2]float64{0, 0.2}, [2]float64{0.66, -0.38}, [2]float64{0.66, -0.6}, [2]float64{0, -0.42})
			b.mat = glow
			b.box(0.655, 0, -0.49, 0.014, 0.026, 0.16)
		})
		b.mat = paintDark
		b.with(move(V(0.3, y+0.08, 0)).mul(rotZ(-14)), func() {
			b.slab(-0.016, 0.016, [2]float64{-0.72, 0}, [2]float64{-0.36, 0}, [2]float64{-0.62, 0.3}, [2]float64{-0.78, 0.3})
		})
		b.mat = armor
		b.taper(0.2, y+0.03, -0.5, 0.2, 0.17, 0.3, 0.9, 0.9, 0)
		b.astern(0.2, y+0.03, -0.62, func() { b.jet(0.082, 0.18, engineIon) })
		b.mat = dark // bay doors
		b.with(move(V(0.13, y-0.06, 0.06)).mul(rotZ(24)), func() { b.box(0, -0.055, 0, 0.018, 0.13, 0.74) })
	})
	b.group = Barrel
	b.ahead(0, y-0.12, -0.34, func() { // the missile
		b.mat = hullGrey
		b.lathe(18, [2]float64{0, 0}, [2]float64{0.066, 0}, [2]float64{0.066, 0.62}, [2]float64{0.04, 0.78}, [2]float64{0, 0.84})
		b.muzzleAt(0, 0.84, 0)
		b.mat = glowRed
		b.band(18, 0.066, 0.54, 0.04, 0.003)
		b.mat = hazard
		b.band(18, 0.066, 0.1, 0.05, 0.003)
	})
	return b.finish(aoRays(lod), 0.35)
}

// Guardian heals an army from the air: a disc on three fans with a ring of
// emitters under it.
func Guardian(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	const y = 0.62
	b.mat = armor
	b.at(0, y, 0, func() {
		b.lathe(36, [2]float64{0, -0.12}, [2]float64{0.3, -0.12}, [2]float64{0.46, -0.03}, [2]float64{0.46, 0.05}, [2]float64{0.4, 0.09}, [2]float64{0, 0.09})
		b.mat = paint
		b.lathe(36, [2]float64{0.38, 0.08}, [2]float64{0.33, 0.17}, [2]float64{0.16, 0.23}, [2]float64{0, 0.23})
		b.mat = glowBuild
		b.band(36, 0.46, -0.02, 0.05, 0.006)
		b.mat = gunmetal
		b.lathe(24, [2]float64{0, -0.22}, [2]float64{0.13, -0.22}, [2]float64{0.18, -0.12}, [2]float64{0, -0.12})
	})
	b.mat = glass
	b.slab(-0.12, 0.12, [2]float64{0.18, y + 0.16}, [2]float64{0.4, y + 0.07}, [2]float64{0.38, y + 0.14}, [2]float64{0.22, y + 0.22})
	for i, a := range []float64{60, 180, 300} {
		b.with(move(V(0, 0, 0)).mul(rotY(a)), func() {
			b.mat = paint
			b.taper(0, y+0.02, 0.5, 0.2, 0.09, 0.3, 0.8, 0.9, 0)
			b.mat = hazard
			b.box(0, y+0.075, 0.47, 0.13, 0.012, 0.04)
			b.at(0, y+0.04, 0.78, func() { b.liftFan(Rotor+Group(i), 0.24, 6) })
		})
	}
	if b.some() {
		b.mat = hazard // a cross on top
		b.box(0, y+0.235, -0.04, 0.05, 0.015, 0.2)
		b.box(0, y+0.235, -0.04, 0.2, 0.015, 0.05)
		b.whip(-0.1, y+0.2, -0.2, 0.3)
		b.both(func() { b.lamp(0.2, y+0.03, 0.42, 0.026, glowWarm) })
	}
	b.group = Arm
	b.both(func() {
		for _, z := range []float64{0.14, -0.14} {
			b.mat = gunmetal
			sh, el, wr := V(0.14, y-0.16, z), V(0.27, y-0.28, z*1.4), V(0.2, y-0.42, z*1.7)
			b.rod(10, 0.026, sh, el)
			b.rod(10, 0.021, el, wr)
			b.with(move(wr).mul(rotX(180)), func() { b.emitter(0.036) })
		}
	})
	return b.finish(aoRays(lod), 0.35)
}

// Bosun is the fleet's repair barge: a flat deck, a small bridge and a welding
// arm on each side.
func Bosun(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.17
	b.group = Body
	b.shipHull(1.16, -0.86, 0.84, 0.22)
	const d = 0.23
	b.mat = hullGrey // the bridge, off to the stern
	b.plan(d, d+0.24, 0.92, 0, -0.56, sym([2]float64{0.2, -0.32}, [2]float64{0.26, -0.42}, [2]float64{0.26, -0.72}, [2]float64{0.2, -0.78})...)
	b.mat = paint
	b.plan(d+0.24, d+0.32, 0.86, 0, -0.56, sym([2]float64{0.24, -0.36}, [2]float64{0.29, -0.46}, [2]float64{0.29, -0.7}, [2]float64{0.22, -0.76})...)
	b.mat = armor // wire drum
	b.cylX(26, 0, d+0.16, -0.06, 0.16, 0.42)
	b.mat = copper
	b.cylX(26, 0, d+0.16, -0.06, 0.172, 0.3)
	if b.some() {
		b.mat = glass
		b.plan(d+0.13, d+0.2, 0.97, 0, -0.56, sym([2]float64{0.194, -0.318}, [2]float64{0.254, -0.418}, [2]float64{0.254, -0.66})...)
		b.mat = gunmetal
		b.both(func() {
			b.cylX(18, 0.235, d+0.16, -0.06, 0.07, 0.05)
			b.slab(0.2, 0.225, [2]float64{-0.2, d}, [2]float64{0.08, d}, [2]float64{0.0, d + 0.22}, [2]float64{-0.12, d + 0.22})
			b.mat = hazard
			b.box(0.5, d+0.012, 0.0, 0.04, 0.02, 0.8)
			b.mat = paintDark // spares
			b.taper(0.2, d+0.06, 0.34, 0.2, 0.11, 0.2, 0.96, 0.96, 0)
			b.lamp(0.16, d+0.34, -0.36, 0.026, glowWarm)
			b.mat = gunmetal
		})
		b.whip(-0.14, d+0.3, -0.62, 0.36)
	}
	b.group = Arm
	b.both(func() {
		for _, z := range []float64{0.12, -0.3} {
			sh, el, wr := V(0.4, d+0.07, z), V(0.5, d+0.38, z+0.06), V(0.42, d+0.5, z+0.38)
			b.mat = gunmetal
			b.at(0.4, d, z, func() {
				b.lathe(18, [2]float64{0.085, 0}, [2]float64{0.085, 0.04}, [2]float64{0.06, 0.1}, [2]float64{0, 0.1})
			})
			b.mat = hazard
			b.rod(12, 0.038, sh, el)
			b.at(el.X, el.Y, el.Z, func() { b.ball(14, 0.052) })
			b.mat = gunmetal
			b.rod(12, 0.03, el, wr)
			b.with(move(wr).mul(rotX(112)), func() { b.emitter(0.045) })
		}
	})
	return b.finish(aoRays(lod), 0.4)
}

// Trebuchet is a bot with a rack of two tactical missiles over its shoulders.
func Trebuchet(lod int) *Model {
	b := newBuilder(lod, 0.013)
	b.maxLen = 0.16
	b.group = Body
	b.botLegs(legSpec{x: 0.3, hip: 0.72, knee: 0.4, kneeZ: 0.12, w: 0.24, plate: paintDark})
	b.mat = dark
	b.box(0, 0.74, 0, 0.6, 0.15, 0.42)
	b.mat = paint
	b.slab(-0.34, 0.34, [2]float64{-0.32, 0.8}, [2]float64{0.26, 0.8}, [2]float64{0.42, 0.96}, [2]float64{0.3, 1.18}, [2]float64{-0.36, 1.18})
	b.mat = glass
	b.with(move(V(0, 1.06, 0.385)).mul(rotX(-28)), func() { b.box(0, 0, 0, 0.34, 0.07, 0.03) })
	b.both(func() {
		b.mat = armor
		b.slab(0.34, 0.42, [2]float64{-0.24, 0.84}, [2]float64{0.24, 0.84}, [2]float64{0.18, 1.14}, [2]float64{-0.24, 1.14})
		b.lamp(0.22, 0.9, 0.36, 0.04, glowWarm)
	})
	if b.some() {
		b.whip(0.24, 1.16, -0.28, 0.4)
	}
	b.group = Barrel
	b.with(move(V(0, 1.24, -0.1)).mul(rotX(-24)), func() {
		b.mat = gunmetal
		b.cylX(18, 0, 0, 0, 0.08, 0.5)
		b.both(func() {
			b.mat = armor // the rail
			b.box(0.2, 0.06, 0.12, 0.09, 0.06, 0.96)
			b.ahead(0.2, 0.18, -0.34, func() {
				b.mat = hullGrey
				b.lathe(18, [2]float64{0, 0}, [2]float64{0.085, 0}, [2]float64{0.085, 0.72}, [2]float64{0.05, 0.92}, [2]float64{0, 0.98})
				b.muzzleAt(0, 0.98, 0)
				b.mat = paint
				b.band(18, 0.085, 0.3, 0.16, 0.004)
				b.mat = glowRed
				b.band(18, 0.085, 0.64, 0.04, 0.004)
			})
			b.mat = hazard
			b.box(0.2, 0.1, 0.0, 0.12, 0.04, 0.05)
		})
	})
	return b.finish(aoRays(lod), 0.5)
}
