package client

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The graphics look test (docs/looktest/README.md): a second way to draw the
// world, chosen with -look. Classic is the game as it was. Low and High draw
// the light tank and the vehicle factory as generated detailed models on
// textured ground; High adds finer shadow maps, reflections, grass, soft contact
// shadows, glow and a film-like finish. Nothing here touches the sim.

// Quality is a graphics level.
type Quality int

const (
	QualityClassic Quality = iota
	QualityLow
	QualityHigh
)

// qualityNames are the values of the quality setting and the -look flag.
var qualityNames = []string{"classic", "low", "high"}

func (q Quality) String() string { return qualityNames[q] }

// ParseQuality reads a quality's name.
func ParseQuality(s string) (Quality, error) {
	if i := slices.Index(qualityNames, s); i >= 0 {
		return Quality(i), nil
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
	lookGrassReach = 95.0 // world units from the camera's focus that grass is drawn to
)

// lookMesh is one uploaded mesh, split where it passes 65k vertices. The
// buffers are Go-owned and must outlive it.
type lookMesh struct {
	parts []rl.Mesh
	keep  []any
	tris  int
}

type lookShader struct {
	rl.Shader
	mat borrowedMaterial
	camPos, sunPos, sunRadius, planetPos, occ, occN, ambient, moonshine, opening, direct, field,
	vp0, vp1, shadowInfo, time,
	lampAt, lampCol, lampN int32
}

// lookRenderer owns everything the look test adds.
type lookRenderer struct {
	rocket rocketLook // liftoff.go
	q      Quality
	scale  float64       // High: scene pixels per window pixel, each way; 0 = lookScaleFor the window
	gone   chan struct{} // closed by unload

	unit, ground, water, prop lookShader
	cloud                     lookShader // High only
	shell                     rl.Mesh
	depthInst, depthMesh      borrowedMaterial
	flatInst                  borrowedMaterial // Low's trees
	overlay                   rl.Shader

	tex     []rl.Texture2D // bound to unitDetail..unitNormalCD
	units   map[protocol.DefID]*lookUnit
	order   []*lookUnit  // table order, so frames draw the same way
	built   chan lookJob // finished LOD0 meshes, waiting for upload
	spot    lookMesh     // metal deposit
	wait    bool         // screenshots and recordings: build missing detail before drawing
	waited  float64      // seconds spent on missing detail because of wait
	fx      *lookFX
	solid   instBatch    // every unit this frame
	shade   [2]instBatch // the same as shadow casters
	rockB   instBatch    // rocks and grass near the view, planet-local; kept until it moves
	grassB  instBatch
	sun     lookSun
	scratch []rl.Matrix

	bodies  map[protocol.BodyID]*lookBody
	flora   floraMeshes
	floraOf protocol.BodyID // the body whose plants are gathered
	rocks   [4]lookMesh
	tufts   [4]lookMesh
	props   props

	shadowRT [2]rl.RenderTexture2D
	casts    sunMaps // what they cover this frame
	far      farShadows
	post     *lookPost
	ease     easeOff
	focus    mathx.Vec3 // world point the camera looks at
	dist     float64
	clock    float64
	stats    lookStats
	camAt    mathx.Vec3 // this frame's camera and sun, as the shaders have them
	sunAt    mathx.Vec3
	plainLoc int32

	// Under the units, for feet (spider.go); terrain is nil for a picture.
	terrain surfaceNearFunc
	planet  mathx.Vec3
	body    protocol.BodyID
	hint    int32
	legs    spiderStance // of the unit being queued
}

type lookStats struct{ tris, draws int }

type lookPatch struct {
	mesh   lookMesh
	center mathx.Vec3
	radius float64
	aux    []float32
	tri    []int32 // per run of len(bary) vertices: its sim triangle
	bary   [][2]float32
}

type lookBody struct {
	surf        *lookgen.Surface
	td          *protocol.TerrainData
	seen        []float32 // per cell: how far it is out of the fog, blended with its neighbors
	land, water []lookPatch
	plates      []lookPatch // platforms (PD-5)
	sea         float64
	kind        protocol.PlanetKind
	flora       *flora
}

// inField is the shaders' field: a match is drawn with dust, wear and dry
// colors, the menus' planets stay clean (lookLib).
func inField() float32 {
	if inMenus {
		return 0
	}
	return 1
}

func (a *App) lookOn() bool { return a.look != nil }

// packedMesh is a generated mesh laid out for the GPU. Packing needs no
// window, so it runs on any goroutine.
type packedMesh struct {
	parts []packedPart
	tris  int
}

type packedPart struct {
	pos, nrm, t1, t2 []float32
	col              []uint8
	idx              []uint16
}

func packLook(m *lookgen.Mesh) packedMesh {
	out := packedMesh{tris: m.Tris()}
	const limit = 65000
	loc := make([]int32, len(m.V)) // index in the current part + 1
	for from := 0; from < len(m.I); {
		clear(loc)
		var p packedPart
		n := 0
		for from < len(m.I) && n < limit-3 {
			for _, i := range m.I[from : from+3] {
				if loc[i] == 0 {
					n++
					loc[i] = int32(n)
					v := &m.V[i]
					p.pos = append(p.pos, float32(v.P.X), float32(v.P.Y), float32(v.P.Z))
					p.nrm = append(p.nrm, float32(v.N.X), float32(v.N.Y), float32(v.N.Z))
					team := uint8(0)
					if v.Mat.Team {
						team = 255
					}
					metal := v.Mat.Metal
					if v.Mat.Emit > 0 {
						metal = 2 + v.Mat.Emit
					}
					p.col = append(p.col, v.Mat.Col[0], v.Mat.Col[1], v.Mat.Col[2], team)
					p.t1 = append(p.t1, v.Edge, 1-v.AO)
					p.t2 = append(p.t2, metal, v.Mat.Rough-0.5)
				}
				p.idx = append(p.idx, uint16(loc[i]-1))
			}
			from += 3
		}
		out.parts = append(out.parts, p)
	}
	return out
}

func (m *packedMesh) upload() lookMesh {
	out := lookMesh{tris: m.tris}
	for i := range m.parts {
		p := &m.parts[i]
		mesh := &rl.Mesh{ // standalone, for the cgo reason in planetMesh.upload
			VertexCount: int32(len(p.pos) / 3), TriangleCount: int32(len(p.idx) / 3),
			Vertices: &p.pos[0], Normals: &p.nrm[0], Texcoords: &p.t1[0], Texcoords2: &p.t2[0], Colors: &p.col[0], Indices: &p.idx[0],
		}
		rl.UploadMesh(mesh, false)
		out.parts = append(out.parts, *mesh)
		out.keep = append(out.keep, p.pos, p.nrm, p.t1, p.t2, p.col, p.idx)
	}
	return out
}

// uploadLook packs and uploads a generated mesh.
func uploadLook(m *lookgen.Mesh) lookMesh {
	p := packLook(m)
	return p.upload()
}

func uploadPatch(p *lookgen.Patch) lookPatch {
	mesh := &rl.Mesh{
		VertexCount: int32(len(p.Pos) / 3), TriangleCount: int32(len(p.Idx) / 3),
		Vertices: &p.Pos[0], Normals: &p.Nrm[0], Texcoords: &p.Aux[0], Tangents: &p.Clime[0], Colors: &p.Mix[0], Indices: &p.Idx[0],
	}
	rl.UploadMesh(mesh, true)
	return lookPatch{
		mesh:   lookMesh{parts: []rl.Mesh{*mesh}, keep: []any{p.Pos, p.Nrm, p.Aux, p.Mix, p.Idx, p.Clime}, tris: len(p.Idx) / 3},
		center: p.Center, radius: p.Radius, aux: p.Aux, tri: p.Tri, bary: p.Bary,
	}
}

// lookTexture uploads one of the generated textures. It must be read through
// its mipmaps, which raylib's anisotropic filter setting by itself leaves
// off: reading the full size everywhere took a third of a frame of an M5 Pro
// in a big battle. The shaders keep slanted ground crisp (slantSize).
func lookTexture(px []byte, n int) rl.Texture2D {
	img := rl.NewImage(px, int32(n), int32(n), 1, rl.UncompressedR8g8b8a8)
	t := rl.LoadTextureFromImage(img)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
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
		occ: loc("occluders"), occN: loc("occluderCount"), ambient: loc("ambient"), moonshine: loc("moonshine"), opening: loc("opening"), direct: loc("direct"), field: loc("field"),
		vp0: loc("shadowVP0"), vp1: loc("shadowVP1"), shadowInfo: loc("shadowInfo"), time: loc("time"),
		lampAt: loc("lampAt"), lampCol: loc("lampCol"), lampN: loc("lampN")}
	s.mat = newBorrowedMaterial(sh)
	rl.SetShaderValue(sh, s.field, []float32{1}, rl.ShaderUniformFloat) // for pictures made before the first frame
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
	r := &lookRenderer{q: q, scale: scale, gone: make(chan struct{}), units: map[protocol.DefID]*lookUnit{}, bodies: map[protocol.BodyID]*lookBody{}}
	var err error
	r.fx = newLookFX(q)
	r.unit = wrapLookShader(light.instanced)
	r.plainLoc = rl.GetShaderLocation(light.instanced, "plainMesh")
	r.setTeams()
	if r.ground, err = newLookShader(groundVS, lookFS(q, lookLib, lookMacro, lookWeather, lookGroundFS)); err != nil {
		return r, err
	}
	if r.water, err = newLookShader(lookGroundVS, lookFS(q, lookLib, lookWeather, lookWaterFS)); err != nil {
		return r, err
	}
	if q == QualityHigh {
		if r.cloud, err = newLookShader(lookGroundVS, lookFS(q, lookLib, lookCloudFS)); err != nil {
			return r, err
		}
		r.shell = rl.GenMeshSphere(1, 64, 64)
	}
	if r.prop, err = newLookShader(lookPropVS, lookFS(q, lookLib, lookMacro, lookPropFS)); err != nil {
		return r, err
	}

	if err = r.sun.load(); err != nil {
		return r, err
	}

	n := 1024
	if q == QualityLow {
		n = 512
	}
	g := lookgen.NewGround(n)
	for _, px := range [][]byte{lookgen.Detail(n), lookgen.Waves(n), g.Albedo[lookgen.Grass], g.Albedo[lookgen.Dirt], g.Albedo[lookgen.Stone], g.Albedo[lookgen.Sand], g.Normal[0], g.Normal[1]} {
		r.tex = append(r.tex, lookTexture(px, n))
	}
	r.buildUnits()
	r.rocket.load(r)
	spotLOD := lookgen.LOD0
	if q == QualityLow {
		spotLOD = lookgen.LOD1
	}
	r.spot = uploadLook(lookgen.MetalSpot(spotLOD))
	if err = r.fx.load(q); err != nil {
		return r, err
	}
	r.flora.load(q)
	for i := range r.rocks {
		lod := lookgen.LOD0
		if q == QualityLow {
			lod = lookgen.LOD1
		}
		r.rocks[i] = uploadLook(lookgen.Rock(i+1, lod))
	}
	if q == QualityLow {
		r.flatInst = newBorrowedMaterial(rl.LoadShaderFromMemory(lookFlatVS, lookFlatFS))
		r.depthInst = newBorrowedMaterial(rl.LoadShaderFromMemory(lookDepthInstVS, lookDepthFS))
		shadowTexels = lowTexels
		if t, err := depthTarget(lowTexels, lowTexels); err == nil { // Low has to run on any card: without it there are no shadows
			r.shadowRT[0] = t
		}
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
		if r.shadowRT[i], err = depthTarget(int32(shadowTexels), int32(shadowTexels)); err != nil {
			return r, err
		}
	}
	r.post, err = newLookPost()
	return r, err
}

// setTeams gives the unit shader the players' colors.
func (r *lookRenderer) setTeams() {
	teams := make([]float32, 0, 3*numOwners)
	for _, c := range teamColors {
		teams = append(teams, float32(c.R)/255, float32(c.G)/255, float32(c.B)/255)
	}
	rl.SetShaderValueV(r.unit.Shader, rl.GetShaderLocation(r.unit.Shader, "teams"), teams, rl.ShaderUniformVec3, numOwners)
}

// lookPixels is about how many pixels High draws a frame when nothing sets
// its scale: 2 x 2 per window pixel at 1280 x 800, fewer in a bigger window,
// so a large screen gets smoother edges only as far as the speed allows.
const lookPixels = 1280 * 800 * 4

func (r *lookRenderer) sceneScale() float64 {
	if r.scale > 0 {
		return r.scale
	}
	if s := effects.smoothing(); s > 0 {
		return s
	}
	if r.ease.scale > 0 {
		return r.ease.scale
	}
	return lookScaleFor(rl.GetScreenWidth(), rl.GetScreenHeight())
}

func lookScaleFor(w, h int) float64 {
	s := math.Sqrt(lookPixels / math.Max(1, float64(w*h)))
	return mathx.Clamp(math.Round(s*8)/8, 1, 2)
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

// builtBody is a lookBody whose ground isn't on the graphics card yet.
type builtBody struct {
	*lookBody
	landP, waterP, plateP []lookgen.Patch
}

// buildLookBody builds the refined ground of pm's body and has everything on it
// stand on that. It needs no window and runs on any goroutine; uploadBody
// finishes it. pm must not be drawn yet: it gets the finer ground.
func buildLookBody(pm *planetMesh, q Quality) builtBody {
	td := pm.terrain
	fine := 2.3 // world units between the ground's vertices
	if q == QualityLow {
		fine = 3.4
	}
	gap := td.Radius * math.Sqrt(4*math.Pi/float64(len(td.Cells)))
	k := max(1, min(6, int(math.Round(gap/fine))))
	if td.Look.Kind.Gas() { // smooth: only its outline has to be round
		k = 2
	}
	b := &lookBody{surf: lookgen.NewSurface(td, pm.loc, k), td: &pm.terrain, sea: td.SeaLevel, kind: td.Look.Kind}
	b.flora = newFlora(b.surf.Grow(), q)
	b.flora.stand(b.surf)
	land, water := b.surf.Build()
	plates := b.surf.Plates()
	b.surf.Raise() // from here on everything stands on the platforms
	pm.tiles.setFine(b.surf)
	pm.placeMetal() // on the new ground
	return builtBody{b, land, water, plates}
}

func (r *lookRenderer) uploadBody(id protocol.BodyID, b builtBody) {
	for i := range b.landP {
		b.land = append(b.land, uploadPatch(&b.landP[i]))
	}
	for i := range b.waterP {
		b.water = append(b.water, uploadPatch(&b.waterP[i]))
	}
	for i := range b.plateP {
		b.plates = append(b.plates, uploadPatch(&b.plateP[i]))
	}
	r.bodies[id] = b.lookBody
}

// applyFog writes the fog of war into the ground and water vertices. The
// cells' yes or no is blended with their neighbors' first, so the edge of
// sight is a smooth line (the shader draws it where the blend passes half).
func (r *lookRenderer) applyFog(id protocol.BodyID, visible []bool) {
	b := r.bodies[id]
	if b == nil {
		return
	}
	next := softCells(visible, b.td.Neighbors)
	t := b.td.Triangles
	same := func(f int32) bool {
		if b.seen == nil {
			return false
		}
		for _, c := range t[3*f : 3*f+3] {
			if next[c] != b.seen[c] {
				return false
			}
		}
		return true
	}
	for _, list := range [3][]lookPatch{b.land, b.water, b.plates} {
		for i := range list {
			p := &list[i]
			dirty := false
			for j, f := range p.tri {
				if same(f) {
					continue
				}
				dirty = true
				v0, v1, v2 := next[t[3*f]], next[t[3*f+1]], next[t[3*f+2]]
				o := 2*j*len(p.bary) + 1
				for x, w := range p.bary {
					p.aux[o+2*x] = v0 + (v1-v0)*w[0] + (v2-v0)*w[1]
				}
			}
			if dirty {
				rl.UpdateMeshBuffer(p.mesh.parts[0], 1, floatBytes(p.aux), 0)
			}
		}
	}
	b.seen = next
	if b.flora != nil && resight(b.flora.mats, b.flora.feet, next) {
		b.flora.dirty = true
	}
	if r.props.of == id && r.lightProps() {
		r.packProps()
	}
}

// softCells blends a yes or no per cell with its neighbors': the line where
// the result passes 0.5 runs smoothly between the cells instead of around
// their corners.
func softCells(in []bool, neighbors [][]int32) []float32 {
	a, b := make([]float32, len(in)), make([]float32, len(in))
	for i, v := range in {
		if v {
			a[i] = 1
		}
	}
	for range 2 {
		for i, nb := range neighbors {
			s := float32(0)
			for _, n := range nb {
				s += a[n]
			}
			b[i] = 0.4*a[i] + 0.6*s/float32(max(len(nb), 1))
		}
		a, b = b, a
	}
	return a
}

// ---------------------------------------------------------------- per frame

// sceneUniforms gives every look shader this frame's camera and sun.
func (r *lookRenderer) sceneUniforms(a *App, alpha float64, cam rl.Camera3D) {
	sun := a.sunAt()
	occ := sceneOccluders(a.curr, a.focus, sun, func(id protocol.BodyID) mathx.Vec3 { return a.bodyPos(id, alpha) })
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
	r.camAt, r.sunAt = mvec(cam.Position), sun
	for _, s := range []*lookShader{&r.unit, &r.ground, &r.water, &r.prop, &r.cloud, &r.fx.shader} {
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
		f(s.ambient, ambientLook)
		if s == &r.unit {
			f(s.moonshine, moonUnits, 0) // an army's color has to show
		} else {
			f(s.moonshine, moonGround, moonPale)
		}
		f(s.opening, float32(a.openingLight()))
		f(s.direct, direct)
		f(s.field, inField())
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

func (r *lookRenderer) drawInstanced(m *lookMesh, mat rl.Material, mats []rl.Matrix) {
	for _, p := range m.parts {
		rl.DrawMeshInstanced(p, mat, mats, len(mats))
		r.stats.draws++
	}
	r.stats.tris += m.tris * len(mats)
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

// drawProps draws the rocks and grass with mat (nil = their own shader).
func (r *lookRenderer) drawProps(planet mathx.Vec3, mat *rl.Material, grass bool) {
	if !r.props.shown {
		return
	}
	sh := r.prop.Shader
	if mat != nil {
		sh = mat.Shader
	}
	kindLoc, originLoc := rl.GetShaderLocation(r.prop.Shader, "kind"), rl.GetShaderLocation(sh, "origin")
	rl.SetShaderValue(sh, originLoc, v3f(planet), rl.ShaderUniformVec3)
	defer rl.SetShaderValue(sh, originLoc, []float32{0, 0, 0}, rl.ShaderUniformVec3)
	rl.SetShaderValue(r.prop.Shader, kindLoc, []float32{1}, rl.ShaderUniformFloat)
	if effects.on(effPebbles) {
		r.rockB.draw(sh, &r.stats)
	}
	if !grass {
		return
	}
	rl.SetShaderValue(r.prop.Shader, kindLoc, []float32{0}, rl.ShaderUniformFloat)
	rl.DisableBackfaceCulling()
	r.grassB.draw(sh, &r.stats)
	rl.EnableBackfaceCulling()
}

// drawGround replaces planetMesh.draw: textured land, then the metal spots.
func (r *lookRenderer) drawGround(a *App, pm *planetMesh, center mathx.Vec3) {
	b := r.bodies[pm.body]
	if b == nil {
		return
	}
	style := groundStyle(b.kind)
	set := func(s *lookShader) {
		rl.SetShaderValue(s.Shader, s.planetPos, v3f(center), rl.ShaderUniformVec3)
	}
	set(&r.ground)
	r.setVeil(&r.ground, &pm.terrain)
	rl.SetShaderValue(r.prop.Shader, rl.GetShaderLocation(r.prop.Shader, "style"), []float32{style}, rl.ShaderUniformFloat)
	rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "seaLevel"), []float32{float32(b.sea)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "style"), []float32{style}, rl.ShaderUniformFloat)
	if style == 2 {
		decks := math.Max(1, math.Round(2*pm.terrain.Radius/lookgen.DeckSize))
		rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "decks"), []float32{float32(decks)}, rl.ShaderUniformFloat)
	}
	cam := a.camView()
	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	see := func(p *lookPatch) bool {
		return inView(cam, aspect, center.Add(p.center), p.radius, center, pm.terrain.Radius)
	}
	if !a.skips("ground") {
		r.drawPatches(b.land, r.ground.mat.Material, center, see)
		if len(b.plates) > 0 {
			rl.SetShaderValue(r.ground.Shader, rl.GetShaderLocation(r.ground.Shader, "style"), []float32{plateStyle}, rl.ShaderUniformFloat)
			r.drawPatches(b.plates, r.ground.mat.Material, center, see)
		}
	}
	near, far := a.metalMarked()
	a.growMetal(pm, cam.Pos, cam.Forward.Cross(cam.Up), center)
	r.drawSpots(pm, center, a.unitR, near || far && r.dist > spotPadDist)
	if pm.body == a.focus && !a.skips("plants") {
		r.drawProps(center, nil, r.q == QualityHigh && effects.on(effGrass))
		r.drawFlora(center, nil, 0)
	}
}

// setVeil gives s the clouds seen from orbit over td (lookWeather).
func (r *lookRenderer) setVeil(s *lookShader, td *protocol.TerrainData) {
	v := float32(0)
	if !inMenus && r.q == QualityHigh && effects.on(effClouds) && hasClouds(td) {
		v = 0.34
	}
	rl.SetShaderValue(s.Shader, rl.GetShaderLocation(s.Shader, "veil"), []float32{v}, rl.ShaderUniformFloat)
}

// hasClouds: a gas giant's surface is its clouds.
func hasClouds(td *protocol.TerrainData) bool { return td.Atmosphere.Height > 0 && !td.Look.Kind.Gas() }

// plateStyle is the ground shader's style for platforms.
const plateStyle = 3

// groundStyle is the ground shader's style: 0 grown, 1 a moon's grey dust, 2 decks of metal.
func groundStyle(k protocol.PlanetKind) float32 {
	switch k {
	case protocol.KindMoon:
		return 1
	case protocol.KindMetal:
		return 2
	}
	return 0
}

// seaStyle is the water shader's sea: 0 water, 1 lava, 2 the clouds of a gas giant.
func seaStyle(k protocol.PlanetKind) float32 {
	switch k {
	case protocol.KindVolcano:
		return 1
	case protocol.KindGas:
		return 2
	}
	return 0
}

// drawWater goes after every solid thing: it is see-through at the shore.
func (r *lookRenderer) drawWater(a *App, alpha float64) {
	if a.planetHidden() {
		return
	}
	if a.skips("water") {
		return
	}
	rl.DisableDepthMask()
	for _, pm := range a.planets {
		b := r.bodies[pm.body]
		if b == nil {
			continue
		}
		a.within(pm.body, alpha, func() { r.drawSea(a, pm, b, alpha) })
	}
	rl.EnableDepthMask()
}

// drawSea is the water of one body.
func (r *lookRenderer) drawSea(a *App, pm *planetMesh, b *lookBody, alpha float64) {
	cam := a.camView()
	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	center := a.bodyPos(pm.body, alpha)
	rl.SetShaderValue(r.water.Shader, r.water.planetPos, v3f(center), rl.ShaderUniformVec3)
	r.setVeil(&r.water, &pm.terrain)
	rl.SetShaderValue(r.water.Shader, rl.GetShaderLocation(r.water.Shader, "sea"), []float32{seaStyle(b.kind)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(r.water.Shader, rl.GetShaderLocation(r.water.Shader, "tint"), []float32{float32(pm.terrain.Look.Heat)}, rl.ShaderUniformFloat)
	r.drawPatches(b.water, r.water.mat.Material, center, func(p *lookPatch) bool {
		return inView(cam, aspect, center.Add(p.center), p.radius, center, pm.terrain.Radius)
	})
}

// clouds is how far from the focused body's center its clouds hang and how
// clearly they show: they are seen from below only, and fade as the camera
// climbs toward them. fade is 0 where there are none to draw.
func (r *lookRenderer) clouds(a *App, alpha float64) (base, fade float64) {
	td, ok := a.terrainOf(a.focus)
	if !ok || r.cloud.ID == 0 || !effects.on(effClouds) || !hasClouds(&td) {
		return 0, 0
	}
	const height = 190.0
	up := a.camView().Pos.Dist(a.bodyPos(a.focus, alpha)) - td.Radius
	return td.Radius + height, 1 - smoothstep(0.35, 0.8, up/height)
}

// drawClouds draws the focused body's clouds.
func (r *lookRenderer) drawClouds(a *App, alpha float64) {
	if a.planetHidden() {
		return
	}
	base, fade := r.clouds(a, alpha)
	if fade <= 0 {
		return
	}
	a.within(a.focus, alpha, func() {
		c := a.bodyPos(a.focus, alpha)
		rl.SetShaderValue(r.cloud.Shader, rl.GetShaderLocation(r.cloud.Shader, "fade"), []float32{float32(fade)}, rl.ShaderUniformFloat)
		k := float32(base)
		rl.DisableDepthMask()
		rl.DisableBackfaceCulling()
		rl.DrawMesh(r.shell, r.cloud.mat.Material, rl.MatrixMultiply(rl.MatrixScale(k, k, k), rl.MatrixTranslate(float32(c.X), float32(c.Y), float32(c.Z))))
		rl.EnableBackfaceCulling()
		rl.EnableDepthMask()
	})
}

// drawLowShadows renders the units' depth as the sun sees it, once, for Low.
func (r *lookRenderer) drawLowShadows(a *App) {
	on := effects.on(effShadows) && !a.skips("shadows") && r.shadowRT[0].ID != 0
	info := []float32{float32(r.casts.near.texel()), 0, float32(shadowTexels), 0}
	if on {
		near, far := rl.GetCullDistanceNear(), rl.GetCullDistanceFar()
		c := r.casts.near.center
		rl.SetClipPlanes(1, 2*sunBack)
		rl.BeginTextureMode(r.shadowRT[0])
		rl.ClearBackground(rl.White)
		rl.BeginMode3D(rl.Camera3D{Position: vec(c.Add(r.casts.to.Scale(sunBack))), Target: vec(c), Up: vec(r.casts.y), Fovy: float32(2 * r.casts.near.half), Projection: rl.CameraOrthographic})
		vp := rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection())
		r.flushUnitDepth(0)
		a.unitR.flushDepth(r.depthInst.Material)
		rl.EndMode3D()
		rl.EndTextureMode()
		rl.SetClipPlanes(near, far)
		info[3] = 1
		bindTexture(unitShadow0, r.shadowRT[0].Depth.ID)
		for _, s := range []*lookShader{&r.ground, &r.water} {
			rl.SetShaderValueMatrix(s.Shader, s.vp0, vp)
		}
	}
	for _, s := range []*lookShader{&r.ground, &r.water} { // the others keep 0: nothing falls on them
		rl.SetShaderValue(s.Shader, s.shadowInfo, info, rl.ShaderUniformVec4)
	}
}

// sunBack is how far behind the middle of a shadow map its camera stands.
const sunBack = 900.0

// drawShadowMaps renders the scene's depth as the sun sees it, twice: a tight
// map around what the camera looks at and a wide one around that.
func (r *lookRenderer) drawShadowMaps(a *App, alpha float64) {
	planet := a.bodyPos(a.focus, alpha)
	L := r.casts.to
	near, far := rl.GetCullDistanceNear(), rl.GetCullDistanceFar()
	var vp [2]rl.Matrix
	for i := range r.shadowRT {
		if i == 1 && r.far.kept {
			vp[i] = r.far.vp
			continue
		}
		half, c := r.casts.near.half, r.casts.near.center
		if i == 1 {
			half, c = r.casts.wide.half, r.casts.wide.center
		}
		rl.SetClipPlanes(1, 2*sunBack)
		rl.BeginTextureMode(r.shadowRT[i])
		rl.ClearBackground(rl.White)
		rl.BeginMode3D(rl.Camera3D{Position: vec(c.Add(L.Scale(sunBack))), Target: vec(c), Up: vec(r.casts.y), Fovy: float32(2 * half), Projection: rl.CameraOrthographic})
		vp[i] = rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection())
		if a.skips("shadows") || !effects.on(effShadows) || i == 1 && (a.skips("wide") || effects[effShadows] < effFull) { // clear: the sun is everywhere
			rl.EndMode3D()
			rl.EndTextureMode()
			continue
		}
		if b := r.bodies[a.focus]; b != nil {
			casts := func(p *lookPatch) bool {
				if p.center.Dot(L) < -0.4*p.center.Len()-p.radius {
					return false // night, too deep for its hills to shade the day
				}
				at := planet.Add(p.center)
				if i == 0 {
					return r.casts.near.holds(&r.casts, at, p.radius)
				}
				return r.casts.castsFar(at, p.radius)
			}
			r.drawPatches(b.land, r.depthMesh.Material, planet, casts)
			r.drawPatches(b.plates, r.depthMesh.Material, planet, casts)
			if i == 0 {
				r.drawProps(planet, &r.depthInst.Material, r.dist < 70 && effects.on(effGrass))
			}
			r.drawFlora(planet, &r.depthInst.Material, i)
		}
		r.flushUnitDepth(i)
		r.fx.drawChunks(r, &r.depthInst.Material)
		a.unitR.flushDepth(r.depthInst.Material)
		rl.EndMode3D()
		rl.EndTextureMode()
	}
	if !r.far.kept {
		r.far.took(r.casts, a.focus, planet, vp[1])
	}
	rl.SetClipPlanes(near, far)
	info := []float32{float32(r.casts.near.texel()), float32(r.casts.wide.texel()), float32(shadowTexels), 1}
	for _, s := range []*lookShader{&r.unit, &r.ground, &r.water, &r.prop, &r.fx.shader} {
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
	r.receive()
	a.unitR.look = r
	r.setPlain(1)
	r.terrain, r.planet, r.body = nil, a.bodyPos(a.focus, alpha), a.focus
	if pm := a.meshOf(a.focus); pm != nil {
		r.terrain = pm.surfaceNear
	}
	if r.q == QualityHigh {
		r.casts = newSunMaps(sunDirAt(a.sunAt(), r.focus), a.bodyPos(a.focus, alpha), r.focus, r.dist)
	} else {
		r.casts = lowSunMap(sunDirAt(a.sunAt(), r.focus), a.bodyPos(a.focus, alpha), r.focus, r.dist)
	}
	if a.exactTiming() {
		r.far.drawn = false
	}
	r.far.keep(&r.casts, a.focus, a.bodyPos(a.focus, alpha))
	a.perf.lap(perfRest)
	r.markPads(a, alpha) // liftoff.go
	a.unitR.queueUnits(a.units, mvec(cam.Position), float64(rl.GetScreenHeight()))
	r.queueMaking(a, mvec(cam.Position), float64(rl.GetScreenHeight()), alpha)
	r.queueLiftoffs(a, mvec(cam.Position), float64(rl.GetScreenHeight()), alpha)
	r.queuePods(a, mvec(cam.Position), float64(rl.GetScreenHeight()), alpha) // drop.go
	for _, k := range a.wrecksInView(alpha) {                                // the shader's soot does the rest
		r.queue(a.wrecks.asUnit(a, k, a.bodyPos(a.focus, alpha)), nil, true, mvec(cam.Position), float64(rl.GetScreenHeight()))
	}
	a.perf.lap(perfQueue)
	r.updateFlora(a, alpha, a.frameDt)
	if a.sys.mix < 0.3 {
		r.updateProps(a, alpha, a.exactTiming())
	} else {
		r.props.shown = false
	}
	a.perf.lap(perfFlora)
	r.fx.prepare(a, r, a.frameDt, alpha)
	r.sceneUniforms(a, alpha, cam)
	r.fx.lampUniforms(a, alpha, &r.unit, &r.ground, &r.water, &r.prop)
	a.perf.lap(perfFX)
	if r.q != QualityHigh {
		r.drawLowShadows(a)
		a.perf.lap(perfShadow)
		return
	}
	r.drawShadowMaps(a, alpha)
	a.perf.lap(perfShadow)
	if g := a.settings.Graphics; r.scale == 0 && !a.exactTiming() && !a.trial.on { // the trial judges the full picture
		slowest := 0.0
		if g.FPSCap > 0 {
			slowest = 1000 / float64(g.FPSCap)
		}
		if hz := rl.GetMonitorRefreshRate(rl.GetCurrentMonitor()); g.VSync && hz > 0 {
			slowest = max(slowest, 1000/float64(hz))
		}
		r.ease.next(1000*float64(rl.GetFrameTime()), lookScaleFor(rl.GetScreenWidth(), rl.GetScreenHeight()), g.VSync || g.FPSCap > 0, slowest)
	}
	r.post.begin(r.sceneScale())
}

// skip runs a frame's effects without drawing it.
func (r *lookRenderer) skip(a *App, alpha float64) {
	a.placeShots(alpha)
	r.updateFlora(a, alpha, a.frameDt)
	r.fx.prepare(a, r, a.frameDt, alpha)
	r.fx.drawShots(a, alpha, a.frameDt)
}

// end finishes a High frame: the light buffer becomes the picture.
func (r *lookRenderer) end(a *App) {
	if r.q == QualityHigh {
		r.post.end(a, r.sceneScale())
	}
}
