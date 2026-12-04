package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

var visionColor = rl.NewColor(110, 190, 255, 230)

const (
	visionOutlinePx   = 3.5 // line width on screen, about
	visionOutlineMinW = 0.5 // planet units
)

// visionOutline is the cached outline of one body: segments in planet-local
// coordinates, rebuilt when the selection or a vision tick changes.
type visionOutline struct {
	key     uint64
	built   bool
	covered []bool
	edges   [][2]int32
	srcs    []sightSource
	segs    [][2]mathx.Vec3
	batch   decalBatch
}

// drawVisionOutline draws the outline of the selected own units' combined
// sight on every body (3D pass, after the selection rings).
func (a *App) drawVisionOutline(alpha float64) {
	shown := a.input.shownSel()
	if len(shown) == 0 {
		return
	}
	cam := a.camView().Pos
	for _, pm := range a.planets {
		if pm.tiles == nil {
			continue
		}
		vo := pm.vision
		if vo == nil {
			vo = &visionOutline{covered: make([]bool, len(pm.terrain.Cells))}
			pm.vision = vo
		}
		// Rebuild on a selection change or each vision bucket; the key mixes both.
		key := uint64(a.curr.Tick/vision.Interval)*0x9E3779B97F4A7C15 + uint64(len(shown))
		vo.srcs = vo.srcs[:0]
		for i := range a.units {
			v := &a.units[i]
			if !shown.has(v.state.ID) {
				continue
			}
			key = key*1099511628211 + uint64(v.state.ID)
			if v.state.Body != pm.body || v.state.Owner != localPlayer || v.state.ID >= fakeIDBase || v.info.VisionRadius <= 0 {
				continue
			}
			vo.srcs = append(vo.srcs, sightSource{v.state.Pos.Norm(), v.info.VisionRadius})
		}
		if len(vo.srcs) == 0 {
			continue
		}
		if key != vo.key || !vo.built {
			vo.key, vo.built = key, true
			vo.rebuild(pm)
		}
		origin := a.bodyPos(pm.body, alpha)
		w := decalWidth(cam.Dist(origin.Add(vo.srcs[0].dir.Scale(pm.terrain.Radius))), visionOutlinePx, visionOutlineMinW)
		b := &vo.batch
		b.reset()
		for _, s := range vo.segs {
			d := s[1].Sub(s[0])
			l := d.Len()
			if l < 1e-9 {
				continue
			}
			dir := d.Scale(1 / l)
			side := dir.Cross(s[0].Add(s[1]).Norm()).Scale(w / 2)
			ext := dir.Scale(w / 2) // overlap the joints so corners stay closed
			p0, p1 := origin.Add(s[0]).Sub(ext), origin.Add(s[1]).Add(ext)
			b.verts = append(b.verts, p0.Sub(side), p0.Add(side), p1.Add(side), p0.Sub(side), p1.Add(side), p1.Sub(side))
			for range 6 {
				b.cols = append(b.cols, visionColor)
			}
		}
		b.draw(cam)
	}
}

// rebuild recomputes the union of the sources' sight and its boundary
// segments, painted onto the terrain.
func (vo *visionOutline) rebuild(pm *planetMesh) {
	if pm.fog == nil {
		pm.fog = newFogMask(pm.terrain, pm.loc)
	}
	visionCover(vo.covered, pm.fog.st, pm.loc, vo.srcs)
	vo.edges = outlineEdges(vo.edges[:0], pm.tiles.dual, vo.covered)
	vo.segs = vo.segs[:0]
	corners := pm.tiles.dual.Corners
	for _, e := range vo.edges {
		p0 := projectPoint(pm.surfaceAt, corners[e[0]].Scale(pm.terrain.Radius))
		p1 := projectPoint(pm.surfaceAt, corners[e[1]].Scale(pm.terrain.Radius))
		vo.segs = append(vo.segs, [2]mathx.Vec3{p0, p1})
	}
}
