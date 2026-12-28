package lookgen

// Chunk is a piece of wreckage flung from an explosion, about one unit
// across: bent plate, strut or block.
func Chunk(seed int) *Mesh {
	b := newBuilder(LOD1, 0.03)
	h := func(i int) float64 { return Hash3(int32(seed*31+i), 5, 9) }
	b.mat = paint
	switch seed % 3 {
	case 0:
		b.plan(-0.06, 0.06, 0.9, 0, 0, [2]float64{0.5, 0.1}, [2]float64{0.15, 0.5}, [2]float64{-0.45, 0.35}, [2]float64{-0.5, -0.2}, [2]float64{0.1, -0.45})
		b.mat = dark
		b.with(rotZ(35), func() { b.box(0.3, 0.05, 0, 0.5, 0.07, 0.3) })
	case 1:
		b.mat = gunmetal
		b.rod(8, 0.1, V(-0.5, 0, 0), V(0.4, 0.15, 0.1))
		b.mat = paintDark
		b.box(0.3, 0.1, 0.05, 0.3, 0.3, 0.26)
	default:
		b.mat = armor
		b.taper(0, 0, 0, 0.6, 0.4, 0.5, 0.5+0.3*h(1), 0.7, 0.1)
		b.mat = black
		b.box(0.1, 0.2, 0, 0.3, 0.1, 0.3)
	}
	m := b.finish(8, 0.5)
	return &m.Groups[Body]
}
