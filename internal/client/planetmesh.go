package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// planetMesh is the GPU mesh for one body's terrain: hex tiles (hextiles.go,
// V6) split into chunks of at most 65k vertices for 16-bit indices. Vertex
// colors are the unlit albedo; the shared lit shader (shader.go) applies the sun.
type planetMesh struct {
	body     protocol.BodyID
	chunks   []tileChunk
	meshes   []rl.Mesh // one per chunk
	colors   [][]uint8 // per chunk: Go-owned vertex colors the mesh points to
	material borrowedMaterial
	metal    []affine // metal spot markers, planet-local cylinder transforms
	taken    []bool   // which of them have something on them (noteTaken)

	terrain   protocol.TerrainData
	loc       *geo.Locator
	surface   []float64      // smooth surface radius per cell: max(height, sea level)
	tiles     *tileSurface   // the rendered surface (decals, picking, unit lift)
	cellCol   [][3]uint8     // band color per cell
	fog       *fogMask       // local team's visibility, for fog shading (fog.go, G7); nil until the first update
	vision    *visionOutline // selected units' sight outline cache (visionoutlinedraw.go, V9)
	radar     *visionOutline // the same for their radar (R5)
	ball      *mapGlobeMesh  // it on the minimap (minimapdraw.go); nil until it is there
	liftHint  int32          // last cell liftLocal landed in: speeds up the next unit's lookup
	decalHint int32          // last cell surfaceAt landed near: speeds up the next lookup
}

// newPlanetMesh builds and uploads the mesh. It must run after the window is
// open.
func newPlanetMesh(td protocol.TerrainData, l *lighting) *planetMesh {
	pm := buildPlanetMesh(td)
	pm.upload(l)
	return pm
}

// buildPlanetMesh is the part of newPlanetMesh that needs no window and runs on
// any goroutine.
func buildPlanetMesh(td protocol.TerrainData) *planetMesh {
	pm := &planetMesh{body: td.Body, terrain: td, decalHint: -1, liftHint: -1}
	pm.loc = geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
	pm.surface = make([]float64, len(td.Cells))
	for i, h := range td.Heights {
		pm.surface[i] = math.Max(h, td.SeaLevel)
	}
	pm.tiles = newTileSurface(&pm.terrain, pm.loc, pm.surface)
	pm.cellCol = cellColors(&pm.terrain)
	pm.chunks = pm.tiles.build()
	for i := range pm.chunks {
		ch := &pm.chunks[i]
		cols := make([]uint8, 4*len(ch.cell))
		tileColors(cols, ch, pm.cellCol, nil)
		pm.colors = append(pm.colors, cols)
	}
	pm.placeMetal()
	return pm
}

// upload sends the mesh to the graphics card.
func (pm *planetMesh) upload(l *lighting) {
	for i := range pm.chunks {
		ch, cols := &pm.chunks[i], pm.colors[i]
		// Upload from a standalone Mesh: cgo checks the whole allocation
		// behind the pointer, and a Mesh inside planetMesh would sit next to
		// other (unpinned) Go pointers ("Go pointer to unpinned Go pointer").
		mesh := &rl.Mesh{
			VertexCount:   int32(len(ch.cell)),
			TriangleCount: int32(len(ch.indices) / 3),
			Vertices:      &ch.verts[0],
			Normals:       &ch.normals[0],
			Colors:        &cols[0],
			Indices:       &ch.indices[0],
		}
		rl.UploadMesh(mesh, true) // dynamic: fog rewrites the colors
		pm.meshes = append(pm.meshes, *mesh)
	}
	pm.material = newBorrowedMaterial(l.plain)
}

// placeMetal stands the metal spot markers on the drawn ground.
func (pm *planetMesh) placeMetal() {
	pm.metal = pm.metal[:0]
	pad := chassisShape{mesh: meshCylinder, local: scaleAffine(1, 0.6, 1, mathx.Vec3{})}
	for _, c := range pm.terrain.MetalSpots {
		d := pm.terrain.Cells[c]
		ground, _, _ := pm.tiles.at(d, c) // the tile center: on the face
		pm.metal = append(pm.metal, instanceTransform(pad, ground, d, mathx.Vec3{}, 6, 1))
	}
}

// recolor rewrites every chunk's vertex colors for the fog and uploads them
// (buffer 3 of the mesh).
func (pm *planetMesh) recolor() {
	var visible []bool
	if pm.fog != nil {
		visible = pm.fog.visible
	}
	for i := range pm.chunks {
		tileColors(pm.colors[i], &pm.chunks[i], pm.cellCol, visible)
		rl.UpdateMeshBuffer(pm.meshes[i], 3, pm.colors[i], 0)
	}
}

// applyFog reshades the terrain for the current fog mask.
func (pm *planetMesh) applyFog() { pm.recolor() }

// liftLocal moves a planet-local unit position (snapped by the sim to the
// smooth surface) radially onto the drawn tiles.
func (pm *planetMesh) liftLocal(local mathx.Vec3) mathx.Vec3 {
	if local == (mathx.Vec3{}) {
		return local
	}
	l, c := pm.tiles.lift(local, pm.liftHint) // hint: the previous unit's cell, so nearby units start the walk close
	pm.liftHint = c
	return local.Add(local.Norm().Scale(l))
}

// moonLand turns a land color mostly grey (75% toward its luminance), with a
// slight warm tint, for moons.
func moonLand(c mathx.Vec3) mathx.Vec3 {
	l := 0.3*c.X + 0.59*c.Y + 0.11*c.Z
	g := mathx.V3(l*1.05, l, l*0.95).Scale(1.25)
	return c.Lerp(g, 0.75)
}

// draw renders the terrain and its metal spot markers (instanced through ur).
func (pm *planetMesh) draw(center mathx.Vec3, ur *unitRenderer) {
	at := rl.MatrixTranslate(float32(center.X), float32(center.Y), float32(center.Z))
	for _, m := range pm.meshes {
		rl.DrawMesh(m, pm.material.Material, at)
	}
	pm.drawMetal(center, ur)
}

// noteTaken remembers which of the body's metal spots have something on them, as far as
// s shows: the markers are for the free ones.
func (pm *planetMesh) noteTaken(s *protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo) {
	spots := pm.terrain.MetalSpots
	pm.taken = slices.Grow(pm.taken[:0], len(spots))[:len(spots)]
	clear(pm.taken)
	mark := func(body protocol.BodyID, def protocol.DefID, pos mathx.Vec3) {
		if body != pm.body || !catalog[def].NeedsMetalSpot {
			return
		}
		near := math.Cos(catalog[def].Radius / pm.terrain.Radius)
		for i, c := range spots {
			if pm.terrain.Cells[c].Dot(pos.Norm()) > near {
				pm.taken[i] = true
			}
		}
	}
	for i := range s.Units {
		mark(s.Units[i].Body, s.Units[i].Def, s.Units[i].Pos)
	}
	for i := range s.Ghosts {
		mark(s.Ghosts[i].Body, s.Ghosts[i].Def, s.Ghosts[i].Pos)
	}
}

// drawMetal draws the metal spot markers.
func (pm *planetMesh) drawMetal(center mathx.Vec3, ur *unitRenderer) {
	mats := ur.scratch[:0]
	for i, m := range pm.metal {
		if i < len(pm.taken) && pm.taken[i] {
			continue
		}
		m.T = m.T.Add(center)
		mats = append(mats, toMatrix(m))
	}
	ur.scratch = mats
	if len(mats) > 0 {
		// Mostly emissive so the pads stay bright gold on the night side and
		// against dark terrain; a little sun shading keeps their shape readable.
		ur.light.setEmissive(metalEmissive)
		col := metalColor
		if ur.light.look { // glows there: a deeper gold, or it washes out
			col = rl.NewColor(214, 140, 14, 255)
		}
		ur.drawBucket(meshCylinder, col, mats)
		ur.light.setEmissive(0)
	}
}

var metalColor = rl.NewColor(255, 215, 40, 255)

// metalEmissive is how much the metal-spot pads ignore the sun (see litFS).
const metalEmissive = 0.8

// pick intersects a world-space ray with the drawn surface of this body
// (centered at center). It returns the planet-local hit point and cell.
func (pm *planetMesh) pick(origin, dir, center mathx.Vec3) (mathx.Vec3, int32, bool) {
	return pm.tiles.ray(origin, dir, center)
}

func (pm *planetMesh) unload() {
	pm.material.unload()
	if pm.ball != nil {
		pm.ball.unload()
	}
	// The vertex buffers are Go-owned: free only the GPU side.
	for _, m := range pm.meshes {
		mesh := m // standalone copy, for the same cgo reason as in newPlanetMesh
		rl.UnloadMesh(&mesh)
	}
}

func byteOf(v float64) uint8 { return uint8(mathx.Clamp(math.Round(v), 0, 255)) }

func vec(v mathx.Vec3) rl.Vector3 { return rl.NewVector3(float32(v.X), float32(v.Y), float32(v.Z)) }

func mvec(v rl.Vector3) mathx.Vec3 { return mathx.V3(float64(v.X), float64(v.Y), float64(v.Z)) }
