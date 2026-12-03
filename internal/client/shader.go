package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// One lighting model for everything: a fixed sun, Lambert diffuse plus an
// ambient floor. Two vertex shaders feed the same fragment shader: a plain one
// for meshes drawn with DrawMesh (planets) and an instanced one for
// DrawMeshInstanced (units, structures, metal spots). raylib binds the names
// used here (vertexPosition, vertexNormal, vertexColor, instanceTransform,
// mvp, matModel, colDiffuse) to its shader locations automatically.

// sunDir points toward the sun, in world space.
var sunDir = mathx.V3(0.6, 0.5, 0.62).Norm()

const litVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragNormal;
out vec4 fragColor;
void main() {
    fragNormal = mat3(matModel) * vertexNormal;
    fragColor = vertexColor;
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
void main() {
    // Inverse-transpose keeps normals right under the non-uniform chassis scales.
    fragNormal = transpose(inverse(mat3(instanceTransform))) * vertexNormal;
    fragColor = vec4(1.0);
    gl_Position = mvp * instanceTransform * vec4(vertexPosition, 1.0);
}
`

const litFS = `#version 330
in vec3 fragNormal;
in vec4 fragColor;
uniform vec4 colDiffuse;
uniform vec3 sunDir;
out vec4 finalColor;
void main() {
    float light = 0.3 + 0.7 * max(dot(normalize(fragNormal), sunDir), 0.0);
    finalColor = vec4(fragColor.rgb * colDiffuse.rgb * light, fragColor.a * colDiffuse.a);
}
`

// lighting holds the two shaders. Materials borrow them; lighting owns them.
type lighting struct {
	plain, instanced rl.Shader
}

func loadLighting() (*lighting, error) {
	l := &lighting{
		plain:     rl.LoadShaderFromMemory(litVS, litFS),
		instanced: rl.LoadShaderFromMemory(litInstancedVS, litFS),
	}
	if !rl.IsShaderValid(l.plain) || !rl.IsShaderValid(l.instanced) {
		return nil, fmt.Errorf("client: lit shaders failed to compile (see raylib log)")
	}
	sun := []float32{float32(sunDir.X), float32(sunDir.Y), float32(sunDir.Z)}
	for _, sh := range []rl.Shader{l.plain, l.instanced} {
		rl.SetShaderValue(sh, rl.GetShaderLocation(sh, "sunDir"), sun, rl.ShaderUniformVec3)
	}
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
