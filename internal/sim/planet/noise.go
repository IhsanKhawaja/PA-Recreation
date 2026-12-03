package planet

import (
	"math"
	"math/rand/v2"
)

// Noise is seeded 3D gradient (Perlin) noise. It is deterministic for a given RNG state.
type Noise struct {
	perm [512]uint8
}

// NewNoise builds a permutation table from rng.
func NewNoise(rng *rand.Rand) *Noise {
	n := &Noise{}
	var p [256]uint8
	for i := range p {
		p[i] = uint8(i)
	}
	rng.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	for i := range n.perm {
		n.perm[i] = p[i&255]
	}
	return n
}

func fade(t float64) float64 { return float64(t * t * t * (float64(t*(float64(t*6)-15)) + 10)) }

func lerp(a, b, t float64) float64 { return a + float64(t*(b-a)) }

func grad(h uint8, x, y, z float64) float64 {
	switch h & 15 {
	case 0, 12:
		return x + y
	case 1, 14:
		return -x + y
	case 2:
		return x - y
	case 3:
		return -x - y
	case 4:
		return x + z
	case 5:
		return -x + z
	case 6:
		return x - z
	case 7:
		return -x - z
	case 8:
		return y + z
	case 9, 13:
		return -y + z
	case 10:
		return y - z
	default: // 11, 15
		return -y - z
	}
}

// At returns noise at (x, y, z), roughly in [-1, 1].
func (n *Noise) At(x, y, z float64) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	xi, yi, zi := int(fx)&255, int(fy)&255, int(fz)&255
	x, y, z = x-fx, y-fy, z-fz
	u, v, w := fade(x), fade(y), fade(z)
	p := &n.perm
	a := int(p[xi]) + yi
	aa, ab := int(p[a])+zi, int(p[a+1])+zi
	b := int(p[xi+1]) + yi
	ba, bb := int(p[b])+zi, int(p[b+1])+zi
	return lerp(
		lerp(
			lerp(grad(p[aa], x, y, z), grad(p[ba], x-1, y, z), u),
			lerp(grad(p[ab], x, y-1, z), grad(p[bb], x-1, y-1, z), u), v),
		lerp(
			lerp(grad(p[aa+1], x, y, z-1), grad(p[ba+1], x-1, y, z-1), u),
			lerp(grad(p[ab+1], x, y-1, z-1), grad(p[bb+1], x-1, y-1, z-1), u), v),
		w)
}

// FBM sums octaves of noise (fractal Brownian motion), normalized to roughly [-1, 1].
func (n *Noise) FBM(x, y, z float64, octaves int, lacunarity, gain float64) float64 {
	sum, amp, freq, norm := 0.0, 1.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += float64(amp * n.At(float64(x*freq), float64(y*freq), float64(z*freq)))
		norm += amp
		amp = float64(amp * gain)
		freq = float64(freq * lacunarity)
	}
	return sum / norm
}
