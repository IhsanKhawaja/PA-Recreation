package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Hex-tile terrain (V6). Each icosphere cell is drawn as one flat-colored
// tile of the dual mesh (geo.Dual: hexagons plus 12 pentagons). Tile corners
// are the cells' Voronoi corners, so a drawn tile is exactly the set of
// directions whose nearest cell (geo.Locator.Nearest, which the sim and the
// fog use) is that cell. Colors come from discrete biome bands; nothing is
// interpolated across or between tiles (every tile has its own vertices).
//
// Land keeps the smooth heights: each land tile is cut from the smooth
// triangles (the kite of each triangle nearest its cell), so the land
// surface is exactly the pre-V6 mesh and sim-snapped units sit on it
// unchanged. Water tiles are flat at sea level, with a short wall where
// land meets them.
//
// The detailed look (look.go) draws a smoother ground of its own instead of
// the tiles; tileSurface answers for that one then (setFine).
//
// Everything here is pure (no raylib): planetmesh.go uploads the chunks.

// liftLocal moves a planet-local position on body (snapped by the sim to
// the smooth surface) onto the drawn tiles. Bodies without terrain, and
// units in transit (body 0), are left alone.
func (a *App) liftLocal(body protocol.BodyID, local mathx.Vec3) mathx.Vec3 {
	return a.liftNear(body, local, &a.liftHint) // the previous unit's cell, so nearby units start the walk close
}

// liftNear is liftLocal with the cell to begin looking at, which it moves on to where it finds local.
func (a *App) liftNear(body protocol.BodyID, local mathx.Vec3, hint *int32) mathx.Vec3 {
	if body == 0 {
		return local
	}
	for _, pm := range a.planets {
		if pm.body == body && pm.tiles != nil {
			return pm.liftNear(local, hint)
		}
	}
	return local
}

// biome is a discrete terrain color band.
type biome uint8

const (
	biomeDeep biome = iota
	biomeShallow
	biomeBeach
	biomeGrass
	biomeHills
	biomeRock
	biomeSnow
)

var biomeColors = [...]mathx.Vec3{
	biomeDeep:    mathx.V3(20, 52, 112),
	biomeShallow: mathx.V3(58, 132, 192),
	biomeBeach:   mathx.V3(214, 200, 140),
	biomeGrass:   mathx.V3(84, 146, 62),
	biomeHills:   mathx.V3(118, 104, 70),
	biomeRock:    mathx.V3(126, 124, 120),
	biomeSnow:    mathx.V3(240, 242, 246),
}

// cliffColor is the dark rock of a cliff rim tile (T2): the top of each
// terrace step, where land units can't go, reads as a dark edge line.
var cliffColor = mathx.V3(66, 54, 44)

// Band edges. Water: depth below sea level as a fraction of the deepest
// point. Land: height above sea level as a fraction of the highest peak.
const (
	bandShallow = 0.30 // depth < this: shallow
	bandBeach   = 0.04 // land height < this: beach
	bandGrass   = 0.45
	bandHills   = 0.68
	bandRock    = 0.86 // above: snow
)

// biomeOf classifies one cell: ground radius h on a body with sea level sea
// and ground radii in [minH, maxH].
func biomeOf(h, sea, minH, maxH float64, water bool) biome {
	if water {
		if (sea-h)/math.Max(sea-minH, 1e-9) < bandShallow {
			return biomeShallow
		}
		return biomeDeep
	}
	t := (h - sea) / math.Max(maxH-sea, 1e-9)
	switch {
	case t < bandBeach:
		return biomeBeach
	case t < bandGrass:
		return biomeGrass
	case t < bandHills:
		return biomeHills
	case t < bandRock:
		return biomeRock
	}
	return biomeSnow
}

// cellColors returns each cell's band color, in the colors of its kind of
// planet; cliff rim cells (T2) are cliffColor.
func cellColors(td *protocol.TerrainData) [][3]uint8 {
	out := make([][3]uint8, len(td.Cells))
	if len(td.Heights) == 0 {
		return out
	}
	minH, maxH := slices.Min(td.Heights), slices.Max(td.Heights)
	for i, h := range td.Heights {
		col := biomeColors[biomeOf(h, td.SeaLevel, minH, maxH, td.Water[i])]
		if td.Cliff != nil && td.Cliff[i] {
			col = cliffColor
		}
		col = kindColor(td, i, col)
		out[i] = [3]uint8{byteOf(col.X), byteOf(col.Y), byteOf(col.Z)}
	}
	return out
}

// kindColor is what the usual color col of cell i becomes on td's kind of planet.
func kindColor(td *protocol.TerrainData, i int, col mathx.Vec3) mathx.Vec3 {
	cliff := td.Cliff != nil && td.Cliff[i]
	switch k := td.Look.Kind; {
	case td.Ground != nil && td.Ground[i] != td.Heights[i]: // a platform
		return mathx.V3(118, 128, 142)
	case lookgen.IsAsteroid(td):
		return moonLand(col).Lerp(mathx.V3(92, 82, 72), 0.72)
	case k == protocol.KindMoon && !td.Water[i]:
		return moonLand(col)
	case k == protocol.KindVolcano && td.Water[i]:
		return mathx.V3(226, 84, 22)
	case k == protocol.KindVolcano:
		return col.Scale(0.35).Add(mathx.V3(14, 8, 8))
	case k == protocol.KindGas:
		t := 0.5 + 0.5*math.Sin(td.Cells[i].Y*17+1.5*math.Sin(td.Cells[i].X*3))
		return mathx.V3(196, 150, 104).Lerp(mathx.V3(236, 214, 178), t)
	case k == protocol.KindMetal && !cliff && !td.Water[i]:
		return moonLand(col).Lerp(mathx.V3(112, 120, 130), 0.8)
	case td.Water[i] || cliff:
	case k == protocol.KindDesert:
		return col.Lerp(mathx.V3(214, 170, 104), 0.75)
	case k == protocol.KindIce:
		return col.Lerp(mathx.V3(226, 236, 246), 0.75)
	case k == protocol.KindLush:
		return col.Lerp(mathx.V3(46, 122, 44), 0.6)
	}
	return col
}

// Vertex kinds, for coloring.
const (
	kindTop  uint8 = iota // the tile's face
	kindWall              // a side wall
)

const (
	wallShade    = 0.72 // walls are a little darker than the face
	wallSkirt    = 0.05 // walls reach this far below the lower tile, hiding hairline cracks
	maxChunkVert = 65000
)

// tileSurface is the rendered terrain surface of one body, for building the
// mesh and for queries (decals, picking, unit lift). Read-only after newTileSurface.
type tileSurface struct {
	td      *protocol.TerrainData
	loc     *geo.Locator
	dual    *geo.Dual
	surface []float64 // max(height, sea level) per cell
	flat    []bool    // cell is drawn flat at surface[c] (water); else cut from the smooth triangles
	minR    float64
	maxR    float64
	fine    *lookgen.Surface // the detailed look's ground, drawn in place of the tiles; nil in Classic
	tris    []groundTri      // with fine: the triangles it is cut from, for a groundWalk
}

func newTileSurface(td *protocol.TerrainData, loc *geo.Locator, surface []float64) *tileSurface {
	ts := &tileSurface{td: td, loc: loc, dual: geo.NewDual(td.Cells, td.Triangles), surface: surface, flat: slices.Clone(td.Water)}
	ts.minR, ts.maxR = math.Inf(1), 0
	for _, r := range surface {
		ts.minR, ts.maxR = min(ts.minR, r), max(ts.maxR, r)
	}
	return ts
}

// setFine makes f the drawn ground.
func (ts *tileSurface) setFine(f *lookgen.Surface) {
	ts.fine = f
	if ts.tris == nil {
		ts.tris = groundTris(ts.td)
	}
	lo, hi := f.Range()
	ts.minR, ts.maxR = max(lo, ts.td.SeaLevel), hi
}

// vert returns the surface point of cell i on the smooth (pre-V6) mesh.
func (ts *tileSurface) vert(i int32) mathx.Vec3 { return ts.td.Cells[i].Scale(ts.surface[i]) }

// triPlane returns a point on triangle t of the smooth mesh and its outward normal.
func (ts *tileSurface) triPlane(t int32) (mathx.Vec3, mathx.Vec3) {
	tris := ts.td.Triangles
	a, b, c := ts.vert(tris[3*t]), ts.vert(tris[3*t+1]), ts.vert(tris[3*t+2])
	n := b.Sub(a).Cross(c.Sub(a)).Norm()
	if n.Dot(a) < 0 {
		n = n.Scale(-1)
	}
	return a, n
}

// onPlane is where the ray from the center along dir meets the plane (p, n).
func onPlane(dir, p, n mathx.Vec3) mathx.Vec3 { return dir.Scale(n.Dot(p) / n.Dot(dir)) }

// at returns the rendered surface point along planet-local dir, the face's
// outward normal there, and the tile (cell) it lies in. hint is a nearby cell
// or -1.
func (ts *tileSurface) at(dir mathx.Vec3, hint int32) (mathx.Vec3, mathx.Vec3, int32) {
	dir = dir.Norm()
	c := ts.loc.NearestFrom(dir, hint)
	if ts.fine != nil {
		t, w := ts.loc.TriangleFrom(dir, c)
		p, n := ts.fine.At(t, dir, w)
		if p.Len() < ts.td.SeaLevel {
			return dir.Scale(ts.td.SeaLevel), dir, c
		}
		return p, n, c
	}
	if !ts.flat[c] {
		// Smooth land tile: it lies on the old triangles around c, and the
		// triangle dir crosses is one of them.
		t, _ := ts.loc.TriangleFrom(dir, c)
		p, n := ts.triPlane(t)
		return onPlane(dir, p, n), n, c
	}
	// Flat (water) tile: a fan of triangles (center, corner k, corner k+1), all at
	// radius r. Pick the wedge dir is in (the one it is least outside of).
	r := ts.surface[c]
	up := ts.td.Cells[c]
	tile := ts.dual.Tiles[c]
	best, bestIn := 0, math.Inf(-1)
	for k := range tile {
		p0, p1 := ts.dual.Corners[tile[k]], ts.dual.Corners[tile[(k+1)%len(tile)]]
		in := min(up.Cross(p0).Dot(dir), p0.Cross(p1).Dot(dir), p1.Cross(up).Dot(dir))
		if in > bestIn {
			best, bestIn = k, in
		}
	}
	p0, p1 := ts.dual.Corners[tile[best]].Scale(r), ts.dual.Corners[tile[(best+1)%len(tile)]].Scale(r)
	center := up.Scale(r)
	n := p0.Sub(center).Cross(p1.Sub(center)).Norm()
	if n.Dot(up) < 0 {
		n = n.Scale(-1)
	}
	return onPlane(dir, center, n), n, c
}

// lift is how far (along up) the rendered surface at dir is above the
// smooth interpolated surface the sim snaps units to. Adding it to a unit's
// radius puts the unit on the drawn tile. hint is a nearby cell or -1; the
// result also returns the cell found, as the next hint.
func (ts *tileSurface) lift(dir mathx.Vec3, hint int32) (float64, int32) {
	if ts.fine != nil { // both surfaces are cut from the same triangle
		d := dir.Norm()
		c := ts.loc.NearestFrom(d, hint)
		t, w := ts.loc.TriangleFrom(d, c)
		p, _ := ts.fine.At(t, d, w)
		k := ts.td.Triangles[3*t:]
		smooth := float64(w[0]*ts.surface[k[0]]) + float64(w[1]*ts.surface[k[1]]) + float64(w[2]*ts.surface[k[2]])
		return math.Max(p.Len(), ts.td.SeaLevel) - smooth, c
	}
	p, _, c := ts.at(dir, hint)
	return p.Len() - ts.loc.InterpolateFrom(dir, ts.surface, c), c
}

// ray intersects a ray (origin, dir; center = the body's position in the
// ray's frame) with the rendered surface. It marches the relief shell in 128
// steps for the first point below the surface, then bisects. It returns the
// planet-local hit point and its tile; ok is false on a miss.
func (ts *tileSurface) ray(origin, dir, center mathx.Vec3) (mathx.Vec3, int32, bool) {
	t0, hit := geo.RaySphere(origin, dir, center, ts.maxR)
	if !hit {
		return mathx.Vec3{}, -1, false
	}
	// The inner sphere sits a little below minR: flat faces are fans of
	// chords, so a face's rim dips slightly inside the sphere of its radius.
	t1, hit := geo.RaySphere(origin, dir, center, ts.minR-float64(0.01*(ts.maxR-ts.minR))-1)
	if !hit {
		oc := origin.Sub(center)
		a, b := dir.Dot(dir), oc.Dot(dir)
		t1 = (-b + math.Sqrt(max(float64(b*b)-float64(a*(oc.Dot(oc)-float64(ts.maxR*ts.maxR))), 0))) / a
	}
	cell := int32(-1)
	at := func(t float64) mathx.Vec3 { return origin.Add(dir.Scale(t)).Sub(center) }
	above := func(t float64) float64 {
		p := at(t)
		q, _, c := ts.at(p, cell)
		cell = c
		return p.Len() - q.Len()
	}
	const steps = 128
	lo, hi := t0, t0
	found := above(t0) <= 0
	for i := 1; i <= steps && !found; i++ {
		t := t0 + (t1-t0)*float64(i)/steps
		if above(t) <= 0 {
			hi, found = t, true
		} else {
			lo = t
		}
	}
	if !found {
		return mathx.Vec3{}, -1, false
	}
	tol := 1e-5 / dir.Len()
	for i := 0; i < 60 && hi-lo > tol; i++ {
		mid := (lo + hi) / 2
		if above(mid) <= 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	p := at(hi)
	_, _, c := ts.at(p, cell)
	return p, c, true
}

// tileChunk is one GPU mesh worth of tiles (16-bit indices, so at most
// maxChunkVert vertices). Each tile's vertices are all in one chunk.
type tileChunk struct {
	verts   []float32
	normals []float32
	cell    []int32 // per vertex: its tile, for colors and fog
	kind    []uint8 // per vertex: kindTop / kindWall
	indices []uint16
}

// tileBuilder collects one tile's geometry, then flushes it into a chunk.
type tileBuilder struct {
	chunks []tileChunk
	pos    []mathx.Vec3
	nrm    []mathx.Vec3
	kind   []uint8
	tris   []int32
}

func (b *tileBuilder) vertex(p, n mathx.Vec3, kind uint8) int32 {
	b.pos, b.nrm, b.kind = append(b.pos, p), append(b.nrm, n), append(b.kind, kind)
	return int32(len(b.pos) - 1)
}

// tri adds a triangle, wound counter-clockwise seen from the out side.
func (b *tileBuilder) tri(i, j, k int32, out mathx.Vec3) {
	if b.pos[j].Sub(b.pos[i]).Cross(b.pos[k].Sub(b.pos[i])).Dot(out) < 0 {
		j, k = k, j
	}
	b.tris = append(b.tris, i, j, k)
}

// flush moves the current tile into the last chunk (starting a new one when full).
func (b *tileBuilder) flush(cell int32) {
	if len(b.chunks) == 0 || len(b.chunks[len(b.chunks)-1].cell)+len(b.pos) > maxChunkVert {
		b.chunks = append(b.chunks, tileChunk{})
	}
	ch := &b.chunks[len(b.chunks)-1]
	base := len(ch.cell)
	for i, p := range b.pos {
		n := b.nrm[i]
		ch.verts = append(ch.verts, float32(p.X), float32(p.Y), float32(p.Z))
		ch.normals = append(ch.normals, float32(n.X), float32(n.Y), float32(n.Z))
		ch.cell = append(ch.cell, cell)
		ch.kind = append(ch.kind, b.kind[i])
	}
	for _, t := range b.tris {
		ch.indices = append(ch.indices, uint16(base+int(t)))
	}
	b.pos, b.nrm, b.kind, b.tris = b.pos[:0], b.nrm[:0], b.kind[:0], b.tris[:0]
}

// face adds a tile face: a fan from center over the closed rim.
// normal is the face's flat-shading normal.
func (b *tileBuilder) face(center mathx.Vec3, rim []mathx.Vec3, normal mathx.Vec3) {
	c := b.vertex(center, normal, kindTop)
	n := int32(len(rim))
	for _, p := range rim {
		b.vertex(p, normal, kindTop)
	}
	for k := range n {
		b.tri(c, c+1+k, c+1+(k+1)%n, normal)
	}
}

// wall adds a vertical quad below the rim segment (p0, p1) of a tile whose
// face center is at up, down to radius lowR (minus the skirt).
func (b *tileBuilder) wall(p0, p1, up mathx.Vec3, lowR float64) {
	out := p1.Sub(p0).Cross(up)
	if out.Dot(p0.Add(p1).Scale(0.5).Sub(up.Scale(up.Dot(p0)))) < 0 {
		out = out.Scale(-1)
	}
	out = out.Norm()
	q0, q1 := p0.Norm().Scale(lowR-wallSkirt), p1.Norm().Scale(lowR-wallSkirt)
	if q0.Len() >= p0.Len() && q1.Len() >= p1.Len() {
		return
	}
	i, j, k, l := b.vertex(p0, out, kindWall), b.vertex(p1, out, kindWall), b.vertex(q1, out, kindWall), b.vertex(q0, out, kindWall)
	b.tri(i, j, k, out)
	b.tri(i, k, l, out)
}

// smoothNormals returns per-cell normals of the smooth mesh (area-weighted
// face normals), used to light option (a)'s land tiles.
func (ts *tileSurface) smoothNormals() []mathx.Vec3 {
	nrm := make([]mathx.Vec3, len(ts.td.Cells))
	tris := ts.td.Triangles
	for f := 0; f < len(tris); f += 3 {
		a, b, c := tris[f], tris[f+1], tris[f+2]
		pa := ts.vert(a)
		fn := ts.vert(b).Sub(pa).Cross(ts.vert(c).Sub(pa))
		nrm[a], nrm[b], nrm[c] = nrm[a].Add(fn), nrm[b].Add(fn), nrm[c].Add(fn)
	}
	for i := range nrm {
		nrm[i] = nrm[i].Norm()
	}
	return nrm
}

// build returns the mesh chunks for every tile.
func (ts *tileSurface) build() []tileChunk {
	var b tileBuilder
	cells, corners := ts.td.Cells, ts.dual.Corners
	smooth := ts.smoothNormals()
	var rim []mathx.Vec3
	for ci := range cells {
		c := int32(ci)
		tile, across := ts.dual.Tiles[c], ts.dual.Across[c]
		n := len(tile)
		rim = rim[:0]
		if ts.flat[c] {
			r := ts.surface[c]
			for _, t := range tile {
				rim = append(rim, corners[t].Scale(r))
			}
			b.face(cells[c].Scale(r), rim, cells[c])
			for k, nb := range across {
				// Down to a lower flat neighbor. A smooth land neighbor of a
				// water tile draws that wall itself, from its side.
				if ts.flat[nb] && ts.surface[nb] < r {
					b.wall(rim[k], rim[(k+1)%n], cells[c], ts.surface[nb])
				}
			}
		} else {
			// The rim runs edge midpoint, corner, edge midpoint, ... on the
			// planes of the triangles around c: triangle tile[k] is
			// (c, across[k-1], across[k]).
			type seg struct{ a, b mathx.Vec3 }
			var walls []seg
			for k, t := range tile {
				p, nrm := ts.triPlane(t)
				prev := across[(k+n-1)%n]
				mid := onPlane(cells[c].Add(cells[prev]).Norm(), p, nrm)
				corner := onPlane(corners[t], p, nrm)
				rim = append(rim, mid, corner)
			}
			for k, nb := range across {
				if ts.flat[nb] { // water: wall from the rim down to sea level
					corner, mid, next := rim[2*k+1], rim[(2*k+2)%(2*n)], rim[(2*k+3)%(2*n)]
					walls = append(walls, seg{corner, mid}, seg{mid, next})
				}
			}
			b.face(ts.vert(c), rim, smooth[c])
			for _, w := range walls {
				b.wall(w.a, w.b, cells[c], ts.td.SeaLevel)
			}
		}
		b.flush(c)
	}
	return b.chunks
}

// tileColors writes the RGBA vertex colors of ch into dst: the tile's band
// color, darkened for walls, then fogged where
// visible says so (visible nil = everything visible).
func tileColors(dst []uint8, ch *tileChunk, cellCol [][3]uint8, visible []bool) {
	for i, c := range ch.cell {
		col := cellCol[c]
		r, g, b := float64(col[0]), float64(col[1]), float64(col[2])
		f := 1.0
		if ch.kind[i] == kindWall {
			f = wallShade
		}
		r, g, b = float64(r*f), float64(g*f), float64(b*f)
		if visible != nil && !visible[c] {
			r, g, b = fogRGB(r, g, b)
		}
		dst[4*i], dst[4*i+1], dst[4*i+2], dst[4*i+3] = byteOf(r), byteOf(g), byteOf(b), 255
	}
}
