package client

import (
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a Drone Burner leaves (Snapshot.Fallouts, sim/fallout.go): "a mini blue sun, not radiation on the ground but
// blinding light constant emitting in a sphere from detonation point", and a beam of light out of it that goes up
// through the sky. Whoever is in the sphere is hurt, so its skin lies exactly where it ends, and so does the line where
// it cuts the ground, in every quality and whatever the effects are set to. The line is a clock too: it is
// bright for as much of its round as there is time left.
//
// Each is four draws: the line, a mesh made once; the light in the air, a ball the size of the sphere whose shader adds up
// what shines along the way the eye looks; the sun in the middle of it; and the beam, a hull around a line,
// whose shader works out how close to that line the eye looks. On High a fifth casts shadows away from it. It lights
// the land, the sea and the units as a lamp of lookFX's (fallouts), and nothing of it flickers. All of it follows from the snapshots
// alone, so it is right in a pause, a replay and for who comes in late.

const (
	falloutRows  = 8    // of the line's mesh, across
	falloutSides = 200  // and around it
	falloutEdge  = 11.0 // how far it reaches in from the line
	falloutOver  = 4.0  // and out

	sunSize  = 19.0 // the radius of the sun itself
	sunHigh  = 17.0 // its middle over the ground
	sunSoft  = 42.0 // as if its light came from a ball of this size
	sunReach = 2.3  // how far it lights things, in the sphere's radii

	beamCore = 5.0    // the radius of the beam's bright middle, once the explosion is over
	beamWide = 13.0   // and of what swirls around it
	beamHigh = 3400.0 // where it ends, far above whatever is in orbit
	beamHull = 4.0    // the hull around it, in beamWide
	// From afar they are never drawn smaller than this, in pixels.
	beamLeastPx, beamLeastHighPx, sunLeastPx = 2.2, 80.0, 4.0
)

var colBurner = [3]float32{0.30, 0.62, 1.0}

// falloutView is one of them in this frame.
type falloutView struct {
	id     protocol.WaveID
	body   protocol.BodyID
	at     mathx.Vec3 // planet-local
	radius float64
	t      float64 // seconds since the explosion
	opens  float64 // seconds until it is open
	lasts  float64 // seconds from then on
}

func (v *falloutView) left() float64 { return mathx.Clamp(v.opens+v.lasts-v.t, 0, v.lasts) }

// share is how much of its time is left, 1 to 0.
func (v *falloutView) share() float64 { return v.left() / max(v.lasts, 1e-9) }

// shine is how bright the sun is, 0 to 1: the same all the time, until it goes out in its last second.
func (v *falloutView) shine() float64 { return smoothstep(0, 0.25, v.t) * smoothstep(0, 1, v.left()) }

// front is how far the sphere has opened, 0 to 1.
func (v *falloutView) front() float64 { return mathx.Clamp(v.t/max(v.opens, 1e-9), 0, 1) }

// beam is how wide and how bright the beam is, against what it is once the explosion is over. It gets
// thinner all the time, and is gone with the sun.
func (v *falloutView) beam() (wide, power float64) {
	rise := smoothstep(0, 0.15, v.t)
	end := smoothstep(0, 0.6, v.left())
	wide = (0.35 + 0.65*v.share() + 1.7*math.Exp(-1.5*v.t)) * (0.15 + 0.85*end)
	power = (0.55 + 0.45*v.share() + 2.2*math.Exp(-2.2*v.t)) * rise * end
	return wide, power
}

// falloutViews is s's fallouts at alpha between the last snapshot and s, whose ticks take tick seconds.
func falloutViews(s *protocol.Snapshot, alpha, tick float64, out []falloutView) []falloutView {
	for i := range s.Fallouts {
		f := &s.Fallouts[i]
		if f.Age >= f.Ends {
			continue
		}
		out = append(out, falloutView{id: f.ID, body: f.Body, at: f.Pos, radius: f.Radius, t: max(float64(f.Age)-1+alpha, 0) * tick,
			opens: float64(f.Opens) * tick, lasts: float64(f.Ends-f.Opens) * tick})
	}
	return out
}

// falloutFX draws them.
type falloutFX struct {
	on      []falloutView
	clock   float64
	line    *falloutShader
	air     *falloutShader
	sun     *falloutShader
	beam    *falloutShader
	shade   *falloutShader // the shadows, on High only
	hull    lookMesh
	ball    lookMesh
	failed  bool
	circles map[protocol.WaveID]lookMesh
	sound   engineSound // enginesound.go
}

// stepFallouts finds out what there is in this frame, which took frame seconds. Call it once a frame, before
// anything is drawn.
func (a *App) stepFallouts(alpha, frame float64) {
	f := &a.fallout
	f.on = falloutViews(&a.curr, alpha, a.tickTime(), f.on[:0])
	if a.skips("fallout") {
		f.on = f.on[:0]
	}
	f.clock = math.Mod((float64(a.curr.Tick)-1+alpha)*a.tickTime(), 3600)
	for id, m := range f.circles {
		if !slices.ContainsFunc(f.on, func(v falloutView) bool { return v.id == id }) {
			m.unload()
			delete(f.circles, id)
		}
	}
	a.soundFallouts(alpha, frame)
}

// drawFallouts draws them. Call it after everything solid and everything that is see-through.
func (a *App) drawFallouts(alpha float64) {
	f := &a.fallout
	if len(f.on) == 0 || f.failed {
		return
	}
	if f.line == nil && !f.load(a.quality) {
		return
	}
	c3 := a.camera3D()
	cam, front := mvec(c3.Position), mvec(c3.Target).Sub(mvec(c3.Position)).Norm()
	right := front.Cross(mvec(c3.Up)).Norm()
	over := right.Cross(front)
	tall := 2 * math.Tan(float64(c3.Fovy)*math.Pi/360) / float64(max(rl.GetScreenHeight(), 1)) // a pixel one unit away
	rl.DrawRenderBatchActive()
	if a.quality == QualityHigh {
		a.look.post.seeDepth()
	}
	if f.shade != nil && effects.on(effContact) && effects.on(effLights) {
		rl.BeginBlendMode(rl.BlendAlphaPremultiply)
		rl.DisableDepthMask()
		rl.DisableDepthTest()
		for i := range f.on {
			v := &f.on[i]
			if v.body != a.focus || v.shine() <= 0 {
				continue
			}
			s, mid := f.shade, a.bodyPos(v.body, alpha).Add(v.at)
			s.set("sun", v3f(v.at.Norm().Scale(sunHigh))...)
			s.set("shine", float32(v.shine()*v.front()))
			f.drawBall(s, mid, sunReach*v.radius, cam, front)
		}
		rl.EnableDepthTest()
	}
	rl.BeginBlendMode(rl.BlendAlphaPremultiply)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	for i := range f.on {
		v := &f.on[i]
		pm := a.meshOf(v.body)
		if pm == nil {
			continue
		}
		mesh, ok := f.circles[v.id]
		if !ok {
			r := falloutCircle(pm.surfaceNear, v.at, v.radius)
			mesh = uploadRough(&r, nil)
			f.circles[v.id] = mesh
		}
		s, mid := f.line, a.bodyPos(v.body, alpha).Add(v.at)
		s.set("eye", v3f(cam.Sub(mid))...)
		s.set("reach", float32(v.radius))
		s.set("open", float32(v.front()))
		s.set("left", float32(v.left()))
		s.set("lasts", float32(v.lasts))
		rl.DrawMesh(mesh.parts[0], s.mat.Material, toMatrix(affine{X: mathx.V3(1, 0, 0), Y: mathx.V3(0, 1, 0), Z: mathx.V3(0, 0, 1), T: mid}))
	}
	rl.EnableBackfaceCulling()
	for i := range f.on {
		v := &f.on[i]
		center := a.bodyPos(v.body, alpha)
		foot, up := center.Add(v.at), v.at.Norm()
		wide, power := v.beam()
		d := foot.Sub(cam)
		pixel := tall * d.Len()
		core, sheath := beamCore*wide, beamWide*wide
		if least := beamLeastPx * pixel; core < least {
			core, sheath = least, max(sheath, 2*least)
		}
		high := max(beamHigh, beamLeastHighPx*pixel)
		hull := beamHull * sheath
		x, y, z := unitFrame(up, up.AnyPerp())
		rel := cam.Sub(foot)
		eye := mathx.V3(rel.Dot(x), rel.Dot(y), rel.Dot(z))
		off := math.Hypot(eye.X, eye.Z)
		near := 0.0                      // how far from the eye it begins
		if eye.Y > -10 && eye.Y < high { // from inside of it it would be all that one sees
			power *= 0.3 + 0.7*smoothstep(1.2*sheath, 7*sheath, off)
			near = 0.8 * max(eye.Y, 0) * (1 - smoothstep(0.8*hull, 1.6*hull, off))
		}
		s := f.beam
		s.set("near", float32(near))
		s.set("eye", v3f(eye)...)
		s.set("core", float32(core))
		s.set("wide", float32(sheath))
		s.set("high", float32(high))
		s.set("hull", float32(hull))
		s.set("power", float32(power))
		s.set("clock", float32(f.clock))
		inside := off < 1.1*hull+2 && eye.Y > -10 && eye.Y < high+10
		if inside {
			rl.DisableDepthTest()
			rl.SetCullFace(0) // the far side instead: the near one is behind the camera
		}
		rl.DrawMesh(f.hull.parts[0], s.mat.Material, toMatrix(affine{X: x.Scale(hull), Y: y.Scale(high), Z: z.Scale(hull), T: foot}))
		if inside {
			rl.SetCullFace(1)
			rl.EnableDepthTest()
		}
		if g := a.rough; g != nil && !hiddenByBody(cam, foot.Add(up.Scale(20)), center, a.bodyRadius(v.body)) { // what shines in the air and in the eye
			near := 75 * wide
			size := max(near, 11*pixel)
			rl.BeginBlendMode(rl.BlendAdditive)
			g.set(g.mode, float32(roughGlow))
			g.set(g.light, 0.30, 0.55, 1)
			g.set(g.power, float32(0.30*power*(1-0.7*math.Abs(d.Norm().Dot(up)))*mathx.Clamp(size/near, 1, 3)))
			rl.DisableDepthTest()
			g.draw([]lookMesh{g.quad}, toMatrix(affine{X: right.Scale(size), Y: over.Scale(size), Z: front.Neg(), T: foot.Add(up.Scale(12))}))
			rl.EnableDepthTest()
			rl.BeginBlendMode(rl.BlendAlphaPremultiply)
		}
	}
	for i := range f.on { // the sun, and its light in the air
		v := &f.on[i]
		shine, up := v.shine(), v.at.Norm()
		if shine <= 0 {
			continue
		}
		mid := a.bodyPos(v.body, alpha).Add(v.at)
		sun := mid.Add(up.Scale(sunHigh))
		swell := 1 + 0.9*math.Exp(-2*v.t)
		size := max(sunSize*swell*(0.3+0.7*shine), sunLeastPx*tall*sun.Dist(cam))
		s := f.sun
		s.set("eye", v3f(cam.Sub(sun).Scale(1/size))...)
		s.set("clock", float32(f.clock))
		s.set("shine", float32(shine))
		f.drawBall(s, sun, size, cam, front)
		s = f.air
		s.set("sun", v3f(up.Scale(sunHigh))...)
		s.set("middle", v3f(v.at.Neg())...)
		s.set("right", v3f(right)...)
		s.set("over", v3f(over)...)
		s.set("clock", float32(f.clock))
		s.set("shine", float32(shine))
		s.set("size", float32(size))
		f.drawBall(s, mid, v.radius*max(v.front(), 0.05), cam, front)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	rl.EndBlendMode()
}

// load makes what they are drawn with.
func (f *falloutFX) load(q Quality) bool {
	f.line, f.beam = newFalloutShader(falloutVS, falloutFS, q), newFalloutShader(beamVS, beamFS, q)
	f.air, f.sun = newFalloutShader(ballVS, airFS, q), newFalloutShader(ballVS, sunFS, q)
	if f.line == nil || f.beam == nil || f.air == nil || f.sun == nil {
		f.failed = true
		return false
	}
	if q == QualityHigh {
		f.shade = newFalloutShader(ballVS, shadeFS, q) // without it there are no shadows
	}
	h, b := beamHullOf(24), falloutBall(24, 48)
	f.hull, f.ball = uploadRough(&h, nil), uploadRough(&b, nil)
	f.circles = map[protocol.WaveID]lookMesh{}
	return true
}

// drawBall draws the ball of this size around mid with s: what of it faces cam, or from inside of it its far side.
func (f *falloutFX) drawBall(s *falloutShader, mid mathx.Vec3, size float64, cam, front mathx.Vec3) {
	s.set("at", v3f(cam.Sub(mid))...)
	s.set("front", v3f(front)...)
	s.set("reach", float32(size))
	s.set("lens", float32(rl.GetCullDistanceNear()), float32(rl.GetCullDistanceFar()))
	inside := cam.Dist(mid) < 1.06*size+2
	if inside {
		rl.DisableDepthTest()
		rl.SetCullFace(0)
	}
	rl.DrawMesh(f.ball.parts[0], s.mat.Material, toMatrix(affine{X: mathx.V3(size, 0, 0), Y: mathx.V3(0, size, 0), Z: mathx.V3(0, 0, size), T: mid}))
	if inside {
		rl.SetCullFace(1)
		rl.EnableDepthTest()
	}
}

// falloutCircle is the mesh of the line where a sphere around at cuts the ground, and of a band along it. Places are
// from at, along the body's axes. UV is how far from at a place is, in radii, and how far around.
func falloutCircle(ground func(mathx.Vec3, *int32) (mathx.Vec3, mathx.Vec3, bool), at mathx.Vec3, radius float64) lookgen.Rough {
	var r lookgen.Rough
	up, far := at.Norm(), at.Len()
	side := up.AnyPerp().Norm()
	across := up.Cross(side)
	hint := int32(-1)
	place := func(d float64, j int) mathx.Vec3 { // d over the ground
		s, c := math.Sincos(2 * math.Pi * float64(j%falloutSides) / falloutSides)
		a := d / far
		n := up.Scale(math.Cos(a)).Add(side.Scale(c).Add(across.Scale(s)).Scale(math.Sin(a)))
		if p, _, ok := ground(n, &hint); ok {
			return p
		}
		return n.Scale(far)
	}
	for j := range falloutSides + 1 {
		in, out := 0.5*radius, 1.1*radius // the last place the ground is in the sphere, or as good as
		for range 14 {
			if d := (in + out) / 2; place(d, j).Dist(at) < radius {
				in = d
			} else {
				out = d
			}
		}
		for k := range falloutRows + 1 {
			p := place(in-falloutEdge+(falloutEdge+falloutOver)*float64(k)/falloutRows, j)
			d := p.Sub(at)
			r.Pos = append(r.Pos, float32(d.X), float32(d.Y), float32(d.Z))
			r.UV = append(r.UV, float32(d.Len()/radius), float32(j)/falloutSides)
			r.Nrm = append(r.Nrm, 0, 1, 0)
			r.Col = append(r.Col, 255, 255, 255, 255)
		}
	}
	const w = falloutRows + 1
	for j := range uint16(falloutSides) {
		for k := range uint16(falloutRows) {
			i := j*w + k
			r.Idx = append(r.Idx, i, i+1, i+w+1, i, i+w+1, i+w)
		}
	}
	return r
}

// falloutBall is a ball with a radius of a little over 1, so that none of its sides cuts into a round one.
func falloutBall(rows, sides int) lookgen.Rough {
	var r lookgen.Rough
	out := 1 / (math.Cos(math.Pi/float64(sides)) * math.Cos(math.Pi/float64(2*rows)))
	for k := range rows + 1 {
		y, q := math.Sincos(math.Pi * (float64(k)/float64(rows) - 0.5))
		for i := range sides + 1 {
			s, c := math.Sincos(2 * math.Pi * float64(i%sides) / float64(sides))
			r.Pos = append(r.Pos, float32(out*q*s), float32(out*y), float32(out*q*c))
			r.Nrm = append(r.Nrm, 0, 1, 0)
			r.UV = append(r.UV, 0, 0)
			r.Col = append(r.Col, 255, 255, 255, 255)
		}
	}
	w := sides + 1
	for k := range rows {
		for i := range sides {
			a := k*w + i
			for _, n := range [6]int{a, a + 1, a + w + 1, a, a + w + 1, a + w} {
				r.Idx = append(r.Idx, uint16(n))
			}
		}
	}
	return r
}

// beamHullOf is a closed tube around the y axis with a radius of 1, from a little under the
// ground to 1.
func beamHullOf(n int) lookgen.Rough {
	var r lookgen.Rough
	out := 1 / math.Cos(math.Pi/float64(n))
	vertex := func(x, y, z float64) uint16 {
		r.Pos = append(r.Pos, float32(x), float32(y), float32(z))
		r.Nrm = append(r.Nrm, 0, 1, 0)
		r.UV = append(r.UV, 0, 0)
		r.Col = append(r.Col, 255, 255, 255, 255)
		return uint16(len(r.Pos)/3 - 1)
	}
	for _, y := range []float64{-0.002, 1} {
		for i := range n {
			s, c := math.Sincos(2 * math.Pi * float64(i) / float64(n))
			vertex(out*s, y, out*c)
		}
	}
	low, high := vertex(0, -0.002, 0), vertex(0, 1, 0)
	at := func(k, i int) uint16 { return uint16(k*n + i%n) }
	for i := range n {
		r.Idx = append(r.Idx, at(0, i), at(0, i+1), at(1, i+1), at(0, i), at(1, i+1), at(1, i), low, at(0, i+1), at(0, i), high, at(1, i), at(1, i+1))
	}
	return r
}

const falloutNoise = `
float hash(vec2 p) { vec3 q = fract(vec3(p.xyx) * 0.1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
float noise(vec2 p) {
    vec2 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(hash(i), hash(i + vec2(1, 0)), f.x), mix(hash(i + vec2(0, 1)), hash(i + vec2(1, 1)), f.x), f.y);
}
`

const falloutVS = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
uniform mat4 mvp;
uniform vec3 eye;
out vec2 uv;
void main() {
    uv = vertexTexCoord;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
    vec3 to = eye - vertexPosition; // test its depth from in front, or dips in the ground cut it
    float far = max(length(to), 1e-3);
    vec4 q = mvp * vec4(vertexPosition + to * min((1.6 + 0.006 * far) / far, 0.5), 1.0);
    gl_Position.z = q.z / q.w * gl_Position.w;
}
`

// falloutFS is the line where the sphere cuts the ground.
const falloutFS = `#version 330
in vec2 uv;
uniform float reach;
uniform float open;
uniform float left;
uniform float lasts;
out vec4 finalColor;
void main() {
    float last = smoothstep(0.0, 0.25, left), e = (1.0 - uv.x) * reach, px = max(fwidth(e), 1e-3);
    // The line: its outer edge is where the sphere ends. It goes out behind the clock's hand.
    float w = max(1.7, 2.2 * px), lit = step(uv.y * lasts, left);
    float line = clamp((0.5 * w - abs(e - 0.5 * w)) / px + 0.5, 0.0, 1.0);
    float glow = exp(-abs(e - 0.5 * w) / (1.4 * w)) * smoothstep(-4.0, -1.5, e) * smoothstep(11.0, 7.0, e);
    vec3 emit = mix(vec3(0.06, 0.26, 0.70), vec3(0.62, 0.90, 1.15), lit) * line + vec3(0.04, 0.25, 0.90) * glow * (0.20 + 0.45 * lit);
    emit *= last * (0.35 + 0.65 * open);
    float a = max(line * 0.85, glow * 0.30) * last;
    finalColor = vec4(OUT, a);
}
`

// ballVS is for what is worked out along the way the eye looks, inside of a ball.
const ballVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
uniform float reach;
uniform vec3 at;   // the eye, from the middle of the ball
out vec3 dir;
void main() {
    dir = vertexPosition * reach - at;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

// airFS is the light in the air: as much of it as shines toward the eye between where it looks into the
// sphere and the ground. It is blinding near the sun, thin near the skin, and nothing outside.
const airFS = `#version 330
in vec3 dir;
uniform vec3 at;
uniform float reach;
uniform vec3 sun;    // its middle
uniform vec3 middle; // the body's
uniform vec3 right;
uniform vec3 over;
uniform vec3 front;
uniform vec2 lens;   // near, far
uniform float size;  // of the sun
uniform float shine;
uniform float clock;
uniform sampler2D depthTex;
out vec4 finalColor;
NOISE
void main() {
    vec3 d = normalize(dir);
    float b = dot(at, d), h2 = dot(at, at) - b * b, R2 = reach * reach;
    float h = sqrt(max(h2, 0.0)), px = max(fwidth(h), 1e-3), in1 = clamp((reach - h) / px + 0.5, 0.0, 1.0);
    if (in1 <= 0.0) discard;
    float half1 = sqrt(max(R2 - h2, 0.0)), t0 = max(-b - half1, 0.0), t1 = -b + half1;
    float whole = t1;
    DEPTH
    if (t1 <= t0) discard;
    // What a light that gets weaker with the square of the distance leaves along a line, less what it has at the skin.
    vec3 o = at - sun;
    float c = dot(o, d), s = sqrt(max(dot(o, o) - c * c, 0.0) + size * size * 0.55);
    float g = max((atan((t1 + c) / s) - atan((t0 + c) / s)) / s - (t1 - t0) / (R2 + size * size), 0.0);
    // Rays, which turn slowly, and light that runs outward: it never stops shining.
    vec3 q = o - d * c;
    float far = length(q);
    vec2 w = vec2(dot(q, right), dot(q, over)) / max(far, 1e-3);
    float ray = noise(w * 7.0 + clock * 0.13 + 20.0) * noise(w * 23.0 - clock * 0.21 + 50.0) * 2.0;
    float run = noise(vec2(far * 0.060 - clock * 1.9, 4.0 + 1.5 * w.x));
    g *= 1.0 + smoothstep(size, 3.0 * size, far) * (0.75 * ray - 0.32 + 0.35 * (run - 0.5));
    float skin = t1 < whole ? 0.0 : 1.0; // seen against the sky it has a rim
    float rim = pow(h / reach, 26.0) * 0.30 * (0.5 + 0.5 * skin) + pow(h / reach, 5.0) * 0.045;
    float veil = (t1 - t0) / (2.0 * reach) * 0.050;
    g *= shine; rim *= shine; veil *= shine;
    LIGHT
    finalColor *= in1;
}
`

// sunFS is the sun itself: white-hot, and blue around its edge.
const sunFS = `#version 330
in vec3 dir;
uniform vec3 eye;    // from its middle, in its radii
uniform float shine;
uniform float clock;
out vec4 finalColor;
NOISE
void main() {
    vec3 d = normalize(dir);
    float b = dot(eye, d), h2 = dot(eye, eye) - b * b, h = sqrt(max(h2, 0.0)), px = max(fwidth(h), 1e-4);
    float in1 = clamp((1.0 - h) / px + 0.5, 0.0, 1.0);
    if (in1 <= 0.0) discard;
    vec3 n = eye - d * (b + sqrt(max(1.0 - h2, 0.0)));
    float face = sqrt(max(1.0 - h2, 0.0));
    float boil = noise(n.xy * 4.0 + vec2(clock * 0.5, n.z * 3.0)) * 0.6 + noise(n.zx * 9.0 - vec2(clock * 0.7, n.y * 4.0)) * 0.4;
    float hot = clamp(face * 1.15 + 0.25 * boil, 0.0, 1.0);
    SUN
    finalColor = vec4(emit * in1, in1);
}
`

// shadeFS takes the sun's light away again where something stands between it and a place: it goes from there toward
// the sun and looks whether the picture's depth has anything in the way.
const shadeFS = `#version 330
in vec3 dir;
uniform vec3 at;
uniform vec3 front;
uniform vec2 lens;
uniform float reach;
uniform vec3 sun;
uniform float shine;
uniform mat4 mvp;
uniform sampler2D depthTex;
out vec4 finalColor;
float viewZ(float d) { float z = d * 2.0 - 1.0; return 2.0 * lens.x * lens.y / (lens.y + lens.x - z * (lens.y - lens.x)); }
void main() {
    vec2 uv = gl_FragCoord.xy / vec2(textureSize(depthTex, 0));
    float deep = textureLod(depthTex, uv, 0.0).r;
    if (deep >= 1.0) discard;
    vec3 d = normalize(dir);
    float z = viewZ(deep);
    vec3 p = at + d * (z / max(dot(d, front), 1e-3)), to = sun - p;
    float dd = dot(to, to), w = max(1.0 - dd / (reach * reach), 0.0), far = sqrt(dd);
    if (w <= 0.0 || far < 20.0) discard;
    vec3 n = normalize(cross(dFdx(p), dFdy(p)));
    if (dot(n, d) > 0.0) n = -n;
    to /= far;
    float E = 150.0 * w * w * 1764.0 / (1764.0 + dd) * smoothstep(-0.05, 0.20, dot(n, to)) * shine;
    float share = E / (E + 1.1), shade = 0.0;
    float go = min(far - 18.0, 95.0), jit = fract(52.9829189 * fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715))));
    vec3 from = p + n * (0.25 + 0.0015 * z);
    for (int i = 0; i < 26; i++) {
        float k = (float(i) + jit + 0.15) / 26.0, t = go * k * k;
        vec3 q = from + to * t;
        vec4 c = mvp * vec4(q / reach, 1.0);
        if (c.w <= 0.0) break;
        vec2 x = c.xy / c.w * 0.5 + 0.5;
        if (any(lessThan(x, vec2(0.0))) || any(greaterThan(x, vec2(1.0)))) break;
        float behind = dot(q - at, front) - viewZ(textureLod(depthTex, x, 0.0).r);
        if (behind > 0.10 + 0.0012 * z + 0.02 * t && behind < 9.0 + 0.10 * t) { shade = 1.0 - 0.75 * k; break; }
    }
    finalColor = vec4(0.0, 0.0, 0.0, 0.86 * shade * share);
}
`

const beamVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
uniform float hull;
uniform float high;
out vec3 at;
void main() {
    at = vertexPosition * vec3(hull, high, hull);
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const beamFS = `#version 330
in vec3 at;
uniform vec3 eye;
uniform float core;
uniform float wide;
uniform float high;
uniform float hull;
uniform float power;
uniform float clock;
uniform float near;
out vec4 finalColor;
NOISE
void main() {
    vec3 dir = normalize(at - eye);
    // Where the eye looks closest past the line in the middle, of what is over the ground.
    float A = dot(dir.xz, dir.xz), t = -dot(eye.xz, dir.xz) / max(A, 1e-7), lo = 0.0, hi = 1e7;
    if (abs(dir.y) > 1e-5) {
        float t0 = -eye.y / dir.y, t1 = (high - eye.y) / dir.y;
        lo = max(lo, min(t0, t1));
        hi = min(hi, max(t0, t1));
    }
    if (hi <= lo) discard;
    lo = min(max(lo, near), hi);
    vec3 p = eye + dir * clamp(t, lo, hi);
    float d = length(p.xz), q = d / wide, k = clamp(p.y / high, 0.0, 1.0);
    float s = clamp((p.x * dir.z - p.z * dir.x) / max(sqrt(A), 1e-4) / wide, -1.0, 1.0), turn = atan(dir.x, dir.z), phi = asin(s);
    float y = p.y / wide, rush = noise(vec2(y * 0.55 - clock * 9.0, 3.0)), slow = noise(vec2(y * 0.16 - clock * 2.3, 8.0));
    // Two strands wind around it, one on the near side and one seen through it.
    float one = 0.5 + 0.5 * sin(3.0 * (phi + turn) + y * 1.05 - clock * 7.0 + 2.0 * slow);
    float two = 0.5 + 0.5 * sin(3.0 * (3.14159 - phi + turn) + y * 1.05 - clock * 7.0 + 2.0 * slow);
    float skin = smoothstep(1.06, 0.90, q) * (0.35 + 0.65 * q * q);
    float c = exp(-d * d / (core * core * (0.75 + 0.5 * rush)));
    vec3 sum = (vec3(0.24, 0.80, 1.5) * c + vec3(WHITE) * c * c * c) * 2.6;
    sum += vec3(0.08, 0.38, 1.35) * skin * (0.18 + 1.15 * one * one * one + 0.55 * two * two * two) * 0.95;
    sum += vec3(0.05, 0.24, 1.0) * exp(-q * 1.5) * (0.55 + 0.45 * slow) * 0.75 * smoothstep(hull, 0.45 * hull, d);
    float up = 1.0 - k;
    sum *= up * sqrt(up) * (1.0 + 1.1 * exp(-p.y / (5.0 * wide))) * power;
    finalColor = vec4(OUT, COVER);
}
`

// falloutShader is one of them, with its numbers by name.
type falloutShader struct {
	rl.Shader
	mat  borrowedMaterial
	locs map[string]int32
}

// What the sources above leave open: where the ground is, and how light becomes color. Low knows the depth of nothing
// and takes the ground for round; and it draws display colors, where High draws light for the film curve and the
// glow to work on.
const (
	airDepthHigh = `float deep = textureLod(depthTex, gl_FragCoord.xy / vec2(textureSize(depthTex, 0)), 0.0).r, zz = deep * 2.0 - 1.0;
    if (deep < 1.0) t1 = min(t1, 2.0 * lens.x * lens.y / (lens.y + lens.x - zz * (lens.y - lens.x)) / max(dot(d, front), 1e-3));`
	airDepthLow = `vec3 m = at - middle; float mb = dot(m, d), mc = mb * mb - dot(m, m) + dot(middle, middle);
    if (mc > 0.0 && -mb - sqrt(mc) > 0.0) t1 = min(t1, -mb - sqrt(mc));`
	airLightHigh = `float G = g * 46.0;
    vec3 light = vec3(0.004, 0.085, 1.0) * G * 1.25 + vec3(0.004, 0.10, 0.34) * G * G * 0.20 / (1.0 + 0.10 * G) + vec3(0.02, 0.22, 1.0) * (rim + veil);
    finalColor = vec4(light, 1.0 - exp(-G * 0.75 - veil * 2.0));`
	airLightLow = `float G = g * 46.0;
    vec3 light = 1.0 - exp(-(vec3(0.05, 0.27, 1.0) * G * 0.75 + vec3(0.9) * G * G * 0.045 + vec3(0.06, 0.34, 1.0) * (rim * 1.5 + veil)));
    finalColor = vec4(light, 1.0 - exp(-G * 0.50 - veil));`
	sunLightHigh = `vec3 emit = mix(vec3(0.02, 0.5, 7.0), vec3(0.15, 1.3, 9.0), hot * hot) * (0.3 + 0.7 * shine);`
	sunLightLow  = `vec3 emit = mix(vec3(0.42, 0.74, 1.0), vec3(0.95, 0.98, 1.0), smoothstep(0.1, 0.7, hot));`
)

func newFalloutShader(vs, fs string, q Quality) *falloutShader {
	out, depth, light, sun := "min(emit, vec3(1.0))", airDepthLow, airLightLow, sunLightLow
	if fs == beamFS {
		out = "1.0 - exp(-sum * 0.85)"
	}
	white, cover := "1.0", "0.0"
	if q == QualityHigh {
		out = strings.NewReplacer("min(emit, vec3(1.0))", "(emit * emit * 0.55 + emit * 0.40) * vec3(0.35, 0.72, 1.15)", "1.0 - exp(-sum * 0.85)", "sum * vec3(0.10, 0.27, 0.62)").Replace(out)
		white, cover = "0.35", "clamp((c * 0.9 + skin * 0.35) * min(power, 1.0) * up, 0.0, 0.9)" // against a bright sky it would only be white
		depth, light, sun = airDepthHigh, airLightHigh, sunLightHigh
	}
	sh := rl.LoadShaderFromMemory(vs, strings.NewReplacer("NOISE", falloutNoise, "OUT", out, "WHITE", white, "COVER", cover, "DEPTH", depth, "LIGHT", light, "SUN", sun).Replace(fs))
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return nil
	}
	setSampler(sh, "depthTex", unitDepth)
	return &falloutShader{Shader: sh, mat: newBorrowedMaterial(sh), locs: map[string]int32{}}
}

func (s *falloutShader) set(name string, v ...float32) {
	loc, ok := s.locs[name]
	if !ok {
		loc = rl.GetShaderLocation(s.Shader, name)
		s.locs[name] = loc
	}
	kind := rl.ShaderUniformFloat
	switch len(v) {
	case 2:
		kind = rl.ShaderUniformVec2
	case 3:
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(s.Shader, loc, v, rl.ShaderUniformDataType(kind))
}

// unload frees what they have on the graphics card.
func (f *falloutFX) unload() {
	for _, s := range []*falloutShader{f.line, f.air, f.sun, f.beam, f.shade} {
		if s != nil {
			s.mat.unload()
			rl.UnloadShader(s.Shader)
		}
	}
	if f.circles != nil {
		f.hull.unload()
		f.ball.unload()
	}
	for _, m := range f.circles {
		m.unload()
	}
	f.line, f.air, f.sun, f.beam, f.shade, f.circles, f.failed = nil, nil, nil, nil, nil, nil, false
}

// ---------------------------------------------------------------- around it

// cold reports whether what blew up leaves fallout: then its fire burns blue.
func (a *App) cold(def protocol.DefID) bool { return a.catalog[def].FalloutRadius > 0 }

// fallouts is what they do around them: the light that falls on everything, motes that are drawn in, and
// a thin haze. Call it once a frame, after engineBurn, which clears the lights of the frame before.
func (f *lookFX) fallouts(a *App, alpha, dt float64) {
	defer f.as(rankBlast)()
	for i := range a.fallout.on {
		v := &a.fallout.on[i]
		if v.body != a.focus {
			continue
		}
		up, floor := v.at.Norm(), v.at.Len()
		_, power := v.beam()
		k := float32(260 * v.shine() * (1 + 0.5*max(power-1, 0)))
		f.light(lamp{body: v.body, p: up.Scale(floor + sunHigh + 4), col: [3]float32{k * 0.13, k * 0.44, k}, reach: sunReach * v.radius, soft: sunSoft, life: burnLife})
		if dt <= 0 || v.left() < 1 || a.bodyPos(v.body, alpha).Add(v.at).Dist(a.camView().Pos) > 1500 {
			continue
		}
		side := up.AnyPerp().Norm()
		spot := func(from, to float64) (n, out mathx.Vec3) { // somewhere between so many radii from the middle
			d := math.Sqrt(f.span(from*from, to*to)) * v.radius * v.front() / floor
			dir := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
			return up.Scale(math.Cos(d)).Add(dir.Scale(math.Sin(d))), dir
		}
		calm := 0.4 + 0.6*v.share()
		f.rank = rankMinor
		for range f.count(dt * 130 * calm) { // motes
			n, out := spot(0.05, 0.98)
			g, ok := a.ground(v.body, n)
			if !ok {
				break
			}
			f.add(puff{kind: fxGlow, body: v.body, p: n.Scale(g + f.span(0.5, 9)), v: n.Scale(f.span(4, 13)).Sub(out.Scale(f.span(1, 7))), s0: f.span(0.9, 1.9), s1: 0.3, life: f.span(1.2, 2.8), drag: 0.1, col: colBurner, a: 1.6})
		}
		if effects.on(effDust) {
			for range f.count(dt * 7 * calm) { // haze, lit from below
				n, out := spot(0.1, 0.9)
				g, ok := a.ground(v.body, n)
				if !ok {
					break
				}
				f.add(puff{kind: fxSmoke, body: v.body, p: n.Scale(g + 3), v: n.Scale(f.span(1, 4)).Sub(out.Scale(f.span(1, 4))), s0: 9, s1: f.span(18, 30), life: f.span(2.5, 4.5), drag: 0.2, col: [3]float32{0.34, 0.50, 0.80}, a: 0.13, floor: g})
			}
		}
		f.rank = rankBlast
		for range f.count(dt * 30 * calm) { // and what races up along the beam
			d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
			f.add(puff{kind: fxSpark, body: v.body, p: up.Scale(floor + f.span(1, 20)).Add(d.Scale(f.span(4, 16))), v: up.Scale(f.span(60, 150)), s0: 0.4, s1: 0.12, life: f.span(0.5, 1.4), drag: 0.1, col: colBurner, a: 0.9})
		}
	}
}

// soundFallouts keeps the roar of the beams going. Call it once a frame, which took frame seconds.
func (a *App) soundFallouts(alpha, frame float64) {
	want := 0.0
	cam := a.camView().Pos
	for i := range a.fallout.on {
		v := &a.fallout.on[i]
		if v.body != a.focus || a.frameDt <= 0 {
			continue
		}
		_, power := v.beam()
		d := a.bodyPos(v.body, alpha).Add(v.at).Dist(cam)
		want = max(want, math.Min(power, 1)*smoothstep(0, 1.2, v.left())*distanceGain(max(d-v.radius, 0), 1.2*a.bodyRadius(v.body)))
	}
	a.fallout.sound.run(a, want, 1.25, frame, func() chan []byte { return makeRumble(beamSlow, beamCut) })
}

// drawFalloutMap draws the circles on the small map.
func (d *mapDraw) fallouts() {
	for i := range d.fallout.on {
		v := &d.fallout.on[i]
		b, ok := findMiniBody(d.mini.bodies, v.body)
		if !ok || d.size(b) < 3 {
			continue
		}
		up := v.at.Norm()
		side := up.AnyPerp().Norm()
		across := up.Cross(side)
		s, c := math.Sincos(v.radius / v.at.Len())
		var run []rl.Vector2
		flush := func() {
			softLine(run, 2.2*d.s, rl.NewColor(90, 190, 255, 255), nil)
			run = run[:0]
		}
		for j := range 33 {
			ts, tc := math.Sincos(2 * math.Pi * float64(j) / 32)
			at, ok := d.e.spot(b, up.Scale(c).Add(side.Scale(tc).Add(across.Scale(ts)).Scale(s)))
			if !ok {
				flush()
				continue
			}
			run = append(run, d.at(at))
		}
		flush()
		if at, ok := d.e.spot(b, up); ok {
			softRing(d.at(at), 1.2*d.s, 2*d.s, rl.NewColor(210, 240, 255, 255))
		}
	}
}

// hadFallout reports whether s has the fallout with that ID.
func hadFallout(s *protocol.Snapshot, id protocol.WaveID) bool {
	return slices.ContainsFunc(s.Fallouts, func(f protocol.FalloutState) bool { return f.ID == id })
}
