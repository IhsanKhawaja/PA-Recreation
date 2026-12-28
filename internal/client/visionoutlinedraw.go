package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

var (
	visionColor = rl.NewColor(110, 190, 255, 230)
	radarColor  = rl.NewColor(120, 255, 170, 200) // R5: around what the selected radars cover
)

const (
	visionOutlinePx   = 3.5 // line width on screen, about
	visionOutlineMinW = 0.5 // planet units
)

// visionOutline is the cached outline of one body: segments in planet-local
// coordinates, rebuilt when the selection or a vision tick changes.
// A big army's takes milliseconds to find, so it is built in the background
// and the last one stays up until it is done.
type visionOutline struct {
	key   uint64 // of what segs shows, or will once busy ends
	built bool
	busy  bool
	done  chan [][2]mathx.Vec3
	trace visionTrace         // the background's own while busy
	ids   []protocol.EntityID // selected now, in ascending order
	of    []protocol.EntityID // selected when segs, or what busy makes, was started
	srcs  []sightSource
	segs  [][2]mathx.Vec3
	batch decalBatch
}

// visionTrace is what finding an outline works with. It shares nothing that
// changes with the main thread.
type visionTrace struct {
	st      *vision.Stamper
	covered []bool
	edges   [][2]int32
	hint    int32 // for planetMesh.surfaceNear
}

// drawVisionOutline draws the outlines of the selected own units' combined
// sight and radar on every body (3D pass, after the selection rings).
func (a *App) drawVisionOutline(alpha float64) {
	a.drawSightOutline(alpha, visionColor, func(pm *planetMesh) **visionOutline { return &pm.vision },
		func(d *protocol.DefInfo) float64 { return d.VisionRadius })
	if a.showsRadar() {
		a.drawSightOutline(alpha, radarColor, func(pm *planetMesh) **visionOutline { return &pm.radar },
			func(d *protocol.DefInfo) float64 { return d.RadarRadius })
	}
}

// showsRadar reports whether a radar is selected or about to be placed.
func (a *App) showsRadar() bool {
	if a.catalog[a.input.placing].RadarRadius > 0 {
		return true
	}
	shown := a.input.shownSel()
	return len(shown) > 0 && slices.ContainsFunc(a.units, func(v unitView) bool { return v.info.RadarRadius > 0 && shown.has(v.state.ID) })
}

// drawSightOutline outlines what the selection covers with the radius that
// reach gives, in color, keeping its work in the outline that slot points at.
func (a *App) drawSightOutline(alpha float64, color rl.Color, slot func(*planetMesh) **visionOutline, reach func(*protocol.DefInfo) float64) {
	shown := a.input.shownSel()
	if len(shown) == 0 {
		return
	}
	cam := a.camView().Pos
	for _, pm := range a.planets {
		if pm.tiles == nil {
			continue
		}
		at := slot(pm)
		vo := *at
		if vo == nil {
			vo = &visionOutline{done: make(chan [][2]mathx.Vec3, 1), trace: newVisionTrace(pm)}
			*at = vo
		}
		// Rebuild on a selection change or each vision bucket; the key mixes both.
		key := uint64(a.curr.Tick/vision.Interval)*0x9E3779B97F4A7C15 + uint64(len(shown))
		vo.srcs, vo.ids = vo.srcs[:0], vo.ids[:0]
		for i := range a.units {
			v := &a.units[i]
			if !shown.has(v.state.ID) {
				continue
			}
			key = key*1099511628211 + uint64(v.state.ID)
			vo.ids = append(vo.ids, v.state.ID)
			if v.state.Body != pm.body || v.state.Owner != localPlayer || v.state.ID >= fakeIDBase || reach(&v.info) <= 0 {
				continue
			}
			vo.srcs = append(vo.srcs, sightSource{v.state.Pos.Norm(), reach(&v.info)})
		}
		if info, p := a.catalog[a.input.placing], a.input.place.Pos; info.RadarRadius > 0 && a.input.placeShown && pm.body == a.input.placeBody && p != (mathx.Vec3{}) {
			dir := p.Norm() // the one about to be placed
			vo.srcs = append(vo.srcs, sightSource{dir, reach(&info)})
			key = key*1099511628211 + math.Float64bits(dir.X) ^ math.Float64bits(dir.Z)
		}
		if len(vo.srcs) == 0 {
			continue
		}
		vo.update(pm, key, a.exactTiming())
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
				b.cols = append(b.cols, color)
			}
		}
		b.draw(cam)
	}
}

// fewSights is how many units' sight is outlined at once, without waiting for
// the background.
const fewSights = 40

// update takes a finished outline and starts the next if key asks for one.
// With wait, or for a few units, it also waits for that one.
func (vo *visionOutline) update(pm *planetMesh, key uint64, wait bool) {
	now := wait || len(vo.srcs) <= fewSights
	if vo.busy {
		if now { // it holds vo.trace
			vo.segs, vo.busy = <-vo.done, false
		} else {
			select {
			case vo.segs = <-vo.done:
				vo.busy = false
			default:
			}
		}
	}
	if !sameArmy(vo.ids, vo.of) {
		vo.segs = nil // another selection's
	}
	if vo.busy || vo.built && key == vo.key {
		return
	}
	vo.key, vo.built, vo.of = key, true, append(vo.of[:0], vo.ids...)
	if now {
		vo.segs = vo.trace.outline(pm, vo.srcs)
		return
	}
	vo.busy = true
	srcs := slices.Clone(vo.srcs)
	// The ground as it is now: a change of graphics quality swaps it.
	tiles := *pm.tiles
	ground := &planetMesh{terrain: pm.terrain, loc: pm.loc, surface: pm.surface, tiles: &tiles}
	go func() { vo.done <- vo.trace.outline(ground, srcs) }()
}

// sameArmy reports whether two selections (ascending) share at least half of
// the bigger one: an army that lost a few units, not another one.
func sameArmy(a, b []protocol.EntityID) bool {
	both := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			both, i, j = both+1, i+1, j+1
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return 2*both >= max(len(a), len(b))
}

func newVisionTrace(pm *planetMesh) visionTrace {
	td := &pm.terrain
	return visionTrace{st: vision.NewStamper(td.Cells, td.Neighbors, td.Radius), covered: make([]bool, len(td.Cells)), hint: -1}
}

// outline returns the boundary segments of the union of the sources' sight,
// painted onto the terrain.
func (vt *visionTrace) outline(pm *planetMesh, srcs []sightSource) [][2]mathx.Vec3 {
	surf := func(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) { return pm.surfaceNear(dir, &vt.hint) }
	visionCover(vt.covered, vt.st, pm.loc, srcs)
	var segs [][2]mathx.Vec3
	if pm.tiles.fine != nil { // no tiles to trace: a smooth line where the ground's own fog would end
		soft := softCells(vt.covered, pm.terrain.Neighbors)
		eachSoftEdge(pm.terrain.Cells, pm.terrain.Triangles, soft, func(p, q mathx.Vec3) {
			const n = 4 // short pieces, to follow the ground between
			last := projectPoint(surf, p)
			for i := 1; i <= n; i++ {
				next := projectPoint(surf, p.Lerp(q, float64(i)/n))
				segs = append(segs, [2]mathx.Vec3{last, next})
				last = next
			}
		})
		return segs
	}
	vt.edges = outlineEdges(vt.edges[:0], pm.tiles.dual, vt.covered)
	corners := pm.tiles.dual.Corners
	for _, e := range vt.edges {
		p0 := projectPoint(surf, corners[e[0]].Scale(pm.terrain.Radius))
		p1 := projectPoint(surf, corners[e[1]].Scale(pm.terrain.Radius))
		segs = append(segs, [2]mathx.Vec3{p0, p1})
	}
	return segs
}

// eachSoftEdge walks the line where soft (softCells) passes 0.5: one straight
// piece in every triangle it crosses, given as directions.
func eachSoftEdge(cells []mathx.Vec3, tris []int32, soft []float32, f func(p, q mathx.Vec3)) {
	for t := 0; t < len(tris); t += 3 {
		var at [2]mathx.Vec3
		n := 0
		for e := range 3 {
			i, j := tris[t+e], tris[t+(e+1)%3]
			if a, b := soft[i], soft[j]; (a > 0.5) != (b > 0.5) && n < 2 {
				at[n] = cells[i].Lerp(cells[j], float64((0.5-a)/(b-a))).Norm()
				n++
			}
		}
		if n == 2 {
			f(at[0], at[1])
		}
	}
}
