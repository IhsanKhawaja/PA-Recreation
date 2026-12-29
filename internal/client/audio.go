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

	sfxBolt // weapons (weaponsound.go); sfxFire is the smallest
	sfxGun
	sfxShell
	sfxCannon
	sfxMortar
	sfxMissile
	sfxBomb
	sfxFlame
	sfxLance
	sfxUber
	sfxStomp
	sfxThunder
	sfxBlast // and the death of something big
	sfxGate  // a unit going through a teleporter
	sfxCount
)

type sfx struct {
	voices []rl.Sound // the sound and its aliases: playing one again would cut it short
	next   int
	limit  rateLimiter
}

// sfxVoices is how many times one sound can be heard at once.
const sfxVoices = 4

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
	sounds, limits := soundTable()
	for i, s := range sounds {
		snd := loadSound(s)
		au.sfx[i] = sfx{voices: []rl.Sound{snd}, limit: rateLimiter{max: limits[i], window: 0.1}}
		for range sfxVoices - 1 {
			au.sfx[i].voices = append(au.sfx[i].voices, rl.LoadSoundAlias(snd))
		}
	}
}

// soundTable is every sound and how often it may start in a tenth of a second.
func soundTable() ([sfxCount][]float64, [sfxCount]int) {
	sounds := [sfxCount][]float64{
		sfxBoom:     synthExplosion(0.9, 2),
		sfxPlaced:   synthTone(0.15, 300, 450, 18, 0.1, 3),
		sfxFinished: synthChime(0.5, 660, 990),
		sfxClick:    synthTone(0.04, 1800, 1500, 80, 0, 4),
		sfxAck:      synthTone(0.1, 500, 700, 25, 0, 5),

		sfxAlertInfo: synthChime(0.4, 520, 780),
		sfxAlertWarn: synthTone(0.2, 420, 360, 12, 0, 6),
		sfxAlertLost: synthChime(0.5, 440, 330),
		sfxGate:      synthWhoosh(0.7, 9),
	}
	limits := [sfxCount]int{sfxBoom: 3, sfxPlaced: 2, sfxFinished: 2, sfxClick: 3, sfxAck: 1, sfxAlertInfo: 1, sfxAlertWarn: 1, sfxAlertLost: 1, sfxGate: 2}
	for id, v := range shotVoices {
		sounds[id], limits[id] = synthShot(v, uint32(id)+7), 2
	}
	return sounds, limits
}

func (a *App) closeAudio() {
	au := &a.audio
	if !au.ok {
		return
	}
	for _, s := range au.sfx {
		for _, v := range s.voices[1:] {
			rl.UnloadSoundAlias(v)
		}
		rl.UnloadSound(s.voices[0])
	}
	rl.UnloadSound(au.music)
	rl.CloseAudioDevice()
	au.ok = false
}

// updateAudio advances the clock and keeps the music looping.
func (a *App) updateAudio(frame float64) {
	au := &a.audio
	if a.pl != nil {
		au.clock += frame
		return
	}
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
	if !au.ok && a.pl == nil || gain < 0.02 {
		return
	}
	s := &au.sfx[id]
	if !s.limit.allow(au.clock) {
		return
	}
	if a.pl != nil {
		a.pl.heard(id, audioSFX*a.settings.Audio.Effects*gain)
		return
	}
	v := s.voices[s.next]
	s.next = (s.next + 1) % len(s.voices)
	rl.SetSoundVolume(v, float32(audioSFX*a.settings.Audio.Effects*gain))
	rl.PlaySound(v)
}

// snapshotSounds is how loud each sound should play for one snapshot: of all
// that happened at once only the loudest is heard, so a battle of a thousand
// units asks for no more than one of far fewer.
type snapshotSounds [sfxCount]float64

// hear notes a sound at world position pos, quieter the further it is from cam.
func (l *snapshotSounds) hear(id sfxID, gain float64, pos, cam mathx.Vec3, radius float64) {
	l[id] = max(l[id], gain*distanceGain(pos.Dist(cam), radius))
}

// audioSnapshot triggers sounds from the difference between two snapshots.
func (a *App) audioSnapshot(prev, curr protocol.Snapshot) {
	if !a.audio.ok && a.pl == nil {
		return
	}
	var loud snapshotSounds
	cam, origin, radius := a.camView().Pos, a.bodyPos(a.focus, 1), a.bodyRadius(a.focus)
	hear := func(id sfxID, gain float64, body protocol.BodyID, pos mathx.Vec3) {
		if body == a.focus {
			loud.hear(id, gain, origin.Add(pos), cam, radius)
		}
	}
	defer func() {
		for id, gain := range loud {
			a.play(sfxID(id), gain) // drops the silent ones
		}
	}()
	var maxPrev protocol.ProjectileID
	for _, p := range prev.Projectiles {
		maxPrev = max(maxPrev, p.ID)
	}
	for _, p := range curr.Projectiles {
		if p.ID > maxPrev && p.Body == a.focus {
			style := a.styleOf(p.From)
			if isNuke(&p, a.catalog) {
				style.style = shotNuke
			} else if p.Second {
				style.style, style.power = shotMissile, 1
			}
			id, gain := fireSound(style, p.Special)
			hear(id, gain, p.Body, p.Pos)
		}
	}
	vanished(prev.Projectiles, curr.Projectiles, func(p protocol.ProjectileState) protocol.ProjectileID { return p.ID }, func(p protocol.ProjectileState) {
		if g, ok := a.ground(p.Body, p.Pos); ok && p.Body == a.focus && isNuke(&p, a.catalog) && p.Pos.Len()-g < nukeLow {
			hear(sfxBlast, 1, p.Body, p.Pos)
		}
	})
	// Units are listed in ID order, so a merge walk finds removed, new and
	// newly finished units without a map.
	i, j := 0, 0
	for i < len(prev.Units) || j < len(curr.Units) {
		switch {
		case j >= len(curr.Units) || (i < len(prev.Units) && prev.Units[i].ID < curr.Units[j].ID):
			if u := prev.Units[i]; u.Body == a.focus && a.died(&u, curr) {
				hear(boomSound(a.catalog[u.Def]), 1, u.Body, u.Pos)
			}
			i++
		case i >= len(prev.Units) || curr.Units[j].ID < prev.Units[i].ID:
			if u := curr.Units[j]; u.Built < 1 && u.Owner == localPlayer {
				hear(sfxPlaced, 1, u.Body, u.Pos)
			}
			j++
		default:
			u := curr.Units[j]
			if curr.Tick%2 == 0 && u.Body == a.focus && a.gunFiring(&u, curr) { // no projectile to hear
				hear(sfxGun, 0.8, u.Body, u.Pos)
			}
			if p, ok := passed(&prev.Units[i], &u); ok {
				hear(sfxGate, 1, p.fromBody, p.from)
				hear(sfxGate, 1, p.toBody, p.to)
			}
			if prev.Units[i].Built < 1 && u.Built >= 1 && u.Owner == localPlayer {
				hear(sfxFinished, 1, u.Body, u.Pos)
			}
			i++
			j++
		}
	}
}
