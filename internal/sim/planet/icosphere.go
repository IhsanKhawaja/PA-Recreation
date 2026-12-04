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
	verts, tris := icosahedron()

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
	return finish(verts, tris)
}

// GeodesicVertexCount returns the number of vertices of a frequency-n
// geodesic sphere: 10·n² + 2. Frequency 2ˡ has as many as icosphere level l.
func GeodesicVertexCount(freq int) int { return 10*freq*freq + 2 }

// NewGeodesic builds a frequency-freq geodesic sphere (class I): every
// icosahedron face is cut into freq² triangles on a flat barycentric grid,
// then projected to the unit sphere. Unlike NewIcosphere's 4× steps this
// allows any cell count of the form 10·n² + 2 (T1: n = 45 gives 20252,
// about twice level 5's 10242). freq < 1 is treated as 1 (the icosahedron).
//
// Fully deterministic: the 12 corners come first, then vertices in face
// traversal order (a shared edge's vertices are created together the first
// time a face uses that edge, ordered from its lower corner index).
func NewGeodesic(freq int) *Icosphere {
	n := max(freq, 1)
	base, faces := icosahedron()
	verts := make([]mathx.Vec3, 0, GeodesicVertexCount(n))
	verts = append(verts, base...)
	tris := make([]int32, 0, 3*20*n*n)

	point := func(a, b, c int32, i, j int) mathx.Vec3 {
		u, v := float64(i)/float64(n), float64(j)/float64(n)
		return base[a].Scale(1 - u - v).Add(base[b].Scale(u)).Add(base[c].Scale(v)).Norm()
	}
	// Interior vertices of each edge, from the lower to the higher corner
	// index. Map lookups only (never iterated).
	edges := make(map[[2]int32][]int32, 30)
	edge := func(a, b int32) []int32 { // from a to b, n-1 entries
		lo, hi := min(a, b), max(a, b)
		e, ok := edges[[2]int32{lo, hi}]
		if !ok {
			e = make([]int32, n-1)
			for k := 1; k < n; k++ {
				e[k-1] = int32(len(verts))
				verts = append(verts, point(lo, hi, lo, k, 0))
			}
			edges[[2]int32{lo, hi}] = e
		}
		if a == lo {
			return e
		}
		r := slices.Clone(e)
		slices.Reverse(r)
		return r
	}

	// grid[i][j], i+j <= n: the vertex at a + (b-a)·i/n + (c-a)·j/n.
	grid := make([][]int32, n+1)
	for i := range grid {
		grid[i] = make([]int32, n+1-i)
	}
	for f := 0; f < len(faces); f += 3 {
		a, b, c := faces[f], faces[f+1], faces[f+2]
		ab, ac, bc := edge(a, b), edge(a, c), edge(b, c)
		grid[0][0], grid[n][0], grid[0][n] = a, b, c
		for k := 1; k < n; k++ {
			grid[k][0] = ab[k-1]   // a→b: j = 0
			grid[0][k] = ac[k-1]   // a→c: i = 0
			grid[n-k][k] = bc[k-1] // b→c: i+j = n
		}
		for i := 1; i < n; i++ {
			for j := 1; i+j < n; j++ {
				grid[i][j] = int32(len(verts))
				verts = append(verts, point(a, b, c, i, j))
			}
		}
		// Same winding as the face (a, b, c): counter-clockwise from outside.
		for i := 0; i < n; i++ {
			for j := 0; i+j < n; j++ {
				tris = append(tris, grid[i][j], grid[i+1][j], grid[i][j+1])
				if i+j < n-1 {
					tris = append(tris, grid[i+1][j], grid[i+1][j+1], grid[i][j+1])
				}
			}
		}
	}
	return finish(verts, tris)
}

// icosahedron returns the 12 unit vertices and 20 faces of the base solid.
func icosahedron() ([]mathx.Vec3, []int32) {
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
	return verts, tris
}

// finish builds the sorted neighbor lists and wraps the mesh.
func finish(verts []mathx.Vec3, tris []int32) *Icosphere {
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
