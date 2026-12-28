package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The graphics look test (docs/looktest/README.md): a second way to draw the
// world, chosen with -look. Classic is the game as it was. Low and High draw
// the light tank and the vehicle factory as generated detailed models on
// textured ground; High adds shadow maps, reflections, grass, soft contact
// shadows, glow and a film-like finish. Nothing here touches the sim.

// Quality is a graphics level.
type Quality int

const (
	QualityClassic Quality = iota
	QualityLow
	QualityHigh
)

// ParseQuality reads a -look flag value.
func ParseQuality(s string) (Quality, error) {
	switch s {
	case "", "classic":
		return QualityClassic, nil
	case "low":
		return QualityLow, nil
	case "high":
		return QualityHigh, nil
	}
	return 0, fmt.Errorf("unknown look %q: want classic, low or high", s)
}

// Texture units the look textures stay bound to. raylib's own draws use unit 0.
const (
	unitShadow0 = 3 + iota
	unitShadow1
	unitDetail
	unitWaves
	unitGroundA
	unitGroundB
	unitGroundC
	unitGroundD
	unitNormalAB
	unitNormalCD
	unitScene
	unitDepth
	unitAux
)

const (
	lookShadowSize = 3072
	lookGrassReach = 95.0 // world units from the camera's focus that grass is drawn to
)

// lookModels maps defs to their detailed models; other defs keep their primitives.
var lookModels = map[protocol.DefID]func(int) *lookgen.Model{
	"light_tank":      lookgen.Tank,
	"vehicle_factory": lookgen.Factory,
}

// lookBeams is on while the detailed factory is in use, whose builder arms end
// at lookNozzles.
var (
	lookBeams   bool
	lookNozzles = lookgen.FactoryNozzles()
)

// lookGroups maps the generator's groups to the animation rig's.
var lookGroups = [lookgen.NumGroups]partGroup{
	lookgen.Body: grpBody, lookgen.Base: grpBase, lookgen.Turret: grpTurret, lookgen.Barrel: grpBarrel, lookgen.Arm: grpArm,
}

// lookMesh is one uploaded mesh, split where it passes 65k vertices. The
// buffers are Go-owned and must outlive it.
type lookMesh struct {
	parts []rl.Mesh
	keep  []any
	tris  int
}

// lookUnit is one def's uploaded model: meshes per detail level and group.
type lookUnit struct {
	lod [lookgen.NumLODs][lookgen.NumGroups]lookMesh
}

// lookBatch is the instances of one mesh in one color.
type lookBatch struct {
	mesh  *lookMesh
	mats  []rl.Matrix
	owner int
	ghost bool
}

type lookShader struct {
	rl.Shader
	mat borrowedMaterial
	camPos, sunPos, sunRadius, planetPos, occ, occN, ambient, direct,
	vp0, vp1, shadowInfo, time int32
}

// lookRenderer owns everything the look test adds.
type lookRenderer struct {
	q     Quality
	scale float64 // High: scene pixels per window pixel, each way

	unit, ground, water, prop lookShader
	cloud                     lookShader // High only
	shell                     rl.Mesh
	depthInst, depthMesh      borrowedMaterial
	overlay                   rl.Shader

	tex    []rl.Texture2D // bound to unitDetail..unitNormalCD
	units  map[protocol.DefID]*lookUnit
	batch  map[lookKey]*lookBatch
	shadow map[lookKey]*lookBatch
	order  []lookKey // first-use order, so frames draw the same way

	bodies map[protocol.BodyID]*lookBody
	rocks  [4]lookMesh
	tufts  [4]lookMesh
	grass  [4][]rl.Matrix // planet-local
	stones [4][]rl.Matrix
	propAt mathx.Vec3
	propOK bool
	props  []rl.Matrix // scratch, world space

	shadowRT [2]rl.RenderTexture2D
	post     *lookPost
	focus    mathx.Vec3 // world point the camera looks at
	dist     float64
	clock    float64
	stats    lookStats
	plainLoc int32
}

type lookStats struct{ tris, draws int }

type lookKey struct {
	def   protocol.DefID
	lod   int
	group lookgen.Group
	owner int
	ghost bool
}

type lookPatch struct {
	mesh   lookMesh
	center mathx.Vec3
	radius float64
	aux    []float32
	cell   []int32
}

type lookBody struct {
	surf        *lookgen.Surface
	land, water []lookPatch
	sea         float64
	moon        bool
}

func (a *App) lookOn() bool { return a.look != nil }

// uploadLook sends a generated mesh to the GPU. aux says what goes in the two
// texture coordinate pairs.
func uploadLook(m *lookgen.Mesh) lookMesh {
	out := lookMesh{tris: m.Tris()}
	const limit = 65000
	for from := 0; from < len(m.I); {
		loc := map[uint32]uint16{}
		var pos, nrm, t1, t2 []float32
		var col []uint8
		var idx []uint16
		for from < len(m.I) && len(loc) < limit-3 {
			for _, i := range m.I[from : from+3] {
				j, ok := loc[i]
				if !ok {
					j = uint16(len(loc))
					loc[i] = j
					v := &m.V[i]
					pos = append(pos, float32(v.P.X), float32(v.P.Y), float32(v.P.Z))
					nrm = append(nrm, float32(v.N.X), float32(v.N.Y), float32(v.N.Z))
					team := uint8(0)
					if v.Mat.Team {
						team = 255
					}
					metal := v.Mat.Metal
					if v.Mat.Emit > 0 {
						metal = 2 + v.Mat.Emit
					}
					col = append(col, v.Mat.Col[0], v.Mat.Col[1], v.Mat.Col[2], team)
					t1 = append(t1, v.Edge, 1-v.AO)
					t2 = append(t2, metal, v.Mat.Rough-0.5)
				}
				idx = append(idx, j)
			}
			from += 3
		}
		mesh := &rl.Mesh{ // standalone, for the cgo reason in newPlanetMesh
			VertexCount: int32(len(loc)), TriangleCount: int32(len(idx) / 3),
			Vertices: &pos[0], Normals: &nrm[0], Texcoords: &t1[0], Texcoords2: &t2[0], Colors: &col[0], Indices: &idx[0],
		}
		rl.UploadMesh(mesh, false)
		out.parts = append(out.parts, *mesh)
		out.keep = append(out.keep, pos, nrm, t1, t2, col, idx)
	}
	return out
}

func uploadPatch(p *lookgen.Patch) lookPatch {
	mesh := &rl.Mesh{
		VertexCount: int32(len(p.Cell)), TriangleCount: int32(len(p.Idx) / 3),
		Vertices: &p.Pos[0], Normals: &p.Nrm[0], Texcoords: &p.Aux[0], Colors: &p.Mix[0], Indices: &p.Idx[0],
	}
	rl.UploadMesh(mesh, true)
	return lookPatch{
		mesh:   lookMesh{parts: []rl.Mesh{*mesh}, keep: []any{p.Pos, p.Nrm, p.Aux, p.Mix, p.Idx}, tris: len(p.Idx) / 3},
		center: p.Center, radius: p.Radius, aux: p.Aux, cell: p.Cell,
	}
}

func lookTexture(px []byte, n int) rl.Texture2D {
	img := rl.NewImage(px, int32(n), int32(n), 1, rl.UncompressedR8g8b8a8)
	t := rl.LoadTextureFromImage(img)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterAnisotropic8x)
	rl.SetTextureWrap(t, rl.WrapRepeat)
	return t
}

func newLookShader(vs, fs string) (lookShader, error) {
	sh := rl.LoadShaderFromMemory(vs, fs)
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return lookShader{}, fmt.Errorf("client: a look shader failed to compile (see raylib log)")
	}
	return wrapLookShader(sh), nil
}

func wrapLookShader(sh rl.Shader) lookShader {
	loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
	s := lookShader{Shader: sh, camPos: loc("camPos"), sunPos: loc("sunPos"), sunRadius: loc("sunRadius"), planetPos: loc("planetPos"),
		occ: loc("occluders"), occN: loc("occluderCount"), ambient: loc("ambient"), direct: loc("direct"),
		vp0: loc("shadowVP0"), vp1: loc("shadowVP1"), shadowInfo: loc("shadowInfo"), time: loc("time")}
	s.mat = newBorrowedMaterial(sh)
	for name, unit := range map[string]int32{
		"shadowMap0": unitShadow0, "shadowMap1": unitShadow1, "detailMap": unitDetail, "waveMap": unitWaves,
		"groundA": unitGroundA, "groundB": unitGroundB, "groundC": unitGroundC, "groundD": unitGroundD,
		"normalAB": unitNormalAB, "normalCD": unitNormalCD,
	} {
		setSampler(sh, name, unit)
	}
	return s
}

// setSampler points a sampler uniform at a texture unit, once.
func setSampler(sh rl.Shader, name string, unit int32) {
	if l := rl.GetShaderLocation(sh, name); l >= 0 {
		rl.EnableShader(sh.ID)
		rl.SetUniform(l, []int32{unit}, int32(rl.ShaderUniformInt), 1)
		rl.DisableShader()
	}
}

// newLookRenderer builds the look for quality q. light's instanced shader is
// the look's unit shader already (loadLighting).
func newLookRenderer(q Quality, scale float64, light *lighting) (*lookRenderer, error) {
	r := &lookRenderer{q: q, scale: scale, units: map[protocol.DefID]*lookUnit{}, bodies: map[protocol.BodyID]*lookBody{},
		batch: map[lookKey]*lookBatch{}, shadow: map[lookKey]*lookBatch{}}
	lookBeams = true
	var err error
	r.unit = wrapLookShader(light.instanced)
	r.plainLoc = rl.GetShaderLocation(light.instanced, "plainMesh")
	if r.ground, err = newLookShader(lookGroundVS, lookFS(q, lookLib, lookMacro, lookGroundFS)); err != nil {
		return nil, err
	}
	if r.water, err = newLookShader(lookGroundVS, lookFS(q, lookLib, lookWaterFS)); err != nil {
		return nil, err
	}
	if q == QualityHigh {
		if r.cloud, err = newLookShader(lookGroundVS, lookFS(q, lookLib, lookCloudFS)); err != nil {
			return nil, err
		}
		r.shell = rl.GenMeshSphere(1, 64, 64)
	}
	if r.prop, err = newLookShader(lookPropVS, lookFS(q, lookLib, lookMacro, lookPropFS)); err != nil {
		return nil, err
	}

	n := 1024
	if q == QualityLow {
		n = 512
	}
	g := lookgen.NewGround(n)
	for _, px := range [][]byte{lookgen.Detail(n), lookgen.Waves(n), g.Albedo[lookgen.Grass], g.Albedo[lookgen.Dirt], g.Albedo[lookgen.Stone], g.Albedo[lookgen.Sand], g.Normal[0], g.Normal[1]} {
		r.tex = append(r.tex, lookTexture(px, n))
	}
	for id, make := range lookModels {
		u := &lookUnit{}
		for lod := range lookgen.NumLODs {
			if q == QualityLow && lod == lookgen.LOD0 {
				continue // Low starts at the middle level
			}
			m := make(lod)
			for g := range m.Groups {
				if len(m.Groups[g].I) > 0 {
					u.lod[lod][g] = uploadLook(&m.Groups[g])
				}
			}
		}
		if q == QualityLow {
			u.lod[lookgen.LOD0] = u.lod[lookgen.LOD1]
		}
		r.units[id] = u
	}
	for i := range r.rocks {
		lod := lookgen.LOD0
		if q == QualityLow {
			lod = lookgen.LOD1
		}
		r.rocks[i] = uploadLook(lookgen.Rock(i+1, lod))
	}
	if q == QualityLow {
		return r, nil
	}
	for i := range r.tufts {
		r.tufts[i] = uploadLook(lookgen.Tuft(i+1, 16))
	}
	r.depthInst = newBorrowedMaterial(rl.LoadShaderFromMemory(lookDepthInstVS, lookDepthFS))
	r.depthMesh = newBorrowedMaterial(rl.LoadShaderFromMemory(lookDepthVS, lookDepthFS))
	r.overlay = rl.LoadShaderFromMemory("", lookOverlayFS)
	decalMat = rl.LoadMaterialDefault()
	decalMat.Shader = r.overlay
	r.setGain(overlayGain)
	for i := range r.shadowRT {
		if r.shadowRT[i], err = depthTarget(lookShadowSize, lookShadowSize); err != nil {
			return nil, err
		}
	}
	r.post, err = newLookPost()
	return r, err
}

// depthTarget is a framebuffer with only a depth texture.
func depthTarget(w, h int32) (rl.RenderTexture2D, error) {
	id := rl.LoadFramebuffer()
	rl.EnableFramebuffer(id)
	d := rl.LoadTextureDepth(w, h, false)
	rl.FramebufferAttach(id, d, rl.AttachmentDepth, rl.AttachmentTexture2d, 0)
	ok := rl.FramebufferComplete(id)
	rl.DisableFramebuffer()
	if !ok {
		return rl.RenderTexture2D{}, fmt.Errorf("client: no depth-only framebuffer on this graphics card")
	}
	return rl.RenderTexture2D{ID: id, Texture: rl.Texture2D{Width: w, Height: h, Mipmaps: 1}, Depth: rl.Texture2D{ID: d, Width: w, Height: h, Mipmaps: 1}}, nil
}

func bindTexture(unit int32, id uint32) {
	rl.ActiveTextureSlot(unit)
	rl.EnableTexture(id)
	rl.ActiveTextureSlot(0)
}

// addBody builds the refined ground of one body.
func (r *lookRenderer) addBody(td protocol.TerrainData, moon bool) {
	k := 4
	if r.q == QualityLow {
		k = 2
	}
	b := &lookBody{surf: lookgen.NewSurface(td), sea: td.SeaLevel, moon: moon}
	land, water := b.surf.Build(k)
	for i := range land {
		b.land = append(b.land, uploadPatch(&land[i]))
	}
	for i := range water {
		b.water = append(b.water, uploadPatch(&water[i]))
	}
	r.bodies[td.Body] = b
}

// applyFog writes the fog of war into the ground and water vertices.
func (r *lookRenderer) applyFog(id protocol.BodyID, visible []bool) {
	b := r.bodies[id]
	if b == nil {
		return
	}
	for _, list := range [2][]lookPatch{b.land, b.water} {
		for i := range list {
			p := &list[i]
			dirty := false
			for j, c := range p.cell {
				v := float32(1)
				if visible != nil && !visible[c] {
					v = 0
				}
				if p.aux[2*j+1] != v {
					p.aux[2*j+1], dirty = v, true
				}
			}
			if dirty {
				rl.UpdateMeshBuffer(p.mesh.parts[0], 1, floatBytes(p.aux), 0)
			}
		}
	}
}

// ---------------------------------------------------------------- per frame

// sceneUniforms gives every look shader this frame's camera and sun.
func (r *lookRenderer) sceneUniforms(a *App, alpha float64, cam rl.Camera3D) {
	sun, occ := sunPosition(a.curr), sceneOccluders(a.curr, func(id protocol.BodyID) mathx.Vec3 { return a.bodyPos(id, alpha) })
	flat := make([]float32, 4*maxOccluders)
	n := min(len(occ), maxOccluders)
	for i := range n {
		copy(flat[4*i:], []float32{float32(occ[i].center.X), float32(occ[i].center.Y), float32(occ[i].center.Z), float32(occ[i].radius)})
	}
	direct := float32(1)
	if r.q == QualityHigh {
		direct = 0
	}
	for i, t := range r.tex {
		bindTexture(int32(unitDetail+i), t.ID)
	}
	planet := a.bodyPos(a.focus, alpha)
	for _, s := range []*lookShader{&r.unit, &r.ground, &r.water, &r.prop, &r.cloud} {
		if s.ID == 0 {
			continue
		}
		f := func(loc int32, v ...float32) {
			if loc >= 0 {
				rl.SetShaderValue(s.Shader, loc, v, [5]rl.ShaderUniformDataType{0, rl.ShaderUniformFloat, rl.ShaderUniformVec2, rl.ShaderUniformVec3, rl.ShaderUniformVec4}[len(v)])
			}
		}
		f(s.camPos, cam.Position.X, cam.Position.Y, cam.Position.Z)
		f(s.sunPos, v3f(sun)...)
		f(s.sunRadius, float32(sunRadius(a.curr)))
		f(s.planetPos, v3f(planet)...)
		f(s.occN, float32(n))
		f(s.ambient, float32(ambientUnits))
		f(s.direct, direct)
		f(s.time, float32(r.clock))
		if s.occ >= 0 {
			rl.SetShaderValueV(s.Shader, s.occ, flat, rl.ShaderUniformVec4, maxOccluders)
		}
	}
}

// lookAt finds the ground point the camera is looking at and how far it is.
func (r *lookRenderer) lookAt(a *App, alpha float64, cam rl.Camera3D) {
	pos, dir := mvec(cam.Position), mvec(cam.Target).Sub(mvec(cam.Position)).Norm()
	c, rad := a.bodyPos(a.focus, alpha), a.bodyRadius(a.focus)
	oc := pos.Sub(c)
	b := oc.Dot(dir)
	disc := b*b - oc.LenSq() + rad*rad
	alt := math.Max(oc.Len()-rad, 1)
	t := alt * 4
	if disc > 0 && -b-math.Sqrt(disc) > 0 {
		t = math.Min(-b-math.Sqrt(disc), alt*8)
	}
	if a.lookCam != nil { // staged shots know what they look at
		t = mvec(cam.Target).Dist(pos)
	}
	r.focus, r.dist = pos.Add(dir.Scale(t)), t
}

// queue sorts this frame's detailed units into batches. It reports false for
// units that keep their primitives.
func (r *lookRenderer) queue(v *unitView, pose *animPose, cam mathx.Vec3, screenH float64) bool {
	u := r.units[v.state.Def]
	if u == nil {
		return false
	}
	px := modelPx(v.radius, v.center.Dist(cam), screenH, 45)
	lod := lookgen.LOD2
	switch {
	case px > 230:
		lod = lookgen.LOD0
	case px > 34:
		lod = lookgen.LOD1
	}
	if r.q == QualityLow && px < 70 {
		lod = lookgen.LOD2
	}
	owner := int(v.state.Owner) % len(teamColors)
	ghost := v.state.Built < 1
	add := func(m map[lookKey]*lookBatch, lod int, g lookgen.Group, mat rl.Matrix) {
		mesh := &u.lod[lod][g]
		if len(mesh.parts) == 0 {
			return
		}
		k := lookKey{v.state.Def, lod, g, owner, ghost}
		b := m[k]
		if b == nil {
			b = &lookBatch{mesh: mesh, owner: owner, ghost: ghost}
			m[k] = b
			r.order = append(r.order, k)
		}
		b.mats = append(b.mats, mat)
	}
	for g := range lookgen.NumGroups {
		f := v.xform
		if pose != nil && v.model.rig[lookGroups[g]].used {
			f = v.xform.then(pose.group[lookGroups[g]])
			if g == lookgen.Barrel && pose.kick {
				f = f.then(translate(mathx.V3(0, 0, pose.recoil.T.Y)))
			}
		}
		m := toMatrix(f)
		add(r.batch, lod, g, m)
		if r.q == QualityHigh && !ghost && v.info.Layer != protocol.LayerOrbital {
			add(r.shadow, min(lod+1, lookgen.LOD2), g, m)
		}
	}
	return true
}

// overlayGain is how much light raylib's own shapes give off per unit of
// display color; lightPoolGain is the same for the pools under units at night,
// which are faint in display color but would be floodlights as light.
const (
	overlayGain   = 1.6
	lightPoolGain = 0.16
)

func (r *lookRenderer) setGain(g float32) {
	rl.DrawRenderBatchActive() // what is queued keeps the old value
	rl.SetShaderValue(r.overlay, rl.GetShaderLocation(r.overlay, "gain"), []float32{g}, rl.ShaderUniformFloat)
}

// setPlain tells the unit shader whether the next draws are old primitives,
// which carry no wear or material data.
func (r *lookRenderer) setPlain(v float32) {
	rl.SetShaderValue(r.unit.Shader, r.plainLoc, []float32{v}, rl.ShaderUniformFloat)
}

func (r *lookRenderer) reset() {
	for _, m := range []map[lookKey]*lookBatch{r.batch, r.shadow} {
		for _, b := range m {
			b.mats = b.mats[:0]
		}
	}
	r.stats = lookStats{}
}

func (r *lookRenderer) drawInstanced(m *lookMesh, mat rl.Material, mats []rl.Matrix) {
	for _, p := range m.parts {
		rl.DrawMeshInstanced(p, mat, mats, len(mats))
		r.stats.draws++
	}
	r.stats.tris += m.tris * len(mats)
}

// flushUnits draws the queued detailed units, solid ones first.
func (r *lookRenderer) flushUnits() {
	for _, ghost := range [2]bool{false, true} {
		for _, k := range r.order {
			b := r.batch[k]
			if b == nil || len(b.mats) == 0 || b.ghost != ghost {
				continue
			}
			col := teamColors[b.owner]
			if ghost {
				col.A = ghostAlpha
			}
			r.unit.mat.GetMap(rl.MapDiffuse).Color = col
			r.drawInstanced(b.mesh, r.unit.mat.Material, b.mats)
		}
	}
	// Forget keys that were not used, so order does not grow.
	live := r.order[:0]
	seen := map[lookKey]bool{}
	for _, k := range r.order {
		if !seen[k] {
			seen[k] = true
			live = append(live, k)
		}
	}
	r.order = live
}

// inView is a cheap test of a sphere against the camera cone, and against the
// planet's own horizon.
func inView(cam camView, aspect float64, center mathx.Vec3, radius float64, planet mathx.Vec3, planetR float64) bool {
	d := center.Sub(cam.Pos)
	z := d.Dot(cam.Forward)
	if z < -radius {
		return false
	}
	half := math.Atan(math.Tan(22.5*math.Pi/180) * math.Hypot(1, aspect))
	side := math.Sqrt(math.Max(d.LenSq()-z*z, 0))
	if side*math.Cos(half)-z*math.Sin(half) > radius {
		return false
	}
	// Beyond the horizon: the far side of the planet.
	n := center.Sub(planet).Norm()
	alt := cam.Pos.Sub(planet)
	cosH := math.Min(1, (planetR-6)/math.Max(alt.Len(), 1))
	ang := math.Acos(mathx.Clamp(n.Dot(alt.Norm()), -1, 1))
	return ang < math.Acos(cosH)+math.Acos(math.Min(1, (planetR-6)/(planetR+30)))+radius/planetR
}

func (r *lookRenderer) drawPatches(list []lookPatch, mat rl.Material, at mathx.Vec3, keep func(p *lookPatch) bool) {
	m := rl.MatrixTranslate(float32(at.X), float32(at.Y), float32(at.Z))
	for i := range list {
		p := &list[i]
		if !keep(p) {
			continue
		}
		rl.DrawMesh(p.mesh.parts[0], mat, m)
		r.stats.draws++
		r.stats.tris += p.mesh.tris
	}
}

// updateProps refreshes the scattered rocks and grass when the view has moved
// far enough.
func (r *lookRenderer) updateProps(a *App, alpha float64) {
	b := r.bodies[a.focus]
	if b == nil || b.moon {
		r.propOK = false
		return
	}
	c := a.bodyPos(a.focus, alpha)
	at := r.focus.Sub(c)
	if r.propOK && at.Dist(r.propAt) < 6 {
		return
	}
	r.propAt, r.propOK = at, true
	type site struct {
		p mathx.Vec3
		r float64
	}
	var built []site
	for i := range a.units {
		v := &a.units[i]
		if v.info.Kind == protocol.DefStructure && v.state.Body == a.focus {
			built = append(built, site{v.ground.Sub(c), v.info.Radius * 1.25})
		}
	}
	keep := func(p mathx.Vec3) bool {
		for _, s := range built {
			if p.Dist(s.p) < s.r {
				return false
			}
		}
		return true
	}
	density := 1.0
	reach := lookGrassReach
	if r.q == QualityLow {
		density = 0
		reach = 180
	}
	for i := range r.grass {
		r.grass[i], r.stones[i] = r.grass[i][:0], r.stones[i][:0]
	}
	for _, s := range b.surf.Scatter(at, reach, density, keep) {
		fwd := rotateAbout(mathx.Vec3{}, s.Up, s.Turn).applyDir(s.Up.AnyPerp().Norm())
		m := toMatrix(modelFrame(s.Pos, s.Up, fwd, s.Size, 1))
		if s.Kind == lookgen.SpotRock {
			r.stones[s.Variant%4] = append(r.stones[s.Variant%4], m)
		} else {
			r.grass[s.Variant%4] = append(r.grass[s.Variant%4], m)
		}
	}
}

// drawProps draws the rocks and grass with mat (nil = their own shader).
func (r *lookRenderer) drawProps(planet mathx.Vec3, mat *rl.Material, grass bool) {
	if !r.propOK {
		return
	}
	own := r.prop.mat.Material
	rockLoc := rl.GetShaderLocation(r.prop.Shader, "rock")
	put := func(mesh *lookMesh, local []rl.Matrix) {
		if len(local) == 0 || len(mesh.parts) == 0 {
			return
		}
		r.props = append(r.props[:0], local...)
		for i := range r.props {
			r.props[i].M12 += float32(planet.X)
			r.props[i].M13 += float32(planet.Y)
			r.props[i].M14 += float32(planet.Z)
		}
		m := own
		if mat != nil {
			m = *mat
		}
		r.drawInstanced(mesh, m, r.props)
	}
	rl.SetShaderValue(r.prop.Shader, rockLoc, []float32{1}, rl.ShaderUniformFloat)
	for i := range r.rocks {
		put(&r.rocks[i], r.stones[i])
	}
	if !grass {
		return
	}
	rl.SetShaderValue(r.prop.Shader, rockLoc, []float32{0}, rl.ShaderUniformFloat)
	rl.DisableBackfaceCulling()
	for i := range r.tufts {
		put(&r.tufts[i], r.grass[i])
	}
	rl.EnableBackfaceCulling()
}

// drawGround replaces planetMesh.draw: textured land, then the metal spots.
func (r *lookRenderer) drawGround(a *App, pm *planetMesh, center mathx.Vec3) {
	b := r.bodies[pm.body]
	if b == nil {
		return
	}
	moon := float32(0)
	if b.moon {
		moon = 1
	}
	set := func(s *lookShader) {
		rl.SetShaderValue(s.Shader, s.planetPos, v3f(center), rl.ShaderUniformVec3)
	}
	set(&r.ground)
	rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "seaLevel"), []float32{float32(b.sea)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "moon"), []float32{moon}, rl.ShaderUniformFloat)
	cam := a.camView()
	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	see := func(p *lookPatch) bool {
		return inView(cam, aspect, center.Add(p.center), p.radius, center, pm.terrain.Radius)
	}
	r.drawPatches(b.land, r.ground.mat.Material, center, see)
	pm.drawMetal(center, a.unitR)
	if pm.body == a.focus {
		r.drawProps(center, nil, r.q == QualityHigh)
	}
}

// drawWater goes after every solid thing: it is see-through at the shore.
func (r *lookRenderer) drawWater(a *App, alpha float64) {
	cam := a.camView()
	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	rl.DisableDepthMask()
	for _, pm := range a.planets {
		b := r.bodies[pm.body]
		if b == nil {
			continue
		}
		center := a.bodyPos(pm.body, alpha)
		rl.SetShaderValue(r.water.Shader, r.water.planetPos, v3f(center), rl.ShaderUniformVec3)
		r.drawPatches(b.water, r.water.mat.Material, center, func(p *lookPatch) bool {
			return inView(cam, aspect, center.Add(p.center), p.radius, center, pm.terrain.Radius)
		})
	}
	rl.EnableDepthMask()
}

// drawClouds draws the focused body's clouds, from below only.
func (r *lookRenderer) drawClouds(a *App, alpha float64) {
	td, ok := a.terrainOf(a.focus)
	if !ok || r.cloud.ID == 0 || td.Atmosphere.Height <= 0 {
		return
	}
	const height = 190.0
	c := a.bodyPos(a.focus, alpha)
	fade := 1 - smoothstep(0.35, 0.8, (a.camView().Pos.Sub(c).Len()-td.Radius)/height)
	if fade <= 0 {
		return
	}
	rl.SetShaderValue(r.cloud.Shader, rl.GetShaderLocation(r.cloud.Shader, "fade"), []float32{float32(fade)}, rl.ShaderUniformFloat)
	k := float32(td.Radius + height)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.DrawMesh(r.shell, r.cloud.mat.Material, rl.MatrixMultiply(rl.MatrixScale(k, k, k), rl.MatrixTranslate(float32(c.X), float32(c.Y), float32(c.Z))))
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// drawShadowMaps renders the scene's depth as the sun sees it, twice: a tight
// map around what the camera looks at and a wide one around that.
func (r *lookRenderer) drawShadowMaps(a *App, alpha float64) {
	planet := a.bodyPos(a.focus, alpha)
	L := sunDirAt(sunPosition(a.curr), r.focus)
	ax := mathx.V3(0, 1, 0).ProjectOnPlane(L)
	if ax.LenSq() < 1e-6 {
		ax = L.AnyPerp()
	}
	upv := ax.Norm()
	side := upv.Cross(L)
	half := [2]float64{mathx.Clamp(r.dist*0.95, 24, 420), mathx.Clamp(r.dist*4.2, 110, 1100)}
	near, far := rl.GetCullDistanceNear(), rl.GetCullDistanceFar()
	var vp [2]rl.Matrix
	const back = 900.0
	for i := range r.shadowRT {
		// Snap to whole shadow texels so edges do not crawl as the camera moves.
		texel := 2 * half[i] / lookShadowSize
		local := r.focus.Sub(planet)
		snap := func(d mathx.Vec3) mathx.Vec3 { x := local.Dot(d); return d.Scale(math.Round(x/texel) * texel) }
		c := planet.Add(snap(side)).Add(snap(upv)).Add(L.Scale(local.Dot(L)))
		rl.SetClipPlanes(1, 2*back)
		rl.BeginTextureMode(r.shadowRT[i])
		rl.ClearBackground(rl.White)
		rl.BeginMode3D(rl.Camera3D{Position: vec(c.Add(L.Scale(back))), Target: vec(c), Up: vec(upv), Fovy: float32(2 * half[i]), Projection: rl.CameraOrthographic})
		vp[i] = rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection())
		if b := r.bodies[a.focus]; b != nil {
			r.drawPatches(b.land, r.depthMesh.Material, planet, func(p *lookPatch) bool {
				d := planet.Add(p.center).Sub(c)
				return d.Sub(L.Scale(d.Dot(L))).Len() < half[i]*1.42+p.radius && d.Dot(L) > -back/2
			})
			if i == 0 {
				r.drawProps(planet, &r.depthInst.Material, r.dist < 70)
			}
		}
		for _, k := range r.order {
			if sb := r.shadow[k]; sb != nil && len(sb.mats) > 0 {
				r.drawInstanced(sb.mesh, r.depthInst.Material, sb.mats)
			}
		}
		a.unitR.flushDepth(r.depthInst.Material)
		rl.EndMode3D()
		rl.EndTextureMode()
	}
	rl.SetClipPlanes(near, far)
	info := []float32{float32(2 * half[0] / lookShadowSize), float32(2 * half[1] / lookShadowSize), lookShadowSize, 1}
	for _, s := range []*lookShader{&r.unit, &r.ground, &r.water, &r.prop} {
		if s.vp0 >= 0 {
			rl.SetShaderValueMatrix(s.Shader, s.vp0, vp[0])
			rl.SetShaderValueMatrix(s.Shader, s.vp1, vp[1])
			rl.SetShaderValue(s.Shader, s.shadowInfo, info, rl.ShaderUniformVec4)
		}
	}
	bindTexture(unitShadow0, r.shadowRT[0].Depth.ID)
	bindTexture(unitShadow1, r.shadowRT[1].Depth.ID)
}

// begin prepares a frame: batches, shadow maps, and in High the light buffer
// that replaces the window as the target until end.
func (r *lookRenderer) begin(a *App, alpha float64) {
	cam := a.camera3D()
	r.lookAt(a, alpha, cam)
	if a.cfg.ScreenshotPath != "" || a.cfg.RecordDir != "" {
		r.clock = float64(a.frameNo) / 60
	} else {
		r.clock = math.Mod(r.clock+float64(rl.GetFrameTime()), 3600)
	}
	r.reset()
	a.unitR.look = r
	r.setPlain(1)
	a.unitR.queueUnits(a.units, mvec(cam.Position), float64(rl.GetScreenHeight()))
	if a.sys.mix < 0.3 {
		r.updateProps(a, alpha)
	} else {
		r.propOK = false
	}
	r.sceneUniforms(a, alpha, cam)
	if r.q != QualityHigh {
		return
	}
	r.drawShadowMaps(a, alpha)
	r.post.begin(r.scale)
}

// end finishes a High frame: the light buffer becomes the picture.
func (r *lookRenderer) end(a *App) {
	if r.q == QualityHigh {
		r.post.end(a, r.scale)
	}
}

func (r *lookRenderer) unload() {
	for _, t := range r.tex {
		rl.UnloadTexture(t)
	}
	for _, s := range []*lookShader{&r.ground, &r.water, &r.prop} {
		rl.UnloadShader(s.Shader)
	}
	// Meshes and framebuffers go with the window: this is a test build.
}
