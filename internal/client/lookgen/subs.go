package lookgen

// Submarines and what hunts them (TT-12). They run awash: the back, the sail and
// the fins show above the water (y 0), the rest is below.

// pressureHull is a submarine's body along Z, w wide and from z0 to z1 long, its
// back h above the water.
func (b *builder) pressureHull(w, z0, z1, h float64) {
	l, r := z1-z0, w/2
	b.with(move(V(0, h-r*0.62, z0)).mul(rotX(90)).mul(Xf{X: V(1, 0, 0), Y: V(0, 1, 0), Z: V(0, 0, 0.62)}), func() {
		b.mat = paint
		b.lathe(30, [2]float64{0, 0}, [2]float64{r * 0.2, l * 0.01}, [2]float64{r * 0.62, l * 0.16}, [2]float64{r * 0.93, l * 0.3}, [2]float64{r, l * 0.42}, [2]float64{r, l * 0.74}, [2]float64{r * 0.9, l * 0.86}, [2]float64{r * 0.62, l * 0.95}, [2]float64{r * 0.3, l * 0.99}, [2]float64{0, l})
	})
	b.mat = dark // the walkway along the back
	b.plan(h-0.012, h+0.018, 0.94, 0, z0+l*0.55, sym([2]float64{r * 0.12, z0 + l*0.88}, [2]float64{r * 0.3, z0 + l*0.8}, [2]float64{r * 0.3, z0 + l*0.36}, [2]float64{r * 0.12, z0 + l*0.24})...)
}

// sail is the tower amidships, from z0 to z1 and h high on the back at y.
func (b *builder) sail(y, z0, z1, w, h float64) {
	b.mat = paint
	b.plan(y-0.05, y+h, 0.82, 0, (z0+z1)/2-0.02, sym([2]float64{w * 0.18, z1}, [2]float64{w * 0.5, z1 - (z1-z0)*0.3}, [2]float64{w * 0.42, z0 + (z1-z0)*0.25}, [2]float64{w * 0.08, z0})...)
	b.mat = dark
	b.box(0, y+h+0.008, (z0+z1)/2, w*0.42, 0.02, (z1-z0)*0.4)
	b.mat = glow
	b.box(0, y+h*0.72, z1-(z1-z0)*0.03, w*0.2, 0.03, 0.03)
	b.mat = gunmetal
	b.rod(8, 0.016, V(0.02, y+h, z0+(z1-z0)*0.5), V(0.02, y+h+0.2, z0+(z1-z0)*0.5))
	if b.some() {
		b.mat = glass
		b.box(0.02, y+h+0.2, z0+(z1-z0)*0.5+0.012, 0.04, 0.03, 0.03)
		b.whip(-0.03, y+h, z0+(z1-z0)*0.35, 0.3)
	}
	b.both(func() { // planes on the tower
		b.mat = paintDark
		b.loft([]vec3{V(w*0.4, y+h*0.5, z1-0.1), V(w*0.4+0.2, y+h*0.5, z1-0.18), V(w*0.4+0.2, y+h*0.5, z1-0.28), V(w*0.4, y+h*0.5, z1-0.3)},
			[]vec3{V(w*0.4, y+h*0.5+0.03, z1-0.1), V(w*0.4+0.2, y+h*0.5+0.022, z1-0.18), V(w*0.4+0.2, y+h*0.5+0.022, z1-0.28), V(w*0.4, y+h*0.5+0.03, z1-0.3)})
	})
}

// tailFins are the rudder and the planes at a submarine's stern z.
func (b *builder) tailFins(z, h float64) {
	b.mat = paintDark
	b.slab(-0.02, 0.02, [2]float64{z + 0.26, 0.02}, [2]float64{z + 0.04, 0.02}, [2]float64{z, h}, [2]float64{z + 0.12, h})
	b.both(func() {
		b.mat = paintDark
		b.plan(0.02, 0.05, 1, 0, 0, [2]float64{0.06, z + 0.28}, [2]float64{0.36, z + 0.12}, [2]float64{0.36, z + 0.02}, [2]float64{0.06, z + 0.04})
	})
	if b.some() {
		b.mat = hazard
		b.box(0, h*0.84, z+0.06, 0.044, 0.05, 0.1)
	}
}

// Moray is the hunting submarine: narrow, with four tubes in the bow.
func Moray(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.group = Body
	b.pressureHull(0.46, -1.1, 1.14, 0.17)
	b.sail(0.17, -0.2, 0.34, 0.2, 0.26)
	b.tailFins(-1.04, 0.36)
	b.both(func() {
		b.mat = dark
		b.ahead(0.15, 0.06, 0.62, func() {
			b.lathe(14, [2]float64{0, 0}, [2]float64{0.05, 0}, [2]float64{0.05, 0.3}, [2]float64{0.036, 0.3}, [2]float64{0, 0.24})
			b.muzzleAt(0, 0.32, 0)
		})
		if b.some() {
			b.mat = glow
			b.box(0.2, 0.1, 0.1, 0.03, 0.02, 0.5)
		}
	})
	return b.finish(aoRays(lod), 0.4)
}

// Abyss is the missile submarine: two rows of hatches behind the tower.
func Abyss(lod int) *Model {
	b := newBuilder(lod, 0.008)
	b.maxLen = 0.15
	b.group = Body
	b.pressureHull(0.56, -1.14, 1.16, 0.2)
	b.sail(0.2, 0.2, 0.7, 0.2, 0.22)
	b.tailFins(-1.08, 0.36)
	b.mat = armor // the raised deck over the tubes
	b.plan(0.14, 0.255, 0.9, 0, -0.25, sym([2]float64{0.13, 0.14}, [2]float64{0.19, 0.06}, [2]float64{0.19, -0.6}, [2]float64{0.13, -0.7})...)
	b.both(func() {
		for i := range 5 {
			z := 0.0 - 0.135*float64(i)
			b.mat = dark
			b.at(0.085, 0.25, z, func() { b.disc(18, 0.056, 0.016) })
			b.mat = paint
			b.at(0.085, 0.262, z, func() { b.lathe(18, [2]float64{0.046, 0}, [2]float64{0.04, 0.018}, [2]float64{0, 0.022}) })
			if i%2 == 0 {
				b.muzzleAt(0.085, 0.3, z)
			}
		}
		if b.some() {
			b.mat = glow
			b.box(0.2, 0.21, -0.27, 0.012, 0.016, 0.6)
			b.mat = hazard
			b.box(0.1, 0.258, 0.09, 0.12, 0.012, 0.03)
		}
	})
	return b.finish(aoRays(lod), 0.4)
}

// TorpedoTower is a pontoon with a triple tube mount, AdvTorpedoTower a larger
// one with two of them and a sonar mast.
func TorpedoTower(lod int) *Model { return torpedoTower(lod, false) }

func AdvTorpedoTower(lod int) *Model { return torpedoTower(lod, true) }

func torpedoTower(lod int, adv bool) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.group = Body
	b.mat = black
	b.lathe(8, [2]float64{0.9, -0.3}, [2]float64{0.98, 0.06})
	b.mat = armor
	b.lathe(8, [2]float64{0.98, 0.06}, [2]float64{0.96, 0.16}, [2]float64{0.8, 0.24}, [2]float64{0, 0.24})
	b.round(4, func(int) {
		b.with(rotY(22.5), func() {
			b.mat = paint
			b.taper(0, 0.2, 0.82, 0.4, 0.2, 0.22, 0.8, 0.8, -0.03)
			if b.some() {
				b.mat = hazard
				b.box(0, 0.12, 0.93, 0.36, 0.05, 0.03)
				b.lamp(0, 0.3, 0.86, 0.03, glowWarm)
			}
		})
	})
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.24, 0, func() {
		b.lathe(32, [2]float64{0.5, 0}, [2]float64{0.5, 0.06}, [2]float64{0.42, 0.1}, [2]float64{0, 0.1})
	})
	b.mat = paint
	b.plan(0.33, 0.6, 0.84, 0, -0.1, sym([2]float64{0.24, 0.24}, [2]float64{0.38, 0.06}, [2]float64{0.38, -0.36}, [2]float64{0.22, -0.5})...)
	if b.some() {
		b.mat = glow
		b.both(func() { b.box(0.365, 0.45, -0.14, 0.03, 0.028, 0.3) })
		b.mat = dark
		b.taper(0, 0.64, -0.12, 0.24, 0.1, 0.26, 0.8, 0.8, 0)
	}
	mount := func(x, y float64) {
		for i := -1; i <= 1; i++ {
			b.ahead(x+0.11*float64(i), y, -0.02, func() {
				b.mat = gunmetal
				b.lathe(18, [2]float64{0, 0}, [2]float64{0.05, 0}, [2]float64{0.054, 0.06}, [2]float64{0.054, 0.78}, [2]float64{0.06, 0.8}, [2]float64{0.06, 0.86}, [2]float64{0.042, 0.86}, [2]float64{0.04, 0.74}, [2]float64{0, 0.74})
				b.mat = noseRed
				b.at(0, 0.72, 0, func() { b.lathe(12, [2]float64{0.034, 0}, [2]float64{0.026, 0.05}, [2]float64{0, 0.075}) })
				b.muzzleAt(0, 0.9, 0)
			})
		}
		b.mat = paintDark
		b.box(x, y, 0.3, 0.38, 0.15, 0.12)
	}
	b.group = Barrel
	if !adv {
		mount(0, 0.46)
		return b.finish(aoRays(lod), 0.45)
	}
	b.both(func() { mount(0.2, 0.47) })
	b.group = Rotor
	b.pivot[Rotor] = V(0, 0.68, -0.3)
	b.at(0, 0.6, -0.3, func() {
		b.mat = gunmetal
		b.lathe(14, [2]float64{0.06, 0}, [2]float64{0.04, 0.4}, [2]float64{0, 0.4})
		b.mat = armor
		b.box(0, 0.48, 0, 0.5, 0.16, 0.06)
		b.mat = glow
		b.box(0, 0.48, 0.034, 0.42, 0.03, 0.01)
	})
	return b.finish(aoRays(lod), 0.45)
}
