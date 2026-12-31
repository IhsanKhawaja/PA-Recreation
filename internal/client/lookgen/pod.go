package lookgen

// The pod a commander comes down in, in the commander's own frame and measure: a heat shield
// with the engines that catch it, and four petals round the commander, which are thrown off
// on the ground.

const (
	podWide = 1.36 // round the commander, with its arms
	podTop  = 2.72
)

// podShield is the blunt end that goes first.
func (b *builder) podShield() {
	b.mat = black
	b.lathe(32, [2]float64{0, -0.16}, [2]float64{0.55, -0.12}, [2]float64{1.0, 0.0}, [2]float64{1.36, 0.2}, [2]float64{1.42, 0.3})
	b.mat = hullGrey
	b.lathe(32, [2]float64{1.42, 0.3}, [2]float64{1.42, 0.4}, [2]float64{1.3, 0.44}, [2]float64{0, 0.44})
	if !b.some() {
		return
	}
	b.mat = engineHot // the edge glows
	b.band(32, 1.4, 0.24, 0.05, 0.02)
	for i := range 4 {
		b.with(rotY(float64(i)*90+45).mul(move(V(0, 0.26, 1.36))).mul(rotX(158)), func() { b.engine(0.17, 0.26, engineHot) })
	}
}

// podPetal is the quarter of the shell on the side of +X.
func (b *builder) podPetal() {
	b.mat = paint
	b.lathe(32, [2]float64{1.3, 0.42}, [2]float64{podWide, 0.6}, [2]float64{podWide, 1.45}, [2]float64{1.2, 1.95}, [2]float64{0.86, 2.4}, [2]float64{0.46, 2.66}, [2]float64{0, podTop})
	b.mat = dark
	b.lathe(32, [2]float64{0, podTop - 0.06}, [2]float64{0.43, 2.59}, [2]float64{0.81, 2.33}, [2]float64{1.14, 1.9}, [2]float64{1.29, 1.42}, [2]float64{1.29, 0.6}, [2]float64{1.24, 0.42})
	if !b.some() {
		return
	}
	b.mat = hullGrey
	b.band(32, podWide, 0.62, 0.2, 0.025)
	b.mat = hazard
	b.band(32, podWide, 0.88, 0.05, 0.02)
	b.mat = glow
	b.band(32, podWide, 1.34, 0.04, 0.02)
	b.quarter = false
	b.mat = dark
	b.box(1.375, 1.1, 0, 0.05, 0.3, 0.42) // a hatch
	b.mat = hullGrey
	for _, z := range []float64{-1, 1} { // the ribs along the seams
		b.with(rotY(90+43*z), func() {
			b.slab(-0.03, 0.03, [2]float64{1.33, 0.5}, [2]float64{1.42, 0.5}, [2]float64{1.42, 1.45}, [2]float64{1.26, 1.95}, [2]float64{1.18, 1.93}, [2]float64{1.33, 1.44})
		})
	}
}
