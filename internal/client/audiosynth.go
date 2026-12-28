package client

import "math"

// AU1: procedural sound synthesis. Pure Go (no raylib) so it can be tested
// without an audio device. Every function returns mono samples in [-1, 1].

const audioRate = 22050 // samples per second

// noise is a tiny deterministic LCG so sounds are identical every run.
type noise uint32

func (n *noise) next() float64 {
	*n = *n*1664525 + 1013904223
	return float64(*n>>8)/float64(1<<23) - 1
}

func samplesFor(sec float64) int { return int(sec * audioRate) }

// synthTone is a pitch sweep from f0 to f1 Hz with an exponential decay;
// noiseMix (0..1) blends in white noise.
func synthTone(sec, f0, f1, decay, noiseMix float64, seed uint32) []float64 {
	n := samplesFor(sec)
	out := make([]float64, n)
	nz := noise(seed)
	phase := 0.0
	for i := range out {
		t := float64(i) / audioRate
		k := float64(i) / float64(max(n-1, 1))
		f := f0 + (f1-f0)*k
		phase += 2 * math.Pi * f / audioRate
		env := math.Exp(-decay*t) * math.Min(1, float64(i)/40) // 40-sample attack: no click
		out[i] = env * ((1-noiseMix)*math.Sin(phase) + noiseMix*nz.next())
	}
	return normalize(out, 0.9)
}

// synthExplosion is low-passed noise with a slow decay.
func synthExplosion(sec float64, seed uint32) []float64 {
	n := samplesFor(sec)
	out := make([]float64, n)
	nz := noise(seed)
	lp := 0.0
	for i := range out {
		t := float64(i) / audioRate
		lp += 0.08 * (nz.next() - lp)
		out[i] = lp * math.Exp(-5*t) * math.Min(1, float64(i)/60)
	}
	return normalize(out, 0.9)
}

// synthWhoosh is air rushing up to a point and away: noise through a narrow
// filter whose pitch climbs and falls, over a low hum that follows it.
func synthWhoosh(sec float64, seed uint32) []float64 {
	n := samplesFor(sec)
	out := make([]float64, n)
	nz := noise(seed)
	var low, band, phase float64
	for i := range out {
		k := float64(i) / float64(max(n-1, 1))
		swell := math.Pow(math.Sin(math.Pi*math.Pow(k, 0.7)), 2) // loudest at about a third
		f := 260 + 1900*swell
		g := 2 * math.Sin(math.Pi*f/audioRate)
		low += g * band
		band += g * (nz.next() - low - 0.35*band)
		phase += 2 * math.Pi * (70 + 130*swell) / audioRate
		out[i] = swell * (band + 0.5*math.Sin(phase))
	}
	return normalize(out, 0.8)
}

// synthChime is two sines one after the other (a soft two-note chime).
func synthChime(sec, f0, f1 float64) []float64 {
	n := samplesFor(sec)
	out := make([]float64, n)
	half := max(n/2, 1)
	for i := range out {
		t := float64(i) / audioRate
		f, t0 := f0, t
		if i >= half {
			f, t0 = f1, t-float64(half)/audioRate
		}
		out[i] = math.Sin(2*math.Pi*f*t) * math.Exp(-6*t0) * math.Min(1, float64(i%half)/80)
	}
	return normalize(out, 0.8)
}

// synthPad is a seamless looping ambient pad: detuned sine/triangle chord
// tones whose frequencies are rounded to whole cycles over the loop, with a
// slow volume swell whose period is the loop length.
func synthPad(sec float64) []float64 {
	n := samplesFor(sec)
	out := make([]float64, n)
	dur := float64(n) / audioRate
	chord := []float64{110, 130.81, 164.81, 196, 246.94} // A2 C3 E3 G3 B3
	var freqs []float64
	for _, c := range chord {
		for _, d := range []float64{-0.6, 0.6} { // detuned pair
			freqs = append(freqs, math.Round((c+d)*dur)/dur) // whole cycles: seamless loop
		}
	}
	for i := range out {
		t := float64(i) / audioRate
		v := 0.0
		for j, f := range freqs {
			p := f * t
			if j%2 == 0 {
				v += math.Sin(2 * math.Pi * p)
			} else { // triangle
				v += 2*math.Abs(2*(p-math.Floor(p+0.5))) - 1
			}
		}
		swell := 0.6 + 0.4*math.Sin(2*math.Pi*t/dur)
		out[i] = v * swell
	}
	return normalize(out, 0.7)
}

// normalize scales s so its peak is exactly peak (silence is left alone).
func normalize(s []float64, peak float64) []float64 {
	m := 0.0
	for _, v := range s {
		m = math.Max(m, math.Abs(v))
	}
	if m > 0 {
		for i := range s {
			s[i] *= peak / m
		}
	}
	return s
}

// pcm16 converts samples to 16-bit little-endian PCM bytes.
func pcm16(s []float64) []byte {
	b := make([]byte, 2*len(s))
	for i, v := range s {
		x := int16(math.Max(-1, math.Min(1, v)) * 32767)
		b[2*i] = byte(x)
		b[2*i+1] = byte(uint16(x) >> 8)
	}
	return b
}

// rateLimiter allows at most max plays per window seconds.
type rateLimiter struct {
	max    int
	window float64
	times  []float64
}

// allow reports whether a play at time now (seconds) is allowed, and records it.
func (r *rateLimiter) allow(now float64) bool {
	k := 0
	for _, t := range r.times {
		if now-t < r.window {
			r.times[k] = t
			k++
		}
	}
	r.times = r.times[:k]
	if len(r.times) >= r.max {
		return false
	}
	r.times = append(r.times, now)
	return true
}

// distanceGain is the volume factor for a sound dist away from the camera,
// relative to a reference distance ref: 1 up close, falling off smoothly.
func distanceGain(dist, ref float64) float64 {
	if ref <= 0 {
		ref = 1
	}
	q := dist / ref
	return math.Max(0, math.Min(1, 1/(1+q*q)))
}
