package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Model is one unit at one detail level: a mesh per animation group, in the
// client's unit frame (X right, Y up, Z forward, radius 1, origin on the
// ground), posed at rest.
type Model struct {
	Groups [NumGroups]Mesh
}

// Tris is the triangle count of the whole model.
func (m *Model) Tris() int {
	n := 0
	for i := range m.Groups {
		n += m.Groups[i].Tris()
	}
	return n
}

// Materials.
var (
	paint     = Mat{Col: [3]uint8{235, 235, 235}, Team: true, Metal: 0, Rough: 0.42}
	paintDark = Mat{Col: [3]uint8{120, 122, 128}, Team: true, Metal: 0, Rough: 0.48}
	armor     = Mat{Col: [3]uint8{128, 133, 140}, Metal: 0, Rough: 0.5}
	dark      = Mat{Col: [3]uint8{66, 69, 76}, Metal: 0.15, Rough: 0.5}
	black     = Mat{Col: [3]uint8{20, 21, 24}, Metal: 0, Rough: 0.8}
	steel     = Mat{Col: [3]uint8{168, 170, 174}, Metal: 1, Rough: 0.34}
	gunmetal  = Mat{Col: [3]uint8{138, 141, 148}, Metal: 1, Rough: 0.4}
	trackMat  = Mat{Col: [3]uint8{118, 110, 100}, Metal: 0.8, Rough: 0.55}
	rubber    = Mat{Col: [3]uint8{27, 27, 29}, Metal: 0, Rough: 0.88}
	copper    = Mat{Col: [3]uint8{196, 122, 74}, Metal: 1, Rough: 0.35}
	glass     = Mat{Col: [3]uint8{14, 22, 32}, Metal: 0, Rough: 0.06}
	concrete  = Mat{Col: [3]uint8{116, 113, 107}, Metal: 0, Rough: 0.9}
	hazard    = Mat{Col: [3]uint8{226, 164, 30}, Metal: 0, Rough: 0.55}
	glow      = Mat{Col: [3]uint8{110, 230, 255}, Rough: 0.4, Emit: 6}
	glowBuild = Mat{Col: [3]uint8{255, 186, 60}, Rough: 0.4, Emit: 6}
	glowWarm  = Mat{Col: [3]uint8{255, 214, 150}, Rough: 0.4, Emit: 3.5}
	glowRed   = Mat{Col: [3]uint8{255, 60, 40}, Rough: 0.4, Emit: 5}
)

func (b *builder) finish(rays int, reach float64) *Model {
	m := &Model{Groups: b.out}
	if rays > 0 {
		var all []*Mesh
		for i := range m.Groups {
			all = append(all, &m.Groups[i])
		}
		bakeAO(all, all, rays, reach, true)
	}
	return m
}

func aoRays(lod int) int { return [NumLODs]int{40, 24, 12}[lod] }

// stadium is a point on a belt around two wheels: s in [0, 1) runs along the
// loop. It returns the (z, y) position and the outward direction.
func stadium(s, z0, z1, y, r float64) (pz, py, nz, ny float64) {
	straight, arc := z1-z0, math.Pi*r
	d := s * (2*straight + 2*arc)
	switch {
	case d < straight: // bottom, front to back
		return z1 - d, y - r, 0, -1
	case d < straight+arc:
		a := (d - straight) / r
		return z0 - r*math.Sin(a), y - r*math.Cos(a), -math.Sin(a), -math.Cos(a)
	case d < 2*straight+arc:
		return z0 + (d - straight - arc), y + r, 0, 1
	}
	a := (d - 2*straight - arc) / r
	return z1 + r*math.Sin(a), y + r*math.Cos(a), math.Sin(a), math.Cos(a)
}

// Tank is the light tank. The silhouette, turret pivot and gun line match the
// primitive model it stands in for, so the game's animation rig still fits.
func Tank(lod int) *Model {
	b := newBuilder(lod, 0.012)
	b.maxLen = 0.13

	// ---- running gear
	b.group = Base
	b.both(func() {
		const x, w = 0.62, 0.27
		const z0, z1, cy, r = -0.72, 0.74, 0.215, 0.19
		if lod == LOD2 {
			b.mat = trackMat
			b.slab(x-w/2, x+w/2, [2]float64{-0.72, 0}, [2]float64{0.74, 0}, [2]float64{0.95, 0.22}, [2]float64{0.74, 0.42}, [2]float64{-0.72, 0.42}, [2]float64{-0.93, 0.22})
			return
		}
		// Belt core, then a plate, two shoes and a guide horn per link.
		b.mat = black
		n := 44
		if lod == LOD1 {
			n = 26
		}
		for i := range n {
			pz, py, nz, ny := stadium((float64(i)+0.5)/float64(n), z0, z1, cy, r)
			t := Xf{X: V(1, 0, 0), Y: V(0, ny, nz), Z: V(0, -nz, ny), T: V(x, py, pz)}
			l := (2*(z1-z0) + 2*math.Pi*r) / float64(n)
			b.with(t, func() {
				old := b.maxLen
				b.maxLen = 1
				b.mat = trackMat
				b.box(0, 0, 0, w, 0.03, l*0.86)
				if lod == LOD0 {
					b.mat = rubber
					b.box(-w*0.25, 0.022, 0, w*0.4, 0.026, l*0.5)
					b.box(w*0.25, 0.022, 0, w*0.4, 0.026, l*0.5)
					b.mat = steel
					b.box(0, -0.03, 0, 0.03, 0.045, l*0.3)
					b.box(w*0.5, 0, 0, 0.018, 0.024, l*0.4)
				}
				b.maxLen = old
			})
		}
		wheel := func(z, y, r float64, sprocket bool) {
			b.with(move(V(x-w*0.36, y, z)).mul(rotZ(-90)), func() {
				b.mat = rubber
				b.lathe(22, [2]float64{0, 0.02}, [2]float64{r * 0.8, 0.02}, [2]float64{r, 0.02}, [2]float64{r, w * 0.7}, [2]float64{r * 0.8, w * 0.7})
				b.mat = dark
				b.lathe(22, [2]float64{r * 0.8, w * 0.7}, [2]float64{r * 0.74, w * 0.62}, [2]float64{r * 0.42, w * 0.56}, [2]float64{r * 0.36, w * 0.76}, [2]float64{r * 0.2, w * 0.8}, [2]float64{0, w * 0.8})
				b.mat = steel
				for i := range 6 {
					a := float64(i) * math.Pi / 3
					b.bolt(r*0.57*math.Cos(a), w*0.585, r*0.57*math.Sin(a), r*0.07)
				}
				if sprocket && lod == LOD0 {
					b.mat = gunmetal
					for i := range 12 {
						b.with(rotY(float64(i)*30), func() { b.box(r*1.04, w*0.36, 0, r*0.2, w*0.12, r*0.16) })
					}
				}
			})
		}
		for i := range 5 {
			wheel(-0.56+float64(i)*0.285, 0.155, 0.135, false)
		}
		wheel(z1, cy, 0.15, true)
		wheel(z0, cy, 0.15, true)
		if lod == LOD0 {
			b.mat = gunmetal
			for i := range 5 { // swing arms
				z := -0.56 + float64(i)*0.285
				b.rod(8, 0.022, V(0.47, 0.25, z-0.09), V(0.47, 0.155, z))
			}
		}
	})

	// ---- hull
	b.group = Body
	b.mat = dark
	b.slab(-0.46, 0.46, [2]float64{-0.86, 0.2}, [2]float64{0.66, 0.16}, [2]float64{0.95, 0.36}, [2]float64{0.9, 0.44}, [2]float64{-0.93, 0.44})
	// Fenders over the tracks.
	b.mat = armor
	b.both(func() {
		b.slab(0.45, 0.79, [2]float64{-0.88, 0.43}, [2]float64{0.8, 0.43}, [2]float64{0.8, 0.47}, [2]float64{-0.88, 0.47})
		b.slab(0.47, 0.78, [2]float64{0.8, 0.43}, [2]float64{1.0, 0.32}, [2]float64{1.015, 0.35}, [2]float64{0.8, 0.47})
		b.slab(0.47, 0.78, [2]float64{-0.88, 0.43}, [2]float64{-1.0, 0.33}, [2]float64{-1.015, 0.36}, [2]float64{-0.88, 0.47})
	})
	// Upper hull: a low wedge.
	b.mat = paint
	b.slab(-0.6, 0.6, [2]float64{-0.9, 0.45}, [2]float64{0.93, 0.45}, [2]float64{0.5, 0.635}, [2]float64{-0.62, 0.655}, [2]float64{-0.9, 0.6})
	if lod < LOD2 {
		// Glacis plate in two halves, with a gap that shows the hull beneath.
		slope := math.Atan2(0.185, 0.43) * 180 / math.Pi
		b.both(func() {
			b.with(move(V(0.285, 0.557, 0.735)).mul(rotX(slope)), func() {
				b.mat = paint
				b.taper(0, 0.012, 0, 0.5, 0.04, 0.4, 0.94, 0.92, 0)
				b.mat = steel
				for _, x := range []float64{-0.2, 0.2} {
					for _, z := range []float64{-0.15, 0.15} {
						b.bolt(x, 0.032, z, 0.014)
					}
				}
			})
			// Side skirts: four overlapping plates.
			for i := range 4 {
				z := -0.63 + float64(i)*0.42
				b.mat = paint
				if i%2 == 1 {
					b.mat = paintDark
				}
				b.with(move(V(0.8, 0.355, z)).mul(rotZ(4)), func() {
					b.slab(0, 0.035, [2]float64{-0.2, -0.13}, [2]float64{0.17, -0.13}, [2]float64{0.2, -0.09}, [2]float64{0.2, 0.12}, [2]float64{-0.2, 0.12})
					b.mat = steel
					for _, zz := range []float64{-0.15, 0.15} {
						b.with(move(V(0.034, 0.08, zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.014) })
					}
				})
			}
			// Headlights in a guard.
			b.mat = dark
			b.box(0.62, 0.5, 0.78, 0.15, 0.09, 0.1)
			b.mat = glowWarm
			b.with(move(V(0.62, 0.505, 0.828)).mul(rotX(90)), func() { b.disc(14, 0.032, 0.012) })
			b.mat = glowRed
			b.box(0.66, 0.52, -0.895, 0.1, 0.03, 0.02)
			// Tow hooks.
			b.mat = steel
			b.pipe(8, 0.016, V(0.3, 0.32, 0.9), V(0.3, 0.3, 0.99), V(0.38, 0.3, 0.99), V(0.38, 0.32, 0.9))
			// Exhausts.
			b.mat = gunmetal
			b.with(move(V(0.52, 0.56, -0.8)).mul(rotX(-100)), func() {
				b.lathe(14, [2]float64{0, 0}, [2]float64{0.05, 0}, [2]float64{0.05, 0.16}, [2]float64{0.038, 0.16}, [2]float64{0.036, 0.06}, [2]float64{0, 0.06})
			})
			// Stowage bins on the fenders.
			b.mat = armor
			b.taper(0.7, 0.525, -0.38, 0.15, 0.1, 0.36, 0.95, 0.97, 0)
			b.mat = dark
			b.box(0.7, 0.522, -0.38, 0.158, 0.02, 0.33)
			b.mat = armor
			b.taper(0.7, 0.515, 0.12, 0.14, 0.08, 0.3, 0.95, 0.97, 0)
		})
		// Engine deck.
		b.mat = dark
		b.box(0, 0.655, -0.7, 0.86, 0.02, 0.3)
		b.mat = black
		b.box(0, 0.662, -0.7, 0.8, 0.014, 0.26)
		b.mat = gunmetal
		if lod == LOD0 {
			for i := range 11 {
				b.with(move(V(0, 0.672, -0.815+float64(i)*0.023)).mul(rotX(35)), func() { b.box(0, 0, 0, 0.78, 0.006, 0.02) })
			}
		}
		b.mat = armor
		b.box(0, 0.67, -0.7, 0.05, 0.03, 0.3)
		// Driver's hatch and periscopes.
		b.mat = armor
		b.at(0, 0.63, 0.42, func() {
			b.lathe(24, [2]float64{0.15, 0}, [2]float64{0.15, 0.03}, [2]float64{0.13, 0.045}, [2]float64{0, 0.05})
		})
		b.mat = glass
		for i := range 3 {
			b.with(rotY(float64(i-1)*28), func() { b.box(0, 0.662, 0.585, 0.07, 0.028, 0.03) })
		}
	}

	// ---- turret
	b.group = Turret
	b.mat = gunmetal
	b.at(0, 0.62, -0.13, func() {
		b.lathe(30, [2]float64{0.4, 0}, [2]float64{0.4, 0.03}, [2]float64{0.36, 0.05}, [2]float64{0.36, 0.06}, [2]float64{0, 0.06})
	})
	b.mat = paint
	b.plan(0.675, 0.82, 1.0, 0, -0.15, [2]float64{-0.2, 0.34}, [2]float64{0.2, 0.34}, [2]float64{0.42, 0.06}, [2]float64{0.42, -0.36}, [2]float64{0.3, -0.62}, [2]float64{-0.3, -0.62}, [2]float64{-0.42, -0.36}, [2]float64{-0.42, 0.06})
	b.plan(0.82, 0.955, 0.8, 0, -0.17, [2]float64{-0.2, 0.34}, [2]float64{0.2, 0.34}, [2]float64{0.42, 0.06}, [2]float64{0.42, -0.36}, [2]float64{0.3, -0.62}, [2]float64{-0.3, -0.62}, [2]float64{-0.42, -0.36}, [2]float64{-0.42, 0.06})
	if lod < LOD2 {
		b.both(func() {
			// Cheek armor: an angled block standing off the turret front.
			b.mat = paint
			b.plan(0.67, 0.9, 0.93, 0.32, 0.2, [2]float64{0.17, 0.41}, [2]float64{0.25, 0.42}, [2]float64{0.49, 0.1}, [2]float64{0.49, -0.02}, [2]float64{0.43, -0.02})
			b.mat = steel
			b.bolt(0.3, 0.898, 0.24, 0.013)
			b.bolt(0.42, 0.898, 0.08, 0.013)
			// Side plate with a team stripe.
			b.mat = armor
			b.slab(0.425, 0.455, [2]float64{-0.34, 0.69}, [2]float64{-0.06, 0.69}, [2]float64{-0.06, 0.83}, [2]float64{-0.31, 0.83})
			b.mat = glow
			b.box(0.457, 0.79, -0.19, 0.008, 0.016, 0.2)
			// Smoke dischargers.
			b.mat = dark
			for i := range 3 {
				b.with(move(V(0.4, 0.86, -0.12-float64(i)*0.075)).mul(rotZ(-50)).mul(rotX(25)), func() {
					b.lathe(12, [2]float64{0, 0}, [2]float64{0.028, 0}, [2]float64{0.028, 0.11}, [2]float64{0.02, 0.11}, [2]float64{0.02, 0.05}, [2]float64{0, 0.05})
				})
			}
			// Bustle rack.
			b.mat = gunmetal
			b.pipe(8, 0.012, V(0.27, 0.71, -0.62), V(0.27, 0.71, -0.79), V(0, 0.71, -0.79))
			b.pipe(8, 0.012, V(0.27, 0.85, -0.6), V(0.27, 0.85, -0.79), V(0, 0.85, -0.79))
			b.rod(8, 0.01, V(0.27, 0.71, -0.79), V(0.27, 0.85, -0.79))
			b.rod(8, 0.01, V(0.09, 0.71, -0.79), V(0.09, 0.85, -0.79))
		})
		b.mat = armor
		b.taper(-0.12, 0.765, -0.705, 0.22, 0.12, 0.13, 0.96, 0.94, 0)
		b.mat = paintDark
		b.with(move(V(0.13, 0.755, -0.705)).mul(rotZ(90)), func() { b.disc(14, 0.052, 0.2); b.at(0, -0.02, 0, func() {}) })
		// Commander's cupola.
		b.at(0.15, 0.95, -0.24, func() {
			b.mat = armor
			b.lathe(26, [2]float64{0.15, 0}, [2]float64{0.15, 0.05}, [2]float64{0.125, 0.07}, [2]float64{0.125, 0.085}, [2]float64{0.09, 0.105}, [2]float64{0, 0.11})
			b.mat = glass
			for i := range 8 {
				b.with(rotY(float64(i)*45), func() { b.box(0, 0.028, 0.148, 0.055, 0.026, 0.02) })
			}
			b.mat = steel
			b.pipe(8, 0.009, V(-0.04, 0.105, -0.03), V(-0.04, 0.135, -0.03), V(0.04, 0.135, -0.03), V(0.04, 0.105, -0.03))
		})
		// Gunner's sight.
		b.mat = dark
		b.taper(-0.17, 1.0, -0.02, 0.13, 0.1, 0.16, 0.85, 0.85, -0.01)
		b.mat = glass
		b.box(-0.17, 1.0, 0.062, 0.08, 0.05, 0.012)
		b.mat = glow
		b.box(-0.17, 0.965, 0.068, 0.07, 0.008, 0.01)
		// Roof hatch and vents.
		b.mat = armor
		b.box(-0.16, 0.958, -0.3, 0.19, 0.02, 0.17)
		b.mat = steel
		b.bolt(-0.09, 0.966, -0.235, 0.011)
		b.bolt(-0.23, 0.966, -0.235, 0.011)
		b.bolt(-0.09, 0.966, -0.365, 0.011)
		b.bolt(-0.23, 0.966, -0.365, 0.011)
		b.mat = dark
		for i := range 4 {
			b.box(0.0, 0.957, -0.4-float64(i)*0.03, 0.2, 0.014, 0.014)
		}
		// Antennas.
		b.mat = black
		b.rod(6, 0.012, V(-0.28, 0.93, -0.46), V(-0.28, 1.0, -0.47))
		b.rod(5, 0.005, V(-0.28, 1.0, -0.47), V(-0.3, 1.5, -0.62))
		b.rod(6, 0.01, V(0.28, 0.93, -0.46), V(0.28, 0.98, -0.465))
		b.rod(5, 0.004, V(0.28, 0.98, -0.465), V(0.3, 1.3, -0.54))
	}

	// ---- gun
	b.group = Barrel
	b.mat = paintDark
	b.taper(0, 0.8, 0.36, 0.3, 0.2, 0.18, 0.86, 0.8, 0)
	b.with(move(V(0, 0.8, 0.4)).mul(rotX(90)), func() {
		b.mat = gunmetal
		if lod == LOD2 {
			b.lathe(24, [2]float64{0.075, 0}, [2]float64{0.055, 0.4}, [2]float64{0.05, 0.86}, [2]float64{0.07, 0.86}, [2]float64{0.07, 1.0}, [2]float64{0, 1.0})
			return
		}
		b.lathe(24,
			[2]float64{0.1, 0}, [2]float64{0.1, 0.1}, [2]float64{0.075, 0.13}, [2]float64{0.066, 0.34},
			[2]float64{0.082, 0.36}, [2]float64{0.082, 0.52}, [2]float64{0.064, 0.54}, [2]float64{0.052, 0.86},
			[2]float64{0.052, 0.88})
		// Muzzle brake: two slotted chambers and a dark bore.
		b.mat = dark
		b.lathe(24, [2]float64{0.052, 0.86}, [2]float64{0.078, 0.875}, [2]float64{0.078, 0.915}, [2]float64{0.055, 0.92},
			[2]float64{0.055, 0.945}, [2]float64{0.078, 0.95}, [2]float64{0.078, 0.985}, [2]float64{0.055, 0.99},
			[2]float64{0.055, 1.01}, [2]float64{0.074, 1.015}, [2]float64{0.07, 1.05}, [2]float64{0.04, 1.05})
		b.mat = black
		b.lathe(24, [2]float64{0.04, 1.05}, [2]float64{0.036, 0.95}, [2]float64{0, 0.95})
		// Coil rings near the breech glow in the team's energy color.
		b.mat = copper
		for i := range 3 {
			b.at(0, 0.165+float64(i)*0.055, 0, func() {
				b.lathe(24, [2]float64{0.07, 0}, [2]float64{0.084, 0.004}, [2]float64{0.084, 0.024}, [2]float64{0.07, 0.028})
			})
		}
		b.mat = glow
		for i := range 2 {
			b.at(0, 0.197+float64(i)*0.055, 0, func() {
				b.lathe(24, [2]float64{0.07, 0}, [2]float64{0.0765, 0.002}, [2]float64{0.0765, 0.014}, [2]float64{0.07, 0.016})
			})
		}
	})
	if lod < LOD2 { // coaxial gun
		b.mat = black
		b.with(move(V(0.1, 0.83, 0.42)).mul(rotX(90)), func() { b.disc(8, 0.014, 0.16) })
	}
	return b.finish(aoRays(lod), 0.55)
}

// Factory is the vehicle factory: a walled assembly bay open at the front,
// with a gantry and three builder arms on the roof.
func Factory(lod int) *Model {
	b := newBuilder(lod, 0.0085)
	b.maxLen = 0.15
	b.wear = 0.016
	b.group = Body
	fine := lod == LOD0
	some := lod < LOD2

	// Foundation: a deep plinth, so it sits on sloping ground.
	b.mat = concrete
	b.taper(0, -0.06, 0, 2.16, 0.24, 1.86, 0.97, 0.97, 0)
	b.mat = dark
	b.box(0, 0.085, 0, 1.98, 0.05, 1.7)
	b.mat = armor
	b.box(0, 0.115, 0.1, 1.24, 0.02, 1.42) // bay floor
	if some {
		b.mat = black
		for i := range 7 {
			b.box(0, 0.122, -0.45+float64(i)*0.19, 1.16, 0.012, 0.012)
		}
		b.both(func() {
			b.mat = steel // guide rails for the tracks
			b.box(0.24, 0.128, 0.12, 0.03, 0.022, 1.36)
			b.box(0.44, 0.128, 0.12, 0.03, 0.022, 1.36)
			b.mat = glowBuild
			b.box(0.58, 0.13, 0.12, 0.016, 0.014, 1.3)
		})
		// Ramp and hazard stripes along the lip.
		b.mat = dark
		b.slab(-0.6, 0.6, [2]float64{0.84, 0.1}, [2]float64{1.1, -0.02}, [2]float64{1.1, -0.1}, [2]float64{0.84, -0.1})
		for i := range 12 {
			b.mat = hazard
			if i%2 == 1 {
				b.mat = black
			}
			x := -0.605 + float64(i)*0.11
			b.box(x, 0.117, 0.8, 0.105, 0.02, 0.07)
		}
	}

	// Side blocks: stacked modules, stepped so the outline is not one box.
	b.both(func() {
		b.mat = paint
		b.taper(0.82, 0.38, -0.12, 0.3, 0.56, 1.36, 0.9, 0.97, 0)
		b.mat = paintDark
		b.taper(0.8, 0.79, -0.18, 0.26, 0.28, 1.14, 0.84, 0.94, 0)
		if !some {
			return
		}
		// Outer armor plates with gaps between them.
		for i := range 4 {
			z := -0.66 + float64(i)*0.36
			b.mat = paint
			if i == 1 {
				b.mat = armor
			}
			b.with(move(V(0.965, 0.38, z)).mul(rotZ(3)), func() {
				b.slab(0, 0.03, [2]float64{-0.15, -0.22}, [2]float64{0.15, -0.22}, [2]float64{0.165, -0.18}, [2]float64{0.165, 0.2}, [2]float64{0.13, 0.235}, [2]float64{-0.13, 0.235}, [2]float64{-0.165, 0.2}, [2]float64{-0.165, -0.18})
				b.mat = steel
				for _, y := range []float64{-0.17, 0.18} {
					for _, zz := range []float64{-0.12, 0.12} {
						b.with(move(V(0.03, y, zz)).mul(rotZ(-90)), func() { b.bolt(0, 0, 0, 0.009) })
					}
				}
			})
		}
		// Buttress at the bay mouth.
		b.mat = armor
		b.slab(0.63, 0.99, [2]float64{0.5, 0.1}, [2]float64{0.8, 0.1}, [2]float64{0.72, 0.62}, [2]float64{0.56, 0.98}, [2]float64{0.5, 0.98})
		b.mat = paint
		b.slab(0.7, 0.92, [2]float64{0.55, 0.14}, [2]float64{0.825, 0.14}, [2]float64{0.75, 0.58}, [2]float64{0.6, 0.9}, [2]float64{0.55, 0.9})
		b.with(move(V(0.81, 0.74, 0.69)).mul(rotX(-26)), func() { // status lights in a dark frame
			b.mat = black
			b.box(0, 0, 0.004, 0.15, 0.17, 0.014)
			b.mat = glow
			for i := range 4 {
				b.box(0, -0.057+float64(i)*0.038, 0.012, 0.11, 0.016, 0.01)
			}
		})
		b.mat = glowBuild // bay mouth strips
		b.box(0.634, 0.5, 0.66, 0.012, 0.62, 0.022)
		// Interior: lit panels, tool racks, pipes.
		b.mat = dark
		b.box(0.655, 0.5, -0.12, 0.03, 0.72, 1.1)
		b.mat = glowWarm
		for i := range 3 {
			b.box(0.632, 0.72, -0.52+float64(i)*0.38, 0.012, 0.03, 0.26)
		}
		b.mat = gunmetal
		for i := range 4 {
			b.box(0.625, 0.4, -0.55+float64(i)*0.27, 0.05, 0.34, 0.035)
		}
		b.mat = copper
		b.pipe(10, 0.014, V(0.615, 0.2, -0.66), V(0.615, 0.6, -0.66), V(0.615, 0.6, 0.4))
		b.mat = steel
		b.pipe(10, 0.01, V(0.605, 0.2, -0.62), V(0.605, 0.56, -0.62), V(0.605, 0.56, 0.4))
		// Roof edge: vents, tanks and pipes.
		b.mat = dark
		b.box(0.8, 0.945, -0.5, 0.2, 0.05, 0.4)
		if fine {
			b.mat = gunmetal
			for i := range 11 {
				b.with(move(V(0.8, 0.972, -0.67+float64(i)*0.034)).mul(rotX(30)), func() { b.box(0, 0, 0, 0.17, 0.005, 0.028) })
			}
		}
		b.mat = armor
		b.with(move(V(0.8, 0.985, -0.18)).mul(rotX(90)), func() {
			b.lathe(20, [2]float64{0, 0}, [2]float64{0.055, 0.015}, [2]float64{0.075, 0.045}, [2]float64{0.075, 0.3}, [2]float64{0.055, 0.33}, [2]float64{0, 0.345})
			b.mat = hazard
			b.at(0, 0.16, 0, func() {
				b.lathe(20, [2]float64{0.075, 0}, [2]float64{0.079, 0.001}, [2]float64{0.079, 0.03}, [2]float64{0.075, 0.031})
			})
		})
		b.mat = copper
		b.pipe(10, 0.013, V(0.8, 0.985, 0.17), V(0.8, 0.985, 0.24), V(0.7, 0.985, 0.24), V(0.7, 0.94, 0.24))
		// Small windows on the upper module.
		b.mat = glowWarm
		for i := range 5 {
			b.with(move(V(0.913, 0.8, -0.58+float64(i)*0.16)).mul(rotZ(8.5)), func() { b.box(0, 0, 0, 0.012, 0.035, 0.085) })
		}
		// Ladder on the back corner.
		if fine {
			b.mat = hazard
			for _, x := range []float64{0.74, 0.84} {
				b.rod(6, 0.007, V(x, 0.1, -0.86), V(x, 0.98, -0.86))
			}
			for i := range 13 {
				y := 0.16 + float64(i)*0.065
				b.rod(5, 0.005, V(0.74, y, -0.86), V(0.84, y, -0.86))
			}
		}
	})

	// Back wall with the machine block that feeds the bay.
	b.mat = paint
	b.taper(0, 0.47, -0.74, 1.36, 0.74, 0.16, 0.98, 0.8, 0.01)
	if some {
		b.mat = dark
		b.box(0, 0.45, -0.64, 1.2, 0.62, 0.05)
		b.mat = gunmetal
		b.taper(0, 0.36, -0.58, 0.5, 0.5, 0.12, 0.9, 0.8, -0.01)
		b.mat = glowBuild
		b.box(0, 0.42, -0.517, 0.3, 0.05, 0.012)
		b.box(0, 0.33, -0.512, 0.22, 0.03, 0.012)
		b.both(func() {
			b.mat = armor
			b.with(move(V(0.42, 0.12, -0.55)), func() {
				b.lathe(20, [2]float64{0.09, 0}, [2]float64{0.09, 0.05}, [2]float64{0.075, 0.06}, [2]float64{0.075, 0.42}, [2]float64{0.06, 0.46}, [2]float64{0, 0.48})
			})
			b.mat = glow
			b.at(0.42, 0.3, -0.55, func() {
				b.lathe(20, [2]float64{0.075, 0}, [2]float64{0.078, 0.002}, [2]float64{0.078, 0.02}, [2]float64{0.075, 0.022})
				b.at(0, 0.07, 0, func() {
					b.lathe(20, [2]float64{0.075, 0}, [2]float64{0.078, 0.002}, [2]float64{0.078, 0.02}, [2]float64{0.075, 0.022})
				})
			})
			// Rear armor and cooling stacks.
			b.mat = paintDark
			b.with(move(V(0.34, 0.47, -0.845)).mul(rotX(3)), func() { b.taper(0, 0, 0, 0.6, 0.6, 0.04, 0.95, 0.9, 0) })
			b.mat = gunmetal
			b.at(0.5, 0.8, -0.72, func() {
				b.lathe(22, [2]float64{0.11, 0}, [2]float64{0.11, 0.06}, [2]float64{0.085, 0.09}, [2]float64{0.085, 0.38}, [2]float64{0.1, 0.4}, [2]float64{0.1, 0.45}, [2]float64{0.075, 0.45}, [2]float64{0.07, 0.3}, [2]float64{0, 0.3})
				b.mat = glowBuild
				b.at(0, 0.31, 0, func() { b.disc(18, 0.066, 0.01) })
				b.mat = hazard
				b.at(0, 0.24, 0, func() {
					b.lathe(22, [2]float64{0.085, 0}, [2]float64{0.0895, 0.002}, [2]float64{0.0895, 0.05}, [2]float64{0.085, 0.052})
				})
			})
		})
	}

	// Roof: a deck with a raised spine and skylights, stopping short of the
	// front so the bay can be seen from above.
	b.mat = armor
	b.box(0, 0.92, -0.32, 1.42, 0.07, 0.78)
	b.mat = paint
	b.taper(0, 0.985, -0.36, 0.62, 0.08, 0.62, 0.9, 0.92, 0)
	if some {
		b.both(func() {
			b.mat = glass
			b.box(0.49, 0.957, -0.34, 0.26, 0.016, 0.5)
			b.mat = armor
			for i := range 4 {
				b.box(0.49, 0.964, -0.54+float64(i)*0.135, 0.28, 0.018, 0.016)
			}
		})
		b.mat = paintDark
		b.box(0, 1.035, -0.44, 0.34, 0.03, 0.34)
		b.mat = dark
		b.at(0, 1.05, -0.44, func() {
			b.lathe(26, [2]float64{0.14, 0}, [2]float64{0.14, 0.03}, [2]float64{0.12, 0.03}, [2]float64{0.12, 0.012}, [2]float64{0, 0.012})
			b.mat = gunmetal
			for i := range 6 {
				b.with(rotY(float64(i)*60), func() {
					b.with(move(V(0.06, 0.02, 0)).mul(rotX(22)), func() { b.box(0, 0, 0, 0.1, 0.005, 0.045) })
				})
			}
		})
	}
	// Gantry beam across the mouth.
	b.mat = paint
	b.box(0, 0.965, 0.2, 1.7, 0.11, 0.2)
	if some {
		b.mat = dark
		b.box(0, 0.905, 0.2, 1.3, 0.03, 0.12)
		b.mat = hazard
		b.box(0, 0.965, 0.303, 0.9, 0.045, 0.012)
		b.mat = black
		for i := range 9 {
			b.with(move(V(-0.4+float64(i)*0.1, 0.965, 0.305)).mul(rotZ(30)), func() { b.box(0, 0, 0, 0.03, 0.05, 0.012) })
		}
		b.mat = glowWarm // work lights under the beam
		for i := range 5 {
			b.box(-0.48+float64(i)*0.24, 0.888, 0.2, 0.1, 0.012, 0.05)
		}
		// Mast, dish and warning lights.
		b.mat = gunmetal
		b.rod(8, 0.012, V(-0.2, 1.02, -0.62), V(-0.2, 1.5, -0.62))
		b.rod(6, 0.007, V(-0.26, 1.3, -0.62), V(-0.14, 1.3, -0.62))
		b.rod(6, 0.007, V(-0.24, 1.4, -0.62), V(-0.16, 1.4, -0.62))
		b.mat = glowRed
		b.at(-0.2, 1.505, -0.62, func() { b.ball(10, 0.018) })
		b.mat = armor
		b.with(move(V(0.22, 1.08, -0.62)).mul(rotY(35)).mul(rotX(50)), func() {
			b.lathe(24, [2]float64{0.01, 0}, [2]float64{0.06, 0.012}, [2]float64{0.12, 0.05}, [2]float64{0.115, 0.055}, [2]float64{0.055, 0.02}, [2]float64{0, 0.014})
			b.mat = gunmetal
			b.rod(6, 0.006, V(0, 0.01, 0), V(0, 0.09, 0))
		})
	}

	// Builder arms: they nod about the gantry (the rig's pivot is y 1.0, z 0.2).
	b.group = Arm
	arm := func(x float64) {
		b.at(x, 1.0, 0.2, func() {
			b.mat = dark
			b.with(move(V(-0.075, 0, 0)).mul(rotZ(-90)), func() { b.disc(18, 0.062, 0.15) })
			b.mat = steel
			b.with(move(V(-0.084, 0, 0)).mul(rotZ(-90)), func() { b.disc(14, 0.03, 0.168) })
			b.with(rotX(-45), func() { // forward and up
				b.mat = hazard
				b.taper(0, 0, 0.17, 0.09, 0.085, 0.3, 0.8, 0.95, 0)
				if some {
					b.mat = steel
					b.rod(10, 0.013, V(0, 0.062, 0.02), V(0, 0.062, 0.27))
					b.mat = dark
					b.rod(10, 0.02, V(0, 0.062, 0.02), V(0, 0.062, 0.14))
					b.mat = black
					b.pipe(8, 0.009, V(0.05, 0.02, 0.03), V(0.062, 0.03, 0.18), V(0.05, 0.02, 0.33))
				}
				b.mat = dark
				b.with(move(V(-0.055, 0, 0.35)).mul(rotZ(-90)), func() { b.disc(16, 0.05, 0.11) })
				b.with(move(V(0, 0, 0.35)).mul(rotX(72)), func() { // forearm, down into the bay
					b.mat = hazard
					b.taper(0, 0, 0.13, 0.065, 0.06, 0.24, 0.85, 0.9, 0)
					b.with(move(V(0, 0, 0.24)).mul(rotX(90)), func() {
						b.mat = gunmetal
						b.lathe(16, [2]float64{0.032, 0}, [2]float64{0.042, 0.01}, [2]float64{0.042, 0.05}, [2]float64{0.022, 0.1}, [2]float64{0, 0.1})
						b.mat = glowBuild
						b.at(0, 0.098, 0, func() { b.ball(12, 0.026) })
						b.at(0, 0.02, 0, func() {
							b.lathe(16, [2]float64{0.042, 0}, [2]float64{0.0455, 0.002}, [2]float64{0.0455, 0.014}, [2]float64{0.042, 0.016})
						})
					})
				})
			})
		})
	}
	arm(0)
	arm(0.5)
	arm(-0.5)
	return b.finish(aoRays(lod), 0.42)
}

// FactoryNozzles are the tips of the builder arms at rest, where the build
// beams start.
func FactoryNozzles() []mathx.Vec3 {
	var out []mathx.Vec3
	for _, x := range []float64{0, 0.5, -0.5} {
		t := move(V(x, 1.0, 0.2)).mul(rotX(-45)).mul(move(V(0, 0, 0.35))).mul(rotX(72)).mul(move(V(0, 0, 0.24)))
		out = append(out, t.at(V(0, 0, 0.12)))
	}
	return out
}

// Rock is a boulder: a sphere pushed about by noise and flattened into facets.
func Rock(seed int, lod int) *Mesh {
	n := []int{5, 3, 2}[lod]
	m := &Mesh{}
	s := float64(seed) * 17.31
	r := func(d mathx.Vec3) float64 {
		k := 1.0
		// Cutting planes give flat, broken faces.
		for i := range 9 {
			a, z := float64(i)*2.4+s, math.Sin(float64(i)*1.7+s)*0.9
			q := math.Sqrt(1 - z*z)
			p := V(q*math.Cos(a), z, q*math.Sin(a))
			if c := d.Dot(p); c > 0.02 {
				k = math.Min(k, (0.72+0.2*math.Sin(float64(i)*5.1+s))/c)
			}
		}
		return k * (1 + 0.07*Fbm(d.Scale(2.3).Add(V(s, 0, 0)), 4))
	}
	idx := map[[3]int32]uint32{}
	add := func(d mathx.Vec3) uint32 {
		d = d.Norm()
		k := [3]int32{int32(math.Round(d.X * 1e5)), int32(math.Round(d.Y * 1e5)), int32(math.Round(d.Z * 1e5))}
		if i, ok := idx[k]; ok {
			return i
		}
		p := d.Scale(r(d))
		p.Y = p.Y*0.72 + 0.32
		m.V = append(m.V, Vert{P: p, AO: 1, Mat: Mat{Col: [3]uint8{128, 122, 114}, Rough: 0.85}})
		idx[k] = uint32(len(m.V) - 1)
		return idx[k]
	}
	oct := [][3]mathx.Vec3{}
	for _, x := range []float64{-1, 1} {
		for _, y := range []float64{-1, 1} {
			for _, z := range []float64{-1, 1} {
				t := [3]mathx.Vec3{V(x, 0, 0), V(0, y, 0), V(0, 0, z)}
				if x*y*z < 0 {
					t[1], t[2] = t[2], t[1]
				}
				oct = append(oct, t)
			}
		}
	}
	k := 1 << (n - 1)
	for _, t := range oct {
		p := func(i, j int) mathx.Vec3 {
			a, b := float64(i)/float64(k), float64(j)/float64(k)
			return t[0].Scale(1 - a - b).Add(t[1].Scale(a)).Add(t[2].Scale(b))
		}
		for i := range k {
			for j := 0; i+j < k; j++ {
				m.I = append(m.I, add(p(i, j)), add(p(i+1, j)), add(p(i, j+1)))
				if i+j+1 < k {
					m.I = append(m.I, add(p(i+1, j)), add(p(i+1, j+1)), add(p(i, j+1)))
				}
			}
		}
	}
	for i := 0; i < len(m.I); i += 3 {
		a, b, c := &m.V[m.I[i]], &m.V[m.I[i+1]], &m.V[m.I[i+2]]
		f := b.P.Sub(a.P).Cross(c.P.Sub(a.P))
		if f.Dot(a.P.Add(b.P).Add(c.P).Sub(V(0, 0.96, 0))) < 0 {
			m.I[i+1], m.I[i+2] = m.I[i+2], m.I[i+1]
			f = f.Scale(-1)
		}
		a.N, b.N, c.N = a.N.Add(f), b.N.Add(f), c.N.Add(f)
	}
	for i := range m.V {
		m.V[i].N = m.V[i].N.Norm()
	}
	if lod < LOD2 {
		bakeAO([]*Mesh{m}, []*Mesh{m}, 24, 0.8, true)
	}
	return m
}

// Tuft is a clump of grass blades, about one unit tall. Mat.Emit is unused;
// AO runs dark at the root and light at the tip, and Edge is the sway weight.
func Tuft(seed, blades int) *Mesh {
	m := &Mesh{}
	h := func(i int) float64 { return Hash3(int32(seed*131+i), 7, 3) }
	for i := range blades {
		a := h(i*5) * 2 * math.Pi
		r := 0.55 * math.Sqrt(h(i*5+1))
		base := V(r*math.Cos(a), -0.05, r*math.Sin(a))
		dirA := a + (h(i*5+2)-0.5)*2.4
		lean := V(math.Cos(dirA), 0, math.Sin(dirA)).Scale(0.18 + 0.42*h(i*5+3))
		tall := 0.55 + 0.6*h(i*5+4)
		side := V(-math.Sin(dirA), 0, math.Cos(dirA)).Scale(0.034 + 0.02*h(i*5+3))
		mat := Mat{Col: [3]uint8{uint8(70 + 50*h(i*5+2)), uint8(112 + 46*h(i*5+4)), uint8(38 + 18*h(i*5+1))}, Rough: 0.7}
		up := V(0, 1, 0)
		pt := func(t float64) mathx.Vec3 {
			return base.Add(up.Scale(tall * t)).Add(lean.Scale(t * t))
		}
		n := up.Add(lean.Scale(0.8)).Norm() // lit like the ground it stands on, not like a card
		v := func(p mathx.Vec3, t float64) uint32 {
			m.V = append(m.V, Vert{P: p, N: n, Mat: mat, Edge: float32(t * t), AO: float32(0.35 + 0.65*t)})
			return uint32(len(m.V) - 1)
		}
		a0, b0 := v(pt(0).Sub(side), 0), v(pt(0).Add(side), 0)
		a1, b1 := v(pt(0.5).Sub(side.Scale(0.8)), 0.5), v(pt(0.5).Add(side.Scale(0.8)), 0.5)
		c := v(pt(1), 1)
		m.I = append(m.I, a0, b0, b1, a0, b1, a1, a1, b1, c)
	}
	return m
}
