package client

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The graphics quality (Settings > Graphics > Quality) decides which
// renderer draws the world: Classic is the original one, Low and High are
// the detailed look (look.go). Everything that depends on it is loaded and
// freed here, so changing it needs no restart.

// loadGraphics loads the renderer for quality q, with the icons and the
// ground of every body. When this graphics card can't run q it falls back to
// the next simpler level and returns why; without Classic there is no game.
func (a *App) loadGraphics(q Quality) (Quality, error) {
	var why error
	for ; ; q-- {
		err := a.tryGraphics(q)
		if err == nil {
			break
		}
		a.unloadGraphics()
		if q == QualityClassic {
			panic(err)
		}
		why = fmt.Errorf("%s graphics don't work here: %w", q, err)
	}
	a.quality = q
	if r, err := newAtmoRenderer(q == QualityHigh); err == nil { // AT1: a failed shader just means no air
		a.atmo = r
	}
	a.icons = newIconSet(a.unitR, a.defOrder)
	a.addPlanets(a.terrain)
	a.updateFog(true) // fog.go (G7)
	a.applyEffects()  // effectsapply.go
	return q, why
}

func (a *App) tryGraphics(q Quality) error {
	light, err := loadLighting(q)
	if err != nil {
		return err
	}
	a.light = light
	a.unitR = newUnitRenderer(light)
	a.rough = newRoughShader(q) // planetchunks.go; nil: a planet that breaks is just gone
	if q == QualityClassic {
		return nil
	}
	r, err := newLookRenderer(q, a.cfg.LookScale, light)
	if r != nil {
		a.look, lookLive = r, r
	}
	if err != nil {
		return err
	}
	detailedGuns = true
	r.wait = a.cfg.ScreenshotPath != "" && !a.cfg.Perf.timed() || a.cfg.RecordDir != "" || a.cfg.LineupSheet != ""
	return nil
}

// unloadGraphics frees everything loadGraphics made.
func (a *App) unloadGraphics() {
	rl.DrawRenderBatchActive()
	a.unloadPlanets()
	if a.rough != nil {
		a.rough.unload()
		a.rough = nil
	}
	a.belts.unload()   // beltdraw.go
	a.burn.unload()    // engineburn.go
	a.fallout.unload() // fallout.go
	if a.icons != nil {
		a.icons.unload()
		a.icons = nil
	}
	if a.sky.ready {
		a.sky.unload()
	}
	if a.atmo != nil {
		a.atmo.unload()
		a.atmo = nil
	}
	if a.look != nil {
		a.look.unload()
		a.look, lookLive = nil, nil
		detailedGuns = false
	}
	if a.unitR != nil {
		a.unitR.unload()
		a.unitR = nil
	}
	if a.light != nil {
		a.light.unload()
		a.light = nil
	}
}

// addPlanets builds the drawn ground of a match's bodies: on all cores, since ten
// planets one after the other would take a while, and then to the graphics card in order.
func (a *App) addPlanets(tds []protocol.TerrainData) {
	a.lift = camLift{} // the ground is another one
	pms, bodies := buildPlanets(tds, a.lookOn(), a.quality)
	for i, pm := range pms {
		pm.upload(a.light)
		a.planets = append(a.planets, pm)
		if a.lookOn() {
			a.look.uploadBody(pm.body, bodies[i])
			bodies[i] = builtBody{} // it is on the card now
		}
	}
}

// buildPlanets is the part of addPlanets that needs no window. bodies is only made for a look.
func buildPlanets(tds []protocol.TerrainData, look bool, q Quality) (pms []*planetMesh, bodies []builtBody) {
	pms, bodies = make([]*planetMesh, len(tds)), make([]builtBody, len(tds))
	var wg sync.WaitGroup
	cores := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, td := range tds {
		cores <- struct{}{} // here, so that the first planet, the largest, is first
		wg.Go(func() {
			defer func() { <-cores }()
			pms[i] = buildPlanetMesh(td)
			if look {
				bodies[i] = buildLookBody(pms[i], q)
			}
		})
	}
	wg.Wait()
	return pms, bodies
}

func (a *App) unloadPlanets() {
	a.lift = camLift{} // the ground is another one
	for _, pm := range a.planets {
		pm.unload()
	}
	a.planets = a.planets[:0]
	for _, b := range a.broken {
		b.unload()
	}
	a.broken = nil
	if a.lookOn() {
		a.look.dropBodies()
	}
}

// startQuality is the quality to open with: the -look flag, or the setting.
func (a *App) startQuality() Quality {
	if a.cfg.Look != "" {
		if q, err := ParseQuality(a.cfg.Look); err == nil {
			return q
		}
	}
	q, _ := ParseQuality(a.settings.Graphics.Quality)
	return q
}

// setQuality switches the renderer while the game runs.
func (a *App) setQuality(q Quality) {
	if q == a.quality {
		return
	}
	drawLoading("Changing graphics quality...")
	a.unloadGraphics()
	got, why := a.loadGraphics(q)
	if why != nil {
		a.pause.status = why.Error()
		a.settings.Graphics.Quality = got.String()
	}
}

// demoQuality is Config.DemoQuality.
func (a *App) demoQuality(frameNo int) {
	i := frameNo/10 - 1
	if a.cfg.ScreenshotPath == "" || frameNo%10 != 0 || i >= len(a.cfg.DemoQuality) {
		return
	}
	from := time.Now()
	a.changeSettings(func(s *Settings) { s.Graphics.Quality = a.cfg.DemoQuality[i] })
	fmt.Printf("quality %s loaded in %.2f s\n", a.quality, time.Since(from).Seconds())
}

// drawLoading shows one plain frame with text on it before slow work.
func drawLoading(text string) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.NewColor(3, 7, 10, 255))
	zoomed(func() {
		c := rl.NewVector2(float32(winW())/2, float32(winH())/2)
		r := max(120, float32(faceWidth(faceWide, text, 20))/2+28) // an orbit around the text, with its moon
		moon := rl.NewVector2(c.X+r*math.Sqrt2/2, c.Y-r*math.Sqrt2/2)
		softRing(c, r, 1.4, rl.Fade(lightCol, 0.45))
		glowDot(moon, 26, rl.Fade(lightCol, 0.8))
		fillCircle(moon, 5, rl.White)
		textMid(faceWide, text, int32(c.X), int32(c.Y)-10, 20, lightText)
	})
	rl.EndDrawing()
}

// ---------------------------------------------------------------- freeing the look

func (m *lookMesh) unload() {
	for i := range m.parts {
		mesh := m.parts[i] // standalone copy, for the cgo reason in planetMesh.upload
		rl.UnloadMesh(&mesh)
	}
	*m = lookMesh{}
}

func (s *lookShader) unload() {
	if s.ID == 0 {
		return
	}
	s.mat.unload()
	rl.UnloadShader(s.Shader)
	*s = lookShader{}
}

// dropBody frees the ground of one body.
func (r *lookRenderer) dropBody(id protocol.BodyID) {
	b := r.bodies[id]
	if b == nil {
		return
	}
	b.flora.unload()
	for _, list := range [][]lookPatch{b.land, b.water, b.plates} {
		for i := range list {
			list[i].mesh.unload()
		}
	}
	delete(r.bodies, id)
}

func (r *lookRenderer) dropBodies() {
	for id := range r.bodies {
		r.dropBody(id)
	}
	r.forgetProps()
	r.fx.reset()
}

func (r *lookRenderer) unload() {
	close(r.gone) // detail still being made is dropped
	if r.fx != nil {
		r.dropBodies()
		r.fx.shader.unload()
		for _, mesh := range []rl.Mesh{r.fx.quad, r.fx.sheet} {
			if mesh.VaoID != 0 {
				rl.UnloadMesh(&mesh)
			}
		}
		for i := range r.fx.chunkM {
			r.fx.chunkM[i].unload()
		}
	}
	for _, t := range r.tex {
		rl.UnloadTexture(t)
	}
	for _, u := range r.order {
		for i := range u.lod {
			for k := range u.lod[i].groups {
				u.lod[i].groups[k].mesh.unload()
			}
		}
	}
	for _, b := range []*instBatch{&r.solid, &r.shade[0], &r.shade[1], &r.rockB, &r.grassB} {
		b.unload()
	}
	r.flora.unload()
	r.spot.unload()
	if r.sun.shader.ID != 0 {
		rl.UnloadShader(r.sun.shader)
	}
	for i := range r.rocks {
		r.rocks[i].unload()
		r.tufts[i].unload()
	}
	if r.unit.ID != 0 {
		r.unit.mat.unload() // the shader is the lighting's
	}
	for _, s := range []*lookShader{&r.ground, &r.water, &r.prop, &r.cloud} {
		s.unload()
	}
	for _, m := range []*borrowedMaterial{&r.depthInst, &r.depthMesh, &r.flatInst} {
		if m.Maps != nil {
			sh := m.Shader
			m.unload()
			rl.UnloadShader(sh)
		}
	}
	if r.shell.VaoID != 0 {
		rl.UnloadMesh(&r.shell)
	}
	if r.overlay.ID != 0 {
		rl.UnloadMaterial(decalMat) // and the overlay shader it holds
		decalMat = rl.Material{}
	}
	for _, t := range r.shadowRT {
		if t.ID != 0 {
			rl.UnloadFramebuffer(t.ID) // and its depth texture
		}
	}
	if r.post != nil {
		r.post.unload()
	}
}

func (p *lookPost) unload() {
	p.free()
	for _, s := range []*passShader{&p.aoFS, &p.blurFS, &p.brightFS, &p.finalFS} {
		if s.ID != 0 {
			rl.UnloadShader(s.Shader)
		}
	}
}

// free drops the buffers, which follow the window's size.
func (p *lookPost) free() {
	if !p.ready {
		return
	}
	p.ready = false
	rl.UnloadRenderTexture(p.scene)
	for _, t := range p.spare {
		rl.UnloadRenderTexture(t.scene)
	}
	p.spare = nil
	if p.seen.ID != 0 {
		rl.UnloadRenderTexture(p.seen)
		p.seen = rl.RenderTexture2D{}
	}
	for _, t := range append(p.ao[:], p.bloom) {
		rl.UnloadRenderTexture(t)
	}
}

func (s *skybox) unload() {
	rl.UnloadShader(s.model.GetMaterials()[0].Shader)
	rl.UnloadModel(s.model)
	stars := s.starMesh
	rl.UnloadMesh(&stars)
	rl.UnloadMaterial(s.starMat)
	*s = skybox{}
}
