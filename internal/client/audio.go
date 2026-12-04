package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// AU1: sound effects and ambient music, all synthesized at startup
// (audiosynth.go). Audio is only opened for real play (Config.Audio); a
// missing device just means silence.

const (
	audioMaster = 0.5
	audioMusic  = 0.25
	audioSFX    = 0.35
)

type sfxID int

const (
	sfxFire sfxID = iota
	sfxBoom
	sfxPlaced
	sfxFinished
	sfxClick
	sfxAck
	sfxAlertInfo // AL1 cues
	sfxAlertWarn
	sfxAlertLost
	sfxCount
)

type sfx struct {
	snd   rl.Sound
	limit rateLimiter
}

type audio struct {
	ok     bool
	music  rl.Sound
	sfx    [sfxCount]sfx
	clock  float64
	musicV float32
	master float32 // last values pushed to raylib, to skip redundant calls
}

// audioLevels is the effective master and music volume for the settings:
// the AU1 cap times the slider, each clamped to 0..1.
func audioLevels(s AudioSettings) (master, music float32) {
	c := func(v float64) float64 { return min(1, max(0, v)) }
	return float32(audioMaster * c(s.Master)), float32(audioMusic * c(s.Music))
}

// applyVolumes pushes the current settings to the master and music volume,
// so Settings sliders take effect immediately (effects are read per play).
func (a *App) applyVolumes() {
	au := &a.audio
	m, mu := audioLevels(a.settings.Audio)
	if m != au.master {
		au.master = m
		rl.SetMasterVolume(m)
	}
	if mu != au.musicV {
		au.musicV = mu
		rl.SetSoundVolume(au.music, mu)
	}
}

func loadSound(s []float64) rl.Sound {
	w := rl.NewWave(uint32(len(s)), audioRate, 16, 1, pcm16(s))
	return rl.LoadSoundFromWave(w)
}

// initAudio opens the device and synthesizes every sound. Safe to call
// with no audio device: it leaves the audio disabled.
func (a *App) initAudio() {
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		return
	}
	au := &a.audio
	au.ok = true
	set := a.settings.Audio
	au.music = loadSound(synthPad(16))
	au.master, au.musicV = audioLevels(set)
	rl.SetMasterVolume(au.master)
	rl.SetSoundVolume(au.music, au.musicV)
	sounds := [sfxCount][]float64{
		sfxFire:     synthTone(0.12, 1200, 300, 30, 0.35, 1),
		sfxBoom:     synthExplosion(0.9, 2),
		sfxPlaced:   synthTone(0.15, 300, 450, 18, 0.1, 3),
		sfxFinished: synthChime(0.5, 660, 990),
		sfxClick:    synthTone(0.04, 1800, 1500, 80, 0, 4),
		sfxAck:      synthTone(0.1, 500, 700, 25, 0, 5),

		sfxAlertInfo: synthChime(0.4, 520, 780),
		sfxAlertWarn: synthTone(0.2, 420, 360, 12, 0, 6),
		sfxAlertLost: synthChime(0.5, 440, 330),
	}
	limits := [sfxCount]int{sfxFire: 4, sfxBoom: 3, sfxPlaced: 2, sfxFinished: 2, sfxClick: 3, sfxAck: 1, sfxAlertInfo: 1, sfxAlertWarn: 1, sfxAlertLost: 1}
	for i, s := range sounds {
		au.sfx[i] = sfx{snd: loadSound(s), limit: rateLimiter{max: limits[i], window: 0.1}}
	}
}

func (a *App) closeAudio() {
	au := &a.audio
	if !au.ok {
		return
	}
	for _, s := range au.sfx {
		rl.UnloadSound(s.snd)
	}
	rl.UnloadSound(au.music)
	rl.CloseAudioDevice()
	au.ok = false
}

// updateAudio advances the clock and keeps the music looping.
func (a *App) updateAudio(frame float64) {
	au := &a.audio
	if !au.ok {
		return
	}
	au.clock += frame
	a.applyVolumes()
	if !rl.IsSoundPlaying(au.music) {
		rl.PlaySound(au.music)
	}
}

// play plays a sound at gain (0..1), if its rate limit allows.
func (a *App) play(id sfxID, gain float64) {
	au := &a.audio
	if !au.ok || gain < 0.02 {
		return
	}
	s := &au.sfx[id]
	if !s.limit.allow(au.clock) {
		return
	}
	rl.SetSoundVolume(s.snd, float32(audioSFX*a.settings.Audio.Effects*gain))
	rl.PlaySound(s.snd)
}

// playAt plays a sound for an event at a planet-local position, quieter the
// further it is from the camera. Events off the focused body are skipped.
func (a *App) playAt(id sfxID, body protocol.BodyID, pos mathx.Vec3) {
	if !a.audio.ok || body != a.focus {
		return
	}
	c := a.camera3D()
	cam := mathx.Vec3{X: float64(c.Position.X), Y: float64(c.Position.Y), Z: float64(c.Position.Z)}
	world := a.bodyPos(body, 1).Add(pos)
	a.play(id, distanceGain(world.Dist(cam), a.bodyRadius(body)))
}

// audioSnapshot triggers sounds from the difference between two snapshots.
func (a *App) audioSnapshot(prev, curr protocol.Snapshot) {
	if !a.audio.ok {
		return
	}
	var maxPrev protocol.ProjectileID
	for _, p := range prev.Projectiles {
		maxPrev = max(maxPrev, p.ID)
	}
	for _, p := range curr.Projectiles {
		if p.ID > maxPrev {
			a.playAt(sfxFire, p.Body, p.Pos)
		}
	}
	// Units are listed in ID order, so a merge walk finds removed, new and
	// newly finished units without a map.
	i, j := 0, 0
	for i < len(prev.Units) || j < len(curr.Units) {
		switch {
		case j >= len(curr.Units) || (i < len(prev.Units) && prev.Units[i].ID < curr.Units[j].ID):
			// A damaged unit that vanished died; a healthy one most likely
			// just left vision (fog of war).
			if u := prev.Units[i]; u.Health < 0.5*u.MaxHealth {
				a.playAt(sfxBoom, u.Body, u.Pos)
			}
			i++
		case i >= len(prev.Units) || curr.Units[j].ID < prev.Units[i].ID:
			if u := curr.Units[j]; u.Built < 1 && u.Owner == localPlayer {
				a.playAt(sfxPlaced, u.Body, u.Pos)
			}
			j++
		default:
			if u := curr.Units[j]; prev.Units[i].Built < 1 && u.Built >= 1 && u.Owner == localPlayer {
				a.playAt(sfxFinished, u.Body, u.Pos)
			}
			i++
			j++
		}
	}
}
