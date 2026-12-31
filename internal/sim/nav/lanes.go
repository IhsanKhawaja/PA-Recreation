package nav

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// MaxLanes is how many cells wide, at most, an army spreads where its way turns
// around something.
const MaxLanes = 5

// Lane is start i's way for one unit of an army
// that goes side by side. String-pulling puts every waypoint right on the corner it goes
// around, so an army would pass each corner and each ramp in single file; here
// a waypoint moves out from its corner, into the open, by up to wide cells.
// side is where in the army's width the unit walks: 0 = its left edge, 1 = its right
// one. Only waypoints that still see the one before and the one after move, so
// a lane is as passable as the way. The last waypoint stays.
func (p *Plan) Lane(i int, side float64, wide int) Way {
	way := p.Way(i)
	if len(way.Points) < 2 || wide <= 0 {
		return way
	}
	prev := spot{p.starts[i].At, p.starts[i].Cell}
	for k := range len(way.Points) - 1 {
		here, next := spot{way.Points[k], way.Cells[k]}, spot{way.Points[k+1], way.Cells[k+1]}
		open, n := p.m.aside(p.g, prev, here, next, side, min(wide, MaxLanes), p.goal.Size)
		for ; n > 0; n-- { // the farthest out that still sees both
			if p.m.lineOfSight(p.g, prev, open[n], p.goal.Size, []spot{prev, here}) && p.m.lineOfSight(p.g, open[n], next, p.goal.Size, []spot{here, next}) {
				here = open[n]
				way.Points[k], way.Cells[k] = here.At, here.Cell
				break
			}
		}
		prev = here
	}
	return way
}

// aside is the place for the unit at side of an army that goes from a around the
// corner at c to b: on the line from c away from the inside of the turn, as far
// as the ground is open there.
func (m *Mesh) aside(g *layerGraph, a, c, b spot, side float64, wide int, size float64) (open [MaxLanes + 1]spot, k int) {
	up := c.At
	back, on := a.At.ProjectOnPlane(up).Norm(), b.At.ProjectOnPlane(up).Norm()
	away := back.Add(on).Neg()
	if away.Len() < 1e-3 {
		return open, 0 // straight on
	}
	away = away.Norm()
	if up.Cross(on).Dot(away) > 0 { // a turn to the right: the right edge is the one at the corner
		side = 1 - side
	}
	step := m.steps[m.first[c.Cell]] // to a neighbor
	open[0] = c
	n := 0
	for k := 1; k <= wide; k++ {
		a := float64(step * float64(k))
		dir := up.Scale(mathx.Cos(a)).Add(away.Scale(mathx.Sin(a)))
		cell := m.loc.NearestFrom(dir, open[n].Cell)
		if !g.passable[cell] || m.roomAt(dir, cell) < min(size, m.roomAt(up, c.Cell)) {
			break
		}
		n++
		open[n] = spot{dir, cell}
	}
	return open, int(math.Round(float64(side * float64(n))))
}
