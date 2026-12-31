package client

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// One lighting model for everything: light from the sun's position (S1,
// sun.go), a soft terminator, sphere shadows from the bodies (eclipses),
// and a cool ambient floor on the night side. Two vertex shaders feed the same fragment shader: a plain one
// for meshes drawn with DrawMesh (planets) and an instanced one for
// DrawMeshInstanced (units, structures, metal spots). raylib binds the names
// used here (vertexPosition, vertexNormal, vertexColor, instanceTransform,
// mvp, matModel, colDiffuse) to its shader locations automatically.

const litVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragNormal;
out vec4 fragColor;
out vec3 fragPos;
void main() {
    fragNormal = mat3(matModel) * vertexNormal;
    fragColor = vertexColor;
    fragPos = (matModel * vec4(vertexPosition, 1.0)).xyz;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const litInstancedVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in mat4 instanceTransform;
uniform mat4 mvp;
out vec3 fragNormal;
out vec4 fragColor;
out vec3 fragPos;
void main() {
    fragPos = (instanceTransform * vec4(vertexPosition, 1.0)).xyz;
    // Inverse-transpose keeps normals right under the non-uniform chassis scales.
    fragNormal = transpose(inverse(mat3(instanceTransform))) * vertexNormal;
    fragColor = vec4(1.0);
    gl_Position = mvp * instanceTransform * vec4(vertexPosition, 1.0);
}
`

// litFS mirrors sunLight (sun.go); keep the two in step.
const litFSSrc = `#version 330
in vec3 fragNormal;
in vec4 fragColor;
in vec3 fragPos;
uniform vec4 colDiffuse;
uniform vec3 sunPos;      // system coordinates
uniform float sunRadius;  // sets the penumbra width
uniform float ambient;    // night-side floor
uniform vec4 occluders[4]; // xyz center, w radius
uniform float occluderCount; // float: raylib-go passes uniforms as float32 slices
uniform float opening;    // openingLight (sun.go), and the planet it is on
uniform vec3 planetPos;
uniform float emissive; // 0 = fully lit by the sun, 1 = full albedo regardless of light
out vec4 finalColor;
void main() {
    vec3 toSun = sunPos - fragPos;
    float dist = max(length(toSun), 1e-3);
    vec3 L = toSun / dist;
    float d = dot(normalize(fragNormal), L);
    float diffuse = smoothstep(-0.1, 0.3, d) * (0.4 + 0.6 * max(d, 0.0));
    float ang = sunRadius / dist;
    float shadow = 1.0;
    for (int i = 0; i < 4; i++) {
        if (float(i) >= occluderCount) break;
        vec3 c = occluders[i].xyz - fragPos;
        float r = occluders[i].w;
        float t = dot(c, L);
        if (t <= 0.0 || length(c) < 1.2 * r) continue;
        float miss = length(c - L * t);
        float w = max(t * ang * 0.5, 0.03 * r);
        shadow *= smoothstep(r - w, r + w, miss);
    }
    diffuse *= shadow;
    if (opening > 0.0) {
        vec3 up = normalize(fragPos - planetPos);
        float open = opening * (1.0 - smoothstep(-0.12, 0.25, dot(up, L)));
        diffuse = max(diffuse, open * max(dot(normalize(fragNormal), normalize(up + vec3(0.42, 0.0, 0.42))), 0.0));
    }
    vec3 light = ambient * vec3(0.8, 0.9, 1.25) + (1.0 - ambient) * SUNPEAK * diffuse * vec3(1.0, 0.97, 0.9);
    light = mix(light * EXPOSURE, vec3(1.0), emissive);
    finalColor = vec4(fragColor.rgb * colDiffuse.rgb * light, fragColor.a * colDiffuse.a);
}
`

// litFS is litFSSrc with the exposure constant (sun.go) filled in.
var litFS = strings.ReplaceAll(strings.ReplaceAll(litFSSrc, "EXPOSURE", fmt.Sprintf("%.3f", lightExposure)), "SUNPEAK", fmt.Sprintf("%.3f", sunPeakScale))

// lighting holds the two shaders. Materials borrow them; lighting owns them.
type lighting struct {
	plain, instanced rl.Shader
	emissiveLoc      int32 // "emissive" in the instanced shader
	directLoc        int32 // "direct" in the look's unit shader (look.go)
	look             bool
	locs             [2]sceneLocs
}

// sceneLocs are one shader's per-frame scene uniforms.
type sceneLocs struct {
	sunPos, sunRadius, ambient, occluders, occluderCount, opening, planetPos int32
}

// setScene lights the world pass: the sun at sun (system coordinates) with
// radius sunR, and up to maxOccluders shadow-casting bodies.
// opening is openingLight, on the planet at planet.
func (l *lighting) setScene(sun mathx.Vec3, sunR float64, occ []occluder, opening float64, planet mathx.Vec3) {
	l.apply(sun, sunR, occ, ambientTerrain, ambientUnits)
	for i, sh := range []rl.Shader{l.plain, l.instanced} {
		if i == 1 && l.look {
			break // sceneUniforms (look.go)
		}
		rl.SetShaderValue(sh, l.locs[i].opening, []float32{float32(opening)}, rl.ShaderUniformFloat)
		rl.SetShaderValue(sh, l.locs[i].planetPos, v3f(planet), rl.ShaderUniformVec3)
	}
}

// useStudio restores the flat preview lighting (a far sun along
// studioSunDir, no shadows) for icons, the lineup and the selection panel.
func (l *lighting) useStudio() {
	if l.look { // previews go straight to the screen, lit from above by a sky at the origin
		rl.SetShaderValue(l.instanced, l.directLoc, []float32{1}, rl.ShaderUniformFloat)
		rl.SetShaderValue(l.instanced, rl.GetShaderLocation(l.instanced, "planetPos"), []float32{0, -1e5, 0}, rl.ShaderUniformVec3)
		rl.SetShaderValue(l.instanced, rl.GetShaderLocation(l.instanced, "plainMesh"), []float32{1}, rl.ShaderUniformFloat)
		rl.SetShaderValue(l.instanced, rl.GetShaderLocation(l.instanced, "shadowInfo"), []float32{0, 0, 1, 0}, rl.ShaderUniformVec4)
	}
	l.apply(studioSunDir.Scale(1e6), 0, nil, ambientStudio, ambientStudio)
	for i, sh := range []rl.Shader{l.plain, l.instanced} {
		rl.SetShaderValue(sh, l.locs[i].opening, []float32{0}, rl.ShaderUniformFloat)
	}
}

func (l *lighting) apply(sun mathx.Vec3, sunR float64, occ []occluder, ambPlain, ambInst float64) {
	n := min(len(occ), maxOccluders)
	flat := make([]float32, 4*maxOccluders)
	for i := 0; i < n; i++ {
		o := occ[i]
		copy(flat[4*i:], []float32{float32(o.center.X), float32(o.center.Y), float32(o.center.Z), float32(o.radius)})
	}
	for i, sh := range []rl.Shader{l.plain, l.instanced} {
		lc := l.locs[i]
		amb := ambPlain
		if i == 1 {
			amb = ambInst
		}
		rl.SetShaderValue(sh, lc.sunPos, []float32{float32(sun.X), float32(sun.Y), float32(sun.Z)}, rl.ShaderUniformVec3)
		rl.SetShaderValue(sh, lc.sunRadius, []float32{float32(sunR)}, rl.ShaderUniformFloat)
		rl.SetShaderValue(sh, lc.ambient, []float32{float32(amb)}, rl.ShaderUniformFloat)
		rl.SetShaderValueV(sh, lc.occluders, flat, rl.ShaderUniformVec4, maxOccluders)
		rl.SetShaderValue(sh, lc.occluderCount, []float32{float32(n)}, rl.ShaderUniformFloat)
	}
}

// setEmissive sets how much instanced draws ignore the sun (0..1) until it
// is set again. Callers that raise it reset it to 0 after their draw.
func (l *lighting) setEmissive(v float32) {
	rl.SetShaderValue(l.instanced, l.emissiveLoc, []float32{v}, rl.ShaderUniformFloat)
}

func loadLighting(q Quality) (*lighting, error) {
	l := &lighting{plain: rl.LoadShaderFromMemory(litVS, litFS)}
	if q == QualityClassic {
		l.instanced = rl.LoadShaderFromMemory(litInstancedVS, litFS)
	} else { // look.go: every unit, old primitives included, goes through the look's materials
		l.instanced = rl.LoadShaderFromMemory(lookUnitVS, lookFS(q, "#define UNIT", lookLib, lookUnitFS))
		l.directLoc = rl.GetShaderLocation(l.instanced, "direct")
		l.look = true
	}
	if !rl.IsShaderValid(l.plain) || !rl.IsShaderValid(l.instanced) {
		return nil, fmt.Errorf("client: lit shaders failed to compile (see raylib log)")
	}
	for i, sh := range []rl.Shader{l.plain, l.instanced} {
		rl.SetShaderValue(sh, rl.GetShaderLocation(sh, "emissive"), []float32{0}, rl.ShaderUniformFloat)
		l.locs[i] = sceneLocs{
			sunPos:        rl.GetShaderLocation(sh, "sunPos"),
			sunRadius:     rl.GetShaderLocation(sh, "sunRadius"),
			ambient:       rl.GetShaderLocation(sh, "ambient"),
			occluders:     rl.GetShaderLocation(sh, "occluders"),
			occluderCount: rl.GetShaderLocation(sh, "occluderCount"),
			opening:       rl.GetShaderLocation(sh, "opening"),
			planetPos:     rl.GetShaderLocation(sh, "planetPos"),
		}
	}
	l.emissiveLoc = rl.GetShaderLocation(l.instanced, "emissive")
	l.useStudio()
	return l, nil
}

func (l *lighting) unload() {
	rl.UnloadShader(l.plain)
	rl.UnloadShader(l.instanced)
}

// borrowedMaterial is a default material using a shader it does not own.
type borrowedMaterial struct {
	rl.Material
	own rl.Shader // the default shader it came with, restored before unloading
}

func newBorrowedMaterial(sh rl.Shader) borrowedMaterial {
	m := rl.LoadMaterialDefault()
	b := borrowedMaterial{Material: m, own: m.Shader}
	b.Shader = sh
	return b
}

// unload frees the material without unloading the borrowed shader
// (rl.UnloadMaterial unloads any non-default shader it holds).
func (b *borrowedMaterial) unload() {
	b.Shader = b.own
	rl.UnloadMaterial(b.Material)
}
