package client

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How a planet's end looks. While the bomb is on its way down (BodyState.Ends) cracks of
// light run over the ground from the Worldbreaker to the other side. Then the planet bursts
// into its shards (lookgen/shatter.go), which drift apart, slow down and stay there as
// rubble for the rest of the match. Everything here is a function of how long ago that was,
// so that a match that is watched again, or loaded, shows the same.

// brokenBody is a planet that is about to break, or has.
type brokenBody struct {
	id     protocol.BodyID
	radius float64
	kind   protocol.PlanetKind
	sea    float64
	ends   uint64
	site   mathx.Vec3 // where the bomb went down, a direction
	burst  bool       // its effects have been let off
	met    bool       // it runs into another one, there
	left   bool       // the camera has been sent on

	made   chan shattered // the shapes, from another goroutine
	queue  shattered      // of which these are not on the graphics card yet
	shards []shardView
	cracks []lookMesh
	grit   []lookMesh
}

type shattered struct {
	shards []lookgen.Shard
	cracks []lookgen.Rough
}

// shardView is a shard on the graphics card, and how it flies.
type shardView struct {
	top       []lookMesh
	flat      []lookMesh
	rock      []lookMesh
	at        mathx.Vec3 // its middle, planet-local
	out, axis mathx.Vec3 // which way it goes, and about what it turns
	far, spin float64    // how far, and how fast it turns at first, radians a second
}

// roughMode is what the rubble shader draws.
type roughMode float32

const (
	roughRock  roughMode = iota // the shards' broken sides, and Classic's ground
	roughCrack                  // light through the ground
	roughGrit                   // small stones flying out
	roughGlow                   // a round light facing the camera
	roughRing                   // a wave going out through space
)

const roughVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
in vec2 vertexTexCoord;
in vec4 vertexTangent;
uniform mat4 mvp;
uniform float mode;
uniform vec3 site;
uniform float open;   // cracks: 0 when the bomb is let go, 1 when the planet breaks
uniform float spread; // grit: how far it is out
uniform float turned;
out vec3 at;
out vec3 normal;
out vec4 tint;
out vec2 uv;
void main() {
    vec3 p = vertexPosition;
    normal = vertexNormal;
    uv = vertexTexCoord;
    tint = vertexColor;
    float show = 1.0;
    if (mode > 0.5 && mode < 1.5) {
        float away = acos(clamp(dot(normalize(p), site), -1.0, 1.0));
        show = smoothstep(0.0, 0.5, open * 3.9 - away) * uv.y;
        p += vertexNormal * show * open * 7.0;
        normal = normalize(vertexPosition);
    } else if (mode > 1.5 && mode < 2.5) { // each stone turns about its own way out
        vec3 k = normalize(vertexTangent.yzx + vec3(0.01, 0.02, 0.03));
        float a = turned * vertexTangent.w, c = cos(a), s = sin(a);
        p = p * c + cross(k, p) * s + k * dot(k, p) * (1.0 - c);
        normal = normal * c + cross(k, normal) * s + k * dot(k, normal) * (1.0 - c);
        p += vertexTangent.xyz * spread;
    }
    tint.a = show;
    at = p;
    gl_Position = mvp * vec4(p, 1.0);
}
`

const roughFS = `#version 330
in vec3 at;
in vec3 normal;
in vec4 tint;
in vec2 uv;
uniform float mode;
uniform vec3 sun;     // where it is, in the frame of what is drawn
uniform float cool;   // 0 fresh, 1 cold
uniform float power;  // of a light
uniform vec3 light;   // its color
uniform float grain;  // the size of the rock's lumps, 1/units
out vec4 finalColor;

float hash(vec3 p) { p = fract(p * vec3(0.1031, 0.1030, 0.0973)); p += dot(p, p.yxz + 33.33); return fract((p.x + p.y) * p.z); }
float noise(vec3 p) {
    vec3 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
               mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y), f.z);
}
void main() {
    if (mode > 2.5) { // lights
        vec2 q = uv * 2.0 - 1.0; float r = length(q);
        float a = 0.0;
        if (mode < 3.5) a = pow(max(1.0 - r, 0.0), 2.2) + 0.9 * exp(-r * r * 30.0) * step(r, 1.0);
        else {
            float ang = atan(q.y, q.x);
            float n = noise(vec3(cos(ang) * 5.0, sin(ang) * 5.0, r * 3.0));
            a = smoothstep(0.55 + 0.2 * n, 0.93, r) * smoothstep(1.0, 0.955, r);
        }
        finalColor = vec4(light * power * a, 1.0);
        return;
    }
    float n = noise(at * grain) * 0.55 + noise(at * grain * 2.7) * 0.3 + noise(at * grain * 7.1) * 0.15;
    if (mode > 0.5 && mode < 1.5) {
        float across = 1.0 - uv.x;
        float a = across * sqrt(across) * tint.a * power;
        finalColor = vec4(mix(vec3(1.0, 0.28, 0.05), vec3(1.0, 0.85, 0.55), across * across * tint.a) * a * (1.4 + n), 1.0);
        return;
    }
    vec3 N = normalize(normal), L = normalize(sun - at);
    float day = max(dot(N, L), 0.0);
    vec3 c = tint.rgb * (0.62 + 0.76 * n) * (day * 1.05 + 0.09);
    // Molten where it was deep, drawing back into the seams as it cools.
    float h = uv.x > 0.0 ? smoothstep(cool * 1.12 - 0.05, cool * 1.12 + 0.42, uv.x + (n - 0.5) * (0.5 + 0.5 * cool)) * min(uv.x * 9.0, 1.0) : 0.0;
    vec3 hot = mix(vec3(0.55, 0.05, 0.01), vec3(1.0, 0.42, 0.10), smoothstep(0.05, 0.5, h));
    hot = mix(hot, vec3(1.0, 0.86, 0.50), smoothstep(0.55, 1.0, h));
    c = mix(c, hot * (0.7 + 1.1 * h), smoothstep(0.0, 0.35, h));
    finalColor = vec4(c, 1.0);
}
`

// roughShader draws what is left of planets, in every quality.
type roughShader struct {
	rl.Shader
	mat                                                              borrowedMaterial
	quad                                                             lookMesh
	mode, site, open, spread, turned, sun, cool, power, light, grain int32
}

func newRoughShader(q Quality) *roughShader {
	fs := roughFS
	if q == QualityHigh {
		fs = toLight(fs, "1.5")
	}
	sh := rl.LoadShaderFromMemory(roughVS, fs)
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return nil
	}
	loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
	s := &roughShader{Shader: sh, mat: newBorrowedMaterial(sh), mode: loc("mode"), site: loc("site"), open: loc("open"), spread: loc("spread"),
		turned: loc("turned"), sun: loc("sun"), cool: loc("cool"), power: loc("power"), light: loc("light"), grain: loc("grain")}
	s.quad = uploadRough(&lookgen.Rough{
		Pos: []float32{-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0}, Nrm: make([]float32, 12), Col: []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255},
		UV: []float32{0, 0, 1, 0, 1, 1, 0, 1}, Idx: []uint16{0, 1, 2, 0, 2, 3},
	}, nil)
	return s
}

func (s *roughShader) unload() {
	s.quad.unload()
	s.mat.unload()
	rl.UnloadShader(s.Shader)
}

func (s *roughShader) set(loc int32, v ...float32) {
	kind := rl.ShaderUniformFloat
	if len(v) == 3 {
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(s.Shader, loc, v, rl.ShaderUniformDataType(kind))
}

func (s *roughShader) draw(list []lookMesh, m rl.Matrix) {
	for i := range list {
		for _, p := range list[i].parts {
			rl.DrawMesh(p, s.mat.Material, m)
		}
	}
}

func uploadRough(r *lookgen.Rough, tangents []float32) lookMesh {
	mesh := &rl.Mesh{VertexCount: int32(len(r.Pos) / 3), TriangleCount: int32(len(r.Idx) / 3),
		Vertices: &r.Pos[0], Normals: &r.Nrm[0], Texcoords: &r.UV[0], Colors: &r.Col[0], Indices: &r.Idx[0]}
	if tangents != nil {
		mesh.Tangents = &tangents[0]
	}
	rl.UploadMesh(mesh, false)
	return lookMesh{parts: []rl.Mesh{*mesh}, keep: []any{r.Pos, r.Nrm, r.UV, r.Col, r.Idx, tangents}, tris: len(r.Idx) / 3}
}

func uploadTop(p *lookgen.Patch) lookMesh {
	mesh := &rl.Mesh{VertexCount: int32(len(p.Pos) / 3), TriangleCount: int32(len(p.Idx) / 3),
		Vertices: &p.Pos[0], Normals: &p.Nrm[0], Texcoords: &p.Aux[0], Tangents: &p.Clime[0], Colors: &p.Mix[0], Indices: &p.Idx[0]}
	rl.UploadMesh(mesh, false)
	return lookMesh{parts: []rl.Mesh{*mesh}, keep: []any{p.Pos, p.Nrm, p.Aux, p.Clime, p.Mix, p.Idx}, tris: len(p.Idx) / 3}
}

// shatter makes a body's shards and cracks. surf is its drawn ground, nil to make that too.
func shatter(td protocol.TerrainData, surf *lookgen.Surface, flat bool) shattered {
	if surf == nil {
		k := 1
		if !flat {
			k = 3
		}
		surf = lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), k)
		surf.Build()
	}
	return shattered{surf.Shatter(flat), surf.Cracks()}
}

// upload sends the next part of what is waiting to the graphics card, all of it if hurry.
func (b *brokenBody) upload(hurry bool) {
	if b.made != nil {
		if hurry {
			b.queue, b.made = <-b.made, nil
		} else {
			select {
			case b.queue = <-b.made:
				b.made = nil
			default:
				return
			}
		}
	}
	for n := 0; n < 2 || hurry; n++ {
		if k := len(b.queue.cracks); k > 0 {
			b.cracks = append(b.cracks, uploadRough(&b.queue.cracks[k-1], nil))
			b.queue.cracks = b.queue.cracks[:k-1]
			continue
		}
		k := len(b.queue.shards)
		if k == 0 {
			return
		}
		x := &b.queue.shards[k-1]
		b.queue.shards = b.queue.shards[:k-1]
		b.shards = append(b.shards, b.view(x, k))
	}
}

// view uploads a shard and decides how it flies: away from the middle, the small ones
// farther, and all of them turning slowly.
func (b *brokenBody) view(x *lookgen.Shard, i int) shardView {
	h := func(k int32) float64 { return lookgen.Hash3(int32(i), int32(b.id), k) }
	v := shardView{at: x.At, out: x.At.Norm().Add(mathx.V3(h(1)-0.5, h(2)-0.5, h(3)-0.5).Scale(0.5)).Norm(),
		axis: mathx.V3(h(4)-0.5, h(5)-0.5, h(6)-0.5).Norm()}
	small := 1 - mathx.Clamp(x.Size/b.radius, 0.2, 0.9)
	v.far = b.radius * (0.22 + 0.55*small + 0.3*h(7))
	if b.met { // what was hit flies farthest
		v.far *= 1 + 0.9*math.Max(v.out.Dot(b.site), 0)
	}
	v.spin = 0.05 + 0.16*small*h(8)
	for i := range x.Top {
		v.top = append(v.top, uploadTop(&x.Top[i]))
	}
	for i := range x.Flat {
		v.flat = append(v.flat, uploadRough(&x.Flat[i], nil))
	}
	for i := range x.Rock {
		v.rock = append(v.rock, uploadRough(&x.Rock[i], nil))
	}
	return v
}

// place is where the shard is t seconds after the planet broke, planet-local. It leaves
// fast and slows down, but never quite stands still.
func (v *shardView) place(t float64) affine {
	t = math.Max(t, 0)
	d := v.far * (1 - math.Exp(-t/3.2) + 0.12*t/(t+90))
	turn := v.spin * (5*(1-math.Exp(-t/5)) + 0.16*t)
	return translate(v.out.Scale(d)).then(rotateAbout(v.at, v.axis, math.Mod(turn, 2*math.Pi)))
}

func (b *brokenBody) unload() {
	for i := range b.shards {
		for _, l := range [][]lookMesh{b.shards[i].top, b.shards[i].flat, b.shards[i].rock} {
			for k := range l {
				l[k].unload()
			}
		}
	}
	for _, l := range [][]lookMesh{b.cracks, b.grit} {
		for k := range l {
			l[k].unload()
		}
	}
	b.shards, b.cracks, b.grit = nil, nil, nil
}

// stones is the grit: a few hundred stones, each with its way out in its tangent.
func stones(radius float64, kind int32) (lookgen.Rough, []float32) {
	var r lookgen.Rough
	var tan []float32
	shape := lookgen.Rock(5, lookgen.LOD2)
	for i := range int32(260) {
		h := func(k int32) float64 { return lookgen.Hash3(i, kind, k) }
		d := mathx.V3(h(1)-0.5, h(2)-0.5, h(3)-0.5).Norm()
		size := radius * (0.006 + 0.03*h(4)*h(4)*h(4))
		way := d.Scale(0.35 + 1.5*h(5)*h(5))
		grey := uint8(60 + 60*h(6))
		base := uint16(len(r.Pos) / 3)
		for _, v := range shape.V {
			r.Pos = append(r.Pos, float32(v.P.X*size), float32(v.P.Y*size), float32(v.P.Z*size))
			r.Nrm = append(r.Nrm, float32(v.N.X), float32(v.N.Y), float32(v.N.Z))
			r.Col = append(r.Col, grey, uint8(float64(grey)*0.9), uint8(float64(grey)*0.82), 255)
			r.UV = append(r.UV, float32(0.12+0.5*h(7)), 0)
			tan = append(tan, float32(way.X), float32(way.Y), float32(way.Z), float32(0.3+1.4*h(8)))
		}
		for _, x := range shape.I {
			r.Idx = append(r.Idx, base+uint16(x))
		}
	}
	return r, tan
}

// sinceBreak is how many seconds ago b broke in this frame; less than 0: it is yet to.
func (a *App) sinceBreak(b *brokenBody, alpha float64) float64 {
	return (float64(a.curr.Tick) - 1 + alpha - float64(b.ends)) * a.tickTime()
}

// drawRubble draws the planets that are breaking or have broken, among the solid things.
func (a *App) drawRubble(alpha float64) {
	if a.rough == nil {
		return
	}
	s := a.rough
	for _, b := range a.broken {
		if t := a.sinceBreak(b, alpha); b.ends != 0 && t >= 0 {
			a.within(b.id, alpha, func() { a.drawRubbleOf(s, b, t, alpha) })
		}
	}
}

func (a *App) drawRubbleOf(s *roughShader, b *brokenBody, t, alpha float64) {
	cam, sun := mvec(a.camera3D().Position), a.sunAt()
	c := a.bodyPos(b.id, alpha)
	rl.DrawRenderBatchActive()
	s.set(s.mode, float32(roughRock))
	s.set(s.cool, float32(coolAt(t)))
	s.set(s.grain, float32(14/b.radius))
	for i := range b.shards {
		v := &b.shards[i]
		f := v.place(t)
		m := toMatrix(translate(c).then(f))
		// The shaders work in the shard's own frame, where its ground is still where it
		// was: so it looks the same as before, however it is turned.
		back := func(p mathx.Vec3) mathx.Vec3 {
			d := p.Sub(c).Sub(f.T)
			return mathx.V3(d.Dot(f.X), d.Dot(f.Y), d.Dot(f.Z))
		}
		s.set(s.sun, v3f(back(sun))...)
		s.draw(v.rock, m)
		s.draw(v.flat, m)
		if len(v.top) > 0 && a.lookOn() {
			a.look.drawShardTop(b, v.top, m, c, back(cam).Add(c), back(sun).Add(c))
		}
	}
	if t < 150 {
		if b.grit == nil {
			r, tan := stones(b.radius, int32(b.id))
			b.grit = []lookMesh{uploadRough(&r, tan)}
		}
		s.set(s.mode, float32(roughGrit))
		s.set(s.sun, v3f(sun.Sub(c))...)
		s.set(s.spread, float32(b.radius*(0.3+1.9*(1-math.Exp(-t/6))+0.012*t)))
		s.set(s.turned, float32(t))
		s.draw(b.grit, toMatrix(translate(c)))
	}
}

// coolAt is how far the rock has cooled t seconds after the end, 0..1.
func coolAt(t float64) float64 { return 0.93 * (1 - math.Exp(-t/22)) }

// drawBreaking draws the light of planets that are breaking: after everything solid.
func (a *App) drawBreaking(alpha float64) {
	if a.rough == nil {
		return
	}
	s := a.rough
	for _, b := range a.broken {
		t := a.sinceBreak(b, alpha)
		if b.ends != 0 && t >= -bombSeconds && t <= 60 {
			a.within(b.id, alpha, func() { a.drawBreakOf(s, b, t, alpha) })
		}
	}
}

func (a *App) drawBreakOf(s *roughShader, b *brokenBody, t, alpha float64) {
	c := a.bodyPos(b.id, alpha)
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	if t < 0 {
		open := 1 + t/bombSeconds
		s.set(s.mode, float32(roughCrack))
		s.set(s.site, v3f(b.site)...)
		s.set(s.open, float32(open))
		s.set(s.power, float32(0.7+0.9*open))
		s.set(s.grain, float32(40/b.radius))
		k := 1.001 // off the ground, for a camera that is far away
		s.draw(b.cracks, toMatrix(translate(c).then(scaleAffine(k, k, k, mathx.Vec3{}))))
	} else {
		a.drawBurst(b, c, t)
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	rl.EndBlendMode()
}

// drawBurst is the flash, the glow of the molten middle and the waves, t seconds after.
func (a *App) drawBurst(b *brokenBody, c mathx.Vec3, t float64) {
	s := a.rough
	cam := a.camera3D()
	front := mvec(cam.Position).Sub(c).Norm()
	side := mvec(cam.Up).Cross(front).Norm()
	up := front.Cross(side)
	disc := func(x, y, z mathx.Vec3, r float64) rl.Matrix {
		return toMatrix(affine{X: x.Scale(r), Y: y.Scale(r), Z: z, T: c})
	}
	R := b.radius
	s.set(s.mode, float32(roughGlow))
	if b.met && t < 20 { // where the two went into each other it is the hottest
		mid, hot := c, c.Add(b.site.Scale(0.8*R))
		c = hot
		s.set(s.light, 1, 0.72, 0.38)
		s.set(s.power, float32(2.2*math.Exp(-t/4)))
		s.draw([]lookMesh{s.quad}, disc(side, up, front, R*(1.3+2.4*(1-math.Exp(-t/1.5)))))
		c = mid
	}
	s.set(s.light, 1, 0.50, 0.17)
	s.set(s.power, float32(1.6*math.Exp(-t/9)))
	s.draw([]lookMesh{s.quad}, disc(side, up, front, R*(1.5+1.2*math.Exp(-t/2.5))))
	if t < 4 { // the flash, over everything
		rl.DrawRenderBatchActive()
		rl.DisableDepthTest()
		s.set(s.light, 1, 0.93, 0.80)
		s.set(s.power, float32(2.4*math.Exp(-t*3)))
		wide := 1.0
		if b.met {
			wide = 1.5
		}
		s.draw([]lookMesh{s.quad}, disc(side, up, front, wide*R*(2.2+3*math.Min(t*4, 1))))
		rl.EnableDepthTest()
	}
	s.set(s.mode, float32(roughRing))
	for i, w := range []struct{ tilt, start, speed, life float64 }{{0.25, 0, 2.6, 3.4}, {-0.5, 0.35, 1.7, 3.2}} {
		k := t - w.start
		if k < 0 || k > w.life {
			continue
		}
		n := b.site.AnyPerp().Norm().Add(b.site.Scale(w.tilt)).Norm()
		e := n.AnyPerp().Norm()
		s.set(s.light, 1, 0.66-0.2*float32(i), 0.36-0.16*float32(i))
		s.set(s.power, float32(1.5*math.Pow(1-k/w.life, 1.6)))
		s.draw([]lookMesh{s.quad}, disc(e, n.Cross(e), n, R*(0.7+w.speed*k*(1-0.09*k))))
	}
}

// drawShardTop draws the ground of a shard as drawGround does a planet's. camAt and sunAt
// are where the two are in the shard's own frame.
func (r *lookRenderer) drawShardTop(b *brokenBody, top []lookMesh, m rl.Matrix, center, camAt, sunAt mathx.Vec3) {
	g := &r.ground
	set := func(loc int32, v ...float32) {
		kind := rl.ShaderUniformFloat
		if len(v) == 3 {
			kind = rl.ShaderUniformVec3
		}
		rl.SetShaderValue(g.Shader, loc, v, rl.ShaderUniformDataType(kind))
	}
	set(g.planetPos, v3f(center)...)
	oldCam, oldSun := r.camAt, r.sunAt
	set(g.camPos, v3f(camAt)...)
	set(g.sunPos, v3f(sunAt)...)
	set(rl.GetShaderLocation(g.Shader, "seaLevel"), float32(b.sea))
	set(rl.GetShaderLocation(g.Shader, "style"), groundStyle(b.kind))
	for i := range top {
		for _, p := range top[i].parts {
			rl.DrawMesh(p, g.mat.Material, m)
			r.stats.draws++
		}
		r.stats.tris += top[i].tris
	}
	set(g.camPos, v3f(oldCam)...)
	set(g.sunPos, v3f(oldSun)...)
}

// groundVS is the ground's vertex shader: it takes the body's middle instead of the
// matrix, which for a shard also turns (drawShardTop).
var groundVS = strings.Replace(strings.Replace(lookGroundVS, "uniform mat4 matModel;", "uniform vec3 planetPos;", 1),
	"(matModel * vec4(vertexPosition, 1.0)).xyz", "vertexPosition + planetPos", 1)

// burstPuffs is the dust and fire of the break, for the detailed looks.
func (f *lookFX) burstPuffs(b *brokenBody) {
	defer f.as(rankNuke)()
	R := b.radius
	f.light(lamp{body: b.id, col: [3]float32{200, 130, 70}, reach: 6 * R, life: 4})
	for range f.count(110) {
		d := f.ball().Norm()
		f.add(puff{kind: fxFire, body: b.id, p: d.Scale(R * f.span(0.5, 0.95)), v: d.Scale(R * f.span(0.15, 0.6)), s0: R * 0.05, s1: R * f.span(0.12, 0.26), life: f.span(1.2, 3), age: -f.rnd() * 0.3, drag: 0.7, col: white3, a: 1})
	}
	for range f.count(120) {
		d := f.ball().Norm()
		f.add(puff{kind: fxSmoke, body: b.id, p: d.Scale(R * f.span(0.7, 1.02)), v: d.Scale(R * f.span(0.12, 0.42)), s0: R * 0.07, s1: R * f.span(0.2, 0.42), life: f.span(4, 9), age: -f.span(0.2, 1), drag: 0.45, col: colSmokeDark, a: 0.55})
	}
	for range f.count(160) {
		d := f.ball().Norm()
		f.add(puff{kind: fxSpark, body: b.id, p: d.Scale(R * 0.9), v: d.Scale(R * f.span(0.6, 1.6)), s0: R * 0.003, s1: R * 0.0008, life: f.span(1.5, 4), drag: 0.3, a: 1})
	}
}
