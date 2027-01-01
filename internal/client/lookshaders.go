package client

import "strings"

// Shaders of the graphics look test (look.go). One set of sources serves both
// levels: LOW compiles out the shadow maps, detail textures and reflections,
// and tone maps in the shader because it draws straight to the window.

const lookLib = `
uniform vec3 camPos;
uniform vec3 sunPos;      // system coordinates
uniform float sunRadius;
uniform vec3 planetPos;   // center of the body being lit
uniform vec4 occluders[4]; // eclipses, as in litFS
uniform float occluderCount;
uniform float ambient;    // night-side floor
uniform float field;      // 1 in a match: dusty air, worn paint, dry ground. 0 in the menus: clean colors
uniform float direct;     // 1 = write display color (previews, Low), 0 = write light (High)
uniform mat4 shadowVP0;
uniform mat4 shadowVP1;
uniform sampler2D shadowMap0;
uniform sampler2D shadowMap1;
uniform vec4 shadowInfo;  // texel world size x2, map size, on
uniform sampler2D detailMap; // R scratches, G blotches, B streaks, A fine bump
uniform float time;
uniform vec4 lampAt[8];   // explosions and muzzle flashes: place, reach
uniform vec4 lampCol[8];  // and its softness (lamp.soft), squared
uniform float lampN;

const float PI = 3.14159265;
vec3 toLinear(vec3 c) { return pow(max(c, 0.0), vec3(2.2)); }

// ACES filmic curve (Stephen Hill's fit), then display gamma.
vec3 tone(vec3 c) {
    c *= 1.12;
    c = mat3(0.59719, 0.07600, 0.02840, 0.35458, 0.90834, 0.13383, 0.04823, 0.01566, 0.83777) * c;
    vec3 a = c * (c + 0.0245786) - 0.000090537;
    vec3 b = c * (0.983729 * c + 0.4329510) + 0.238081;
    c = mat3(1.60475, -0.10208, -0.00327, -0.53108, 1.10813, -0.07276, -0.07367, -0.00605, 1.07602) * (a / b);
    return pow(clamp(c, 0.0, 1.0), vec3(1.0 / 2.2));
}
vec4 outColor(vec3 light, float a) { return vec4(direct > 0.5 ? tone(light) : light, a); }

float eclipse(vec3 p, vec3 L, float dist) {
    float ang = sunRadius / dist, s = 1.0;
    for (int i = 0; i < 4; i++) {
        if (float(i) >= occluderCount) break;
        vec3 c = occluders[i].xyz - p;
        float r = occluders[i].w, t = dot(c, L);
        if (t <= 0.0 || length(c) < 1.2 * r) continue;
        float w = max(t * ang * 0.5, 0.03 * r);
        s *= smoothstep(r - w, r + w, length(c - L * t));
    }
    return s;
}

float ign(vec2 p) { return fract(52.9829189 * fract(dot(p, vec2(0.06711056, 0.00583715)))); }

#ifndef LOW
const vec2 disk[12] = vec2[12](vec2(0.962, -0.195), vec2(0.519, 0.767), vec2(-0.696, 0.457), vec2(-0.792, -0.598), vec2(0.185, -0.893),
    vec2(-0.326, -0.406), vec2(-0.840, -0.074), vec2(-0.203, 0.621), vec2(0.473, -0.480), vec2(0.507, 0.064),
    vec2(0.896, 0.412), vec2(-0.322, -0.933));
float tapShadow(sampler2D map, mat4 vp, vec3 p, float spread, out float inside) {
    vec4 h = vp * vec4(p, 1.0);
    vec3 q = h.xyz / h.w * 0.5 + 0.5;
    vec2 m = abs(q.xy - 0.5) * 2.0;
    inside = 1.0 - smoothstep(0.88, 0.98, max(m.x, m.y));
    if (inside <= 0.0 || q.z >= 1.0) return 1.0;
    float a = ign(gl_FragCoord.xy) * 6.2831853, c = cos(a), s = sin(a), lit = 0.0;
    for (int i = 0; i < 12; i++) {
        vec2 o = vec2(disk[i].x * c - disk[i].y * s, disk[i].x * s + disk[i].y * c) * spread / shadowInfo.z;
        lit += step(q.z - 0.00006, textureLod(map, q.xy + o, 0.0).r);
    }
    return lit / 12.0;
}
#endif

// sunShadow is how much sun reaches p past other units and the ground.
float sunShadow(vec3 p, vec3 n, vec3 L) {
    if (shadowInfo.w < 0.5) return 1.0;
#ifdef LOW
    // One map with only the units in it, for the ground and the sea.
    vec4 h = shadowVP0 * vec4(p, 1.0);
    vec3 q = h.xyz / h.w * 0.5 + 0.5;
    vec2 m = abs(q.xy - 0.5) * 2.0, t = q.xy * shadowInfo.z - 0.5, f = fract(t);
    float inside = 1.0 - smoothstep(0.85, 0.98, max(m.x, m.y));
    if (inside <= 0.0) return 1.0;
    ivec2 i = ivec2(floor(t)), last = ivec2(shadowInfo.z - 1.0);
    vec4 d = vec4(texelFetch(shadowMap0, clamp(i, ivec2(0), last), 0).r, texelFetch(shadowMap0, clamp(i + ivec2(1, 0), ivec2(0), last), 0).r,
        texelFetch(shadowMap0, clamp(i + ivec2(0, 1), ivec2(0), last), 0).r, texelFetch(shadowMap0, clamp(i + ivec2(1, 1), ivec2(0), last), 0).r);
    d = step(vec4(q.z), d);
    return 1.0 - inside * (1.0 - mix(mix(d.x, d.y, f.x), mix(d.z, d.w, f.x), f.y));
#else
    float slope = 1.0 - clamp(dot(n, L), 0.0, 1.0);
    float in0, in1;
    float s0 = tapShadow(shadowMap0, shadowVP0, p + n * shadowInfo.x * (1.2 + 3.0 * slope), 2.6, in0);
    if (in0 >= 1.0) return s0;
    float s1 = tapShadow(shadowMap1, shadowVP1, p + n * shadowInfo.y * (1.2 + 3.0 * slope), 1.7, in1);
    return mix(mix(1.0, s1, in1), s0, in0);
#endif
}

// lowSky is how much sky reaches Low's ground in a shadow: it has no contact
// shadows, so the shadow itself has to be darker there.
float lowSky(float shade) { return mix(0.4, 1.0, shade); }

// sides drops the sides of a three-sided texture that hardly show, so that most
// places read it once, and sided reads what is left at mipmap l.
vec3 sides(vec3 b) { b = max(b - 0.07, 0.0); return b / (b.x + b.y + b.z); }
vec4 sided(sampler2D t, vec3 p, vec3 b, float l) {
    vec4 c = vec4(0.0);
    if (b.x > 0.0) c += textureLod(t, p.zy, l) * b.x;
    if (b.y > 0.0) c += textureLod(t, p.xz, l) * b.y;
    if (b.z > 0.0) c += textureLod(t, p.xy, l) * b.z;
    return c;
}

// wide reads the blotches for a pattern that is seen from afar, at p, which should
// have strayed (lookStray). b is from sides. Every side has its own part of the
// texture, or the pattern would be mirrored where two sides meet.
float wide(vec3 p, vec3 b, float l) {
    float c = 0.0;
    if (b.x > 0.0) c += textureLod(detailMap, p.zy, l).g * b.x;
    if (b.y > 0.0) c += textureLod(detailMap, p.xz + vec2(0.37, 0.61), l).g * b.y;
    if (b.z > 0.0) c += textureLod(detailMap, p.yx + vec2(0.71, 0.23), l).g * b.z;
    return c;
}
// wideAuto does the same where the card picks the mipmap.
float wideAuto(vec3 p, vec3 b) {
    return texture(detailMap, p.zy).g * b.x + texture(detailMap, p.xz + vec2(0.37, 0.61)).g * b.y + texture(detailMap, p.yx + vec2(0.71, 0.23)).g * b.z;
}
// Two copies of which one is turned like this have no repeat in common.
const mat3 turned = mat3(0.36, 0.48, -0.80, -0.80, 0.60, 0.0, 0.48, 0.64, 0.60);
vec3 sidesAt(vec3 up) { vec3 b = pow(abs(up), vec3(6.0)); return sides(b / (b.x + b.y + b.z)); }

// patches is about 0..1 in patches that never repeat: the smaller copy covers 1/k world units.
float patches(vec3 p, vec3 up, float k, float size) {
    return 0.5 + 0.80 * (wide(p * k, sidesAt(up), size + log2(k)) - 0.5) + 0.60 * (wide(turned * p * k * 0.62, sidesAt(turned * up), size + log2(k) - 0.69) - 0.5);
}

// cloudAt is how thick the cloud is over a point given by its up direction.
float cloudAt(vec3 up) {
    vec3 b = pow(abs(up), vec3(4.0)); b /= b.x + b.y + b.z;
    vec3 p = up * 1.15 + time * 0.0006, q = up * 4.1 - time * 0.0011, r = up * 13.0;
    if (field > 0.5) {
        float l = log2(max(length(fwidth(up)) * float(textureSize(detailMap, 0).x), 1e-6)) - 0.5;
        b = sides(b);
        float n = wide(p, b, l + 0.2) * 0.58 + wide(q, b, l + 2.04) * 0.30;
#ifdef UNIT
        n += 0.06; // on a unit nobody sees its finest shapes
#else
        n += wide(r, b, l + 3.7) * 0.12;
#endif
        return smoothstep(0.50, 0.74, n);
    }
    float n = wideAuto(p, b) * 0.58 + wideAuto(q, b) * 0.30 + wideAuto(r, b) * 0.12;
    return smoothstep(0.50, 0.74, n);
}

// weather is the cloud seen from orbit: torn banks and thin veils, with clear land between.
float weather(vec3 up) {
    vec3 b = pow(abs(up), vec3(4.0)); b /= b.x + b.y + b.z;
    vec3 w = up + 0.085 * sin(up.yzx * 5.6 + 1.3) + 0.030 * sin(up.zxy * 13.0);
    float n = 0.0, k = 1.15, a = 0.50;
    for (int i = 0; i < 4; i++) {
        vec3 p = w * k * vec3(1.0, 1.25, 1.0) + float(i) * 0.37;
        n += a * (texture(detailMap, p.zy).g * b.x + texture(detailMap, p.xz).g * b.y + texture(detailMap, p.xy).g * b.z);
        w = mat3(0.36, 0.48, -0.80, -0.80, 0.60, 0.0, 0.48, 0.64, 0.60) * w; b = b.yzx * 0.5 + b * 0.5; // turned each time, or the texture's rows show
        k *= 2.7; a *= 0.5;
    }
    float x = smoothstep(0.53, 0.80, n / 0.9375);
    return x * x * 0.55 + 0.45 * smoothstep(0.63, 0.82, n / 0.9375);
}

// slantSize picks the size (mipmap) of a generated texture (all are as big as
// detailMap) for a surface at place p, for coordinates p; add log2(k) for p * k.
// Seen at a slant, a pixel covers a strip of the surface. The card's own choice
// goes by the strip's length and blurs. This goes by its width, up to a strip
// five times as long as wide, and half a size finer still: High's extra pixels
// average the rest.
float slantSize(vec3 p) {
    vec3 x = dFdx(p), y = dFdy(p), c = cross(x, y);
    float a = dot(x, x) + dot(y, y), area = dot(c, c);
    float most = 0.5 * (a + sqrt(max(a * a - 4.0 * area, 0.0))); // the strip's length, squared
    return 0.5 * log2(max(max(area / max(most, 1e-20), most * 0.04), 1e-12)) + log2(float(textureSize(detailMap, 0).x)) - 0.5;
}

struct Sky { vec3 L; vec3 up; vec3 sun; float day; float open; };
uniform float opening; // how much daylight a match begins with where the sun isn't (openingLight in sun.go)

Sky skyAt(vec3 p) {
    Sky s;
    vec3 to = sunPos - p;
    float d = max(length(to), 1e-3);
    s.L = to / d;
    s.up = normalize(p - planetPos);
    float h = dot(s.up, s.L);
    s.day = smoothstep(-0.12, 0.25, h);
    s.open = opening * (1.0 - s.day);
    s.day += s.open;
    float low = 1.0 - smoothstep(0.0, 0.45, h); // the sun reddens near the horizon
    s.sun = mix(mix(vec3(1.0, 0.945, 0.86), vec3(1.0, 0.92, 0.80), field), mix(vec3(1.0, 0.56, 0.28), vec3(1.0, 0.60, 0.34), field), low * 0.75) * (4.6 + 0.1 * field) * smoothstep(-0.06, 0.12, h);
    s.sun *= eclipse(p, s.L, d);
#ifndef LOW
    if (direct < 0.5) s.sun *= 1.0 - 0.48 * cloudAt(normalize(s.up + s.L * 0.12)); // cloud shadows drift over the ground
#endif
    return s;
}

// skyLight is the light arriving from direction d: a blue dome, a bright
// horizon and light bounced off the ground, blurred by roughness.
vec3 skyLight(Sky s, vec3 d, float rough) {
    float y = dot(d, s.up);
    float w = mix(0.03, 0.9, rough);
    vec3 zen = vec3(0.20, 0.36, 0.72), hor = vec3(0.66, 0.78, 0.92), gnd = vec3(0.155, 0.150, 0.105);
    if (field > 0.5) { zen = vec3(0.24, 0.33, 0.46); hor = vec3(0.68, 0.71, 0.72); gnd = vec3(0.120, 0.108, 0.086); }
    vec3 dome = mix(hor, zen, pow(clamp(y, 0.0, 1.0), mix(0.45, 0.8, rough)));
    vec3 c = mix(gnd, dome, smoothstep(-w, w, y));
    c += vec3(1.0, 0.85, 0.62) * 0.55 * pow(max(dot(d, s.L), 0.0), mix(24.0, 2.0, rough)) * (1.0 - 0.5 * rough);
    vec3 night = vec3(0.50, 0.66, 1.0) * ambient * 3.2; // moonlight: dark, but you can still play
    return c * 0.92 * s.day + night * mix(0.5, 1.0, smoothstep(-0.5, 0.5, y));
}

// moonlight is what falls on the night side from somewhere up high, on top of
// the night sky: blue, and stronger on what faces it, so that hills, trees and
// units keep their shape in the dark. Colors pale in it. moonshine is how much light
// and how pale.
uniform vec2 moonshine;
vec3 aboveNight(Sky s) { return normalize(s.up + vec3(0.42, 0.0, 0.42)); }
vec3 moonlight(Sky s, vec3 n, vec3 dif) {
    vec3 M = aboveNight(s);
    float w = dot(n, M) * 0.5 + 0.5;
    return mix(dif, vec3(dot(dif, vec3(0.3, 0.59, 0.11))), moonshine.y) * vec3(0.46, 0.64, 1.0) * moonshine.x * w * w * (1.0 - s.day);
}

// openingSun is daylight from there while a match begins, as strong as the sun's.
vec3 openingSun(Sky s, vec3 n, vec3 dif) {
    return dif / PI * vec3(1.0, 0.935, 0.84) * 4.4 * max(dot(n, aboveNight(s)), 0.0) * s.open;
}

// surface is the light leaving a point: sun through a GGX lobe, plus the sky.
vec3 surface(Sky s, vec3 p, vec3 n, vec3 albedo, float metal, float rough, float ao, float shade) {
    vec3 V = normalize(camPos - p);
    float nl = max(dot(n, s.L), 0.0), nv = max(dot(n, V), 1e-3);
    vec3 f0 = mix(vec3(0.04), albedo, metal), dif = albedo * (1.0 - metal);
    vec3 H = normalize(V + s.L);
    float nh = max(dot(n, H), 0.0), vh = max(dot(V, H), 0.0);
    float a = max(rough * rough, 0.012), a2 = a * a;
    float den = nh * nh * (a2 - 1.0) + 1.0;
    float D = a2 / (PI * den * den);
    float k = (rough + 1.0) * (rough + 1.0) / 8.0;
    float G = 1.0 / ((nl * (1.0 - k) + k) * (nv * (1.0 - k) + k) * 4.0);
    vec3 F = f0 + (1.0 - f0) * pow(1.0 - vh, 5.0);
    vec3 c = (dif * (1.0 - F) / PI + min(D * G, 60.0) * F) * s.sun * nl * shade;
    c += (dif * skyLight(s, n, 1.0) * 0.62 + moonlight(s, n, dif) + openingSun(s, n, dif)) * ao;
    vec4 r = rough * vec4(-1.0, -0.0275, -0.572, 0.022) + vec4(1.0, 0.0425, 1.04, -0.04);
    float a4 = min(r.x * r.x, exp2(-9.28 * nv)) * r.x + r.y;
    vec2 ab = vec2(-1.04, 1.04) * a4 + r.zw;
    float so = clamp(pow(nv + ao, exp2(-16.0 * rough - 1.0)) - 1.0 + ao, 0.0, 1.0);
    c += skyLight(s, reflect(-V, n), rough) * (f0 * ab.x + ab.y) * so * mix(0.62, 1.0, shade);
    for (int i = 0; i < 8; i++) {
        if (float(i) >= lampN) break;
        vec3 d = lampAt[i].xyz - p;
        float dd = dot(d, d), w = max(1.0 - dd / (lampAt[i].w * lampAt[i].w), 0.0);
        if (w <= 0.0) continue;
        d *= inversesqrt(dd);
        float sp = pow(max(dot(n, normalize(V + d)), 0.0), mix(90.0, 6.0, rough));
        if (lampCol[i].a > 0.0) { // a small sun: it makes what stands before it dark, and its edges bright
            w *= sqrt(lampCol[i].a / (lampCol[i].a + dd));
            c += (dif / PI * max(dot(n, d), 0.0) + f0 * sp * 0.6 + (0.05 + 0.25 * dif) * pow(1.0 - nv, 4.0) * smoothstep(0.1, 0.9, -dot(V, d))) * lampCol[i].rgb * w * w;
            continue;
        }
        c += (dif / PI * max(dot(n, d) * 0.8 + 0.2, 0.0) + f0 * sp * 0.6) * lampCol[i].rgb * w * w;
    }
    return c;
}

// aloft is 1 where p is seen from so far up that the ground reads as a map:
// colors get cleaner there and fine texture gives way to its average.
float aloft(vec3 p) { return smoothstep(220.0, 700.0, length(camPos - p)); }
vec3 vivid(vec3 c, float k) { return max(mix(vec3(dot(c, vec3(0.3, 0.59, 0.11))), c, 1.0 + k * mix(1.0, -0.35, field)), 0.0); }

// fogged is c under the fog of war; seen passes 0.5 at the edge of sight.
vec3 fogged(vec3 c, float seen) {
    float g = dot(c, vec3(0.3, 0.59, 0.11));
    return mix(mix(c, vec3(g), 0.5) * 0.40, c, smoothstep(0.40, 0.60, seen));
}

// haze is the air between the camera and p.
vec3 haze(Sky s, vec3 c, vec3 p) {
    float d = length(camPos - p);
    float f = 1.0 - exp(-min(d, 300.0) * 0.00075); // only so much air, however far up the camera is
#ifdef LOW
    if (field > 0.5) return mix(c, vec3(0.60, 0.62, 0.61) * s.day, f * 1.2 * (1.0 - 0.86 * aloft(p)));
#else
    if (field > 0.5) { // dusty: thicker with distance, and warm toward the sun
        vec3 to = (p - camPos) / max(d, 1e-3);
        float k = 1.0 - exp(-min(d, 420.0) * 0.0022);
        k *= mix(1.0, 0.30, smoothstep(0.15, 0.75, abs(dot(to, s.up)))); // straight down there is little of it
        vec3 air = vec3(0.56, 0.59, 0.60) + vec3(1.0, 0.72, 0.42) * 0.42 * pow(max(dot(to, s.L), 0.0), 5.0);
        return mix(c, air * s.day, k * 0.80 * (1.0 - 0.86 * aloft(p)));
    }
#endif
    return mix(c, vec3(0.50, 0.64, 0.86) * 0.95 * s.day, f * 0.85 * (1.0 - 0.75 * aloft(p)));
}
`

// lookWeather lays the clouds over the land and the sea when they are seen from
// orbit. Units are drawn after them, on top.
const lookWeather = `
uniform float veil; // how much they hide: thin enough to read the ground through, 0 without air
float weatherAt(vec3 p, vec3 up) {
    float f = smoothstep(420.0, 900.0, length(camPos - p)) * veil;
    return f > 0.0 ? weather(up) * f : 0.0;
}
vec3 weatherLight(Sky s, vec3 up) {
    vec3 sun = s.sun / (1.0 - 0.48 * cloudAt(normalize(up + s.L * 0.12))); // nothing shades the clouds
    return vec3(0.86, 0.88, 0.90) * (sun * max(dot(up, s.L), 0.0) * 0.30 + skyLight(s, up, 1.0) * 0.55);
}
`

const lookUnitVS = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
in vec2 vertexTexCoord;
in vec2 vertexTexCoord2;
in mat4 instanceTransform;
uniform mat4 mvp;
out vec3 fragNormal;
out vec4 fragColor;
out vec3 fragPos;
out vec3 fragLocal;  // object space, in world units
flat out vec3 fragAxisX;
flat out vec3 fragAxisY;
flat out vec3 fragAxisZ;
out vec2 wearIn;     // edge wear, blocked sky
out vec2 surfIn;     // metalness (2 + glow for lights), roughness - 0.5
flat out float fragSeed;
flat out float fragHurt;
flat out float fragBuild; // 0 = finished
flat out vec3 fragOwner; // paint
uniform vec4 colDiffuse;
uniform vec3 teams[33]; // numOwners
out float fragOver;  // height above what is built so far, model units
void main() {
    // The bottom row of the matrix is per-unit data (lookunits.go).
    mat3 m = mat3(instanceTransform);
    fragBuild = instanceTransform[0][3];
    fragHurt = instanceTransform[1][3];
    fragSeed = instanceTransform[2][3];
    fragOver = vertexPosition.y - (fragBuild - (fragBuild > 200.0 ? 300.0 : 100.0));
    fragPos = m * vertexPosition + instanceTransform[3].xyz;
    fragNormal = mat3(cross(m[1], m[2]), cross(m[2], m[0]), cross(m[0], m[1])) * vertexNormal; // right for stretched parts too
    float team = instanceTransform[3][3];
    fragOwner = team > 1.5 ? teams[int(team - 1.5)] : colDiffuse.rgb;
    fragLocal = vertexPosition * vec3(length(m[0]), length(m[1]), length(m[2]));
    fragAxisX = normalize(m[0]); fragAxisY = normalize(m[1]); fragAxisZ = normalize(m[2]);
    fragColor = vertexColor;
    wearIn = vertexTexCoord;
    surfIn = vertexTexCoord2;
    gl_Position = mvp * vec4(fragPos, 1.0);
}
`

// Units are in field gear: worn camouflage over armor plates, with the side's
// color on some of the plates and in the lamps. From far away, where plates are
// smaller than a pixel, the color covers most of the unit.
const lookUnitFS = `
#ifndef LOW
float h21(vec2 p) { vec3 q = fract(vec3(p.xyx) * 0.1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
// plating cuts a surface into armor plates of different sizes. p is in world
// units, px how many of them a pixel covers. Returns the seam, how close to one
// it is (worn edges), the bolts, and the plate's own number.
vec4 plating(vec2 p, float px) {
    const float BIG = 3.4;
    if (px > 0.45) return vec4(0.0, 0.0, 0.0, 0.5);
    vec2 g = floor(p / BIG), f = fract(p / BIG);
    float h = h21(g + 3.7);
    vec2 cut = h < 0.30 ? vec2(2.0, 1.0) : (h < 0.60 ? vec2(1.0, 2.0) : (h < 0.82 ? vec2(2.0, 2.0) : vec2(3.0, 1.0)));
    vec2 q = f * cut, c = fract(q), id = g * 5.0 + floor(q);
    vec2 e = (0.5 - abs(c - 0.5)) * BIG / cut; // to the seam, in world units
    float d = min(e.x, e.y), show = 1.0 - smoothstep(0.10, 0.45, px);
    float line = (1.0 - smoothstep(0.020, 0.020 + max(px, 0.02), d)) * min(1.0, 0.055 / max(px, 0.02)) * show;
    float near = exp(-d * 5.5) * show;
    vec2 b = abs(fract(p / 0.62 + 0.5) - 0.5) * 0.62;
    float bolt = (1.0 - smoothstep(0.045, 0.045 + max(px, 0.02), length(vec2(e.x < e.y ? e.x - 0.20 : b.x, e.x < e.y ? b.y : e.y - 0.20)))) * (1.0 - smoothstep(0.03, 0.12, px)) * step(0.45, h21(id + 9.0));
    return vec4(line, near, bolt, mix(h21(id), 0.5, smoothstep(0.25, 0.45, px)));
}
#endif
in vec3 fragNormal;
in vec4 fragColor;
in vec3 fragPos;
in vec3 fragLocal;
flat in vec3 fragAxisX;
flat in vec3 fragAxisY;
flat in vec3 fragAxisZ;
in vec2 wearIn;
in vec2 surfIn;
flat in float fragSeed;
flat in float fragHurt;
flat in float fragBuild;
in float fragOver;
flat in vec3 fragOwner;
uniform vec4 colDiffuse;
uniform float emissive;
uniform float plainMesh; // 1 = an old primitive, whose texture coordinates mean something else
out vec4 finalColor;
void main() {
    vec2 fragWear = plainMesh > 0.5 ? vec2(0.0) : wearIn;
    vec2 fragSurf = plainMesh > 0.5 ? vec2(0.0) : surfIn;
    vec3 n = normalize(fragNormal);
    if (fragBuild > 200.0) { // rising on a factory's pad (assembly.go): light, up to the height it is built
        if (fragOver > 0.0) discard;
        vec3 V = normalize(camPos - fragPos);
        float rim = pow(1.0 - abs(dot(n, V)), 1.6);
        float band = smoothstep(0.5, 0.8, abs(fract(fragLocal.y * 1.3 - time * 0.8) * 2.0 - 1.0));
        float edge = smoothstep(-0.11, 0.0, fragOver);
        float a = clamp(0.42 + 0.45 * rim + 0.18 * band + 0.6 * smoothstep(0.35, 0.9, wearIn.x) + edge, 0.0, 1.0);
        if (a < ign(gl_FragCoord.xy)) discard;
        vec3 tint = mix(toLinear(fragOwner), vec3(0.10, 0.62, 0.95), 0.45);
        finalColor = outColor(tint * (0.5 + 1.1 * rim + 0.45 * band) + vec3(0.55, 0.95, 1.0) * 2.6 * edge * edge, 1.0);
        return;
    }
    if (fragBuild > 0.5 && fragOver > 0.0) { // not built yet: a projection of what will stand here
        vec3 V = normalize(camPos - fragPos);
        float rim = pow(1.0 - abs(dot(n, V)), 2.0);
        float band = smoothstep(0.55, 0.75, abs(fract(fragLocal.y * 0.9 - time * 0.35) * 2.0 - 1.0));
        float seam = smoothstep(0.35, 0.9, wearIn.x);
        float a = clamp(0.07 + 0.55 * rim + 0.16 * band + 0.6 * seam, 0.0, 0.9);
        if (a < ign(gl_FragCoord.xy)) discard;
        vec3 tint = toLinear(fragOwner);
        finalColor = outColor(tint * 0.9 + vec3(0.10, 0.16, 0.22), 1.0);
        return;
    }
    float team = fragColor.a;
    vec3 owner = toLinear(fragOwner);
    owner = mix(owner, vec3(dot(owner, vec3(0.33))), 0.16) * 0.92; // paint, not a pure screen color
    vec3 albedo = toLinear(fragColor.rgb) * mix(vec3(1.0), owner, team);
    float metal = min(fragSurf.x, 1.0), rough = clamp(fragSurf.y + 0.5, 0.05, 1.0);
    float glow = max(fragSurf.x - 2.0, 0.0);
    if (fragSurf.x >= 1.99) metal = 0.0;
    float ao = 1.0 - fragWear.y;
    Sky s = skyAt(fragPos);
    float unitFar = smoothstep(60.0, 270.0, length(camPos - fragPos));
    vec3 own = toLinear(fragOwner), given = toLinear(fragColor.rgb);
    float second = 1.0 - smoothstep(0.30, 0.50, dot(given, vec3(0.333))); // the darker of a model's two paints
#ifndef LOW
    vec3 ln = vec3(dot(n, fragAxisX), dot(n, fragAxisY), dot(n, fragAxisZ)), pa = abs(ln) * vec3(1.0, 1.04, 1.09); // (a slanted plate must not flicker between two sides)
    vec2 pp = pa.x > pa.y && pa.x > pa.z ? fragLocal.zy : (pa.y > pa.z ? fragLocal.xz : fragLocal.xy);
    float size = slantSize(fragLocal);
    vec4 plate = plainMesh > 0.5 ? vec4(0.0, 0.0, 0.0, 0.5) : plating(pp, length(fwidth(fragLocal)));
    float blot = smoothstep(0.47, 0.53, textureLod(detailMap, pp * 0.021 + fragSeed * 2.3, size - 5.57).g);
#endif
    if (plainMesh < 0.5 && glow <= 0.0) {
#ifdef LOW
        // Plain coats, with the color on every darker part.
        float band = step(abs(fract(fragLocal.z / 9.0 + 0.30) - 0.5), 0.062), marked = max(max(second, band), 0.8 * unitFar);
        albedo = mix(given * 0.30, mix(vec3(0.135, 0.128, 0.094) + own * 0.03, own * (0.36 + 0.18 * own), marked), team);
        rough = mix(rough, 0.7, team);
#else
        vec3 lean = mix(vec3(1.0), own / max(dot(own, vec3(0.2126, 0.7152, 0.0722)), 0.05), 0.11);
        float band = step(abs(fract(fragLocal.z / 9.0 + 0.30) - 0.5), 0.062); // around the hull, so that every unit has some
        float marked = team * max(second * step(0.45, plate.w), (1.0 - second) * max(step(0.87, plate.w), band));
        vec3 mark = own * own * 0.20 + own * 0.42;
        vec3 coat = mix(vec3(0.066, 0.070, 0.050), vec3(0.190, 0.172, 0.128), blot) * lean * mix(1.0, 0.62, second);
        albedo = mix(given * 0.27, coat, team);
        rough = mix(rough, 0.72, team);
        albedo = mix(albedo, vec3(dot(albedo, vec3(0.3, 0.59, 0.11))), (1.0 - team) * 0.35);
        albedo *= 0.82 + 0.36 * plate.w;
        albedo = mix(albedo, mark, marked);
        metal *= 1.0 - marked;
        rough = mix(rough, 0.55, marked);
        albedo = mix(albedo, mark * 1.25, team * unitFar * 0.72);
        metal *= 1.0 - 0.6 * team * unitFar;
#endif
    }
#ifndef LOW
    // Detail from three sides, in object space so it rides along with the unit.
    vec3 bw = pow(abs(ln), vec3(4.0)); bw = sides(bw / (bw.x + bw.y + bw.z));
    vec4 d = sided(detailMap, fragLocal * 0.115 + fragSeed * 3.7, bw, size - 3.12);
    vec4 e = unitFar >= 1.0 ? d : sided(detailMap, fragLocal * 0.41 + fragSeed * 1.3, bw, size - 1.29);
    if (glow <= 0.0) {
        float grime = d.g, scratch = max(d.r, e.r * 0.7);
        // Paint worn off the edges down to bare metal.
        float bare = smoothstep(0.80, 0.98, fragWear.x * 0.78 + (e.g - 0.5) * 0.75 + (e.a - 0.5) * 0.5);
        bare = max(bare, smoothstep(0.62, 0.95, scratch) * 0.35 * step(0.02, 1.0 - metal));
        bare *= 1.0 - metal;
        albedo = mix(albedo, vec3(0.30, 0.295, 0.285), bare);
        metal = mix(metal, 0.9, bare);
        rough = mix(rough, 0.38, bare);
        rough = clamp(rough + (grime - 0.5) * 0.22 + (e.a - 0.5) * 0.12 - scratch * 0.06, 0.06, 1.0);
        albedo *= 0.90 + 0.18 * grime;
        // Dirt settles in corners and runs down the sides.
        float side = 1.0 - abs(ln.y);
        float dirt = clamp((1.0 - ao) * 0.75 + d.b * side * 0.30 - 0.12, 0.0, 0.62) * (0.5 + 0.7 * grime);
        albedo = mix(albedo, vec3(0.052, 0.043, 0.034), dirt * (1.0 - 0.4 * metal));
        rough = mix(rough, 0.85, dirt);
        // Dust kicked up from the ground.
        float dust = (1.0 - smoothstep(0.0, 2.6, fragLocal.y)) * (0.30 + 0.55 * grime) * step(0.5, 1.0 - emissive);
        albedo = mix(albedo, vec3(0.205, 0.155, 0.105), dust * 0.55);
        rough = mix(rough, 0.92, dust * 0.6);
        metal *= 1.0 - dust * 0.6;
        // Plates: dark seams, paint chipped along them, bolts, streaks of rust and rain.
        float chip = smoothstep(0.52, 0.78, plate.y * 0.75 + (e.g - 0.5) * 1.1 + (d.r - 0.3) * 0.25) * 0.55 * step(0.02, 1.0 - metal);
        albedo = mix(albedo, vec3(0.20, 0.19, 0.18), chip); metal = mix(metal, 0.75, chip); rough = mix(rough, 0.45, chip);
        float runs = smoothstep(0.50, 0.85, d.b * 0.7 + e.b * 0.5) * side;
        albedo = mix(albedo, vec3(0.070, 0.045, 0.028), runs * 0.42);
        rough = mix(rough, 0.85, runs * 0.5);
        albedo *= 1.0 - 0.62 * plate.x; ao *= 1.0 - 0.45 * plate.x; metal *= 1.0 - plate.x;
        albedo = mix(albedo, albedo * 1.5 + 0.02, plate.z * 0.7);
        ao *= 0.80 + 0.20 * ao;
    }
#endif
    // Battle damage: soot spreads over the hull and its lights go out.
    if (fragHurt > 0.02) {
        vec3 hq = fragLocal * 0.16 + fragSeed * 5.1;
        float soot = fragHurt * 1.25 - 0.35 + (texture(detailMap, hq.xz + hq.y * 0.7).g - 0.5) * 1.5;
        soot = smoothstep(0.0, 0.5, soot) * 0.85;
        albedo = mix(albedo, vec3(0.018, 0.016, 0.015), soot);
        rough = mix(rough, 0.9, soot);
        metal *= 1.0 - soot;
        glow *= fragHurt > 0.999 ? 0.0 : 1.0 - 0.8 * soot; // a wreck's are dead
    }
    float shade = sunShadow(fragPos, n, s.L);
    vec3 c = surface(s, fragPos, n, albedo, metal, rough, ao, shade);
    if (fragBuild > 0.5) c += vec3(1.0, 0.62, 0.20) * 7.0 * smoothstep(-0.045, 0.0, fragOver); // the weld line
    c = mix(c, albedo * 2.2 * max(emissive, 1.0), min(emissive, 1.0));
    if (glow > 0.0 && fragColor.b > fragColor.r) c += (own * 0.98 + 0.022) * glow; // lamps in the side's color
    else c += given * glow * 0.55;
    if (direct < 0.5) c = mix(c, haze(s, c, fragPos), 0.6); // the air hides the ground more than the armies
    finalColor = outColor(c, colDiffuse.a);
}
`

// lookStray bends the patterns that are seen from afar (sea ice, lava, snow, the colors
// of grass and rock), which are read from one small texture that covers 40 to 480 world
// units: without it they stand in rows. The vertices work it out, so it costs next to nothing.
const lookStray = `
// stray is how far from its place (xyz, in world units) such a pattern is read at p,
// and how much it opens or closes there (w, about -1..1).
vec4 stray(vec3 p) {
    vec3 a = p * 0.0062;
    vec3 s = sin(a.yzx + 1.2 * sin(a.zxy * 0.83 + vec3(0.4, 2.1, 4.4)) + vec3(1.3, 3.9, 5.2));
    float w = sin(dot(p, vec3(0.021, 0.013, -0.017)) + 2.0 * s.x) + sin(dot(p, vec3(-0.031, 0.027, 0.036)) + 2.0 * s.y);
    return vec4(s * 24.0, w * 0.5);
}
`

const lookGroundVS = `#version 330
` + lookStray + `
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
in vec2 vertexTexCoord;
in vec4 vertexTangent; // temperature, moisture, ash, woods (lookgen.Clime)
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragPos;
out vec3 fragLocal;
out vec3 fragNormal;
out vec4 fragMix;
out vec2 fragAux;
out vec4 fragClime;
out vec4 fragStray;
void main() {
    fragStray = stray(vertexPosition);
    fragPos = (matModel * vec4(vertexPosition, 1.0)).xyz;
    fragLocal = vertexPosition;
    fragNormal = vertexNormal;
    fragMix = vertexColor;
    fragAux = vertexTexCoord;
    fragClime = vertexTangent;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

// lookMacro is the slow color drift that keeps grass from looking tiled; the
// ground and the grass blades share it so they match.
const lookMacro = `
vec3 macroTint(vec3 p, vec3 up, float size, vec4 stray, float map) {
    p += stray.xyz;
    float m = clamp(wide(p * 0.0061, sidesAt(up), size - 7.36) + 0.14 * stray.w, 0.0, 1.0);
    float k = wide(turned * (p + stray.w * vec3(6.0, -4.0, 5.0)) * 0.0237, sidesAt(turned * up), size - 5.40);
    k = mix(k, 0.5, 0.6 * map); // the small spots would stand in rows on a map
    if (field > 0.5) return mix(vec3(0.62, 0.66, 0.52), vec3(1.72, 1.12, 0.92), smoothstep(0.25, 0.75, m * 0.6 + k * 0.4)) * (0.78 + 0.35 * k); // olive and straw, not lawn
    return mix(vec3(0.72, 0.90, 0.62), vec3(1.75, 1.30, 0.80), m * 0.6 + k * 0.4);
}

// grassTint is what the climate c (lookgen.Clime) makes of a meadow's green.
vec3 grassTint(vec4 c) {
    float hot = smoothstep(0.59, 0.70, c.x), wet = smoothstep(0.52, 0.66, c.y);
    vec3 t = mix(vec3(1.0), vec3(0.66, 0.96, 0.60), wet);
    t = mix(t, vec3(1.02, 0.86, 0.98), 1.0 - smoothstep(0.38, 0.52, c.x));
    t = mix(t, vec3(1.90, 1.16, 1.15), 1.0 - smoothstep(0.27, 0.37, c.x));
    t = mix(t, mix(vec3(1.95, 1.22, 0.52), vec3(0.64, 0.98, 0.56), wet), hot);
    t *= mix(vec3(1.0), vec3(1.20, 0.86, 0.90), field);
    return mix(t, vec3(0.62, 0.50, 0.42), c.z) * (1.0 - 0.30 * c.w);
}

// stoneTint colors rock and sand by the climate.
vec3 stoneTint(vec4 c) {
    float desert = smoothstep(0.59, 0.70, c.x) * (1.0 - smoothstep(0.38, 0.58, c.y));
    vec3 t = mix(vec3(1.0), vec3(1.55, 0.98, 0.66), desert);
    t = mix(t, vec3(0.74, 0.98, 1.28), 1.0 - smoothstep(0.20, 0.34, c.x));
    return mix(t, vec3(0.24, 0.22, 0.23), c.z);
}
`

const lookGroundFS = `
in vec3 fragPos;
in vec3 fragLocal;
in vec3 fragNormal;
in vec4 fragMix;
in vec2 fragAux;
uniform float seaLevel;
uniform float style;    // groundStyle: 1 a moon, 2 decks of metal
uniform float decks;    // squares along each side of the cube that a metal planet's decks lie on
in vec4 fragClime;
in vec4 fragStray;
uniform sampler2D groundA;
uniform sampler2D groundB;
uniform sampler2D groundC;
uniform sampler2D groundD;
uniform sampler2D normalAB;
uniform sampler2D normalCD;
out vec4 finalColor;

vec4 pick(int m, vec2 uv, float l) {
    if (m == 0) return textureLod(groundA, uv, l);
    if (m == 1) return textureLod(groundB, uv, l);
    if (m == 2) return textureLod(groundC, uv, l);
    return textureLod(groundD, uv, l);
}
vec2 pickN(int m, vec2 uv, float l) {
    vec4 t = m < 2 ? textureLod(normalAB, uv, l) : textureLod(normalCD, uv, l);
    return ((m == 0 || m == 2) ? t.xy : t.zw) * 2.0 - 1.0;
}

float hash2(vec2 p) { return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453); }

// seam is 1 on the lines where x is whole, w wide (in units of x), smooth at any distance.
float seam(float x, float w) {
    float d = abs(fract(x + 0.5) - 0.5), a = max(fwidth(x), 1e-5);
    return (1.0 - smoothstep(w, w + a, d)) * min(1.0, 2.5 * w / a + 0.15);
}

// deckGround is the ground of a metal planet (sim/planet/shape.go): square
// decks of plates with seams between them, lit strips along some, and ribbed walls where one drops to the next.
vec3 deckGround(vec3 up, vec3 local, float steep, float size, out float metal, out float rough, out float ao, out vec3 glow) {
    vec3 a = abs(up); float most = max(a.x, max(a.y, a.z));
    vec2 q = most == a.x ? vec2(up.y, up.z) : (most == a.y ? vec2(up.x, up.z) : vec2(up.x, up.y));
    float side = most == a.x ? sign(up.x) : (most == a.y ? 2.0 * sign(up.y) : 3.0 * sign(up.z));
    q = (q / most + 1.0) * 0.5 * decks;
    vec2 id = floor(q), f = q - id;
    float kind = hash2(id + side * 17.0), cuts = kind < 0.35 ? 2.0 : (kind < 0.75 ? 3.0 : 4.0);
    vec2 p = f * vec2(cuts, kind < 0.5 ? cuts : cuts - 1.0);
    float tone = hash2(id * 7.0 + floor(p) + side);
    vec3 b = pow(a, vec3(6.0)); b /= b.x + b.y + b.z;
    vec3 u = local * 0.031;
    float l = size - 5.0;
    vec4 d = textureLod(detailMap, u.zy, l) * b.x + textureLod(detailMap, u.xz, l) * b.y + textureLod(detailMap, u.xy, l) * b.z;
    vec3 c = mix(vec3(0.105, 0.118, 0.132), vec3(0.205, 0.215, 0.225), tone * 0.75 + 0.25 * step(0.8, kind));
    if (kind > 0.88) c = mix(c, vec3(0.30, 0.17, 0.05), 0.45 * step(0.5, tone)); // a few painted plates
    c *= 0.80 + 0.40 * d.g;
    float small = max(seam(p.x, 0.012), seam(p.y, 0.012)), big = max(seam(q.x, 0.022), seam(q.y, 0.022));
    ao = 1.0 - 0.55 * max(small * 0.7, big);
    c *= 1.0 - 0.6 * max(small * 0.7, big);
    metal = 0.62; rough = clamp(0.44 + (d.g - 0.5) * 0.3 + 0.12 * tone, 0.2, 0.9);
    vec2 e = abs(f - 0.5);
    float edge = max(e.x, e.y), wide = max(fwidth(edge), 1e-5);
    if (wide > 0.2) wide = 1e-5; // across a seam
    float strip = step(0.90, hash2(id + side * 5.0 + 3.0)) * (1.0 - smoothstep(0.006, 0.006 + wide, abs(edge - 0.41))) * min(1.0, 0.015 / wide + 0.1);
    glow = vec3(0.20, 0.85, 1.0) * strip * (1.0 - steep) * 1.6;
    // Walls: upright ribs and bands.
    float rib = 0.5 + 0.5 * sin((q.x + q.y) * 34.0);
    c = mix(c, vec3(0.055, 0.060, 0.068) * (0.7 + 0.6 * rib), steep);
    rough = mix(rough, 0.6, steep);
    return c;
}

// plateGround is a platform (lookgen/plates.go): panels with seams, a lit line
// along the edge, ribbed walls and cleated ramps. at is where on its part, in world units, and how far from the edge.
vec3 plateGround(vec4 at, vec3 up, float size, out float metal, out float rough, out float ao, out vec3 glow) {
    vec3 b = pow(abs(up), vec3(6.0)); b /= b.x + b.y + b.z;
    vec3 u = fragLocal * 0.043; float l = size - 4.54;
    float d = textureLod(detailMap, u.zy, l).g * b.x + textureLod(detailMap, u.xz, l).g * b.y + textureLod(detailMap, u.xy, l).g * b.z;
    metal = 0.60; rough = clamp(0.46 + (d - 0.5) * 0.35, 0.2, 0.9); ao = 1.0; glow = vec3(0.0);
    vec3 c;
    if (at.z > 0.5 && at.z < 1.5) { // a wall, ribs over a dark band
        float rib = smoothstep(0.30, 0.42, abs(fract(at.x / 7.0) - 0.5));
        c = mix(vec3(0.075, 0.080, 0.090), vec3(0.165, 0.172, 0.182), rib) * (0.8 + 0.4 * d);
        c = mix(vec3(0.24, 0.25, 0.26), c, smoothstep(1.4, 1.9, at.w));
        ao = mix(0.55, 1.0, 1.0 - smoothstep(4.0, 16.0, at.w));
        return c;
    }
    vec2 q = at.xy / 12.0; vec2 id = floor(q), p = q - id;
    float tone = hash2(id), cut = hash2(id + 9.0);
    if (cut > 0.55) p = fract(p * vec2(2.0, cut > 0.8 ? 2.0 : 1.0));
    c = mix(vec3(0.150, 0.158, 0.168), vec3(0.235, 0.240, 0.248), tone) * (0.80 + 0.40 * d);
    if (tone > 0.93) c = mix(c, vec3(0.34, 0.19, 0.05), 0.5);
    float line = max(max(seam(q.x, 0.018), seam(q.y, 0.018)), cut > 0.55 ? 0.5 * max(seam(q.x * 2.0, 0.02), cut > 0.8 ? seam(q.y * 2.0, 0.02) : 0.0) : 0.0);
    if (at.z > 1.5) { // a ramp: cleats across it
        float cleat = seam(at.y / 3.0, 0.14);
        c = mix(vec3(0.140, 0.146, 0.155), vec3(0.255, 0.260, 0.265), cleat) * (0.85 + 0.3 * d); line = 0.0;
    }
    c *= 1.0 - 0.60 * line; ao = 1.0 - 0.5 * line;
    float a = max(fwidth(at.w), 1e-4);
    c = mix(vec3(0.27, 0.28, 0.29), c, smoothstep(1.8, 1.8 + a, at.w)); // the trim
    float lit = (1.0 - smoothstep(0.22, 0.22 + a, abs(at.w - 2.6))) * min(1.0, 0.5 / a + 0.12);
    glow = vec3(0.20, 0.85, 1.0) * lit * 1.5;
    return c;
}

void main() {
    if (style > 2.5) {
        vec3 n = normalize(fragNormal), up = normalize(fragLocal);
        float metal, rough, ao; vec3 glow;
        vec3 albedo = vivid(plateGround(fragClime, up, slantSize(fragLocal), metal, rough, ao, glow), aloft(fragPos) * 0.38);
#ifdef LOW
        albedo *= 1.25;
#endif
        Sky s = skyAt(fragPos);
        float shade = sunShadow(fragPos, n, s.L);
#ifdef LOW
        ao *= lowSky(shade);
#endif
        vec3 c = surface(s, fragPos, n, albedo, metal, rough, ao, shade) + glow;
        finalColor = outColor(haze(s, fogged(c, fragAux.y), fragPos), 1.0);
        return;
    }
    vec3 n = normalize(fragNormal), up = normalize(fragLocal);
    float moon = style > 0.5 && style < 1.5 ? 1.0 : 0.0;
    float size = slantSize(fragLocal);
    float w[5];
    w[1] = fragMix.x; w[2] = fragMix.y; w[3] = fragMix.z; w[4] = fragMix.w;
    w[0] = max(1.0 - w[1] - w[2] - w[3] - w[4], 0.0);
    float high = length(fragLocal) - seaLevel;
    // Steep ground sheds its soil.
    float steep = smoothstep(0.86, 0.70, dot(n, up));
    for (int i = 0; i < 5; i++) w[i] *= 1.0 - steep;
    w[2] += steep;
    float map = aloft(fragPos);
    vec3 macro = macroTint(fragLocal, up, size, fragStray, map);
    float patchy = (macro.x - 0.72) * 0.97;
    w[1] += w[0] * smoothstep(0.62, 0.90, patchy) * 0.8; // bare earth shows through dry grass
    float dist = length(camPos - fragPos);

    vec3 b = pow(abs(n), vec3(8.0)); b /= b.x + b.y + b.z;
    float scale[4] = float[4](0.075, 0.085, 0.042, 0.055);
    vec3 alb[5]; vec3 bump[5]; float hgt[5];
    float far = smoothstep(60.0, 260.0, dist);
#ifdef LOW
    float rows = smoothstep(140.0, 230.0, dist);
#endif
    for (int m = 0; m < 4; m++) {
        alb[m] = vec3(0.0); bump[m] = vec3(0.0); hgt[m] = 0.0;
        if (w[m] < 0.015 && !(m == 3 && w[4] > 0.015)) continue;
        float k = scale[m];
#ifdef LOW
        // One projection, one scale: up close the texture, far away only High's
        // larger and turned copy, as the texture itself would show its rows there.
        vec2 uv = b.y > b.x && b.y > b.z ? fragLocal.xz : (b.x > b.z ? fragLocal.zy : fragLocal.xy);
        vec4 t = vec4(0.0);
        if (rows < 1.0) t = pick(m, uv * k, size + log2(k)) * (1.0 - rows);
        if (rows > 0.0) {
            uv += b.y > b.x && b.y > b.z ? fragStray.xz : (b.x > b.z ? fragStray.zy : fragStray.xy);
            t += pick(m, mat2(0.80, 0.60, -0.60, 0.80) * uv * k * 0.23, size + log2(k) - 2.12) * rows;
        }
        alb[m] = toLinear(t.rgb); hgt[m] = t.a;
#else
        for (int ax = 0; ax < 3; ax++) {
            if (b[ax] < 0.04) continue;
            vec2 uv = ax == 0 ? fragLocal.zy : (ax == 1 ? fragLocal.xz : fragLocal.xy);
            vec2 uv2 = uv + (ax == 0 ? fragStray.zy : (ax == 1 ? fragStray.xz : fragStray.xy));
            float l = size + log2(k);
            vec4 t = pick(m, uv * k, l);
            vec2 g = pickN(m, uv * k, l);
            // A second, larger and turned copy hides the repeats.
            vec4 t2 = pick(m, mat2(0.80, 0.60, -0.60, 0.80) * uv2 * k * 0.23, l - 2.12);
            t = mix(t, t2, 0.28 + 0.5 * far);
            alb[m] += toLinear(t.rgb) * b[ax];
            hgt[m] += t.a * b[ax];
            bump[m] += (ax == 0 ? vec3(0.0, g.y, g.x) : (ax == 1 ? vec3(g.x, 0.0, g.y) : vec3(g, 0.0))) * b[ax];
        }
#endif
    }
    if (w[3] > 0.015) { // sand ripples blur out far away and under water
        float still = max(far * 0.75, smoothstep(0.4, -1.2, high) * 0.8);
        alb[3] = mix(alb[3], toLinear(textureLod(groundD, vec2(0.5), 9.0).rgb), still);
        bump[3] *= 1.0 - still;
    }
    if (map > 0.0) {
        if (w[0] > 0.015) alb[0] = mix(alb[0], toLinear(textureLod(groundA, vec2(0.5), 9.0).rgb), map * 0.8);
        if (w[1] > 0.015) alb[1] = mix(alb[1], toLinear(textureLod(groundB, vec2(0.5), 9.0).rgb), map * 0.6);
        if (w[2] > 0.015) alb[2] = mix(alb[2], toLinear(textureLod(groundC, vec2(0.5), 9.0).rgb), map * 0.5);
    }
    alb[4] = vec3(0.62, 0.67, 0.75) * (0.82 + 0.30 * patchy) * (0.92 + 0.16 * hgt[3]); bump[4] = bump[3] * 0.4; hgt[4] = 0.55 + hgt[3] * 0.3;
    vec3 rockT = stoneTint(fragClime);
    float hot = smoothstep(0.59, 0.70, fragClime.x);
    alb[0] *= macro * grassTint(fragClime);
    alb[1] *= (0.85 + 0.3 * patchy) * mix(mix(vec3(1.0), vec3(1.42, 0.92, 0.66), hot), vec3(0.20, 0.18, 0.19), fragClime.z);
    alb[2] *= rockT;
    alb[3] *= mix(vec3(1.0), rockT, 0.75);
    // Materials meet along their relief, not in a soft smear.
    float top = 0.0;
    for (int i = 0; i < 5; i++) if (w[i] > 0.015) top = max(top, w[i] + hgt[i] * 0.55);
    vec3 albedo = vec3(0.0), bn = vec3(0.0); float sum = 0.0, hh = 0.0, rough = 0.0;
    float rg[5] = float[5](0.80, 0.92, 0.78, 0.88, 0.55);
    for (int i = 0; i < 5; i++) {
        if (w[i] <= 0.015) continue;
        float k = max(w[i] + hgt[i] * 0.55 - top + 0.18, 0.0);
        albedo += alb[i] * k; bn += bump[i] * k; hh += hgt[i] * k; rough += rg[i] * k; sum += k;
    }
    albedo /= sum; bn /= sum; hh /= sum; rough /= sum;
    float snow = w[4] > 0.015 ? max(w[4] + hgt[4] * 0.55 - top + 0.18, 0.0) / sum : 0.0;
    float bare = 0.0; // no air at all over it
    if (moon > 0.5) {
        float l = dot(albedo, vec3(0.3, 0.59, 0.11));
        albedo = vec3(1.05, 1.0, 0.95) * mix(0.12, 0.30, clamp(l * 2.2, 0.0, 1.0));
        if (fragClime.w > 0.5) { // an asteroid (lookgen.IsAsteroid): gravel, dark rock and pale dust
            albedo = vec3(0.205, 0.168, 0.130) * w[1] + vec3(0.105, 0.088, 0.071) * w[2] + vec3(0.315, 0.256, 0.192) * w[3];
            albedo *= (0.45 + 2.6 * clamp(l, 0.0, 0.5)) * (0.75 + 0.5 * patchy) / max(w[1] + w[2] + w[3], 0.01);
            bn *= 1.8; rough = 1.0; bare = 1.0;
        }
    }
    float metal = 0.0, plateAO = 1.0; vec3 glow = vec3(0.0);
    if (style > 1.5) {
        albedo = deckGround(up, fragLocal, steep, size, metal, rough, plateAO, glow);
        bn = vec3(0.0); hh = 1.0;
    }
    if (field > 0.5 && style < 0.5) {
        // Broad stains break up the lawn, at sizes seen from the play distance and from orbit.
#ifdef LOW
        float st = clamp((macro.x - 0.42) * 0.72, 0.0, 1.0); // from what is read already
#else
        vec3 sp = fragLocal + fragStray.yzx; // strays another way than macro, so the two never line up
        float sa = wide(sp * 0.0021, sidesAt(up), size - 8.9), sc = wide(turned * sp * 0.0105, sidesAt(turned * up), size - 6.57) + 0.12 * fragStray.w;
        float st = smoothstep(0.30, 0.72, sa * 0.55 + sc * 0.45);
#endif
        float drift = mix(0.58, 1.22, st);
        drift = mix(drift, mix(0.90, 1.04, st), snow); // snow lies white over what stains the lawn
        albedo *= drift;
        float g0 = dot(albedo, vec3(0.3, 0.59, 0.11));
        albedo = mix(vec3(g0) * vec3(1.06, 1.0, 0.92), albedo, 0.74 - 0.10 * map);
        albedo *= mix(1.0, 0.86, steep);
    }
    albedo = vivid(albedo, map * 0.38);
    // Wet sand by the water, and a sea bed that darkens with depth.
    float wet = (1.0 - smoothstep(0.25, 1.5, high)) * (style > 0.5 ? 0.0 : 1.0) * (1.0 - fragClime.z);
    albedo *= 1.0 - 0.45 * wet;
    rough = mix(rough, 0.32, wet * 0.8);
    n = normalize(n + bn * mix(1.0, 0.35, far));
    float ao = fragAux.x * mix(0.55 + 0.45 * smoothstep(0.05, 0.55, hh), 0.85, far);
#ifdef LOW
    ao = fragAux.x; // one texture layer is already contrasty
    albedo *= 1.25;
#endif
    Sky s = skyAt(fragPos);
    float shade = sunShadow(fragPos, normalize(fragNormal), s.L);
#ifdef LOW
    ao *= lowSky(shade);
#endif
    vec3 c = surface(s, fragPos, n, albedo, metal, rough, ao * plateAO, shade) + glow;
    // Lava glows in the cracks of volcanic ground.
    float hotAsh = smoothstep(0.55, 0.85, fragClime.z) * (1.0 - steep) * smoothstep(0.8, 1.6, high);
    if (hotAsh > 0.0) {
        float v = patches(fragLocal + fragStray.xyz, up, 0.0125, size) + 0.12 * fragStray.w;
        float crack = 1.0 - smoothstep(0.0, 0.020 + 0.010 * map, abs(v - 0.5));
        c += vec3(1.0, 0.10, 0.01) * hotAsh * 0.5 * exp(-abs(v - 0.5) * 26.0);
        c += vec3(1.0, 0.22, 0.03) * crack * crack * hotAsh * (4.0 + 1.5 * sin(time * 0.8 + v * 60.0));
    }
#ifndef LOW
    float cl = weatherAt(fragPos, up);
    if (cl > 0.0) c = mix(c, weatherLight(s, up), cl);
#endif
    c = fogged(c, fragAux.y);
    finalColor = outColor(mix(haze(s, c, fragPos), c, bare), 1.0);
}
`

const lookWaterFS = `
in vec3 fragPos;
in vec3 fragLocal;
in vec3 fragNormal;
in vec4 fragMix;
in vec2 fragAux;
in vec4 fragClime;
in vec4 fragStray;
uniform sampler2D waveMap;
uniform float sea;  // seaStyle: 1 lava, 2 a gas giant
uniform float tint; // of a gas giant: -1 blue, 1 red
out vec4 finalColor;

float cloudy(vec3 p, vec3 b, float size, float k) {
    vec3 q = p * k; float l = size + log2(k);
    return textureLod(detailMap, q.zy, l).g * b.x + textureLod(detailMap, q.xz, l).g * b.y + textureLod(detailMap, q.xy, l).g * b.z;
}

// lava is a crust of black plates that drift and crack over the glow below.
vec3 lava(Sky s, vec3 up, vec3 b, float depth, float size, float shade) {
    vec3 p = fragLocal + fragStray.xyz + time * vec3(0.35, 0.12, 0.27);
    float v = patches(p, up, 0.0105, size) + 0.14 * fragStray.w;
    float far = aloft(fragPos);
    float open = 1.0 - smoothstep(0.012, 0.075 + 0.03 * far, abs(v - 0.5)); // the cracks
    float melt = smoothstep(0.60, 0.80, v) + (1.0 - smoothstep(0.0, 1.6, depth)) * 0.8; // open pools, and the shore
    float heat = clamp(open + melt * 0.75, 0.0, 1.0);
    float beat = 0.88 + 0.12 * sin(time * 0.7 + v * 40.0);
    vec3 crust = vec3(0.020, 0.013, 0.012) * (s.sun * max(dot(up, s.L), 0.0) * shade + skyLight(s, up, 1.0)) + vec3(0.12, 0.012, 0.002);
    vec3 glow = mix(vec3(0.9, 0.07, 0.004), vec3(3.4, 0.95, 0.12), heat * heat) * beat;
    return mix(crust, glow, smoothstep(0.05, 0.75, heat));
}

// gas is bands of cloud, faster toward the middle, with whirls between them.
vec3 gas(Sky s, vec3 up, vec3 V) {
    vec3 b = pow(abs(up), vec3(6.0)); b /= b.x + b.y + b.z;
    float turn = time * 0.004 * (1.0 + 0.6 * sin(up.y * 13.0));
    vec3 r = vec3(up.x * cos(turn) - up.z * sin(turn), up.y, up.x * sin(turn) + up.z * cos(turn));
    float size = slantSize(up);
    vec3 e = vec3(r.x, r.y * 7.0, r.z); // drawn out along the bands
    float a = cloudy(e, b, size, 0.55), c = cloudy(e + a * 0.10, b, size, 1.9), d = cloudy(e * vec3(1.0, 1.6, 1.0) + c * 0.05, b, size, 5.2);
    float y = up.y + (a - 0.5) * 0.050 + (c - 0.5) * 0.030;
    float band = 0.5 + 0.28 * sin(y * 21.0) + 0.17 * sin(y * 47.0 + 1.3) + 0.12 * sin(y * 9.0 + 4.0);
    band = clamp(band + (c - 0.5) * 0.16 + (d - 0.5) * 0.24, 0.0, 1.0);
    // One great storm.
    vec3 eye = normalize(vec3(0.62, -0.36, 0.70)); vec3 o = r - eye; o.y *= 1.9;
    float far = length(o) + (d - 0.5) * 0.03;
    float storm = (1.0 - smoothstep(0.17, 0.215, far)) * (0.80 + 0.20 * cos(far * 62.0));
    vec3 dark = mix(vec3(0.33, 0.17, 0.085), vec3(0.030, 0.105, 0.250), smoothstep(0.0, -0.8, tint));
    vec3 pale = mix(vec3(0.80, 0.66, 0.48), vec3(0.33, 0.62, 0.78), smoothstep(0.0, -0.8, tint));
    dark = mix(dark, vec3(0.36, 0.055, 0.030), smoothstep(0.2, 1.0, tint)); pale = mix(pale, vec3(0.86, 0.46, 0.26), smoothstep(0.2, 1.0, tint));
    vec3 col = mix(dark, pale, band);
    col = mix(col, mix(vec3(0.62, 0.17, 0.07), vec3(0.72, 0.84, 0.92), smoothstep(0.0, -0.8, tint)) * (0.75 + 0.5 * d), storm * 0.85);
#ifndef LOW
    if (direct < 0.5) s.sun /= 1.0 - 0.48 * cloudAt(normalize(s.up + s.L * 0.12)); // there are no other clouds above
#endif
    float day = max(dot(up, s.L) * 0.9 + 0.1, 0.0), rim = pow(1.0 - max(dot(up, V), 0.0), 3.0);
    return col * (s.sun * day / PI * 1.15 + skyLight(s, up, 1.0) * 0.20) * (1.0 - 0.45 * rim);
}

vec3 wave(vec3 p, vec3 b, float k, vec2 v, float size) {
    vec2 x = textureLod(waveMap, p.zy * k + v, size + log2(k)).xy * 2.0 - 1.0;
    vec2 y = textureLod(waveMap, p.xz * k + v, size + log2(k)).xy * 2.0 - 1.0;
    vec2 z = textureLod(waveMap, p.xy * k + v, size + log2(k)).xy * 2.0 - 1.0;
    return vec3(0.0, x.y, x.x) * b.x + vec3(y.x, 0.0, y.y) * b.y + vec3(z, 0.0) * b.z;
}
void main() {
    float depth = max(fragAux.x, 0.0), size = slantSize(fragLocal);
    vec3 up = normalize(fragLocal), b = pow(abs(up), vec3(6.0)); b /= b.x + b.y + b.z;
    float dist = length(camPos - fragPos), calm = 1.0 / (1.0 + dist * 0.006);
    vec3 n = up;
#ifndef LOW
    n += wave(fragLocal, b, 0.021, vec2(time * 0.012, time * 0.007), size) * 0.30 * calm;
    n += wave(fragLocal.yzx, b.yzx, 0.057, vec2(-time * 0.021, time * 0.016), size).zxy * 0.22 * calm;
#endif
    n = normalize(n);
    Sky s = skyAt(fragPos);
    vec3 V = normalize(camPos - fragPos);
    float shade = sunShadow(fragPos, up, s.L);
    if (sea > 0.5) {
        vec3 c = sea > 1.5 ? gas(s, up, V) : lava(s, up, b, depth, size, shade);
        finalColor = outColor(haze(s, fogged(c, fragAux.y), fragPos), sea > 1.5 ? 1.0 : smoothstep(0.0, 0.10, depth));
        return;
    }
    float fres = 0.02 + 0.98 * pow(1.0 - max(dot(n, V), 0.0), 5.0);
    vec3 deep = vec3(0.004, 0.030, 0.062), shallow = vec3(0.030, 0.190, 0.205);
    float warm = smoothstep(0.50, 0.80, fragClime.x), cold = 1.0 - smoothstep(0.22, 0.42, fragClime.x);
    shallow = mix(mix(shallow, vec3(0.030, 0.270, 0.250), warm), vec3(0.030, 0.120, 0.150), cold);
    deep = mix(deep, vec3(0.004, 0.044, 0.078), warm);
    shallow = mix(shallow, vec3(0.045, 0.110, 0.105), 0.70 * field); deep = mix(deep, vec3(0.006, 0.020, 0.034), 0.75 * field);
    float map = aloft(fragPos);
    vec3 body = mix(deep, shallow, exp(-depth * (0.22 + 0.30 * map)));
    vec3 lit = body * (s.sun * max(dot(up, s.L), 0.0) * (0.35 + 0.65 * shade) * 0.55 + skyLight(s, up, 1.0) * 1.1);
    vec3 r = reflect(-V, n);
    vec3 c = mix(lit, skyLight(s, normalize(r + up * max(0.0, -dot(r, up)) * 2.0), 0.08), fres);
    vec3 H = normalize(V + s.L);
    float nh = max(dot(n, H), 0.0);
    c += s.sun * shade * pow(nh, 420.0) * 7.0 * (0.05 + fres) * (1.0 - 0.8 * map);
    for (int i = 0; i < 8; i++) { // a small sun on it (fallout.go)
        if (float(i) >= lampN) break;
        vec3 to = lampAt[i].xyz - fragPos;
        float dd = dot(to, to), w = max(1.0 - dd / (lampAt[i].w * lampAt[i].w), 0.0);
        if (lampCol[i].a <= 0.0 || w <= 0.0) continue;
        to *= inversesqrt(dd);
        c += lampCol[i].rgb * w * w * (body * (0.25 + 0.75 * max(dot(up, to), 0.0)) * lampCol[i].a / (lampCol[i].a + dd) + 0.12 * pow(max(dot(n, normalize(V + to)), 0.0), 90.0) * (0.05 + fres));
    }
    float a = clamp(1.0 - exp(-depth * (0.55 + 1.6 * map)), 0.0, 1.0);
    a = max(a, fres);
#ifndef LOW
    // Foam lapping at the shore.
    vec3 fq = fragLocal * 0.06 + time * 0.006, fw = fragLocal * 0.05 - time * 0.01;
    float f = (textureLod(detailMap, fq.zy, size - 4.06).a * b.x + textureLod(detailMap, fq.xz, size - 4.06).a * b.y + textureLod(detailMap, fq.xy, size - 4.06).a * b.z) * 0.6;
    f += (textureLod(waveMap, fw.zy, size - 4.32).z * b.x + textureLod(waveMap, fw.xz, size - 4.32).z * b.y + textureLod(waveMap, fw.xy, size - 4.32).z * b.z) * 0.5;
    float band = depth + 0.35 * sin(time * 0.9 + f * 5.0) * 0.4;
    float foam = (1.0 - smoothstep(0.0, 0.55, band)) * smoothstep(0.38, 0.62, f);
    c = mix(c, vec3(0.80) * (s.sun * 0.28 * shade + skyLight(s, up, 1.0) * 0.7), foam * 0.85);
    a = max(a, foam * 0.85);
#endif
    a *= smoothstep(0.0, 0.10, depth);
    // Broken ice drifts on the polar seas.
    float icy = 1.0 - smoothstep(0.10, 0.27, fragClime.x);
    if (icy > 0.0) {
        float v = patches(fragLocal + fragStray.xyz + time * 0.004, up, 0.0105, size) + 0.16 * fragStray.w;
        float floe = smoothstep(0.0, 0.03, v - 0.78 + 0.42 * icy);
        vec3 snow = vec3(0.80, 0.86, 0.92) * (0.75 + 0.35 * v);
        vec3 ic = snow * (s.sun * max(dot(up, s.L), 0.0) * shade / PI + skyLight(s, up, 1.0) * 0.62);
        c = mix(c, ic, floe);
        a = max(a, floe);
    }
#ifndef LOW
    float cl = weatherAt(fragPos, up);
    if (cl > 0.0) { c = mix(c, weatherLight(s, up), cl); a = max(a, cl); }
#endif
    c = fogged(c, fragAux.y);
    finalColor = outColor(haze(s, c, fragPos), a);
}
`

const lookPropVS = `#version 330
` + lookStray + `
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
in vec2 vertexTexCoord; // sway weight, blocked sky
in mat4 instanceTransform;
uniform mat4 mvp;
uniform vec3 planetPos;
uniform float time;
uniform float kind;     // 0 grass, 1 rock, 2 plants
uniform vec3 origin;    // the planet, whose space the instances are in
flat out vec4 fragClime; // temperature, moisture, ash, woods
flat out float fragSeen; // for fogged
flat out float fragHue; // this one's own shade, 0..1
out float fragLeaf;
out vec3 fragPos;
out vec3 fragLocal;
out vec3 fragObject;
out vec3 fragNormal;
out vec3 fragColor;
out float fragAO;
flat out vec4 fragStray;
void main() {
    vec4 w = vec4(mat3(instanceTransform) * vertexPosition + instanceTransform[3].xyz + origin, 1.0);
    vec3 local = instanceTransform[3].xyz;
    float sight = floor(-instanceTransform[0][3] * 0.5); // setSight (lookfog.go)
    fragSeen = 0.4 + 0.2 * sight / 15.0;
    fragClime = vec4(instanceTransform[1][3], instanceTransform[2][3], instanceTransform[3][3], -instanceTransform[0][3] - 2.0 * sight);
    fragStray = stray(local);
    fragHue = fract(dot(local, vec3(0.731, 0.517, 0.913)));
    fragLeaf = vertexColor.a;
    if (kind < 0.5 || kind > 1.5) {
        // Wind: gusts roll across the field, tips swing furthest.
        float gust = sin(dot(local, vec3(0.055, 0.021, 0.047)) - time * 1.5) * 0.5 + 0.5;
        float sway = sin(time * 3.1 + dot(local, vec3(1.7, 2.3, 1.1))) * 0.5 + gust * 1.3;
        w.xyz += normalize(cross(local, vec3(0.31, 0.8, 0.52))) * sway * vertexTexCoord.x * (kind > 1.5 ? 0.022 : 0.16) * length(instanceTransform[1].xyz);
    }
    fragPos = w.xyz;
    fragLocal = w.xyz - planetPos;
    fragObject = mat3(instanceTransform) * vertexPosition;
    fragNormal = mat3(instanceTransform) * vertexNormal;
    fragColor = vertexColor.rgb;
    fragAO = 1.0 - vertexTexCoord.y;
    gl_Position = mvp * w;
}
`

const lookPropFS = `
in vec3 fragPos;
in vec3 fragLocal;
in vec3 fragObject;
in vec3 fragNormal;
in vec3 fragColor;
in float fragAO;
flat in vec4 fragStray;
flat in vec4 fragClime;
flat in float fragSeen;
flat in float fragHue;
in float fragLeaf;
uniform float kind;
uniform float style;
uniform sampler2D groundC;
uniform sampler2D normalCD;
out vec4 finalColor;
void main() {
    vec3 n = normalize(fragNormal), up = normalize(fragLocal);
    float moon = style > 0.5 && style < 1.5 ? 1.0 : 0.0;
    vec3 albedo = toLinear(fragColor);
    float rough = 0.75;
    Sky s = skyAt(fragPos);
    vec3 c;
    if (kind > 0.5 && kind < 1.5) {
        vec3 b = pow(abs(n), vec3(5.0)); b /= b.x + b.y + b.z;
        vec3 q = fragObject * 0.16 + floor(fragLocal * 0.2) * 0.37 * 0.0;
        vec4 t = texture(groundC, q.zy) * b.x + texture(groundC, q.xz) * b.y + texture(groundC, q.xy) * b.z;
        vec2 x = texture(normalCD, q.zy).xy * 2.0 - 1.0, y = texture(normalCD, q.xz).xy * 2.0 - 1.0, z = texture(normalCD, q.xy).xy * 2.0 - 1.0;
        n = normalize(n + (vec3(0.0, x.y, x.x) * b.x + vec3(y.x, 0.0, y.y) * b.y + vec3(z, 0.0) * b.z) * 0.9);
        albedo = toLinear(t.rgb) * 0.95 * stoneTint(fragClime) * (0.80 + 0.4 * fragHue);
        if (moon > 0.5) albedo = vec3(1.05, 1.0, 0.95) * dot(albedo, vec3(0.30, 0.30, 0.25));
        if (moon > 0.5 && fragClime.w > 0.5) { albedo *= vec3(0.90, 0.77, 0.63); rough = 1.0; } // an asteroid's
        // Moss, dust or snow on top.
        float cap = smoothstep(0.55, 0.95, dot(n, up)) * smoothstep(0.3, 0.7, t.a);
        float cold = 1.0 - smoothstep(0.22, 0.30, fragClime.x);
        float lush = smoothstep(0.30, 0.60, fragClime.y) * (1.0 - fragClime.z) * (1.0 - moon);
        albedo = mix(albedo, vec3(0.085, 0.105, 0.035) * macroTint(fragLocal, up, slantSize(fragLocal), fragStray, aloft(fragPos)) * grassTint(fragClime), cap * 0.6 * lush);
        albedo = mix(albedo, vec3(0.80, 0.85, 0.92), smoothstep(0.35, 0.65, dot(n, up)) * cold * (1.0 - moon));
        c = surface(s, fragPos, n, albedo, 0.0, 0.82, fragAO, sunShadow(fragPos, n, s.L));
    } else if (kind > 1.5) {
        vec3 V = normalize(camPos - fragPos);
        if (!gl_FrontFacing && fragLeaf < 0.5) n = -n;
        if (field > 0.5 && fragLeaf > 0.5) { // ragged edges
            vec3 lp = fragObject * 0.55; float ls = slantSize(fragObject) - 0.86;
            float lf = textureLod(detailMap, lp.xz + lp.y * 0.6, ls).a * 0.55 + textureLod(detailMap, lp.zy * 1.7 + 0.3, ls + 0.77).g * 0.45;
            float graze = 1.0 - abs(dot(n, V));
            if (lf < 0.18 + 0.40 * graze * graze) discard;
            albedo *= 0.35 + 1.15 * lf; n = normalize(n + (lf - 0.5) * vec3(1.3, 0.9, -1.1));
            albedo = mix(vec3(dot(albedo, vec3(0.3, 0.59, 0.11))), albedo, 0.78) * 0.80;
        }
        if (fragLeaf > 0.5) {
            vec3 t = mix(vec3(1.0), grassTint(vec4(fragClime.xyz, 0.0)), 0.55);
            t *= mix(vec3(0.80, 0.92, 0.80), vec3(1.32, 1.08, 0.90), fragHue);
            albedo *= t * 1.05;
        } else {
            albedo *= 0.8 + 0.4 * fragHue;
        }
        float cold = 1.0 - smoothstep(0.20, 0.31, fragClime.x + 0.05 * fragHue);
        albedo = mix(albedo, vec3(0.80, 0.86, 0.93), smoothstep(0.25, 0.75, dot(n, up)) * cold * smoothstep(0.5, 0.9, fragAO));
        float shade = sunShadow(fragPos, up, s.L);
        c = surface(s, fragPos, n, albedo, 0.0, 0.78, fragAO, shade * (0.45 + 0.55 * fragAO));
        // Leaves let some light through, so the shaded side is not black.
        c += fragLeaf * albedo * vec3(1.05, 1.2, 0.55) * s.sun * shade * (0.05 + 0.22 * pow(max(dot(-V, s.L), 0.0), 3.0)) * fragAO;
    } else {
        albedo *= macroTint(fragLocal, up, slantSize(fragLocal), fragStray, aloft(fragPos)) * grassTint(fragClime) * 0.92;
        float shade = sunShadow(fragPos, up, s.L);
        c = surface(s, fragPos, n, albedo, 0.0, rough, fragAO, shade * (0.35 + 0.65 * fragAO));
        // Light through the blades when looking toward the sun.
        vec3 V = normalize(camPos - fragPos);
        c += albedo * vec3(1.1, 1.25, 0.5) * s.sun * shade * pow(max(dot(-V, s.L), 0.0), 3.0) * 0.28 * fragAO;
    }
    c = fogged(c, fragSeen);
    finalColor = outColor(moon * fragClime.w > 0.5 ? c : haze(s, c, fragPos), 1.0);
}
`

// lookCloudFS draws the clouds on a shell above the camera; it fades away as
// the camera climbs through it, so clouds never hide the battlefield.
const lookCloudFS = `
in vec3 fragPos;
in vec3 fragLocal;
in vec3 fragNormal;
in vec4 fragMix;
in vec2 fragAux;
uniform float fade;
out vec4 finalColor;
void main() {
    vec3 up = normalize(fragLocal);
    float a = cloudAt(up);
    if (a * fade < 0.004) discard;
    Sky s;
    vec3 to = sunPos - fragPos;
    s = skyAt(camPos); // the planet is small: light the whole dome by the sun where the camera is
    float thick = cloudAt(normalize(up + s.L * 0.035));
    vec3 V = normalize(fragPos - camPos);
    vec3 sun = mix(vec3(1.0, 0.95, 0.87), vec3(1.0, 0.6, 0.35), (1.0 - smoothstep(0.0, 0.3, dot(s.up, s.L))) * (1.0 - s.open)) * 4.6 * s.day;
    vec3 c = sun * mix(0.42, 0.10, thick) + sun * pow(max(dot(V, s.L), 0.0), 8.0) * (1.0 - a) * 0.5;
    c += vec3(0.30, 0.42, 0.62) * s.day;
    float d = length(fragPos - camPos);
    c = mix(c, vec3(0.62, 0.74, 0.92) * s.day, smoothstep(200.0, 620.0, d) * 0.75); // distant clouds sink into the haze
    a *= 1.0 - smoothstep(300.0, 700.0, d) * 0.9;
    finalColor = vec4(c, a * 0.88 * fade);
}
`

const lookDepthInstVS = `#version 330
in vec3 vertexPosition;
in mat4 instanceTransform;
uniform mat4 mvp;
uniform vec3 origin; // for instances in a planet's space
void main() {
    vec3 p = vertexPosition;
    if (instanceTransform[0][3] > 0.5) p.y = min(p.y, instanceTransform[0][3] - 100.0); // only what is built casts a shadow
    gl_Position = mvp * vec4(mat3(instanceTransform) * p + instanceTransform[3].xyz + origin, 1.0);
}
`

// Low's trees cast their own shape, flattened onto the ground (lookflora.go).
// An instance's opacity is in its matrix.
const lookFlatVS = `#version 330
in vec3 vertexPosition;
in mat4 instanceTransform;
uniform mat4 mvp;
uniform vec3 origin; // for instances in a planet's space
flat out float alpha;
void main() {
    alpha = instanceTransform[1][3];
    gl_Position = mvp * vec4(mat3(instanceTransform) * vertexPosition + instanceTransform[3].xyz + origin, 1.0);
}
`

const lookFlatFS = `#version 330
flat in float alpha;
out vec4 finalColor;
void main() { finalColor = vec4(0.0, 0.0, 0.0, alpha); }
`

const lookDepthVS = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
void main() { gl_Position = mvp * vec4(vertexPosition, 1.0); }
`

const lookDepthFS = `#version 330
out vec4 finalColor;
void main() { finalColor = vec4(1.0); }
`

// ---- after the scene

const lookPassHead = `#version 330
uniform vec2 res;       // of the target, in pixels
uniform sampler2D sceneTex;
uniform sampler2D depthTex;
uniform sampler2D auxTex;
uniform vec4 lens;      // near, far, tan(fovy/2), aspect
out vec4 finalColor;
float viewZ(float d) { float z = d * 2.0 - 1.0; return 2.0 * lens.x * lens.y / (lens.y + lens.x - z * (lens.y - lens.x)); }
vec3 viewPos(vec2 uv) {
    float z = viewZ(textureLod(depthTex, uv, 0.0).r);
    return vec3((uv * 2.0 - 1.0) * vec2(lens.z * lens.w, lens.z) * z, -z);
}
`

// lookAOFS darkens creases: how much of the half sphere above each pixel is
// filled by nearby geometry, from the depth buffer alone.
const lookAOFS = lookPassHead + `
uniform vec2 full;
// Depth is read at whole scene pixels: between two of them, rounding picks
// either one, row by row, which showed as dark lines on flat water.
vec2 snap(vec2 uv) { return (floor(uv * full - 0.25) + 0.5) / full; }
void main() {
    vec2 uv = snap(gl_FragCoord.xy / res);
    vec3 p = viewPos(uv);
    if (-p.z > 900.0) { finalColor = vec4(1.0); return; }
    vec2 t = 1.0 / full;
    vec3 r = viewPos(uv + vec2(t.x, 0.0)) - p, l = p - viewPos(uv - vec2(t.x, 0.0));
    vec3 u = viewPos(uv + vec2(0.0, t.y)) - p, d = p - viewPos(uv - vec2(0.0, t.y));
    vec3 n = normalize(cross(abs(r.z) < abs(l.z) ? r : l, abs(u.z) < abs(d.z) ? u : d));
    float reach = clamp(-p.z * 0.045, 0.5, 6.0);
    float px = reach / (lens.z * -p.z) * 0.5;
    float a = fract(52.9829189 * fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715)))) * 6.2831853;
    float occ = 0.0;
    for (int i = 0; i < 14; i++) {
        float k = (float(i) + 0.5) / 14.0, g = a + float(i) * 2.39996;
        vec2 o = vec2(cos(g) / lens.w, sin(g)) * px * k;
        vec3 v = viewPos(snap(uv + o)) - p;
        float dd = dot(v, v);
        occ += max(dot(v, n) - 0.012 * -p.z * 0.12, 0.0) / (sqrt(dd) + 1e-4) * smoothstep(reach * reach * 1.4, 0.0, dd);
    }
    finalColor = vec4(vec3(clamp(1.0 - occ / 14.0 * 2.1, 0.0, 1.0)), 1.0);
}
`

const lookAOBlurFS = lookPassHead + `
void main() {
    vec2 uv = gl_FragCoord.xy / res;
    float z = viewZ(textureLod(depthTex, uv, 0.0).r), s = 0.0, w = 0.0;
    for (int y = -2; y <= 2; y++) for (int x = -2; x <= 2; x++) {
        vec2 q = uv + vec2(x, y) / res;
        float k = 1.0 / (1.0 + abs(viewZ(textureLod(depthTex, q, 0.0).r) - z) * 40.0 / z);
        s += textureLod(auxTex, q, 0.0).r * k; w += k;
    }
    finalColor = vec4(vec3(s / w), 1.0);
}
`

const lookBrightFS = lookPassHead + `
void main() {
    vec2 uv = gl_FragCoord.xy / res, t = 0.5 / res;
    vec3 c = vec3(0.0); float w = 0.0;
    for (int y = -1; y <= 1; y += 2) for (int x = -1; x <= 1; x += 2) {
        vec3 q = min(textureLod(sceneTex, uv + vec2(x, y) * t, 0.0).rgb, vec3(30.0));
        float k = 1.0 / (1.0 + max(q.r, max(q.g, q.b))); // tames sparkling pixels
        c += q * k; w += k;
    }
    c /= w;
    float l = max(c.r, max(c.g, c.b));
    finalColor = vec4(c * max(l - 1.6, 0.0) / max(l, 1e-4), 1.0);
}
`

const lookFinalFS = lookPassHead + `
uniform sampler2D bloomTex;
uniform float field; // as in lookLib
uniform float ssaa; // scene pixels per window pixel
LIBTONE
// spread is size l of the bright light, smoothed so that its pixels, many of
// the window's wide, do not show: a cubic B-spline in four reads.
vec3 spread(vec2 uv, float l) {
    vec2 n = vec2(textureSize(bloomTex, int(l))), p = uv * n - 0.5, f = fract(p);
    p -= f;
    vec2 a = f * f, b = a * f;
    vec2 w0 = (1.0 - f) * (1.0 - f) * (1.0 - f) / 6.0, w1 = (4.0 - 6.0 * a + 3.0 * b) / 6.0, w3 = b / 6.0, w2 = 1.0 - w0 - w1 - w3;
    vec2 g0 = w0 + w1, g1 = w2 + w3, q0 = (p - 0.5 + w1 / g0) / n, q1 = (p + 1.5 + w3 / g1) / n;
    return (textureLod(bloomTex, q0, l).rgb * g0.x + textureLod(bloomTex, vec2(q1.x, q0.y), l).rgb * g1.x) * g0.y +
        (textureLod(bloomTex, vec2(q0.x, q1.y), l).rgb * g0.x + textureLod(bloomTex, q1, l).rgb * g1.x) * g1.y;
}
void main() {
    vec2 uv = gl_FragCoord.xy / res;
    // Average the scene's extra pixels after tone mapping, so bright edges stay smooth.
    int k = int(ceil(ssaa));
    vec3 c = vec3(0.0);
    vec3 glow = vec3(0.0);
    for (int i = BLOOMLEVELS - 1; i > 0; i--) glow = (glow + spread(uv, float(i))) * 0.85;
    glow = (glow + textureLod(bloomTex, uv, 0.0).rgb) * 0.16;
    for (int y = 0; y < k; y++) for (int x = 0; x < k; x++) {
        vec2 q = uv + ((vec2(x, y) + 0.5) / float(k) - 0.5) / res;
        vec3 l = texture(sceneTex, q).rgb;
        float ao = texture(auxTex, q).r;
        float lum = dot(l, vec3(0.2126, 0.7152, 0.0722));
        l *= mix(ao, 1.0, clamp(lum * 0.45, 0.0, 0.75));
        c += tone(l + glow);
    }
    c /= float(k * k);
    float grain = fract(sin(dot(gl_FragCoord.xy, vec2(12.9898, 78.233))) * 43758.5453) - 0.5;
    if (field > 0.5) { // a film print: less color, darker shadows, cool in the dark and warm in the light
        float g = dot(c, vec3(0.2126, 0.7152, 0.0722));
        c = mix(vec3(g), c, 0.86) * mix(vec3(0.97, 0.99, 1.02), mix(vec3(1.03, 1.0, 0.95), vec3(0.95, 1.0, 1.03), clamp((glow.b - glow.r) * 1.2, 0.0, 1.0)), smoothstep(0.05, 0.75, g)); // but not in a strong blue light
        c = mix(c, c * c * (3.0 - 2.0 * c), 0.20) + grain * 0.012;
    }
    // A little contrast and a faint vignette.
    c = mix(c, c * c * (3.0 - 2.0 * c), 0.22);
    vec2 v = uv - 0.5;
    c *= 1.0 - dot(v, v) * 0.32;
    c += grain / 255.0; // no banding
    finalColor = vec4(c, 1.0);
}
`

// lookOverlayFS draws raylib's own shapes (rings, beams, shots) into the
// light buffer at about their usual brightness.
const lookOverlayFS = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform float gain;
out vec4 finalColor;
void main() {
    vec4 c = texture(texture0, fragTexCoord) * colDiffuse * fragColor;
    finalColor = vec4(pow(c.rgb, vec3(2.2)) * gain, c.a);
}
`

// lookFS assembles a scene fragment shader for a quality level.
func lookFS(q Quality, parts ...string) string {
	head := "#version 330\n"
	if q == QualityLow {
		head += "#define LOW\n"
	}
	return head + strings.Join(parts, "\n")
}

// toLight rewrites a display-color fragment shader so that it writes light:
// its main is renamed and wrapped.
func toLight(fs string, gain string) string {
	fs = strings.Replace(fs, "void main()", "void displayMain()", 1)
	return fs + "\nvoid main() { displayMain(); finalColor.rgb = pow(max(finalColor.rgb, 0.0), vec3(2.2)) * " + gain + "; }\n"
}

// toneSource is the tone curve cut out of lookLib for the final pass.
func toneSource() string {
	i := strings.Index(lookLib, "vec3 tone(")
	j := strings.Index(lookLib, "vec4 outColor(")
	return lookLib[i:j]
}

func replaceTone(s string) string { return strings.Replace(s, "LIBTONE", toneSource(), 1) }
