package client

import "math"

// SK1: procedural galaxy skybox. Pure generator, no raylib: skyPixel gives
// the colour of one texel of an equirectangular map, baked once at startup
// (skyboxdraw.go).

const (
	// skyStrength is the one knob for the sky's overall brightness: no
	// channel of any texel exceeds it (0.18 = ~18% of full white).
	skyStrength = 0.18
	// skySeed is fixed so the sky is the same every run and every restart.
	skySeed uint32 = 0x5EED51C1
	// skyTexW and skyTexH are the baked map size (2:1 equirectangular).
	skyTexW, skyTexH = 1024, 512
	// skyStarCount is the number of single-pixel stars (drawn as points,
	// not baked, so they stay crisp).
	skyStarCount = 6000
	// skyStarAlphaMin and skyStarAlphaMax bound each star's opacity; alphas
	// are weighted toward the faint end.
	skyStarAlphaMin, skyStarAlphaMax = 0.02, 0.10
)

// Muted nebula tints: dusky blue, purple, teal.
var skyTints = [3][3]float64{{0.25, 0.35, 0.80}, {0.55, 0.28, 0.75}, {0.15, 0.62, 0.62}}

func skyHash(x, y, z int, seed uint32) float64 {
	h := uint32(x)*0x8da6b343 ^ uint32(y)*0xd8163841 ^ uint32(z)*0xcb1ab31f ^ seed
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	h *= 0x297a2d39
	h ^= h >> 15
	return float64(h) / 4294967296
}

// skyNoise is smooth 3D value noise in [0,1].
func skyNoise(x, y, z float64, seed uint32) float64 {
	ix, iy, iz := int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))
	fx, fy, fz := x-float64(ix), y-float64(iy), z-float64(iz)
	fx, fy, fz = fx*fx*(3-2*fx), fy*fy*(3-2*fy), fz*fz*(3-2*fz)
	lerp := func(a, b, t float64) float64 { return a + (b-a)*t }
	var c [2][2][2]float64
	for i := range c {
		for j := range c[i] {
			for k := range c[i][j] {
				c[i][j][k] = skyHash(ix+i, iy+j, iz+k, seed)
			}
		}
	}
	return lerp(lerp(lerp(c[0][0][0], c[1][0][0], fx), lerp(c[0][1][0], c[1][1][0], fx), fy),
		lerp(lerp(c[0][0][1], c[1][0][1], fx), lerp(c[0][1][1], c[1][1][1], fx), fy), fz)
}

func skyFBM(x, y, z float64, oct int, seed uint32) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for i := 0; i < oct; i++ {
		sum += amp * skyNoise(x, y, z, seed+uint32(i)*7919)
		norm += amp
		x, y, z, amp = x*2.03, y*2.03, z*2.03, amp*0.5
	}
	return sum / norm
}

func skySmooth(a, b, x float64) float64 {
	t := math.Min(1, math.Max(0, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// skyDirColor is the star-free sky colour seen along unit direction (x,y,z),
// each channel in [0,1] before the skyStrength scale.
func skyDirColor(x, y, z float64, seed uint32) (r, g, b float64) {
	// Milky Way: a soft band around a fixed tilted plane, patchy and dusty.
	const nx, ny, nz = 0.30, 0.86, 0.41
	d := x*nx + y*ny + z*nz
	band := math.Exp(-(d * d) / (2 * 0.16 * 0.16))
	patch := skyFBM(x*3, y*3, z*3, 4, seed)
	dust := skySmooth(0.5, 0.7, skyFBM(x*6+9, y*6, z*6, 3, seed+11))
	mw := band * (0.35 + 0.65*patch) * (1 - 0.7*dust)
	core := math.Exp(-((x-0.8)*(x-0.8) + (y-0.1)*(y-0.1) + (z-0.5)*(z-0.5)) * 3) // brighter bulge
	mw = math.Min(1, mw*(0.55+0.6*core))
	r, g, b = 0.85*mw, 0.82*mw, 0.95*mw

	// Nebulae: soft clouds, tint drifting between the three palette colours.
	cloud := skySmooth(0.5, 0.78, skyFBM(x*2+3, y*2, z*2, 5, seed+101)) * 0.55
	t := skyFBM(x*1.3, y*1.3+5, z*1.3, 2, seed+202) * 3
	for i, c := range skyTints {
		w := math.Max(0, 1-math.Abs(t-float64(i)-0.5)) // triangular blend weight
		r, g, b = r+cloud*w*c[0], g+cloud*w*c[1], b+cloud*w*c[2]
	}
	return math.Min(1, r), math.Min(1, g), math.Min(1, b)
}

// skyPixel is texel (px,py) of the w x h equirectangular map as 8-bit RGB.
// No channel exceeds skyStrength*255.
func skyPixel(px, py, w, h int, seed uint32) (r8, g8, b8 uint8) {
	lon := (float64(px) + 0.5) / float64(w) * 2 * math.Pi
	lat := (0.5 - (float64(py)+0.5)/float64(h)) * math.Pi
	cl := math.Cos(lat)
	r, g, b := skyDirColor(cl*math.Cos(lon), math.Sin(lat), cl*math.Sin(lon), seed)
	q := func(c float64) uint8 { return uint8(math.Round(c * skyStrength * 255)) }
	return q(r), q(g), q(b)
}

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
