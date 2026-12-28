package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// furnace is fire behind a grate: redder than an engine's flame.
var furnace = Mat{Col: [3]uint8{255, 92, 24}, Rough: 0.4, Emit: 4.5}

// frustum is a solid between two outlines in (x, z), the lower at y0 and the
// upper at y1. Matching edges must be parallel, so that its sides are flat.
func (b *builder) frustum(y0 float64, lo [][2]float64, y1 float64, hi [][2]float64) {
	at := func(y float64, xz [][2]float64) (out []mathx.Vec3) {
		for _, p := range xz {
			out = append(out, V(p[0], y, p[1]))
		}
		return out
	}
	b.loft(at(y0, lo), at(y1, hi))
}

// stack is an exhaust stack of height h standing on (x, y, z).
func (b *builder) stack(x, y, z, r, h float64) {
	old := b.mat
	b.at(x, y, z, func() {
		b.mat = gunmetal
		b.lathe(20, [2]float64{r * 1.35, 0}, [2]float64{r * 1.35, h * 0.14}, [2]float64{r, h * 0.2}, [2]float64{r, h * 0.84}, [2]float64{r * 1.18, h * 0.88}, [2]float64{r * 1.18, h},
			[2]float64{r * 0.86, h}, [2]float64{r * 0.82, h * 0.7}, [2]float64{0, h * 0.7})
		if b.some() {
			b.mat = hazard
			b.band(20, r, h*0.5, h*0.12, r*0.05)
		}
		b.exhaustAt(0, h*1.05, 0)
	})
	b.mat = old
}

// shell is an artillery shell standing on +Y: radius r, length l.
func (b *builder) shell(r, l float64) {
	old := b.mat
	b.mat = copper
	b.lathe(14, [2]float64{0, 0}, [2]float64{r, 0}, [2]float64{r, l * 0.56})
	b.mat = hazard
	b.lathe(14, [2]float64{r, l * 0.56}, [2]float64{r * 0.95, l * 0.68}, [2]float64{r * 0.62, l * 0.88}, [2]float64{r * 0.22, l}, [2]float64{0, l})
	b.mat = old
}

// Gantry is the advanced vehicle fabricator: a long crane carrier whose twin
// booms hold a crossbeam with three emitters out over the cab.
func Gantry(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.tracks(trackSpec{x: 0.67, w: 0.3, z0: -0.74, z1: 0.74, cy: 0.205, r: 0.18, wheels: 6, wheelR: 0.12})
	b.group = Body
	b.mat = dark
	b.slab(-0.5, 0.5, [2]float64{-0.88, 0.18}, [2]float64{0.74, 0.15}, [2]float64{0.97, 0.3}, [2]float64{0.95, 0.42}, [2]float64{-0.92, 0.42})
	b.both(func() {
		b.mat = hazard
		b.slab(0.48, 0.85, [2]float64{-0.88, 0.4}, [2]float64{0.8, 0.4}, [2]float64{0.8, 0.445}, [2]float64{-0.88, 0.445})
		b.slab(0.5, 0.84, [2]float64{0.8, 0.4}, [2]float64{0.99, 0.29}, [2]float64{1.005, 0.325}, [2]float64{0.8, 0.445})
		// Equipment boxes along the sides, over the tracks.
		b.mat = paint
		b.slab(0.52, 0.83, [2]float64{-0.72, 0.445}, [2]float64{0.3, 0.445}, [2]float64{0.24, 0.62}, [2]float64{-0.66, 0.62})
	})
	b.mat = paint
	b.box(0, 0.5, -0.06, 1.1, 0.16, 1.72)
	// Cab: wide and low, so that the crane clears it.
	b.slab(-0.5, 0.5, [2]float64{0.34, 0.57}, [2]float64{0.9, 0.57}, [2]float64{0.95, 0.66}, [2]float64{0.79, 0.94}, [2]float64{0.4, 0.97})
	if b.some() {
		b.with(move(V(0, 0.81, 0.879)).mul(rotX(-29.7)), func() {
			b.mat = glass
			b.box(0, 0, 0, 0.86, 0.2, 0.02)
			b.mat = paint
			b.both(func() { b.box(0.17, 0, 0.004, 0.03, 0.21, 0.024) })
		})
		b.both(func() {
			b.mat = glass
			b.slab(0.498, 0.51, [2]float64{0.48, 0.7}, [2]float64{0.83, 0.7}, [2]float64{0.74, 0.88}, [2]float64{0.49, 0.89})
			b.lamp(0.36, 0.61, 0.935, 0.036, glowWarm)
			b.lamp(0.2, 0.985, 0.74, 0.028, glowWarm)
			b.lamp(0.36, 0.985, 0.74, 0.028, glowWarm)
			// Box fronts: louvers, a lit gauge and latches.
			b.mat = dark
			b.box(0.836, 0.53, -0.46, 0.02, 0.09, 0.3)
			b.mat = glowBuild
			b.box(0.838, 0.53, -0.14, 0.016, 0.03, 0.2)
			b.mat = steel
			b.box(0.836, 0.53, 0.12, 0.02, 0.05, 0.05)
			b.mat = deck
			b.box(0.675, 0.625, -0.21, 0.24, 0.02, 0.8)
			// Outriggers, folded against the corners.
			for _, z := range []float64{-0.83, 0.36} {
				b.mat = hazard
				b.box(0.75, 0.5, z, 0.18, 0.1, 0.1)
				b.mat = steel
				b.rod(10, 0.026, V(0.82, 0.44, z), V(0.82, 0.68, z))
				b.mat = dark
				b.at(0.82, 0.68, z, func() { b.disc(12, 0.045, 0.03) })
			}
			b.mat = glowRed
			b.box(0.42, 0.5, -0.925, 0.12, 0.03, 0.02)
		})
		b.mat = glowBuild // beacon
		b.at(0, 0.965, 0.6, func() {
			b.lathe(16, [2]float64{0.05, 0}, [2]float64{0.05, 0.045}, [2]float64{0.034, 0.07}, [2]float64{0, 0.075})
		})
		b.stripes(0, 0.48, 0.958, 1.0, 0.07, 0.02, 12)
		b.stripes(0, 0.5, -0.925, 0.62, 0.09, 0.02, 8)
		// Load bed: girders on one side, a metal crate on the other.
		b.mat = deck
		b.box(0, 0.585, -0.32, 0.98, 0.02, 1.12)
		b.mat = ore
		for i := range 4 {
			b.box(0.42+0.06*float64(i%2), 0.655+0.045*float64(i/2), -0.16, 0.05, 0.04, 0.72)
		}
		b.mat = armor
		b.taper(-0.42, 0.68, -0.02, 0.16, 0.12, 0.34, 0.92, 0.95, 0)
		b.stack(-0.41, 0.59, 0.24, 0.036, 0.5)
	}
	// The crane slews about the middle of its turntable, as a whole.
	b.group = Arm
	b.at(0, 0.58, -0.36, func() {
		b.mat = gunmetal
		b.lathe(28, [2]float64{0.33, 0}, [2]float64{0.33, 0.06}, [2]float64{0.27, 0.1}, [2]float64{0.27, 0.15}, [2]float64{0, 0.15})
		b.mat = paintDark // the engine house
		b.slab(-0.26, 0.26, [2]float64{-0.26, 0.14}, [2]float64{0.18, 0.14}, [2]float64{0.1, 0.4}, [2]float64{-0.22, 0.42})
		b.mat = hazard // counterweights
		b.slab(-0.3, 0.3, [2]float64{-0.52, 0.18}, [2]float64{-0.26, 0.14}, [2]float64{-0.24, 0.4}, [2]float64{-0.5, 0.46})
		if b.some() {
			b.mat = black
			b.both(func() { b.box(0.1, 0.31, -0.515, 0.03, 0.2, 0.03) })
			b.vent(0, 0.425, -0.08, 0.36, 0.16)
			b.both(func() {
				b.mat = armor
				b.box(0.272, 0.28, -0.06, 0.03, 0.14, 0.24)
				b.mat = glowBuild
				b.box(0.29, 0.28, -0.06, 0.01, 0.025, 0.18)
			})
		}
	})
	foot, tip := V(0, 0.84, -0.24), V(0, 1.56, 0.46)
	d := tip.Sub(foot)
	tilt := math.Atan2(d.Z, d.Y) * 180 / math.Pi
	b.both(func() { // booms
		b.with(move(V(0.15, foot.Y, foot.Z)).mul(rotX(tilt)), func() {
			l := d.Len()
			b.mat = hazard
			b.taper(0, l/2, 0, 0.1, l*1.02, 0.17, 0.85, 0.65, 0)
			b.mat = dark
			b.cylX(16, 0, 0, 0, 0.09, 0.14)
			if b.fine() {
				b.mat = black
				b.pipe(8, 0.013, V(0.062, 0.05, 0.03), V(0.066, l*0.5, 0.02), V(0.054, l*0.9, 0.0))
			}
		})
		b.ram(0.036, V(0.15, 0.78, 0.0), V(0.15, 1.12, 0.12))
		b.mat = steel // stays from the counterweight
		if b.some() {
			b.rod(6, 0.012, V(0.24, 1.0, -0.78), V(0.24, 1.52, -0.36))
			b.rod(6, 0.01, V(0.24, 1.52, -0.36), V(0.24, 1.61, 0.38))
			b.mat = hazard
			b.rod(8, 0.024, V(0.18, 0.98, -0.42), V(0.24, 1.52, -0.36))
		}
	})
	if b.some() { // lattice between the booms
		b.mat = gunmetal
		for i := range 4 {
			p, q := foot.Lerp(tip, 0.24+0.18*float64(i)), foot.Lerp(tip, 0.42+0.18*float64(i))
			s := 0.12
			if i%2 == 1 {
				s = -s
			}
			b.rod(6, 0.014, V(-s, p.Y, p.Z), V(s, q.Y, q.Z))
		}
		b.rod(6, 0.016, V(-0.24, 1.52, -0.36), V(0.24, 1.52, -0.36))
	}
	b.at(0, 0.06, 0.04, func() {
		b.mat = paint // the crossbeam
		b.slab(-0.56, 0.56, [2]float64{0.34, 1.46}, [2]float64{0.52, 1.46}, [2]float64{0.55, 1.53}, [2]float64{0.5, 1.62}, [2]float64{0.36, 1.62}, [2]float64{0.31, 1.53})
		if b.some() {
			b.with(move(V(0, 1.624, 0.43)).mul(rotX(-90)), func() { b.stripes(0, 0, 0, 0.7, 0.05, 0.012, 14) })
			b.mat = glowRed
			b.both(func() { b.at(0.5, 1.62, 0.43, func() { b.ball(8, 0.022) }) })
		}
		head := func(x, r float64) {
			b.at(x, 1.47, 0.43, func() {
				b.mat = dark
				b.box(0, -0.02, 0, r*2.3, 0.08, 0.17)
				b.cylX(16, 0, -0.07, 0.02, r*0.85, r*2.1)
				b.with(move(V(0, -0.08, 0.03)).mul(rotX(126)), func() { b.emitter(r) })
			})
		}
		head(0, 0.095)
		if b.some() {
			b.both(func() { head(0.41, 0.08) })
		}
	})
	return b.finish(aoRays(lod), 0.5)
}

// Warhammer is the assault tank: a long prowed hull behind slabs of side
// armor, and a broad turret with twin cannons fed from two drums.
func Warhammer(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.15
	b.tracks(trackSpec{x: 0.7, w: 0.3, z0: -0.77, z1: 0.79, cy: 0.215, r: 0.19, wheels: 6, wheelR: 0.13})
	b.group = Body
	b.mat = dark
	b.slab(-0.54, 0.54, [2]float64{-0.94, 0.2}, [2]float64{0.72, 0.15}, [2]float64{0.98, 0.34}, [2]float64{0.94, 0.46}, [2]float64{-0.97, 0.46})
	// The hull comes to a blunt point ahead of the turret.
	b.mat = paint
	b.frustum(0.42, sym([2]float64{0.2, 1.06}, [2]float64{0.6, 0.6}, [2]float64{0.6, -0.96}), 0.7, sym([2]float64{0.16, 0.5}, [2]float64{0.5, 0.109}, [2]float64{0.5, -0.86}))
	b.both(func() {
		// Sponsons: a second hull's worth of armor over each track.
		b.mat = paintDark
		b.slab(0.52, 0.88, [2]float64{-0.95, 0.44}, [2]float64{0.7, 0.44}, [2]float64{0.42, 0.6}, [2]float64{-0.86, 0.6})
		b.mat = armor
		b.slab(0.55, 0.88, [2]float64{0.6, 0.435}, [2]float64{0.86, 0.435}, [2]float64{0.86, 0.475}, [2]float64{0.6, 0.475})
		b.slab(0.55, 0.88, [2]float64{0.86, 0.435}, [2]float64{1.06, 0.31}, [2]float64{1.075, 0.345}, [2]float64{0.86, 0.475})
		b.slab(0.55, 0.88, [2]float64{-0.93, 0.435}, [2]float64{-1.03, 0.35}, [2]float64{-1.045, 0.385}, [2]float64{-0.93, 0.475})
		for i := range 4 { // skirts, thick and stepped
			if !b.some() && i != 1 {
				continue
			}
			z, h := -0.68+float64(i)*0.45, 0.215
			if !b.some() {
				z, h = 0, 0.9
			}
			b.mat = paint
			if i%2 == 1 && b.some() {
				b.mat = armor
			}
			b.with(move(V(0.875, 0.37, z)).mul(rotZ(5)), func() {
				b.slab(0, 0.055, [2]float64{-h, -0.11}, [2]float64{h - 0.06, -0.18}, [2]float64{h, -0.12}, [2]float64{h, 0.17}, [2]float64{-h, 0.17})
				b.mat = steel
				for _, zz := range []float64{-0.15, 0.15} {
					b.with(move(V(0.054, 0.11, zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.016) })
				}
			})
		}
	})
	if b.some() {
		b.both(func() {
			// Slabs on the prow, one each side of its ridge.
			b.with(move(V(0.175, 0.585, 0.795)).mul(rotX(26.6)), func() {
				b.mat = armor
				b.box(-0.09, 0.012, 0, 0.13, 0.04, 0.42)
			})
			b.mat = glow // energy running along the hull's shoulder
			b.with(move(V(0.563, 0.605, -0.32)).mul(rotZ(-19.6)), func() { b.box(0, 0, 0, 0.012, 0.022, 0.7) })
			b.mat = dark
			b.box(0.7, 0.55, 0.53, 0.2, 0.1, 0.1)
			b.lamp(0.65, 0.55, 0.57, 0.032, glowWarm)
			b.lamp(0.75, 0.55, 0.57, 0.032, glowWarm)
			b.mat = glowRed
			b.box(0.72, 0.53, -0.94, 0.14, 0.03, 0.02)
			b.mat = gunmetal // exhausts, low, so that the turret can swing over them
			b.astern(0.36, 0.56, -0.93, func() {
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.06, 0}, [2]float64{0.06, 0.1}, [2]float64{0.045, 0.1}, [2]float64{0.042, 0.04}, [2]float64{0, 0.04})
				b.exhaustAt(0, 0.12, 0)
			})
			b.vent(0.2, 0.705, -0.72, 0.22, 0.22)
			b.mat = armor // stowage
			b.taper(0.7, 0.65, -0.55, 0.22, 0.1, 0.44, 0.92, 0.95, 0)
			b.mat = steel
			b.pipe(8, 0.018, V(0.4, 0.32, 0.93), V(0.4, 0.28, 1.03), V(0.48, 0.28, 1.03), V(0.48, 0.32, 0.93))
		})
		b.mat = armor
		b.at(0, 0.69, 0.33, func() {
			b.lathe(22, [2]float64{0.13, 0}, [2]float64{0.13, 0.03}, [2]float64{0.11, 0.045}, [2]float64{0, 0.05})
		})
	}

	b.group = Turret
	b.at(0, 0, -0.14, func() { // the turret's pivot
		b.mat = gunmetal
		b.at(0, 0.69, 0, func() {
			b.lathe(32, [2]float64{0.48, 0}, [2]float64{0.48, 0.04}, [2]float64{0.43, 0.07}, [2]float64{0, 0.07})
		})
		b.mat = paint
		b.frustum(0.75, sym([2]float64{0.3, 0.46}, [2]float64{0.56, 0.16}, [2]float64{0.56, -0.36}, [2]float64{0.34, -0.62}), 0.99,
			sym([2]float64{0.29, 0.4}, [2]float64{0.51, 0.146}, [2]float64{0.51, -0.31}, [2]float64{0.314, -0.5416}))
		b.frustum(0.99, sym([2]float64{0.27, 0.34}, [2]float64{0.46, 0.12}, [2]float64{0.46, -0.28}, [2]float64{0.28, -0.4927}), 1.09,
			sym([2]float64{0.2, 0.2}, [2]float64{0.32, 0.061}, [2]float64{0.32, -0.23}, [2]float64{0.2, -0.3718}))
		b.both(func() {
			// Loading drums at the back corners.
			b.at(0.47, 0.75, -0.46, func() {
				b.mat = armor
				b.lathe(24, [2]float64{0, 0}, [2]float64{0.19, 0}, [2]float64{0.19, 0.27}, [2]float64{0.15, 0.31}, [2]float64{0, 0.31})
				if b.some() {
					b.mat = hazard
					b.band(24, 0.19, 0.05, 0.035, 0.006)
					b.mat = glow
					b.band(24, 0.19, 0.17, 0.022, 0.006)
					b.mat = dark
					b.at(0, 0.305, 0, func() { b.disc(18, 0.085, 0.025) })
					b.mat = steel
					b.round(6, func(int) { b.bolt(0.118, 0.31, 0, 0.014) })
				}
			})
			if !b.some() {
				return
			}
			// Cheeks: wedges standing off the front, as deep as the turret.
			b.mat = paintDark
			b.frustum(0.76, [][2]float64{{0.33, 0.48}, {0.39, 0.56}, {0.7, 0.2023}, {0.7, -0.06}, {0.59, -0.06}}, 0.97,
				[][2]float64{{0.32, 0.43}, {0.35, 0.47}, {0.6, 0.1815}, {0.6, -0.03}, {0.55, -0.03}})
			b.mat = glow
			b.with(move(V(0.541, 0.905, -0.08)).mul(rotZ(11.8)), func() { b.box(0, 0, 0, 0.012, 0.02, 0.2) })
			b.mat = dark
			for i := range 3 {
				b.with(move(V(0.45, 1.0, 0.04-float64(i)*0.08)).mul(rotZ(-48)).mul(rotX(25)), func() {
					b.lathe(12, [2]float64{0, 0}, [2]float64{0.03, 0}, [2]float64{0.03, 0.11}, [2]float64{0.021, 0.11}, [2]float64{0.02, 0.05}, [2]float64{0, 0.05})
				})
			}
		})
		if b.some() {
			b.mat = armor // bustle between the drums
			b.taper(0, 0.86, -0.63, 0.46, 0.18, 0.16, 0.95, 0.9, 0)
			b.vent(0, 0.955, -0.62, 0.34, 0.1)
			b.at(0.12, 1.08, -0.1, func() { // hatch
				b.lathe(24, [2]float64{0.13, 0}, [2]float64{0.13, 0.05}, [2]float64{0.1, 0.075}, [2]float64{0, 0.08})
				b.mat = glass
				b.round(8, func(int) { b.box(0, 0.027, 0.128, 0.05, 0.024, 0.02) })
			})
			b.mat = dark // sight
			b.taper(-0.15, 1.12, 0.06, 0.15, 0.1, 0.17, 0.85, 0.85, -0.01)
			b.mat = glow
			b.box(-0.15, 1.115, 0.148, 0.09, 0.035, 0.012)
			b.whip(-0.2, 1.06, -0.28, 0.5)
			b.whip(0.24, 1.05, -0.28, 0.35)
		}
	})

	b.group = Barrel
	b.mat = dark
	b.taper(0, 0.885, 0.32, 0.62, 0.22, 0.14, 0.92, 0.8, 0)
	b.both(func() {
		b.mat = paintDark // sleeves
		b.taper(0.2, 0.885, 0.5, 0.22, 0.2, 0.32, 0.84, 0.9, -0.01)
		if b.some() {
			b.mat = armor
			b.box(0.2, 0.99, 0.48, 0.12, 0.025, 0.26)
			b.ram(0.022, V(0.2, 0.785, 0.5), V(0.2, 0.8, 0.86))
			b.stripes(0.2, 0.95, 0.655, 0.18, 0.03, 0.012, 4)
		}
		b.ahead(0.2, 0.885, 0.5, func() { b.gun(0.068, 0.74, true) })
	})
	if b.some() { // the yoke that ties the barrels together
		b.mat = gunmetal
		b.taper(0, 0.885, 0.76, 0.34, 0.09, 0.07, 0.95, 0.85, 0)
	}
	return b.finish(aoRays(lod), 0.55)
}

// Siegebreaker is the mobile mortar: a light open carrier under one enormous
// tube set at 45 degrees, with its shells in the open and stabilizers at the
// corners.
func Siegebreaker(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.15
	b.tracks(trackSpec{x: 0.57, w: 0.24, z0: -0.66, z1: 0.7, cy: 0.2, r: 0.175, wheels: 5, wheelR: 0.12})
	b.group = Body
	b.mat = dark
	b.slab(-0.44, 0.44, [2]float64{-0.8, 0.18}, [2]float64{0.7, 0.15}, [2]float64{0.92, 0.3}, [2]float64{0.9, 0.4}, [2]float64{-0.86, 0.4})
	b.mat = armor
	b.both(func() {
		b.slab(0.43, 0.71, [2]float64{-0.86, 0.395}, [2]float64{0.8, 0.395}, [2]float64{0.8, 0.43}, [2]float64{-0.86, 0.43})
		b.slab(0.44, 0.7, [2]float64{0.8, 0.395}, [2]float64{0.96, 0.29}, [2]float64{0.975, 0.32}, [2]float64{0.8, 0.43})
	})
	b.mat = paint
	b.slab(-0.6, 0.6, [2]float64{-0.88, 0.42}, [2]float64{0.9, 0.42}, [2]float64{0.84, 0.5}, [2]float64{-0.84, 0.5})
	// Crew cab: one low block across the bow.
	b.slab(-0.52, 0.52, [2]float64{0.42, 0.5}, [2]float64{0.87, 0.5}, [2]float64{0.72, 0.68}, [2]float64{0.46, 0.7})
	if b.some() {
		b.both(func() {
			b.with(move(V(0.25, 0.6, 0.79)).mul(rotX(-40)), func() {
				b.mat = glass
				b.box(0, 0, 0, 0.36, 0.1, 0.02)
			})
			b.lamp(0.56, 0.47, 0.875, 0.03, glowWarm)
			b.mat = glowRed
			b.box(0.5, 0.46, -0.87, 0.12, 0.026, 0.02)
			b.mat = hazard
			b.box(0.61, 0.455, 0.0, 0.015, 0.04, 0.7)
			b.mat = armor
			b.at(0.25, 0.69, 0.58, func() {
				b.lathe(18, [2]float64{0.1, 0}, [2]float64{0.1, 0.02}, [2]float64{0.08, 0.035}, [2]float64{0, 0.04})
			})
		})
		b.stripes(0, 0.46, -0.87, 0.8, 0.07, 0.02, 10)
		b.vent(0, 0.505, -0.74, 0.5, 0.16)
		b.stack(-0.42, 0.5, 0.32, 0.036, 0.3)
	}
	// Stabilizers: an arm out from each corner, a foot carried just clear of
	// the ground.
	b.both(func() {
		for _, s := range []float64{-1, 1} {
			z0, z1 := s*0.56, s*0.78
			b.mat = hazard
			b.with(move(V(0.68, 0.44, z0)).mul(rotY(-s*38)), func() { b.taper(0.17, 0, 0, 0.46, 0.09, 0.12, 1, 0.8, 0) })
			b.mat = dark
			b.rod(14, 0.058, V(0.95, 0.24, z1-s*0.02), V(0.95, 0.56, z1-s*0.02))
			if b.some() {
				b.mat = steel
				b.rod(12, 0.036, V(0.95, 0.12, z1-s*0.02), V(0.95, 0.26, z1-s*0.02))
			}
			b.mat = armor
			if !b.some() {
				b.box(0.95, 0.09, z1-s*0.02, 0.22, 0.06, 0.22)
				continue
			}
			b.at(0.95, 0.06, z1-s*0.02, func() {
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.13, 0}, [2]float64{0.13, 0.03}, [2]float64{0.06, 0.08}, [2]float64{0, 0.08})
			})
		}
	})

	b.group = Turret
	const pz = -0.16
	b.at(0, 0, pz, func() {
		b.mat = gunmetal
		b.at(0, 0.5, 0, func() {
			b.lathe(32, [2]float64{0.5, 0}, [2]float64{0.5, 0.04}, [2]float64{0.46, 0.06}, [2]float64{0, 0.06})
		})
		b.mat = paintDark
		b.plan(0.55, 0.64, 0.95, 0, -0.1, sym([2]float64{0.36, 0.36}, [2]float64{0.56, 0.12}, [2]float64{0.56, -0.5}, [2]float64{0.4, -0.62})...)
		b.both(func() {
			// Trunnion cheeks.
			b.mat = paint
			b.slab(0.23, 0.34, [2]float64{-0.4, 0.62}, [2]float64{0.34, 0.62}, [2]float64{0.26, 0.82}, [2]float64{0.1, 1.02}, [2]float64{-0.1, 1.02}, [2]float64{-0.32, 0.8})
			b.mat = steel
			b.cylX(20, 0.29, 0.86, 0, 0.1, 0.17)
			// Shell racks.
			b.mat = armor
			b.taper(0.46, 0.69, -0.2, 0.19, 0.1, 0.6, 0.96, 0.98, 0)
			if b.some() {
				for i := range 3 {
					b.at(0.46, 0.7, -0.01-0.19*float64(i), func() { b.shell(0.075, 0.34) })
				}
				b.mat = gunmetal
				b.pipe(8, 0.012, V(0.55, 0.72, 0.09), V(0.55, 0.88, 0.09), V(0.55, 0.88, -0.49), V(0.55, 0.72, -0.49))
				b.mat = glow
				b.box(0.346, 0.75, 0.13, 0.01, 0.024, 0.2)
			}
		})
		if b.some() { // the next shell, on its tray behind the breech
			b.with(move(V(0, 0.68, -0.6)).mul(rotX(45)), func() {
				b.mat = dark
				b.box(0, 0.03, 0.095, 0.19, 0.38, 0.03)
				b.at(0, -0.12, 0, func() { b.shell(0.08, 0.34) })
			})
			b.whip(-0.36, 0.63, 0.24, 0.4)
		}
	})
	b.group = Barrel
	b.with(move(V(0, 0.86, pz)).mul(rotX(45)), func() { // +Y runs up the tube
		b.mat = dark
		b.taper(0, -0.24, 0, 0.38, 0.24, 0.36, 1.05, 1.05, 0)
		b.mat = paint
		b.box(0, 0.02, 0, 0.42, 0.32, 0.4)
		b.mat = gunmetal
		b.lathe(28, [2]float64{0.21, 0.1}, [2]float64{0.21, 0.36}, [2]float64{0.17, 0.4}, [2]float64{0.17, 0.72}, [2]float64{0.22, 0.76}, [2]float64{0.235, 0.92}, [2]float64{0.155, 0.92}, [2]float64{0.145, 0.7}, [2]float64{0, 0.7})
		if b.some() {
			b.mat = black
			b.at(0, 0.7, 0, func() { b.disc(20, 0.144, 0.01) })
			b.mat = glow
			b.band(28, 0.17, 0.46, 0.028, 0.016)
			b.band(28, 0.17, 0.54, 0.028, 0.016)
			b.band(28, 0.17, 0.62, 0.028, 0.016)
			b.mat = hazard
			b.band(28, 0.228, 0.83, 0.05, 0.012)
			b.both(func() { b.ram(0.034, V(0.17, -0.1, -0.2), V(0.15, 0.62, -0.17)) })
			b.mat = armor
			b.box(0, 0.05, 0.21, 0.24, 0.26, 0.04)
			b.mat = steel
			b.cylX(14, 0, -0.38, 0, 0.05, 0.26)
		}
		b.muzzleAt(0, 0.95, 0)
	})
	return b.finish(aoRays(lod), 0.55)
}

// Juggernaut is the close assault tank: a shell of armor from track to track,
// close to the ground, around one short projector that never cools down.
func Juggernaut(lod int) *Model {
	b := newBuilder(lod, 0.011)
	b.maxLen = 0.16
	b.tracks(trackSpec{x: 0.74, w: 0.36, z0: -0.74, z1: 0.74, cy: 0.18, r: 0.155, wheels: 7, wheelR: 0.1})
	b.group = Body
	b.mat = dark
	b.slab(-0.55, 0.55, [2]float64{-0.95, 0.14}, [2]float64{0.8, 0.12}, [2]float64{1.0, 0.24}, [2]float64{0.98, 0.34}, [2]float64{-0.98, 0.34})
	b.mat = paint // the shell
	b.frustum(0.32, sym([2]float64{0.46, 1.0}, [2]float64{0.99, 0.6}, [2]float64{0.99, -0.66}, [2]float64{0.64, -0.99}), 0.53,
		sym([2]float64{0.36, 0.6}, [2]float64{0.7, 0.3434}, [2]float64{0.7, -0.48}, [2]float64{0.44, -0.7251}))
	b.both(func() {
		// Mudguards where the tracks come out from under it.
		b.mat = armor
		for _, s := range []float64{1, -1} {
			b.slab(0.54, 0.97, [2]float64{s * 0.55, 0.385}, [2]float64{s * 0.82, 0.385}, [2]float64{s * 0.82, 0.43}, [2]float64{s * 0.55, 0.43})
			b.slab(0.54, 0.97, [2]float64{s * 0.82, 0.385}, [2]float64{s * 0.98, 0.27}, [2]float64{s * 1.0, 0.305}, [2]float64{s * 0.82, 0.43})
		}
		// Skirts almost down to the ground.
		n := 3
		if !b.some() {
			n = 1
		}
		for i := range n {
			h := 0.7/float64(n) - 0.012
			z := -0.7 + 1.4*(float64(i)+0.5)/float64(n)
			b.mat = armor
			b.slab(0.94, 1.03, [2]float64{z - h, 0.1}, [2]float64{z + h - 0.05, 0.06}, [2]float64{z + h, 0.1}, [2]float64{z + h, 0.33}, [2]float64{z - h, 0.33})
			if b.some() {
				b.mat = paint
				b.slab(1.025, 1.05, [2]float64{z - h + 0.05, 0.15}, [2]float64{z + h - 0.05, 0.15}, [2]float64{z + h - 0.05, 0.29}, [2]float64{z - h + 0.05, 0.29})
				b.mat = steel
				for _, zz := range []float64{-0.14, 0.14} {
					b.with(move(V(1.05, 0.22, z+zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.018) })
				}
			}
		}
		// Slabs bolted onto the slopes of the shell, with gaps between.
		slope := math.Atan2(0.29, 0.21) * 180 / math.Pi
		b.with(move(V(0.845, 0.425, 0)).mul(rotZ(-(90 - slope))), func() {
			for i := range n {
				h := 0.47/float64(n) - 0.012
				z := -0.05 + 0.94*((float64(i)+0.5)/float64(n)-0.5)
				b.mat = paintDark
				b.taper(0, 0.022, z, 0.27, 0.06, 2*h, 0.85, 0.93, 0)
				if b.some() {
					b.bolts(0, 0.05, z, 0.16, 2*h-0.1, 0.014)
				}
			}
		})
	})
	glacis := math.Atan2(0.21, 0.4) * 180 / math.Pi
	b.with(move(V(0, 0.425, 0.8)).mul(rotX(glacis)), func() {
		b.mat = paintDark
		b.both(func() {
			b.taper(0.2, 0.026, 0.0, 0.36, 0.07, 0.36, 0.9, 0.86, 0)
			b.bolts(0.2, 0.06, 0, 0.26, 0.24, 0.016)
		})
	})
	// The ram: a toothed bar across the bow.
	b.mat = armor
	b.slab(-0.6, 0.6, [2]float64{0.96, 0.1}, [2]float64{1.06, 0.13}, [2]float64{1.08, 0.24}, [2]float64{0.98, 0.34})
	if b.some() {
		b.both(func() {
			for i := range 3 {
				x := 0.1 + 0.2*float64(i)
				b.mat = hazard
				b.slab(x-0.055, x+0.055, [2]float64{1.04, 0.1}, [2]float64{1.14, 0.12}, [2]float64{1.08, 0.26}, [2]float64{1.04, 0.28})
			}
			b.mat = dark
			b.box(0.72, 0.41, 0.86, 0.13, 0.1, 0.09)
			b.lamp(0.72, 0.415, 0.9, 0.034, glowWarm)
			// Fuel tanks along the stern, in armored bands.
			b.mat = armor
			b.at(0, 0, 0, func() {
				b.with(move(V(0.14, 0.565, -0.62)).mul(rotZ(-90)), func() {
					b.lathe(20, [2]float64{0, 0}, [2]float64{0.08, 0.01}, [2]float64{0.105, 0.04}, [2]float64{0.105, 0.36}, [2]float64{0.08, 0.39}, [2]float64{0, 0.4})
					b.mat = hazard
					b.band(20, 0.105, 0.09, 0.03, 0.006)
					b.band(20, 0.105, 0.28, 0.03, 0.006)
				})
			})
			b.mat = copper
			b.pipe(10, 0.022, V(0.34, 0.65, -0.6), V(0.34, 0.68, -0.48), V(0.34, 0.54, -0.44))
			b.stack(0.6, 0.45, -0.7, 0.05, 0.26)
			b.mat = glowRed
			b.box(0.3, 0.35, -0.98, 0.14, 0.03, 0.02)
		})
		// The heat has to go somewhere: grates over the furnace.
		b.with(move(V(0, 0.425, -0.862)).mul(rotX(-37)), func() {
			b.mat = black
			b.box(0, 0.004, 0, 0.72, 0.02, 0.2)
			b.mat = furnace
			b.box(0, 0.012, 0, 0.66, 0.012, 0.15)
			b.mat = gunmetal
			for i := range 9 {
				b.box(-0.32+0.08*float64(i), 0.022, 0, 0.034, 0.028, 0.2)
			}
		})
	}

	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.52, 0, func() {
		b.lathe(32, [2]float64{0.52, 0}, [2]float64{0.52, 0.03}, [2]float64{0.47, 0.055}, [2]float64{0, 0.055})
	})
	b.mat = paint
	b.frustum(0.565, sym([2]float64{0.32, 0.48}, [2]float64{0.56, 0.2}, [2]float64{0.56, -0.24}, [2]float64{0.3, -0.5}), 0.79,
		sym([2]float64{0.28, 0.34}, [2]float64{0.44, 0.1533}, [2]float64{0.44, -0.17}, [2]float64{0.24, -0.37}))
	if b.some() {
		b.both(func() {
			b.mat = armor // side slabs
			b.with(move(V(0.51, 0.665, -0.01)).mul(rotZ(28)), func() { b.taper(0.012, 0, 0, 0.05, 0.19, 0.36, 1, 0.8, 0) })
			b.mat = furnace // heat showing through slots
			b.with(move(V(0.55, 0.665, -0.01)).mul(rotZ(28)), func() {
				for i := range 3 {
					b.box(-0.002, 0, -0.1+0.1*float64(i), 0.012, 0.11, 0.028)
				}
			})
			b.mat = copper // fuel lines to the projector
			b.pipe(12, 0.03, V(0.36, 0.72, 0.06), V(0.4, 0.84, 0.16), V(0.36, 0.84, 0.4), V(0.24, 0.76, 0.54))
		})
		b.mat = armor
		b.at(0, 0.785, -0.12, func() {
			b.lathe(26, [2]float64{0.17, 0}, [2]float64{0.17, 0.035}, [2]float64{0.13, 0.06}, [2]float64{0, 0.065})
			b.mat = glass
			b.round(6, func(int) { b.box(0, 0.02, 0.168, 0.06, 0.02, 0.02) })
		})
		b.vent(0, 0.795, -0.31, 0.32, 0.08)
		b.whip(0.3, 0.77, -0.3, 0.35)
	}
	b.group = Barrel
	b.mat = dark
	b.taper(0, 0.69, 0.42, 0.52, 0.3, 0.2, 0.9, 0.85, 0)
	b.ahead(0, 0.69, 0.46, func() {
		b.mat = gunmetal
		b.lathe(30, [2]float64{0.235, 0}, [2]float64{0.235, 0.09}, [2]float64{0.17, 0.12}, [2]float64{0.17, 0.3}, [2]float64{0.225, 0.36}, [2]float64{0.255, 0.52},
			[2]float64{0.21, 0.52}, [2]float64{0.17, 0.38}, [2]float64{0, 0.38})
		b.mat = furnace
		b.at(0, 0.38, 0, func() { b.lathe(24, [2]float64{0.168, 0}, [2]float64{0.12, 0.03}, [2]float64{0, 0.05}) })
		if b.some() {
			b.mat = dark // the flame holder: a ring on four vanes
			b.at(0, 0.41, 0, func() {
				b.lathe(20, [2]float64{0.082, 0}, [2]float64{0.105, 0}, [2]float64{0.105, 0.04}, [2]float64{0.082, 0.04}, [2]float64{0.082, 0})
				b.round(4, func(int) { b.box(0.14, 0.02, 0, 0.08, 0.04, 0.022) })
			})
			for i := range 3 { // glowing between the cooling fins
				b.mat = furnace
				b.band(30, 0.17, 0.135+0.055*float64(i), 0.026, 0.008)
				b.mat = dark
				b.band(30, 0.17, 0.163+0.055*float64(i), 0.02, 0.05)
			}
			b.mat = hazard
			b.band(30, 0.235, 0.03, 0.035, 0.006)
			b.round(4, func(int) { // igniters around the bell
				b.with(rotY(45), func() {
					b.mat = dark
					b.rod(8, 0.024, V(0.25, 0.32, 0), V(0.275, 0.5, 0))
					b.mat = furnace
					b.at(0.276, 0.505, 0, func() { b.ball(8, 0.018) })
				})
			})
		}
		b.muzzleAt(0, 0.55, 0)
	})
	return b.finish(aoRays(lod), 0.5)
}

// AdvLaserTower is the heavy ground turret: the laser tower's drum on a taller
// two-step bastion, with four barrels that take turns between two rows of
// capacitors.
func AdvLaserTower(lod int) *Model {
	b := newBuilder(lod, 0.0115)
	b.maxLen = 0.15
	b.group = Body
	b.plinth(1.04)
	b.mat = armor
	b.at(0, 0.05, 0, func() {
		b.lathe(8, [2]float64{0.94, 0}, [2]float64{0.94, 0.14}, [2]float64{0.72, 0.36}, [2]float64{0.66, 0.38}, [2]float64{0.62, 0.62}, [2]float64{0.56, 0.66}, [2]float64{0, 0.66})
	})
	b.mat = gunmetal
	b.at(0, 0.7, 0, func() {
		b.lathe(32, [2]float64{0.5, 0}, [2]float64{0.46, 0.05}, [2]float64{0.42, 0.27}, [2]float64{0.52, 0.32}, [2]float64{0.52, 0.38}, [2]float64{0, 0.38})
		if b.some() {
			b.mat = glow
			for i := range 3 {
				b.band(32, 0.45, 0.06+0.07*float64(i), 0.03, 0.012-0.008*float64(i))
			}
		}
	})
	b.round(4, func(int) { // buttresses, tall enough to guard the neck
		b.with(rotY(45), func() {
			b.mat = paint
			b.slab(-0.15, 0.15, [2]float64{0.5, 0.1}, [2]float64{0.98, 0.08}, [2]float64{0.96, 0.24}, [2]float64{0.74, 0.7}, [2]float64{0.6, 0.86}, [2]float64{0.5, 0.86})
			if b.some() {
				b.mat = hazard
				b.box(0, 0.15, 0.985, 0.28, 0.06, 0.02)
				b.mat = glow
				b.with(move(V(0, 0.47, 0.857)).mul(rotX(-25.5)), func() { b.box(0, 0, 0, 0.07, 0.28, 0.014) })
				b.mat = armor
				b.both(func() {
					b.slab(0.15, 0.18, [2]float64{0.6, 0.1}, [2]float64{0.92, 0.1}, [2]float64{0.9, 0.22}, [2]float64{0.7, 0.56}, [2]float64{0.6, 0.56})
				})
			}
		})
		if b.some() { // power units between them
			b.mat = dark
			b.taper(0, 0.26, 0.82, 0.3, 0.26, 0.16, 0.86, 0.6, -0.04)
			b.mat = glowWarm
			b.with(move(V(0, 0.26, 0.885)).mul(rotX(-16)), func() { b.box(0, 0, 0, 0.18, 0.03, 0.012) })
			b.mat = copper
			for _, x := range []float64{-0.08, 0.08} {
				b.pipe(10, 0.026, V(x, 0.34, 0.72), V(x, 0.44, 0.625), V(x, 0.66, 0.575), V(x, 0.78, 0.44))
			}
		}
	})
	b.group = Turret
	b.mat = dark
	b.at(0, 1.07, 0, func() { b.disc(28, 0.46, 0.05) })
	b.mat = paint
	b.plan(1.11, 1.36, 1.03, 0, -0.05, sym([2]float64{0.26, 0.46}, [2]float64{0.42, 0.26}, [2]float64{0.42, -0.36}, [2]float64{0.3, -0.56})...)
	b.plan(1.36, 1.56, 0.76, 0, -0.08, sym([2]float64{0.268, 0.4753}, [2]float64{0.4326, 0.2693}, [2]float64{0.4326, -0.3693}, [2]float64{0.309, -0.5753})...)
	b.both(func() {
		// Shoulders with capacitors standing in them.
		b.mat = paint
		b.slab(0.43, 0.72, [2]float64{-0.4, 1.12}, [2]float64{0.26, 1.12}, [2]float64{0.32, 1.2}, [2]float64{0.26, 1.3}, [2]float64{-0.36, 1.3})
		k := 3
		if !b.some() {
			k = 2
		}
		for i := range k {
			z := -0.05 + 0.63*((float64(i)+0.5)/float64(k)-0.5)
			b.at(0.575, 1.28, z, func() {
				if !b.some() {
					b.mat = glow
					b.disc(18, 0.09, 0.32)
					return
				}
				b.mat = dark
				b.lathe(18, [2]float64{0.105, 0}, [2]float64{0.105, 0.05}, [2]float64{0.08, 0.07}, [2]float64{0.08, 0.24}, [2]float64{0.1, 0.26}, [2]float64{0.1, 0.3}, [2]float64{0.05, 0.34}, [2]float64{0, 0.34})
				b.mat = glow
				if b.fine() {
					b.band(18, 0.08, 0.09, 0.05, 0.004)
					b.band(18, 0.08, 0.17, 0.05, 0.004)
				} else {
					b.band(18, 0.08, 0.1, 0.11, 0.004)
				}
			})
		}
		if b.some() {
			b.mat = armor
			b.slab(0.71, 0.76, [2]float64{-0.34, 1.13}, [2]float64{0.2, 1.13}, [2]float64{0.26, 1.2}, [2]float64{0.2, 1.36}, [2]float64{-0.3, 1.36})
			b.mat = hazard
			b.box(0.763, 1.17, -0.06, 0.01, 0.035, 0.36)
			b.mat = gunmetal // coolant tanks behind
			b.at(0.19, 1.14, -0.62, func() {
				b.lathe(16, [2]float64{0, 0}, [2]float64{0.09, 0.02}, [2]float64{0.09, 0.32}, [2]float64{0, 0.37})
			})
		}
	})
	if b.some() {
		b.vent(0, 1.57, -0.26, 0.34, 0.2)
		b.mat = dark
		b.taper(0.15, 1.6, 0.08, 0.16, 0.13, 0.2, 0.85, 0.85, 0)
		b.mat = glowRed
		b.box(0.15, 1.605, 0.182, 0.1, 0.045, 0.012)
		b.mat = armor
		b.box(-0.14, 1.57, 0.06, 0.22, 0.04, 0.2)
		b.whip(-0.24, 1.54, -0.34, 0.45)
	}
	b.group = Barrel
	b.mat = dark
	b.taper(0, 1.33, 0.47, 0.4, 0.36, 0.18, 0.85, 0.8, 0)
	b.ahead(0, 1.33, 0.4, func() {
		b.mat = gunmetal // breech, clamps and muzzle plate
		b.lathe(24, [2]float64{0.2, 0}, [2]float64{0.2, 0.1}, [2]float64{0.17, 0.14}, [2]float64{0, 0.14})
		b.muzzleAt(0, 0.98, 0)
		if !b.some() { // from afar the four read as one
			b.lathe(24, [2]float64{0.15, 0.1}, [2]float64{0.13, 0.95}, [2]float64{0, 0.95})
			return
		}
		b.with(rotY(45), func() {
			b.round(4, func(int) {
				b.mat = gunmetal
				b.at(0.1, 0.1, 0, func() {
					b.lathe(16, [2]float64{0.055, 0}, [2]float64{0.055, 0.3}, [2]float64{0.042, 0.34}, [2]float64{0.042, 0.72}, [2]float64{0.056, 0.74}, [2]float64{0.056, 0.86}, [2]float64{0.033, 0.86}, [2]float64{0.03, 0.78}, [2]float64{0, 0.78})
					b.mat = glow
					b.band(16, 0.055, 0.12, 0.03, 0.006)
					if b.fine() {
						b.band(16, 0.055, 0.18, 0.03, 0.006)
						b.band(16, 0.055, 0.24, 0.03, 0.006)
					}
				})
			})
		})
		b.mat = armor
		b.lathe(24, [2]float64{0, 0.4}, [2]float64{0.165, 0.4}, [2]float64{0.165, 0.45}, [2]float64{0, 0.45})
		b.lathe(24, [2]float64{0, 0.7}, [2]float64{0.162, 0.7}, [2]float64{0.162, 0.76}, [2]float64{0, 0.76})
		b.mat = glow
		b.at(0, 0.76, 0, func() { b.disc(14, 0.036, 0.02) })
	})
	return b.finish(aoRays(lod), 0.5)
}

// AdvFactory is the advanced vehicle factory: the same drive-out bay as the
// basic one, in front of a tall machine hall, under a bridge crane that runs
// along the side walls with four emitters.
func AdvFactory(lod int) *Model {
	b := newBuilder(lod, 0.0075)
	b.maxLen = 0.17
	b.wear = 0.014
	b.group = Body

	b.at(0, 0, -0.05, func() { b.slabFoot(2.18, 1.9) })
	b.mat = dark
	b.box(0, 0.085, -0.03, 2.04, 0.05, 1.84)
	b.mat = armor
	b.box(0, 0.115, 0.1, 1.28, 0.02, 1.5) // bay floor
	if b.some() {
		b.mat = black
		for i := range 8 {
			b.box(0, 0.122, -0.45+float64(i)*0.165, 1.2, 0.012, 0.01)
		}
		b.both(func() {
			b.mat = steel // two pairs of guide rails, for wide and narrow tracks
			for _, x := range []float64{0.17, 0.28, 0.4, 0.51} {
				b.box(x, 0.128, 0.13, 0.022, 0.022, 1.42)
			}
			b.mat = glowBuild
			b.box(0.6, 0.13, 0.13, 0.018, 0.014, 1.38)
		})
		b.mat = dark
		b.slab(-0.62, 0.62, [2]float64{0.86, 0.1}, [2]float64{1.12, -0.02}, [2]float64{1.12, -0.1}, [2]float64{0.86, -0.1})
		b.stripes(0, 0.119, 0.84, 1.24, 0.02, 0.07, 14)
	}

	b.both(func() {
		// Side walls, carrying the crane's rails.
		b.mat = paint
		b.taper(0.84, 0.36, 0.2, 0.34, 0.52, 1.2, 0.92, 0.98, 0)
		b.mat = armor
		b.box(0.83, 0.65, 0.17, 0.3, 0.06, 1.16)
		// Pylons at the mouth.
		b.mat = armor
		b.slab(0.65, 1.04, [2]float64{0.62, 0.1}, [2]float64{0.94, 0.1}, [2]float64{0.86, 0.6}, [2]float64{0.74, 0.86}, [2]float64{0.62, 0.86})
		if !b.some() {
			return
		}
		b.mat = paint
		b.slab(0.71, 0.98, [2]float64{0.68, 0.14}, [2]float64{0.965, 0.14}, [2]float64{0.888, 0.58}, [2]float64{0.77, 0.83}, [2]float64{0.68, 0.83})
		b.with(move(V(0.845, 0.705, 0.838)).mul(rotX(-25.3)), func() {
			b.mat = black
			b.box(0, 0, 0.0, 0.18, 0.18, 0.016)
			b.mat = glow
			for i := range 4 {
				b.box(0, -0.06+float64(i)*0.04, 0.01, 0.13, 0.017, 0.01)
			}
		})
		b.with(move(V(0.845, 0.36, 0.931)).mul(rotX(-9.9)), func() { b.stripes(0, 0, 0, 0.24, 0.05, 0.012, 6) })
		b.mat = glowBuild
		b.box(0.646, 0.46, 0.78, 0.012, 0.56, 0.024)
		b.mat = glowRed
		b.at(0.845, 0.86, 0.68, func() { b.ball(8, 0.024) })
		// Rails on the wall tops.
		b.mat = steel
		b.box(0.76, 0.69, 0.17, 0.028, 0.024, 1.14)
		b.box(0.9, 0.69, 0.17, 0.028, 0.024, 1.14)
		b.mat = hazard
		b.box(0.672, 0.655, 0.17, 0.012, 0.04, 1.1)
		// Armor on the outside.
		for i := range 3 {
			b.mat = paint
			if i == 1 {
				b.mat = paintDark
			}
			b.with(move(V(1.0, 0.36, -0.16+float64(i)*0.35)).mul(rotZ(3)), func() {
				b.slab(-0.01, 0.035, [2]float64{-0.15, -0.2}, [2]float64{0.15, -0.2}, [2]float64{0.162, -0.16}, [2]float64{0.162, 0.18}, [2]float64{0.13, 0.215}, [2]float64{-0.13, 0.215}, [2]float64{-0.162, 0.18}, [2]float64{-0.162, -0.16})
				b.mat = steel
				for _, y := range []float64{-0.15, 0.16} {
					for _, zz := range []float64{-0.12, 0.12} {
						b.with(move(V(0.035, y, zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.009) })
					}
				}
			})
		}
		// Inside: racks, lit panels, pipes.
		b.mat = dark
		b.box(0.668, 0.38, 0.2, 0.03, 0.5, 0.8)
		b.mat = glowWarm
		for i := range 3 {
			b.box(0.648, 0.55, -0.06+float64(i)*0.27, 0.012, 0.03, 0.19)
		}
		b.mat = gunmetal
		for i := range 4 {
			b.box(0.642, 0.32, -0.12+float64(i)*0.2, 0.04, 0.3, 0.03)
		}
		b.mat = copper
		b.pipe(10, 0.015, V(0.635, 0.44, -0.2), V(0.635, 0.44, 0.6))
	})

	// The machine hall across the back.
	b.both(func() {
		b.mat = paint
		b.taper(0.84, 0.62, -0.62, 0.36, 1.04, 0.62, 0.9, 0.94, 0)
		b.mat = paintDark
		b.taper(0.83, 1.22, -0.62, 0.3, 0.2, 0.52, 0.84, 0.86, 0)
		if !b.some() {
			return
		}
		for i := range 2 { // hall armor, windows between
			b.with(move(V(1.004, 0.42+0.44*float64(i), -0.62)).mul(rotZ(1.9)), func() {
				b.mat = armor
				if i == 1 {
					b.mat = paint
				}
				b.slab(-0.02, 0.028, [2]float64{-0.24, -0.17}, [2]float64{0.24, -0.17}, [2]float64{0.24, 0.12}, [2]float64{0.19, 0.17}, [2]float64{-0.24, 0.17})
			})
		}
		b.mat = glowWarm
		for i := range 4 {
			b.with(move(V(0.966, 1.22, -0.79+float64(i)*0.115)).mul(rotZ(6.8)), func() { b.box(0, 0, 0, 0.012, 0.05, 0.075) })
		}
		b.vent(0.83, 1.325, -0.68, 0.2, 0.24)
		b.stack(0.5, 1.13, -0.8, 0.085, 0.4)
		b.stack(0.29, 1.13, -0.8, 0.065, 0.3)
		if b.fine() {
			b.with(rotY(180), func() { b.ladder(0.86, 0.12, 1.1, 0.945, 0.1) })
		}
		// Rear: heat exchangers.
		b.mat = paintDark
		b.with(move(V(0.34, 0.5, -0.955)).mul(rotX(2)), func() { b.taper(0, 0, 0, 0.56, 0.62, 0.05, 0.95, 0.9, 0) })
		b.mat = black
		b.with(move(V(0.34, 0.5, -0.982)).mul(rotX(2)), func() {
			b.box(0, 0, 0, 0.44, 0.46, 0.012)
			b.mat = gunmetal
			for i := range 6 {
				b.with(move(V(0, -0.19+0.076*float64(i), -0.012)).mul(rotX(-30)), func() { b.box(0, 0, 0, 0.42, 0.045, 0.02) })
			}
		})
		b.mat = copper
		b.pipe(10, 0.02, V(0.035, 0.1, -0.965), V(0.035, 0.94, -0.955), V(0.035, 1.08, -0.9))
	})
	b.mat = paint
	b.taper(0, 0.6, -0.86, 1.36, 1.0, 0.16, 0.99, 0.8, 0.01)
	b.stripes(0, 0.99, -0.945, 1.2, 0.05, 0.02, 20)
	// Hall roof with a raised spine.
	b.mat = armor
	b.box(0, 1.1, -0.62, 1.4, 0.07, 0.6)
	b.mat = paint
	b.slab(-0.72, 0.72, [2]float64{-0.35, 1.0}, [2]float64{-0.27, 1.0}, [2]float64{-0.25, 1.08}, [2]float64{-0.32, 1.2}, [2]float64{-0.38, 1.2})
	b.taper(0, 1.18, -0.6, 0.36, 0.12, 0.44, 0.88, 0.9, 0)
	if b.some() {
		b.with(move(V(0, 1.145, -0.279)).mul(rotX(-30)), func() { b.stripes(0, 0, 0, 1.1, 0.055, 0.012, 18) })
		b.mat = glowWarm
		b.both(func() { b.box(0.28, 0.994, -0.31, 0.3, 0.012, 0.05) })
		b.both(func() {
			b.mat = glass
			b.box(0.44, 1.137, -0.52, 0.3, 0.016, 0.28)
			b.mat = armor
			for i := range 3 {
				b.box(0.44, 1.144, -0.61+float64(i)*0.09, 0.32, 0.018, 0.014)
			}
		})
		b.mat = dark // fan
		b.at(0, 1.24, -0.6, func() {
			b.lathe(26, [2]float64{0.14, 0}, [2]float64{0.14, 0.03}, [2]float64{0.12, 0.03}, [2]float64{0.12, 0.012}, [2]float64{0, 0.012})
			b.mat = gunmetal
			b.round(6, func(int) { b.with(move(V(0.06, 0.02, 0)).mul(rotX(22)), func() { b.box(0, 0, 0, 0.1, 0.005, 0.045) }) })
		})
		b.with(move(V(-0.83, 1.32, -0.5)).mul(rotY(-35)).mul(rotX(48)), func() { b.dish(0.12) })
		b.whip(0.83, 1.31, -0.5, 0.42)
		// The hall's inside: a furnace between two glowing vessels.
		b.mat = dark
		b.box(0, 0.58, -0.77, 1.3, 0.92, 0.04)
		b.both(func() { b.box(0.66, 0.58, -0.56, 0.03, 0.9, 0.42) })
		b.mat = gunmetal
		b.taper(0, 0.46, -0.7, 0.56, 0.68, 0.16, 0.9, 0.8, -0.01)
		b.mat = engineHot
		b.box(0, 0.52, -0.612, 0.36, 0.07, 0.014)
		b.box(0, 0.4, -0.605, 0.26, 0.035, 0.014)
		b.mat = dark
		for i := range 5 {
			b.box(-0.14+0.07*float64(i), 0.52, -0.604, 0.012, 0.075, 0.012)
		}
		b.both(func() {
			b.at(0.46, 0.12, -0.64, func() {
				b.mat = armor
				b.lathe(20, [2]float64{0.11, 0}, [2]float64{0.11, 0.06}, [2]float64{0.09, 0.08}, [2]float64{0.09, 0.62}, [2]float64{0.07, 0.68}, [2]float64{0, 0.7})
				b.mat = glow
				for i := range 3 {
					b.band(20, 0.09, 0.2+0.12*float64(i), 0.03, 0.004)
				}
			})
		})
	}

	// The bridge crane: it slides along the bay while it builds.
	b.group = Arm
	b.at(0, 0, 0.2, func() {
		b.both(func() {
			b.mat = dark
			b.box(0.83, 0.735, 0, 0.24, 0.07, 0.36)
			b.mat = paint
			b.loft([]mathx.Vec3{V(0.75, 0.76, -0.16), V(0.91, 0.76, -0.16), V(0.91, 0.76, 0.16), V(0.75, 0.76, 0.16)},
				[]mathx.Vec3{V(0.75, 1.06, -0.11), V(0.89, 1.06, -0.11), V(0.89, 1.06, 0.11), V(0.75, 1.06, 0.11)})
			if b.some() {
				b.mat = armor
				b.box(0.905, 0.9, 0, 0.035, 0.2, 0.16)
				b.mat = glowBuild
				b.box(0.926, 0.9, 0, 0.012, 0.13, 0.03)
				b.mat = glowRed
				b.at(0.82, 1.2, 0, func() { b.ball(8, 0.022) })
			}
		})
		// Two girders with a gap, so that it reads as a crane from above.
		for _, z := range []float64{-0.105, 0.105} {
			b.mat = hazard
			b.box(0, 1.12, z, 1.84, 0.13, 0.07)
		}
		if b.some() {
			b.mat = black
			for i := range 13 {
				b.with(move(V(-0.78+0.13*float64(i), 1.12, 0.142)).mul(rotZ(32)), func() { b.box(0, 0, 0, 0.04, 0.12, 0.008) })
			}
			b.mat = gunmetal
			for i := range 8 {
				b.box(-0.77+0.22*float64(i), 1.1, 0, 0.03, 0.05, 0.16)
			}
		}
		b.both(func() {
			for i, x := range []float64{0.16, 0.5} { // carriages, each with a builder arm
				if i == 0 && !b.some() {
					continue
				}
				b.mat = paint
				b.taper(x, 1.2, 0, 0.17, 0.07, 0.3, 0.85, 0.9, 0)
				b.mat = dark
				b.box(x, 1.05, 0, 0.13, 0.08, 0.16)
				turn := 0.0
				if i == 1 {
					turn = 180
				}
				b.with(move(V(x, 1.0, 0)).mul(rotY(turn)).mul(rotX(50)), func() { b.factoryArm(0.19, 42, 0.95) })
			}
		})
	})
	return b.finish(aoRays(lod), 0.42)
}
