package client

// One instanced quad draws every effect: smoke, fire, sparks, shots, rings,
// scorch marks and wakes. An instance's matrix is not a transform but sixteen
// numbers (fxQuad.matrix packs them):
//
//	column 0  position, size
//	column 1  axis (stretch direction or surface normal), turn
//	column 2  color, strength
//	column 3  kind, age 0..1, seed, ground radius
const lookFXVS = `#version 330
in vec3 vertexPosition;
in mat4 instanceTransform;
uniform mat4 mvp;
uniform vec3 camPos;
uniform vec3 camRight;
uniform vec3 camUp;
uniform vec3 planetPos;
out vec2 uv;
out vec3 fragPos;
flat out vec4 col;
flat out vec4 info;
flat out float size;
void main() {
    vec3 at = instanceTransform[0].xyz, ax = instanceTransform[1].xyz;
    size = instanceTransform[0].w;
    col = instanceTransform[2];
    info = instanceTransform[3];
    float turn = instanceTransform[1].w, k = info.x;
    uv = vertexPosition.xy;
    vec3 p;
    if (k > 1.5 && k < 3.5) { // streaks: as long as their axis, turned to face the camera
        vec3 side = cross(ax, camPos - at);
        side *= size / max(length(side), 1e-4);
        p = at + ax * uv.y + side * uv.x;
    } else if (k > 5.5 && k < 10.5) { // flat on the ground
        vec3 t = normalize(cross(ax, abs(ax.y) < 0.9 ? vec3(0, 1, 0) : vec3(1, 0, 0))), b = cross(ax, t);
        vec2 q = mat2(cos(turn), sin(turn), -sin(turn), cos(turn)) * uv;
        p = at + (t * q.x + b * q.y) * size;
        if ((k < 8.5 || k > 9.5) && size > SHEET) p -= ax * dot(p - at, p - at) / (2.0 * max(distance(at, planetPos), 1.0)); // the ground curves away under a large mark
    } else {
        vec2 q = mat2(cos(turn), sin(turn), -sin(turn), cos(turn)) * uv;
        p = at + (camRight * q.x + camUp * q.y) * size;
    }
    fragPos = p;
    gl_Position = mvp * vec4(p, 1.0);
    if (k > 3.5 && k < 5.5) { // light has no surface: test its depth from in front, or the ground cuts it in a line
        vec3 to = camPos - p;
        vec4 q = mvp * vec4(p + to * min(size * 1.2 / max(length(to), 1e-3), 0.6), 1.0);
        gl_Position.z = q.z / q.w * gl_Position.w;
    }
}
`

const lookFXFS = `
in vec2 uv;
in vec3 fragPos;
flat in vec4 col;
flat in vec4 info;
flat in float size;
uniform vec3 camRight;
uniform vec3 camUp;
out vec4 finalColor;
void main() {
    int kind = int(info.x + 0.5);
    float t = info.y, seed = info.z, r = length(uv);
    vec3 tint = toLinear(col.rgb), body = vec3(0.0), emit = vec3(0.0);
    float a = 0.0;
    float rim = smoothstep(1.0, 0.78, max(abs(uv.x), abs(uv.y))); // a ragged puff must not end at its square's edge
    vec2 q = uv * 0.21 + vec2(seed * 7.3, seed * 3.1);
    float up = length(fragPos - planetPos) - info.w; // height over the ground, to fade where a puff would cut into it
    float soft = info.w > 0.0 ? smoothstep(-0.1, 0.35, up / max(size, 0.1)) : 1.0;
    if (kind == 0) { // smoke and dust
        float n = texture(detailMap, q + t * 0.05).g * 0.65 + texture(detailMap, q * 2.7 - t * 0.09).g * 0.35;
        float d = smoothstep(1.0, 0.25, r + (n - 0.5) * 1.3 + t * 0.12) * rim;
        a = d * col.a * soft;
        if (a < 0.004) discard;
        vec3 N = normalize(camRight * uv.x + camUp * uv.y + cross(camRight, camUp) * sqrt(max(1.0 - r * r, 0.05)) + (n - 0.5) * 0.9);
        Sky s = skyAt(fragPos);
        body = tint * (s.sun * (0.10 + 0.22 * max(dot(N, s.L) * 0.6 + 0.4, 0.0)) * (0.55 + 0.9 * (n - 0.3)) + skyLight(s, N, 1.0) * 0.75);
    } else if (kind == 1) { // fire: hot in the middle and early, sooty at the edge and late
        float n = texture(detailMap, q + vec2(t * 0.10, -t * 0.22)).g * 0.6 + texture(detailMap, q * 2.9 + t * 0.2).g * 0.4;
        float d = smoothstep(1.0, 0.1, r + (n - 0.5) * 1.5 + t * 0.25) * rim;
        float heat = clamp(d * 1.5 - t * 1.25 + (n - 0.5) * 0.6, 0.0, 1.0);
        emit = mix(mix(vec3(0.9, 0.09, 0.01), vec3(1.0, 0.36, 0.05), smoothstep(0.0, 0.45, heat)), vec3(1.0, 0.80, 0.42), smoothstep(0.45, 1.0, heat)) * heat * heat * 6.0 * col.a;
        a = d * (1.0 - t) * 0.75 * soft * min(col.a * 1.25, 1.0);
        body = vec3(0.022, 0.017, 0.014);
        emit *= soft;
    } else if (kind == 2) { // spark
        float w = (1.0 - uv.x * uv.x), l = smoothstep(-1.0, 0.8, uv.y) * smoothstep(1.0, 0.85, uv.y);
        emit = mix(vec3(1.0, 0.30, 0.06), vec3(1.0, 0.75, 0.36), 1.0 - t) * w * w * l * 14.0 * (1.0 - t) * col.a;
    } else if (kind == 3) { // shot: a white-hot core in a colored sheath
        float x = uv.x, y = uv.y * 0.5 + 0.5;
        float tail = pow(y, 1.6) * smoothstep(1.0, 0.93, y);
        float core = exp(-x * x * 26.0), sheath = exp(-x * x * 5.0);
        emit = (vec3(1.0) * core * 9.0 + tint * sheath * 5.0) * tail * col.a;
    } else if (kind == 4) { // flash
        float an = atan(uv.y, uv.x);
        float ray = pow(0.5 + 0.5 * sin(an * 5.0 + seed * 40.0), 3.0) * 0.6 + 0.4;
        float g = exp(-r * r * 9.0) * 1.6 + exp(-r * 6.0) * ray;
        emit = tint * g * smoothstep(1.0, 0.6, r) * 11.0 * col.a * (1.0 - t);
    } else if (kind == 5) { // soft glow
        float g = smoothstep(1.0, 0.0, r);
        emit = tint * (g * g * g * 1.1 + exp(-r * r * 40.0) * 2.0) * col.a * (1.0 - t);
    } else if (kind == 6) { // shock ring on the ground
        float n = texture(detailMap, uv / max(r, 0.01) * 0.30 + seed * 5.0).g, m = texture(detailMap, uv * 1.4 + seed).g;
        float w = smoothstep(0.66 + 0.16 * n, 0.95, r) * smoothstep(1.0, 0.95, r - 0.05 * (1.0 - n)) * smoothstep(0.25, 0.7, n * 0.6 + m * 0.6);
        a = w * (1.0 - t) * (1.0 - t) * 0.38 * col.a;
        Sky s = skyAt(fragPos);
        body = vec3(0.45, 0.38, 0.30) * (s.sun * 0.22 + skyLight(s, s.up, 1.0) * 0.6);
        emit = vec3(1.0, 0.45, 0.14) * w * pow(1.0 - t, 4.0) * 1.8 * col.a;
    } else if (kind == 7) { // scorched ground, embers glowing at first
        float n = texture(detailMap, q).g * 0.6 + texture(detailMap, q * 3.1).g * 0.4;
        float d = smoothstep(0.95, 0.25, r + (n - 0.5) * 1.1) * rim;
        a = d * 0.88 * col.a * smoothstep(1.0, 0.75, t);
        body = vec3(0.010, 0.009, 0.008) * (0.4 + skyAt(fragPos).day);
        emit = vec3(1.0, 0.22, 0.03) * d * d * d * smoothstep(0.52, 0.75, n) * 3.5 * exp(-t * 14.0) * col.a;
    } else if (kind == 9) { // an open teleporter: ripples running in to a bright rim (t counts seconds)
        float an = atan(uv.y, uv.x);
        float n = texture(detailMap, uv * 0.35 + vec2(t * 0.021, -t * 0.033)).g, m = texture(detailMap, uv * 0.8 + vec2(-t * 0.05, t * 0.037)).g;
        float w = r + (n - 0.5) * 0.45;
        float wave = 0.5 + 0.5 * sin(w * 21.0 + t * 3.4 + 2.0 * sin(an * 2.0 + t * 0.5));
        float veil = 0.25 + 0.75 * smoothstep(0.30, 0.75, m * 0.6 + wave * 0.4);
        float hem = smoothstep(0.72, 0.99, r + (m - 0.5) * 0.10), edge = smoothstep(1.0, 0.975, r);
        a = (0.5 + 0.2 * r) * edge * col.a;
        body = tint * 0.05;
        emit = (tint * tint * (0.22 + 0.75 * veil * veil + 2.4 * hem) + tint * pow(wave * m * 1.4, 5.0) * 0.5) * edge * col.a;
    } else if (kind == 10) { // the front of a shockwave, WAVE inside the edge, and the dust it leaves behind (t is how far it has come)
        float b = size * (1.0 - r) - WAVE;
        float n = texture(detailMap, uv / max(r, 0.01) * 0.9 + vec2(size * 0.004, seed)).g * 0.6 + texture(detailMap, uv * size * 0.012 + seed).g * 0.4;
        float lip = smoothstep(-WAVE, 0.0, b) * exp(-max(b, 0.0) / (2.0 + size * 0.02));
        float haze = smoothstep(-1.0, 2.0, b) * exp(-max(b, 0.0) / (6.0 + size * 0.13)) * smoothstep(0.25, 0.75, n);
        a = clamp(lip * (0.6 + 0.4 * n) + haze * 0.55, 0.0, 0.9) * col.a;
        Sky s = skyAt(fragPos);
        body = vec3(0.72, 0.64, 0.54) * (s.sun * 0.24 + skyLight(s, s.up, 1.0) * 0.7);
        emit = (mix(vec3(1.0, 0.30, 0.06), vec3(1.0, 0.78, 0.45), lip) * (lip * 2.6 + haze * 0.8) * pow(1.0 - t, 1.5) + vec3(1.0, 0.8, 0.6) * lip * 0.5) * col.a;
    } else if (kind == 11) { // the dome over it: thin air, seen where the eye looks along it
        float e = r * size / max(size - WAVE, 0.1);
        float rim = pow(min(e, 1.0), 9.0) * smoothstep(1.0 + WAVE / max(size, 1.0), 1.0, e);
        a = (rim * 0.30 + 0.03 * step(e, 1.0)) * col.a;
        Sky s = skyAt(fragPos);
        body = vec3(0.85, 0.88, 0.92) * (s.sun * 0.22 + skyLight(s, s.up, 1.0) * 0.7);
        emit = vec3(1.0, 0.62, 0.30) * rim * pow(1.0 - t, 2.0) * 1.2 * col.a;
    } else { // wake: foam lying on the water
        float n = texture(detailMap, q + t * 0.03).a * 0.6 + texture(detailMap, q * 2.3).g * 0.4;
        float d = smoothstep(1.0, 0.2, r) * smoothstep(0.42 + 0.3 * t, 0.70, n + 0.18 * (1.0 - t));
        a = d * col.a * (1.0 - t);
        Sky s = skyAt(fragPos);
        body = vec3(0.80) * (s.sun * 0.26 + skyLight(s, s.up, 1.0) * 0.7);
    }
    // Burning fuel instead of light balls: less glare, more soot, thin tracers.
    if (kind == 5) emit *= 0.30 * exp(-r * r * 9.0);
    else if (kind == 4) emit *= 0.55 * exp(-r * r * 13.0);
    else if (kind == 1) { emit = emit * vec3(0.62, 0.42, 0.30); a = min(a * 1.45, 0.95); }
    else if (kind == 3) emit *= 0.55 * smoothstep(1.0, 0.15, abs(uv.x));
    else if (kind == 2) emit *= 0.6;
    else if (kind == 0) { body = mix(vec3(dot(body, vec3(0.3, 0.59, 0.11))), body, 0.7); a *= 0.85; }
    if (col.b > 1.5 * col.r && (kind == 1 || kind == 2 || kind == 6 || kind == 7 || kind == 10 || kind == 11)) // what burns blue (fallout.go)
        emit = emit.bgr * vec3(1.0, 1.25, 1.35) + vec3(0.0, 0.22, 0.0) * emit.r;
    if ((kind == 6 || kind == 7 || kind == 10) && size > SHEET) { // over a dip a large mark hangs in the air: don't show its edge against the sky
        float k = smoothstep(0.0, 0.10, abs(dot(normalize(fragPos - planetPos), normalize(fragPos - camPos))));
        a *= k;
        emit *= k;
    }
    if (direct > 0.5) { // Low draws display colors, where light adds up much faster
        float g = dot(body, vec3(0.3, 0.59, 0.11));
        body = mix(body, vec3(g), 0.5) * (kind == 8 ? 1.0 : 0.6);
        vec3 e = max(tone(emit * (kind == 5 || kind == 4 ? 0.06 : (kind == 1 ? 0.20 : 0.45))) - 0.004, 0.0);
        finalColor = vec4(tone(body) * a + e, a);
    }
    else finalColor = vec4(body * a + emit, a);
}
`
