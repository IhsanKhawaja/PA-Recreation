package nav

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// search holds A* scratch buffers, reused across calls. A cell's g/parent are
// valid only when stamp[cell] == gen; closed[cell] == gen marks it expanded.
// Bumping gen resets everything in O(1).
type search struct {
	g      []float64
	parent []int32
	stamp  []uint32
	closed []uint32
	gen    uint32
	open   openHeap

	// h caches the angle from each cell to the goal, for searches that share
	// one (a whole army sent to one spot): valid when hstamp[cell] == hgen.
	h      []float64
	hstamp []uint32
	hgen   uint32
	hgoal  int32
}

func newSearch(n int) *search {
	return &search{g: make([]float64, n), parent: make([]int32, n), stamp: make([]uint32, n), closed: make([]uint32, n),
		h: make([]float64, n), hstamp: make([]uint32, n), hgoal: -1}
}

func (s *search) reset() {
	s.gen++
	if s.gen == 0 { // wrapped: clear stamps so stale ones can't match
		clear(s.stamp)
		clear(s.closed)
		s.gen = 1
	}
	s.open = s.open[:0]
}

// aim makes goal the cell h measures to.
func (s *search) aim(goal int32) {
	if goal == s.hgoal {
		return
	}
	s.hgoal = goal
	if s.hgen++; s.hgen == 0 {
		clear(s.hstamp)
		s.hgen = 1
	}
}

// toGoal is the great-circle angle from cell c to the goal.
func (s *search) toGoal(m *Mesh, c int32) float64 {
	if s.hstamp[c] != s.hgen {
		s.hstamp[c], s.h[c] = s.hgen, arc(m.cells[c], m.cells[s.hgoal])
	}
	return s.h[c]
}

// arc is the great-circle angle between two unit vectors.
func arc(a, b mathx.Vec3) float64 { return a.AngleTo(b) }

// astar returns the cell chain start..goal, inclusive. Both cells must be in
// the same component of g. Edge cost and heuristic are great-circle angles;
// the heuristic is consistent (triangle inequality on the sphere), so the
// first time goal is popped its path is optimal.
//
// Determinism: the open set is ordered by (f, cell index), neighbors are
// visited in sorted order, and a cell's parent only changes on a strictly
// shorter g, so equal-cost alternatives always resolve the same way.
//
// With reach above 0 any cell within that angle of goal will do: the chain ends at
// the one with the shortest way, and one of them must be in start's component.
func (m *Mesh) astar(s *search, g *layerGraph, start, goal int32, reach float64) []int32 {
	if start == goal {
		return []int32{start}
	}
	s.reset()
	s.aim(goal)
	left := func(c int32) float64 { return max(0, s.toGoal(m, c)-reach) }

	s.stamp[start], s.g[start], s.parent[start] = s.gen, 0, -1
	s.open.push(node{f: left(start), cell: start})

	for len(s.open) > 0 {
		cur := s.open.pop()
		c := cur.cell
		if s.closed[c] == s.gen {
			continue // stale duplicate entry
		}
		s.closed[c] = s.gen
		if c == goal || reach > 0 && s.toGoal(m, c) <= reach {
			goal = c
			break
		}
		steps := m.steps[m.first[c]:]
		for k, nb := range m.neighbors[c] {
			if !g.passable[nb] || s.closed[nb] == s.gen {
				continue
			}
			step := steps[k]
			if g.avoids(nb) && nb != goal {
				step = float64(step * AvoidPenalty)
			}
			ng := s.g[c] + step
			if s.stamp[nb] == s.gen && ng >= s.g[nb] {
				continue
			}
			s.stamp[nb], s.g[nb], s.parent[nb] = s.gen, ng, c
			s.open.push(node{f: ng + left(nb), cell: nb})
		}
	}
	if s.closed[goal] != s.gen {
		return nil // unreachable: callers check components first, so this is a bug guard
	}

	var path []int32
	for c := goal; c != -1; c = s.parent[c] {
		path = append(path, c)
	}
	slices.Reverse(path)
	return path
}

// smooth string-pulls a cell chain into waypoints: from each anchor it extends
// to the farthest later cell still in line of sight. The anchor (cells[0]) is
// not included; the last cell always is. If keepFirst is set, cells[1] (the
// substituted passable start) is forced as the first waypoint, because the
// segment from an impassable start cell is not checked.
func (m *Mesh) smooth(g *layerGraph, cells []int32, keepFirst bool) []int32 {
	if len(cells) < 2 {
		return []int32{}
	}
	var out []int32
	i := 0
	if keepFirst {
		out = append(out, cells[1])
		i = 1
	}
	for i < len(cells)-1 {
		j := i + 1
		for j+1 < len(cells) && m.lineOfSight(g, cells[i], cells[j+1]) {
			j++
		}
		out = append(out, cells[j])
		i = j
	}
	return out
}

// lineOfSight reports whether the great-circle segment between cells a and b
// stays on passable cells. It is exact: it walks the cells (spherical Voronoi
// regions, i.e. what Locator.Nearest returns) that the arc passes through,
// stepping each time into the neighbor whose boundary the arc crosses first.
// If the arc passes (within eps) through a corner, every cell meeting there
// must be passable, so segments never clip a corner of an impassable cell.
// Segments longer than maxSegment fail.
func (m *Mesh) lineOfSight(g *layerGraph, a, b int32) bool {
	pa, pb := m.cells[a], m.cells[b]
	total := arc(pa, pb)
	if total > maxSegment {
		return false
	}
	// Arc parametrization: p(θ) = pa·cos θ + u·sin θ, θ in [0, total].
	u := pb.Sub(pa.Scale(pa.Dot(pb))).Norm()
	const eps = 1e-9

	cur, theta := a, 0.0
	for steps := 0; cur != b; steps++ {
		if steps > len(m.cells) {
			return false // cannot happen on a valid mesh; fail safe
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
			break // the arc ends inside cur
		}
		if !g.passable[next] || next != b && g.avoids(next) {
			return false
		}
		for _, c := range tied[:ntied] {
			if !g.passable[c] || c != b && g.avoids(c) {
				return false
			}
		}
		cur, theta = next, max(theta, nextTheta)
	}
	return true
}

// node is an open-set entry.
type node struct {
	f    float64
	cell int32
}

func (a node) less(b node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	return a.cell < b.cell
}

// openHeap is a binary min-heap of nodes ordered by (f, cell). Hand-rolled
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
