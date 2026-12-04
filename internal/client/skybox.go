package client

import (
	"fmt"
	"math"
)

// SK1: procedural galaxy skybox. Pure generator, no raylib: skyPixel gives
// the colour of one texel of an equirectangular map, baked once at startup
// (skyboxdraw.go).

const (
	// skyStrength is the one knob for the sky's overall brightness: no
	// channel of any texel exceeds it (0.18 = ~18% of full white).
	skyStrength = 0.18
	// skySeed is fixed so the sky is the same every run and every restart.
	skySeed uint32 = 0x5EED51C1
	// skyStarCount is the number of single-pixel stars (drawn as points,
	// not baked, so they stay crisp).
	skyStarCount = 6000
	// skyStarAlphaMin and skyStarAlphaMax bound each star's opacity; alphas
	// are weighted toward the faint end.
	skyStarAlphaMin, skyStarAlphaMax = 0.02, 0.10
)

func skyHash(x, y, z int, seed uint32) float64 {
	h := uint32(x)*0x8da6b343 ^ uint32(y)*0xd8163841 ^ uint32(z)*0xcb1ab31f ^ seed
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	h *= 0x297a2d39
	h ^= h >> 15
	return float64(h) / 4294967296
}

// skyVS/skyFSFmt are the sky shader: the Milky Way band and nebulae are procedural
// noise on the unit view direction, so there is no texture, seam or pole
// pinching. Every channel is capped at skyStrength.
const skyVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
out vec3 dir;
void main() {
    dir = vertexPosition;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const skyFSFmt = `#version 330
in vec3 dir;
out vec4 finalColor;
const uint SEED = %du;
const float STRENGTH = %g;
float hash(ivec3 p, uint s) {
    uvec3 q = uvec3(p) * uvec3(0x8da6b343u, 0xd8163841u, 0xcb1ab31fu);
    uint h = q.x ^ q.y ^ q.z ^ SEED ^ s;
    h ^= h >> 15; h *= 0x2c1b3c6du; h ^= h >> 12; h *= 0x297a2d39u; h ^= h >> 15;
    return float(h) / 4294967296.0;
}
float noise(vec3 p, uint s) {
    ivec3 i = ivec3(floor(p));
    vec3 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);
    float c[8];
    for (int k = 0; k < 8; k++) c[k] = hash(i + ivec3(k & 1, (k >> 1) & 1, k >> 2), s);
    return mix(mix(mix(c[0], c[1], f.x), mix(c[2], c[3], f.x), f.y),
               mix(mix(c[4], c[5], f.x), mix(c[6], c[7], f.x), f.y), f.z);
}
float fbm(vec3 p, int oct, uint s) {
    float sum = 0.0, amp = 0.5, norm = 0.0;
    for (int i = 0; i < oct; i++) {
        sum += amp * noise(p, s + uint(i) * 7919u);
        norm += amp; p *= 2.03; amp *= 0.5;
    }
    return sum / norm;
}
void main() {
    vec3 d = normalize(dir);
    float dd = dot(d, vec3(0.30, 0.86, 0.41));
    float band = exp(-(dd * dd) / (2.0 * 0.16 * 0.16));
    float patch = fbm(d * 3.0, 4, 0u);
    float dust = smoothstep(0.5, 0.7, fbm(d * 6.0 + vec3(9.0, 0.0, 0.0), 3, 11u));
    float mw = band * (0.35 + 0.65 * patch) * (1.0 - 0.7 * dust);
    vec3 bc = d - vec3(0.8, 0.1, 0.5);
    float core = exp(-dot(bc, bc) * 3.0);
    mw = min(1.0, mw * (0.55 + 0.6 * core));
    vec3 col = vec3(0.85, 0.82, 0.95) * mw;
    float cloud = smoothstep(0.5, 0.78, fbm(d * 2.0 + vec3(3.0, 0.0, 0.0), 5, 101u)) * 0.55;
    float t = fbm(d * 1.3 + vec3(0.0, 5.0, 0.0), 2, 202u) * 3.0;
    // Muted tints: dusky blue, purple, teal.
    col += cloud * max(0.0, 1.0 - abs(t - 0.5)) * vec3(0.25, 0.35, 0.80);
    col += cloud * max(0.0, 1.0 - abs(t - 1.5)) * vec3(0.55, 0.28, 0.75);
    col += cloud * max(0.0, 1.0 - abs(t - 2.5)) * vec3(0.15, 0.62, 0.62);
    finalColor = vec4(min(col, vec3(1.0)) * STRENGTH, 1.0);
}
`

// skyFS bakes the constants into the fragment shader source.
func skyFS() string { return fmt.Sprintf(skyFSFmt, skySeed, skyStrength) }

// skyStar is one star: a unit direction, a tint and an opacity.
type skyStar struct {
	dir     [3]float64
	r, g, b uint8
	alpha   float64
}

// skyStars returns n stars spread uniformly over the sphere, with alpha in
// [skyStarAlphaMin, skyStarAlphaMax] (squared weighting: mostly faint).
func skyStars(n int, seed uint32) []skyStar {
	out := make([]skyStar, n)
	for i := range out {
		z := 2*skyHash(i, 1, 0, seed) - 1
		lon := 2 * math.Pi * skyHash(i, 2, 0, seed)
		rr := math.Sqrt(1 - z*z)
		u := skyHash(i, 3, 0, seed)
		warm := skyHash(i, 4, 0, seed)
		q := func(c float64) uint8 { return uint8(math.Round(c * 255)) }
		out[i] = skyStar{
			dir: [3]float64{rr * math.Cos(lon), z, rr * math.Sin(lon)},
			r:   q(0.85 + 0.15*warm), g: q(0.92), b: q(1 - 0.15*warm),
			alpha: skyStarAlphaMin + (skyStarAlphaMax-skyStarAlphaMin)*u*u,
		}
	}
	return out
}
