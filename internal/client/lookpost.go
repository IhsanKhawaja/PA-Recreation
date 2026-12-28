package client

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The High finish: the scene is drawn as light into a floating-point buffer,
// then contact shadows, glow and a film curve turn it into the picture.

const bloomLevels = 6

type passShader struct {
	rl.Shader
	res, lens, full, ssaa int32
}

type lookPost struct {
	outW, outH int32
	sceneTarget
	spare                          []sceneTarget // of the sizes used before (easeoff.go)
	ao                             [2]rl.RenderTexture2D
	bloom, bloomUp                 [bloomLevels]rl.RenderTexture2D
	aoFS, blurFS, brightFS, downFS passShader
	upFS, finalFS                  passShader
	ready                          bool
}

// sceneTarget is the light buffer the scene is drawn into.
type sceneTarget struct {
	w, h  int32
	scene rl.RenderTexture2D
	depth uint32
}

func newLookPost() (*lookPost, error) {
	p := &lookPost{}
	for _, s := range []struct {
		dst *passShader
		src string
	}{{&p.aoFS, lookAOFS}, {&p.blurFS, lookAOBlurFS}, {&p.brightFS, lookBrightFS}, {&p.downFS, lookDownFS}, {&p.upFS, lookUpFS},
		{&p.finalFS, replaceTone(lookFinalFS)}} {
		sh := rl.LoadShaderFromMemory("", s.src)
		if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
			return nil, fmt.Errorf("client: a finishing shader failed to compile (see raylib log)")
		}
		loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
		*s.dst = passShader{Shader: sh, res: loc("res"), lens: loc("lens"), full: loc("full"), ssaa: loc("ssaa")}
		setSampler(sh, "sceneTex", unitScene)
		setSampler(sh, "depthTex", unitDepth)
		setSampler(sh, "auxTex", unitAux)
		setSampler(sh, "bloomTex", unitShadow0)
	}
	return p, nil
}

func lightTarget(w, h int32) rl.RenderTexture2D {
	t := rl.LoadRenderTextureEx(w, h, rl.UncompressedR16g16b16a16)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.SetTextureWrap(t.Texture, rl.WrapClamp)
	return t
}

func newSceneTarget(w, h int32) sceneTarget {
	t := sceneTarget{w: w, h: h, scene: lightTarget(w, h)}
	// Swap the depth buffer for a texture the contact shadows can read.
	t.depth = rl.LoadTextureDepth(w, h, false)
	rl.EnableFramebuffer(t.scene.ID)
	rl.FramebufferAttach(t.scene.ID, t.depth, rl.AttachmentDepth, rl.AttachmentTexture2d, 0)
	// A framebuffer takes its depth buffer with it: that frees the old one.
	old := rl.LoadFramebuffer()
	rl.EnableFramebuffer(old)
	rl.FramebufferAttach(old, t.scene.Depth.ID, rl.AttachmentDepth, rl.AttachmentRenderbuffer, 0)
	rl.DisableFramebuffer()
	rl.UnloadFramebuffer(old)
	return t
}

func (p *lookPost) resize(outW, outH int32, scale float64) {
	w, h := int32(math.Round(float64(outW)*scale)), int32(math.Round(float64(outH)*scale))
	if p.ready && w == p.w && h == p.h && outW == p.outW && outH == p.outH {
		return
	}
	if p.ready && outW == p.outW && outH == p.outH { // only the scene's size changes
		p.spare = append(p.spare, p.sceneTarget)
		if i := slices.IndexFunc(p.spare, func(t sceneTarget) bool { return t.w == w && t.h == h }); i >= 0 {
			p.sceneTarget = p.spare[i]
			p.spare = slices.Delete(p.spare, i, i+1)
			return
		}
		p.sceneTarget = newSceneTarget(w, h)
		return
	}
	p.free()
	p.outW, p.outH, p.ready = outW, outH, true
	p.sceneTarget = newSceneTarget(w, h)
	for i := range p.ao {
		p.ao[i] = rl.LoadRenderTexture(outW, outH)
		rl.SetTextureFilter(p.ao[i].Texture, rl.FilterBilinear)
		rl.SetTextureWrap(p.ao[i].Texture, rl.WrapClamp)
	}
	bw, bh := outW/2, outH/2
	for i := range p.bloom {
		p.bloom[i], p.bloomUp[i] = lightTarget(max(bw, 2), max(bh, 2)), lightTarget(max(bw, 2), max(bh, 2))
		bw, bh = bw/2, bh/2
	}
}

// begin makes the light buffer the target.
func (p *lookPost) begin(scale float64) {
	p.resize(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), scale)
	rl.BeginTextureMode(p.scene)
	rl.ClearBackground(rl.Black)
}

// pass runs a full-screen shader into dst (nil = the window).
func (p *lookPost) pass(s *passShader, dst *rl.RenderTexture2D, lens [4]float32) {
	w, h := int32(rl.GetRenderWidth()), int32(rl.GetRenderHeight())
	if dst != nil {
		w, h = dst.Texture.Width, dst.Texture.Height
		rl.BeginTextureMode(*dst)
	}
	rl.SetShaderValue(s.Shader, s.res, []float32{float32(w), float32(h)}, rl.ShaderUniformVec2)
	if s.lens >= 0 {
		rl.SetShaderValue(s.Shader, s.lens, lens[:], rl.ShaderUniformVec4)
	}
	if s.full >= 0 {
		rl.SetShaderValue(s.Shader, s.full, []float32{float32(p.w), float32(p.h)}, rl.ShaderUniformVec2)
	}
	rl.DisableDepthTest()
	rl.DisableColorBlend()
	rl.BeginShaderMode(s.Shader)
	rl.DrawRectangle(0, 0, max(w, int32(rl.GetScreenWidth())), max(h, int32(rl.GetScreenHeight())), rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	if dst != nil {
		rl.EndTextureMode()
	}
}

func (p *lookPost) end(a *App, scale float64) {
	rl.EndTextureMode()
	cam := a.camera3D()
	lens := [4]float32{float32(rl.GetCullDistanceNear()), float32(rl.GetCullDistanceFar()), float32(math.Tan(float64(cam.Fovy) * math.Pi / 360)), float32(p.w) / float32(p.h)}
	bindTexture(unitScene, p.scene.Texture.ID)
	bindTexture(unitDepth, p.depth)
	if a.skips("glow") {
		p.finish(scale, lens, p.bloomUp[0])
		return
	}
	if !a.skips("ao") {
		p.pass(&p.aoFS, &p.ao[0], lens)
		bindTexture(unitAux, p.ao[0].Texture.ID)
		if !a.skips("aoblur") {
			p.pass(&p.blurFS, &p.ao[1], lens)
		}
	}
	if a.skips("bloom") {
		p.finish(scale, lens, p.bloomUp[0])
		return
	}
	p.pass(&p.brightFS, &p.bloom[0], lens)
	for i := 1; i < bloomLevels; i++ {
		bindTexture(unitScene, p.bloom[i-1].Texture.ID)
		p.pass(&p.downFS, &p.bloom[i], lens)
	}
	last := p.bloom[bloomLevels-1]
	for i := bloomLevels - 2; i >= 0; i-- {
		bindTexture(unitScene, last.Texture.ID)
		bindTexture(unitAux, p.bloom[i].Texture.ID)
		p.pass(&p.upFS, &p.bloomUp[i], lens)
		last = p.bloomUp[i]
	}
	p.finish(scale, lens, last)
}

// finish turns the light buffer into the picture.
func (p *lookPost) finish(scale float64, lens [4]float32, glow rl.RenderTexture2D) {
	bindTexture(unitScene, p.scene.Texture.ID)
	bindTexture(unitAux, p.ao[1].Texture.ID)
	bindTexture(unitShadow0, glow.Texture.ID)
	rl.SetShaderValue(p.finalFS.Shader, p.finalFS.ssaa, []float32{float32(scale)}, rl.ShaderUniformFloat)
	p.pass(&p.finalFS, nil, lens)
}

func floatBytes(v []float32) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 4*len(v))
}
