package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// planetMesh is the GPU mesh for one body's terrain. Lighting is baked into the
// vertex colors (one fixed sun), so raylib's default shader is enough.
type planetMesh struct {
	body     protocol.BodyID
	mesh     rl.Mesh
	material rl.Material
	metal    []rl.Vector3 // metal spot positions (planet-local), on the surface
	metalUp  []rl.Vector3 // surface normal at each spot

	terrain protocol.TerrainData
	loc     *geo.Locator
	surface []float64 // visible surface radius per cell: max(height, sea level)

	// Go-owned buffers the mesh points to. Kept here so they stay alive.
	verts   []float32
	normals []float32
	colors  []uint8
	indices []uint16
}

var sunDir = mathx.V3(0.6, 0.5, 0.62).Norm()

// newPlanetMesh builds and uploads the mesh. It must run after the window is open.
// Water cells are drawn flat at sea level; land at its own height.
func newPlanetMesh(td protocol.TerrainData) *planetMesh {
	n := len(td.Cells)
	pm := &planetMesh{body: td.Body, terrain: td}
	pm.loc = geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
	pm.surface = make([]float64, n)
	for i, h := range td.Heights {
		pm.surface[i] = math.Max(h, td.SeaLevel)
	}
	minH, maxH := slices.Min(td.Heights), slices.Max(td.Heights)

	pos := make([]mathx.Vec3, n)
	for i, d := range td.Cells {
		pos[i] = d.Scale(pm.surface[i])
	}
	// Smooth normals: sum of adjacent face normals (area-weighted by the cross product).
	nrm := make([]mathx.Vec3, n)
	for f := 0; f < len(td.Triangles); f += 3 {
		a, b, c := td.Triangles[f], td.Triangles[f+1], td.Triangles[f+2]
		fn := pos[b].Sub(pos[a]).Cross(pos[c].Sub(pos[a]))
		nrm[a], nrm[b], nrm[c] = nrm[a].Add(fn), nrm[b].Add(fn), nrm[c].Add(fn)
	}

	pm.verts = make([]float32, 0, n*3)
	pm.normals = make([]float32, 0, n*3)
	pm.colors = make([]uint8, 0, n*4)
	for i := range td.Cells {
		var col mathx.Vec3
		normal := nrm[i].Norm()
		if td.Water[i] {
			normal = td.Cells[i] // the sea surface is smooth
			depth := (td.SeaLevel - td.Heights[i]) / math.Max(td.SeaLevel-minH, 1e-9)
			col = waterColor(depth)
		} else {
			t := (td.Heights[i] - td.SeaLevel) / math.Max(maxH-td.SeaLevel, 1e-9)
			col = landColor(t)
		}
		light := 0.3 + 0.7*math.Max(0, normal.Dot(sunDir))
		col = col.Scale(light)

		p := pos[i]
		pm.verts = append(pm.verts, float32(p.X), float32(p.Y), float32(p.Z))
		pm.normals = append(pm.normals, float32(normal.X), float32(normal.Y), float32(normal.Z))
		pm.colors = append(pm.colors, byteOf(col.X), byteOf(col.Y), byteOf(col.Z), 255)
	}
	pm.indices = make([]uint16, len(td.Triangles))
	for i, idx := range td.Triangles {
		pm.indices[i] = uint16(idx)
	}

	// Upload from a standalone Mesh: cgo checks the whole allocation behind the
	// pointer, and planetMesh holds other (unpinned) Go pointers, so passing
	// &pm.mesh panics with "Go pointer to unpinned Go pointer".
	mesh := &rl.Mesh{
		VertexCount:   int32(n),
		TriangleCount: int32(len(td.Triangles) / 3),
		Vertices:      &pm.verts[0],
		Normals:       &pm.normals[0],
		Colors:        &pm.colors[0],
		Indices:       &pm.indices[0],
	}
	rl.UploadMesh(mesh, false)
	pm.mesh = *mesh
	pm.material = rl.LoadMaterialDefault()

	for _, c := range td.MetalSpots {
		d := td.Cells[c]
		p := d.Scale(td.Heights[c])
		pm.metal = append(pm.metal, vec(p))
		pm.metalUp = append(pm.metalUp, vec(d))
	}
	return pm
}

func (pm *planetMesh) draw(center rl.Vector3) {
	rl.DrawMesh(pm.mesh, pm.material, rl.MatrixTranslate(center.X, center.Y, center.Z))
	for i, p := range pm.metal {
		base := rl.Vector3Add(center, p)
		top := rl.Vector3Add(base, rl.Vector3Scale(pm.metalUp[i], 9))
		rl.DrawCylinderEx(base, top, 6, 3.5, 10, rl.NewColor(230, 200, 60, 255))
	}
}

// pick intersects a world-space ray with the visible surface of this body
// (centered at center). It returns the planet-local hit point and cell.
func (pm *planetMesh) pick(origin, dir, center mathx.Vec3) (mathx.Vec3, int32, bool) {
	return pm.loc.RaySurface(origin, dir, center, pm.surface)
}

func (pm *planetMesh) unload() {
	rl.UnloadMaterial(pm.material)
	// The vertex buffers are Go-owned: free only the GPU side.
	mesh := pm.mesh // standalone copy, for the same cgo reason as in newPlanetMesh
	rl.UnloadMesh(&mesh)
}

// waterColor maps depth 0 (shore) .. 1 (deepest) to shallow → deep blue.
func waterColor(depth float64) mathx.Vec3 {
	shallow, deep := mathx.V3(70, 150, 205), mathx.V3(12, 38, 95)
	return shallow.Lerp(deep, math.Sqrt(mathx.Clamp(depth, 0, 1)))
}

// landColor maps normalized altitude 0 (coast) .. 1 (highest peak) through a simple ramp.
func landColor(t float64) mathx.Vec3 {
	stops := []struct {
		t   float64
		col mathx.Vec3
	}{
		{0.00, mathx.V3(214, 200, 140)}, // beach
		{0.02, mathx.V3(88, 150, 64)},   // lowland green
		{0.40, mathx.V3(46, 104, 46)},   // forest
		{0.65, mathx.V3(120, 98, 70)},   // brown hills
		{0.82, mathx.V3(128, 126, 122)}, // rock
		{0.92, mathx.V3(242, 244, 248)}, // snow
	}
	t = mathx.Clamp(t, 0, 1)
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			a, b := stops[i-1], stops[i]
			return a.col.Lerp(b.col, (t-a.t)/(b.t-a.t))
		}
	}
	return stops[len(stops)-1].col
}

func byteOf(v float64) uint8 { return uint8(mathx.Clamp(math.Round(v), 0, 255)) }

func vec(v mathx.Vec3) rl.Vector3 { return rl.NewVector3(float32(v.X), float32(v.Y), float32(v.Z)) }

func mvec(v rl.Vector3) mathx.Vec3 { return mathx.V3(float64(v.X), float64(v.Y), float64(v.Z)) }
