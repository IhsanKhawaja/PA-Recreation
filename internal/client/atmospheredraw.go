package client

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Drawing atmospheres (AT1). The math and the reasoning are in atmosphere.go;
// atmoFS mirrors atmoGlow there.

const atmoVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragPos;
void main() {
    fragPos = (matModel * vec4(vertexPosition, 1.0)).xyz;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const atmoFSSrc = `#version 330
in vec3 fragPos;
uniform vec3 camPos;
uniform vec3 center;
uniform vec3 sunPos;
uniform float inner;
uniform float outer;
uniform float density;
uniform vec3 dayColor;
uniform float grazing; // atmoGrazingDepth
uniform float field;   // as in lookLib
uniform float opening; // openingLight (sun.go)
out vec4 finalColor;
vec2 raySphere(vec3 o, vec3 d, float r) {
    vec3 oc = o - center;
    float b = dot(oc, d);
    float disc = b * b - (dot(oc, oc) - r * r);
    if (disc < 0.0) return vec2(1.0, -1.0);
    float s = sqrt(disc);
    return vec2(-b - s, -b + s);
}
float density01(float alt, float top) {
    if (alt >= top) return 0.0;
    float x = max(alt, 0.0) / top;
    float fade = 1.0 - x;
    return exp(-SCALE * x) * fade * fade;
}
void main() {
    vec3 d = normalize(fragPos - camPos);
    vec2 t = raySphere(camPos, d, outer);
    if (t.y <= 0.0 || t.x > t.y) discard;
    float t0 = max(t.x, 0.0);
    float t1 = t.y;
    vec2 g = raySphere(camPos, d, inner);
    if (g.x <= g.y && g.x > t0) t1 = min(t1, g.x);
    if (t1 <= t0) discard;
    float top = outer - inner;
    float ds = (t1 - t0) / SAMPLES;
    float depth = 0.0, lit = 0.0;
    vec3 acc = vec3(0.0);
    for (int i = 0; i < int(SAMPLES); i++) {
        vec3 p = camPos + d * (t0 + ds * (float(i) + 0.5));
        vec3 rel = p - center;
        float r = length(rel);
        float rho = density01(r - inner, top) * ds;
        float mu = max(dot(rel / r, normalize(sunPos - p)), mix(-1.0, 0.6, opening)); // it is day there too, then dusk
        float w = rho * (NIGHT_FLOOR + (1.0 - NIGHT_FLOOR) * smoothstep(DAY_LO, DAY_HI, mu));
        vec3 sunsetMix = mix(vec3(SUNSET), dayColor, smoothstep(SUNSET_LO, SUNSET_HI, mu));
        vec3 col = mix(dayColor * NIGHT_FACTOR, sunsetMix, smoothstep(DAY_LO, 0.05, mu));
        depth += rho;
        lit += w;
        acc += col * w;
    }
    if (lit <= 0.0) discard;
    float rel = depth / grazing;
    if (field > 0.5) { // a thin pale rim from space; from the ground a sky that pales toward the horizon
        float space = smoothstep(0.5, 2.0, (length(camPos - center) - outer) / top);
        vec3 cc = acc / lit;
        cc = mix(vec3(dot(cc, vec3(0.3, 0.59, 0.11))) * vec3(0.92, 1.0, 1.10), cc, 0.55);
        cc = mix(cc, vec3(0.90, 0.90, 0.87), (1.0 - space) * smoothstep(0.15, 0.9, rel) * 0.85 * smoothstep(0.15, 0.7, lit / depth));
        acc = cc * lit * mix(0.95, 0.75, space);
        rel *= mix(1.0, rel * rel * 0.8, space);
    }
    float strength = density * (1.0 - exp(-GAIN * rel)) / (1.0 - exp(-GAIN)) * (lit / depth);
    finalColor = vec4(acc / lit, clamp(strength, 0.0, 1.0));
}
`

// atmoFS is atmoFSSrc with the atmosphere.go constants filled in.
var atmoFS = strings.NewReplacer(
	"SAMPLES", glf(atmoSamples),
	"SCALE", glf(atmoScale),
	"GAIN", glf(atmoGain),
	"NIGHT_FLOOR", glf(atmoNightFloor),
	"NIGHT_FACTOR", glf(atmoNightFactor),
	"DAY_LO", glf(atmoDayLo),
	"DAY_HI", glf(atmoDayHi),
	"SUNSET_LO", glf(atmoSunsetLo),
	"SUNSET_HI", glf(atmoSunsetHi),
	"SUNSET", glf(atmoSunset.X)+", "+glf(atmoSunset.Y)+", "+glf(atmoSunset.Z),
).Replace(atmoFSSrc)

func glf(v float64) string { return fmt.Sprintf("%.4f", v) }

// atmoRenderer owns the shell mesh and shader, shared by every body with air.
type atmoRenderer struct {
	mesh   rl.Mesh
	mat    rl.Material
	shader rl.Shader
	locs   struct{ cam, center, sun, inner, outer, density, color, grazing, field, opening int32 }
}

func newAtmoRenderer(light bool) (*atmoRenderer, error) {
	fs := atmoFS
	if light { // look.go: write light instead of display color
		fs = toLight(fs, "1.5")
	}
	sh := rl.LoadShaderFromMemory(atmoVS, fs)
	if !rl.IsShaderValid(sh) {
		return nil, fmt.Errorf("client: atmosphere shader failed to compile (see raylib log)")
	}
	r := &atmoRenderer{shader: sh, mesh: rl.GenMeshSphere(1, atmoSegments, atmoSegments)}
	r.mat = rl.LoadMaterialDefault()
	r.mat.Shader = sh
	loc := func(n string) int32 { return rl.GetShaderLocation(sh, n) }
	r.locs.cam, r.locs.center, r.locs.sun = loc("camPos"), loc("center"), loc("sunPos")
	r.locs.inner, r.locs.outer, r.locs.density, r.locs.color = loc("inner"), loc("outer"), loc("density"), loc("dayColor")
	r.locs.grazing, r.locs.field, r.locs.opening = loc("grazing"), loc("field"), loc("opening")
	return r, nil
}

// unload frees the mesh and the material (which unloads the shader with it).
func (r *atmoRenderer) unload() {
	rl.UnloadMesh(&r.mesh)
	rl.UnloadMaterial(r.mat)
}

func v3f(v mathx.Vec3) []float32 { return []float32{float32(v.X), float32(v.Y), float32(v.Z)} }

// drawAtmospheres draws every body's air shell. Call it after all opaque
// geometry and before the translucent: back faces only, depth test on, depth
// writes off, additive.
func (a *App) drawAtmospheres(alpha float64) {
	r := a.atmo
	if r == nil {
		return
	}
	cam := mvec(a.camera3D().Position)
	sun := sunPosition(a.curr)
	rl.SetShaderValue(r.shader, r.locs.field, []float32{inField()}, rl.ShaderUniformFloat)
	rl.SetShaderValue(r.shader, r.locs.opening, []float32{float32(a.openingLight())}, rl.ShaderUniformFloat)
	rl.DrawRenderBatchActive() // flush batched shapes before the cull state changes
	rl.DisableDepthMask()
	rl.SetCullFace(0) // RL_CULL_FACE_FRONT: draw only the far side of the shell
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, pm := range a.planets {
		inner, outer, ok := atmoShell(pm.terrain)
		if !ok {
			continue
		}
		c := a.bodyPos(pm.body, alpha)
		at := pm.terrain.Atmosphere
		rl.SetShaderValue(r.shader, r.locs.cam, v3f(cam), rl.ShaderUniformVec3)
		rl.SetShaderValue(r.shader, r.locs.center, v3f(c), rl.ShaderUniformVec3)
		rl.SetShaderValue(r.shader, r.locs.sun, v3f(sun), rl.ShaderUniformVec3)
		rl.SetShaderValue(r.shader, r.locs.inner, []float32{float32(inner)}, rl.ShaderUniformFloat)
		rl.SetShaderValue(r.shader, r.locs.outer, []float32{float32(outer)}, rl.ShaderUniformFloat)
		rl.SetShaderValue(r.shader, r.locs.density, []float32{float32(at.Density)}, rl.ShaderUniformFloat)
		rl.SetShaderValue(r.shader, r.locs.color, v3f(at.Color), rl.ShaderUniformVec3)
		rl.SetShaderValue(r.shader, r.locs.grazing, []float32{float32(atmoGrazingDepth(inner, outer))}, rl.ShaderUniformFloat)
		s := float32(outer)
		m := rl.MatrixMultiply(rl.MatrixScale(s, s, s), rl.MatrixTranslate(float32(c.X), float32(c.Y), float32(c.Z)))
		rl.DrawMesh(r.mesh, r.mat, m)
	}
	rl.EndBlendMode()
	rl.SetCullFace(1) // RL_CULL_FACE_BACK, raylib's default
	rl.EnableDepthMask()
}
