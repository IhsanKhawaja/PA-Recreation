package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Drawing the asteroid belt (belt.go). All rocks lie in one buffer on the graphics card that
// never changes: the shader turns them, makes those that are far away at least as large as a
// pixel, and leaves out the ones too close to a body.

const beltRooms = 12 // how many balls without rocks the shader takes

const beltVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in mat4 instanceTransform;
uniform mat4 mvp;
uniform vec3 camPos;
uniform vec3 sunPos;
uniform vec2 turn;    // cosine and sine of how far the belt is around
uniform float time;
uniform float pixel;  // the size of a pixel one unit away
uniform vec4 rooms[12];
uniform float roomN;
out vec3 at;
out vec3 normal;
out vec3 stone;       // in the rock's own frame, for its grain
flat out vec4 kind;   // shade, size, how much larger than it is, its number
vec3 spin(vec3 v, vec3 k, float a) { float c = cos(a), s = sin(a); return v * c + cross(k, v) * s + k * dot(k, v) * (1.0 - c); }
void main() {
    mat4 m = instanceTransform;
    vec3 axis = vec3(m[0].w, m[1].w, m[2].w), size = vec3(m[0].x, m[1].y, m[2].z), c = m[3].xyz;
    c = sunPos + vec3(c.x * turn.x - c.z * turn.y, c.y, c.x * turn.y + c.z * turn.x);
    float far = distance(c, camPos);
    float least = far * pixel * (0.55 + 0.5 * m[3].w);
    float grow = max(1.0, least / size.x), show = 1.0;
    for (int i = 0; float(i) < roomN; i++) show = min(show, smoothstep(rooms[i].w, rooms[i].w * 1.25, distance(c, rooms[i].xyz)));
    float w = length(axis);
    vec3 k = axis / max(w, 1e-5);
    float a = time * w + m[3].w * 40.0;
    stone = vertexPosition * size.x;
    at = c + spin(vertexPosition * size, k, a) * grow * show;
    normal = spin(normalize(vertexNormal / size), k, a);
    kind = vec4(m[3].w, size.x, grow, fract(m[3].w * 977.0));
    gl_Position = mvp * vec4(at, 1.0);
}
`

const beltFS = `#version 330
in vec3 at;
in vec3 normal;
in vec3 stone;
flat in vec4 kind;
uniform vec3 sunPos;
uniform vec3 camPos;
out vec4 finalColor;
float hash(vec3 p) { p = fract(p * vec3(0.1031, 0.1030, 0.0973)); p += dot(p, p.yxz + 33.33); return fract((p.x + p.y) * p.z); }
float noise(vec3 p) {
    vec3 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
               mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y), f.z);
}
// What the small hollows and lumps add to the ground at p.
float lumps(vec3 p, float fine) {
    float h = noise(p * 0.09) * 1.0 + noise(p * 0.23) * 0.5;
    if (fine > 0.01) h += fine * (noise(p * 0.61) * 0.24 + noise(p * 1.7) * 0.10);
    return h;
}
void main() {
    vec3 N = normalize(normal), L = normalize(sunPos - at), V = normalize(camPos - at);
    vec3 p = stone + kind.w * 300.0;
    float px = length(fwidth(stone));
    float n = 0.5;
    if (px < 9.0) { // closer than a few pixels: its surface
        float fine = 1.0 - smoothstep(0.4, 2.2, px);
        float h = lumps(p, fine);
        vec3 s = dFdx(at), t = dFdy(at);
        vec3 a = cross(t, N), b = cross(N, s);
        float det = dot(s, a);
        vec3 g = sign(det) * (dFdx(h) * a + dFdy(h) * b) * 5.0;
        N = normalize(abs(det) * N - g * (1.0 - smoothstep(4.0, 9.0, px)));
        n = h / 1.6;
    }
    vec3 c = mix(vec3(0.30, 0.29, 0.295), vec3(0.47, 0.42, 0.37), kind.x) * (0.55 + 0.85 * n);
    float d = dot(N, L), day = max(d, 0.0);
    float rim = pow(1.0 - max(dot(N, V), 0.0), 3.0) * max(d + 0.35, 0.0);
    c = c * (day * 1.55 + 0.045) + vec3(0.9, 0.75, 0.6) * rim * 0.10;
    finalColor = vec4(c, 1.0);
}
`

// The dust lies in a flat ring: its light is as thin as what it is made of.
const beltDustVS = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
uniform mat4 mvp;
out vec3 at;
out vec2 uv; // across the ring, -1 to 1, and how far around
void main() { at = vertexPosition; uv = vertexTexCoord; gl_Position = mvp * vec4(vertexPosition, 1.0); }
`

const beltDustFS = `#version 330
in vec3 at;
in vec2 uv;
uniform vec3 camPos;
uniform vec3 sunPos;
uniform vec2 turn;
uniform float strength;
out vec4 finalColor;
float hash(vec2 p) { vec3 q = fract(p.xyx * 0.1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
float noise(vec2 p) { vec2 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(hash(i), hash(i + vec2(1, 0)), f.x), mix(hash(i + vec2(0, 1)), hash(i + vec2(1, 1)), f.x), f.y); }
void main() {
    vec2 p = (at - sunPos).xz;
    p = vec2(p.x * turn.x + p.y * turn.y, p.y * turn.x - p.x * turn.y); // with the rocks
    float n = noise(p / 1900.0) * 0.5 + noise(p / 620.0) * 0.3 + noise(p / 190.0) * 0.2;
    float lanes = noise(vec2(uv.x * 6.0, 3.0)) * 0.5 + 0.7;
    float across = exp(-uv.x * uv.x * 4.5) * (1.0 - smoothstep(0.8, 1.0, abs(uv.x)));
    vec3 v = camPos - at;
    float far = length(v);
    float flatness = abs(v.y) / max(far, 1.0); // from the side it would be a hard line
    float a = across * lanes * smoothstep(0.18, 0.85, n) * strength * smoothstep(0.02, 0.35, flatness) * smoothstep(1500.0, 9000.0, far);
    finalColor = vec4(vec3(0.62, 0.50, 0.38) * a, 1.0);
}
`

type beltShader struct {
	rl.Shader
	cam, sun, turn, time, pixel, rooms, roomN, strength int32
}

func loadBeltShader(vs, fs string, light bool) (beltShader, bool) {
	if light {
		fs = toLight(fs, "1.6")
	}
	sh := rl.LoadShaderFromMemory(vs, fs)
	if !rl.IsShaderValid(sh) || sh.ID == rl.GetShaderIdDefault() {
		return beltShader{}, false
	}
	loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
	return beltShader{Shader: sh, cam: loc("camPos"), sun: loc("sunPos"), turn: loc("turn"), time: loc("time"), pixel: loc("pixel"),
		rooms: loc("rooms"), roomN: loc("roomN"), strength: loc("strength")}, true
}

// beltView is a belt on the graphics card.
type beltView struct {
	ring  beltRing
	rocks [beltFaces]instBatch // by shape: each has one buffer
	parts [beltFaces][beltSectors + 1]int32
	dust  rl.Mesh
	keep  []any
}

// beltDrawer draws the belts of a match.
type beltDrawer struct {
	tried, ok  bool
	rock, dust beltShader
	dustMat    borrowedMaterial
	near, far  [beltFaces]lookMesh
	views      []beltView
	ring       beltRing // the match's belt (findBelt)
	count      int      // rocks in a belt
	stats      lookStats
}

func (d *beltDrawer) load(q Quality) bool {
	if d.tried {
		return d.ok
	}
	d.tried = true
	light := q == QualityHigh
	var ok1, ok2 bool
	d.rock, ok1 = loadBeltShader(beltVS, beltFS, light)
	d.dust, ok2 = loadBeltShader(beltDustVS, beltDustFS, light)
	if d.ok = ok1 && ok2; !d.ok {
		return false
	}
	d.dustMat = newBorrowedMaterial(d.dust.Shader)
	d.count = 3600
	if light {
		d.count = 7000
	}
	for i := range beltFaces {
		d.near[i], d.far[i] = uploadLook(lookgen.Asteroid(i+1, 3)), uploadLook(lookgen.Asteroid(i+1, 1))
	}
	return true
}

func (d *beltDrawer) unload() {
	if !d.ok {
		*d = beltDrawer{}
		return
	}
	d.clear()
	for i := range beltFaces {
		d.near[i].unload()
		d.far[i].unload()
	}
	d.dustMat.unload()
	rl.UnloadShader(d.dust.Shader)
	rl.UnloadShader(d.rock.Shader)
	*d = beltDrawer{}
}

func (d *beltDrawer) clear() {
	for i := range d.views {
		v := &d.views[i]
		for k := range v.rocks {
			v.rocks[k].unload()
		}
		mesh := v.dust
		rl.UnloadMesh(&mesh)
	}
	d.views = nil
}

// show makes sure that the belts on the graphics card are rings.
func (d *beltDrawer) show(rings []beltRing) {
	same := len(rings) == len(d.views)
	for i := 0; same && i < len(rings); i++ {
		same = d.views[i].ring == rings[i]
	}
	if same {
		return
	}
	d.clear()
	for _, r := range rings {
		v := beltView{ring: r}
		rocks, from := beltRocks(r, d.count)
		for f := range beltFaces {
			for s := range beltSectors {
				v.parts[f][s] = int32(len(v.rocks[f].data))
				for i := from[s]; i < from[s+1]; i++ {
					if rocks[i].face == f {
						m := rocks[i].matrix()
						v.rocks[f].data = append(v.rocks[f].data, glMatrix(&m))
					}
				}
			}
			v.parts[f][beltSectors] = int32(len(v.rocks[f].data))
		}
		v.makeDust()
		d.views = append(d.views, v)
	}
}

func (v *beltView) makeDust() {
	const steps = 240
	var pos, uv []float32
	var idx []uint16
	for i := range steps + 1 {
		s, c := math.Sincos(2 * math.Pi * float64(i) / steps)
		for _, x := range []float64{-1, 1} {
			r := v.ring.orbit + x*1.25*beltHalf
			pos = append(pos, float32(r*c), 0, float32(r*s))
			uv = append(uv, float32(x), float32(i)/steps)
		}
		if k := uint16(2 * i); i < steps {
			idx = append(idx, k, k+1, k+2, k+1, k+3, k+2)
		}
	}
	nrm := make([]float32, len(pos))
	mesh := &rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(idx) / 3), Vertices: &pos[0], Normals: &nrm[0], Texcoords: &uv[0], Indices: &idx[0]}
	rl.UploadMesh(mesh, false)
	v.dust, v.keep = *mesh, []any{pos, nrm, uv, idx}
}

// beltTurn is how far around the sun a belt is, radians.
func (a *App) beltTurn(r beltRing, alpha float64) float64 {
	year := sim.HomePeriodTicks / planetspec.UsualSunOrbit * r.orbit // as for every body around the sun (sim/designed.go)
	return math.Mod(2*math.Pi*(float64(a.curr.Tick)-1+alpha)/year, 2*math.Pi)
}

// beltRoomsNow are the balls that the rocks keep out of: every body near a belt, and around the
// one in view as far as the camera is away, so that nothing ever drifts between it and the eye.
func (a *App) beltRoomsNow(rings []beltRing, alpha float64) []beltRoom {
	var out []beltRoom
	sun := sunPosition(a.curr)
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if a.comesIn(b, alpha) > arriveSeconds { // still one of the rocks
			continue
		}
		at := a.bodyPos(b.ID, alpha)
		r := 2.6 * b.Radius
		if b.ID == a.focus && a.sys.mix < 1 {
			r = math.Max(r, 1.15*a.cam.Dist*(1-ease(a.sys.mix)))
		}
		far := at.Dist(sun)
		for _, ring := range rings {
			if math.Abs(far-ring.orbit) < 1.3*beltHalf+r && len(out) < beltRooms {
				out = append(out, beltRoom{at, r})
				break
			}
		}
	}
	return out
}

// drawBelts draws the rocks, among the solid things.
func (a *App) drawBelts(alpha float64) {
	d := &a.belts
	rings := a.beltRings()
	if len(rings) == 0 || a.planetHidden() || !d.load(a.quality) {
		return
	}
	d.show(rings)
	cam, sun := a.camera3D(), sunPosition(a.curr)
	eye, far := mvec(cam.Position), rl.GetCullDistanceFar()
	h := float64(rl.GetScreenHeight())
	pixel := 2 * math.Tan(float64(cam.Fovy)*math.Pi/360) / h
	sh := &d.rock
	set := func(loc int32, kind rl.ShaderUniformDataType, v ...float32) {
		rl.SetShaderValue(sh.Shader, loc, v, kind)
	}
	set(sh.cam, rl.ShaderUniformVec3, v3f(eye)...)
	set(sh.sun, rl.ShaderUniformVec3, v3f(sun)...)
	set(sh.time, rl.ShaderUniformFloat, float32(math.Mod((float64(a.curr.Tick)-1+alpha)*a.tickTime(), 36000)))
	set(sh.pixel, rl.ShaderUniformFloat, float32(pixel))
	rooms := a.beltRoomsNow(rings, alpha)
	if len(rooms) > 0 {
		var v []float32
		for _, r := range rooms {
			v = append(v, float32(r.at.X), float32(r.at.Y), float32(r.at.Z), float32(r.r))
		}
		rl.SetShaderValueV(sh.Shader, sh.rooms, v, rl.ShaderUniformVec4, int32(len(rooms)))
	}
	set(sh.roomN, rl.ShaderUniformFloat, float32(len(rooms)))
	for i := range d.views {
		v := &d.views[i]
		turn := a.beltTurn(v.ring, alpha)
		set(sh.turn, rl.ShaderUniformVec2, float32(math.Cos(turn)), float32(math.Sin(turn)))
		half := math.Pi * v.ring.orbit / beltSectors // of a sector's length
		for f := range v.rocks {
			b := &v.rocks[f]
			b.draws = b.draws[:0]
			for s := range beltSectors {
				t := turn + 2*math.Pi*(float64(s)+0.5)/beltSectors
				mid := sun.Add(mathx.V3(v.ring.orbit*math.Cos(t), 0, v.ring.orbit*math.Sin(t)))
				off := mid.Dist(eye) - half - beltHalf
				if off > far {
					continue
				}
				mesh := &d.far[f]
				if off < beltClose {
					mesh = &d.near[f]
				}
				from, to := v.parts[f][s], v.parts[f][s+1]
				if k := len(b.draws); k > 0 && b.draws[k-1].mesh == mesh && b.draws[k-1].to == from {
					b.draws[k-1].to = to
				} else {
					b.draws = append(b.draws, instDraw{mesh, from, to})
				}
			}
			b.draw(sh.Shader, &d.stats)
		}
	}
}

// drawBeltDust draws the band of light that they lie in, after everything solid.
func (a *App) drawBeltDust(alpha float64) {
	d := &a.belts
	if len(d.views) == 0 || a.planetHidden() || len(a.beltRings()) == 0 {
		return
	}
	sh := &d.dust
	sun := sunPosition(a.curr)
	set := func(loc int32, kind rl.ShaderUniformDataType, v ...float32) {
		rl.SetShaderValue(sh.Shader, loc, v, kind)
	}
	set(sh.cam, rl.ShaderUniformVec3, v3f(mvec(a.camera3D().Position))...)
	set(sh.sun, rl.ShaderUniformVec3, v3f(sun)...)
	strength := float32(0.20)
	if a.quality == QualityHigh { // in light, where the same is darker
		strength = 0.36
	}
	set(sh.strength, rl.ShaderUniformFloat, strength)
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	for i := range d.views {
		v := &d.views[i]
		turn := a.beltTurn(v.ring, alpha)
		set(sh.turn, rl.ShaderUniformVec2, float32(math.Cos(turn)), float32(math.Sin(turn)))
		rl.DrawMesh(v.dust, d.dustMat.Material, rl.MatrixTranslate(float32(sun.X), float32(sun.Y), float32(sun.Z)))
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
	rl.EndBlendMode()
}
