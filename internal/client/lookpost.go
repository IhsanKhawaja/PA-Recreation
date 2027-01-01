package client

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The High finish: the scene is drawn as light into a floating-point buffer,
// then contact shadows, glow and a film curve turn it into the picture.

const bloomLevels = 6

type passShader struct {
	rl.Shader
	res, lens, full, ssaa, field int32
}

type lookPost struct {
	outW, outH int32
	sceneTarget
	spare                           []sceneTarget // of the sizes used before (easeoff.go)
	ao                              [2]rl.RenderTexture2D
	bloom                           rl.RenderTexture2D // the bright light, half the window's size, and with it mipmaps
	aoFS, blurFS, brightFS, finalFS passShader
	ready                           bool
	seen                            rl.RenderTexture2D // the scene's depth as it was, for what is drawn into the scene and reads it (seeDepth)
	noContact, noGlow               bool               // what these leave behind is in ao and bloom: nothing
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
	}{{&p.aoFS, lookAOFS}, {&p.blurFS, lookAOBlurFS}, {&p.brightFS, lookBrightFS},
		{&p.finalFS, strings.ReplaceAll(replaceTone(lookFinalFS), "BLOOMLEVELS", strconv.Itoa(bloomLevels))}} {
		sh := rl.LoadShaderFromMemory("", s.src)
		if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
			return nil, fmt.Errorf("client: a finishing shader failed to compile (see raylib log)")
		}
		loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
		*s.dst = passShader{Shader: sh, res: loc("res"), lens: loc("lens"), full: loc("full"), ssaa: loc("ssaa"), field: loc("field")}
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
	p.noContact, p.noGlow = false, false
	p.sceneTarget = newSceneTarget(w, h)
	for i := range p.ao {
		p.ao[i] = rl.LoadRenderTexture(outW, outH)
		rl.SetTextureFilter(p.ao[i].Texture, rl.FilterBilinear)
		rl.SetTextureWrap(p.ao[i].Texture, rl.WrapClamp)
	}
	// Sides that halve evenly all the way down, or light would count more in
	// some places than in others.
	const even = 1 << (bloomLevels - 1)
	p.bloom = lightTarget((outW/2+even-1)/even*even, (outH/2+even-1)/even*even)
	rl.GenTextureMipmaps(&p.bloom.Texture)
	rl.SetTextureFilter(p.bloom.Texture, rl.FilterTrilinear)
}

// begin makes the light buffer the target.
func (p *lookPost) begin(scale float64) {
	p.resize(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), scale)
	rl.BeginTextureMode(p.scene)
	rl.ClearBackground(rl.Black)
}

// seeDepth copies the depth of what is drawn so far, and has it ready as unitDepth: a card can't read the one
// that it is drawing with.
func (p *lookPost) seeDepth() {
	if p.seen.ID == 0 || p.seen.Texture.Width != p.w || p.seen.Texture.Height != p.h {
		if p.seen.ID != 0 {
			rl.UnloadRenderTexture(p.seen)
		}
		p.seen, _ = depthTarget(p.w, p.h) // High doesn't start on a card that can't (newLookRenderer)
	}
	const read, draw, depth = 0x8CA8, 0x8CA9, 0x100
	rl.DrawRenderBatchActive()
	rl.BindFramebuffer(read, p.scene.ID)
	rl.BindFramebuffer(draw, p.seen.ID)
	rl.BlitFramebuffer(0, 0, p.w, p.h, 0, 0, p.w, p.h, depth)
	rl.EnableFramebuffer(p.scene.ID)
	bindTexture(unitDepth, p.seen.Depth.ID)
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
		p.finish(scale, lens)
		return
	}
	if effects.on(effContact) {
		p.pass(&p.aoFS, &p.ao[0], lens)
		bindTexture(unitAux, p.ao[0].Texture.ID)
		p.pass(&p.blurFS, &p.ao[1], lens)
	} else if !p.noContact {
		wipe(p.ao[1], rl.White) // open everywhere
	}
	p.noContact = !effects.on(effContact)
	if !effects.on(effGlow) {
		if !p.noGlow {
			wipe(p.bloom, rl.Black)
			rl.GenTextureMipmaps(&p.bloom.Texture)
		}
		p.noGlow = true
		p.finish(scale, lens)
		return
	}
	p.noGlow = false
	p.pass(&p.brightFS, &p.bloom, lens)
	// The glow is this at every size down to 1/64. The card makes the sizes in
	// one go, and the last pass smooths and adds them. A pass for each, down
	// and up again, has it wait eleven times for the one before.
	rl.GenTextureMipmaps(&p.bloom.Texture)
	p.finish(scale, lens)
}

// wipe fills a target with one color.
func wipe(t rl.RenderTexture2D, col rl.Color) {
	rl.BeginTextureMode(t)
	rl.ClearBackground(col)
	rl.EndTextureMode()
}

// finish turns the light buffer into the picture.
func (p *lookPost) finish(scale float64, lens [4]float32) {
	bindTexture(unitScene, p.scene.Texture.ID)
	bindTexture(unitAux, p.ao[1].Texture.ID)
	bindTexture(unitShadow0, p.bloom.Texture.ID)
	rl.SetShaderValue(p.finalFS.Shader, p.finalFS.ssaa, []float32{float32(scale)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(p.finalFS.Shader, p.finalFS.field, []float32{inField()}, rl.ShaderUniformFloat)
	p.pass(&p.finalFS, nil, lens)
}

func floatBytes(v []float32) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 4*len(v))
}
