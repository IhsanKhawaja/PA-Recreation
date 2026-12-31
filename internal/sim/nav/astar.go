package nav

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// search holds A* scratch buffers, reused across calls. A node's g/parent/h are
// valid only when stamp[node] == gen; closed[node] == gen marks it expanded.
// Bumping gen resets everything in O(1).
type search struct {
	g, h   []float64
	parent []int32
	stamp  []uint32
	closed []uint32
	wanted []uint32 // == gen: a start that isn't reached yet
	gen    uint32
	open   openHeap
}

// reset makes s ready for a search over n nodes.
func (s *search) reset(n int) {
	if n > len(s.g) {
		n += n / 4 // a base grows
		*s = search{g: make([]float64, n), h: make([]float64, n), parent: make([]int32, n), stamp: make([]uint32, n), closed: make([]uint32, n), wanted: make([]uint32, n), open: s.open}
	}
	s.gen++
	if s.gen == 0 { // wrapped: clear stamps so stale ones can't match
		clear(s.stamp)
		clear(s.closed)
		clear(s.wanted)
		s.gen = 1
	}
	s.open = s.open[:0]
}

// arc is the great-circle angle between two unit vectors.
func arc(a, b mathx.Vec3) float64 { return a.AngleTo(b) }

// spread searches from the goal outward until every node of starts is reached, which must all
// be in one component of g, and leaves the way from each to the goal in s.parent. So
// an army sent to one spot takes one search.
//
// An edge costs its angle times the toll of both its ends for a unit of radius size. The
// heuristic is the angle to the smallest cap around all starts that is easy to find, which
// never exceeds the way and is consistent (triangle inequality), so a node that is
// popped has its shortest way.
//
// Determinism: the open set is ordered by (f, rank), and a node's parent only changes
// on a strictly shorter way, so equal ones always resolve the same way.
func (m *Mesh) spread(s *search, g *layerGraph, goals []seed, starts []int32, size float64) {
	s.reset(m.nodes())
	left := 0
	var mid mathx.Vec3
	for _, i := range starts {
		if s.wanted[i] != s.gen {
			s.wanted[i] = s.gen
			left++
			mid = mid.Add(m.place(i))
		}
	}
	mid = mid.Norm()
	wide := 0.0
	if left > 1 {
		if mid == (mathx.Vec3{}) {
			mid = m.place(starts[0])
		}
		for _, i := range starts {
			wide = max(wide, arc(m.place(i), mid))
		}
	}
	ahead := func(i int32) float64 { return max(0, float64(0.999999*arc(m.place(i), mid))-wide) } // the lattice measures straight lines
	for _, q := range goals {
		if s.stamp[q.node] == s.gen && s.g[q.node] <= q.cost {
			continue
		}
		s.stamp[q.node], s.g[q.node], s.h[q.node], s.parent[q.node] = s.gen, q.cost, ahead(q.node), -1
		s.open.push(node{f: q.cost + s.h[q.node], rank: m.rank(q.node), id: q.node})
	}
	var next [8]int32
	var far [8]float64
	for len(s.open) > 0 {
		c := s.open.pop().id
		if s.closed[c] == s.gen {
			continue // stale duplicate entry
		}
		s.closed[c] = s.gen
		if s.wanted[c] == s.gen {
			if left--; left == 0 {
				return
			}
		}
		n := m.around(c, &next, &far)
		pay := toll(m.room(c), size)
		for k, nb := range next[:n] {
			if s.closed[nb] == s.gen || !g.passable[m.ground(nb)] {
				continue
			}
			step := far[k]
			if t := pay + toll(m.room(nb), size); t != 2 {
				step = float64(float64(step*t) / 2)
			}
			ng := s.g[c] + step
			if s.stamp[nb] != s.gen {
				s.h[nb] = ahead(nb)
			} else if ng >= s.g[nb] {
				continue
			}
			s.stamp[nb], s.g[nb], s.parent[nb] = s.gen, ng, c
			s.open.push(node{f: ng + s.h[nb], rank: m.rank(nb), id: nb})
		}
	}
}

// seed is a node that the search begins at, with what is left to pay from there.
type seed struct {
	node int32
	cost float64
}

// spot is a point of a way and the cell it is on.
type spot struct {
	At   mathx.Vec3
	Cell int32
}

// smooth string-pulls a chain of spots into waypoints: from each it goes straight to a
// later one, as far on as it finds one it can go straight to. The first spot is
// not included; the last one always is. If keepFirst is set, the second (the
// substituted passable start) is forced as the first waypoint, because the
// segment from an impassable start is not checked.
func (m *Mesh) smooth(g *layerGraph, way []spot, size float64, keepFirst bool) []spot {
	if len(way) < 2 {
		return nil
	}
	var out []spot
	i := 0
	if keepFirst {
		out = append(out, way[1])
		i = 1
	}
	for i < len(way)-1 {
		// Look ahead in doubling steps, then close in on the last that works.
		good, bad := i+1, len(way)
		for step := 1; good+step < bad; step *= 2 {
			if !m.straight(g, way, i, good+step, size) {
				bad = good + step
				break
			}
			good += step
		}
		if bad == len(way) && good < len(way)-1 && m.straight(g, way, i, len(way)-1, size) {
			good = len(way) - 1
		}
		for bad-good > 1 {
			if half := (good + bad) / 2; m.straight(g, way, i, half, size) {
				good = half
			} else {
				bad = half
			}
		}
		out = append(out, way[good])
		i = good
	}
	return out
}

// straight reports whether a unit of radius size can cut straight from way[i] to
// way[j]: over ground it can walk on, and no closer to any building than it needs or the way
// between them goes anyway.
func (m *Mesh) straight(g *layerGraph, way []spot, i, j int, size float64) bool {
	return m.lineOfSight(g, way[i], way[j], size, way[i:j+1])
}

// lineOfSight reports whether the great-circle segment from a to b stays on
// passable cells. It is exact: it walks the cells (spherical Voronoi
// regions, i.e. what Locator.Nearest returns) that the arc passes through,
// stepping each time into the neighbor whose boundary the arc crosses first.
// If the arc passes (within eps) through a corner, every cell meeting there
// must be passable, so segments never clip a corner of an impassable cell.
// Segments longer than maxSegment fail. So do those that pass a building with less
// than size of room, unless the way around passes it as closely; size 0 leaves
// buildings aside.
func (m *Mesh) lineOfSight(g *layerGraph, a, b spot, size float64, way []spot) bool {
	pa, pb := a.At, b.At
	total := arc(pa, pb)
	if total > maxSegment {
		return false
	}
	// Arc parametrization: p(θ) = pa·cos θ + u·sin θ, θ in [0, total].
	u := pb.Sub(pa.Scale(pa.Dot(pb))).Norm()
	side := pa.Cross(u)
	const eps = 1e-9

	cur, theta := a.Cell, 0.0
	for steps := 0; ; steps++ {
		if steps > len(m.cells) {
			return false // cannot happen on a valid mesh; fail safe
		}
		if size > 0 && m.streets != nil && !m.streets.passes(pa, pb, u, side, cur, size, way) {
			return false
		}
		if cur == b.Cell {
			return true
		}
		pc := m.cells[cur]
		next, nextTheta := int32(-1), math.Inf(1)
		var tied [6]int32
		ntied := 0
		for _, nb := range m.neighbors[cur] {
			// Boundary between cur and nb: f(θ) = p(θ)·(nb−cur) = 0, with f < 0
			// inside cur. f = A cos θ + B sin θ = R cos(θ−φ); it rises through
			// zero at θ = φ − π/2.
			d := m.cells[nb].Sub(pc)
			t := mathx.Atan2(u.Dot(d), pa.Dot(d)) - math.Pi/2
			for t < theta-eps {
				t += 2 * math.Pi
			}
			switch {
			case t < nextTheta-eps:
				next, nextTheta, ntied = nb, t, 0
			case t <= nextTheta+eps && ntied < len(tied):
				tied[ntied] = nb
				ntied++
			}
		}
		if next < 0 || nextTheta > total+eps {
			return true // the arc ends inside cur
		}
		if !g.passable[next] {
			return false
		}
		for _, c := range tied[:ntied] {
			if !g.passable[c] {
				return false
			}
		}
		cur, theta = next, max(theta, nextTheta)
	}
}

// passes is lineOfSight's look at the buildings around cell c. u is the segment's direction at
// pa, side the normal of its plane.
func (s *streets) passes(pa, pb, u, side mathx.Vec3, c int32, size float64, way []spot) bool {
	const slack = 0.2 // world units: waypoints sit on the lattice, not in the very middle of a street
	if s.gap[c] >= Room {
		return true
	}
	for _, b := range s.near[c] {
		if s.dist(s.cells[c], b) > size+float64(latticeStep*float64(s.k+1)) {
			continue
		}
		var d float64
		switch {
		case b.At.Dot(u) <= 0:
			d = s.dist(pa, b)
		case side.Cross(pb).Dot(b.At) >= 0:
			d = s.dist(pb, b)
		default:
			d = float64(math.Abs(b.At.Dot(side))*s.radius) - b.R
		}
		if d >= size-slack {
			continue
		}
		closest := math.Inf(1)
		for i := range way {
			closest = min(closest, s.dist(way[i].At, b))
		}
		if d < closest-slack {
			return false
		}
	}
	return true
}

// node is an open-set entry.
type node struct {
	f    float64
	rank int64
	id   int32
}

func (a node) less(b node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	return a.rank < b.rank
}

// openHeap is a binary min-heap of nodes ordered by (f, rank). Hand-rolled
// instead of container/heap to avoid interface boxing on the hot path.
type openHeap []node

func (h *openHeap) push(n node) {
	*h = append(*h, n)
	a := *h
	i := len(a) - 1
	for i > 0 {
		p := (i - 1) / 2
		if !a[i].less(a[p]) {
			break
		}
		a[i], a[p] = a[p], a[i]
		i = p
	}
}

func (h *openHeap) pop() node {
	a := *h
	top := a[0]
	last := len(a) - 1
	a[0] = a[last]
	a = a[:last]
	i := 0
	for {
		l := 2*i + 1
		if l >= len(a) {
			break
		}
		c := l
		if r := l + 1; r < len(a) && a[r].less(a[l]) {
			c = r
		}
		if !a[c].less(a[i]) {
			break
		}
		a[i], a[c] = a[c], a[i]
		i = c
	}
	*h = a
	return top
}
