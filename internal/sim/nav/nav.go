// Package nav plans paths over a body's icosphere cells, per movement layer.
//
// A Mesh is built once per body at planet load. It precomputes per-layer
// passability (land = walkable: not water, not a cliff (T2); naval = Water) and connected-component labels,
// so a request for an unreachable target is answered without searching.
// FindPath runs A* over the cell neighbor graph with great-circle distance as
// both edge cost and heuristic, then string-pulls the result into a short list
// of waypoints joined by passable great-circle segments.
//
// Air and orbital layers never path: they get the target as their only waypoint.
//
// Pure, deterministic Go: no wall clock, no rand, no map iteration. Ties are
// broken by cell index. FindPath only reads the Mesh (its scratch buffers come
// from a pool), so any number of searches may run at once, each with the same
// result as on its own. SetAvoid must not run at the same time as a search.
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

// AvoidPenalty multiplies the cost of entering an avoided cell (SetAvoid):
// a path detours around a structure unless the detour is that many times
// longer than going through.
const AvoidPenalty = 10.0

// Hover is the movement class of what floats over land, water and lava alike,
// cliffs excepted. No unit is on it as a layer: over water a hovering unit counts
// as naval, elsewhere as land.
const Hover protocol.Layer = 64

// layerGraph is the passability and component labelling of one surface layer.
type layerGraph struct {
	passable []bool
	comp     []int32 // NoComponent for impassable cells
	ncomp    int32
	avoid    []bool // cells paths avoid (structures); nil until SetAvoid
	navoid   int    // number of avoided cells
}

// avoids reports whether paths avoid cell c.
func (g *layerGraph) avoids(c int32) bool { return g.navoid > 0 && g.avoid[c] }

// SetAvoid replaces the set of cells that paths on layer avoid: the cells
// under structures (T18). Entering one costs AvoidPenalty times as much, and
// smoothing never shortcuts across one, so paths go around structures but
// still go through when there is no other way (a walled-in base). Avoidance
// never changes passability or components. No-op for layers that never path.
func (m *Mesh) SetAvoid(layer protocol.Layer, cells []int32) {
	g := m.graph(layer)
	if g == nil {
		return
	}
	if g.avoid == nil {
		g.avoid = make([]bool, len(m.cells))
	} else {
		clear(g.avoid)
	}
	g.navoid = 0
	for _, c := range cells {
		if !g.avoid[c] {
			g.avoid[c] = true
			g.navoid++
		}
	}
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
	m.pool.New = func() any { return newSearch(n) }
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

// Clear reports whether a unit of layer can go straight from cell a to cell b, buildings aside.
func (m *Mesh) Clear(layer protocol.Layer, a, b int32) bool {
	g := m.graph(layer)
	if g == nil {
		return true
	}
	open := layerGraph{passable: g.passable}
	return m.lineOfSight(&open, a, b)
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

// Path is the result of a path request.
type Path struct {
	// Waypoints are the cells to steer to in order, after the start cell.
	// Consecutive waypoints (and the start to the first) are joined by
	// passable great-circle segments. The last waypoint is the goal, or the
	// closest reachable cell to it. Empty when already there or when the
	// layer has no passable cell at all.
	Waypoints []int32
	// Cells is the raw A* cell chain from the (possibly substituted) start to
	// the final cell, inclusive. Nil for layers that never path.
	Cells []int32
	// Reached is false when the requested goal was unreachable (or
	// impassable) and the path ends at the closest reachable cell instead.
	Reached bool
}

// FindPath plans a path for a unit on layer from cell from to cell to.
//
//   - Air/orbital/none: Waypoints = [to], Reached = true.
//   - If from is impassable (e.g. a land unit standing on a shoreline water
//     cell), the search starts from the nearest passable cell, which becomes
//     the first waypoint.
//   - If to is impassable or in another component, the path goes to the cell
//     of from's component closest to to (great-circle), and Reached is false.
//
// Call it once per move order and cache the result; it is not meant to run
// per tick.
func (m *Mesh) FindPath(layer protocol.Layer, from, to int32) Path {
	return m.FindPathNear(layer, from, to, 0)
}

// FindPathNear is FindPath for a unit that only has to get within reach of cell to, an
// angle: a builder or a gun works from there. The path ends at the cell in reach that
// is the shortest walk away, so nobody walks round a ledge to what is right above it.
func (m *Mesh) FindPathNear(layer protocol.Layer, from, to int32, reach float64) Path {
	g := m.graph(layer)
	if g == nil {
		return Path{Waypoints: []int32{to}, Reached: true}
	}

	start := from
	if !g.passable[start] {
		start = m.closestIn(g, m.cells[from], func(c int32) bool { return true })
		if start < 0 {
			return Path{} // no passable cell on this layer at all
		}
	}
	goal, reached := to, true
	if reach > 0 && !m.inReach(g, g.comp[start], to, reach) {
		reach = 0
	}
	if reach == 0 && g.comp[goal] != g.comp[start] {
		comp := g.comp[start]
		goal = m.closestIn(g, m.cells[to], func(c int32) bool { return g.comp[c] == comp })
		reached = false
	}

	s := m.pool.Get().(*search)
	cells := m.astar(s, g, start, goal, reach)
	m.pool.Put(s)
	if start != from {
		// Prepend the real start so smoothing's first segment begins where the unit is.
		cells = append([]int32{from}, cells...)
	}
	return Path{Waypoints: m.smooth(g, cells, start != from), Cells: cells, Reached: reached}
}

// inReach reports whether a cell of component comp is within reach (an angle) of cell to.
func (m *Mesh) inReach(g *layerGraph, comp, to int32, reach float64) bool {
	least, at := mathx.Cos(reach), m.cells[to]
	for c, k := range g.comp {
		if k == comp && m.cells[c].Dot(at) >= least {
			return true
		}
	}
	return false
}

// FindPathDir is FindPath for planet-local directions or positions.
func (m *Mesh) FindPathDir(layer protocol.Layer, from, to mathx.Vec3) Path {
	return m.FindPath(layer, m.loc.Nearest(from), m.loc.Nearest(to))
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
