package nav

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Streets: the ground between buildings. Cells are about 12 world units wide, and so
// are the gaps in a base, so the cells alone can't say where there is room to walk.
// Around buildings every triangle between three cells is therefore split into smaller
// ones (its lattice), whose corners know how far the next building is. Paths go over
// cells in the open and over the lattice near buildings, in one search.
//
// Everything here follows from the set of buildings, not from the order they
// came in: slots are handed out as they are needed, but ties between equally good
// ways are broken by a number that doesn't depend on them (rank).

// Block is a building that paths go around.
type Block struct {
	ID uint32
	At mathx.Vec3 // unit direction
	R  float64    // world units
}

const (
	// Room is how far from a building the distance to it is known, world units:
	// farther off it is Room. Nobody is wider.
	Room = 34.0

	// latticeStep is about how far apart the lattice's corners are, world units.
	latticeStep = 2.5

	// Cells this close to one building, or this close to two (or to one and to ground
	// nobody can walk on), get a lattice. Elsewhere the cells do.
	nearOne, nearTwo = 9.0, 16.0

	// Squeezing past a building with less room than a unit is wide costs
	// squeeze more per world unit it overlaps, and past squeezeSoft tight more.
	squeeze, squeezeSoft, tight = 0.7, 4.0, 2.0
	// crammed is what a step costs at most, inside a building too: it is no wall
	// for the search, so somebody walled in or sent to a building still gets a way.
	crammed = 30.0
	// shut is the room under which a gap counts as closed: a row of walls.
	shut = 1.0
)

// toll is how many times its length a step costs a unit of radius size
// where the next building is gap away.
func toll(gap, size float64) float64 {
	over := size - gap
	switch {
	case over <= 0:
		return 1
	case gap <= shut:
		return crammed
	case over <= squeezeSoft:
		return 1 + float64(squeeze*over)
	}
	return min(crammed, 1+squeeze*squeezeSoft+float64(tight*(over-squeezeSoft)))
}

// streets is the lattice of one body. The nodes of a search are the cells (their
// index) and, behind them, page nodes for every slot: the corners on one edge between
// two cells, or inside one triangle.
type streets struct {
	radius float64 // the body's, world units
	cells  []mathx.Vec3
	k      int // parts an edge is split into
	page   int // nodes per slot

	blocks []Block   // by ID
	near   [][]Block // per cell: what is within Room of it and a bit, by ID
	gap    []float64 // per node: to the closest building, at most Room
	fine   []bool    // per cell: has a lattice around it

	// The triangles between the cells. Corners ascend; edge m is opposite corner m.
	tris     [][3]int32
	triEdge  [][3]int32
	edges    [][2]int32 // ends, ascending
	edgeTris [][2]int32 // -1 = none
	cellEdge []int32    // aligned with Mesh.steps

	triSlot, edgeSlot []int32 // -1 = no lattice
	owner             []int32 // per slot: its edge, or -1 - its triangle
	free              []int32
	at                []mathx.Vec3 // per slot node
	cell              []int32      // per slot node: the cell it is on
	triSeen           []int32      // per triangle: the change it was last worked out for
	changes           int32
	inner             [8][8]int32 // lattice coordinates of corners 0 and 1 -> node of a triangle's page
	coord             [][2]int32  // the other way round
}

// SetBlocks replaces the buildings on the body, whose radius is given in world
// units. Only what is near those that are new or gone is worked out again. It must not
// run at the same time as a search.
func (m *Mesh) SetBlocks(radius float64, blocks []Block) {
	s := m.streets
	if s == nil {
		if len(blocks) == 0 {
			return
		}
		s = m.newStreets(radius)
		m.streets = s
	}
	blocks = slices.Clone(blocks)
	slices.SortFunc(blocks, func(a, b Block) int { return int(int64(a.ID) - int64(b.ID)) })
	var changed []Block
	i, j := 0, 0
	for i < len(s.blocks) || j < len(blocks) {
		switch {
		case j == len(blocks) || i < len(s.blocks) && s.blocks[i].ID < blocks[j].ID:
			changed = append(changed, s.blocks[i])
			i++
		case i == len(s.blocks) || blocks[j].ID < s.blocks[i].ID:
			changed = append(changed, blocks[j])
			j++
		default:
			if s.blocks[i] != blocks[j] {
				changed = append(changed, s.blocks[i], blocks[j])
			}
			i, j = i+1, j+1
		}
	}
	s.blocks = blocks
	if len(changed) == 0 {
		return
	}
	step := float64(m.steps[0] * radius)
	dirty := make([]bool, len(m.cells))
	var cells []int32
	for _, b := range changed { // the cells within its reach, from its own outward
		lim := mathx.Cos(min(math.Pi, (b.R+Room+float64(2*step))/radius))
		c := m.loc.Nearest(b.At)
		if !dirty[c] {
			dirty[c] = true
			cells = append(cells, c)
		}
		queue := []int32{c}
		seen := map[int32]bool{c: true} // looked up only
		for len(queue) > 0 {
			c, queue = queue[0], queue[1:]
			for _, nb := range m.neighbors[c] {
				if seen[nb] || m.cells[nb].Dot(b.At) < lim {
					continue
				}
				seen[nb] = true
				queue = append(queue, nb)
				if !dirty[nb] {
					dirty[nb] = true
					cells = append(cells, nb)
				}
			}
		}
	}
	slices.Sort(cells)
	s.changes++
	for _, c := range cells {
		s.near[c] = s.near[c][:0]
		for _, b := range blocks {
			if s.dist(m.cells[c], b) < Room+step {
				s.near[c] = append(s.near[c], b)
			}
		}
		s.gap[c] = s.gapAt(m.cells[c], c)
		s.fine[c] = s.wantsLattice(m, c)
	}
	for _, c := range cells {
		for k, nb := range m.neighbors[c] {
			e := s.cellEdge[int(m.first[c])+k]
			if dirty[nb] && nb < c {
				continue // done from there
			}
			want := false
			for _, t := range s.edgeTris[e] {
				if t < 0 {
					continue
				}
				v := s.tris[t]
				fine := s.fine[v[0]] || s.fine[v[1]] || s.fine[v[2]]
				want = want || fine
				if s.triSeen[t] != s.changes {
					s.triSeen[t] = s.changes
					s.fill(m, &s.triSlot[t], -1-t, fine)
				}
			}
			s.fill(m, &s.edgeSlot[e], e, want)
		}
	}
}

func (m *Mesh) newStreets(radius float64) *streets {
	n := len(m.cells)
	s := &streets{radius: radius, cells: m.cells, near: make([][]Block, n), gap: make([]float64, n), fine: make([]bool, n), cellEdge: make([]int32, len(m.steps))}
	for i := range s.gap {
		s.gap[i] = Room
	}
	s.k = min(7, max(2, int(float64(m.steps[0]*radius)/latticeStep+0.5)))
	s.page = max(s.k-1, (s.k-1)*(s.k-2)/2)
	for i := 1; i < s.k; i++ {
		for j := 1; i+j < s.k; j++ {
			s.inner[i][j] = int32(len(s.coord))
			s.coord = append(s.coord, [2]int32{int32(i), int32(j)})
		}
	}
	edge := func(a, b int32) int32 { // a < b
		k, _ := slices.BinarySearch(m.neighbors[a], b)
		return s.cellEdge[int(m.first[a])+k]
	}
	for a := range int32(n) {
		for k, b := range m.neighbors[a] {
			if a < b {
				s.cellEdge[int(m.first[a])+k] = int32(len(s.edges))
				s.edges = append(s.edges, [2]int32{a, b})
			} else {
				s.cellEdge[int(m.first[a])+k] = edge(b, a)
			}
		}
	}
	s.edgeTris = make([][2]int32, len(s.edges))
	for i := range s.edgeTris {
		s.edgeTris[i] = [2]int32{-1, -1}
	}
	for a := range int32(n) {
		for _, b := range m.neighbors[a] {
			if b < a {
				continue
			}
			for _, c := range m.neighbors[a] {
				if c < b {
					continue
				}
				if _, ok := slices.BinarySearch(m.neighbors[b], c); !ok {
					continue
				}
				t := int32(len(s.tris))
				es := [3]int32{edge(b, c), edge(a, c), edge(a, b)}
				s.tris, s.triEdge = append(s.tris, [3]int32{a, b, c}), append(s.triEdge, es)
				for _, e := range es {
					if s.edgeTris[e][0] < 0 {
						s.edgeTris[e][0] = t
					} else {
						s.edgeTris[e][1] = t
					}
				}
			}
		}
	}
	s.triSlot, s.edgeSlot = make([]int32, len(s.tris)), make([]int32, len(s.edges))
	s.triSeen = make([]int32, len(s.tris))
	for i := range s.triSlot {
		s.triSlot[i] = -1
	}
	for i := range s.edgeSlot {
		s.edgeSlot[i] = -1
	}
	return s
}

// dist is how far dir is from b's edge, world units, below 0 inside. Buildings are close
// by, so the straight line does for the way along the ground.
func (s *streets) dist(dir mathx.Vec3, b Block) float64 {
	return float64(dir.Dist(b.At)*s.radius) - b.R
}

// gapAt is the room at dir, a place on cell c or next to it.
func (s *streets) gapAt(dir mathx.Vec3, c int32) float64 {
	g := Room
	for _, b := range s.near[c] {
		g = min(g, s.dist(dir, b))
	}
	return g
}

// wantsLattice reports whether the way past cell c is a matter of a few world units.
func (s *streets) wantsLattice(m *Mesh, c int32) bool {
	n := 0
	for _, b := range s.near[c] {
		switch d := s.dist(m.cells[c], b); {
		case d < nearOne:
			return true
		case d < nearTwo:
			n++
		}
	}
	if n != 1 {
		return n > 1
	}
	for _, a := range m.neighbors[c] {
		if m.land.passable[a] != m.land.passable[c] {
			return true
		}
		for _, b := range m.neighbors[a] {
			if m.land.passable[b] != m.land.passable[c] {
				return true
			}
		}
	}
	return false
}

// fill makes the slot of an edge or a triangle (use, as in owner) hold its lattice, or gives it back.
func (s *streets) fill(m *Mesh, slot *int32, use int32, want bool) {
	if !want {
		if *slot >= 0 {
			s.free = append(s.free, *slot)
			*slot = -1
		}
		return
	}
	n := len(m.cells)
	if *slot < 0 {
		if k := len(s.free); k > 0 {
			*slot, s.free = s.free[k-1], s.free[:k-1]
		} else {
			*slot = int32(len(s.owner))
			s.owner = append(s.owner, 0)
			for range s.page {
				s.at, s.cell, s.gap = append(s.at, mathx.Vec3{}), append(s.cell, 0), append(s.gap, 0)
			}
		}
	}
	i := int(*slot) * s.page
	s.owner[*slot] = use
	put := func(p mathx.Vec3, corners ...int32) {
		p = p.Norm()
		c := corners[0]
		for _, q := range corners[1:] {
			if p.Dot(m.cells[q]) > p.Dot(m.cells[c]) {
				c = q
			}
		}
		s.at[i], s.cell[i], s.gap[n+i] = p, c, s.gapAt(p, c)
		i++
	}
	if use >= 0 {
		e := s.edges[use]
		for t := 1; t < s.k; t++ {
			put(m.cells[e[0]].Scale(float64(s.k-t)).Add(m.cells[e[1]].Scale(float64(t))), e[0], e[1])
		}
		return
	}
	v := s.tris[-1-use]
	for _, q := range s.coord {
		put(m.cells[v[0]].Scale(float64(q[0])).Add(m.cells[v[1]].Scale(float64(q[1]))).Add(m.cells[v[2]].Scale(float64(int32(s.k)-q[0]-q[1]))), v[0], v[1], v[2])
	}
}

// nodes is how many nodes a search has to have room for.
func (m *Mesh) nodes() int {
	if m.streets == nil {
		return len(m.cells)
	}
	return len(m.streets.gap)
}

// place is where node i is.
func (m *Mesh) place(i int32) mathx.Vec3 {
	if int(i) < len(m.cells) {
		return m.cells[i]
	}
	return m.streets.at[int(i)-len(m.cells)]
}

// ground is the cell node i is on.
func (m *Mesh) ground(i int32) int32 {
	if int(i) < len(m.cells) {
		return i
	}
	return m.streets.cell[int(i)-len(m.cells)]
}

// room is the distance from node i to the next building.
func (m *Mesh) room(i int32) float64 {
	if m.streets == nil {
		return Room
	}
	return m.streets.gap[i]
}

// roomAt is room for a place on cell c.
func (m *Mesh) roomAt(dir mathx.Vec3, c int32) float64 {
	if m.streets == nil {
		return Room
	}
	return m.streets.gapAt(dir, c)
}

// rank orders the nodes, whatever slots they are in.
func (m *Mesh) rank(i int32) int64 {
	n := len(m.cells)
	if int(i) < n {
		return int64(i)
	}
	s := m.streets
	j := int(i) - n
	use := int64(s.owner[j/s.page])
	if use < 0 {
		use = int64(len(s.edges)) - 1 - use
	}
	return int64(n) + use*int64(s.page) + int64(j%s.page)
}

// corner is the node at lattice coordinates w (one per corner, k in all) of triangle t.
func (s *streets) corner(n int32, t int32, w [3]int32) int32 {
	for m := range w {
		if w[m] != 0 {
			continue
		}
		e := s.triEdge[t][m]
		lo, hi := (m+1)%3, (m+2)%3
		if lo > hi {
			lo, hi = hi, lo
		}
		return s.onEdge(n, e, w[lo], w[hi])
	}
	return n + s.triSlot[t]*int32(s.page) + s.inner[w[0]][w[1]]
}

// onEdge is the node of edge e that has lo parts of its lower end and hi of its higher one.
func (s *streets) onEdge(n, e, lo, hi int32) int32 {
	switch {
	case lo == 0:
		return s.edges[e][1]
	case hi == 0:
		return s.edges[e][0]
	}
	return n + s.edgeSlot[e]*int32(s.page) + hi - 1
}

// around lists the nodes next to node i in out and the angles to them in far.
func (m *Mesh) around(i int32, out *[8]int32, far *[8]float64) int {
	n := int32(len(m.cells))
	s := m.streets
	if i < n {
		nbs := m.neighbors[i]
		first := int(m.first[i])
		copy(out[:], nbs)
		copy(far[:], m.steps[first:first+len(nbs)])
		if s == nil {
			return len(nbs)
		}
		for k := range nbs {
			e := s.cellEdge[first+k]
			if s.edgeSlot[e] < 0 {
				continue
			}
			if s.edges[e][0] == i {
				out[k] = s.onEdge(n, e, int32(s.k)-1, 1)
			} else {
				out[k] = s.onEdge(n, e, 1, int32(s.k)-1)
			}
			far[k] = m.cells[i].Dist(m.place(out[k]))
		}
		return len(nbs)
	}
	j := (i - n) % int32(s.page)
	c := 0
	add := func(q int32) { out[c] = q; c++ }
	if use := s.owner[(i-n)/int32(s.page)]; use >= 0 {
		lo, hi := int32(s.k)-1-j, j+1
		add(s.onEdge(n, use, lo+1, hi-1))
		add(s.onEdge(n, use, lo-1, hi+1))
		for _, t := range s.edgeTris[use] {
			if t < 0 || s.triSlot[t] < 0 {
				continue
			}
			o := slices.Index(s.triEdge[t][:], use)
			a, b := (o+1)%3, (o+2)%3
			if a > b {
				a, b = b, a
			}
			var w [3]int32
			w[o], w[a], w[b] = 1, lo-1, hi
			add(s.corner(n, t, w))
			w[a], w[b] = lo, hi-1
			add(s.corner(n, t, w))
		}
	} else {
		q := s.coord[j]
		w := [3]int32{q[0], q[1], int32(s.k) - q[0] - q[1]}
		for a := range 3 {
			for b := range 3 {
				if a != b {
					v := w
					v[a]++
					v[b]--
					add(s.corner(n, -1-use, v))
				}
			}
		}
	}
	at := m.place(i)
	for k := range c {
		far[k] = at.Dist(m.place(out[k]))
	}
	return c
}

// nodeAt is the node next to dir, a place on cell c, with room to stand if there is one.
func (m *Mesh) nodeAt(dir mathx.Vec3, c int32) int32 {
	s := m.streets
	if s == nil {
		return c
	}
	best, bestCost := c, float64(dir.Dist(m.cells[c])*s.radius)+blind(s.gap[c])
	look := func(i int32) {
		if d := float64(dir.Dist(m.place(i))*s.radius) + blind(s.gap[i]); d < bestCost || d == bestCost && m.rank(i) < m.rank(best) {
			best, bestCost = i, d
		}
	}
	n := int32(len(m.cells))
	for k := range m.neighbors[c] {
		e := s.cellEdge[int(m.first[c])+k]
		if sl := s.edgeSlot[e]; sl >= 0 {
			for j := range int32(s.k - 1) {
				look(n + sl*int32(s.page) + j)
			}
		}
		for _, t := range s.edgeTris[e] {
			if t >= 0 && s.triSlot[t] >= 0 {
				for j := range int32(len(s.coord)) {
					look(n + s.triSlot[t]*int32(s.page) + j)
				}
			}
		}
	}
	return best
}

// blind is how much farther off another node may be than one with no room to stand.
func blind(gap float64) float64 {
	if gap > shut {
		return 0
	}
	return 2*latticeStep + shut - gap
}
