package client

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The fire of Planet Engines, which burn for as long as the body they stand on is on its way
// into another one (BodyState.Ram). It is a column of light over ten times as high as the engine
// is wide, a volume that the shader walks through, so that it is right from every side: from the
// ground, from straight above, and from so far away that it is a bright point with a tail. How it
// burns follows from when the body was sent off; only going out is remembered here.

const (
	burnReach = 11.0 // how high the fire stands over the bell, in radii of the engine
	burnWide  = 1.7  // and how wide it is at the top
	burnDrop  = 1.6  // seconds that it takes to go out

	// From afar it is never drawn smaller than this, in pixels.
	burnLeastPx = 30.0
	burnStarPx  = 9.0
)

// burnPower is how an engine burns t seconds after it was lit: how hot, and how much of its height
// the fire has. It coughs, catches, and has its full height after about four seconds.
func burnPower(t float64) (heat, reach float64) {
	if t <= 0 {
		return 0, 0
	}
	cough := 0.35 * math.Exp(-square((t-0.35)/0.16))
	heat = math.Max(cough, smoothstep(0.7, 1.5, t))
	reach = 0.06*smoothstep(0.1, 0.4, t) + 0.94*smoothstep(0.75, 4, t)
	return heat, reach * (1 + 0.1*math.Exp(-square((t-3.4)/0.5)))
}

func square(x float64) float64 { return x * x }

// burning is an engine on fire in this frame.
type burning struct {
	id          protocol.EntityID
	body        protocol.BodyID
	local, up   mathx.Vec3 // where it stands, planet-local
	radius      float64
	heat, reach float64
	t           float64 // seconds since it was lit, 0 when it is going out
}

// burnFX is the fire of all engines.
type burnFX struct {
	shader *burnShader
	failed bool
	on     []burning
	sound  engineSound // enginesound.go
	clock  float64     // the match's, in seconds
}

// findBurning lists the engines that burn. Those that were burning in was and don't any more go
// out within burnDrop seconds.
func (a *App) findBurning(was []burning, alpha, dt float64) []burning {
	var out []burning
	moving := false
	for i := range a.curr.Bodies {
		moving = moving || a.curr.Bodies[i].Moving() && !a.curr.Bodies[i].Gone(a.curr.Tick)
	}
	if !moving && len(was) == 0 {
		return nil
	}
	for i := range a.curr.Units {
		u := &a.curr.Units[i]
		if u.Def != defs.PlanetEngine || u.Built < 1 || u.Body == 0 {
			continue
		}
		b, ok := findBody(a.curr, u.Body)
		if !ok || b.Gone(a.curr.Tick) {
			continue
		}
		e := burning{id: u.ID, body: u.Body, local: u.Pos, up: u.Pos.Norm(), radius: a.unitRadius(u.Def)}
		if b.Moving() && allied(u.Owner, b.Ram.By) {
			e.t = (float64(a.curr.Tick) - 1 + alpha - float64(b.Ram.Start)) * a.tickTime()
			e.heat, e.reach = burnPower(e.t)
		} else {
			for _, o := range was {
				if o.id == u.ID {
					e.heat, e.reach = o.heat-dt/burnDrop, o.reach*math.Exp(-dt*2.2)
				}
			}
		}
		if e.heat > 0 {
			out = append(out, e)
		}
	}
	return out
}

// stepBurn finds out what burns in this frame, which took frame seconds. Call it once a frame, before
// anything is drawn.
func (a *App) stepBurn(alpha, frame float64) {
	f := &a.burn
	f.clock = math.Mod((float64(a.curr.Tick)-1+alpha)*a.tickTime(), 3600)
	f.on = a.findBurning(f.on, alpha, a.frameDt)
	a.soundBurn(alpha, frame)
}

// drawEngineBurn draws the fire, in every quality and from every distance: two draws an engine.
// Call it after everything solid and everything that is see-through.
func (a *App) drawEngineBurn(alpha float64) {
	f := &a.burn
	if len(f.on) == 0 || f.failed {
		return
	}
	if f.shader == nil {
		if f.shader = newBurnShader(a.quality); f.shader == nil {
			f.failed = true
			return
		}
	}
	s := f.shader
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	for i := range f.on {
		a.within(f.on[i].body, alpha, func() { a.drawFire(s, &f.on[i], alpha) })
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	rl.EndBlendMode()
}

// drawFire draws that of one engine.
func (a *App) drawFire(s *burnShader, e *burning, alpha float64) {
	f := &a.burn
	c3 := a.camera3D()
	cam, front := mvec(c3.Position), mvec(c3.Target).Sub(mvec(c3.Position)).Norm()
	right := front.Cross(mvec(c3.Up)).Norm()
	over := right.Cross(front)
	tall := 2 * math.Tan(float64(c3.Fovy)*math.Pi/360) / float64(max(rl.GetScreenHeight(), 1)) // a pixel one unit away
	center := a.bodyPos(e.body, alpha)
	foot := center.Add(e.local)
	mouth := foot.Add(e.up.Scale(lookgen.BellLip * e.radius))
	d := mouth.Sub(cam)
	far := d.Len()
	pixel := tall * far
	grow := max(1, burnLeastPx*pixel/(burnReach*e.radius)) // how much larger than it is
	if d.Dot(front) < -burnReach*e.radius*2 {
		return
	}
	x, y, z := unitFrame(e.up, e.up.AnyPerp())
	size := e.radius * grow
	at := affine{X: x.Scale(size), Y: y.Scale(size), Z: z.Scale(size), T: mouth.Sub(e.up.Scale(lookgen.BellLip * size))}
	rel := cam.Sub(at.T)
	eye := mathx.V3(rel.Dot(x), rel.Dot(y), rel.Dot(z)).Scale(1 / size)
	s.set(s.eye, v3f(eye)...)
	s.set(s.heat, float32(e.heat))
	s.set(s.reach, float32(burnReach*max(e.reach, 0.02)))
	s.set(s.clock, float32(f.clock+float64(e.id%97)*3.1))
	dim := 0.8 * (1 - smoothstep(30, 90, far/e.radius)) // how much less there is of it from straight above: only from close by it blinds
	s.set(s.dim, float32(dim))
	inside := insideBurn(eye, burnReach*e.reach, 1.5/size)
	if inside {
		rl.DisableDepthTest()
		rl.SetCullFace(0) // the far side instead: the near one is behind the camera
	}
	rl.DrawMesh(s.hull.parts[0], s.mat.Material, toMatrix(at))
	if inside {
		rl.SetCullFace(1)
		rl.EnableDepthTest()
	}
	if g := a.rough; g != nil && !hiddenByBody(cam, mouth, center, a.bodyRadius(e.body)) { // what shines in the air and in the eye
		near := 5.5 * e.radius * (0.35 + 0.65*e.reach)
		wide := max(near, burnStarPx*pixel)
		above := math.Abs(d.Norm().Dot(e.up))
		power := 0.34 * (1 - dim*smoothstep(0.6, 0.97, above)) * e.heat * (1 + 0.06*math.Sin(f.clock*31+float64(e.id)))
		g.set(g.mode, float32(roughGlow))
		g.set(g.light, 0.62, 0.72, 1)
		g.set(g.power, float32(power*mathx.Clamp(wide/near, 1, 3)))
		rl.DisableDepthTest()
		g.draw([]lookMesh{g.quad}, toMatrix(affine{X: right.Scale(wide), Y: over.Scale(wide), Z: front.Neg(), T: mouth.Add(e.up.Scale(0.5 * size * e.reach))}))
		rl.EnableDepthTest()
	}
}

// insideBurn reports whether an eye at p, in the engine's own frame, is in the fire's hull or
// within near of it, where the camera would cut it open.
func insideBurn(p mathx.Vec3, reach, near float64) bool {
	over := p.Y - lookgen.BellLip
	if over < -0.1 || over > reach+near {
		return false
	}
	return math.Hypot(p.X, p.Z) < hullAt(over, reach)+near
}

// hullAt is how wide the hull around the fire is, over above the bell's mouth.
func hullAt(over, reach float64) float64 {
	return 0.72 + (burnWide-0.72)*mathx.Clamp(over/max(reach, 0.01), 0, 1)
}

// burnLife marks a light that is there for one frame.
const burnLife = 1e-9

// engineBurn is what the fire does to the ground around it: its light, the dust that it blows away
// when it is lit, and the smoke at its end.
func (f *lookFX) engineBurn(a *App, alpha, dt float64) {
	k := f.lamps[:0]
	for _, l := range f.lamps {
		if l.life != burnLife {
			k = append(k, l)
		}
	}
	f.lamps = k
	defer f.as(rankBlast)()
	for i := range a.burn.on {
		e := &a.burn.on[i]
		if e.body != a.focus {
			continue
		}
		R := e.radius
		floor := e.local.Len()
		flicker := 0.9 + 0.1*math.Sin(a.burn.clock*23+float64(e.id)) + 0.06*math.Sin(a.burn.clock*57)
		glow := float32(6 * e.heat * (0.3 + 0.7*e.reach) * flicker)
		f.light(lamp{body: e.body, p: e.up.Scale(floor + R*(lookgen.BellLip+1.6)), col: [3]float32{glow * 0.86, glow * 0.84, glow}, reach: R * 13, life: burnLife})
		if dt <= 0 || e.t <= 0 || a.bodyPos(e.body, alpha).Add(e.local).Dist(a.camView().Pos) > 3000 {
			continue
		}
		side := e.up.AnyPerp().Norm()
		out := func() mathx.Vec3 { return rotateAbout(mathx.Vec3{}, e.up, f.rnd()*2*math.Pi).applyDir(side) }
		first := smoothstep(0.7, 1, e.t) * (1 - smoothstep(2.6, 4.5, e.t))
		for range f.count(dt * (170*first + 9)) { // dust, running outward
			d := out()
			fast := f.span(0.9, 2.2) * (0.35 + 0.65*first)
			f.add(puff{kind: fxSmoke, body: e.body, p: e.up.Scale(floor + f.span(0.5, 3)).Add(d.Scale(R * f.span(0.95, 1.25))), v: d.Scale(R * fast).Add(e.up.Scale(f.span(1, 7))),
				s0: R * 0.12, s1: R * f.span(0.4, 0.85), life: f.span(1.6, 3.6), drag: 0.9, col: colDust, a: float32(0.3 + 0.3*first), floor: floor})
		}
		if e.reach < 0.25 {
			continue
		}
		for range f.count(dt * 26) { // sparks that the fire carries up
			d := out()
			f.add(puff{kind: fxSpark, body: e.body, p: e.up.Scale(floor + R*(lookgen.BellLip+f.span(0, 2))).Add(d.Scale(R * f.span(0.3, 0.7))), v: e.up.Scale(R * f.span(3, 6)).Add(d.Scale(R * f.span(0.1, 0.8))),
				s0: 0.5, s1: 0.15, life: f.span(0.5, 1.3), drag: 0.2, a: 0.8})
		}
		for range f.count(dt * 9) { // and what is left of it at its end
			at := e.up.Scale(floor + R*(lookgen.BellLip+burnReach*e.reach*f.span(0.72, 0.98))).Add(f.ball().Scale(R * 0.7))
			f.add(puff{kind: fxSmoke, body: e.body, p: at, v: e.up.Scale(R * f.span(1.2, 2.4)).Add(f.ball().Scale(R * 0.3)), s0: R * 0.7, s1: R * f.span(1.6, 2.6), life: f.span(1.8, 3.2), drag: 0.5, col: colSmokeDark, a: 0.16})
		}
	}
}

const burnVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
uniform float reach;
out vec3 at;
void main() {
    at = vertexPosition;
    if (at.y > LIP) at.y = LIP + (at.y - LIP) * reach; // the hull is made one high
    gl_Position = mvp * vec4(at, 1.0);
}
`

const burnFS = `#version 330
in vec3 at;
uniform vec3 eye;
uniform float heat;
uniform float reach;
uniform float clock;
uniform float dim;
out vec4 finalColor;

float hash(vec3 p) { p = fract(p * vec3(0.1031, 0.1030, 0.0973)); p += dot(p, p.yxz + 33.33); return fract((p.x + p.y) * p.z); }
float noise(vec3 p) {
    vec3 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
               mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y), f.z);
}
// The light that a piece of the fire gives off, one unit long.
vec3 fire(vec3 p) {
    float r = length(p.xz), d = p.y - LIP;
    if (d < 0.0) { // in the bell
        float g = clamp((p.y - FOOT) / (LIP - FOOT), 0.0, 1.0), q = r / (NECK + (MOUTH - NECK) * pow(g, CURVE));
        if (q > 1.0 || p.y < FOOT) return vec3(0.0);
        return vec3(0.75, 0.95, 1.45) * exp(-q * q * 1.6) * mix(6.0, 1.4, g) + vec3(1.5, 0.55, 0.14) * smoothstep(0.72, 1.0, q) * mix(4.0, 1.1, g);
    }
    float h = d / reach;
    if (h >= 1.0) return vec3(0.0);
    float R = 0.66 + 0.50 * sqrt(h);
    if (r > R * 1.5) return vec3(0.0);
    float n = noise(vec3(p.x * 1.9, p.y * 0.8 - clock * 15.0, p.z * 1.9));
#ifdef FINE
    n = n * 0.68 + 0.32 * noise(vec3(p.x * 4.9, p.y * 1.9 - clock * 27.0, p.z * 4.9 + 7.0));
#endif
    float q = r / (R * (1.0 + (n - 0.5) * (0.22 + 1.3 * h)));
    float left = 1.0 - h;
    float rc = 0.27 * (1.0 - 0.35 * h);
    vec3 sum = vec3(0.85, 1.0, 1.35) * exp(-r * r / (rc * rc)) * 6.0 * left * left * left;
    float k = d / (1.5 - 0.35 * h) + 0.08, f = abs(fract(k) - 0.5); // shock diamonds, closer together where it is thinner
    sum += vec3(0.9, 1.05, 1.3) * smoothstep(1.0, 0.0, r / 0.40 + f * 2.5 + (n - 0.5) * 0.5 * h) * 18.0 * exp(-d * 0.45) * smoothstep(0.0, 0.5, left);
    float s = smoothstep(1.3, 0.45, q);
    vec3 c = mix(vec3(0.26, 0.50, 1.55), vec3(1.25, 0.56, 0.20), smoothstep(0.08, 0.46, h + (q - 0.6) * 0.12 + (n - 0.5) * 0.18));
    c = mix(c, vec3(0.95, 0.20, 0.035), smoothstep(0.45, 1.0, h + (n - 0.5) * 0.3));
    sum += c * s * s * (0.12 + 2.3 * n * n) * 1.7 * smoothstep(0.0, 0.42, left);
    return sum;
}
void main() {
    vec3 dir = normalize(at - eye);
    vec3 from = at;
    if (INSIDE) from = eye;
    // Where the ray leaves the cone around it all, or the heights between which it burns.
    float wide = (WIDE - 0.72) / reach, base = 0.74 + wide * (from.y - LIP);
    float A = dot(dir.xz, dir.xz) - wide * wide * dir.y * dir.y, B = dot(from.xz, dir.xz) - wide * dir.y * base, C = dot(from.xz, from.xz) - base * base;
    float D = B * B - A * C, leave = 1e4;
    if (D >= 0.0 && abs(A) > 1e-5) {
        float s = sqrt(D), t0 = (-B - s) / A, t1 = (-B + s) / A;
        float lo = min(t0, t1), hi = max(t0, t1);
        leave = A > 0.0 ? hi : (lo > 0.01 ? lo : (hi > 0.01 ? hi : 1e4));
    }
    if (dir.y < -1e-4) leave = min(leave, (FOOT - from.y) / dir.y);
    if (dir.y > 1e-4) leave = min(leave, (LIP + reach - from.y) / dir.y);
    leave = clamp(leave, 0.0, reach + 6.0);
    float ds = leave / STEPS, t = ds * fract(52.9829189 * fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715))));
    vec3 sum = vec3(0.0);
    for (int i = 0; i < int(STEPS); i++) { sum += fire(from + dir * t) * smoothstep(0.5, 6.0, distance(from + dir * t, eye)); t += ds; }
    sum *= ds * heat * (0.94 + 0.06 * sin(clock * 41.0));
    sum *= 1.0 - dim * smoothstep(0.60, 0.97, abs(dir.y)); // along all of it, it would blind whoever looks down from above
    finalColor = vec4(OUT, 1.0);
}
`

// burnShader draws the fire.
type burnShader struct {
	rl.Shader
	mat                          borrowedMaterial
	hull                         lookMesh
	eye, heat, reach, clock, dim int32
}

func newBurnShader(q Quality) *burnShader {
	steps, out, fine := 18.0, "1.0 - exp(-sum * 0.62)", ""
	if q == QualityHigh { // light, for the film curve and the glow to work on
		steps, out, fine = 34, "sum * 0.42", "#define FINE\n"
	}
	r := strings.NewReplacer("#version 330\n", "#version 330\n"+fine, "STEPS", glf(steps), "OUT", out, "FOOT", glf(lookgen.BellFoot), "LIP", glf(lookgen.BellLip), "NECK", glf(lookgen.BellNeck),
		"MOUTH", glf(lookgen.BellMouth), "CURVE", glf(lookgen.BellCurve), "WIDE", glf(burnWide), "INSIDE", "!gl_FrontFacing")
	sh := rl.LoadShaderFromMemory(r.Replace(burnVS), r.Replace(burnFS))
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return nil
	}
	loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
	h := burnHull(20, q != QualityClassic)
	return &burnShader{Shader: sh, mat: newBorrowedMaterial(sh), hull: uploadRough(&h, nil), eye: loc("eye"), heat: loc("heat"), reach: loc("reach"), clock: loc("clock"), dim: loc("dim")}
}

func (s *burnShader) set(loc int32, v ...float32) {
	kind := rl.ShaderUniformFloat
	if len(v) == 3 {
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(s.Shader, loc, v, rl.ShaderUniformDataType(kind))
}

// unload frees what the fire has on the graphics card.
func (f *burnFX) unload() {
	if f.shader != nil {
		f.shader.hull.unload()
		f.shader.mat.unload()
		rl.UnloadShader(f.shader.Shader)
	}
	f.shader, f.failed = nil, false
}

// burnHull is the surface around the fire, n-sided: the inside of the bell, if it has one (Classic's is
// solid), and over its mouth a cone that is one high.
func burnHull(n int, bell bool) lookgen.Rough {
	var r lookgen.Rough
	var rings [][2]float64
	for i := 0; bell && i < 6; i++ {
		y := lookgen.BellFoot + (lookgen.BellLip-lookgen.BellFoot)*float64(i)/5
		rings = append(rings, [2]float64{lookgen.BellRadius(y) * 0.985, y})
	}
	out := 1 / math.Cos(math.Pi/float64(n))
	rings = append(rings, [2]float64{0.72 * out, lookgen.BellLip + 1e-3}, [2]float64{burnWide * out, lookgen.BellLip + 1})
	vertex := func(x, y, z float64) uint16 {
		r.Pos = append(r.Pos, float32(x), float32(y), float32(z))
		r.Nrm = append(r.Nrm, 0, 1, 0)
		r.UV = append(r.UV, 0, 0)
		r.Col = append(r.Col, 255, 255, 255, 255)
		return uint16(len(r.Pos)/3 - 1)
	}
	for _, g := range rings {
		for i := range n {
			s, c := math.Sincos(2 * math.Pi * float64(i) / float64(n))
			vertex(g[0]*s, g[1], g[0]*c)
		}
	}
	at := func(k, i int) uint16 { return uint16(k*n + i%n) }
	low, high := vertex(0, rings[0][1], 0), vertex(0, rings[len(rings)-1][1], 0)
	for i := range n {
		for k := 0; k+1 < len(rings); k++ {
			r.Idx = append(r.Idx, at(k, i), at(k, i+1), at(k+1, i+1), at(k, i), at(k+1, i+1), at(k+1, i))
		}
		r.Idx = append(r.Idx, low, at(0, i+1), at(0, i), high, at(len(rings)-1, i), at(len(rings)-1, i+1))
	}
	return r
}
