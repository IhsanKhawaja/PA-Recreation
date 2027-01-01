package ai

import (
	"container/heap"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// walkMap is a body's cells as a graph for walking: from each walkable land
// cell to its walkable neighbors. The AI searches a whole planet several times
// a minute (landDistances), and on a large one working out the 380,000 edge
// lengths each time took longer than the search itself.
//
// The graph itself is the same for every computer player (sharing.go).
type walkMap struct {
	*walkGraph
	open []edge // the search's heap, reused
}

type walkGraph struct {
	first []int32 // cell c's edges are edges[first[c]:first[c+1]]
	edges []edge
	water []bool // the body's
}

type edge struct {
	d float64 // length; in the heap: distance from the start
	c int32
}

func newWalkMap(td *protocol.TerrainData) *walkMap {
	return &walkMap{walkGraph: graphs.of(td, newWalkGraph)}
}

func newWalkGraph(td *protocol.TerrainData) *walkGraph {
	m := &walkGraph{first: make([]int32, len(td.Cells)+1), water: td.Water}
	blocked := func(c int32) bool { return td.Water[c] || td.Cliff != nil && td.Cliff[c] }
	for c := range td.Cells {
		if !td.Water[c] { // a search may start on a cliff
			for _, n := range td.Neighbors[c] {
				if !blocked(n) {
					m.edges = append(m.edges, edge{float64(td.Cells[c].AngleTo(td.Cells[n]) * td.Radius), n})
				}
			}
		}
		m.first[c+1] = int32(len(m.edges))
	}
	m.edges = slices.Clip(m.edges)
	return m
}

// before is the heap's order: by distance, then by cell, so the result doesn't
// depend on how the heap is built.
func (e edge) before(o edge) bool { return e.d < o.d || e.d == o.d && e.c < o.c }

// cheapest is the cheapest walk from cell start to goal where ground costs price[c] a unit of length:
// per cell, the one before it on the way; nil if there is no way.
func (m *walkMap) cheapest(start, goal int32, price []float64) []int32 {
	if m.water[start] {
		return nil
	}
	dist, prev := make([]float64, len(m.first)-1), make([]int32, len(m.first)-1)
	for i := range dist {
		dist[i], prev[i] = math.Inf(1), -1
	}
	dist[start] = 0
	h := edgeHeap(append(m.open[:0], edge{0, start}))
	defer func() { m.open = h }()
	for len(h) > 0 {
		cur := heap.Pop(&h).(edge)
		if cur.c == goal {
			return prev
		}
		if cur.d > dist[cur.c] {
			continue
		}
		for _, e := range m.edges[m.first[cur.c]:m.first[cur.c+1]] {
			if d := cur.d + float64(e.d*price[e.c]); d < dist[e.c] {
				dist[e.c], prev[e.c] = d, cur.c
				heap.Push(&h, edge{d, e.c})
			}
		}
	}
	return nil
}

// edgeHeap is a container/heap of edges, for searches that are rare.
type edgeHeap []edge

func (h edgeHeap) Len() int           { return len(h) }
func (h edgeHeap) Less(i, j int) bool { return h[i].before(h[j]) }
func (h edgeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *edgeHeap) Push(x any)        { *h = append(*h, x.(edge)) }
func (h *edgeHeap) Pop() any {
	old := *h
	e := old[len(old)-1]
	*h = old[:len(old)-1]
	return e
}

// from returns, per cell, the shortest walk from cell start (+Inf if there is none).
func (m *walkMap) from(start int32) []float64 {
	dist := make([]float64, len(m.first)-1)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	if m.water[start] {
		return dist
	}
	dist[start] = 0
	h := append(m.open[:0], edge{0, start})
	for len(h) > 0 {
		cur := h[0]
		last := h[len(h)-1]
		h = h[:len(h)-1]
		if len(h) > 0 { // sift last down from the top
			i := 0
			for {
				k := 2*i + 1
				if k >= len(h) {
					break
				}
				if k+1 < len(h) && h[k+1].before(h[k]) {
					k++
				}
				if !h[k].before(last) {
					break
				}
				h[i] = h[k]
				i = k
			}
			h[i] = last
		}
		if cur.d > dist[cur.c] {
			continue // stale entry
		}
		for _, e := range m.edges[m.first[cur.c]:m.first[cur.c+1]] {
			d := cur.d + e.d
			if d >= dist[e.c] {
				continue
			}
			dist[e.c] = d
			h = append(h, edge{})
			i := len(h) - 1
			for next := (edge{d, e.c}); ; {
				up := (i - 1) / 2
				if i == 0 || !next.before(h[up]) {
					h[i] = next
					break
				}
				h[i] = h[up]
				i = up
			}
		}
	}
	m.open = h
	return dist
}
