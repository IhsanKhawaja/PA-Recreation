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

// What a Drone Burner leaves (Snapshot.Fallouts, sim/fallout.go): a circle of ground that radiates,
// and a beam of light out of its middle that goes up through the sky. Whoever is inside of the
// line is hurt, so the line lies exactly where the circle ends, in every quality and whatever the
// effects are set to. Inside it is a clock: one piece of band for each second that is left, which
// go out one after the other.
//
// It is two draws each. The circle is a mesh made once, on the ground as it is drawn, whose
// shader knows how far from the middle it is. The beam is a hull around a line, and its shader works
// out how close to that line the eye looks. All of it follows from the snapshots alone, so it is right in
// a pause, a replay and for who comes in late. Dust, motes and light are lookFX's (fallouts).

const (
	falloutRings = 32   // of the mesh, from the middle to the line
	falloutSides = 200  // and around it
	falloutOver  = 4.0  // how far the line's glow reaches beyond it
	falloutVeil  = 58.0 // how high the veil over the line is

	beamCore = 5.0    // the radius of the beam's bright middle, once the explosion is over
	beamWide = 13.0   // and of what swirls around it
	beamHigh = 3400.0 // where it ends, far above whatever is in orbit
	beamHull = 4.0    // the hull around it, in beamWide
	// From afar it is never drawn smaller than this, in pixels.
	beamLeastPx, beamLeastHighPx = 2.2, 80.0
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

// front is how far the circle has opened, 0 to 1.
func (v *falloutView) front() float64 { return mathx.Clamp(v.t/max(v.opens, 1e-9), 0, 1) }

// beam is how wide and how bright the beam is, against what it is once the explosion is over. It gets
// thinner all the time, and is gone with the circle.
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
	floor   *falloutShader
	beam    *falloutShader
	hull    lookMesh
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

// drawFallouts draws the circles and then the beams. Call it after everything solid and everything that
// is see-through.
func (a *App) drawFallouts(alpha float64) {
	f := &a.fallout
	if len(f.on) == 0 || f.failed {
		return
	}
	if f.floor == nil {
		f.floor, f.beam = newFalloutShader(falloutVS, falloutFS, a.quality), newFalloutShader(beamVS, beamFS, a.quality)
		if f.floor == nil || f.beam == nil {
			f.failed = true
			return
		}
		h := beamHullOf(24)
		f.hull = uploadRough(&h, nil)
		f.circles = map[protocol.WaveID]lookMesh{}
	}
	c3 := a.camera3D()
	cam, front := mvec(c3.Position), mvec(c3.Target).Sub(mvec(c3.Position)).Norm()
	right := front.Cross(mvec(c3.Up)).Norm()
	over := right.Cross(front)
	tall := 2 * math.Tan(float64(c3.Fovy)*math.Pi/360) / float64(max(rl.GetScreenHeight(), 1)) // a pixel one unit away
	rl.DrawRenderBatchActive()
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
		s, mid := f.floor, a.bodyPos(v.body, alpha).Add(v.at)
		s.set("eye", v3f(cam.Sub(mid))...)
		s.set("up", v3f(v.at.Norm())...)
		s.set("reach", float32(v.radius))
		s.set("open", float32(v.front()))
		s.set("left", float32(v.left()))
		s.set("lasts", float32(v.lasts))
		s.set("clock", float32(f.clock))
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
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	rl.EndBlendMode()
}

// falloutCircle is the mesh of a circle around at whose line is radius away over the ground, and
// the veil that stands on it. Places are from at, along the body's axes. UV is how far out a place is, in
// radii, and how far around; the normal's x is 1 on the veil, and its y how high up that.
func falloutCircle(ground func(mathx.Vec3, *int32) (mathx.Vec3, mathx.Vec3, bool), at mathx.Vec3, radius float64) lookgen.Rough {
	var r lookgen.Rough
	up, far := at.Norm(), at.Len()
	side := up.AnyPerp().Norm()
	across := up.Cross(side)
	hint := int32(-1)
	vertex := func(p mathx.Vec3, u, v, veil, h float64) {
		p = p.Sub(at)
		r.Pos = append(r.Pos, float32(p.X), float32(p.Y), float32(p.Z))
		r.UV = append(r.UV, float32(u), float32(v))
		r.Nrm = append(r.Nrm, float32(veil), float32(h), 0)
		r.Col = append(r.Col, 255, 255, 255, 255)
	}
	place := func(u float64, j int) mathx.Vec3 {
		s, c := math.Sincos(2 * math.Pi * float64(j%falloutSides) / falloutSides)
		a := u * radius / far
		n := up.Scale(math.Cos(a)).Add(side.Scale(c).Add(across.Scale(s)).Scale(math.Sin(a)))
		if p, _, ok := ground(n, &hint); ok {
			return p
		}
		return n.Scale(far)
	}
	row := func(k, j int) uint16 { return uint16(k*(falloutSides+1) + j) }
	strip := func(k int) {
		for j := range falloutSides {
			r.Idx = append(r.Idx, row(k, j), row(k+1, j), row(k+1, j+1), row(k, j), row(k+1, j+1), row(k, j+1))
		}
	}
	for k := range falloutRings + 2 {
		u := float64(k) / falloutRings
		if k > falloutRings {
			u = 1 + falloutOver/radius
		}
		for j := range falloutSides + 1 {
			vertex(place(u, j), u, float64(j)/falloutSides, 0, 0)
		}
		if k <= falloutRings {
			strip(k)
		}
	}
	for k, h := range []float64{0, 0.35, 1} {
		for j := range falloutSides + 1 {
			p := place(1, j)
			vertex(p.Add(p.Norm().Scale(h*falloutVeil)), 1, float64(j)/falloutSides, 1, h)
		}
		if k < 2 {
			strip(falloutRings + 2 + k)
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
in vec3 vertexNormal;
uniform mat4 mvp;
uniform vec3 eye;
uniform vec3 up;
out vec2 uv;
out vec2 veil;
out float facing;
void main() {
    uv = vertexTexCoord;
    vec3 look = eye - vertexPosition, out1 = vertexPosition - up * dot(vertexPosition, up);
    look -= up * dot(look, up);
    facing = abs(dot(look, out1)) / max(length(look) * length(out1), 1e-4);
    veil = vertexNormal.xy;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
    vec3 to = eye - vertexPosition; // test its depth from in front, or dips in the ground cut it
    float far = max(length(to), 1e-3);
    vec4 q = mvp * vec4(vertexPosition + to * min((1.6 + 0.006 * far) / far, 0.5), 1.0);
    gl_Position.z = q.z / q.w * gl_Position.w;
}
`

const falloutFS = `#version 330
in vec2 uv;
in vec2 veil;
in float facing;
uniform float reach;
uniform float open;
uniform float left;
uniform float lasts;
uniform float clock;
out vec4 finalColor;
NOISE
float ridge(vec2 p) { float n = 1.0 - abs(2.0 * noise(p) - 1.0); n *= n; n *= n; return n * n; }
void main() {
    float around = uv.y * 6.2831853, power = left / lasts, last = smoothstep(0.0, 0.25, left);
    vec3 emit;
    float a = 0.0;
    if (veil.x > 0.5) { // light that stands on the line
        float h = veil.y, s = uv.y * 6.2831853 * reach;
        float n = noise(vec2(s * 0.34, h * 1.6 - clock * 0.7)) * 0.5 + noise(vec2(s * 0.09, h * 3.0 - clock * 1.1)) * 0.5;
        float f = (1.0 - h) * (1.0 - h);
        emit = vec3(0.05, 0.30, 1.0) * f * (0.10 + 0.75 * n * n + 0.35 * exp(-h * 14.0)) * (0.35 + 0.65 * power) * smoothstep(0.75, 1.0, open) * last;
        emit *= smoothstep(0.02, 0.45, facing); // no hard end where it curves away
    } else {
        float d = uv.x * reach, e = reach - d, px = max(fwidth(d), 1e-3);
        // The line: its outer edge is where the circle ends.
        float w = max(1.5, 2.0 * px);
        float line = clamp((0.5 * w - abs(e - 0.5 * w)) / px + 0.5, 0.0, 1.0);
        float shade = exp(-abs(e - 1.5 * w) / (1.6 * w)) * smoothstep(-4.0, -1.0, e);
        // The clock.
        float from = 2.4 * w, band = max(2.6, 2.6 * px), sec = uv.y * lasts;
        float gap = min(fract(sec), 1.0 - fract(sec)) / lasts * 6.2831853 * reach;
        float piece = clamp((0.5 * band - abs(e - from - 0.5 * band)) / px + 0.5, 0.0, 1.0) * smoothstep(1.2, 2.0 + px, gap) * step(1.0, open);
        float lit = step(sec, left);
        // The ground inside.
        vec2 q = d * vec2(cos(around), sin(around));
        float m = smoothstep(open * reach + 1.0, open * reach - 9.0, d);
        vec2 bent = q * 0.040 + 2.1 * vec2(noise(q * 0.021 + clock * 0.13), noise(q * 0.021 + 17.0 - clock * 0.11));
        float vein = ridge(bent + clock * 0.03) + 0.55 * ridge(bent * 2.7 - clock * 0.05 + 9.0);
        float mist = noise(q * 0.016 - clock * 0.16) * 0.6 + noise(q * 0.05 + clock * 0.21) * 0.4;
        float beat = fract(clock * 0.5), ring = exp(-pow((d - beat * reach) / 7.0, 2.0)) * (1.0 - beat);
        float live = (0.48 + 0.52 * power) * (0.88 + 0.12 * sin(clock * 6.2831853));
        float edge = smoothstep(70.0, 0.0, e);
        emit = vec3(0.02, 0.15, 0.80) * (0.16 + 0.34 * mist * mist + 0.30 * edge * edge) + vec3(0.08, 0.46, 1.25) * vein * (0.30 + 0.60 * mist) + vec3(0.05, 0.35, 1.0) * ring * 0.34;
        emit += vec3(0.45, 0.80, 1.5) * exp(-d / 13.0) * 1.3;
        emit *= live * m * last;
        a = m * last * (0.30 + 0.14 * edge);
        a = max(a, shade * 0.72 * last);
        emit *= 1.0 - 0.8 * shade;
        float front = exp(-abs(d - open * reach) / 4.0) * step(open, 0.999);
        emit += vec3(0.35, 0.75, 1.5) * front * 1.2;
        emit = mix(emit, vec3(0.30, 0.80, 1.35), line * (open < 1.0 ? 0.6 : 1.0) * last);
        emit = mix(emit, lit > 0.5 ? vec3(0.62, 0.92, 1.15) : vec3(0.02, 0.10, 0.34), piece * last * (lit > 0.5 ? 0.95 : 0.6));
        a = max(a, max(line, piece * (lit > 0.5 ? 1.0 : 0.7)) * last);
        emit += vec3(0.04, 0.25, 0.9) * exp(-abs(e) / (2.2 + 1.5 * px)) * step(e, 0.0) * 0.6 * last * smoothstep(-4.0, -3.0, e);
    }
    finalColor = vec4(OUT, a);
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

// falloutShader is one of the two, with its numbers by name.
type falloutShader struct {
	rl.Shader
	mat  borrowedMaterial
	locs map[string]int32
}

func newFalloutShader(vs, fs string, q Quality) *falloutShader {
	out := "min(emit, vec3(1.0))"
	if fs == beamFS {
		out = "1.0 - exp(-sum * 0.85)"
	}
	white, cover := "1.0", "0.0"
	if q == QualityHigh { // light, for the film curve and the glow to work on
		out = strings.NewReplacer("min(emit, vec3(1.0))", "(emit * emit * 0.55 + emit * 0.40) * vec3(0.35, 0.72, 1.15)", "1.0 - exp(-sum * 0.85)", "sum * vec3(0.10, 0.27, 0.62)").Replace(out)
		white, cover = "0.35", "clamp((c * 0.9 + skin * 0.35) * min(power, 1.0) * up, 0.0, 0.9)" // against a bright sky it would only be white
	}
	sh := rl.LoadShaderFromMemory(vs, strings.NewReplacer("NOISE", falloutNoise, "OUT", out, "WHITE", white, "COVER", cover).Replace(fs))
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return nil
	}
	return &falloutShader{Shader: sh, mat: newBorrowedMaterial(sh), locs: map[string]int32{}}
}

func (s *falloutShader) set(name string, v ...float32) {
	loc, ok := s.locs[name]
	if !ok {
		loc = rl.GetShaderLocation(s.Shader, name)
		s.locs[name] = loc
	}
	kind := rl.ShaderUniformFloat
	if len(v) == 3 {
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(s.Shader, loc, v, rl.ShaderUniformDataType(kind))
}

// unload frees what they have on the graphics card.
func (f *falloutFX) unload() {
	for _, s := range []*falloutShader{f.floor, f.beam} {
		if s != nil {
			s.mat.unload()
			rl.UnloadShader(s.Shader)
		}
	}
	if f.beam != nil && f.floor != nil {
		f.hull.unload()
	}
	for _, m := range f.circles {
		m.unload()
	}
	f.floor, f.beam, f.circles, f.failed = nil, nil, nil, false
}

// ---------------------------------------------------------------- around it

// cold reports whether what blew up leaves fallout: then its fire burns blue.
func (a *App) cold(def protocol.DefID) bool { return a.catalog[def].FalloutRadius > 0 }

// fallouts is what they stir up: the light that the beam throws on everything around, motes that it draws up, and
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
		flicker := 0.93 + 0.07*math.Sin(a.fallout.clock*19+float64(v.id)) + 0.05*math.Sin(a.fallout.clock*47)
		k := float32(7 * math.Min(power, 2.2) * flicker)
		f.light(lamp{body: v.body, p: up.Scale(floor + 34), col: [3]float32{k * 0.22, k * 0.52, k}, reach: 1.25 * v.radius, life: burnLife})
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
