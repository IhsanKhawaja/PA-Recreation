package lookgen

// Burner is two bots that carry one bomb.
func Burner(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.group = Body
	b.mat = dark
	b.box(0, 0.8, 0, 0.6, 0.4, 1.6)
	return b.finish(aoRays(lod), 0.5)
}
