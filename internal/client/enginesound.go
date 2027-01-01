package client

import (
	"encoding/binary"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
)

// The rumble of burning Planet Engines. It is made when it is first needed, from the steady roar in
// the game's own recording of a rocket: slower, so that it is deeper, and without its hiss. Two
// copies of it take turns, each swelling while the other fades, so it goes on for as long as the
// engines burn.

const (
	rumbleRate = 22050
	rumbleLong = 4.8  // seconds; the next one starts when this one is half over
	rumbleSlow = 0.55 // how fast the recording runs
	rumbleCut  = 260  // Hz: little above it is left
	rumbleGain = 1.5  // against the other effects

	beamSlow, beamCut = 0.36, 420 // the same of a Drone Burner's beam (fallout.go): slower still, and with more of its hiss
)

// engineSound is the rumble on its way to the speakers.
type engineSound struct {
	asked  bool
	made   chan []byte // a wave file
	ready  bool
	sounds [2]rl.Sound
	next   int
	wait   float64 // seconds until the next one starts
	level  float64 // how loud it is now
	lit    bool    // the bang of the start has been heard
}

// rumbleFrom makes the rumble out of a recording x with rate samples a second, mono.
//
// slow is how fast the recording runs, and little above cut Hz is left.
func rumbleFrom(x []float32, rate int, slow, cut float64) []int16 {
	from, to := 0.25*float64(rate), 3.4*float64(rate) // where it roars evenly
	to = min(to, float64(len(x)-2))
	if to-from < float64(rate)/2 {
		return nil
	}
	n := int(rumbleLong * rumbleRate)
	out := make([]float64, n)
	step := slow * float64(rate) / rumbleRate
	span := to - from
	at := func(p float64) float64 { // the recording over and over, its ends laid over each other
		p = math.Mod(p, span*0.8)
		read := func(p float64) float64 {
			i := int(from + p)
			k := from + p - float64(i)
			return float64(x[i])*(1-k) + float64(x[i+1])*k
		}
		if p < span*0.2 {
			k := p / (span * 0.2)
			return read(p)*math.Sqrt(k) + read(p+span*0.8)*math.Sqrt(1-k)
		}
		return read(p)
	}
	k := 1 - math.Exp(-2*math.Pi*cut/rumbleRate)
	low, lower, drift, sum := 0.0, 0.0, 0.0, 0.0
	for i := range out {
		low += k * (at(float64(i)*step) - low)
		lower += k * (low - lower)
		drift += 0.004 * (lower - drift) // nothing that only moves the speaker
		out[i] = lower - drift
		sum += out[i] * out[i]
	}
	loud := 0.16 / math.Max(math.Sqrt(sum/float64(n)), 1e-9)
	pcm := make([]int16, n)
	for i, v := range out {
		swell := math.Sin(math.Pi * float64(i) / float64(n-1)) // two of them half a length apart are as loud as one
		pcm[i] = int16(32000 * math.Tanh(v*loud*swell))
	}
	return pcm
}

// waveFile is a WAV file of mono samples.
func waveFile(pcm []int16, rate int) []byte {
	le := binary.LittleEndian
	size := uint32(2 * len(pcm))
	b := append([]byte("RIFF"), le.AppendUint32(nil, 36+size)...)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, uint32(rate))
	b = le.AppendUint32(b, uint32(2*rate))
	b = le.AppendUint16(b, 2)
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, size)
	for _, v := range pcm {
		b = le.AppendUint16(b, uint16(v))
	}
	return b
}

// makeRumble does the work, beside the game.
func makeRumble(slow, cut float64) chan []byte {
	out := make(chan []byte, 1)
	go func() {
		data, err := soundFiles.ReadFile(takeFile(sfxLiftoff, 0))
		if err != nil {
			out <- nil
			return
		}
		w := rl.LoadWaveFromMemory(".ogg", data, int32(len(data)))
		if w.FrameCount == 0 || w.Channels != 1 {
			out <- nil
			return
		}
		x := rl.LoadWaveSamples(w)
		pcm := rumbleFrom(x, int(w.SampleRate), slow, cut)
		rl.UnloadWaveSamples(x)
		rl.UnloadWave(w)
		if pcm == nil {
			out <- nil
			return
		}
		out <- waveFile(pcm, rumbleRate)
	}()
	return out
}

// burnLoud is how loud the engines are for the camera, 0..1: of those on the body it is at.
func (a *App) burnLoud(alpha float64) float64 {
	loud := 0.0
	cam := a.camView().Pos
	for i := range a.burn.on {
		e := &a.burn.on[i]
		if e.body != a.focus {
			continue
		}
		at := a.bodyPos(e.body, alpha).Add(e.local).Add(e.up.Scale(lookgen.BellLip * e.radius))
		loud = max(loud, math.Min(e.heat, 1)*(0.4+0.6*math.Min(e.reach, 1))*distanceGain(at.Dist(cam), 1.4*a.bodyRadius(e.body)))
	}
	return loud
}

// soundBurn keeps the rumble going. Call it once a frame, which took frame seconds.
func (a *App) soundBurn(alpha, frame float64) {
	s := &a.burn.sound
	if !a.audio.ok {
		return
	}
	lit := false
	for i := range a.burn.on {
		e := &a.burn.on[i]
		lit = lit || e.t > 0.7
		if e.t > 0.7 && e.t < 1.2 && !s.lit && e.body == a.focus { // it catches
			a.play(sfxLiftoff, 0.9)
		}
	}
	s.lit = lit
	want := 0.0
	if len(a.burn.on) > 0 && a.frameDt > 0 {
		want = a.burnLoud(alpha)
	}
	s.run(a, want, rumbleGain, frame, func() chan []byte { return makeRumble(rumbleSlow, rumbleCut) })
}

// run keeps s going, want loud (0..1, times gain), in a frame that took frame seconds. make makes the sound.
func (s *engineSound) run(a *App, want, gain, frame float64, make func() chan []byte) {
	if !a.audio.ok || want == 0 && s.level == 0 {
		return
	}
	s.level += (want - s.level) * (1 - math.Exp(-frame*3.5))
	if want == 0 && s.level < 0.004 {
		s.level, s.wait = 0, 0
		if s.ready {
			for i := range s.sounds {
				if rl.IsSoundPlaying(s.sounds[i]) {
					rl.StopSound(s.sounds[i])
				}
			}
		}
		return
	}
	if !s.ready {
		if !s.asked {
			s.asked, s.made = true, make()
		}
		select {
		case file := <-s.made:
			if file == nil {
				return
			}
			w := rl.LoadWaveFromMemory(".wav", file, int32(len(file)))
			s.sounds[0] = rl.LoadSoundFromWave(w)
			s.sounds[1] = rl.LoadSoundAlias(s.sounds[0])
			rl.UnloadWave(w)
			s.ready = true
		default:
			return
		}
	}
	if a.menuOn() {
		gain *= menuBattle
	}
	for i := range s.sounds {
		rl.SetSoundVolume(s.sounds[i], float32(audioSFX*gain*s.level*a.settings.Audio.Effects))
	}
	if s.wait -= frame; s.wait <= 0 {
		rl.PlaySound(s.sounds[s.next])
		s.next, s.wait = 1-s.next, max(s.wait, -0.1)+rumbleLong/2
	}
}

// unload frees the rumble, before the sound device closes.
func (s *engineSound) unload() {
	if s.ready {
		rl.UnloadSoundAlias(s.sounds[1])
		rl.UnloadSound(s.sounds[0])
	}
	*s = engineSound{}
}
