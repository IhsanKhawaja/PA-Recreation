package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SK1: drawing the baked galaxy skybox. The map is an inside-out textured
// sphere centred on the camera eye (so camera position never moves it, only
// the view direction does), drawn first with no depth test or writes.

type skybox struct {
	model rl.Model
	tex   rl.Texture2D
	stars []skyStar
	ready bool
}

func (s *skybox) bake() {
	img := rl.GenImageColor(skyTexW, skyTexH, rl.Black)
	for y := 0; y < skyTexH; y++ {
		for x := 0; x < skyTexW; x++ {
			r, g, b := skyPixel(x, y, skyTexW, skyTexH, skySeed)
			rl.ImageDrawPixel(img, int32(x), int32(y), rl.NewColor(r, g, b, 255))
		}
	}
	s.tex = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	rl.SetTextureFilter(s.tex, rl.FilterBilinear)
	s.model = rl.LoadModelFromMesh(rl.GenMeshSphere(1, 32, 48))
	rl.SetMaterialTexture(s.model.Materials, rl.MapDiffuse, s.tex)
	s.stars = skyStars(skyStarCount, skySeed)
	s.ready = true
}

// drawSkybox draws the sky behind everything, inside BeginMode3D.
func (a *App) drawSkybox(cam rl.Camera3D) {
	if !a.sky.ready {
		a.sky.bake()
	}
	far := rl.GetCullDistanceFar()
	rl.DisableDepthTest()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawModel(a.sky.model, cam.Position, float32(far*0.5), rl.White)
	r := far * 0.45
	for _, st := range a.sky.stars {
		p := rl.Vector3{X: cam.Position.X + float32(st.dir[0]*r), Y: cam.Position.Y + float32(st.dir[1]*r), Z: cam.Position.Z + float32(st.dir[2]*r)}
		rl.DrawPoint3D(p, rl.NewColor(st.r, st.g, st.b, uint8(math.Round(st.alpha*255))))
	}
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	rl.EnableDepthTest()
}
