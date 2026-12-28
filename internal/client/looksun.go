package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The detailed look's sun: one camera-facing quad with a boiling disc and a
// streaky corona. Low writes display color, High light (its bloom does the rest).

const lookSunReach = 5.0 // half the quad, sun radii

const lookSunVS = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
uniform mat4 mvp;
out vec2 uv;
void main() { uv = vertexTexCoord; gl_Position = mvp * vec4(vertexPosition, 1.0); }
`

const lookSunFS = `#version 330
in vec2 uv; // sun radii from the middle
uniform float time;
uniform float direct;
out vec4 finalColor;
float hash(vec3 p) { p = fract(p * 0.3183099 + 0.1); p *= 17.0; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float noise(vec3 x) {
    vec3 i = floor(x), f = fract(x); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
               mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y), f.z);
}
float fbm(vec3 p) { return noise(p) * 0.5 + noise(p * 2.1) * 0.27 + noise(p * 4.3) * 0.15 + noise(p * 8.7) * 0.08; }
void main() {
    float d = length(uv), px = max(fwidth(d), 1e-4);
    vec3 c = vec3(0.0);
    float disc = 1.0 - smoothstep(1.0 - px * 1.5, 1.0, d);
    if (disc > 0.0) {
        float mu = sqrt(max(1.0 - d * d, 0.0)); // 1 facing us, 0 at the limb
        vec3 n = vec3(uv, mu);
        float g = fbm(n * 7.0 + vec3(0.0, time * 0.02, time * 0.03)), big = fbm(n * 2.3 - time * 0.008);
        float heat = 0.40 + 0.75 * g + 0.45 * (big - 0.5) - 0.35 * smoothstep(0.62, 0.74, big);
        c = mix(vec3(1.0, 0.24, 0.03), vec3(1.0, 0.86, 0.55), clamp(heat * mix(0.62, 1.12, mu), 0.0, 1.0)) * (0.8 + 1.6 * heat) * mix(0.55, 1.0, pow(mu, 0.5));
        c *= disc;
    }
    float out1 = max(d - 1.0, 0.0), edge = 1.0 - smoothstep(0.55, 1.0, d / 5.0);
    vec2 dir = uv / max(d, 1e-4);
    float rays = 0.55 + 0.9 * fbm(vec3(dir * 3.2, time * 0.03 + out1 * 0.25));
    float glow = 0.95 * exp(-out1 * 3.6) * rays + 0.20 * exp(-out1 * 1.15) * rays + 0.7 * exp(-out1 * 22.0);
    c += mix(vec3(1.0, 0.72, 0.38), vec3(1.0, 0.38, 0.12), 1.0 - exp(-out1 * 1.6)) * glow * edge * (1.0 - disc) * 1.25;
    if (direct > 0.5) c = pow(1.0 - exp(-c * edge * edge * 1.1), vec3(1.0 / 2.2));
    finalColor = vec4(c, 1.0);
}
`

type lookSun struct {
	shader       rl.Shader
	time, direct int32
}

func (s *lookSun) load() error {
	sh, err := newLookShader(lookSunVS, lookSunFS)
	if err != nil {
		return err
	}
	sh.mat.unload()
	s.shader, s.time, s.direct = sh.Shader, sh.time, sh.direct
	return nil
}

// draw puts the sun of radius r at pos. Additive, no depth: it is behind everything.
func (s *lookSun) draw(cam rl.Camera3D, pos mathx.Vec3, r, clock float64, high bool) {
	eye := mvec(cam.Position)
	fwd := pos.Sub(eye).Norm()
	right := fwd.Cross(mvec(cam.Up)).Norm()
	if right.Len() < 0.5 {
		right = fwd.Cross(mathx.V3(1, 0, 0)).Norm()
	}
	up := right.Cross(fwd)
	direct := float32(1)
	if high {
		direct = 0
	}
	rl.SetShaderValue(s.shader, s.time, []float32{float32(clock)}, rl.ShaderUniformFloat)
	rl.SetShaderValue(s.shader, s.direct, []float32{direct}, rl.ShaderUniformFloat)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.BeginShaderMode(s.shader)
	rl.Begin(rl.Triangles)
	rl.Color4ub(255, 255, 255, 255)
	for _, c := range [6][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, -1}, {1, 1}, {-1, 1}} {
		p := pos.Add(right.Scale(c[0] * r * lookSunReach)).Add(up.Scale(c[1] * r * lookSunReach))
		rl.TexCoord2f(float32(c[0]*lookSunReach), float32(c[1]*lookSunReach))
		rl.Vertex3f(float32(p.X), float32(p.Y), float32(p.Z))
	}
	rl.End()
	rl.EndShaderMode()
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
