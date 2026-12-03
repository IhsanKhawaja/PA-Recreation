package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// unitRenderer draws units with one DrawMeshInstanced call per
// (chassis, team color, finished/ghost) bucket that has any units.
type unitRenderer struct {
	meshes   [meshCylinder + 1]rl.Mesh
	material borrowedMaterial
	buckets  [][]rl.Matrix // indexed by bucketIndex; reused every frame
	scratch  []rl.Matrix   // reused by other instanced draws (metal spots)
	light    *lighting
}

const numChassis = len(chassisShapes)

func bucketIndex(c protocol.Chassis, owner protocol.PlayerID, ghost bool) int {
	ci := int(c)
	if ci >= numChassis {
		ci = int(protocol.ChassisSphere)
	}
	i := (ci*len(teamColors) + int(owner)%len(teamColors)) * 2
	if ghost {
		i++
	}
	return i
}

func newUnitRenderer(l *lighting) *unitRenderer {
	r := &unitRenderer{
		material: newBorrowedMaterial(l.instanced),
		buckets:  make([][]rl.Matrix, numChassis*len(teamColors)*2),
		light:    l,
	}
	r.meshes[meshSphere] = rl.GenMeshSphere(1, 10, 14)
	r.meshes[meshCube] = rl.GenMeshCube(1, 1, 1)
	r.meshes[meshCone] = rl.GenMeshCone(1, 1, 14)
	r.meshes[meshCylinder] = rl.GenMeshCylinder(1, 1, 16)
	return r
}

func (r *unitRenderer) unload() {
	for i := range r.meshes {
		rl.UnloadMesh(&r.meshes[i])
	}
	r.material.unload()
}

func toMatrix(a affine) rl.Matrix {
	return rl.Matrix{
		M0: float32(a.X.X), M1: float32(a.X.Y), M2: float32(a.X.Z),
		M4: float32(a.Y.X), M5: float32(a.Y.Y), M6: float32(a.Y.Z),
		M8: float32(a.Z.X), M9: float32(a.Z.Y), M10: float32(a.Z.Z),
		M12: float32(a.T.X), M13: float32(a.T.Y), M14: float32(a.T.Z),
		M15: 1,
	}
}

// draw renders every unit view. Finished units go first; translucent ghosts
// (under construction) after them so they blend over what is behind.
func (r *unitRenderer) draw(units []unitView) {
	for i := range r.buckets {
		r.buckets[i] = r.buckets[i][:0]
	}
	for i := range units {
		v := &units[i]
		ghost := v.state.Built < 1
		b := bucketIndex(v.info.Chassis, v.state.Owner, ghost)
		r.buckets[b] = append(r.buckets[b], toMatrix(v.xform))
	}
	for pass := 0; pass < 2; pass++ {
		for b, mats := range r.buckets {
			if len(mats) == 0 || b%2 != pass {
				continue
			}
			chassis := protocol.Chassis(b / 2 / len(teamColors))
			col := teamColors[(b/2)%len(teamColors)]
			if pass == 1 {
				col.A = 120
			}
			r.drawBucket(shapeOf(chassis).mesh, col, mats)
		}
	}
}

func (r *unitRenderer) drawBucket(m meshKind, col rl.Color, mats []rl.Matrix) {
	r.material.GetMap(rl.MapDiffuse).Color = col
	rl.DrawMeshInstanced(r.meshes[m], r.material.Material, mats, len(mats))
}
