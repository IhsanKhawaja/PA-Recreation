package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// unitRenderer draws unit models (models.go) instanced: every part of every
// unit goes into a bucket keyed by (primitive mesh, palette color,
// finished/ghost), and each non-empty bucket is one DrawMeshInstanced call.
// The number of draw calls depends on how many meshes and colors are in use
// (at most numMeshKinds x palette size x 2), not on the number of units.
type unitRenderer struct {
	meshes   [numMeshKinds]rl.Mesh
	material borrowedMaterial
	buckets  [][]rl.Matrix // indexed by partBucket; reused every frame
	scratch  []rl.Matrix   // reused by other instanced draws (metal spots, drawModel)

	// Silhouette shadows (S3): while shadowLvl >= 0, add() queues the
	// flattened parts into shadowB[shadowLvl*numMeshKinds+mesh] instead.
	shadowB   [][]rl.Matrix
	shadowLvl int
	light     *lighting
	look      *lookRenderer // the graphics look test (look.go); nil = classic

	// Go-owned vertex buffers of the wedge mesh, kept alive while it is loaded.
	wedgeVerts, wedgeNormals []float32
}

// Fixed accent colors, indexed by colorClass (team classes are filled per owner).
var accentColors = [numColorClasses]rl.Color{
	colGrey:  rl.NewColor(150, 153, 160, 255),
	colDark:  rl.NewColor(56, 58, 66, 255),
	colLight: rl.NewColor(218, 218, 210, 255),
	colPanel: rl.NewColor(38, 54, 100, 255),
	colBuild: rl.NewColor(255, 196, 50, 255),
	colGlow:  rl.NewColor(110, 230, 255, 255),
}

// glowEmissive is how much glowing parts (nozzles, emitters) ignore the sun.
const glowEmissive = 0.85

// ghostAlpha is the opacity of units still under construction.
const ghostAlpha = 120

// paletteSize is the number of distinct part colors: every class for every
// owner (non-team classes only use owner slot 0).
var paletteSize = int(numColorClasses) * len(teamColors)

// paletteIndex is the palette slot of a part of class c owned by owner.
func paletteIndex(c colorClass, owner protocol.PlayerID) int {
	o := 0
	if c.teamClass() {
		o = int(owner) % len(teamColors)
		if o < 0 {
			o = 0
		}
	}
	return int(c)*len(teamColors) + o
}

// paletteColor is the color of palette slot i (the inverse of paletteIndex).
func paletteColor(i int) (rl.Color, colorClass) {
	c := colorClass(i / len(teamColors))
	team := teamColors[i%len(teamColors)]
	switch c {
	case colTeam:
		return team, c
	case colTeamDark:
		return darken(team), c
	}
	return accentColors[c], c
}

// darken is the colTeamDark shade of a team color (55%). The math is in int:
// uint8 products would overflow.
func darken(c rl.Color) rl.Color {
	d := func(x uint8) uint8 { return uint8(int(x) * 11 / 20) }
	return rl.NewColor(d(c.R), d(c.G), d(c.B), c.A)
}

// partBucket is the bucket of a part with mesh m and palette slot pal.
func partBucket(m meshKind, pal int, ghost bool) int {
	i := (int(m)*paletteSize + pal) * 2
	if ghost {
		i++
	}
	return i
}

func newUnitRenderer(l *lighting) *unitRenderer {
	r := &unitRenderer{
		material:  newBorrowedMaterial(l.instanced),
		buckets:   make([][]rl.Matrix, int(numMeshKinds)*paletteSize*2),
		shadowB:   make([][]rl.Matrix, int(numMeshKinds)*shadowLevels),
		shadowLvl: -1,
		light:     l,
	}
	// Few segments on purpose: the look is low-poly, and it keeps 500 units cheap.
	r.meshes[meshSphere] = rl.GenMeshSphere(1, 8, 12)
	r.meshes[meshCube] = rl.GenMeshCube(1, 1, 1)
	r.meshes[meshCone] = rl.GenMeshCone(1, 1, 12)
	r.meshes[meshCylinder] = rl.GenMeshCylinder(1, 1, 12)
	r.meshes[meshWedge] = r.genWedge()
	return r
}

// genWedge uploads the wedge mesh built in models.go (wedgeTriangles).
func (r *unitRenderer) genWedge() rl.Mesh {
	pos, nrm := wedgeTriangles()
	for i := range pos {
		r.wedgeVerts = append(r.wedgeVerts, float32(pos[i].X), float32(pos[i].Y), float32(pos[i].Z))
		r.wedgeNormals = append(r.wedgeNormals, float32(nrm[i].X), float32(nrm[i].Y), float32(nrm[i].Z))
	}
	// A standalone Mesh for the same cgo reason as in newPlanetMesh.
	mesh := &rl.Mesh{
		VertexCount:   int32(len(pos)),
		TriangleCount: int32(len(pos) / 3),
		Vertices:      &r.wedgeVerts[0],
		Normals:       &r.wedgeNormals[0],
	}
	rl.UploadMesh(mesh, false)
	return *mesh
}

func (r *unitRenderer) unload() {
	for i := range r.meshes {
		mesh := r.meshes[i] // standalone copy (see genWedge)
		rl.UnloadMesh(&mesh)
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

// draw renders every unit view's model. Finished units go first;
// translucent ghosts (under construction) after them so they blend over
// what is behind.
func (r *unitRenderer) draw(units []unitView) {
	if r.look != nil { // queued by lookRenderer.begin, before the shadow maps
		r.look.setPlain(1)
		r.flush()
		r.look.setPlain(0)
		r.look.flushUnits()
		r.look.setPlain(1) // everything else drawn through this shader is a primitive
		return
	}
	r.begin()
	for i := range units {
		v := &units[i]
		if v.tiny {
			continue
		}
		var pose *animPose
		if v.animated {
			pose = &v.pose
		}
		r.add(v.model, v.xform, v.state.Owner, v.state.Built < 1, pose)
	}
	r.flush()
}

// queueUnits fills the buckets for the look: detailed models go to look's
// batches, the rest stay primitives.
func (r *unitRenderer) queueUnits(units []unitView, cam mathx.Vec3, screenH float64) {
	r.begin()
	for i := range units {
		v := &units[i]
		if v.tiny {
			continue
		}
		var pose *animPose
		if v.animated {
			pose = &v.pose
		}
		if r.look.queue(v, pose, cam, screenH) {
			if pose != nil && pose.flash > 0 {
				r.addFlash(v, pose)
			}
			continue
		}
		r.add(v.model, v.xform, v.state.Owner, v.state.Built < 1, pose)
	}
}

// addFlash queues the glowing ball at a detailed gun's muzzle.
func (r *unitRenderer) addFlash(v *unitView, pose *animPose) {
	k := 0.11 * flashSize * pose.flash
	b := partBucket(meshSphere, paletteIndex(colBuild, v.state.Owner), false)
	r.buckets[b] = append(r.buckets[b], toMatrix(v.xform.then(pose.group[grpBarrel]).then(scaleAffine(k, k, k*1.6, mathx.V3(0, 0.8, 1.52)))))
}

// flushDepth draws every solid part with mat, for the look's shadow maps.
func (r *unitRenderer) flushDepth(mat rl.Material) {
	for b, mats := range r.buckets {
		if len(mats) > 0 && b%2 == 0 {
			rl.DrawMeshInstanced(r.meshes[meshKind(b/2/paletteSize)], mat, mats, len(mats))
		}
	}
}

// begin empties the buckets for a new batch.
func (r *unitRenderer) begin() {
	for i := range r.buckets {
		r.buckets[i] = r.buckets[i][:0]
	}
}

// add queues every part of m, placed by frame (unit frame -> world; see
// modelFrame), for the next flush. pose (anim.go) moves the parts; nil
// draws the model at rest.
func (r *unitRenderer) add(m *model, frame affine, owner protocol.PlayerID, ghost bool, pose *animPose) {
	if pose == nil {
		for i, p := range m.parts {
			r.queue(p, owner, ghost, toMatrix(frame.then(m.local[i])))
		}
		return
	}
	var frames [numGroups]affine // unit frame of each group -> world
	for g := range numGroups {
		if m.rig[g].used {
			frames[g] = frame.then(pose.group[g])
		}
	}
	flash := partBucket(meshSphere, paletteIndex(colBuild, owner), ghost)
	for i, p := range m.parts {
		l := m.local[i]
		switch {
		case p.group == grpRotor:
			l = l.then(pose.spin)
		case p.group.isBarrel() && pose.kick:
			l = l.then(pose.recoil)
		}
		if p.color == colBuild && pose.puls {
			l = l.then(pose.pulse)
		}
		r.queue(p, owner, ghost, toMatrix(frames[p.group].then(l)))
		if p.group.isBarrel() && pose.flash > 0 && r.shadowLvl < 0 {
			// A glowing ball just past the muzzle (barrels lie along mesh +Y).
			k := p.size.X * flashSize * pose.flash
			tip := m.local[i].apply(mathx.V3(0, 1.05, 0))
			r.buckets[flash] = append(r.buckets[flash], toMatrix(frames[p.group].then(scaleAffine(k, k, k, tip))))
		}
	}
}

// queue puts one part's matrix in its bucket: the color bucket normally, the
// current shadow level's mesh bucket while queueing shadows.
func (r *unitRenderer) queue(p modelPart, owner protocol.PlayerID, ghost bool, m rl.Matrix) {
	if r.shadowLvl >= 0 {
		b := r.shadowLvl*int(numMeshKinds) + int(p.mesh)
		r.shadowB[b] = append(r.shadowB[b], m)
		return
	}
	b := partBucket(p.mesh, paletteIndex(p.color, owner), ghost)
	r.buckets[b] = append(r.buckets[b], m)
}

// flush draws every queued part: opaque buckets, then ghost buckets.
func (r *unitRenderer) flush() {
	for pass := 0; pass < 2; pass++ {
		for b, mats := range r.buckets {
			if len(mats) == 0 || b%2 != pass {
				continue
			}
			mesh := meshKind(b / 2 / paletteSize)
			col, class := paletteColor((b / 2) % paletteSize)
			if pass == 1 {
				col.A = ghostAlpha
			}
			r.drawParts(mesh, col, class.glows(), mats)
		}
	}
}

// drawParts is one instanced draw of mesh m in color col.
func (r *unitRenderer) drawParts(m meshKind, col rl.Color, glow bool, mats []rl.Matrix) {
	if glow {
		r.light.setEmissive(glowEmissive)
	}
	r.drawBucket(m, col, mats)
	if glow {
		r.light.setEmissive(0)
	}
}

func (r *unitRenderer) drawBucket(m meshKind, col rl.Color, mats []rl.Matrix) {
	r.material.GetMap(rl.MapDiffuse).Color = col
	rl.DrawMeshInstanced(r.meshes[m], r.material.Material, mats, len(mats))
}

// drawModel draws def's model right away, outside the batched unit pass:
// one draw call per part, so it is for a handful of models (placement
// holograms, render-to-texture icons), not for armies. chassis picks the
// fallback model when def has none. frame maps the unit frame to world
// space (modelFrame). Team-colored parts take tint; with mono every part
// takes tint (a hologram). alpha applies to every part (255 = opaque).
func (r *unitRenderer) drawModel(def protocol.DefID, chassis protocol.Chassis, frame affine, tint rl.Color, mono bool, alpha uint8) {
	m := modelOf(def, chassis)
	for i, p := range m.parts {
		col, glow := tint, false
		if !mono && !p.color.teamClass() {
			col, glow = accentColors[p.color], p.color.glows()
		} else if !mono && p.color == colTeamDark {
			col = darken(tint)
		}
		col.A = alpha
		r.scratch = append(r.scratch[:0], toMatrix(frame.then(m.local[i])))
		r.drawParts(p.mesh, col, glow, r.scratch)
	}
}
