package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Vision outline (V9): a light-blue line on the terrain around everything the
// selected units can see. The sight discs are merged on the planet's cells
// first (a cell is covered when any selected unit sees it, via the same
// vision.Stamper rule as the fog), and only the tile edges between a covered
// and an uncovered cell are drawn, so overlapping discs give one crisp outer
// boundary instead of a pile of rings. Pure logic here; drawing is in
// visionoutlinedraw.go.

// sightSource is one selected unit's sight: a planet-local direction and a radius.
type sightSource struct {
	dir    mathx.Vec3
	radius float64
}

// visionCover marks, in covered (one entry per cell, cleared first), every
// cell within the sight of any source.
func visionCover(covered []bool, st *vision.Stamper, loc *geo.Locator, srcs []sightSource) {
	clear(covered)
	eyes := make([]vision.Eye, 0, len(srcs))
	for _, s := range srcs {
		if s.radius > 0 {
			eyes = append(eyes, vision.Eye{Cell: loc.Nearest(s.dir), Dir: s.dir, R: s.radius})
		}
	}
	for _, c := range st.Union(eyes) {
		covered[c] = true
	}
}

// outlineEdges appends, for every tile edge between a covered cell and an
// uncovered one, the pair of the edge's end corners (indices into
// dual.Corners).
func outlineEdges(dst [][2]int32, dual *geo.Dual, covered []bool) [][2]int32 {
	for c, tiles := range dual.Tiles {
		if !covered[c] {
			continue
		}
		for k, t := range tiles {
			if covered[dual.Across[c][k]] {
				continue
			}
			dst = append(dst, [2]int32{t, tiles[(k+1)%len(tiles)]})
		}
	}
	return dst
}
