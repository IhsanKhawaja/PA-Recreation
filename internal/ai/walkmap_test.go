package ai

import (
	"container/heap"
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// The search gives exactly what the plain one it replaced gives, for every
// kind of start.
func TestWalkMap(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.Cliffs = true
	td, _ := sim.New(cfg).Terrain(1)
	p := New(1, td)
	for start := int32(0); int(start) < len(td.Cells); start += 997 {
		got, want := p.landDistances(start), plainDistances(p, start)
		for c := range want {
			if got[c] != want[c] {
				t.Fatalf("from %d to %d: %v, want %v", start, c, got[c], want[c])
			}
		}
	}
}

func BenchmarkLandDistances(b *testing.B) {
	cfg := sim.DefaultConfig()
	cfg.Cliffs, cfg.Freq = true, 80
	td, _ := sim.New(cfg).Terrain(1)
	p := New(1, td)
	start := int32(0)
	for td.Water[start] {
		start++
	}
	b.Run("plain", func(b *testing.B) {
		for b.Loop() {
			plainDistances(p, start)
		}
	})
	b.Run("walkMap", func(b *testing.B) {
		p.landDistances(start)
		for b.Loop() {
			p.landDistances(start)
		}
	})
}

func plainDistances(p *Player, start int32) []float64 {
	dist := make([]float64, len(p.td.Cells))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	if p.td.Water[start] {
		return dist
	}
	cliff := p.td.Cliff
	dist[start] = 0
	h := &cellHeap{{start, 0}}
	for h.Len() > 0 {
		cur := heap.Pop(h).(cellDist)
		if cur.d > dist[cur.c] {
			continue // stale entry
		}
		for _, n := range p.td.Neighbors[cur.c] {
			if p.td.Water[n] || cliff != nil && cliff[n] {
				continue
			}
			if d := cur.d + float64(p.td.Cells[cur.c].AngleTo(p.td.Cells[n])*p.td.Radius); d < dist[n] {
				dist[n] = d
				heap.Push(h, cellDist{n, d})
			}
		}
	}
	return dist
}

type cellDist struct {
	c int32
	d float64
}

// cellHeap is a min-heap of cellDist by distance, then cell index.
type cellHeap []cellDist

func (h cellHeap) Len() int { return len(h) }
func (h cellHeap) Less(i, j int) bool {
	return h[i].d < h[j].d || h[i].d == h[j].d && h[i].c < h[j].c
}
func (h cellHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *cellHeap) Push(x any)   { *h = append(*h, x.(cellDist)) }
func (h *cellHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
