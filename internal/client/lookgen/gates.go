package lookgen

// The teleporter's opening, in model units: the client hangs its light there.
const (
	GateY = 0.66 // height of its middle
	GateR = 0.79
)

// onRing runs f at deg degrees from the top of the gate, clockwise: X along
// the ring, Y outward, the origin at the ring's middle.
func (b *builder) onRing(deg float64, f func()) {
	b.with(move(V(0, GateY, 0)).mul(rotZ(-deg)), f)
}

// arch is a piece of the ring between r0 and r1, deg0 to deg1 from the top,
// w deep in the middle and k times that at its outer edge.
func (b *builder) arch(deg0, deg1, r0, r1, w, k float64) {
	half := (deg1 - deg0) / 2
	c, s := deg(half)
	b.onRing((deg0+deg1)/2, func() {
		at := func(r, z float64) [2]float64 { return [2]float64{r * s, z} }
		in, out := at(r0/c, w/2), at(r1, w/2*k)
		b.loft([]vec3{V(-in[0], r0, -in[1]), V(in[0], r0, -in[1]), V(in[0], r0, in[1]), V(-in[0], r0, in[1])},
			[]vec3{V(-out[0], r1*c, -out[1]), V(out[0], r1*c, -out[1]), V(out[0], r1*c, out[1]), V(-out[0], r1*c, out[1])})
	})
}

// Teleporter is a gate that units walk through: two curved horns of heavy
// coil blocks around a wide opening, with a flat lane running through it
// between two banks of machinery.
func Teleporter(lod int) *Model {
	b := newBuilder(lod, 0.0095)
	b.maxLen = 0.16
	b.wear = 0.018
	b.group = Body
	b.mat = concrete // low, so that units walk on the lane and not in it
	b.lathe(40, [2]float64{0, -0.22}, [2]float64{1.06, -0.22}, [2]float64{1.045, 0.01}, [2]float64{1.02, 0.025}, [2]float64{0, 0.025})
	b.mat = deck
	b.slab(-0.53, 0.53, [2]float64{-1.17, -0.2}, [2]float64{1.17, -0.2}, [2]float64{1.17, 0.005}, [2]float64{0.8, 0.045}, [2]float64{-0.8, 0.045}, [2]float64{-1.17, 0.005})
	b.both(func() { // the machine banks
		b.mat = armor
		b.plan(0, 0.17, 0.95, 0.8, 0, [2]float64{0.56, 0.72}, [2]float64{0.74, 0.7}, [2]float64{1.0, 0.36}, [2]float64{1.0, -0.36}, [2]float64{0.74, -0.7}, [2]float64{0.56, -0.72})
		b.mat = paint // buttresses that carry the horns
		x := func(pts ...[2]float64) { b.loft(pts2(pts, -0.2), pts2(pts, 0.2)) }
		x([2]float64{0.7, 0.16}, [2]float64{1.12, 0.1}, [2]float64{1.17, 0.3}, [2]float64{1.06, 0.62}, [2]float64{0.86, 0.6}, [2]float64{0.7, 0.36})
	})
	b.both(func() { // the horns, from the tips down
		b.mat = gunmetal
		n := 9
		if !b.some() {
			n = 4
		}
		for i := range n {
			d := 104 / float64(n)
			b.arch(26+d*float64(i), 26+d*float64(i+1), 0.83, 0.95, 0.17, 1)
		}
		b.mat = armor
		b.arch(28, 46, 0.82, 1.03, 0.24, 0.8)
		b.mat = paint
		b.arch(52, 74, 0.815, 1.09, 0.32, 0.72)
		b.arch(80, 104, 0.81, 1.12, 0.38, 0.76)
		b.mat = armor
		b.arch(110, 133, 0.8, 1.1, 0.44, 0.8)
		b.onRing(26, func() { // emitters, pointing at each other over the gap
			b.with(move(V(0, 0.9, 0)).mul(rotZ(90)), func() {
				b.mat = dark
				b.lathe(18, [2]float64{0.085, -0.02}, [2]float64{0.085, 0.05}, [2]float64{0.05, 0.11}, [2]float64{0.024, 0.13}, [2]float64{0, 0.13})
				b.mat = steel
				b.lathe(12, [2]float64{0.022, 0.12}, [2]float64{0.014, 0.24}, [2]float64{0, 0.24})
				b.mat = glow
				b.at(0, 0.25, 0, func() { b.ball(12, 0.032) })
				if b.some() {
					b.band(18, 0.085, 0, 0.022, 0.008)
				}
			})
		})
	})
	if !b.some() {
		b.mat = glow
		b.both(func() { b.arch(49, 77, 0.8, 0.83, 0.06, 1) })
		b.mat = hazard
		b.box(0, 0.04, 0, 1.04, 0.02, 0.1)
		return b.finish(aoRays(lod), 0.5)
	}
	b.both(func() {
		// Light: the seams between the blocks, and a strip around the opening.
		b.mat = glow
		for _, d := range []float64{49, 77, 107} {
			b.arch(d-1.4, d+1.4, 0.825, 0.985, 0.2, 1)
		}
		for i := range 13 {
			b.arch(27+8*float64(i), 34+8*float64(i), 0.796, 0.832, 0.035, 1)
		}
		for i, d := range []float64{37, 63, 92} { // plates and windings on the blocks
			w, r := []float64{0.24, 0.32, 0.38}[i], []float64{0.945, 0.965, 0.975}[i]
			for _, s := range []float64{-1, 1} {
				b.onRing(d, func() {
					b.with(move(V(0, r, s*w*0.44)), func() {
						if i == 0 {
							b.mat = hazard
							b.box(0, 0, 0, 0.17, 0.045, 0.03)
							return
						}
						b.mat = dark
						b.box(0, -0.02, 0, 0.23, 0.12, 0.03)
						b.mat = copper
						for k := range 5 {
							b.box(-0.08+0.04*float64(k), -0.02, s*0.012, 0.02, 0.1, 0.022)
						}
					})
				})
			}
		}
		for k := range 4 { // cooling fins on the shoulders
			b.onRing(56+4.8*float64(k), func() {
				b.mat = dark
				b.taper(0, 1.1, 0, 0.018, 0.1, 0.22, 1, 0.7, 0)
			})
		}
		b.onRing(92, func() { // a junction box, with cables down to the bank
			b.mat = paintDark
			b.taper(0, 1.13, 0, 0.16, 0.07, 0.18, 0.8, 0.8, 0)
		})
		b.mat = black
		for _, z := range []float64{-0.05, 0.05} {
			b.pipe(8, 0.018, V(1.13, 0.6, z), V(1.21, 0.5, z), V(1.215, 0.3, z), V(1.1, 0.12, z))
		}
		// Buttress details, and rams that brace the gate fore and aft.
		for _, s := range []float64{-1, 1} {
			b.mat = hazard
			b.with(move(V(0.94, 0.3, s*0.205)), func() { b.box(0, 0, 0, 0.3, 0.05, 0.012) })
			b.mat = black
			for k := range 3 {
				b.with(move(V(0.86+0.08*float64(k), 0.3, s*0.209)).mul(rotZ(-30)), func() { b.box(0, 0, 0, 0.03, 0.048, 0.012) })
			}
			b.mat = dark
			b.taper(0.76, 0.2, s*0.5, 0.13, 0.08, 0.16, 0.8, 0.8, 0)
			b.ram(0.034, V(0.76, 0.22, s*0.5), V(0.9, 0.56, s*0.2))
			b.mat = foil // capacitors
			b.at(0.9, 0.17, s*0.37, func() {
				b.lathe(16, [2]float64{0.05, 0}, [2]float64{0.055, 0.02}, [2]float64{0.055, 0.15}, [2]float64{0.03, 0.18}, [2]float64{0, 0.18})
				b.mat = glow
				b.band(16, 0.055, 0.1, 0.018, 0.004)
			})
			b.mat = glowWarm // lights along the lane
			for k := range 4 {
				b.box(0.558, 0.1, s*(0.14+0.15*float64(k)), 0.012, 0.024, 0.07)
			}
			b.mat = gunmetal
			b.box(0.545, 0.03, s*0.92, 0.03, 0.05, 0.36)
		}
		b.vent(0.64, 0.17, 0, 0.1, 0.5)
	})
	// The lane: treads, a coil under the gate, and stripes at both ends.
	b.mat = gunmetal
	b.box(0, 0.045, 0, 1.06, 0.022, 0.26)
	b.mat = glow
	b.box(0, 0.052, 0, 1.0, 0.014, 0.05)
	b.round(2, func(int) {
		b.with(move(V(0, 0.027, 0.985)).mul(rotX(6.2)), func() {
			b.stripes(0, 0, 0.09, 0.98, 0.014, 0.09, 14)
			b.mat = dark
			for k := range 3 {
				b.box(0, 0.001, -0.02-0.07*float64(k), 0.96, 0.012, 0.03)
			}
		})
		b.mat = dark
		for k := range 6 {
			b.box(0, 0.045, 0.22+0.09*float64(k), 0.9, 0.012, 0.034)
		}
	})
	// What is only on one side: an operator's cabin, and a mast.
	b.at(-0.8, 0.17, -0.42, func() {
		b.mat = paintDark
		b.taper(0, 0.08, 0, 0.2, 0.18, 0.16, 0.8, 0.8, 0)
	})
	b.onRing(-37, func() {
		b.mat = glowRed
		b.at(0, 1.03, 0, func() { b.ball(10, 0.022) })
	})
	b.whip(1.0, 0.16, -0.2, 0.7)
	return b.finish(aoRays(lod), 0.5)
}
