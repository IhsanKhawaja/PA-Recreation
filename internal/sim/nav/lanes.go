package nav

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// MaxLanes is how many cells wide, at most, an army spreads where its way turns
// around something.
const MaxLanes = 5

// Lane is a path's waypoints (FindPath from cell from) for one unit of an army
// that goes side by side. String-pulling puts every waypoint right on the corner it goes
// around, so an army would pass each corner and each ramp in single file; here
// a waypoint moves out from its corner, into the open, by up to wide cells.
// side is where in the army's width the unit walks: 0 = its left edge, 1 = its right
// one. Only waypoints that still see the one before and the one after move, so
// a lane is as passable as the path. The last waypoint stays.
func (m *Mesh) Lane(layer protocol.Layer, from int32, way []int32, side float64, wide int) []int32 {
	g := m.graph(layer)
	if g == nil || len(way) < 2 || wide <= 0 {
		return way
	}
	out := make([]int32, len(way))
	copy(out, way)
	prev := from
	for i := 0; i < len(way)-1; i++ {
		open, k := m.aside(g, prev, way[i], way[i+1], side, min(wide, MaxLanes))
		for ; k > 0; k-- { // the farthest out that still sees both
			if m.lineOfSight(g, prev, open[k]) && m.lineOfSight(g, open[k], way[i+1]) {
				out[i] = open[k]
				break
			}
		}
		prev = out[i]
	}
	return out
}

// aside is the cell for the unit at side of an army that goes from a around the
// corner at c to b: on the line from c away from the inside of the turn, as far
// as the ground is open there.
func (m *Mesh) aside(g *layerGraph, a, c, b int32, side float64, wide int) (open [MaxLanes + 1]int32, k int) {
	up := m.cells[c]
	back, on := m.cells[a].ProjectOnPlane(up).Norm(), m.cells[b].ProjectOnPlane(up).Norm()
	away := back.Add(on).Neg()
	if away.Len() < 1e-3 {
		return open, 0 // straight on
	}
	away = away.Norm()
	if up.Cross(on).Dot(away) > 0 { // a turn to the right: the right edge is the one at the corner
		side = 1 - side
	}
	step := m.steps[m.first[c]] // to a neighbor
	open[0] = c
	n := 0
	for k := 1; k <= wide; k++ {
		a := float64(step * float64(k))
		cell := m.loc.NearestFrom(up.Scale(mathx.Cos(a)).Add(away.Scale(mathx.Sin(a))), open[n])
		if !g.passable[cell] || g.avoids(cell) {
			break
		}
		n++
		open[n] = cell
	}
	return open, int(math.Round(float64(side * float64(n))))
}
