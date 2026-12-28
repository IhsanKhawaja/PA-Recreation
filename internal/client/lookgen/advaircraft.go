package lookgen

// The second tier of the air family: four aircraft, the factory that makes
// them, and the turret that shoots them down. Same language as the first
// tier (swept paint, dark engines, ducted rotors) with more of everything.

// octo is an eight-sided cross-section in (x, y): half-width w, half-height h,
// centered on height y, its corners cut to half.
func octo(w, h, y float64) [][2]float64 {
	return [][2]float64{{-w, y - h*0.5}, {-w * 0.5, y - h}, {w * 0.5, y - h}, {w, y - h*0.5}, {w, y + h*0.5}, {w * 0.5, y + h}, {-w * 0.5, y + h}, {-w, y + h*0.5}}
}

// sect is a stretch of fuselage between two cross-sections.
func (b *builder) sect(z0 float64, a [][2]float64, z1 float64, c [][2]float64) {
	b.loft(pts2(a, z0), pts2(c, z1))
}

// unworn takes the worn edges off round shapes at the coarsest level, where
// they would spread over whole faces and hide the team's color.
func (b *builder) unworn() *builder {
	if b.lod == LOD2 {
		for g := range b.out {
			for i := range b.out[g].V {
				b.out[g].V[i].Edge = 0
			}
		}
	}
	return b
}

// jet is engine, plain from afar.
func (b *builder) jet(r, l float64, hot Mat) {
	if b.some() {
		b.engine(r, l, hot)
		return
	}
	old := b.mat
	b.mat = gunmetal
	b.lathe(20, [2]float64{r * 0.9, 0}, [2]float64{r * 0.86, l})
	b.mat = hot
	b.lathe(20, [2]float64{r * 0.86, l}, [2]float64{0, l * 0.8})
	b.exhaustAt(0, l, 0)
	b.mat = old
}

// loader is factoryArm, plain from afar.
func (b *builder) loader(l, bend, k float64) {
	if b.some() {
		b.factoryArm(l, bend, k)
		return
	}
	b.mat = hazard
	b.box(0, 0, l/2, 0.09*k, 0.085*k, l)
	b.with(move(V(0, 0, l)).mul(rotX(bend)), func() {
		b.taper(0, 0, l*0.3, 0.075*k, 0.07*k, l*0.72, 0.85, 0.9, 0)
		b.mat = glowBuild
		b.taper(0, 0, l*0.66+0.07*k, 0.06*k, 0.06*k, 0.14*k, 0.9, 0.9, 0)
		b.ahead(0, 0, l*0.66, func() { b.nozzleAt(0, 0.134*k, 0) })
	})
}

// liftFan is a ducted rotor on local +Y: outer radius r, its blades in group g.
func (b *builder) liftFan(g Group, r float64, blades int) {
	old := b.mat
	b.mat = paint
	in := r * 0.85
	if b.some() {
		b.lathe(32, [2]float64{in, -r * 0.24}, [2]float64{r * 0.95, -r * 0.24}, [2]float64{r, -r * 0.06}, [2]float64{r, r * 0.1}, [2]float64{r * 0.96, r * 0.22}, [2]float64{r * 0.88, r * 0.22}, [2]float64{in, r * 0.1}, [2]float64{in, -r * 0.24})
	} else {
		b.lathe(32, [2]float64{r, -r * 0.34}, [2]float64{r, r * 0.22}, [2]float64{in, r * 0.22})
	}
	b.mat = dark
	if b.some() {
		b.box(0, -r*0.12, 0, in*2, r*0.08, r*0.1)
		b.box(0, -r*0.12, 0, r*0.1, r*0.08, in*2)
	} else { // closed, which also keeps its wreck in one piece
		b.lathe(32, [2]float64{in, 0}, [2]float64{0, 0})
		b.lathe(32, [2]float64{0, -r * 0.34}, [2]float64{r, -r * 0.34})
	}
	if b.some() {
		b.mat = gunmetal
		b.at(0, -r*0.2, 0, func() { b.disc(16, r*0.18, r*0.22) })
		b.mat = armor // clamps on the rim
		b.round(4, func(int) { b.with(rotY(45), func() { b.box(0, r*0.02, r*0.985, r*0.3, r*0.3, r*0.07) }) })
		b.mat = glow
		b.round(4, func(int) { b.box(0, 0, r*1.0, r*0.34, r*0.05, r*0.03) })
	}
	b.pivot[g] = b.xf.T
	b.in(g, func() {
		b.at(0, r*0.06, 0, func() {
			b.mat = dark
			if !b.some() { // two long blades
				b.with(rotX(14), func() { b.box(0, 0, 0, r*1.6, r*0.05, r*0.2) })
				return
			}
			b.lathe(14, [2]float64{r * 0.17, 0}, [2]float64{r * 0.15, r * 0.09}, [2]float64{0, r * 0.15})
			b.round(blades, func(int) {
				b.with(move(V(r*0.46, r*0.02, 0)).mul(rotX(20)), func() { b.box(0, 0, 0, r*0.7, r*0.03, r*0.17) })
			})
		})
	})
	b.mat = old
}

// Skywright is the advanced air fabricator: a long pod under four big ducted
// rotors, with two ion lifters amidships, feedstock tanks on its back and two
// loader arms reaching past the nose.
func Skywright(lod int) *Model {
	b := newBuilder(lod, 0.0105)
	b.maxLen = 0.15
	b.group = Body
	const y = 0.62
	b.mat = paint
	b.sect(-0.42, octo(0.27, 0.2, y), 0.3, octo(0.3, 0.22, y))
	b.sect(0.3, octo(0.3, 0.22, y), 0.5, octo(0.22, 0.16, y-0.03))
	b.mat = dark
	b.sect(-0.64, octo(0.17, 0.12, y+0.02), -0.42, octo(0.27, 0.2, y))
	b.mat = glass
	b.sect(0.495, octo(0.2, 0.14, y-0.03), 0.64, octo(0.12, 0.075, y-0.06))
	b.both(func() { // the family's yellow belt
		b.mat = hazard
		b.slab(0.27, 0.318, [2]float64{-0.36, y - 0.045}, [2]float64{0.28, y - 0.05}, [2]float64{0.28, y + 0.05}, [2]float64{-0.36, y + 0.045})
		// Feedstock tanks along the back.
		b.ahead(0.135, y+0.245, -0.52, func() {
			b.mat = armor
			if !b.some() {
				b.lathe(24, [2]float64{0, 0}, [2]float64{0.108, 0.05}, [2]float64{0.108, 0.57}, [2]float64{0, 0.62})
			} else {
				b.lathe(22, [2]float64{0, 0}, [2]float64{0.06, 0.01}, [2]float64{0.108, 0.06}, [2]float64{0.108, 0.56}, [2]float64{0.06, 0.61}, [2]float64{0, 0.62})
				b.mat = hazard
				b.band(22, 0.108, 0.12, 0.05, 0.006)
				b.band(22, 0.108, 0.46, 0.05, 0.006)
				b.mat = glowBuild
				b.box(0, 0.31, -0.11, 0.03, 0.2, 0.012)
			}
		})
	})
	if b.some() {
		b.mat = paintDark // brow over the windscreen
		b.slab(-0.13, 0.13, [2]float64{0.26, y + 0.21}, [2]float64{0.5, y + 0.13}, [2]float64{0.56, y + 0.13}, [2]float64{0.5, y + 0.17}, [2]float64{0.26, y + 0.25})
		b.mat = armor
		for _, x := range []float64{-0.07, 0.07} {
			b.with(move(V(x, y+0.075, 0.575)).mul(rotX(27)), func() { b.box(0, 0, 0, 0.014, 0.014, 0.17) })
		}
		b.mat = copper
		b.both(func() {
			b.pipe(8, 0.016, V(0.135, y+0.245, 0.09), V(0.135, y+0.245, 0.15), V(0.2, y+0.12, 0.2))
			b.lamp(0.17, y-0.06, 0.5, 0.032, glowWarm)
			b.mat = armor
			b.pipe(10, 0.018, V(0.18, y-0.17, -0.12), V(0.26, y-0.4, -0.08), V(0.26, y-0.4, -0.5), V(0.18, y-0.12, -0.44)) // skids
		})
		b.vent(0, y+0.205, -0.27, 0.05, 0.2)
		b.mat = hazard // tail plate, with its lights
		b.sect(-0.665, octo(0.13, 0.085, y+0.02), -0.635, octo(0.145, 0.1, y+0.02))
		b.mat = black
		b.box(0, y+0.02, -0.667, 0.16, 0.08, 0.012)
		b.mat = glowRed
		b.both(func() { b.box(0.05, y+0.02, -0.674, 0.04, 0.03, 0.01) })
		b.mat = dark
		b.taper(0, y+0.25, 0.2, 0.16, 0.08, 0.14, 0.8, 0.8, 0)
		b.mat = glowRed
		b.at(0, y+0.29, 0.2, func() { b.ball(12, 0.032) })
		b.whip(0.05, y+0.13, -0.56, 0.42)
		b.whip(-0.05, y+0.13, -0.56, 0.32)
	}
	// Four rotors at the corners.
	for i, p := range [][2]float64{{0.73, 0.6}, {-0.73, 0.6}, {0.73, -0.64}, {-0.73, -0.64}} {
		s, f := sign(p[0]), sign(p[1])
		b.mat = gunmetal
		b.rod(12, 0.05, V(0.24*s, y+0.02, 0.3*f), V(p[0]-0.25*s, y+0.07, p[1]-0.21*f))
		if b.some() {
			b.mat = hazard
			b.rod(8, 0.022, V(0.24*s, y+0.09, 0.2*f), V(p[0]-0.24*s, y+0.12, p[1]-0.24*f))
		}
		b.at(p[0], y+0.08, p[1], func() { b.liftFan(Rotor+Group(i), 0.35, 6) })
	}
	// An ion lifter on each side, between them.
	b.both(func() {
		b.mat = armor
		b.box(0.36, y, -0.02, 0.16, 0.09, 0.2)
		b.at(0.57, y+0.02, -0.02, func() {
			b.mat = paintDark
			if !b.some() {
				b.lathe(28, [2]float64{0.2, -0.11}, [2]float64{0.21, 0.07}, [2]float64{0.13, 0.07})
				b.mat = engineIon
				b.lathe(28, [2]float64{0.13, 0.07}, [2]float64{0, 0.05})
				return
			}
			b.lathe(26, [2]float64{0, -0.11}, [2]float64{0.13, -0.11}, [2]float64{0.2, -0.05}, [2]float64{0.21, 0.04}, [2]float64{0.19, 0.08}, [2]float64{0.155, 0.08}, [2]float64{0.145, 0.03}, [2]float64{0, 0.03})
			b.mat = engineIon
			b.at(0, 0.025, 0, func() { b.disc(20, 0.125, 0.014) })
			if b.some() {
				b.with(rotX(180), func() { b.at(0, 0.105, 0, func() { b.disc(20, 0.11, 0.014) }) })
				b.mat = gunmetal
				for i := range 4 {
					b.box(-0.09+0.06*float64(i), 0.055, 0, 0.014, 0.03, 0.27)
				}
				b.box(0, 0.06, 0, 0.27, 0.03, 0.02)
			}
		})
		// Shoulder block that carries the arm.
		b.mat = dark
		b.taper(0.2, y-0.17, 0.32, 0.16, 0.14, 0.2, 1.1, 1.1, 0)
	})
	b.group = Arm
	b.both(func() {
		b.with(move(V(0.2, y-0.2, 0.36)).mul(rotX(4)), func() { b.loader(0.44, 52, 1.75) })
	})
	return b.unworn().finish(aoRays(lod), 0.45)
}

// rotary is a rapid-fire cannon along +Y: six thin barrels turning in clamps
// ahead of a fat breech. r is the bundle's radius, l the whole length.
func (b *builder) rotary(r, l float64) {
	old := b.mat
	b.mat = gunmetal
	b.muzzleAt(0, l*1.01, 0)
	if !b.some() {
		b.lathe(20, [2]float64{r * 1.25, 0}, [2]float64{r * 1.25, l * 0.32}, [2]float64{r, l * 0.36}, [2]float64{r, l}, [2]float64{0, l})
		b.mat = old
		return
	}
	b.lathe(20, [2]float64{0, 0}, [2]float64{r * 1.15, 0}, [2]float64{r * 1.35, l * 0.04}, [2]float64{r * 1.35, l * 0.26}, [2]float64{r * 1.05, l * 0.34}, [2]float64{0, l * 0.34})
	b.round(6, func(int) {
		b.at(r*0.68, l*0.3, 0, func() { b.disc(10, r*0.3, l*0.7) })
	})
	b.mat = dark
	b.at(0, l*0.3, 0, func() { b.disc(10, r*0.42, l*0.62) })
	for _, k := range []float64{0.56, 0.9} {
		b.lathe(20, [2]float64{0, l * k}, [2]float64{r * 1.12, l * k}, [2]float64{r * 1.12, l * (k + 0.055)}, [2]float64{0, l * (k + 0.055)})
	}
	b.mat = glow
	b.band(20, r*1.35, l*0.1, l*0.03, r*0.06)
	b.band(20, r*1.35, l*0.17, l*0.03, r*0.06)
	b.mat = old
}

// Vulture is the gunship: a hunched body hanging between two lift fans, with
// clawed wings that hook forward around a pair of rotary cannons.
func Vulture(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.15
	b.group = Body
	const y = 0.6
	b.mat = paint // the hunched back
	b.sect(-0.4, octo(0.19, 0.16, y+0.04), 0.16, octo(0.27, 0.25, y+0.05))
	b.sect(0.16, octo(0.27, 0.25, y+0.05), 0.48, octo(0.19, 0.16, y-0.04))
	b.mat = paintDark
	b.sect(0.48, octo(0.19, 0.16, y-0.04), 0.76, octo(0.09, 0.07, y-0.13))
	b.mat = dark // tail boom
	b.sect(-0.95, octo(0.055, 0.05, y+0.095), -0.4, octo(0.13, 0.12, y+0.05))
	b.both(func() {
		b.mat = paint
		b.with(move(V(0.03, y+0.09, 0)).mul(rotZ(-6)), func() {
			b.plan(-0.022, 0.022, 0.94, 0.15, -0.9, [2]float64{0, -0.66}, [2]float64{0.38, -0.9}, [2]float64{0.38, -1.06}, [2]float64{0, -0.92})
		})
		b.with(move(V(0.4, y+0.06, 0)).mul(rotZ(-24)), func() {
			b.slab(-0.016, 0.016, [2]float64{-1.09, -0.08}, [2]float64{-0.9, -0.06}, [2]float64{-0.98, 0.2}, [2]float64{-1.1, 0.2})
			b.mat = glow
			b.box(0, 0.185, -1.045, 0.036, 0.016, 0.09)
		})
	})
	// Visor and chin eye.
	b.mat = glass
	b.slab(-0.12, 0.12, [2]float64{0.28, y + 0.17}, [2]float64{0.6, y + 0.03}, [2]float64{0.55, y + 0.12}, [2]float64{0.42, y + 0.2}, [2]float64{0.28, y + 0.27})
	if b.some() {
		b.mat = gunmetal
		b.at(0, y-0.22, 0.56, func() { b.ball(20, 0.075) })
		b.lamp(0, y-0.22, 0.6, 0.038, glowRed)
		b.mat = armor // spine plates over the hump
		b.slab(-0.075, 0.075, [2]float64{-0.36, y + 0.18}, [2]float64{0.24, y + 0.27}, [2]float64{0.14, y + 0.345}, [2]float64{-0.32, y + 0.255})
		b.mat = glow
		b.with(move(V(0, y+0.303, -0.09)).mul(rotX(-11)), func() { b.box(0, 0, 0, 0.03, 0.014, 0.34) })
		b.whip(0.05, y+0.22, -0.34, 0.34)
		b.both(func() {
			b.with(move(V(0.105, y+0.257, -0.12)).mul(rotX(-9)), func() { b.vent(0.028, 0, 0, 0.07, 0.24) })
			b.mat = armor // jaw plates
			b.slab(0.17, 0.225, [2]float64{0.3, y - 0.17}, [2]float64{0.56, y - 0.15}, [2]float64{0.6, y - 0.08}, [2]float64{0.46, y + 0.0}, [2]float64{0.3, y + 0.02})
			b.lamp(0.135, y-0.1, 0.64, 0.024, glowWarm)
		})
	}
	b.both(func() {
		// Engines tucked in behind the shoulders.
		b.mat = armor
		b.with(move(V(0.2, 0, 0)), func() { b.sect(-0.48, octo(0.075, 0.075, y+0.12), -0.05, octo(0.09, 0.09, y+0.1)) })
		b.astern(0.2, y+0.12, -0.46, func() { b.jet(0.068, 0.15, engineIon) })
		// Gun cradle, under the wing: a spar ahead of the fan, and armor hooked
		// around it.
		b.mat = dark
		b.taper(0.43, y-0.09, 0.3, 0.17, 0.16, 0.34, 0.86, 0.9, 0)
		b.mat = paint
		b.plan(y-0.03, y+0.075, 0.94, 0.6, 0.34, [2]float64{0.2, 0.26}, [2]float64{0.92, 0.27}, [2]float64{0.92, 0.41}, [2]float64{0.2, 0.47})
		if !b.some() { // the hooked armor in one piece
			b.plan(y-0.09, y+0.09, 0.9, 0.95, 0.1, [2]float64{0.84, -0.5}, [2]float64{0.98, -0.42}, [2]float64{1.07, -0.2}, [2]float64{1.05, 0.5}, [2]float64{0.93, 0.92}, [2]float64{0.87, 0.6})
			b.mat = armor
			b.box(0.55, y-0.01, -0.45, 0.6, 0.16, 0.14)
			return
		}
		b.plan(y-0.03, y+0.085, 0.86, 0.97, 0.4, [2]float64{0.88, 0.18}, [2]float64{1.07, 0.18}, [2]float64{1.04, 0.52}, [2]float64{0.93, 0.92}, [2]float64{0.88, 0.62})
		b.mat = paintDark
		b.plan(y-0.05, y+0.095, 0.86, 0.98, -0.02, [2]float64{0.9, -0.26}, [2]float64{1.03, -0.2}, [2]float64{1.07, 0.17}, [2]float64{0.9, 0.17})
		b.mat = armor
		b.plan(y-0.03, y+0.07, 0.86, 0.9, -0.36, [2]float64{0.76, -0.4}, [2]float64{0.9, -0.27}, [2]float64{1.03, -0.21}, [2]float64{0.98, -0.42}, [2]float64{0.84, -0.54})
		b.plan(y-0.03, y+0.07, 0.86, 0.55, -0.45, [2]float64{0.28, -0.39}, [2]float64{0.75, -0.4}, [2]float64{0.7, -0.53}, [2]float64{0.34, -0.5})
		if b.some() {
			b.mat = glow
			b.with(move(V(1.05, y+0.03, 0.36)).mul(rotY(-6)), func() { b.box(0, 0, 0, 0.014, 0.022, 0.24) })
			b.mat = hazard // warning marks around the fan
			b.box(0.56, y+0.078, 0.31, 0.44, 0.01, 0.025)
			b.mat = steel
			b.with(move(V(0.925, y+0.02, 0.86)).mul(rotX(-8)), func() { b.taper(0, 0, 0, 0.05, 0.05, 0.16, 0.7, 0.7, -0.01) }) // claw tip
		}
		// Its ammunition feed.
		if b.some() {
			b.mat = hazard
			b.box(0.43, y-0.1, 0.475, 0.12, 0.03, 0.012)
			b.mat = armor
			b.cylX(20, 0.43, y-0.17, 0.1, 0.095, 0.15)
			b.mat = copper
			for i := range 6 {
				b.with(move(V(0.345-0.026*float64(i), y-0.12+0.01*float64(i), 0.2)).mul(rotZ(12)), func() { b.box(0, 0, 0, 0.018, 0.028, 0.1) })
			}
		}
	})
	for i, x := range []float64{0.6, -0.6} {
		b.at(x, y+0.03, -0.08, func() {
			b.liftFan(Rotor+Group(i), 0.345, 7)
			if b.some() { // the frame its armor hangs on
				b.mat = dark
				b.lathe(32, [2]float64{0.335, -0.045}, [2]float64{0.4, -0.04}, [2]float64{0.4, 0.025}, [2]float64{0.335, 0.03})
			}
		})
	}
	b.group = Barrel
	b.both(func() { b.ahead(0.43, y-0.1, 0.4, func() { b.rotary(0.056, 0.64) }) })
	return b.unworn().finish(aoRays(lod), 0.45)
}

// Falcon is the heavy fighter: the Kite's nose and fins on a body twice as
// broad, with cranked wings, three engines, and a long lance on each side
// that turns the needle into a trident.
func Falcon(lod int) *Model {
	b := newBuilder(lod, 0.0105)
	b.maxLen = 0.15
	b.group = Body
	const y = 0.6
	b.mat = paint
	b.sect(0.5, octo(0.135, 0.1, y), 1.12, octo(0.028, 0.02, y-0.03))
	b.sect(-0.25, octo(0.2, 0.15, y+0.02), 0.5, octo(0.135, 0.1, y))
	b.mat = dark
	b.sect(-0.78, octo(0.15, 0.11, y+0.02), -0.25, octo(0.2, 0.15, y+0.02))
	b.mat = glass
	b.slab(-0.072, 0.072, [2]float64{0.12, y + 0.12}, [2]float64{0.74, y + 0.05}, [2]float64{0.58, y + 0.155}, [2]float64{0.36, y + 0.21}, [2]float64{0.16, y + 0.2})
	b.mat = paintDark // spine from the canopy to the tail
	b.slab(-0.06, 0.06, [2]float64{-0.74, y + 0.1}, [2]float64{0.16, y + 0.13}, [2]float64{0.16, y + 0.2}, [2]float64{-0.1, y + 0.235}, [2]float64{-0.7, y + 0.17})
	if b.some() {
		b.mat = glow
		b.with(move(V(0, y+0.21, -0.38)).mul(rotX(-6)), func() { b.box(0, 0, 0, 0.026, 0.016, 0.4) })
		b.mat = armor // canopy frame
		b.with(move(V(0, y+0.165, 0.5)), func() { b.box(0, 0, 0, 0.15, 0.05, 0.02) })
		b.mat = steel
		b.ahead(0, y-0.03, 1.1, func() { b.disc(8, 0.008, 0.12) })
		b.mat = hullGrey // radome
		b.sect(0.95, octo(0.0605, 0.045, y-0.0215), 1.13, octo(0.029, 0.021, y-0.03))
	}
	b.both(func() {
		// Engine nacelles, with a chin intake each.
		b.with(move(V(0.315, 0, 0)), func() {
			b.mat = armor
			b.sect(-0.74, octo(0.125, 0.115, y), 0.34, octo(0.115, 0.12, y-0.01))
			b.mat = paint
			b.slab(-0.075, 0.075, [2]float64{-0.62, y + 0.05}, [2]float64{0.42, y + 0.05}, [2]float64{0.3, y + 0.14}, [2]float64{-0.58, y + 0.14})
			if b.some() {
				b.mat = dark // intake lip
				b.taper(0, y-0.075, 0.35, 0.2, 0.1, 0.09, 1.02, 1, 0.03)
				b.mat = black
				b.box(0, y-0.078, 0.392, 0.16, 0.068, 0.03)
				b.vent(0, y+0.14, -0.4, 0.1, 0.24)
				b.mat = hazard
				b.box(0, y+0.142, 0.02, 0.12, 0.012, 0.03)
			}
			b.astern(0, y, -0.72, func() { b.jet(0.115, 0.26, engineIon) })
			// Fins, canted out, and a short one below.
			b.mat = paint
			b.with(move(V(0.05, y+0.08, 0)).mul(rotZ(-18)), func() {
				b.slab(-0.017, 0.017, [2]float64{-0.98, 0.02}, [2]float64{-0.3, 0}, [2]float64{-0.72, 0.46}, [2]float64{-1.0, 0.46})
				b.mat = glow
				b.box(0, 0.43, -0.87, 0.038, 0.016, 0.2)
				if b.some() {
					b.mat = paintDark
					b.slab(-0.021, 0.021, [2]float64{-0.94, 0.06}, [2]float64{-0.76, 0.06}, [2]float64{-0.88, 0.36}, [2]float64{-0.96, 0.36})
				}
			})
			b.mat = paintDark
			b.with(move(V(0.05, y-0.08, 0)).mul(rotZ(22)), func() {
				b.slab(-0.013, 0.013, [2]float64{-0.78, -0.2}, [2]float64{-0.62, -0.2}, [2]float64{-0.38, 0}, [2]float64{-0.74, 0})
			})
		})
		// Cranked wing: a broad inner panel and a swept outer one.
		b.with(move(V(0.4, y, 0)).mul(rotZ(-3)), func() {
			b.mat = paint
			under := 0.0 // from afar a little thicker, so that its wreck keeps them
			if !b.some() {
				under = 0.045
			}
			b.plan(-0.034-under, 0.034, 0.95, 0.15, -0.25, [2]float64{0, 0.3}, [2]float64{0.33, -0.12}, [2]float64{0.33, -0.62}, [2]float64{0, -0.66})
			b.plan(-0.024-under, 0.024, 0.94, 0.45, -0.45, [2]float64{0.32, -0.12}, [2]float64{0.66, -0.62}, [2]float64{0.68, -0.86}, [2]float64{0.32, -0.62})
			if !b.some() {
				return
			}
			b.mat = armor // leading edge and flaps
			b.with(move(V(0.165, 0, 0.09)).mul(rotY(51.8)), func() { b.box(0, 0, 0.008, 0.5, 0.076, 0.045) })
			b.box(0.17, 0, -0.655, 0.28, 0.034, 0.07)
			b.with(move(V(0.5, 0, -0.75)).mul(rotY(33.7)), func() { b.box(0, 0, 0, 0.36, 0.028, 0.06) })
			b.mat = paintDark
			b.plan(0, 0.04, 0.95, 0.15, -0.3, [2]float64{0.07, 0.03}, [2]float64{0.27, -0.21}, [2]float64{0.27, -0.55}, [2]float64{0.07, -0.57})
			b.mat = glow
			b.box(0.672, 0, -0.74, 0.014, 0.024, 0.22)
			for i, x := range []float64{0.2, 0.42} { // two missiles a side
				z := -0.44 - 0.22*float64(i)
				b.ahead(x, -0.085, z, func() {
					b.mat = hullGrey
					b.lathe(14, [2]float64{0, 0}, [2]float64{0.034, 0}, [2]float64{0.034, 0.4}, [2]float64{0.02, 0.49}, [2]float64{0, 0.52})
					b.mat = glowRed
					b.band(14, 0.034, 0.34, 0.025, 0.002)
					if b.fine() {
						b.mat = dark
						b.round(4, func(int) { b.box(0.045, 0.04, 0, 0.05, 0.07, 0.006) })
					}
				})
				b.mat = dark
				b.box(x, -0.042, z+0.2, 0.022, 0.05, 0.2)
			}
		})
		b.mat = paintDark // canards
		b.with(move(V(0.09, y+0.02, 0)).mul(rotZ(5)), func() {
			b.plan(-0.013, 0.013, 0.94, 0.1, 0.6, [2]float64{0, 0.76}, [2]float64{0.18, 0.58}, [2]float64{0.18, 0.51}, [2]float64{0, 0.54})
		})
	})
	b.astern(0, y+0.02, -0.76, func() { b.jet(0.085, 0.2, engineIon) })
	b.group = Barrel
	b.both(func() {
		b.mat = dark
		b.taper(0.355, y+0.035, 0.34, 0.12, 0.12, 0.24, 0.85, 0.9, 0)
		b.ahead(0.355, y+0.035, 0.38, func() { b.gun(0.034, 0.62, true) })
	})
	return b.unworn().finish(aoRays(lod), 0.4)
}

// bomb is a heavy bomb lying along +Y, its nose at length l.
func (b *builder) bomb(r, l float64) {
	b.mat = hullGrey
	b.lathe(16, [2]float64{0, 0}, [2]float64{r * 0.6, 0}, [2]float64{r, l * 0.3}, [2]float64{r, l * 0.72}, [2]float64{r * 0.6, l * 0.94}, [2]float64{0, l})
	b.mat = glowRed
	b.band(16, r, l*0.6, l*0.07, r*0.04)
	if b.fine() {
		b.mat = dark
		b.round(4, func(int) { b.box(r*0.8, l*0.06, 0, r*0.7, l*0.2, r*0.1) })
	}
}

// Stormcrow is the heavy bomber: a slab-shouldered fortress on a thick,
// armored wing with six engines, two tail booms and a bay of six great bombs.
func Stormcrow(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.15
	b.wear = 0.013
	b.group = Body
	const y = 0.62
	b.mat = paint
	b.sect(-0.5, octo(0.19, 0.21, y), 0.5, octo(0.2, 0.22, y))
	b.sect(-0.84, octo(0.07, 0.08, y+0.09), -0.5, octo(0.19, 0.21, y))
	b.mat = paintDark
	b.sect(0.5, octo(0.2, 0.22, y), 0.84, octo(0.13, 0.13, y-0.06))
	b.mat = glass
	b.sect(0.835, octo(0.115, 0.115, y-0.06), 0.95, octo(0.07, 0.065, y-0.075))
	b.slab(-0.095, 0.095, [2]float64{0.42, y + 0.2}, [2]float64{0.74, y + 0.09}, [2]float64{0.68, y + 0.19}, [2]float64{0.56, y + 0.285}, [2]float64{0.42, y + 0.29})
	if b.some() {
		b.mat = armor // framing over both windows
		for _, x := range []float64{-0.05, 0.05} {
			b.with(move(V(x, y+0.241, 0.622)).mul(rotX(38.4)), func() { b.box(0, 0, 0, 0.01, 0.012, 0.155) })
		}
		b.box(0, y+0.292, 0.49, 0.2, 0.012, 0.02)
		b.box(0, y+0.0, 0.89, 0.115, 0.014, 0.12)
		b.box(0, y-0.066, 0.895, 0.2, 0.014, 0.1)
		b.mat = steel
		b.ahead(0.03, y-0.08, 0.94, func() { b.disc(8, 0.006, 0.12) })
		// Dorsal armor, step by step down the back, with the reactor's light between.
		for i := range 4 {
			z := 0.28 - 0.2*float64(i)
			b.mat = armor
			b.slab(-0.105, 0.105, [2]float64{z - 0.085, y + 0.19}, [2]float64{z + 0.085, y + 0.19}, [2]float64{z + 0.06, y + 0.265}, [2]float64{z - 0.085, y + 0.245})
			b.mat = glow
			b.box(0, y+0.215, z-0.1, 0.17, 0.02, 0.018)
			b.mat = steel
			b.both(func() { b.bolt(0.08, y+0.255, z, 0.009) })
		}
		b.vent(0, y+0.205, -0.5, 0.15, 0.1)
		b.whip(0.05, y+0.23, 0.38, 0.22)
		b.whip(-0.05, y+0.17, -0.62, 0.26)
		// Bomb bay, doors open.
		b.mat = black
		b.box(0, y-0.215, -0.02, 0.2, 0.02, 0.8)
		b.both(func() {
			b.mat = armor
			b.with(move(V(0.12, y-0.225, -0.02)).mul(rotZ(24)), func() { b.box(0.012, -0.05, 0, 0.014, 0.12, 0.8) })
			b.mat = hazard
			b.with(move(V(0.12, y-0.225, -0.02)).mul(rotZ(24)), func() { b.box(0.012, -0.113, 0, 0.016, 0.012, 0.78) })
			for i := range 3 {
				b.ahead(0.052, y-0.235, -0.37+0.25*float64(i), func() { b.bomb(0.045, 0.21) })
			}
		})
	}
	b.both(func() {
		// Shoulders: the wing's root is as thick as a house.
		b.mat = paint
		b.slab(0.17, 0.42, [2]float64{-0.5, y - 0.09}, [2]float64{0.4, y - 0.11}, [2]float64{0.54, y - 0.02}, [2]float64{0.42, y + 0.115}, [2]float64{-0.46, y + 0.135})
		if b.some() {
			b.mat = paintDark
			b.slab(0.22, 0.38, [2]float64{-0.4, y + 0.12}, [2]float64{0.3, y + 0.1}, [2]float64{0.27, y + 0.145}, [2]float64{-0.38, y + 0.16})
			b.with(move(V(0.3, y+0.152, 0.13)).mul(rotX(1.3)), func() { b.vent(0, 0, 0, 0.11, 0.18) })
			b.with(move(V(0.3, y+0.157, -0.2)).mul(rotX(1.3)), func() { b.vent(0, 0, 0, 0.11, 0.22) })
			b.mat = hazard
			b.box(0.3, y+0.156, -0.035, 0.13, 0.012, 0.022)
			b.mat = glowWarm // cabin lights in the leading edge
			for i := range 3 {
				b.with(move(V(0.23+0.065*float64(i), y+0.055, 0.475)).mul(rotX(-41)), func() { b.box(0, 0, 0, 0.036, 0.02, 0.012) })
			}
			b.lamp(0.3, y-0.05, 0.5, 0.022, glowWarm)
		}
		// Wing, inner and outer, armored along the front.
		b.with(move(V(0.4, y+0.02, 0)).mul(rotZ(2)), func() {
			b.mat = paint
			b.plan(-0.06, 0.06, 0.95, 0.15, 0, [2]float64{0, 0.4}, [2]float64{0.34, 0.27}, [2]float64{0.34, -0.4}, [2]float64{0, -0.46})
			b.plan(-0.042, 0.042, 0.93, 0.48, -0.03, [2]float64{0.33, 0.27}, [2]float64{0.68, 0.05}, [2]float64{0.68, -0.28}, [2]float64{0.33, -0.4})
			if !b.some() {
				return
			}
			b.mat = armor
			b.with(move(V(0.17, 0, 0.337)).mul(rotY(20.9)), func() { b.box(0, 0, 0, 0.36, 0.135, 0.05) })
			b.with(move(V(0.505, 0, 0.162)).mul(rotY(32.2)), func() { b.box(0, 0, 0, 0.4, 0.096, 0.045) })
			b.with(move(V(0.17, 0, -0.44)).mul(rotY(-10)), func() { b.box(0, 0, 0, 0.32, 0.05, 0.07) }) // flaps
			b.with(move(V(0.505, 0, -0.345)).mul(rotY(-18.9)), func() { b.box(0, 0, 0, 0.35, 0.04, 0.06) })
			b.mat = paintDark
			b.plan(0, 0.05, 0.93, 0.5, -0.06, [2]float64{0.57, 0.08}, [2]float64{0.65, 0.03}, [2]float64{0.65, -0.24}, [2]float64{0.57, -0.27})
			b.mat = glow
			b.box(0.682, 0, -0.085, 0.014, 0.03, 0.2)
			b.mat = hazard
			b.box(0.235, 0.062, -0.3, 0.12, 0.01, 0.02)
			b.vent(0.235, 0.06, -0.1, 0.11, 0.16)
			b.mat = steel
			for i := range 3 {
				b.bolt(0.31, 0.06, 0.1-0.2*float64(i), 0.009)
				b.bolt(0.03, 0.06, 0.2-0.2*float64(i), 0.009)
			}
		})
		// Three engines a side, slung under the wing with a rib over each.
		for i, x := range []float64{0.525, 0.745, 0.945} {
			r, z := 0.092-0.009*float64(i), 0.5-0.13*float64(i)
			yy := y - 0.035 + 0.007*float64(i)
			b.mat = armor
			b.ahead(x, yy, -0.36, func() {
				l := z + 0.36
				if !b.some() {
					b.lathe(24, [2]float64{r * 0.85, 0}, [2]float64{r * 1.05, l * 0.5}, [2]float64{r * 0.95, l}, [2]float64{0, l * 0.9})
					return
				}
				b.lathe(26, [2]float64{r * 0.75, 0}, [2]float64{r * 0.95, 0.07}, [2]float64{r * 1.05, l * 0.5}, [2]float64{r, l * 0.96}, [2]float64{r * 0.9, l}, [2]float64{r * 0.78, l}, [2]float64{r * 0.72, l * 0.92}, [2]float64{0, l * 0.92})
				b.mat = paint
				b.lathe(26, [2]float64{r * 1.0, l * 0.64}, [2]float64{r * 1.1, l * 0.66}, [2]float64{r * 1.06, l * 0.86}, [2]float64{r * 0.99, l * 0.88})
				b.mat = gunmetal
				b.at(0, l*0.93, 0, func() {
					if b.fine() {
						b.round(9, func(int) {
							b.with(move(V(r*0.42, 0, 0)).mul(rotX(35)), func() { b.box(0, 0, 0, r*0.62, 0.005, r*0.24) })
						})
					}
					b.lathe(12, [2]float64{r * 0.2, 0}, [2]float64{r * 0.14, 0.02}, [2]float64{0, 0.03})
				})
			})
			b.astern(x, yy, -0.33, func() { b.jet(r*0.86, 0.17, engineIon) })
			if b.some() {
				b.mat = paintDark
				top := y + 0.082 + 0.0349*(x-0.4)
				if i > 0 {
					top -= 0.018
				}
				b.taper(x, top, z-0.29, 0.055, 0.03, 0.3, 0.7, 0.85, 0)
				b.mat = hazard
				b.box(x, top+0.016, z-0.41, 0.034, 0.006, 0.018)
			}
		}
		// Tail booms and their fins.
		b.mat = dark
		b.slab(0.27, 0.35, [2]float64{-1.0, y + 0.06}, [2]float64{-0.44, y - 0.04}, [2]float64{-0.44, y + 0.1}, [2]float64{-1.0, y + 0.13})
		b.mat = paint
		b.with(move(V(0.31, y+0.1, 0)).mul(rotZ(-8)), func() {
			b.slab(-0.022, 0.022, [2]float64{-1.08, 0}, [2]float64{-0.7, 0}, [2]float64{-0.9, 0.36}, [2]float64{-1.08, 0.36})
			b.mat = glow
			b.box(0, 0.335, -1.0, 0.05, 0.016, 0.1)
			if b.some() {
				b.mat = paintDark
				b.slab(-0.027, 0.027, [2]float64{-1.06, 0.05}, [2]float64{-0.96, 0.05}, [2]float64{-1.0, 0.29}, [2]float64{-1.06, 0.29})
				b.mat = glowRed
				b.at(0, 0.365, -1.03, func() { b.ball(8, 0.014) })
			}
		})
		b.mat = paint
		b.plan(y+0.085, y+0.12, 0.96, 0.25, -0.93, [2]float64{0, -0.8}, [2]float64{0.31, -0.84}, [2]float64{0.56, -0.93}, [2]float64{0.56, -1.04}, [2]float64{0, -1.04})
		if b.some() {
			b.mat = armor
			b.box(0.27, y+0.102, -1.05, 0.5, 0.02, 0.04)
			b.mat = hazard
			b.box(0.31, y+0.075, -0.62, 0.084, 0.012, 0.03)
			b.mat = glowWarm // cabin windows
			for i := range 5 {
				b.with(move(V(0.15, y+0.166, 0.3-0.09*float64(i))).mul(rotZ(-48)), func() { b.box(0, 0, 0, 0.024, 0.012, 0.045) })
			}
		}
	})
	b.group = Barrel
	b.muzzleAt(0, y-0.28, 0)
	return b.unworn().finish(aoRays(lod), 0.4)
}

// AdvAirFactory is the advanced air factory: the basic one's landing pad,
// ringed by a rail on which four builder arms ride, before a hangar as wide
// as the pad with a second pad on its roof and a taller control tower.
func AdvAirFactory(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.17
	b.wear = 0.014
	b.group = Body
	const padZ = 0.13
	b.plinth(1.07)
	b.at(0, 0, -0.76, func() { b.slabFoot(2.02, 0.62) })
	b.mat = deck
	b.at(0, 0.05, 0, func() {
		b.lathe(48, [2]float64{1.02, 0}, [2]float64{1.02, 0.08}, [2]float64{0.98, 0.11}, [2]float64{0, 0.11})
	})
	b.at(0, 0.16, padZ, func() {
		// The raised pad inside the rail.
		b.mat = armor
		b.lathe(44, [2]float64{0.6, 0}, [2]float64{0.57, 0.03}, [2]float64{0, 0.03})
		b.mat = steel
		if !b.some() {
			b.lathe(48, [2]float64{0.82, 0.012}, [2]float64{0.7, 0.012})
			b.at(0, 0.03, 0, func() { b.mat = paint; b.lathe(40, [2]float64{0.33, 0.008}, [2]float64{0, 0.008}) })
			return
		}
		if b.fine() { // the rail, two tracks of it
			for _, r := range []float64{0.695, 0.795} {
				b.lathe(56, [2]float64{r, 0}, [2]float64{r + 0.004, 0.024}, [2]float64{r + 0.022, 0.024}, [2]float64{r + 0.026, 0})
			}
		} else {
			b.lathe(56, [2]float64{0.722, 0.02}, [2]float64{0.7, 0.02})
			b.lathe(56, [2]float64{0.819, 0.02}, [2]float64{0.797, 0.02})
		}
		b.at(0, 0.03, 0, func() {
			b.mat = hullGrey
			b.lathe(44, [2]float64{0.45, 0}, [2]float64{0.46, 0.006}, [2]float64{0.49, 0.006}, [2]float64{0.5, 0})
			b.mat = paint
			b.lathe(40, [2]float64{0.31, 0}, [2]float64{0.3, 0.008}, [2]float64{0, 0.008})
			b.mat = hullGrey // the family's H, with wings
			b.both(func() {
				b.box(0.1, 0.012, 0, 0.045, 0.01, 0.32)
				b.with(move(V(0.2, 0.012, 0)).mul(rotY(20)), func() { b.box(0, 0, 0, 0.1, 0.01, 0.045) })
			})
			b.box(0, 0.012, 0, 0.17, 0.01, 0.045)
			b.round(16, func(i int) {
				b.mat = glowBuild
				if i%4 == 0 {
					b.mat = glow
				}
				b.at(0.54, 0, 0, func() { b.lathe(8, [2]float64{0.02, 0}, [2]float64{0.015, 0.017}, [2]float64{0, 0.02}) })
			})
			b.round(4, func(int) { // arrows toward the middle
				b.mat = glow
				b.with(rotY(45), func() { b.box(0, 0.004, 0.4, 0.09, 0.008, 0.018) })
			})
		})
		if b.fine() {
			b.mat = dark // sleepers under the rail
			b.round(48, func(int) { b.box(0, 0.003, 0.757, 0.035, 0.012, 0.16) })
		}
	})
	if b.some() { // curb around the front
		b.round(18, func(i int) {
			if i >= 6 && i <= 12 {
				return
			}
			b.mat = hazard
			if i%2 == 0 {
				b.mat = armor
			}
			b.box(0, 0.13, 1.01, 0.32, 0.06, 0.045)
		})
	}

	// The hangar across the back: three bays between four piers.
	const front, back = -0.6, -1.03
	b.both(func() {
		b.mat = paint
		b.slab(0.84, 1.0, [2]float64{back, 0.1}, [2]float64{front + 0.04, 0.1}, [2]float64{front, 0.62}, [2]float64{front - 0.08, 0.76}, [2]float64{back + 0.03, 0.76})
		b.mat = armor
		b.slab(0.245, 0.325, [2]float64{back + 0.02, 0.1}, [2]float64{front + 0.03, 0.1}, [2]float64{front - 0.01, 0.66}, [2]float64{back + 0.02, 0.66})
		if !b.some() {
			return
		}
		b.mat = glowBuild
		b.box(0.285, 0.36, front+0.018, 0.022, 0.4, 0.016)
		b.box(0.835, 0.36, front-0.03, 0.012, 0.4, 0.02)
		b.mat = paintDark // armor on the ends
		b.with(move(V(1.0, 0.4, -0.82)), func() {
			b.slab(-0.01, 0.028, [2]float64{-0.17, -0.22}, [2]float64{0.18, -0.22}, [2]float64{0.18, 0.12}, [2]float64{0.13, 0.2}, [2]float64{-0.17, 0.2})
			b.mat = glowWarm
			for i := range 3 {
				b.box(0.03, 0.1, -0.1+0.1*float64(i), 0.012, 0.035, 0.06)
			}
			b.mat = hazard
			b.box(0.029, -0.14, 0, 0.01, 0.03, 0.3)
		})
		b.with(move(V(0.92, 0.36, front+0.018)).mul(rotX(-4.4)), func() { // status panel on the outer pier
			b.mat = black
			b.box(0, 0, 0.004, 0.1, 0.2, 0.014)
			b.mat = glow
			for i := range 4 {
				b.box(0, -0.066+0.044*float64(i), 0.012, 0.07, 0.018, 0.01)
			}
		})
	})
	b.mat = paint
	b.box(0, 0.4, back+0.03, 1.86, 0.6, 0.06)
	// Roof: a thick eave, a slope up to a flat top.
	b.slab(-1.02, 1.02, [2]float64{back - 0.01, 0.62}, [2]float64{front + 0.05, 0.62}, [2]float64{front + 0.07, 0.68}, [2]float64{front - 0.02, 0.8}, [2]float64{back + 0.04, 0.8})
	if b.some() {
		b.with(move(V(0, 0.65, front+0.062)).mul(rotX(-18)), func() { b.stripes(0, 0, 0, 1.94, 0.05, 0.014, 30) })
		b.mat = glow
		b.with(move(V(0, 0.745, front+0.03)).mul(rotX(-37)), func() {
			b.box(0, 0, 0, 1.3, 0.022, 0.012)
			b.mat = paintDark
			b.both(func() { b.box(0.84, 0, 0, 0.24, 0.07, 0.016) })
		})
		// Inside: lit work bays with aircraft parts.
		b.mat = dark
		b.box(0, 0.36, back+0.07, 1.7, 0.5, 0.03)
		b.box(0, 0.17, -0.8, 1.68, 0.02, 0.42)
		b.mat = glowWarm
		for i := range 6 {
			b.box(-0.7+0.28*float64(i), 0.612, -0.72, 0.17, 0.014, 0.05)
		}
		b.mat = glowBuild
		b.box(0, 0.3, back+0.09, 0.4, 0.024, 0.012)
		b.box(0, 0.44, back+0.09, 0.4, 0.024, 0.012)
		b.both(func() {
			b.at(0.57, 0.18, -0.78, func() {
				b.mat = gunmetal // an engine on a stand
				b.box(0, 0.04, 0, 0.12, 0.08, 0.2)
				b.mat = armor
				b.ahead(0, 0.15, -0.16, func() {
					b.lathe(20, [2]float64{0.06, 0}, [2]float64{0.085, 0.06}, [2]float64{0.085, 0.26}, [2]float64{0.06, 0.3}, [2]float64{0.05, 0.27}, [2]float64{0, 0.27})
				})
				b.mat = engineIon
				b.ahead(0, 0.15, 0.112, func() { b.disc(16, 0.045, 0.01) })
			})
			b.mat = copper
			b.pipe(8, 0.013, V(0.36, 0.56, back+0.1), V(0.8, 0.56, back+0.1))
		})
		b.mat = paint // a fuselage waiting in the middle bay
		b.at(0, 0.29, -0.8, func() {
			b.sect(-0.16, octo(0.08, 0.06, 0), 0.06, octo(0.07, 0.055, 0))
			b.sect(0.06, octo(0.07, 0.055, 0), 0.22, octo(0.02, 0.015, -0.01))
			b.mat = hazard
			b.box(0, -0.085, 0, 0.05, 0.06, 0.2)
		})
		// Rear wall: buttresses and heat exchangers.
		for i := range 5 {
			b.mat = armor
			b.taper(-0.76+0.38*float64(i), 0.35, back-0.012, 0.08, 0.5, 0.06, 1, 0.5, 0.015)
			if i < 4 {
				x := -0.57 + 0.38*float64(i)
				b.mat = black
				b.box(x, 0.4, back-0.002, 0.22, 0.3, 0.016)
				b.mat = gunmetal
				for k := range 5 {
					b.with(move(V(x, 0.29+0.055*float64(k), back-0.012)).mul(rotX(-30)), func() { b.box(0, 0, 0, 0.21, 0.035, 0.012) })
				}
			}
		}
	}
	// On the roof, to the left: the second pad.
	b.at(-0.52, 0.8, -0.8, func() {
		b.mat = dark
		b.lathe(8, [2]float64{0.17, 0}, [2]float64{0.19, 0.07}, [2]float64{0, 0.07})
		b.mat = deck
		b.at(0, 0.07, 0, func() {
			b.lathe(32, [2]float64{0.27, 0}, [2]float64{0.29, 0.02}, [2]float64{0.29, 0.045}, [2]float64{0, 0.045})
			b.mat = paint
			b.lathe(28, [2]float64{0.17, 0.045}, [2]float64{0.16, 0.053}, [2]float64{0, 0.053})
			if b.some() {
				b.mat = hazard
				b.lathe(32, [2]float64{0.25, 0.045}, [2]float64{0.252, 0.051}, [2]float64{0.272, 0.051}, [2]float64{0.274, 0.045})
				b.mat = hullGrey
				b.box(-0.05, 0.057, 0, 0.026, 0.01, 0.16)
				b.box(0.05, 0.057, 0, 0.026, 0.01, 0.16)
				b.box(0, 0.057, 0, 0.09, 0.01, 0.026)
				b.round(8, func(i int) {
					b.mat = glowBuild
					if i%2 == 0 {
						b.mat = glow
					}
					b.at(0.212, 0.045, 0, func() { b.lathe(8, [2]float64{0.014, 0}, [2]float64{0.01, 0.012}, [2]float64{0, 0.014}) })
				})
			}
		})
	})
	// In the middle: plant on the roof.
	b.mat = paintDark
	b.taper(0.06, 0.86, -0.83, 0.36, 0.13, 0.28, 0.9, 0.86, 0)
	if b.some() {
		b.vent(0.06, 0.925, -0.83, 0.24, 0.16)
		b.stack(0.3, 0.8, -0.93, 0.04, 0.26)
		b.stack(0.3, 0.8, -0.8, 0.04, 0.2)
	}
	// Control tower, two decks tall.
	b.at(0.7, 0.78, -0.8, func() {
		b.mat = armor
		b.lathe(20, [2]float64{0.19, 0}, [2]float64{0.18, 0.06}, [2]float64{0.115, 0.14}, [2]float64{0.105, 0.5}, [2]float64{0.2, 0.62}, [2]float64{0, 0.62})
		b.mat = paint
		b.at(0, 0.62, 0, func() {
			b.lathe(8, [2]float64{0.23, 0}, [2]float64{0.28, 0.05}, [2]float64{0.28, 0.085}, [2]float64{0, 0.085})
		})
		b.mat = glass
		b.at(0, 0.695, 0, func() { b.lathe(8, [2]float64{0.25, 0}, [2]float64{0.305, 0.15}, [2]float64{0, 0.15}) })
		b.mat = paint
		b.at(0, 0.84, 0, func() {
			b.lathe(8, [2]float64{0.33, 0}, [2]float64{0.33, 0.045}, [2]float64{0.2, 0.1}, [2]float64{0, 0.1})
		})
		b.mat = glass // the upper cab
		b.at(0, 0.93, 0, func() { b.lathe(8, [2]float64{0.13, 0}, [2]float64{0.165, 0.1}, [2]float64{0, 0.1}) })
		b.mat = paintDark
		b.at(0, 1.03, 0, func() {
			b.lathe(8, [2]float64{0.185, 0}, [2]float64{0.185, 0.03}, [2]float64{0.1, 0.06}, [2]float64{0, 0.06})
		})
		if b.some() {
			b.mat = glow
			b.at(0, 0.695, 0, func() {
				b.lathe(8, [2]float64{0.24, -0.003}, [2]float64{0.264, 0.004}, [2]float64{0.264, 0.018}, [2]float64{0.24, 0.02})
			})
			b.round(3, func(int) { b.mat = paintDark; b.box(0, 0.3, 0.11, 0.055, 0.4, 0.05) })
			b.with(move(V(-0.02, 1.08, 0.02)).mul(rotY(-30)).mul(rotX(42)), func() { b.dish(0.15) })
			b.whip(0.12, 1.06, -0.08, 0.34)
			b.whip(-0.24, 0.9, -0.1, 0.3)
			b.mat = glowRed
			b.at(0.24, 0.9, 0.1, func() { b.ball(8, 0.018) })
			b.ladder(0, 0.1, 0.6, 0.13, 0.08)
		}
	})

	// Four arms on carriages: they ride the rail to and fro while building.
	b.group = Arm
	for _, a := range []float64{62, 118, -62, -118} {
		b.with(move(V(0, 0.18, padZ)).mul(rotY(a)), func() {
			b.at(0, 0, 0.757, func() {
				b.mat = dark
				b.box(0, 0.035, 0, 0.24, 0.04, 0.17)
				b.mat = paint
				b.taper(0, 0.085, 0, 0.2, 0.07, 0.15, 0.85, 0.85, 0)
				if b.some() {
					b.both(func() {
						b.mat = steel
						b.cylX(12, 0.075, 0.012, 0.055, 0.02, 0.05)
						b.cylX(12, 0.075, 0.012, -0.05, 0.02, 0.05)
					})
					b.stripes(0, 0.036, 0.087, 0.22, 0.034, 0.012, 6)
				}
				b.at(0, 0.1, 0, func() { b.with(rotY(180), func() { b.railArm() }) })
			})
		})
	}
	return b.unworn().finish(aoRays(lod), 0.42)
}

// railArm is a factory arm on a short turret, leaning toward +Z.
func (b *builder) railArm() {
	b.mat = gunmetal
	if !b.some() {
		b.box(0, 0.07, 0, 0.13, 0.14, 0.13)
	} else {
		b.lathe(20, [2]float64{0.085, 0}, [2]float64{0.085, 0.04}, [2]float64{0.065, 0.06}, [2]float64{0.065, 0.13}, [2]float64{0, 0.13})
	}
	b.at(0, 0.14, 0, func() { b.with(rotX(-50), func() { b.loader(0.3, 80, 1.05) }) })
}

// flakGun is a short, fat anti-air barrel along +Y: a recoil spring, cooling
// fins and a slotted brake as wide as a barrel.
func (b *builder) flakGun(r, l float64) {
	old := b.mat
	b.muzzleAt(0, l*1.02, 0)
	b.mat = gunmetal
	if !b.some() {
		b.lathe(20, [2]float64{r * 1.3, 0}, [2]float64{r, l * 0.4}, [2]float64{r, l * 0.76}, [2]float64{r * 1.5, l * 0.76}, [2]float64{r * 1.5, l}, [2]float64{0, l})
		b.mat = old
		return
	}
	b.lathe(20, [2]float64{r * 1.45, 0}, [2]float64{r * 1.45, l * 0.1}, [2]float64{r, l * 0.12}, [2]float64{r, l * 0.8})
	b.mat = steel // recoil spring
	n := 3
	if b.fine() {
		n = 6
	}
	for i := range n {
		b.band(18, r*1.02, l*(0.14+0.2*float64(i)/float64(n)), l*0.02, r*0.22)
	}
	b.mat = glow
	b.band(20, r*1.02, l*0.4, l*0.025, r*0.16)
	b.band(20, r*1.02, l*0.45, l*0.025, r*0.16)
	b.mat = dark
	b.lathe(20, [2]float64{r, l * 0.72}, [2]float64{r * 1.5, l * 0.75}, [2]float64{r * 1.5, l * 0.985}, [2]float64{r * 1.36, l}, [2]float64{r * 0.78, l}, [2]float64{r * 0.72, l * 0.9}, [2]float64{0, l * 0.9})
	b.mat = black
	b.round(6, func(int) {
		b.box(r*1.47, l*0.82, 0, r*0.16, l*0.05, r*0.62)
		if b.fine() {
			b.box(r*1.47, l*0.92, 0, r*0.16, l*0.05, r*0.62)
		}
	})
	b.mat = old
}

// FlakCannon is the advanced anti-air turret: the basic one's bunker a story
// taller, ringed with shell magazines, under two stacked pairs of fat guns
// and a tracking radar.
func FlakCannon(lod int) *Model {
	b := newBuilder(lod, 0.0115)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.05)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(12, [2]float64{0.98, 0}, [2]float64{0.96, 0.14}, [2]float64{0.78, 0.34}, [2]float64{0.72, 0.36}, [2]float64{0, 0.36})
	})
	b.mat = paint
	b.at(0, 0.41, 0, func() {
		b.lathe(32, [2]float64{0.69, 0}, [2]float64{0.69, 0.1}, [2]float64{0.61, 0.18}, [2]float64{0.59, 0.32}, [2]float64{0.53, 0.35}, [2]float64{0, 0.35})
		if b.some() {
			b.mat = glow
			b.band(32, 0.595, 0.2, 0.03, 0.01)
			b.band(32, 0.592, 0.26, 0.02, 0.01)
		}
	})
	b.round(4, func(int) {
		b.with(rotY(45), func() { // shell magazines on the corners
			b.mat = paint
			b.slab(-0.2, 0.2, [2]float64{0.6, 0.1}, [2]float64{0.97, 0.08}, [2]float64{0.95, 0.36}, [2]float64{0.86, 0.46}, [2]float64{0.6, 0.5})
			if !b.some() {
				return
			}
			b.mat = hazard
			b.with(move(V(0, 0.2, 0.968)).mul(rotX(-4)), func() { b.stripes(0, 0, 0, 0.36, 0.05, 0.014, 6) })
			b.mat = black
			b.with(move(V(0, 0.468, 0.74)).mul(rotX(9)), func() { b.box(0, 0.006, 0, 0.32, 0.02, 0.13) })
			for i := range 4 {
				b.at(-0.114+0.076*float64(i), 0.4, 0.74, func() { b.shell(0.032, 0.2) })
			}
			b.mat = armor
			b.both(func() { b.box(0.206, 0.28, 0.76, 0.02, 0.2, 0.26) })
		})
		if b.some() {
			b.with(move(V(0, 0.25, 0.88)).mul(rotX(-42)), func() { // hatches between them
				b.mat = dark
				b.box(0, 0, 0, 0.3, 0.19, 0.05)
				b.mat = hazard
				b.box(0, 0.0, 0.026, 0.24, 0.025, 0.012)
				b.mat = glowWarm
				b.box(0, 0.062, 0.026, 0.1, 0.02, 0.012)
			})
		}
	})
	b.group = Turret
	b.mat = dark
	b.at(0, 0.76, 0, func() { b.disc(30, 0.56, 0.06) })
	// Center housing: control cabin, sensor ahead, radar behind.
	b.mat = paintDark
	b.plan(0.81, 1.08, 0.9, 0, -0.08, sym([2]float64{0.13, 0.46}, [2]float64{0.2, 0.3}, [2]float64{0.2, -0.36}, [2]float64{0.14, -0.52})...)
	b.mat = paint
	b.slab(-0.14, 0.14, [2]float64{-0.42, 1.06}, [2]float64{0.1, 1.06}, [2]float64{0.02, 1.26}, [2]float64{-0.3, 1.3}, [2]float64{-0.42, 1.2})
	b.with(move(V(0, 1.08, 0.24)), func() {
		b.mat = gunmetal
		b.lathe(22, [2]float64{0.13, -0.02}, [2]float64{0.13, 0.035}, [2]float64{0.1, 0.05}, [2]float64{0, 0.05})
		b.mat = glow
		b.at(0, 0.065, 0, func() { b.ball(20, 0.1) })
	})
	b.mat = gunmetal
	b.rod(12, 0.045, V(0, 1.2, -0.3), V(0, 1.46, -0.38))
	b.with(move(V(0, 1.44, -0.34)).mul(rotX(48)), func() { b.dish(0.3) })
	b.both(func() {
		// Trunnions outside the guns, with armor on them.
		b.mat = paint
		b.slab(0.54, 0.7, [2]float64{-0.4, 0.78}, [2]float64{0.32, 0.78}, [2]float64{0.3, 1.02}, [2]float64{0.1, 1.27}, [2]float64{-0.18, 1.27}, [2]float64{-0.4, 1.06})
		b.mat = steel
		b.cylX(22, 0.65, 1.1, -0.02, 0.085, 0.15)
		if b.some() {
			b.mat = armor
			b.slab(0.695, 0.735, [2]float64{-0.34, 0.8}, [2]float64{0.26, 0.8}, [2]float64{0.24, 0.96}, [2]float64{0.16, 1.02}, [2]float64{-0.2, 1.02}, [2]float64{-0.34, 0.94})
			b.mat = glow
			b.box(0.738, 0.9, -0.05, 0.012, 0.026, 0.34)
			b.mat = hazard
			b.box(0.62, 0.79, 0.325, 0.14, 0.05, 0.012)
			b.at(0.37, 0.82, -0.44, func() { // drums that feed the breeches
				b.mat = armor
				b.lathe(20, [2]float64{0.14, 0}, [2]float64{0.14, 0.24}, [2]float64{0.1, 0.27}, [2]float64{0, 0.27})
				b.mat = hazard
				b.band(20, 0.14, 0.1, 0.035, 0.006)
			})
		}
	})
	b.whip(0.1, 1.24, -0.2, 0.42)
	b.group = Barrel
	b.with(move(V(0, 1.1, 0)).mul(rotX(-30)), func() {
		b.mat = dark
		b.cylX(20, 0, 0, 0, 0.075, 1.14)
		b.both(func() {
			b.mat = paint // cradle, one for each stacked pair
			b.slab(0.25, 0.5, [2]float64{-0.2, -0.15}, [2]float64{0.24, -0.17}, [2]float64{0.34, -0.1}, [2]float64{0.34, 0.1}, [2]float64{0.22, 0.18}, [2]float64{-0.2, 0.16})
			if b.some() {
				b.mat = armor
				b.slab(0.3, 0.45, [2]float64{-0.16, 0.15}, [2]float64{0.2, 0.17}, [2]float64{0.16, 0.205}, [2]float64{-0.14, 0.19})
				b.mat = dark
				b.taper(0.375, 0, 0.36, 0.17, 0.33, 0.06, 0.9, 0.9, 0)
			}
			for _, s := range []float64{-1, 1} {
				b.ahead(0.375, 0.092*s, 0.32, func() { b.flakGun(0.052, 0.82) })
			}
			b.mat = gunmetal // yoke that ties a pair together
			b.taper(0.375, 0, 0.32+0.82*0.56, 0.13, 0.33, 0.06, 0.9, 0.9, 0)
		})
	})
	return b.unworn().finish(aoRays(lod), 0.5)
}
