package client

import (
	"image"
	"math"
	"runtime"
	"strings"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The minimap's picture and mouse (minimap.go). The picture is drawn into a
// texture, not every frame, and costs next to nothing beside the battle: a few
// small balls and a dot for each unit.

const (
	mapSS     = 2  // its texture is this many times as large, for smooth edges
	mapSplits = 5  // of an icosahedron, for a ball of 10,242 points
	mapFar    = 50 // how far the map's eye is from what it looks at, in its own units
)

var (
	mapSpace  = rl.NewColor(5, 9, 17, 255)
	mapRing   = rl.NewColor(120, 150, 210, 120)
	mapView   = rl.NewColor(240, 246, 255, 235)
	mapMetal  = rl.NewColor(255, 205, 60, 190)
	mapPicked = rl.NewColor(150, 255, 165, 255)
)

const mapVS = `#version 330
in vec3 vertexPosition;
in vec4 vertexColor;
uniform mat4 mvp;
out vec3 n;
out vec3 base;
void main() { n = vertexPosition; base = vertexColor.rgb; gl_Position = mvp * vec4(vertexPosition, 1.0); }
`

// The night side stays bright enough to read.
const mapFS = `#version 330
in vec3 n;
in vec3 base;
uniform vec3 sun;
uniform vec3 eye;
uniform vec4 air;
out vec4 finalColor;
void main() {
    vec3 m = normalize(n);
    float day = smoothstep(-0.35, 0.45, dot(m, sun));
    float rim = 1.0 - max(dot(m, eye), 0.0);
    vec3 c = pow(base, vec3(0.86)) * mix(vec3(0.62, 0.68, 0.84), vec3(1.16, 1.12, 1.04), day) * (1.0 - 0.45 * rim * rim * rim);
    c += air.rgb * air.a * pow(rim, 2.6) * mix(0.35, 1.0, day);
    finalColor = vec4(c, 1.0);
}
`

// unitBall is the shape that all the map's planets share.
var unitBall = sync.OnceValue(func() (b struct {
	dirs  []mathx.Vec3
	verts []float32
	index []uint16
}) {
	t := (1 + math.Sqrt(5)) / 2
	for _, v := range [][3]float64{{-1, t, 0}, {1, t, 0}, {-1, -t, 0}, {1, -t, 0}, {0, -1, t}, {0, 1, t}, {0, -1, -t}, {0, 1, -t}, {t, 0, -1}, {t, 0, 1}, {-t, 0, -1}, {-t, 0, 1}} {
		b.dirs = append(b.dirs, mathx.V3(v[0], v[1], v[2]).Norm())
	}
	b.index = []uint16{0, 11, 5, 0, 5, 1, 0, 1, 7, 0, 7, 10, 0, 10, 11, 1, 5, 9, 5, 11, 4, 11, 10, 2, 10, 7, 6, 7, 1, 8,
		3, 9, 4, 3, 4, 2, 3, 2, 6, 3, 6, 8, 3, 8, 9, 4, 9, 5, 2, 4, 11, 6, 2, 10, 8, 6, 7, 9, 8, 1}
	for range mapSplits {
		half := map[[2]uint16]uint16{}
		mid := func(p, q uint16) uint16 {
			k := [2]uint16{min(p, q), max(p, q)}
			m, ok := half[k]
			if !ok {
				m = uint16(len(b.dirs))
				half[k] = m
				b.dirs = append(b.dirs, b.dirs[p].Add(b.dirs[q]).Norm())
			}
			return m
		}
		var next []uint16
		for i := 0; i < len(b.index); i += 3 {
			p, q, r := b.index[i], b.index[i+1], b.index[i+2]
			x, y, z := mid(p, q), mid(q, r), mid(r, p)
			next = append(next, p, x, z, q, y, x, r, z, y, x, y, z)
		}
		b.index = next
	}
	for _, d := range b.dirs {
		b.verts = append(b.verts, float32(d.X), float32(d.Y), float32(d.Z))
	}
	return b
})

// mapGlobeMesh is one planet as a ball in the colors of its ground.
type mapGlobeMesh struct {
	mesh   rl.Mesh
	cell   []int32      // the cell under each point
	ground []mathx.Vec3 // and its color, 0..255 each
	colors []uint8      // Go-owned, as the mesh points to them
	fog    *bool        // the fog that the colors have
}

// newMapGlobe makes pm's. surf is its detailed ground, nil in Classic.
func newMapGlobe(pm *planetMesh, surf *lookgen.Surface) *mapGlobeMesh {
	g := makeMapGlobe(pm, surf)
	g.upload()
	return g
}

// makeMapGlobe is newMapGlobe without what needs the window, for any goroutine.
func makeMapGlobe(pm *planetMesh, surf *lookgen.Surface) *mapGlobeMesh {
	b, td := unitBall(), &pm.terrain
	g := &mapGlobeMesh{cell: make([]int32, len(b.dirs)), ground: make([]mathx.Vec3, len(b.dirs)), colors: make([]uint8, 4*len(b.dirs))}
	switch td.Look.Kind {
	case protocol.KindMoon, protocol.KindMetal, protocol.KindGas: // bare: the old colors are theirs
		surf = nil
	}
	hint := int32(0)
	for i, d := range b.dirs {
		hint = pm.loc.NearestFrom(d, hint)
		g.cell[i] = hint
		col := pm.cellCol[hint]
		g.ground[i] = mathx.V3(float64(col[0]), float64(col[1]), float64(col[2]))
		if surf != nil && !td.Water[hint] && (td.Ground == nil || td.Ground[hint] == td.Heights[hint]) {
			g.ground[i] = surf.MapColor(pm.loc.TriangleFrom(d, hint))
		}
	}
	g.paint(pm)
	return g
}

func (g *mapGlobeMesh) upload() {
	b := unitBall()
	mesh := &rl.Mesh{VertexCount: int32(len(b.dirs)), TriangleCount: int32(len(b.index) / 3),
		Vertices: &b.verts[0], Colors: &g.colors[0], Indices: &b.index[0]}
	rl.UploadMesh(mesh, true)
	g.mesh = *mesh
}

// paint works out the colors, darker where the player sees nothing, and reports
// whether they are new.
func (g *mapGlobeMesh) paint(pm *planetMesh) bool {
	var seen []bool
	if pm.fog != nil {
		seen = pm.fog.visible
	}
	var now *bool
	if len(seen) > 0 {
		now = &seen[0] // every rebuild makes a new mask
	}
	if g.fog == now && g.colors[3] != 0 {
		return false
	}
	g.fog = now
	for i, c := range g.cell {
		r, gr, b := g.ground[i].X, g.ground[i].Y, g.ground[i].Z
		if seen != nil && !seen[c] {
			r, gr, b = fogRGB(r, gr, b)
			r, gr, b = r*0.8, gr*0.8, b*0.8
		}
		g.colors[4*i], g.colors[4*i+1], g.colors[4*i+2], g.colors[4*i+3] = byteOf(r), byteOf(gr), byteOf(b), 255
	}
	return true
}

func (g *mapGlobeMesh) unload() {
	mesh := g.mesh // the buffers are Go-owned, as in planetMesh.unload
	rl.UnloadMesh(&mesh)
}

// mapPainter has what the map's picture is drawn with.
type mapPainter struct {
	tried         bool
	rt            rl.RenderTexture2D
	back          rl.RenderTexture2D // what never changes: space and its stars
	frame         int                // when the picture was drawn, and
	at            float64            // at which time
	mat           borrowedMaterial
	sun, eye, air int32
	outline       []mathx.Vec3
	points        []rl.Vector2
}

// shader loads what the planets are drawn with, once, and reports whether it is there.
func (p *mapPainter) shader() bool {
	if !p.tried {
		p.tried = true
		if sh := rl.LoadShaderFromMemory(mapVS, mapFS); rl.IsShaderValid(sh) {
			p.mat = newBorrowedMaterial(sh)
			p.sun, p.eye, p.air = rl.GetShaderLocation(sh, "sun"), rl.GetShaderLocation(sh, "eye"), rl.GetShaderLocation(sh, "air")
		}
	}
	return p.mat.Maps != nil
}

func (p *mapPainter) load(w, h int32) bool {
	if w < 1 || h < 1 || !p.shader() {
		return false
	}
	if p.rt.Texture.Width != w || p.rt.Texture.Height != h {
		if p.rt.ID != 0 {
			rl.UnloadRenderTexture(p.rt)
		}
		if p.back.ID != 0 {
			rl.UnloadRenderTexture(p.back)
		}
		p.rt, p.back = rl.LoadRenderTexture(w, h), rl.LoadRenderTexture(w, h)
		rl.SetTextureFilter(p.rt.Texture, rl.FilterBilinear)
		mapPicture(p.back, func() { mapStars(float64(w), float64(h)) })
	}
	return p.rt.ID != 0
}

func (p *mapPainter) unload() {
	if p.rt.ID != 0 {
		rl.UnloadRenderTexture(p.rt)
	}
	if p.back.ID != 0 {
		rl.UnloadRenderTexture(p.back)
	}
	if p.mat.Maps != nil {
		sh := p.mat.Shader
		p.mat.unload()
		rl.UnloadShader(sh)
	}
	*p = mapPainter{}
}

// trackMap finds the map's place, what it shows and what the mouse does with it,
// before anything else reads the mouse. dt is how long the frame takes, in seconds.
func (a *App) trackMap(dt float64) {
	m := &a.mini
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	hudK = a.hudScale()
	m.shown = !a.menuOn() && !a.curr.Landing.On && !a.cfg.Clean && len(a.curr.Bodies) > 0
	m.box = mapRect(sw, sh)
	m.buttons, m.compass = mapButtons(m.box), compassAt(m.box)
	m.look(a.focus)
	if m.shown {
		m.bodies = mapLayout(&a.curr, sunPosition(a.curr), a.homeOrbitRadius() > 0, a.beltRings()...)
		if bodyGone(a.curr, m.body) {
			m.globe = false
		}
		m.follow(mvec(a.cam.Dir), mvec(a.cam.Up), math.Min(dt, 0.1))
	} else {
		m.ready = false
	}
	on := m.shown && m.holds(mousePt()) && !m.compass.contains(mousePt())
	down := rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight) || rl.IsMouseButtonDown(rl.MouseButtonMiddle)
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsMouseButtonPressed(rl.MouseButtonRight) || rl.IsMouseButtonPressed(rl.MouseButtonMiddle) || !down {
		m.inside = on
	}
	m.over = on && m.inside
}

// mapInput handles the mouse over the map: a click or a drag moves the camera, the
// wheel goes in on a planet and out again. Orders given on the map are
// handleInput's, which finds the ground there as it does in the view (updateHover).
func (a *App) mapInput() {
	m := &a.mini
	if !m.shown {
		m.held = false
		return
	}
	p := mousePt()
	if m.over {
		if wheel := a.wheel.notches(rl.GetMouseWheelMoveV(), float64(rl.GetFrameTime()), runtime.GOOS == "darwin"); wheel != 0 {
			if a.settings.General.InvertZoom {
				wheel = -wheel
			}
			m.scroll(wheel, m.middle(p))
		}
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		switch hitRow(m.buttons[:], p) {
		case 0:
			a.resetView() // as F1 does
			a.lessonDid(didHome)
		case 1:
			m.globe, m.body, m.zoom = !m.globe, a.focus, 1
		case 2:
			m.far = !m.far
		}
		if m.compass.contains(p) {
			a.turnNorth()
		}
		if m.over && (a.input.mode() == modeNone || a.sys.on) {
			if m.on, _, m.held = m.ground(p); m.held {
				m.last = screenPt{-1, -1}
			}
		}
	}
	if m.held && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		if dir, ok := m.dragged(p); ok && p != m.last {
			m.last = p
			if m.on == a.focus && !a.sys.on {
				a.cam.steady(func() { a.jumpTo(m.on, dir) }) // around on the map and back is no turn
			} else {
				a.jumpTo(m.on, dir)
			}
		}
		return
	}
	if m.held && m.far { // the camera is there now: that is the near side
		m.far = false
	}
	m.held = false
}

// mapHover is the ground under the mouse on the map.
func (a *App) mapHover() hoverInfo {
	id, dir, ok := a.mini.ground(mousePt())
	pm := a.meshOf(id)
	if !ok || pm == nil {
		return hoverInfo{}
	}
	return hoverInfo{ok: true, planet: pm, local: dir.Scale(pm.loc.Interpolate(dir, pm.surface)), cell: pm.loc.Nearest(dir)}
}

// mapDue reports whether the map's picture is too old, frames and seconds after it was
// drawn: on Low after four frames and on High after two, but not more often than on a
// screen that shows 120 of them a second.
func mapDue(q Quality, mouse bool, frames int, seconds float64) bool {
	every := 4
	if mouse {
		return true
	} else if q == QualityHigh {
		every = 2
	}
	return frames >= every && seconds >= float64(every)/125
}

// mapPicture draws a picture into rt that can be seen through nowhere, whatever the
// shapes in it are blended with (mapRound cuts out its circle). It then goes on the screen like any other texture:
// one whose colors are mixed already needs another blend mode, and each change of that
// makes raylib send what it has collected to the graphics card on its own.
func mapPicture(rt rl.RenderTexture2D, draw func()) {
	rl.BeginTextureMode(rt)
	rl.ClearBackground(mapSpace)
	rl.ColorMask(true, true, true, false)
	draw()
	rl.EndTextureMode()
	rl.ColorMask(true, true, true, true)
}

// mapRound makes the picture, w wide, see-through outside of its circle.
func mapRound(w float64) {
	rl.DrawRenderBatchActive()
	n := int(w)
	t := cachedTexture(struct{ mapMask int }{n}, func() *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, n, n))
		for y := range n {
			for x := range n {
				in := w/2 - math.Hypot(float64(x)+0.5-w/2, float64(y)+0.5-w/2)
				putWhite(img, x, y, 0.94*smoothstep(0, 4, in))
			}
		}
		return img
	})
	rl.ColorMask(false, false, false, true)
	rl.DisableColorBlend()
	drawPicture(t, rl.NewRectangle(0, 0, float32(n), float32(n)), rl.NewRectangle(0, 0, float32(w), float32(w)), rl.White)
	rl.DrawRenderBatchActive()
	rl.EnableColorBlend()
}

// updateMap draws the map's picture into its texture. It must run before
// anything of the frame is drawn.
func (a *App) updateMap(alpha float64) {
	m := &a.mini
	if !m.shown {
		return
	}
	pt := &a.mapPaint
	w, h := int32(m.box.Max.X-m.box.Min.X)*mapSS, int32(m.box.Max.Y-m.box.Min.Y)*mapSS
	fresh := pt.rt.Texture.Width != w || pt.rt.Texture.Height != h
	now := rl.GetTime()
	if a.skips("map") || !pt.load(w, h) || !fresh && !mapDue(a.quality, m.over || m.held, a.frameNo-pt.frame, now-pt.at) {
		return
	}
	pt.frame, pt.at = a.frameNo, now
	mapPicture(pt.rt, func() { a.drawMap(alpha, float64(w), float64(h)) })
}

// drawMap draws the map's picture, w x h large.
func (a *App) drawMap(alpha, w, h float64) {
	defer mapRound(w)
	near, far := rl.GetCullDistanceNear(), rl.GetCullDistanceFar()
	d := mapDraw{App: a, e: a.mini.eye, w: w, h: h, s: mapPixel()}
	back := a.mapPaint.back.Texture
	drawPicture(back, rl.NewRectangle(0, 0, float32(back.Width), -float32(back.Height)), rl.NewRectangle(0, 0, float32(back.Width), float32(back.Height)), rl.White)
	d.orbits()
	d.rubble() // planetbreak.go
	rl.DrawRenderBatchActive()
	rl.SetClipPlanes(1, 2*mapFar)
	d.globes()
	rl.SetClipPlanes(near, far)
	d.units(alpha)
	d.marks(alpha)
}

// mapPixel is a design pixel in the map's texture.
func mapPixel() float32 { return float32(px(100) / 100 * mapSS) }

// mapDraw draws one picture of the map.
type mapDraw struct {
	*App
	e    mapEye
	w, h float64
	s    float32 // a design pixel in the texture
}

// at is where a place of the map's space is in the texture.
func (d *mapDraw) at(p mathx.Vec3) rl.Vector2 {
	q := d.e.project(p)
	return rl.NewVector2(float32(d.w/2+q.X*mapSS), float32(d.h/2+q.Y*mapSS))
}

// size is a body's radius in the texture. Those that a planet with the map to
// itself has sent away shrink to nothing.
func (d *mapDraw) size(b miniBody) float64 {
	r := b.r * d.e.scale * mapSS
	if d.mini.globe && b.id == d.mini.body || !d.mini.globe && b.id != 0 && b.id == d.mini.body {
		return r
	}
	return r * (1 - smoothstep(0.1, 0.7, d.e.alone))
}

// mapStars draws the stars of a picture w x h large.
func mapStars(w, h float64) {
	for i := int32(0); i < 46; i++ {
		x, y := hash1(i, 11)*w, hash1(i, 12)*h
		fillCircle(rl.NewVector2(float32(x), float32(y)), mapPixel()*float32(0.5+0.5*hash1(i, 13)), rl.NewColor(190, 205, 235, uint8(40+90*hash1(i, 14))))
	}
}

// orbits draws the sun and the ring that each body goes around on.
func (d *mapDraw) orbits() {
	hasSun := d.homeOrbitRadius() > 0
	fade := float32(1 - smoothstep(0.05, 0.6, d.e.alone))
	if fade <= 0 {
		return
	}
	bs := d.mini.bodies
	for i := range bs {
		if bs[i].belt != nil {
			d.belt(&bs[i], fade)
		}
	}
	for _, b := range d.curr.Bodies {
		if d.onBelt(&b) {
			continue
		}
		on, ok := findMiniBody(bs, b.ID)
		center := mathx.Vec3{}
		if p, moon := findMiniBody(bs, b.Parent); moon {
			center = p.at
		} else if !hasSun {
			ok = false
		}
		if !ok {
			continue
		}
		pts := d.mapPaint.points[:0]
		rel := on.at.Sub(center)
		side := mathx.V3(-rel.Z, 0, rel.X)
		for i := range 65 {
			t := 2 * math.Pi * float64(i) / 64
			pts = append(pts, d.at(center.Add(rel.Scale(math.Cos(t))).Add(side.Scale(math.Sin(t)))))
		}
		d.mapPaint.points = pts
		softLine(pts, 1.3*d.s, rl.Fade(mapRing, fade*float32(mapRing.A)/255), nil)
	}
	if hasSun {
		c, r := d.at(mathx.Vec3{}), float32(mapSunR*d.e.scale*mapSS)*fade
		rl.BeginBlendMode(rl.BlendAdditive)
		glowDot(c, r*3.2, rl.NewColor(255, 150, 60, 130))
		glowDot(c, r*2, rl.NewColor(255, 190, 100, 200))
		rl.EndBlendMode()
		fillCircle(c, r*0.8, rl.NewColor(255, 236, 190, 255))
	}
}

// belt draws an asteroid belt: a band of small stones that goes around with its asteroids.
func (d *mapDraw) belt(b *miniBody, fade float32) {
	mid := b.r - mapBelt
	turn := d.beltTurn(*b.belt, 1)
	pts := d.mapPaint.points[:0]
	for i := range 65 {
		s, c := math.Sincos(2 * math.Pi * float64(i) / 64)
		pts = append(pts, d.at(mathx.V3(mid*c, 0, mid*s)))
	}
	d.mapPaint.points = pts
	wide := float32(2 * mapBelt * d.e.scale * mapSS)
	softLine(pts, wide*1.5, rl.Fade(mapStone, 0.11*fade), nil)
	n := int32(mathx.Clamp(70*mid, 120, 420))
	for i := range n {
		t := turn + 2*math.Pi*(float64(i)+0.8*hash1(i, 31))/float64(n)
		off := hash1(i, 32) + hash1(i, 33) - 1 // most are in the middle
		s, c := math.Sincos(t)
		p := d.at(mathx.V3((mid+0.9*mapBelt*off)*c, 0, (mid+0.9*mapBelt*off)*s))
		k := (0.9 + 1.6*float32(math.Pow(hash1(i, 34), 3))) * d.s
		fillRect(rl.NewRectangle(p.X-k/2, p.Y-k/2, k, k), rl.Fade(mapStone, fade*float32(0.45+0.5*hash1(i, 35))))
	}
}

var mapStone = rl.NewColor(190, 172, 150, 255)

func (d *mapDraw) globes() {
	pt := &d.mapPaint
	back := d.e.front.Neg()
	eye := []float32{float32(back.X), float32(back.Y), float32(back.Z)}
	rl.SetShaderValue(pt.mat.Shader, pt.eye, eye, rl.ShaderUniformVec3)
	rl.BeginMode3D(rl.Camera3D{Position: vec(d.e.mid.Sub(mapFront.Scale(mapFar))), Target: vec(d.e.mid), Up: vec(mapUp),
		Fovy: float32(d.h / (d.e.scale * mapSS)), Projection: rl.CameraOrthographic})
	for _, b := range d.mini.bodies {
		pm := d.meshOf(b.id)
		r := d.size(b)
		if pm == nil || r < 1 {
			continue
		}
		if pm.ball == nil {
			var surf *lookgen.Surface
			if d.lookOn() && d.look.bodies[b.id] != nil {
				surf = d.look.bodies[b.id].surf
			}
			pm.ball = newMapGlobe(pm, surf)
		} else if pm.ball.paint(pm) {
			rl.UpdateMeshBuffer(pm.ball.mesh, 3, pm.ball.colors, 0)
		}
		to := d.e.ground(b.at.Neg().Norm()) // the light comes from the sun on the map
		rl.SetShaderValue(pt.mat.Shader, pt.sun, []float32{float32(to.X), float32(to.Y), float32(to.Z)}, rl.ShaderUniformVec3)
		air := []float32{0.45, 0.68, 1, 0.75}
		if !pm.terrain.Look.Kind.HasAir() {
			air[3] = 0
		}
		rl.SetShaderValue(pt.mat.Shader, pt.air, air, rl.ShaderUniformVec4)
		k := r / (d.e.scale * mapSS)
		at := toMatrix(affine{X: d.e.turned(mathx.V3(k, 0, 0)), Y: d.e.turned(mathx.V3(0, k, 0)), Z: d.e.turned(mathx.V3(0, 0, k)), T: b.at})
		rl.DrawMesh(pm.ball.mesh, pt.mat.Material, at)
	}
	rl.EndMode3D()
}

// units draws a dot for everything the player knows of: what its side sees, what
// the radar finds and the buildings it remembers. The snapshot has nothing else.
func (d *mapDraw) units(alpha float64) {
	type ball struct {
		miniBody         // as large as it is drawn
		k        float32 // a dot's size
	}
	balls := make([]ball, 0, 8)
	for _, b := range d.mini.bodies {
		if r := d.size(b); b.id != 0 && r >= 3 {
			balls = append(balls, ball{miniBody{id: b.id, at: b.at, r: r / (d.e.scale * mapSS)}, float32(mathx.Clamp(r/(65*float64(d.s)), 0.55, 1.5)) * d.s})
		}
	}
	spot := func(body protocol.BodyID, pos mathx.Vec3) (p rl.Vector2, k float32, ok bool) {
		for i := range balls {
			if b := &balls[i]; b.id == body {
				at, ok := d.e.spot(b.miniBody, pos.Norm())
				return d.at(at), b.k, ok
			}
		}
		return p, 0, false
	}
	dot := func(p rl.Vector2, size float32, col rl.Color) {
		fillRect(rl.NewRectangle(p.X-size/2, p.Y-size/2, size, size), col)
	}
	if d.mini.globe {
		if pm := d.meshOf(d.mini.body); pm != nil {
			for _, c := range pm.terrain.MetalSpots {
				if p, k, ok := spot(pm.body, pm.terrain.Cells[c]); ok {
					dot(p, 2*k, mapMetal)
				}
			}
		}
	}
	for i := range d.curr.Ghosts {
		g := &d.curr.Ghosts[i]
		if p, k, ok := spot(g.Body, g.Pos); ok {
			dot(p, 3.4*k, rl.Fade(teamColors[int(g.Owner)%len(teamColors)], 0.6))
		}
	}
	d.trips()
	const dark, small, building = 1.4, 2.6, 3.4
	sel := d.input.sel
	for pass := range 3 { // buildings, then units, then who is picked
		next := 0
		for i := range d.curr.Units {
			u := &d.curr.Units[i]
			for next < len(sel) && sel[next] < u.ID {
				next++
			}
			picked := next < len(sel) && sel[next] == u.ID
			info := d.catalog[u.Def]
			which := 1
			if picked {
				which = 2
			} else if info.Kind == protocol.DefStructure {
				which = 0
			}
			if which != pass || info.Ammo || u.Def == commanderDef {
				continue
			}
			p, k, ok := spot(u.Body, u.Pos)
			if travels(u) && !d.mini.globe {
				var at mathx.Vec3
				if at, _, ok = mapWay(u.Pos, u.Left, u.Bound, &d.curr, d.mini.bodies); ok {
					p, k = d.at(at), 1.3*d.s
				}
			}
			if !ok {
				continue
			}
			col, size := teamColors[int(u.Owner)%len(teamColors)], float32(small)
			if info.Kind == protocol.DefStructure {
				size = building
			}
			if picked {
				col = mapPicked
			}
			if size > small || picked {
				dot(p, (size+dark)*k, rl.NewColor(0, 0, 0, 150))
			}
			dot(p, size*k, col)
		}
	}
	beat := float32(0.75 + 0.25*math.Sin(rl.GetTime()*4))
	for _, b := range d.curr.Blips {
		if p, k, ok := spot(b.Body, b.Pos); ok {
			fillPoly(p, 4, 2.7*k, 0, rl.Fade(blipColor, beat))
		}
	}
	d.pads(spot) // launchalert.go
	for i := range d.curr.Units {
		if u := &d.curr.Units[i]; u.Def == commanderDef {
			if p, k, ok := spot(u.Body, u.Pos); ok {
				d.stratIcons.draw(u.Def, p.X, p.Y, max(13*k, 10*d.s), iconTint(u.Owner))
			}
		}
	}
}

// trips draws the lines of what flies between planets (trips.go).
func (d *mapDraw) trips() {
	if d.mini.globe {
		return
	}
	line := func(pos mathx.Vec3, left, bound protocol.BodyID, col rl.Color) {
		if at, end, ok := mapWay(pos, left, bound, &d.curr, d.mini.bodies); ok {
			p, q := d.at(at), d.at(end)
			softLine([]rl.Vector2{p, q}, 1.5*d.s, col, nil)
			if v := rl.Vector2Subtract(q, p); rl.Vector2Length(v) > 4*d.s {
				v = rl.Vector2Scale(rl.Vector2Normalize(v), 4*d.s)
				back, side := rl.Vector2Subtract(q, v), rl.Vector2{X: -v.Y, Y: v.X}
				softLine([]rl.Vector2{rl.Vector2Add(back, side), q, rl.Vector2Subtract(back, side)}, 1.5*d.s, col, nil)
			}
		}
	}
	all := tripsOf(d.curr.Units)
	for i := range all {
		t := &all[i]
		line(t.mid, d.curr.Units[t.ships[0]].Left, t.to, rl.Fade(tripInk(t.owner), 0.9))
	}
	for i := range d.curr.Projectiles {
		if p := &d.curr.Projectiles[i]; p.To != 0 && p.Body == 0 && p.Left != 0 {
			line(p.Pos, p.Left, p.To, nukeColor)
		}
	}
}

// marks draws what the camera sees, alerts, and which planet the camera and the
// mouse are on.
func (d *mapDraw) marks(alpha float64) {
	m := &d.mini
	hover := protocol.BodyID(0)
	if m.over {
		if b, ok := m.pickable(m.middle(mousePt())); ok {
			hover = b.id
		}
	}
	for _, b := range m.bodies {
		r := float32(d.size(b))
		if b.id == 0 || r < 3 {
			continue
		}
		c := d.at(b.at)
		if b.id == hover && !m.globe {
			softRing(c, r+3.5*d.s, 1.4*d.s, rl.Fade(mapView, 0.55))
		}
		if b.id != d.focus || d.sys.on {
			continue
		}
		if !m.globe {
			for i := range 4 { // corners around the planet in view
				a := math.Pi/4 + float64(i)*math.Pi/2
				var arc [7]rl.Vector2
				for j := range arc {
					t := a + (float64(j)/6-0.5)*0.62
					arc[j] = rl.NewVector2(c.X+(r+6.5*d.s)*float32(math.Cos(t)), c.Y+(r+6.5*d.s)*float32(math.Sin(t)))
				}
				softLine(arc[:], 1.8*d.s, mapView, nil)
			}
		}
		d.outline(b, r, alpha)
	}
	if w := &d.war; w.match != nil { // what the mission is about (war.go)
		for i, t := range w.match.Targets {
			if b, ok := findMiniBody(m.bodies, t.Body); ok && w.sim.Stands(i) && d.size(b) >= 3 {
				if at, ok := d.e.spot(b, t.Pos.Norm()); ok {
					softRing(d.at(at), 5*d.s, 1.8*d.s, visorWarm)
				}
			}
		}
	}
	d.fallouts() // fallout.go
	for i := range d.alerts.active {
		al := &d.alerts.active[i]
		b, ok := findMiniBody(m.bodies, al.Body)
		if !ok || d.size(b) < 3 {
			continue
		}
		c, r := d.at(b.at), float32(d.size(b))
		if at, ok := d.e.spot(b, al.Pos.Norm()); ok { // else around the planet
			c, r = d.at(at), 0
		}
		f := float32(math.Mod(rl.GetTime()*1.4+float64(i)*0.3, 1))
		softRing(c, r+(2+11*f)*d.s, 1.8*d.s, rl.Fade(visorWarn, 1-f*f))
	}
	d.mapPoints() // ping.go
}

// outline draws the edge of what the camera sees on b, which is r large.
func (d *mapDraw) outline(b miniBody, r float32, alpha float64) {
	pt := &d.mapPaint
	l := d.lens()
	l.eye = l.eye.Sub(d.bodyPos(b.id, alpha))
	pt.outline = viewOutline(pt.outline[:0], l, d.bodyRadius(b.id), 16)
	run := pt.points[:0]
	flush := func() {
		softLine(run, 1.5*d.s, mapView, nil)
		run = run[:0]
	}
	for _, n := range pt.outline {
		at, ok := d.e.spot(b, n)
		if !ok {
			flush()
			continue
		}
		run = append(run, d.at(at))
	}
	flush()
	pt.points = run
}

// drawCorner draws the map and the order buttons in the bottom right corner.
func (a *App) drawCorner() {
	m := &a.mini
	if !m.shown {
		return
	}
	pod := cornerPlate(float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
	visorShade(screenRect{Min: screenPt{pod.Min.X + px(20), pod.Min.Y + px(14)}, Max: screenPt{pod.Max.X + px(50), pod.Max.Y + px(50)}})
	podRule(pod.Min.X, pod.Max.X, pod.Min.Y+px(1), true)
	where := "SOLAR SYSTEM"
	if m.globe {
		where = strings.ToUpper(bodyLabel(m.body, a.curr))
	} else if m.over {
		if b, ok := m.pickable(m.middle(mousePt())); ok {
			where = strings.ToUpper(bodyLabel(b.id, a.curr))
		}
	}
	if m.far {
		where += ", FAR SIDE"
	}
	mid := (m.buttons[0].Min.Y + m.buttons[0].Max.Y) / 2
	end := m.buttons[0].Min.X
	if b := a.ping.button; b != (screenRect{}) {
		end = b.Min.X
	}
	where = fitFace(faceBold, where, visorSize(21), int32(end-m.box.Min.X-px(12)))
	stamp(faceBold, where, m.box.Min.X+px(6), mid, 21, visorText, alignLeft)
	mouse := mousePt()
	for i, r := range m.buttons {
		on := i == 1 && m.globe || i == 2 && m.far
		col := visorIce
		if on {
			col = visorWarm
		}
		if r.contains(mouse) {
			touch(r)
			tip := [3]tipContent{{Title: "Commander  (" + keyName(a.keys.Key(ActCommander)) + ")"},
				{Title: "This planet"}, {Title: "Far side"}}[i]
			if i == 1 && m.globe {
				tip = tipContent{Title: "Solar system"}
			}
			a.cornerTip(tip, r)
		}
		visorPick(r, r.contains(mouse), on)
		mapButtonIcon(i, m.globe, rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2), float32(px(9)), col)
	}
	if t := a.mapPaint.rt.Texture; t.ID != 0 {
		drawPicture(t, rl.NewRectangle(0, 0, float32(t.Width), -float32(t.Height)),
			rl.NewRectangle(float32(m.box.Min.X), float32(m.box.Min.Y), float32(m.box.Max.X-m.box.Min.X), float32(m.box.Max.Y-m.box.Min.Y)), rl.White)
	}
	drawTickRing(rl.NewVector2(float32(m.box.Min.X+m.box.Max.X)/2, float32(m.box.Min.Y+m.box.Max.Y)/2), float32(m.box.Max.X-m.box.Min.X)/2)
	a.drawPingButton() // ping.go
	a.drawCompass()
	a.drawOrders()
}

// drawTickRing draws the map's rim: a circle with a mark every few degrees.
func drawTickRing(c rl.Vector2, r float32) {
	softRing(c, r, hairline()*3, rl.Fade(visorIce, 0.13))
	softRing(c, r, hairline(), rl.Fade(visorIce, 0.85))
	for i := range 48 {
		long := float32(px(5))
		if i%4 == 0 {
			long = float32(px(10))
		}
		s, k := math.Sincos(float64(i) * math.Pi / 24)
		x, y := float32(k), float32(s)
		softLine([]rl.Vector2{{X: c.X + x*r, Y: c.Y + y*r}, {X: c.X + x*(r-long), Y: c.Y + y*(r-long)}}, 1, rl.Fade(visorIce, 0.55), nil)
	}
}

// cornerTip queues the tooltip of the button r, to come up over the corner: the map
// stays free.
func (a *App) cornerTip(c tipContent, r screenRect) {
	r.Min.Y = cornerPlate(float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())).Min.Y
	a.drawTooltip(c, "", r)
}

// mapButtonIcon draws button i's picture: a house, the sun with a planet around it or a
// single planet, and the half of one that is turned away.
func mapButtonIcon(i int, globe bool, c rl.Vector2, r float32, col rl.Color) {
	w := max(r*0.26, 1.3)
	switch {
	case i == 0:
		l, t, m := rl.NewVector2(c.X-r*1.05, c.Y+r*0.05), rl.NewVector2(c.X, c.Y-r*0.95), rl.NewVector2(c.X+r*1.05, c.Y+r*0.05)
		fillTriangle(t, l, m, col)
		fillRect(rl.NewRectangle(c.X-r*0.7, c.Y, r*0.5, r*0.85), col) // beside the door
		fillRect(rl.NewRectangle(c.X+r*0.2, c.Y, r*0.5, r*0.85), col)
	case i == 1 && globe:
		fillCircle(c, r*0.36, col)
		softRing(c, r*0.95, w, col)
		fillCircle(rl.NewVector2(c.X+r*0.68, c.Y-r*0.68), r*0.3, col)
	case i == 1:
		fillCircle(c, r*0.8, col)
	default:
		softRing(c, r*0.85, w, col)
		fillSector(c, r*0.8, -90, 90, 16, col)
	}
}
