package client

import (
	"math/rand/v2"
	"runtime"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// AU1: sound effects (soundbank.go) and music (music.go), the raylib side.
// Audio is only opened for real play (Config.Audio); a missing device just
// means silence.

const (
	audioMaster = 0.95
	audioMusic  = 1.0
	audioSFX    = 0.35
	menuBattle  = 0.4 // the battle behind the main menu is quieter
)

type audio struct {
	ok     bool
	mix    *mixer
	sounds [sfxCount][][takeCopies]rl.Sound
	loaded chan loadedTake // decoded in the background, nil once all are in
	later  []lateCue
	touch  touchSound // uisound.go

	band   *conductor
	music  [moods]musicStream
	musicV float32
	master float32 // last value pushed to raylib, to skip redundant calls
}

// loadedTake is a take that is ready for the sound device.
type loadedTake struct {
	id   sfxID
	take int
	wave rl.Wave
}

// lateCue is a sound that starts a moment later: snapshots come 20 times a
// second, and sounds on that beat would tick like a clock.
type lateCue struct {
	id        sfxID
	gain, pan float64
	at        float64
}

// musicStream is a mood's piece, decoded bit by bit while it plays.
type musicStream struct {
	piece   int // in musicFiles
	on      bool
	playing bool
	data    []byte // raylib reads from it as long as the stream is open
	rl.Music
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
	au.musicV = mu
}

// initAudio opens the device and starts to load the sounds. Safe to call
// with no audio device: it leaves the audio disabled.
func (a *App) initAudio() {
	rl.SetAudioStreamBufferSizeDefault(8192) // the music goes on through 0.3 s without a frame
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		return
	}
	seed := rand.Uint64()
	a.audio = audio{ok: true, mix: newMixer(seed), band: newConductor(seed), master: -1, loaded: decodeSounds()}
	for id := range a.audio.sounds {
		a.audio.sounds[id] = make([][takeCopies]rl.Sound, soundSpecs[id].takes)
	}
	a.applyVolumes()
}

// decodeSounds unpacks every take, one after the other, beside the game's
// start. Only the device's own work is left for the main thread.
func decodeSounds() chan loadedTake {
	out := make(chan loadedTake, 8)
	go func() {
		defer close(out)
		for id := range sfxCount {
			for take := range soundSpecs[id].takes {
				data, err := soundFiles.ReadFile(takeFile(id, take))
				if err != nil {
					continue // TestSoundFiles makes sure that they are all there
				}
				w := rl.LoadWaveFromMemory(".ogg", data, int32(len(data)))
				runtime.KeepAlive(data)
				if w.FrameCount > 0 {
					out <- loadedTake{id, take, w}
				}
			}
		}
	}()
	return out
}

// takeLoaded hands the device up to n takes that are ready.
func (au *audio) takeLoaded(n int) {
	for ; n > 0 && au.loaded != nil; n-- {
		select {
		case l, more := <-au.loaded:
			if !more {
				au.loaded = nil
				return
			}
			s := &au.sounds[l.id][l.take]
			s[0] = rl.LoadSoundFromWave(l.wave)
			for i := 1; i < takeCopies; i++ {
				s[i] = rl.LoadSoundAlias(s[0])
			}
			au.mix.length[l.id][l.take] = float64(l.wave.FrameCount) / float64(l.wave.SampleRate)
			rl.UnloadWave(l.wave)
		default:
			return
		}
	}
}

func (a *App) closeAudio() {
	au := &a.audio
	if !au.ok {
		return
	}
	for au.loaded != nil { // let the loader finish
		l, more := <-au.loaded
		if !more {
			break
		}
		rl.UnloadWave(l.wave)
	}
	for id := range au.sounds {
		for take, s := range au.sounds[id] {
			if au.mix.length[id][take] == 0 {
				continue
			}
			for _, twin := range s[1:] {
				rl.UnloadSoundAlias(twin)
			}
			rl.UnloadSound(s[0])
		}
	}
	for m := range au.music {
		au.music[m].close()
	}
	a.burn.sound.unload() // enginesound.go
	a.fallout.sound.unload()
	rl.CloseAudioDevice()
	au.ok = false
}

func (s *musicStream) close() {
	if s.on {
		rl.UnloadMusicStream(s.Music)
	}
	*s = musicStream{}
}

// updateAudio advances the clock, starts what is due and keeps the music going.
func (a *App) updateAudio(frame float64) {
	au := &a.audio
	if !au.ok {
		return
	}
	au.mix.now += frame
	if a.film != nil {
		a.film.hear()
		return
	}
	a.applyVolumes()
	au.takeLoaded(4)
	for _, l := range au.due() {
		a.playAt(l.id, l.gain, l.pan)
	}
	if a.menuOn() {
		au.band.peace()
	}
	au.band.step(frame)
	for m := range au.music {
		a.updateMusic(mood(m))
	}
}

// due takes out the sounds whose moment has come.
func (au *audio) due() []lateCue {
	var now []lateCue
	au.later = slices.DeleteFunc(au.later, func(l lateCue) bool {
		if l.at <= au.mix.now {
			now = append(now, l)
			return true
		}
		return false
	})
	return now
}

// updateMusic brings mood m's stream in line with what the conductor wants.
func (a *App) updateMusic(m mood) {
	au := &a.audio
	d, s := &au.band.decks[m], &au.music[m]
	if s.on && s.piece != d.piece {
		s.close()
	}
	if d.piece < 0 || d.level == 0 || au.musicV == 0 {
		if s.playing {
			rl.PauseMusicStream(s.Music)
			s.playing = false
		}
		return
	}
	if !s.on {
		data, err := soundFiles.ReadFile("sounds/" + musicFiles[m][d.piece] + ".ogg")
		if err != nil {
			return
		}
		*s = musicStream{piece: d.piece, on: true, data: data, Music: rl.LoadMusicStreamFromMemory(".ogg", data, int32(len(data)))}
		s.Looping = false
		rl.PlayMusicStream(s.Music)
		s.playing = true
	}
	if !s.playing {
		rl.ResumeMusicStream(s.Music)
		s.playing = true
	}
	rl.SetMusicVolume(s.Music, au.musicV*float32(d.level*d.level*(3-2*d.level)))
	rl.UpdateMusicStream(s.Music)
	if !rl.IsMusicStreamPlaying(s.Music) {
		s.close()
		au.band.ended(m)
	}
}

// play plays a sound of the interface at gain (0..1), if there is room for it.
func (a *App) play(id sfxID, gain float64) { a.playAt(id, gain, 0) }

// loudness is what the settings make of sound id, before the master volume.
func (s AudioSettings) loudness(id sfxID) float64 {
	switch id {
	case sfxAlertInfo, sfxAlertWarn, sfxAlertLost, sfxPing:
		return s.Effects * s.Alerts
	}
	return s.Effects
}

// playAt is play with the sound to the left (-1) or right (1).
func (a *App) playAt(id sfxID, gain, pan float64) {
	au := &a.audio
	if !au.ok {
		return
	}
	c, stop, ok := au.mix.ask(id, gain, pan)
	if !ok {
		return
	}
	if a.film != nil {
		a.film.sound.play(c, audioSFX*a.settings.Audio.loudness(id)*c.gain)
		return
	}
	if stop != nil {
		rl.StopSound(au.sounds[stop.id][stop.take][stop.twin])
	}
	if len(au.sounds[c.id]) == 0 { // a test without a device
		return
	}
	s := au.sounds[c.id][c.take][c.twin]
	rl.SetSoundVolume(s, float32(audioSFX*a.settings.Audio.loudness(id)*c.gain))
	rl.SetSoundPitch(s, float32(c.pitch))
	rl.SetSoundPan(s, float32(c.pan))
	rl.PlaySound(s)
}

// snapshotSounds is how loud each sound should play for one snapshot: of all
// that happened at once only the loudest is heard, so a battle of a thousand
// units asks for no more than one of far fewer.
type snapshotSounds [sfxCount]struct{ gain, dist, pan float64 }

// hear notes a sound at world position pos, quieter the further it is from cam.
func (l *snapshotSounds) hear(id sfxID, gain float64, pos mathx.Vec3, cam camView, radius float64) {
	to := pos.Sub(cam.Pos)
	dist := to.Len()
	if s := &l[id]; gain*distanceGain(dist, radius) > s.gain*distanceGain(s.dist, radius) {
		s.gain, s.dist = gain, dist
		s.pan = 0.6 * to.Dot(cam.Forward.Cross(cam.Up)) / max(dist, 1)
	}
}

// audioSnapshot triggers sounds from the difference between two snapshots.
func (a *App) audioSnapshot(prev, curr protocol.Snapshot) {
	if !a.audio.ok {
		return
	}
	var loud snapshotSounds
	cam, origin, radius := a.camView(), a.bodyPos(a.focus, 1), a.bodyRadius(a.focus)
	shots, deaths := 0, 0
	hear := func(id sfxID, gain float64, body protocol.BodyID, pos mathx.Vec3) {
		if body == a.focus {
			loud.hear(id, gain, origin.Add(pos), cam, radius)
		}
	}
	defer func() {
		mix, scale := a.audio.mix, 1.0
		if a.menuOn() {
			scale = menuBattle
		}
		for id, l := range loud {
			if l.gain > 0 {
				id, gain := mix.heardFrom(sfxID(id), l.gain, l.dist, radius)
				a.audio.later = append(a.audio.later, lateCue{id, scale * gain, l.pan, mix.now + 0.05*mix.rng.Float64()})
			}
		}
		a.audio.band.fight(shots, deaths)
	}()
	var maxPrev protocol.ProjectileID
	for _, p := range prev.Projectiles {
		maxPrev = max(maxPrev, p.ID)
	}
	for _, p := range curr.Projectiles {
		if p.ID > maxPrev && p.Body == a.focus {
			style := a.styleOfShot(&p)
			if isNuke(&p, a.catalog) {
				style.style = shotNuke
			}
			id, gain := fireSound(style, p.Special)
			hear(id, gain, p.Body, p.Pos)
			shots++
		}
	}
	vanished(prev.Projectiles, curr.Projectiles, func(p *protocol.ProjectileState) protocol.ProjectileID { return p.ID }, func(p protocol.ProjectileState) {
		if g, ok := a.ground(p.Body, p.Pos); ok && p.Body == a.focus && isNuke(&p, a.catalog) && p.Pos.Len()-g < nukeLow {
			hear(sfxNuke, 1, p.Body, p.Pos)
		}
	})
	for i := range curr.Fallouts {
		if f := &curr.Fallouts[i]; f.Age <= 2 && !hadFallout(&prev, f.ID) {
			hear(sfxNuke, 1, f.Body, f.Pos)
			hear(sfxThunder, 1, f.Body, f.Pos)
		}
	}
	for i := range prev.Falls { // a spent rocket has landed
		if f := &prev.Falls[i]; landed(f, &curr) {
			hear(sfxBoom, 1, f.Body, f.To)
		}
	}
	// Units are listed in ID order, so a merge walk finds removed, new and
	// newly finished units without a map.
	i, j := 0, 0
	for i < len(prev.Units) || j < len(curr.Units) {
		switch {
		case j >= len(curr.Units) || (i < len(prev.Units) && prev.Units[i].ID < curr.Units[j].ID):
			if u := &prev.Units[i]; u.Body == a.focus && a.died(u, curr, a.doorways(&curr)) {
				hear(boomSound(a.catalog[u.Def]), 1, u.Body, u.Pos)
				deaths++
			}
			i++
		case i >= len(prev.Units) || curr.Units[j].ID < prev.Units[i].ID:
			if u := &curr.Units[j]; u.Built < 1 && u.Owner == localPlayer {
				hear(sfxPlaced, 1, u.Body, u.Pos)
			}
			if u := &curr.Units[j]; u.Launch > 0 && u.Launch < 0.1 { // not one that only came into sight
				hear(sfxLiftoff, 1, u.Body, u.Pos)
			}
			j++
		default:
			u := &curr.Units[j]
			if curr.Tick%2 == 0 && u.Body == a.focus && a.gunFiring(u, curr) { // no projectile to hear
				hear(sfxGun, 0.8, u.Body, u.Pos)
			}
			if p, ok := passed(&prev.Units[i], u); ok {
				hear(sfxGate, 1, p.fromBody, p.from)
				hear(sfxGate, 1, p.toBody, p.to)
			}
			if prev.Units[i].Built < 1 && u.Built >= 1 && u.Owner == localPlayer {
				hear(sfxFinished, 1, u.Body, u.Pos)
			}
			if was := prev.Units[i].Launch; was > 0 {
				if (was < boostersOff && u.Launch >= boostersOff) || (was <= 1 && u.Launch > 1) { // clamps let go
					hear(sfxPlaced, 0.7, u.Body, u.Pos)
				}
				if u.Launch == 0 && u.Owner == localPlayer { // assembled
					hear(sfxFinished, 1, u.Body, u.Pos)
				}
			}
			i++
			j++
		}
	}
}
