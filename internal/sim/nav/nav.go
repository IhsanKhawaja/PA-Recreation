// Package nav plans paths over a body's icosphere cells, per movement layer.
//
// A Mesh is built once per body at planet load. It precomputes per-layer
// passability (land = walkable: not water, not a cliff (T2); naval = Water) and connected-component labels,
// so a request for an unreachable target is answered without searching.
// Plan runs A* over the cell neighbor graph, and a finer one between buildings
// (streets.go), with great-circle distance as both edge cost and heuristic. Its ways are
// string-pulled into a short list of waypoints joined by passable great-circle segments.
//
// Air and orbital layers never path: they get the target as their only waypoint.
//
// Pure, deterministic Go: no wall clock, no rand, no map iteration. Ties are
// broken by cell index. Plan only reads the Mesh (its scratch buffers come
// from a pool), so any number of searches may run at once, each with the same
// result as on its own. SetBlocks must not run at the same time as a search.
package nav

import (
	"math"
	"slices"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// NoComponent is the component label of an impassable cell.
const NoComponent int32 = -1

// maxSegment caps the angle between consecutive smoothed waypoints, so a
// segment never approaches an antipodal (ill-defined) great circle.
const maxSegment = math.Pi / 2

// Hover is the movement class of what floats over land, water and lava alike,
// cliffs excepted. No unit is on it as a layer: over water a hovering unit counts
// as naval, elsewhere as land.
const Hover protocol.Layer = 64

// layerGraph is the passability and component labelling of one surface layer.
type layerGraph struct {
	passable []bool
	comp     []int32 // NoComponent for impassable cells
	ncomp    int32
}

// Mesh is the navigation data of one body.
type Mesh struct {
	cells     []mathx.Vec3
	neighbors [][]int32
	loc       *geo.Locator
	land      layerGraph
	naval     layerGraph
	hover     layerGraph

	// steps are the great-circle angles to each cell's neighbors, in
	// neighbors' order; cell c's start at first[c].
	steps []float64
	first []int32

	streets *streets // the ground between buildings (SetBlocks); nil without any

	pool sync.Pool // *search
}

// FromPlanet builds the navigation mesh of a generated planet.
// Land units may not stand on cliff cells (T2); naval units only on water (not lava, PD-4).
func FromPlanet(pl *planet.Planet) *Mesh {
	return newMesh(pl.Cells, pl.Neighbors, pl.LandWalkable(), pl.Naval(), pl.Water, pl.Locator())
}

// New builds a navigation mesh from plain per-cell data. cells are unit
// vectors, neighbors the (sorted) adjacency lists, water the per-cell water
// flag. loc may be nil, in which case one is built (without triangles, which
// nav does not need).
func New(cells []mathx.Vec3, neighbors [][]int32, water []bool, loc *geo.Locator) *Mesh {
	land := make([]bool, len(cells))
	for i, w := range water {
		land[i] = !w
	}
	return NewLayers(cells, neighbors, land, water, loc)
}

// NewLayers is New with explicit per-layer passability: land[i] (a land unit
// may stand on cell i) and naval[i]. They need not be complements: cliff
// cells (T2) are neither.
func NewLayers(cells []mathx.Vec3, neighbors [][]int32, land, naval []bool, loc *geo.Locator) *Mesh {
	return newMesh(cells, neighbors, land, naval, naval, loc)
}

// newMesh is NewLayers with the water there is, lava too, which hovering units cross.
func newMesh(cells []mathx.Vec3, neighbors [][]int32, land, naval, water []bool, loc *geo.Locator) *Mesh {
	if loc == nil {
		loc = geo.NewLocator(cells, neighbors, nil)
	}
	m := &Mesh{cells: cells, neighbors: neighbors, loc: loc}
	m.land = m.label(slices.Clone(land))
	m.naval = m.label(slices.Clone(naval))
	over := slices.Clone(land)
	for i, w := range water {
		over[i] = over[i] || w
	}
	m.hover = m.label(over)

	n := len(cells)
	m.first = make([]int32, n)
	for i, c := range cells {
		m.first[i] = int32(len(m.steps))
		for _, nb := range neighbors[i] {
			m.steps = append(m.steps, arc(c, cells[nb]))
		}
	}
	m.pool.New = func() any { return new(search) }
	return m
}

// label assigns connected-component IDs by BFS in cell order, so labels are
// deterministic: component 0 contains the lowest-index passable cell.
func (m *Mesh) label(passable []bool) layerGraph {
	comp := make([]int32, len(passable))
	for i := range comp {
		comp[i] = NoComponent
	}
	var next int32
	queue := make([]int32, 0, 64)
	for start := range passable {
		if !passable[start] || comp[start] != NoComponent {
			continue
		}
		comp[start] = next
		queue = append(queue[:0], int32(start))
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			for _, nb := range m.neighbors[c] {
				if passable[nb] && comp[nb] == NoComponent {
					comp[nb] = next
					queue = append(queue, nb)
				}
			}
		}
		next++
	}
	return layerGraph{passable: passable, comp: comp, ncomp: next}
}

// graph returns the layer's graph, or nil for layers that never path.
func (m *Mesh) graph(layer protocol.Layer) *layerGraph {
	switch layer {
	case protocol.LayerLand:
		return &m.land
	case protocol.LayerNaval:
		return &m.naval
	case Hover:
		return &m.hover
	}
	return nil
}

// Clear reports whether a unit of layer that needs size world units of room to each side can
// go straight from a to c instead of by b: over ground it can walk on, and no closer
// to a building than it needs or a, b and c are anyway.
func (m *Mesh) Clear(layer protocol.Layer, a, b, c Start, size float64) bool {
	g := m.graph(layer)
	if g == nil {
		return true
	}
	from, to := spot(a), spot(c)
	return m.lineOfSight(g, from, to, size, []spot{from, spot(b), to})
}

// NumCells returns the number of cells.
func (m *Mesh) NumCells() int { return len(m.cells) }

// Locator returns the spatial index used for line-of-sight checks.
func (m *Mesh) Locator() *geo.Locator { return m.loc }

// Paths reports whether units on layer use the cell graph (land, naval and hovering).
func Paths(layer protocol.Layer) bool {
	return layer == protocol.LayerLand || layer == protocol.LayerNaval || layer == Hover
}

// Passable reports whether a unit on layer may stand on cell. Layers that
// never path (air, orbital) can be anywhere.
func (m *Mesh) Passable(layer protocol.Layer, cell int32) bool {
	g := m.graph(layer)
	return g == nil || g.passable[cell]
}

// Component returns cell's connected-component label on layer, or
// NoComponent if the cell is impassable or the layer never paths.
func (m *Mesh) Component(layer protocol.Layer, cell int32) int32 {
	if g := m.graph(layer); g != nil {
		return g.comp[cell]
	}
	return NoComponent
}

// NumComponents returns the number of connected components on layer.
func (m *Mesh) NumComponents(layer protocol.Layer) int {
	if g := m.graph(layer); g != nil {
		return int(g.ncomp)
	}
	return 0
}

// Reachable reports, in O(1), whether a unit on layer can walk from a to b.
func (m *Mesh) Reachable(layer protocol.Layer, a, b int32) bool {
	g := m.graph(layer)
	if g == nil {
		return true
	}
	return g.comp[a] != NoComponent && g.comp[a] == g.comp[b]
}

// Start is where a unit is: a unit direction, and the cell it is on.
type Start struct {
	At   mathx.Vec3
	Cell int32
}

// Goal is what units of one size have to get to.
type Goal struct {
	Layer protocol.Layer // their movement class; it must be one that paths
	At    mathx.Vec3     // unit direction
	Cell  int32          // the cell At is on
	Reach float64        // so close to the middle of Cell will do, an angle; 0 = all the way
	Size  float64        // the room they need to each side, world units
}

// Way is how one unit gets to a goal.
type Way struct {
	// Points are the directions to steer to in order, after the start, and Cells the cells
	// they are on. Consecutive ones are joined by passable great-circle segments. The
	// last is the goal, or the middle of the closest cell to it that can be reached.
	// Empty when the layer has no passable cell at all.
	Points []mathx.Vec3
	Cells  []int32
	// Reached is false when the goal could not be reached (or stood on) and the way
	// ends at the closest reachable cell instead.
	Reached bool

	nodes []int32 // the cells that the search went over
}

// Plan holds the ways of many units to one goal: one search, however many they are.
type Plan struct {
	m      *Mesh
	g      *layerGraph
	goal   Goal
	starts []Start
	parts  []planPart
	part   []int32 // per start: which of parts it belongs to, -1 = nowhere to go
	from   []int32 // per start: the node its way begins at
}

// planPart is the search for the starts on one stretch of connected ground.
type planPart struct {
	comp    int32
	s       *search
	end     spot
	reached bool
}

// Plan searches the ways from every start to goal.
//
//   - From a cell that can't be stood on (e.g. a land unit standing on a shoreline water
//     cell), a way leads to the nearest passable cell first.
//   - If the goal can't be stood on or is on ground that isn't connected with a start's, that
//     way goes to the cell closest to it (great-circle) that is, and Reached is false.
//   - With Goal.Reach a way ends at the place in reach that is the shortest walk away, so
//     nobody walks round a ledge to what is right above it.
//
// Call Way for each start and then Release.
func (m *Mesh) Plan(goal Goal, starts []Start) *Plan {
	g := m.graph(goal.Layer)
	p := &Plan{m: m, g: g, goal: goal, starts: starts, part: make([]int32, len(starts)), from: make([]int32, len(starts))}
	for i, st := range starts {
		at := st
		if !g.passable[at.Cell] {
			at.Cell = m.closestIn(g, m.cells[st.Cell], func(int32) bool { return true })
			if at.Cell < 0 {
				p.part[i] = -1 // no passable cell on this layer at all
				continue
			}
			at.At = m.cells[at.Cell]
		}
		p.from[i] = m.nodeOn(g, at.At, at.Cell)
		comp := g.comp[at.Cell]
		k := slices.IndexFunc(p.parts, func(q planPart) bool { return q.comp == comp })
		if k < 0 {
			k = len(p.parts)
			p.parts = append(p.parts, planPart{comp: comp})
		}
		p.part[i] = int32(k)
	}
	for k := range p.parts {
		q := &p.parts[k]
		var ends []seed
		if goal.Reach > 0 {
			ends = m.inReach(g, q.comp, goal)
			q.reached = len(ends) > 0
		}
		if len(ends) == 0 {
			q.end, q.reached = spot{goal.At, goal.Cell}, g.comp[goal.Cell] == q.comp
			if !q.reached {
				c := m.closestIn(g, m.cells[goal.Cell], func(c int32) bool { return g.comp[c] == q.comp })
				q.end = spot{m.cells[c], c}
			}
			ends = append(ends, seed{node: m.nodeOn(g, q.end.At, q.end.Cell)})
		} else {
			q.end.Cell = -1 // wherever its way ends
		}
		var from []int32
		for i := range starts {
			if p.part[i] == int32(k) {
				from = append(from, p.from[i])
			}
		}
		q.s = m.pool.Get().(*search)
		m.spread(q.s, g, ends, from, goal.Size)
	}
	return p
}

// Way is the way of start i. Any number of these may run at once.
func (p *Plan) Way(i int) Way {
	if p.part[i] < 0 {
		return Way{}
	}
	m, q := p.m, &p.parts[p.part[i]]
	st := p.starts[i]
	out := Way{Reached: q.reached}
	way := []spot{{st.At, st.Cell}}
	for c := p.from[i]; c >= 0; c = q.s.parent[c] {
		out.nodes = append(out.nodes, m.ground(c))
		if at := m.place(c); at != way[len(way)-1].At {
			way = append(way, spot{at, m.ground(c)})
		}
	}
	if q.end.Cell >= 0 && q.end.At != way[len(way)-1].At {
		way = append(way, q.end)
	}
	last := way[len(way)-1]
	for _, w := range m.smooth(p.g, way, p.goal.Size, !p.g.passable[st.Cell]) {
		out.Points, out.Cells = append(out.Points, w.At), append(out.Cells, w.Cell)
	}
	if len(out.Points) == 0 {
		out.Points, out.Cells = append(out.Points, last.At), append(out.Cells, last.Cell)
	}
	return out
}

// Release gives the plan's memory back. No Way after that.
func (p *Plan) Release() {
	for i := range p.parts {
		p.m.pool.Put(p.parts[i].s)
	}
	p.parts = nil
}

// nodeOn is nodeAt on ground that g can walk on, as cell c is.
func (m *Mesh) nodeOn(g *layerGraph, dir mathx.Vec3, c int32) int32 {
	if i := m.nodeAt(dir, c); g.passable[m.ground(i)] {
		return i
	}
	return c
}

// inReach lists the nodes of component comp that are near enough to goal to end a way at.
// Places without room to stand are only taken when they save a walk.
func (m *Mesh) inReach(g *layerGraph, comp int32, goal Goal) []seed {
	least, at := mathx.Cos(goal.Reach), m.cells[goal.Cell]
	var out []seed
	add := func(i int32) {
		cost := 0.0
		if m.streets != nil {
			cost = float64(standing*(toll(m.room(i), goal.Size)-1)) / m.streets.radius
		}
		out = append(out, seed{i, cost})
	}
	queue := []int32{goal.Cell}
	seen := map[int32]bool{goal.Cell: true} // looked up only
	done := map[int32]bool{}                // the same, slots
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if g.comp[c] == comp {
			add(c)
		}
		if s := m.streets; s != nil {
			slot := func(k int32, n int) {
				if k < 0 || done[k] {
					return
				}
				done[k] = true
				for j := range int32(n) {
					i := int32(len(m.cells)) + k*int32(s.page) + j
					if g.comp[m.ground(i)] == comp && m.place(i).Dot(at) >= least {
						add(i)
					}
				}
			}
			for k := range m.neighbors[c] {
				e := s.cellEdge[int(m.first[c])+k]
				slot(s.edgeSlot[e], s.k-1)
				for _, t := range s.edgeTris[e] {
					if t >= 0 {
						slot(s.triSlot[t], len(s.coord))
					}
				}
			}
		}
		for _, nb := range m.neighbors[c] {
			if !seen[nb] && m.cells[nb].Dot(at) >= least {
				seen[nb] = true
				queue = append(queue, nb)
			}
		}
	}
	return out
}

// standing is how far a unit walks, world units, for each toll it saves where it stops.
const standing = 3.0

// Path is a way over cells.
type Path struct {
	Waypoints []int32 // Way.Cells, but empty for a unit that is there already
	Cells     []int32 // the cells that the search went over, from the start to the end; nil for layers that never path
	Reached   bool
}

// FindPath is the way of one small unit from the middle of cell from to that of cell to.
// Air, orbital and none go straight.
func (m *Mesh) FindPath(layer protocol.Layer, from, to int32) Path {
	if m.graph(layer) == nil {
		return Path{Waypoints: []int32{to}, Reached: true}
	}
	p := m.Plan(Goal{Layer: layer, At: m.cells[to], Cell: to}, []Start{{m.cells[from], from}})
	defer p.Release()
	w := p.Way(0)
	out := Path{Cells: w.nodes, Reached: w.Reached}
	if len(w.nodes) > 0 && w.nodes[0] != from {
		out.Cells = append([]int32{from}, w.nodes...)
	}
	if len(out.Cells) > 1 {
		out.Waypoints = w.Cells
	}
	return out
}

// closestIn returns the passable cell accepted by keep that is closest to dir
// (largest dot product, ties to the lowest index), or -1 if none. O(cells).
func (m *Mesh) closestIn(g *layerGraph, dir mathx.Vec3, keep func(int32) bool) int32 {
	best, bestDot := int32(-1), math.Inf(-1)
	for i, p := range g.passable {
		c := int32(i)
		if !p || !keep(c) {
			continue
		}
		if d := m.cells[c].Dot(dir); d > bestDot {
			best, bestDot = c, d
		}
	}
	return best
}
