package lookgen

// What hovers: a light tank, a destroyer, a carrier of interceptors and a swarm
// (TT-11). They float on a skirt with a light under it, over land, sea and lava.

// skirt is the cushion under a hovering hull of the convex outline xz: a black
// bag, wider at the top, lit from below. Its deck is at y h.
func (b *builder) skirt(h float64, xz [][2]float64) {
	inner := make([][2]float64, len(xz))
	for i, p := range xz {
		inner[i] = [2]float64{p[0] * 0.8, p[1] * 0.86}
	}
	b.mat = glow
	b.plan(0.03, 0.07, 1.04, 0, 0, inner...)
	b.mat = black
	b.plan(0.07, h*0.62, 1.22, 0, 0, inner...)
	b.mat = dark
	b.plan(h*0.62, h*0.74, 1.02, 0, 0, xz...)
	b.mat = armor
	b.plan(h*0.74, h, 0.96, 0, 0, xz...)
	if !b.some() {
		return
	}
	n := len(xz)
	for i, p := range xz { // the straps that hold the bag
		q := xz[(i+1)%n]
		for _, t := range []float64{0.25, 0.75} {
			x, z := p[0]+(q[0]-p[0])*t, p[1]+(q[1]-p[1])*t
			b.mat = gunmetal
			b.rod(6, 0.012, V(x*0.98, h*0.66, z*0.98), V(x*0.84, 0.09, z*0.89))
		}
	}
}

// Skiff is the hover tank: a flat hull, two lift fans and one gun.
func Skiff(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.group = Body
	out := sym([2]float64{0.26, 0.98}, [2]float64{0.6, 0.62}, [2]float64{0.7, 0.1}, [2]float64{0.7, -0.66}, [2]float64{0.5, -0.92})
	b.skirt(0.34, out)
	b.mat = paint
	b.plan(0.34, 0.47, 0.8, 0, -0.06, sym([2]float64{0.2, 0.86}, [2]float64{0.5, 0.54}, [2]float64{0.6, 0.08}, [2]float64{0.6, -0.6}, [2]float64{0.42, -0.82})...)
	for i := range 2 { // a group each: they turn about their own middles
		s := float64(1 - 2*i)
		b.at(0.33*s, 0.5, -0.5, func() { b.liftFan(Rotor+Group(i), 0.24, 6) })
	}
	b.group = Body
	b.both(func() {
		b.mat = paint
		b.slab(0.54, 0.64, [2]float64{-0.7, 0.32}, [2]float64{0.3, 0.32}, [2]float64{0.1, 0.5}, [2]float64{-0.62, 0.56})
		if b.some() {
			b.mat = hazard
			b.box(0.645, 0.4, -0.3, 0.012, 0.05, 0.5)
			b.lamp(0.3, 0.38, 0.86, 0.028, glowWarm)
		}
		b.mat = gunmetal
		b.astern(0.2, 0.4, -0.8, func() { b.engine(0.075, 0.2, engineIon) })
	})
	b.shipTurret(Turret, 0, 0.47, 0.18, 0.3, 0.05, 0.78, false, 0)
	return b.finish(aoRays(lod), 0.45)
}

// Corsair is the hover destroyer: a ship's upper half on a skirt, one gun house
// ahead and one behind the bridge.
func Corsair(lod int) *Model {
	b := newBuilder(lod, 0.009)
	b.maxLen = 0.15
	b.group = Body
	b.skirt(0.26, sym([2]float64{0.12, 1.08}, [2]float64{0.36, 0.78}, [2]float64{0.46, 0.36}, [2]float64{0.46, -0.8}, [2]float64{0.34, -1.0}))
	b.mat = paint
	b.plan(0.26, 0.38, 0.92, 0, -0.05, sym([2]float64{0.08, 1.02}, [2]float64{0.31, 0.74}, [2]float64{0.4, 0.34}, [2]float64{0.4, -0.76}, [2]float64{0.3, -0.94})...)
	b.mat = deck
	b.plan(0.38, 0.392, 1, 0, 0, sym([2]float64{0.06, 0.9}, [2]float64{0.27, 0.64}, [2]float64{0.35, 0.3}, [2]float64{0.35, -0.7}, [2]float64{0.26, -0.86})...)
	b.mat = paint // the bridge
	b.taper(0, 0.5, -0.02, 0.44, 0.24, 0.42, 0.84, 0.8, -0.02)
	b.mat = armor
	b.taper(0, 0.68, -0.05, 0.3, 0.13, 0.26, 0.86, 0.84, 0)
	b.mat = glow
	b.box(0, 0.7, 0.079, 0.22, 0.04, 0.012)
	b.shipMast(0.745, -0.08, 0.36)
	if b.some() {
		b.both(func() {
			b.mat = glow
			b.box(0.214, 0.47, -0.02, 0.012, 0.03, 0.28)
			b.mat = hazard
			b.box(0.4, 0.3, 0.1, 0.012, 0.05, 0.7)
			b.lamp(0.17, 0.36, 0.9, 0.022, glowWarm)
		})
		b.vent(0, 0.4, -0.76, 0.3, 0.12)
	}
	for i := range 2 {
		s := float64(1 - 2*i)
		b.at(0.24*s, 0.44, -0.3, func() { b.liftFan(Rotor+Group(i), 0.13, 6) })
	}
	b.group = Body
	b.both(func() { b.astern(0.18, 0.31, -0.93, func() { b.engine(0.07, 0.2, engineIon) }) })
	b.shipTurret(Turret, 0, 0.39, 0.46, 0.17, 0.028, 0.44, false, -0.055, 0.055)
	b.shipTurret(Turret2, 0, 0.39, -0.6, 0.14, 0.022, 0.32, true, -0.045, 0.045)
	return b.finish(aoRays(lod), 0.45)
}

// Warden carries one interceptor in a tilted cell, and a radar to see by.
func Warden(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.15
	b.group = Body
	b.skirt(0.32, sym([2]float64{0.4, 0.96}, [2]float64{0.74, 0.62}, [2]float64{0.78, -0.6}, [2]float64{0.5, -0.98}))
	b.mat = paint
	b.plan(0.32, 0.5, 0.88, 0, -0.02, sym([2]float64{0.34, 0.86}, [2]float64{0.66, 0.54}, [2]float64{0.68, -0.54}, [2]float64{0.42, -0.86})...)
	b.mat = paintDark // the cab
	b.taper(0, 0.58, 0.56, 0.56, 0.18, 0.34, 0.8, 0.64, -0.05)
	b.mat = glow
	b.with(move(V(0, 0.59, 0.695)).mul(rotX(-24)), func() { b.box(0, 0, 0, 0.36, 0.04, 0.012) })
	b.both(func() {
		b.mat = armor // the cradle's cheeks
		b.slab(0.24, 0.34, [2]float64{-0.6, 0.48}, [2]float64{0.26, 0.48}, [2]float64{0.1, 0.82}, [2]float64{-0.24, 0.9}, [2]float64{-0.6, 0.62})
		b.mat = steel
		b.cylX(18, 0.33, 0.74, -0.16, 0.08, 0.1)
		if b.some() {
			b.mat = hazard
			b.box(0.664, 0.4, 0, 0.012, 0.06, 0.8)
			b.lamp(0.42, 0.42, 0.74, 0.03, glowWarm)
			b.vent(0.48, 0.505, -0.5, 0.16, 0.26)
		}
		b.astern(0.3, 0.42, -0.82, func() { b.engine(0.085, 0.2, engineIon) })
	})
	b.with(move(V(0, 0.62, -0.52)).mul(rotX(42)), func() {
		b.mat = dark
		b.lathe(24, [2]float64{0, 0}, [2]float64{0.17, 0}, [2]float64{0.2, 0.05}, [2]float64{0.2, 0.95}, [2]float64{0.22, 0.97}, [2]float64{0.22, 1.03}, [2]float64{0.16, 1.03}, [2]float64{0.155, 0.9}, [2]float64{0, 0.9})
		b.mat = paint
		b.band(24, 0.2, 0.25, 0.16, 0.014)
		b.band(24, 0.2, 0.66, 0.16, 0.014)
		b.at(0, 0.9, 0, func() { b.missileHead(0.11, 0.3) })
	})
	b.group = Rotor
	b.pivot[Rotor] = V(-0.5, 0.52, 0.16)
	b.at(-0.5, 0.52, 0.16, func() {
		b.mat = gunmetal
		b.lathe(14, [2]float64{0.05, 0}, [2]float64{0.035, 0.28}, [2]float64{0, 0.28})
		b.mat = armor
		b.box(0, 0.34, 0, 0.36, 0.15, 0.05)
		b.mat = glow
		b.box(0, 0.34, 0.028, 0.3, 0.03, 0.008)
	})
	b.group = Body
	b.whip(0.5, 0.5, 0.2, 0.5)
	return b.finish(aoRays(lod), 0.45)
}

// Hive is a swarm of nine small machines that keep together.
func Hive(lod int) *Model {
	b := newBuilder(lod, 0.03)
	b.maxLen = 0.3
	b.group = Body
	for i, p := range [][3]float64{{0, 0.62, 0.62}, {0.5, 0.44, 0.36}, {-0.5, 0.5, 0.3}, {0.22, 0.86, 0.02}, {-0.26, 0.3, 0}, {0.7, 0.66, -0.2}, {-0.68, 0.72, -0.28}, {0.3, 0.36, -0.56}, {-0.24, 0.6, -0.64}} {
		b.with(move(V(p[0], p[1], p[2])).mul(rotY(float64(i*47%40)-20)), func() {
			b.mat = paint
			b.plan(-0.02, 0.05, 0.6, 0, -0.02, sym([2]float64{0.05, 0.2}, [2]float64{0.13, 0.04}, [2]float64{0.08, -0.16})...)
			b.mat = dark
			b.plan(-0.07, -0.02, 1.5, 0, 0, sym([2]float64{0.03, 0.14}, [2]float64{0.07, 0.02}, [2]float64{0.05, -0.1})...)
			b.both(func() {
				b.mat = gunmetal
				b.with(move(V(0.13, 0.03, -0.02)).mul(rotZ(16)), func() { b.box(0.06, 0, 0, 0.16, 0.016, 0.1) })
				if b.some() {
					b.mat = steel // jaws
					b.rod(5, 0.012, V(0.04, -0.03, 0.1), V(0.012, -0.05, 0.3))
				}
			})
			b.mat = glow
			b.box(0, 0.02, 0.17, 0.07, 0.03, 0.03)
			if i%3 == 0 {
				b.muzzleAt(0, 0, 0.3)
			}
		})
	}
	return b.finish(aoRays(lod), 0.4)
}
