package client

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The sound of a filmed match (branch film/practice-match, not for main): the
// game's own mixer and conductor decide what is heard, the log says when, and
// PlayMix makes a file of it, without a sound device.

const playRate = 48000

const playSoundSeed = 4242

// startHearing lets the mixer and the conductor run without a device.
func (a *App) startHearing() {
	a.audio = audio{ok: true, mix: newMixer(playSoundSeed), band: newConductor(playSoundSeed), master: -1}
	for l := range decodeSounds() {
		a.audio.mix.length[l.id][l.take] = float64(l.wave.FrameCount) / float64(l.wave.SampleRate)
		rl.UnloadWave(l.wave)
	}
	a.pl.musicAt = map[string]float64{}
	a.pl.musicLen = map[string]float64{}
}

// heard notes an effect: "S frame id take twin gain pitch pan", and the one it cuts short.
func (p *playRun) heard(c cue, stop *cue) {
	if p.sounds == nil {
		return
	}
	if stop != nil {
		fmt.Fprintf(p.sounds, "X %d %d %d %d\n", p.st.frame, stop.id, stop.take, stop.twin)
	}
	fmt.Fprintf(p.sounds, "S %d %d %d %d %.5f %.5f %.4f\n", p.st.frame, c.id, c.take, c.twin, c.gain, c.pitch, c.pan)
}

// hearMusic notes the music of a frame, "M frame piece seconds level", and
// tells the conductor when a piece is over.
func (p *playRun) hearMusic(au *audio) {
	for m := range au.band.decks {
		d := &au.band.decks[m]
		if d.piece < 0 || d.level == 0 {
			continue
		}
		name := musicFiles[m][d.piece]
		if _, ok := p.musicLen[name]; !ok {
			w := musicWave(name)
			p.musicLen[name] = float64(w.FrameCount) / float64(w.SampleRate)
			rl.UnloadWave(w)
		}
		if p.musicNow[m] != name { // a new piece starts at its beginning
			p.musicNow[m], p.musicAt[name] = name, 0
		}
		fmt.Fprintf(p.sounds, "M %d %s %.5f %.4f\n", p.st.frame, name, p.musicAt[name], d.level*d.level*(3-2*d.level))
		if p.musicAt[name] += 1.0 / 60; p.musicAt[name] >= p.musicLen[name] {
			au.band.ended(mood(m))
			p.musicNow[m] = ""
		}
	}
}

func musicWave(name string) rl.Wave {
	data, err := soundFiles.ReadFile("sounds/" + name + ".ogg")
	if err != nil {
		return rl.Wave{}
	}
	return rl.LoadWaveFromMemory(".ogg", data, int32(len(data)))
}

// stereo is w as pairs of samples at playRate.
func stereo(w rl.Wave) [][2]float32 {
	if w.FrameCount == 0 {
		return nil
	}
	rl.WaveFormat(&w, playRate, 32, 2)
	out := make([][2]float32, w.FrameCount)
	copy(out, unsafe.Slice((*[2]float32)(w.Data), int(w.FrameCount)))
	rl.UnloadWave(w)
	return out
}

// PlayMix writes the sound of a match, frames long, from what a run of its log
// heard (PlayConfig.Sound), as loud as the game plays it, then all of it brought
// up until the loudest moment is just below full.
func PlayMix(heard, wav string, frames int) error {
	f, err := os.Open(heard)
	if err != nil {
		return err
	}
	defer f.Close()
	at := func(frame int) int { return int(float64(frame-1) / 60 * playRate) }
	out := make([][2]float32, at(frames+1))
	takes := map[[2]int][][2]float32{}
	for l := range decodeSounds() {
		takes[[2]int{int(l.id), l.take}] = stereo(l.wave)
	}
	music := map[string][][2]float32{}
	_, musicV := audioLevels(DefaultSettings().Audio)
	effects := audioSFX * DefaultSettings().Audio.Effects
	type shot struct {
		from, end   int
		gain, pitch float64
		left, right float64
		data        [][2]float32
	}
	var shots []*shot
	last := map[[3]int]*shot{} // the twin that is playing
	for sc := bufio.NewScanner(f); sc.Scan(); {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "M "):
			var fr int
			var name string
			var sec, level float64
			if n, _ := fmt.Sscanf(l, "M %d %s %g %g", &fr, &name, &sec, &level); n < 4 {
				continue
			}
			if music[name] == nil {
				music[name] = stereo(musicWave(name))
			}
			m, from, v := music[name], int(sec*playRate+0.5), float32(level)*musicV*0.6875
			for i := at(fr); i < min(at(fr+1), len(out)); i++ {
				if j := from + i - at(fr); j < len(m) {
					out[i][0] += m[j][0] * v
					out[i][1] += m[j][1] * v
				}
			}
		case strings.HasPrefix(l, "X "):
			var fr int
			var k [3]int
			fmt.Sscanf(l, "X %d %d %d %d", &fr, &k[0], &k[1], &k[2])
			if s := last[k]; s != nil {
				s.end = min(s.end, at(fr))
			}
		case strings.HasPrefix(l, "S "):
			var fr int
			var k [3]int
			var pan float64
			s := &shot{}
			if n, _ := fmt.Sscanf(l, "S %d %d %d %d %g %g %g", &fr, &k[0], &k[1], &k[2], &s.gain, &s.pitch, &pan); n < 7 {
				continue
			}
			s.data = takes[[2]int{k[0], k[1]}]
			s.from = at(fr)
			s.end = s.from + int(float64(len(s.data))/s.pitch)
			r := (pan + 1) / 2 // raylib's law
			s.right, s.left = 0.5*r*(3-r*r), 0.5*(1-r)*(3-(1-r)*(1-r))
			if o := last[k]; o != nil {
				o.end = min(o.end, s.from)
			}
			last[k] = s
			shots = append(shots, s)
		}
	}
	for _, s := range shots {
		for i := s.from; i < min(s.end, len(out)); i++ {
			t := float64(i-s.from) * s.pitch
			j := int(t)
			if j+1 >= len(s.data) {
				break
			}
			u := float32(t - float64(j))
			g := effects * s.gain
			out[i][0] += (s.data[j][0]*(1-u) + s.data[j+1][0]*u) * float32(g*s.left)
			out[i][1] += (s.data[j][1]*(1-u) + s.data[j+1][1]*u) * float32(g*s.right)
		}
	}
	top := 1e-6
	for _, x := range out {
		top = max(top, math.Abs(float64(x[0])), math.Abs(float64(x[1])))
	}
	fmt.Printf("sound: %d effects, %d pieces of music, loudest %.2f before levelling\n", len(shots), len(music), top)
	pcm := make([]byte, 0, len(out)*4+44)
	pcm = append(pcm, "RIFF"...)
	u32 := func(v int) { pcm = binary.LittleEndian.AppendUint32(pcm, uint32(v)) }
	u32(36 + len(out)*4)
	pcm = append(pcm, "WAVEfmt "...)
	u32(16)
	u32(1 | 2<<16) // PCM, two channels
	u32(playRate)
	u32(playRate * 4)
	u32(4 | 16<<16)
	pcm = append(pcm, "data"...)
	u32(len(out) * 4)
	for _, x := range out {
		for _, v := range x {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(float64(v)*0.89/top*32767)))
		}
	}
	return os.WriteFile(wav, pcm, 0o644)
}
