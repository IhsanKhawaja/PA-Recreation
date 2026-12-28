// Package vision is the fog-of-war rule shared by the sim, the AI and the
// client (G7): which terrain cells a unit with a given vision radius reveals.
//
// The sim keeps the authoritative per-team grid (sim/visibility.go) and
// filters snapshots with it. The client and the AI cannot import the sim, so
// they rebuild the viewer's own mask from its units in the snapshot with the
// same code (Stamper.Union) and the same cadence (Interval), which gives the
// same cells as the sim's grid. Like geo and placement it works on plain
// slices (protocol.TerrainData or planet.Planet), is deterministic, and
// imports only mathx.
package vision

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

// Interval is how many ticks apart the sim recomputes visibility. The sim
// updates right after a Step that leaves Tick a multiple of Interval (and at
// tick 0), so a snapshot whose Tick is a multiple of Interval shows the
// exact unit positions the current grid was computed from.
const Interval = 4

// Stamper finds the cells inside a vision radius on one body. It keeps
// scratch buffers, so it is not safe for concurrent use; make one per body
// (per goroutine).
type Stamper struct {
	cells     []mathx.Vec3
	neighbors [][]int32
	radius    float64 // the body's base radius: vision distances are measured on it

	mark  []uint32 // mark[c] == gen: c was reached in the current Cap call
	gen   uint32
	queue []int32

	// Union's scratch.
	by     []int32 // per reached cell: the eye it was reached through
	tested []uint32
	edge   []int32
	min    []float64 // per eye: minDot, as in Cap
}

// NewStamper returns a Stamper for a body with the given cell directions
// (unit vectors), adjacency and base radius.
func NewStamper(cells []mathx.Vec3, neighbors [][]int32, radius float64) *Stamper {
	return &Stamper{cells: cells, neighbors: neighbors, radius: radius, mark: make([]uint32, len(cells))}
}

// NumCells returns the number of cells of the body.
func (s *Stamper) NumCells() int { return len(s.cells) }

// Cap returns the cells a unit at cell start (direction dir, the unit's
// planet-local position normalized) sees with vision radius r: every cell
// whose center is within straight-line distance r of dir on a sphere of the
// body's base radius, reachable from start through such cells, plus start
// itself (so a tiny radius still reveals the unit's own cell). Altitude
// does not matter: air and orbital units see from the ground point under them.
//
// The result is a scratch slice owned by s, valid until the next call, in
// breadth-first order (deterministic for the same inputs).
func (s *Stamper) Cap(start int32, dir mathx.Vec3, r float64) []int32 {
	s.queue = s.queue[:0]
	if start < 0 || int(start) >= len(s.cells) {
		return s.queue
	}
	s.gen++
	if s.gen == 0 { // wrapped: old marks could collide with the new generation
		clear(s.mark)
		clear(s.tested)
		s.gen = 1
	}
	// Chord between unit vectors: |a-b|^2 = 2 - 2 a.b, so |a-b| <= k
	// exactly when a.b >= 1 - k^2/2, with k = r / radius.
	k := r / s.radius
	minDot := 1 - float64(k*k)/2
	s.mark[start] = s.gen
	s.queue = append(s.queue, start)
	for i := 0; i < len(s.queue); i++ {
		for _, n := range s.neighbors[s.queue[i]] {
			if s.mark[n] == s.gen {
				continue
			}
			s.mark[n] = s.gen
			if s.cells[n].Dot(dir) >= minDot {
				s.queue = append(s.queue, n)
			}
		}
	}
	return s.queue
}

// Eye is one unit's sight for Union: the arguments of a Cap call.
type Eye struct {
	Cell int32
	Dir  mathx.Vec3
	R    float64
}

// Union returns every cell that at least one eye sees: the same cells as all
// the eyes' Caps together, each once, in no particular order. For an army it
// is many times cheaper, because the caps overlap almost entirely: a cell
// inside the army is looked at once instead of once per unit.
//
// It floods outward from all the eyes at once, each cell remembering the eye
// it was reached through. A neighbor that eye cannot see goes on a list, and
// once the flood stops, every cell on it is tested against all the eyes. One
// that somebody sees starts the flood again from there. Nothing is missed: the
// mesh is a Delaunay triangulation, so from any cell an eye sees there is a
// chain of cells, each closer to that eye, down to the eye's own cell, and
// somewhere along it a reached cell touches an unreached one.
//
// The result is a scratch slice owned by s, valid until the next call.
func (s *Stamper) Union(eyes []Eye) []int32 {
	if s.by == nil {
		s.by, s.tested = make([]int32, len(s.cells)), make([]uint32, len(s.cells))
	}
	s.queue, s.edge, s.min = s.queue[:0], s.edge[:0], s.min[:0]
	s.gen++
	if s.gen == 0 {
		clear(s.mark)
		clear(s.tested)
		s.gen = 1
	}
	for i, e := range eyes {
		k := e.R / s.radius
		s.min = append(s.min, 1-float64(k*k)/2)
		if e.Cell < 0 || int(e.Cell) >= len(s.cells) || s.mark[e.Cell] == s.gen {
			continue
		}
		s.mark[e.Cell], s.by[e.Cell] = s.gen, int32(i)
		s.queue = append(s.queue, e.Cell)
	}
	next := 0
	flood := func() {
		for ; next < len(s.queue); next++ {
			c := s.queue[next]
			w := s.by[c]
			dir, least := eyes[w].Dir, s.min[w]
			for _, n := range s.neighbors[c] {
				if s.mark[n] == s.gen {
					continue
				}
				if s.cells[n].Dot(dir) >= least {
					s.mark[n], s.by[n] = s.gen, w
					s.queue = append(s.queue, n)
				} else if s.tested[n] != s.gen {
					s.tested[n] = s.gen
					s.edge = append(s.edge, n)
				}
			}
		}
	}
	flood()
	for k := 0; k < len(s.edge); k++ {
		c := s.edge[k]
		if s.mark[c] == s.gen {
			continue
		}
		p := s.cells[c]
		for i := range eyes {
			if e := &eyes[i]; p.Dot(e.Dir) >= s.min[i] && e.Cell >= 0 && int(e.Cell) < len(s.cells) {
				s.mark[c], s.by[c] = s.gen, int32(i)
				s.queue = append(s.queue, c)
				flood()
				break
			}
		}
	}
	return s.queue
}
