package planet

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Icosphere is a subdivided icosahedron projected onto the unit sphere.
// Its vertices are the planet's cells: 12 have 5 neighbors, the rest 6.
type Icosphere struct {
	Verts     []mathx.Vec3 // unit vectors
	Triangles []int32      // index triples, counter-clockwise seen from outside
	Neighbors [][]int32    // per vertex, sorted ascending
}

// VertexCount returns the number of vertices of an icosphere at level n: 10·4ⁿ + 2.
func VertexCount(level int) int { return 10*(1<<(2*level)) + 2 }

// NewIcosphere builds an icosphere with the given subdivision level (0 = icosahedron).
// The output is fully deterministic: vertex order follows face traversal order.
func NewIcosphere(level int) *Icosphere {
	t := (1 + math.Sqrt(5)) / 2
	verts := []mathx.Vec3{
		{X: -1, Y: t}, {X: 1, Y: t}, {X: -1, Y: -t}, {X: 1, Y: -t},
		{Y: -1, Z: t}, {Y: 1, Z: t}, {Y: -1, Z: -t}, {Y: 1, Z: -t},
		{X: t, Z: -1}, {X: t, Z: 1}, {X: -t, Z: -1}, {X: -t, Z: 1},
	}
	for i := range verts {
		verts[i] = verts[i].Norm()
	}
	tris := []int32{
		0, 11, 5, 0, 5, 1, 0, 1, 7, 0, 7, 10, 0, 10, 11,
		1, 5, 9, 5, 11, 4, 11, 10, 2, 10, 7, 6, 7, 1, 8,
		3, 9, 4, 3, 4, 2, 3, 2, 6, 3, 6, 8, 3, 8, 9,
		4, 9, 5, 2, 4, 11, 6, 2, 10, 8, 6, 7, 9, 8, 1,
	}

	for l := 0; l < level; l++ {
		// Map lookups only (never iterated), so the result does not depend on map order.
		mid := make(map[[2]int32]int32, len(tris))
		midpoint := func(a, b int32) int32 {
			key := [2]int32{min(a, b), max(a, b)}
			if i, ok := mid[key]; ok {
				return i
			}
			i := int32(len(verts))
			verts = append(verts, verts[a].Add(verts[b]).Norm())
			mid[key] = i
			return i
		}
		next := make([]int32, 0, len(tris)*4)
		for f := 0; f < len(tris); f += 3 {
			a, b, c := tris[f], tris[f+1], tris[f+2]
			ab, bc, ca := midpoint(a, b), midpoint(b, c), midpoint(c, a)
			next = append(next, a, ab, ca, b, bc, ab, c, ca, bc, ab, bc, ca)
		}
		tris = next
	}

	nb := make([][]int32, len(verts))
	link := func(a, b int32) {
		if !slices.Contains(nb[a], b) {
			nb[a] = append(nb[a], b)
		}
	}
	for f := 0; f < len(tris); f += 3 {
		a, b, c := tris[f], tris[f+1], tris[f+2]
		link(a, b)
		link(b, a)
		link(b, c)
		link(c, b)
		link(c, a)
		link(a, c)
	}
	for i := range nb {
		slices.Sort(nb[i])
	}
	return &Icosphere{Verts: verts, Triangles: tris, Neighbors: nb}
}
