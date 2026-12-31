package nav

import (
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What the units of an army have in common. All that stand on one cell go over the same
// cells, and from the first waypoint on most of an army goes the same way. So a
// plan works each such piece out once and keeps it for the others. Whoever comes
// first does the work; as it depends on nothing but the plan, it doesn't matter who.

// shared is what the ways of one planPart have found out so far. The maps are only looked up.
type shared struct {
	chains sync.Map // node -> *chain that begins there
	jumps  sync.Map // node -> int: reach from there
	views  sync.Map // view -> bool
}

// chain is the way that the search found from one node on, before anything is cut short.
type chain struct {
	nodes []int32 // the cells it goes over
	spots []spot  // the places, and the goal behind them unless it is the last of them
	ids   []int32 // the nodes, for all spots but the goal
}

// chain returns the one that begins at node from.
func (p *Plan) chain(q *planPart, from int32) *chain {
	if c, ok := q.ways.chains.Load(from); ok {
		return c.(*chain)
	}
	n := 0
	for c := from; c >= 0; c = q.s.parent[c] {
		n++
	}
	out := &chain{nodes: make([]int32, 0, n), spots: make([]spot, 0, n+1), ids: make([]int32, 0, n)}
	for c := from; c >= 0; c = q.s.parent[c] {
		out.nodes = append(out.nodes, p.m.ground(c))
		out.spots = append(out.spots, spot{p.m.place(c), p.m.ground(c)})
		out.ids = append(out.ids, c)
	}
	if q.end.Cell >= 0 && q.end.At != out.spots[n-1].At {
		out.spots = append(out.spots, q.end)
	}
	q.ways.chains.Store(from, out)
	return out
}

// jump is reach from spot at of c, which isn't the last.
func (p *Plan) jump(q *planPart, c *chain, at int) int {
	if k, ok := q.ways.jumps.Load(c.ids[at]); ok {
		return k.(int)
	}
	k := p.m.reach(p.g, c.spots[at], c.spots[at+1:], p.goal.Size)
	q.ways.jumps.Store(c.ids[at], k)
	return k
}

// reach is how far along way a unit of radius size at from can go straight: to the
// way[reach-1] it finds that is the farthest, 1 at least. This is what pulls the string.
// Straight means over ground it can walk on, and no closer to any building than it needs or the way
// between them goes anyway.
func (m *Mesh) reach(g *layerGraph, from spot, way []spot, size float64) int {
	straight := func(k int) bool { return m.lineOfSight(g, from, way[k-1], size, from, way[:k]) }
	// Look ahead in doubling steps, then close in on the last that works.
	good, bad := 1, len(way)+1
	for step := 1; good+step < bad; step *= 2 {
		if !straight(good + step) {
			bad = good + step
			break
		}
		good += step
	}
	if bad == len(way)+1 && good < len(way) && straight(len(way)) {
		good = len(way)
	}
	for bad-good > 1 {
		if half := (good + bad) / 2; straight(half) {
			good = half
		} else {
			bad = half
		}
	}
	return good
}

// view is a question of sees.
type view struct{ prev, here, open, next mathx.Vec3 }

// sees reports whether a unit can go from prev by open to next, instead of by here: the k-th
// waypoint of start i. Only the first is seen from a place of the unit's own.
func (p *Plan) sees(i, k int, prev, here, open, next spot) bool {
	look := func() bool {
		return p.m.lineOfSight(p.g, prev, open, p.goal.Size, prev, []spot{here}) && p.m.lineOfSight(p.g, open, next, p.goal.Size, here, []spot{next})
	}
	if k == 0 {
		return look()
	}
	views, v := &p.parts[p.part[i]].ways.views, view{prev.At, here.At, open.At, next.At}
	if ok, had := views.Load(v); had {
		return ok.(bool)
	}
	ok := look()
	views.Store(v, ok)
	return ok
}
