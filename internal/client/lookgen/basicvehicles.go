package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// spear extrudes a convex side outline in (z, y) to a width that changes
// evenly along its length: half as wide as w0 at z0 and as w1 at z1.
func (b *builder) spear(z0, w0, z1, w1 float64, zy ...[2]float64) {
	var l, r []mathx.Vec3
	for _, p := range zy {
		w := (w0 + (w1-w0)*(p[0]-z0)/(z1-z0)) / 2
		l, r = append(l, V(-w, p[1], p[0])), append(r, V(w, p[1], p[0]))
	}
	b.loft(l, r)
}

// tire is an open wheel of radius r and width w around (x, y, z), its hub
// facing away from the middle; a wheel at x = 0 shows a hub on both sides.
func (b *builder) tire(x, y, z, r, w float64) {
	defer func(g Group) { b.group = g }(b.group)
	b.group = Base
	if b.some() {
		b.group = Wheels
		if z < 0 {
			b.group = Wheels1
		}
		b.pivot[b.group] = V(0, y, z)
	}
	n := 30
	b.with(move(V(x-w/2, y, z)).mul(rotZ(-90)), func() {
		b.mat = rubber
		if !b.some() {
			b.lathe(n, [2]float64{0, 0}, [2]float64{r, 0}, [2]float64{r, w}, [2]float64{r * 0.6, w})
			b.mat = armor
			b.lathe(24, [2]float64{r * 0.6, w}, [2]float64{0, w})
			return
		}
		b.lathe(n, [2]float64{r * 0.6, w * 0.06}, [2]float64{r * 0.86, 0}, [2]float64{r * 0.97, w * 0.16}, [2]float64{r * 0.97, w * 0.84}, [2]float64{r * 0.86, w}, [2]float64{r * 0.6, w * 0.94})
		if b.fine() {
			old := b.plain
			b.plain = true
			for i := range 20 { // tread: two staggered rows of lugs
				b.with(rotY(float64(i)*18), func() {
					b.box(r*0.97, w*0.27, 0, r*0.07, w*0.42, r*0.15)
					b.with(rotY(9), func() { b.box(r*0.97, w*0.73, 0, r*0.07, w*0.42, r*0.15) })
				})
			}
			b.plain = old
		}
		hub := func() {
			b.mat = armor
			b.lathe(24, [2]float64{r * 0.62, 0}, [2]float64{r * 0.55, w * 0.05}, [2]float64{r * 0.46, -w * 0.1}, [2]float64{r * 0.24, -w * 0.08}, [2]float64{r * 0.2, w * 0.1}, [2]float64{0, w * 0.1})
			b.mat = steel
			for i := range 5 {
				a := float64(i) * math.Pi * 2 / 5
				b.bolt(r*0.35*math.Cos(a), -w*0.09, r*0.35*math.Sin(a), r*0.07)
			}
		}
		b.at(0, w*0.94, 0, hub)
		if x == 0 {
			b.with(move(V(0, w*0.06, 0)).mul(rotX(180)), hub)
		} else {
			b.mat = black
			b.at(0, w*0.1, 0, func() { b.lathe(24, [2]float64{0, 0}, [2]float64{r * 0.62, 0}) })
		}
	})
}

// strut is a coil spring over a damper, from p to q.
func (b *builder) strut(r float64, p, q mathx.Vec3) {
	if !b.some() {
		return
	}
	b.mat = steel
	b.rod(8, r*0.45, p, q)
	b.mat = hazard
	n := 5
	for i := range n {
		f := 0.2 + 0.6*float64(i)/float64(n-1)
		b.rod(12, r, p.Lerp(q, f-0.035), p.Lerp(q, f+0.035))
	}
}

// Ripper is the light attack vehicle: an open buggy on four big wheels, a
// narrow keel between them, with two long quick guns on a post at the back.
func Ripper(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.17
	b.group = Body
	const wx, wf, wb, wr = 0.71, 0.61, -0.62, 0.3

	// Keel and nose.
	b.mat = dark
	b.slab(-0.24, 0.24, [2]float64{-0.9, 0.26}, [2]float64{0.8, 0.22}, [2]float64{0.95, 0.32}, [2]float64{0.9, 0.4}, [2]float64{-0.92, 0.44})
	b.mat = paint
	b.spear(-0.12, 0.72, 1.06, 0.32, [2]float64{0.02, 0.34}, [2]float64{1.02, 0.31}, [2]float64{1.06, 0.36}, [2]float64{0.42, 0.57}, [2]float64{-0.04, 0.6})
	b.mat = paintDark // the engine cowl behind the gun
	b.spear(-0.95, 0.4, -0.4, 0.58, [2]float64{-0.93, 0.36}, [2]float64{-0.44, 0.36}, [2]float64{-0.44, 0.58}, [2]float64{-0.72, 0.58}, [2]float64{-0.95, 0.5})

	b.both(func() {
		for _, z := range []float64{wf, wb} {
			b.tire(wx, wr, z, wr, 0.25)
			// A mudguard standing clear of the wheel on two stays.
			b.mat = paint
			for _, s := range []float64{1, -1} {
				b.slab(0.57, 0.86, [2]float64{z, 0.645}, [2]float64{z + s*0.16, 0.63}, [2]float64{z + s*0.16, 0.665}, [2]float64{z, 0.68})
				b.slab(0.57, 0.86, [2]float64{z + s*0.16, 0.63}, [2]float64{z + s*0.33, 0.5}, [2]float64{z + s*0.35, 0.53}, [2]float64{z + s*0.16, 0.665})
			}
			if !b.some() {
				b.mat = gunmetal
				b.box(0.4, 0.33, z, 0.5, 0.07, 0.1)
				continue
			}
			b.mat = gunmetal
			for _, dz := range []float64{-0.15, 0.15} {
				b.rod(8, 0.024, V(0.22, 0.31, z+dz), V(0.6, wr, z+dz*0.25))
			}
			b.rod(8, 0.02, V(0.22, 0.42, z), V(0.6, 0.36, z))
			b.cylX(12, 0.61, wr, z, 0.07, 0.1)
			b.rod(6, 0.016, V(0.24, 0.42, z+0.08), V(0.6, 0.65, z+0.08))
			b.rod(6, 0.016, V(0.24, 0.42, z-0.08), V(0.6, 0.65, z-0.08))
			b.strut(0.042, V(0.27, 0.6, z), V(0.52, 0.33, z))
		}
		// Side sills with steps and jerrycans between the wheels.
		b.mat = armor
		b.taper(0.42, 0.32, 0, 0.3, 0.09, 0.52, 0.9, 0.94, 0)
		if b.some() {
			b.mat = hazard
			b.taper(0.47, 0.45, -0.11, 0.13, 0.18, 0.2, 0.9, 0.9, 0)
			b.mat = dark
			b.box(0.47, 0.45, -0.11, 0.136, 0.025, 0.206)
			b.mat = gunmetal
			b.pipe(8, 0.016, V(0.56, 0.34, 0.24), V(0.56, 0.34, -0.24))
		}
	})

	if b.some() {
		b.both(func() {
			// Roll cage over the driver's seat.
			b.mat = gunmetal
			b.pipe(10, 0.024, V(0.19, 0.5, 0.62), V(0.22, 0.79, 0.26), V(0.24, 0.8, 0.0), V(0.3, 0.55, -0.12))
			b.rod(10, 0.02, V(0, 0.79, 0.26), V(0.22, 0.79, 0.26))
			b.rod(10, 0.02, V(0, 0.8, 0), V(0.24, 0.8, 0))
			b.rod(8, 0.016, V(0.22, 0.79, 0.26), V(0, 0.8, 0))
			b.lamp(0.1, 0.45, 0.86, 0.035, glowWarm)
			b.mat = glowRed
			b.box(0.13, 0.45, -0.955, 0.09, 0.03, 0.02)
			// Exhausts sweeping up past the engine.
			b.mat = gunmetal
			b.pipe(10, 0.032, V(0.2, 0.47, -0.8), V(0.31, 0.49, -0.88), V(0.33, 0.66, -0.98))
			b.with(move(V(0.33, 0.66, -0.98)).mul(rotX(-28)), func() {
				b.lathe(12, [2]float64{0.032, 0}, [2]float64{0.048, 0.02}, [2]float64{0.048, 0.12}, [2]float64{0.036, 0.12}, [2]float64{0.034, 0.04}, [2]float64{0, 0.04})
				b.exhaustAt(0, 0.13, 0)
			})
			// Bow bumper.
			b.pipe(8, 0.02, V(0.13, 0.33, 0.95), V(0.16, 0.24, 1.08), V(0, 0.24, 1.1))
			b.mat = steel
			b.bolt(0.2, 0.575, 0.35, 0.014)
			b.bolt(0.13, 0.475, 0.68, 0.014)
		})
		b.mat = black // cockpit well, and the driver's sensor block in it
		b.box(0, 0.587, 0.13, 0.36, 0.03, 0.3)
		b.mat = armor
		b.taper(0, 0.64, 0.05, 0.24, 0.13, 0.16, 0.85, 0.75, -0.02)
		b.mat = glow
		b.box(0, 0.655, 0.127, 0.17, 0.028, 0.014)
		b.vent(0, 0.585, -0.58, 0.36, 0.24)
	} else {
		b.mat = dark
		b.taper(0, 0.68, 0.14, 0.44, 0.22, 0.4, 0.95, 0.7, 0)
	}

	// The gun mount turns on a ring amidships.
	const tz = -0.28
	b.group = Turret
	b.at(0, 0.585, tz, func() {
		b.mat = gunmetal
		b.lathe(28, [2]float64{0.27, 0}, [2]float64{0.27, 0.035}, [2]float64{0.22, 0.055}, [2]float64{0.13, 0.07}, [2]float64{0.1, 0.24}, [2]float64{0, 0.24})
	})
	b.mat = dark
	b.box(0, 0.87, tz-0.04, 0.4, 0.09, 0.26)
	b.both(func() {
		// Gun shield: a plate each side, swept back, and one above it.
		b.mat = paint
		b.loft([]mathx.Vec3{V(0.18, 0.82, tz+0.2), V(0.36, 0.82, tz+0.03), V(0.36, 0.82, tz-0.02), V(0.18, 0.82, tz+0.15)},
			[]mathx.Vec3{V(0.18, 1.15, tz+0.12), V(0.36, 1.15, tz-0.05), V(0.36, 1.15, tz-0.1), V(0.18, 1.15, tz+0.07)})
		if !b.some() {
			return
		}
		// Ammunition drums.
		b.mat = armor
		b.cylX(20, 0.28, 0.97, tz-0.17, 0.12, 0.13)
		b.mat = hazard
		b.cylX(20, 0.28, 0.97, tz-0.17, 0.123, 0.03)
		b.mat = steel
		b.cylX(10, 0.35, 0.97, tz-0.17, 0.045, 0.03)
		b.mat = copper // feed chutes
		b.pipe(8, 0.028, V(0.24, 1.07, tz-0.14), V(0.18, 1.09, tz-0.06), V(0.12, 1.04, tz-0.02))
	})
	if b.some() {
		b.mat = dark // sight between the guns
		b.taper(0, 1.13, tz-0.03, 0.11, 0.1, 0.15, 0.85, 0.85, 0)
		b.mat = glowRed
		b.box(0, 1.13, tz+0.045, 0.07, 0.04, 0.012)
		b.whip(-0.17, 0.9, tz-0.17, 0.5)
	}

	b.group = Barrel
	b.both(func() {
		b.mat = paintDark
		b.box(0.105, 0.98, tz+0.02, 0.11, 0.14, 0.3)
		b.ahead(0.105, 0.98, tz+0.15, func() { b.gun(0.042, 0.86, true) })
	})
	return b.finish(aoRays(lod), 0.5)
}

// Kiln is the flamethrower tank: a prow of heavy armor on short tracks, a
// wide flat nozzle over it and two big fuel tanks lying behind the turret.
func Kiln(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.16
	b.tracks(trackSpec{x: 0.66, w: 0.3, z0: -0.68, z1: 0.58, cy: 0.205, r: 0.18, wheels: 5, wheelR: 0.12})
	b.group = Body
	b.mat = dark
	b.slab(-0.49, 0.49, [2]float64{-0.86, 0.2}, [2]float64{0.7, 0.16}, [2]float64{0.8, 0.3}, [2]float64{0.8, 0.44}, [2]float64{-0.9, 0.44})
	b.mat = paint
	b.slab(-0.6, 0.6, [2]float64{-0.4, 0.42}, [2]float64{0.74, 0.42}, [2]float64{0.6, 0.6}, [2]float64{-0.3, 0.6}, [2]float64{-0.4, 0.54})
	b.mat = armor // the tank bed
	b.slab(-0.57, 0.57, [2]float64{-0.93, 0.42}, [2]float64{-0.4, 0.42}, [2]float64{-0.4, 0.49}, [2]float64{-0.93, 0.49})

	b.both(func() {
		// Fenders.
		b.mat = armor
		b.slab(0.48, 0.83, [2]float64{-0.86, 0.42}, [2]float64{0.7, 0.42}, [2]float64{0.7, 0.465}, [2]float64{-0.86, 0.465})
		b.slab(0.5, 0.82, [2]float64{-0.86, 0.42}, [2]float64{-0.99, 0.32}, [2]float64{-1.005, 0.35}, [2]float64{-0.86, 0.465})
		// The prow: thick plates meeting at the middle, leaning back.
		prow := func(x0, x1, y0, y1, t float64) {
			p := func(x, y, off float64) mathx.Vec3 { // on the plate's face, off in front of it
				return V(x, y, 1.05-0.3*x-0.42*(y-0.1)+off)
			}
			b.loft([]mathx.Vec3{p(x0, y0, -0.05), p(x1, y0, -0.05), p(x1, y0, t), p(x0, y0, t)},
				[]mathx.Vec3{p(x0, y1, -0.05), p(x1, y1, -0.05), p(x1, y1, t), p(x0, y1, t)})
		}
		b.mat = armor
		prow(0, 0.95, 0.1, 0.62, 0.01)
		b.mat = paint
		if !b.some() {
			prow(0.05, 0.92, 0.22, 0.6, 0.04)
			return
		}
		prow(0.06, 0.46, 0.25, 0.6, 0.05)
		prow(0.5, 0.92, 0.25, 0.6, 0.05)
		for i := range 6 { // a striped edge along the bottom
			b.mat = hazard
			if i%2 == 1 {
				b.mat = black
			}
			x := 0.04 + 0.15*float64(i)
			prow(x, x+0.15, 0.12, 0.2, 0.025)
		}
		b.mat = steel
		for _, x := range []float64{0.12, 0.4, 0.56, 0.86} {
			for _, y := range []float64{0.31, 0.54} {
				b.with(move(V(x, y, 1.1-0.3*x-0.42*(y-0.1))).mul(rotX(67)), func() { b.bolt(0, 0, 0, 0.018) })
			}
		}
		// Braces behind it.
		b.mat = gunmetal
		b.rod(10, 0.03, V(0.72, 0.46, 0.35), V(0.72, 0.56, 0.62))
		b.mat = dark
		b.box(0.72, 0.5, 0.5, 0.13, 0.08, 0.12)
		// Skirts.
		for i := range 3 {
			z := -0.6 + 0.44*float64(i)
			b.mat = paintDark
			b.with(move(V(0.83, 0.33, z)).mul(rotZ(3)), func() {
				b.slab(0, 0.045, [2]float64{-0.2, -0.13}, [2]float64{0.16, -0.13}, [2]float64{0.205, -0.08}, [2]float64{0.205, 0.13}, [2]float64{-0.2, 0.13})
				b.mat = steel
				for _, zz := range []float64{-0.13, 0.13} {
					b.with(move(V(0.045, 0.06, zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.016) })
				}
			})
		}
		b.mat = glowRed
		b.box(0.5, 0.455, -0.935, 0.1, 0.03, 0.02)
	})
	// Fuel tanks, lying along the hull in cradles.
	b.both(func() {
		b.astern(0.285, 0.665, -0.4, func() {
			b.mat = hullGrey
			b.lathe(26, [2]float64{0, 0}, [2]float64{0.1, 0.01}, [2]float64{0.17, 0.06}, [2]float64{0.18, 0.1}, [2]float64{0.18, 0.46}, [2]float64{0.17, 0.5}, [2]float64{0.1, 0.55}, [2]float64{0, 0.56})
			if b.some() {
				b.mat = hazard
				b.band(26, 0.18, 0.13, 0.06, 0.008)
				b.mat = dark
				b.band(26, 0.18, 0.22, 0.035, 0.016)
				b.band(26, 0.18, 0.4, 0.035, 0.016)
				b.mat = hazard
				b.band(26, 0.18, 0.31, 0.06, 0.008)
				b.mat = gunmetal
				b.at(0, 0.55, 0, func() { b.disc(12, 0.05, 0.04) })
			}
		})
		if !b.some() {
			return
		}
		b.mat = dark
		for _, z := range []float64{-0.62, -0.82} {
			b.box(0.285, 0.52, z, 0.38, 0.09, 0.05)
		}
		b.mat = copper // hoses down into the hull
		b.pipe(10, 0.026, V(0.285, 0.665, -0.98), V(0.1, 0.665, -0.985), V(0.055, 0.47, -0.9))
		b.mat = gunmetal
		b.astern(0.62, 0.52, -0.62, func() {
			b.lathe(16, [2]float64{0, 0}, [2]float64{0.055, 0}, [2]float64{0.055, 0.28}, [2]float64{0.04, 0.28}, [2]float64{0.038, 0.18}, [2]float64{0, 0.18})
			b.exhaustAt(0, 0.3, 0)
		})
	})

	// Turret.
	const tz = 0.12
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.59, tz, func() {
		b.lathe(30, [2]float64{0.42, 0}, [2]float64{0.42, 0.04}, [2]float64{0.38, 0.065}, [2]float64{0, 0.065})
	})
	b.mat = paint
	b.frustum(0.65, sym([2]float64{0.26, tz + 0.36}, [2]float64{0.45, tz + 0.17}, [2]float64{0.45, tz - 0.2}, [2]float64{0.25, tz - 0.4}), 0.96,
		sym([2]float64{0.22, tz + 0.24}, [2]float64{0.35, tz + 0.11}, [2]float64{0.35, tz - 0.15}, [2]float64{0.2, tz - 0.3}))
	if b.some() {
		b.both(func() {
			b.mat = armor
			b.with(move(V(0.41, 0.8, tz-0.02)).mul(rotZ(18)), func() { b.taper(0.015, 0, 0, 0.05, 0.2, 0.27, 1, 0.85, 0) })
			b.mat = furnace
			b.with(move(V(0.449, 0.8, tz-0.02)).mul(rotZ(18)), func() {
				b.box(0, 0.03, 0, 0.012, 0.03, 0.18)
				b.box(0, -0.03, 0, 0.012, 0.03, 0.18)
			})
			b.mat = copper // the feed lines
			b.pipe(12, 0.027, V(0.2, 0.9, tz-0.2), V(0.26, 1.01, tz-0.08), V(0.26, 1.01, tz+0.18), V(0.15, 0.89, tz+0.33))
		})
		b.mat = armor
		b.at(0, 0.955, tz-0.1, func() {
			b.lathe(24, [2]float64{0.13, 0}, [2]float64{0.13, 0.035}, [2]float64{0.1, 0.055}, [2]float64{0, 0.06})
		})
		b.whip(-0.24, 0.94, tz-0.22, 0.4)
	}

	// The nozzle: a flat horn, fire inside.
	b.group = Barrel
	const ny = 0.8
	b.mat = dark
	b.taper(0, ny, tz+0.33, 0.44, 0.24, 0.16, 0.92, 0.9, 0)
	z0, z1 := tz+0.38, tz+0.86
	horn := func(w0, w1, lo0, hi0, lo1, hi1, za, zb float64) { // widening from za to zb
		b.loft([]mathx.Vec3{V(-w0, ny+lo0, za), V(w0, ny+lo0, za), V(w0, ny+hi0, za), V(-w0, ny+hi0, za)},
			[]mathx.Vec3{V(-w1, ny+lo1, zb), V(w1, ny+lo1, zb), V(w1, ny+hi1, zb), V(-w1, ny+hi1, zb)})
	}
	b.mat = gunmetal
	if !b.some() {
		horn(0.17, 0.42, -0.1, 0.1, -0.11, 0.11, z0, z1)
		b.mat = furnace
		b.box(0, ny, z1+0.002, 0.72, 0.13, 0.01)
		b.muzzleAt(0, ny, z1+0.03)
		return b.finish(aoRays(lod), 0.5)
	}
	horn(0.17, 0.42, 0.06, 0.1, 0.07, 0.11, z0, z1)
	horn(0.17, 0.42, -0.1, -0.06, -0.11, -0.07, z0, z1)
	b.both(func() {
		b.loft([]mathx.Vec3{V(0.13, ny-0.09, z0), V(0.17, ny-0.09, z0), V(0.17, ny+0.09, z0), V(0.13, ny+0.09, z0)},
			[]mathx.Vec3{V(0.38, ny-0.1, z1), V(0.42, ny-0.1, z1), V(0.42, ny+0.1, z1), V(0.38, ny+0.1, z1)})
	})
	b.mat = furnace
	horn(0.15, 0.35, -0.065, 0.065, -0.07, 0.07, z0, z1-0.1)
	b.mat = dark // guide vanes in the mouth
	for i := range 5 {
		f := float64(i-2) / 2.0
		b.with(move(V(0.27*f, ny, z1-0.07)).mul(rotY(26*f)), func() { b.box(0, 0, 0, 0.022, 0.15, 0.12) })
	}
	// A heavy lip, cooling ribs over the horn, pilot lights at the corners.
	b.mat = dark
	for _, s := range []float64{-1, 1} {
		b.box(0, ny+s*0.1, z1, 0.92, 0.05, 0.07)
		b.box(s*0.44, ny, z1, 0.05, 0.2, 0.07)
	}
	for i := range 4 {
		z := z0 + 0.08 + 0.09*float64(i)
		w := 0.17 + 0.25*(z-z0)/(z1-z0)
		b.mat = dark
		b.box(0, ny+0.11, z, 2*w+0.03, 0.05, 0.03)
		b.box(0, ny-0.11, z, 2*w+0.03, 0.03, 0.03)
		if i < 3 {
			b.mat = furnace
			b.box(0, ny+0.103, z+0.045, 2*w-0.04, 0.018, 0.022)
		}
	}
	b.both(func() {
		b.mat = gunmetal
		b.rod(8, 0.022, V(0.4, ny+0.14, z1-0.14), V(0.43, ny+0.14, z1+0.05))
		b.mat = furnace
		b.at(0.431, ny+0.14, z1+0.055, func() { b.ball(8, 0.02) })
		b.mat = hazard
		b.box(0.3, ny+0.128, z1, 0.14, 0.012, 0.05)
	})
	b.muzzleAt(0, ny, z1+0.05)
	return b.finish(aoRays(lod), 0.5)
}

// Skimmer is the scout: a dart on three wheels, the front pair out on swept
// arms, with a scanner turning on a tall mast.
func Skimmer(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.17
	b.group = Body
	const fx, fz, fr, bz, br = 0.72, 0.42, 0.25, -0.74, 0.33

	// Body: two spear points back to back.
	b.mat = paint
	b.spear(0.05, 0.58, 1.08, 0.12, [2]float64{0.05, 0.25}, [2]float64{0.98, 0.24}, [2]float64{1.08, 0.29}, [2]float64{0.55, 0.47}, [2]float64{0.05, 0.6})
	b.mat = paintDark
	b.spear(-0.5, 0.36, 0.05, 0.58, [2]float64{-0.42, 0.27}, [2]float64{0.05, 0.25}, [2]float64{0.05, 0.6}, [2]float64{-0.32, 0.6}, [2]float64{-0.5, 0.5})
	b.both(func() {
		b.tire(fx, fr, fz, fr, 0.17)
		// Swept arms, thin as wings.
		b.mat = paint
		b.loft([]mathx.Vec3{V(0.2, 0.34, 0.36), V(0.2, 0.34, -0.02), V(0.2, 0.42, -0.02), V(0.2, 0.42, 0.36)},
			[]mathx.Vec3{V(0.6, 0.27, 0.5), V(0.6, 0.27, 0.32), V(0.6, 0.33, 0.32), V(0.6, 0.33, 0.5)})
		// Spats over the front wheels.
		b.slab(0.6, 0.84, [2]float64{fz - 0.33, 0.44}, [2]float64{fz + 0.02, 0.535}, [2]float64{fz + 0.02, 0.57}, [2]float64{fz - 0.42, 0.47})
		b.slab(0.6, 0.84, [2]float64{fz + 0.02, 0.535}, [2]float64{fz + 0.27, 0.41}, [2]float64{fz + 0.29, 0.44}, [2]float64{fz + 0.02, 0.57})
		// The fork that holds the back wheel.
		b.mat = armor
		b.loft([]mathx.Vec3{V(0.16, 0.3, -0.3), V(0.22, 0.3, -0.3), V(0.22, 0.52, -0.3), V(0.16, 0.52, -0.3)},
			[]mathx.Vec3{V(0.19, 0.28, -0.82), V(0.24, 0.28, -0.82), V(0.24, 0.4, -0.82), V(0.19, 0.4, -0.82)})
		if !b.some() {
			return
		}
		b.mat = gunmetal
		b.cylX(12, 0.6, fr, fz, 0.055, 0.12)
		b.strut(0.036, V(0.26, 0.5, 0.18), V(0.56, 0.32, fz-0.04))
		b.mat = gunmetal
		b.rod(6, 0.016, V(0.56, 0.31, fz), V(0.66, 0.54, fz+0.02))
		b.cylX(14, 0.24, 0.335, bz, 0.07, 0.05)
		b.mat = glow // running lights along the body
		b.with(move(V(0.262, 0.5, -0.12)).mul(rotY(11.3)), func() { b.box(0.004, 0, 0, 0.014, 0.022, 0.26) })
		b.lamp(0.095, 0.39, 0.82, 0.026, glowWarm)
		b.mat = steel
		b.bolt(0.15, 0.585, 0.12, 0.013)
		b.with(move(V(0.72, 0.557, fz-0.12)).mul(rotX(-12)), func() { b.bolt(0, 0, 0, 0.013) })
	})
	b.tire(0, br, bz, br, 0.28)
	// Tail guard over the back wheel, ending in a light.
	b.mat = paint
	b.spear(-1.12, 0.26, -0.36, 0.4, [2]float64{-0.36, 0.56}, [2]float64{-0.72, 0.71}, [2]float64{-0.72, 0.75}, [2]float64{-0.36, 0.63})
	b.spear(-1.12, 0.26, -0.36, 0.4, [2]float64{-0.72, 0.71}, [2]float64{-1.08, 0.59}, [2]float64{-1.12, 0.62}, [2]float64{-0.72, 0.75})
	if b.some() {
		b.mat = glowRed
		b.box(0, 0.615, -1.112, 0.15, 0.028, 0.02)
		// The nose is one dark window.
		slope := math.Atan2(0.13, 0.5) * 180 / math.Pi
		b.with(move(V(0, 0.535, 0.3)).mul(rotX(slope)), func() {
			b.mat = glass
			b.taper(0, 0.01, 0, 0.26, 0.045, 0.32, 0.88, 0.9, 0)
			b.mat = dark
			b.box(0, 0.02, 0, 0.022, 0.04, 0.33)
		})
		b.mat = hazard
		b.box(0, 0.605, 0.045, 0.3, 0.012, 0.035)
		b.whip(0.16, 0.56, -0.38, 0.55)
	}

	// Mast.
	const mz = -0.14
	b.mat = dark
	b.at(0, 0.59, mz, func() {
		b.lathe(20, [2]float64{0.15, 0}, [2]float64{0.13, 0.05}, [2]float64{0.075, 0.09}, [2]float64{0.055, 0.62}, [2]float64{0.09, 0.66}, [2]float64{0, 0.66})
		if b.some() {
			b.mat = glow
			b.band(20, 0.062, 0.36, 0.022, 0.012)
			b.band(20, 0.062, 0.42, 0.022, 0.012)
		}
	})
	if b.some() {
		b.mat = gunmetal
		b.both(func() { b.rod(8, 0.016, V(0.19, 0.58, mz-0.16), V(0.03, 1.02, mz)) })
		b.rod(8, 0.016, V(0, 0.59, mz+0.24), V(0, 1.02, mz+0.03))
	}
	// Scanner: a drum with two bent panels, turning together.
	b.pivot[Rotor] = V(0, 1.25, mz)
	b.in(Rotor, func() {
		b.at(0, 1.25, mz, func() {
			b.mat = armor
			b.lathe(22, [2]float64{0, 0}, [2]float64{0.13, 0}, [2]float64{0.15, 0.03}, [2]float64{0.15, 0.2}, [2]float64{0.12, 0.25}, [2]float64{0, 0.26})
			b.both(func() {
				b.with(move(V(0.32, 0.13, 0.03)).mul(rotY(-24)).mul(rotX(-8)), func() {
					b.mat = paint
					b.box(0, 0, 0, 0.38, 0.3, 0.045)
					if b.some() {
						b.mat = black
						b.box(0, 0, 0.024, 0.32, 0.24, 0.014)
						b.mat = glow
						for i := range 3 {
							b.box(0, -0.075+0.075*float64(i), 0.033, 0.27, 0.018, 0.01)
						}
						b.mat = gunmetal
						b.box(0, 0, -0.035, 0.06, 0.26, 0.03)
					}
				})
			})
			if b.some() {
				b.lamp(0, 0.12, 0.12, 0.06, glow)
				b.mat = glowRed
				b.at(0, 0.27, 0, func() { b.ball(10, 0.028) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.5)
}
