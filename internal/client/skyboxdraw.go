package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SK1: drawing the baked galaxy skybox. The map is an inside-out textured
// sphere centred on the camera eye (so camera position never moves it, only
// the view direction does), drawn first with no depth test or writes.

type skybox struct {
	model    rl.Model
	tex      rl.Texture2D
	starMesh rl.Mesh // one draw call for every star (unit sphere)
	starMat  rl.Material
	ready    bool
}

func (s *skybox) bake(light bool) {
	s.model = rl.LoadModelFromMesh(rl.GenMeshSphere(1, 32, 48))
	mats := s.model.GetMaterials()
	mats[0].Shader = rl.LoadShaderFromMemory(skyVS, skyShader(light))
	s.bakeStars(light)
	s.ready = true
}

// drawSkybox draws the sky behind everything, inside BeginMode3D.
func (a *App) drawSkybox(cam rl.Camera3D) {
	if !a.sky.ready {
		a.sky.bake(a.lookOn() && a.look.q == QualityHigh)
	}
	far := rl.GetCullDistanceFar()
	rl.DisableDepthTest()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawModel(a.sky.model, cam.Position, float32(far*0.5), rl.White)
	m := rl.MatrixMultiply(rl.MatrixScale(float32(far*0.45), float32(far*0.45), float32(far*0.45)),
		rl.MatrixTranslate(cam.Position.X, cam.Position.Y, cam.Position.Z))
	rl.DrawMesh(a.sky.starMesh, a.sky.starMat, m)
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	rl.EnableDepthTest()
}

// bakeStars builds one mesh of tiny camera-facing quads, one per star, with
// the star's alpha in its vertex colour.
func (s *skybox) bakeStars(light bool) {
	stars := skyStars(skyStarCount, skySeed)
	half := float32(0.0006) // angular half-size, ~1 px at 45 deg fov / 800 px
	if light {              // High averages smaller pixels, which dims such small stars
		half = 0.0009
	}
	var m rl.Mesh
	m.VertexCount = int32(len(stars) * 4)
	m.TriangleCount = int32(len(stars) * 2)
	verts := make([]float32, 0, len(stars)*12)
	tex := make([]float32, len(stars)*8)
	norm := make([]float32, len(stars)*12)
	cols := make([]uint8, 0, len(stars)*16)
	idx := make([]uint16, 0, len(stars)*6)
	for i, st := range stars {
		d := mvec3(st.dir)
		up := rl.Vector3{Y: 1}
		if math.Abs(st.dir[1]) > 0.99 {
			up = rl.Vector3{X: 1}
		}
		t := rl.Vector3Normalize(rl.Vector3CrossProduct(up, d))
		u := rl.Vector3CrossProduct(d, t)
		for _, c := range [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			p := rl.Vector3Add(d, rl.Vector3Add(rl.Vector3Scale(t, c[0]*half), rl.Vector3Scale(u, c[1]*half)))
			verts = append(verts, p.X, p.Y, p.Z)
			cols = append(cols, st.r, st.g, st.b, uint8(math.Round(st.alpha*255)))
		}
		k := uint16(i * 4)
		idx = append(idx, k, k+1, k+2, k, k+2, k+3)
	}
	m.Vertices, m.Texcoords, m.Normals = &verts[0], &tex[0], &norm[0]
	m.Colors, m.Indices = &cols[0], &idx[0]
	rl.UploadMesh(&m, false)
	s.starMesh = m
	s.starMat = rl.LoadMaterialDefault()
}

func mvec3(v [3]float64) rl.Vector3 {
	return rl.Vector3{X: float32(v[0]), Y: float32(v[1]), Z: float32(v[2])}
}

// skyShader is skyFS, writing light instead of display color for the High look.
func skyShader(light bool) string {
	if light {
		return toLight(skyFS(), "2.2")
	}
	return skyFS()
}
