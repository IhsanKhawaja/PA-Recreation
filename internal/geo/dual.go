package geo

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

// Dual is the dual mesh of an icosphere triangulation: one tile per cell
// (hexagons, plus 12 pentagons on an icosphere), with one corner per
// triangle. Corners are the triangles' spherical circumcenters, so every
// tile is exactly the cell's spherical Voronoi region: a direction lies in
// tile c iff Locator.Nearest returns c (up to float ties on the borders).
// That keeps drawn tiles and nav cells the same thing.
//
// Pure and deterministic: the result depends only on the input slices.
type Dual struct {
	// Corners[t] is the unit corner shared by the three tiles of triangle t.
	Corners []mathx.Vec3
	// Tiles[c] lists the triangles (= corner indices) around cell c,
	// counter-clockwise seen from outside, starting at the lowest triangle index.
	Tiles [][]int32
	// Across[c][k] is the neighbor cell on the other side of tile c's edge
	// from corner Tiles[c][k] to corner Tiles[c][(k+1)%len].
	Across [][]int32
}

// NewDual builds the dual of a closed triangulation of the unit sphere.
// cells are unit vectors; tris are index triples wound counter-clockwise seen
// from outside (as planet.Icosphere and protocol.TerrainData give them).
func NewDual(cells []mathx.Vec3, tris []int32) *Dual {
	nt := len(tris) / 3
	d := &Dual{Corners: make([]mathx.Vec3, nt), Tiles: make([][]int32, len(cells)), Across: make([][]int32, len(cells))}
	// fan[v] holds, for each triangle (v, x, y) around v (CCW), x, y and the triangle.
	type wedge struct{ x, y, t int32 }
	fan := make([][]wedge, len(cells))
	for t := 0; t < nt; t++ {
		a, b, c := tris[3*t], tris[3*t+1], tris[3*t+2]
		A, B, C := cells[a], cells[b], cells[c]
		n := B.Sub(A).Cross(C.Sub(A)).Norm()
		if n.Dot(A.Add(B).Add(C)) < 0 {
			n = n.Scale(-1)
		}
		d.Corners[t] = n
		fan[a] = append(fan[a], wedge{b, c, int32(t)})
		fan[b] = append(fan[b], wedge{c, a, int32(t)})
		fan[c] = append(fan[c], wedge{a, b, int32(t)})
	}
	for v, ws := range fan {
		if len(ws) == 0 {
			continue
		}
		tiles := make([]int32, 0, len(ws))
		across := make([]int32, 0, len(ws))
		// ws is in triangle order, so ws[0] is the lowest triangle. Walk CCW:
		// the triangle after (v, x, y) is the one starting (v, y, ·).
		cur := ws[0]
		for range ws {
			tiles = append(tiles, cur.t)
			across = append(across, cur.y)
			next := -1
			for i, w := range ws {
				if w.x == cur.y {
					next = i
					break
				}
			}
			if next < 0 {
				break // open fan: not a closed mesh; the tile stays partial
			}
			cur = ws[next]
		}
		d.Tiles[v], d.Across[v] = tiles, across
	}
	return d
}
