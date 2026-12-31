package client

import (
	"embed"
	"fmt"
	"math"
	"math/rand/v2"
)

// The sounds are recordings (sounds/SOURCES.md says whose). This file holds
// what each one is for and which of them is heard when. Pure: audio.go plays.

//go:embed sounds/*.ogg
var soundFiles embed.FS

type sfxID int

const (
	sfxClick sfxID = iota // the interface first: it is loaded in this order
	sfxHover
	sfxAck
	sfxAlertInfo // AL1 cues
	sfxAlertWarn
	sfxAlertLost
	sfxPing // an ally shows a place
	sfxPlaced
	sfxFinished

	sfxFire // weapons (weaponsound.go); sfxFire is the smallest
	sfxBolt
	sfxGun
	sfxShell
	sfxCannon
	sfxMortar
	sfxMissile
	sfxLaunch // a nuke leaves
	sfxBomb
	sfxFlame
	sfxLance
	sfxUber
	sfxStomp
	sfxThunder
	sfxBoom  // the death of a unit
	sfxBlast // and of something big
	sfxNuke
	sfxFarFire // guns and blasts from far away: only their rumble arrives
	sfxFarBoom
	sfxGate     // a unit going through a teleporter
	sfxLiftoff  // a rocket leaves an Orbital Launcher
	sfxQuake    // a planet splits (planetbreak.go),
	sfxWorldEnd // and breaks apart
	sfxCount
)

// soundSpec is one sound: its takes are the files sounds/<name>1.ogg and on.
type soundSpec struct {
	name  string
	takes int
	burst float64 // so many at once
	rate  float64 // and then so many per second
	vary  float64 // each play is up to this much higher or lower
	far   sfxID   // what is heard of it from far away; 0 = the same, only quieter
}

var soundSpecs = [sfxCount]soundSpec{
	sfxClick:     {"click", 1, 3, 20, 0.02, 0},
	sfxHover:     {"hover", 1, 2, 14, 0.04, 0},
	sfxAck:       {"ack", 3, 1, 8, 0.04, 0},
	sfxAlertInfo: {"info", 1, 1, 2, 0, 0},
	sfxAlertWarn: {"warn", 1, 1, 2, 0, 0},
	sfxAlertLost: {"lost", 1, 1, 2, 0, 0},
	sfxPing:      {"ping", 1, 2, 1.5, 0, 0},
	sfxPlaced:    {"placed", 4, 2, 4, 0.06, 0},
	sfxFinished:  {"finished", 2, 2, 2, 0.05, 0},

	sfxFire:    {"fire", 6, 3, 5, 0.1, 0},
	sfxBolt:    {"bolt", 6, 2, 4, 0.08, 0},
	sfxGun:     {"gun", 7, 2, 2.5, 0.07, 0},
	sfxShell:   {"shell", 6, 2, 4, 0.08, sfxFarFire},
	sfxCannon:  {"cannon", 6, 2, 2, 0.07, sfxFarFire},
	sfxMortar:  {"mortar", 5, 2, 2.5, 0.08, sfxFarFire},
	sfxMissile: {"missile", 7, 2, 2.2, 0.08, 0},
	sfxLaunch:  {"launch", 2, 1, 0.5, 0.03, 0},
	sfxBomb:    {"bomb", 3, 2, 1.2, 0.12, 0},
	sfxFlame:   {"flame", 4, 2, 2.5, 0.09, 0},
	sfxLance:   {"lance", 3, 1, 1.2, 0.06, 0},
	sfxUber:    {"uber", 3, 1, 1, 0.05, 0},
	sfxStomp:   {"stomp", 4, 2, 1.2, 0.07, 0},
	sfxThunder: {"thunder", 4, 2, 1.5, 0.08, 0},
	sfxBoom:    {"boom", 8, 2, 3, 0.1, sfxFarBoom},
	sfxBlast:   {"blast", 7, 2, 1.2, 0.08, sfxFarBoom},
	sfxNuke:    {"nuke", 2, 1, 0.5, 0.04, 0},
	sfxFarFire: {"farfire", 5, 2, 3, 0.12, 0},
	sfxFarBoom: {"farboom", 5, 2, 1.2, 0.12, 0},
	sfxGate:    {"gate", 2, 1, 1, 0.05, 0},
	sfxLiftoff: {"liftoff", 2, 2, 0.5, 0.04, 0},

	sfxQuake:    {"quake", 1, 1, 0.2, 0, 0},
	sfxWorldEnd: {"worldend", 1, 1, 0.2, 0, 0},
}

// takeFile is the file of a sound's take (from 0).
func takeFile(id sfxID, take int) string {
	return fmt.Sprintf("sounds/%s%d.ogg", soundSpecs[id].name, take+1)
}

const (
	takeCopies = 2  // one take can be heard this many times at once
	maxVoices  = 22 // and so many sounds in all
	// Between these distances, in planet radii from the camera, the recording from
	// close by gives way to the far one.
	farFrom, farTo = 1.6, 3.0
)

// cue is one sound to start: the take, and how loud, high and far to the right.
type cue struct {
	id               sfxID
	take, twin       int // twin: which copy of the take
	gain, pitch, pan float64
}

// voice is a sound that is being heard.
type voice struct {
	cue
	from, to float64 // seconds on the mixer's clock
}

// mixer decides which take of a sound is heard, and whether there is room for
// it: a battle of a thousand units must neither be a wall of noise nor the same
// shot over and over.
type mixer struct {
	now    float64
	rng    *rand.Rand
	length [sfxCount][]float64 // of each take, in seconds; 0 = not loaded yet
	budget [sfxCount]float64   // what may still be played at once, and when that was counted
	spent  [sfxCount]float64
	used   [sfxCount][]int // the last takes, newest last
	voices []voice
}

func newMixer(seed uint64) *mixer {
	m := &mixer{rng: rand.New(rand.NewPCG(seed, 5))}
	for id, s := range soundSpecs {
		m.length[id] = make([]float64, s.takes)
		m.budget[id] = s.burst
	}
	return m
}

// ask picks how sound id is played at gain (0..1) and pan (-1 left to 1 right).
// It returns false if there is no room for it. stop is a quieter sound that has
// to make room, if any.
func (m *mixer) ask(id sfxID, gain, pan float64) (c cue, stop *cue, ok bool) {
	s := &soundSpecs[id]
	if gain < 0.02 {
		return cue{}, nil, false
	}
	m.budget[id] = min(s.burst, m.budget[id]+(m.now-m.spent[id])*s.rate)
	m.spent[id] = m.now
	if m.budget[id] < 1 {
		return cue{}, nil, false
	}
	m.expire()
	take, twin, ok := m.freshTake(id)
	if !ok {
		return cue{}, nil, false
	}
	if len(m.voices) >= maxVoices {
		q := 0
		for i := range m.voices {
			if m.voices[i].gain < m.voices[q].gain {
				q = i
			}
		}
		if m.voices[q].gain*1.3 > gain {
			return cue{}, nil, false
		}
		old := m.voices[q].cue
		stop = &old
		m.voices = append(m.voices[:q], m.voices[q+1:]...)
	}
	m.budget[id]--
	c = cue{id, take, twin, gain * (1 - 0.25*m.rng.Float64()), 1 + s.vary*(2*m.rng.Float64()-1), pan}
	m.used[id] = append(m.used[id], take)
	if n := len(m.used[id]); n > s.takes/2 {
		m.used[id] = m.used[id][n-s.takes/2:]
	}
	m.voices = append(m.voices, voice{c, m.now, m.now + m.length[id][take]/c.pitch})
	return c, stop, true
}

// expire forgets the voices that have ended.
func (m *mixer) expire() {
	k := 0
	for _, v := range m.voices {
		if v.to > m.now {
			m.voices[k] = v
			k++
		}
	}
	m.voices = m.voices[:k]
}

// freshTake is a loaded take of id that wasn't among the last ones, and a copy
// of it that is free.
func (m *mixer) freshTake(id sfxID) (take, twin int, ok bool) {
	seen := 0
next:
	for t, l := range m.length[id] {
		if l == 0 {
			continue
		}
		for _, u := range m.used[id] {
			if u == t && len(m.length[id]) > 1 {
				continue next
			}
		}
		busy := [takeCopies]bool{}
		for _, v := range m.voices {
			if v.id == id && v.take == t {
				busy[v.twin] = true
			}
		}
		for c, b := range busy {
			if !b {
				seen++
				if m.rng.IntN(seen) == 0 { // each of the free takes is as likely
					take, twin, ok = t, c, true
				}
				break
			}
		}
	}
	return take, twin, ok
}

// heardFrom is what is heard of sound id at dist from the camera on a planet
// of the given radius, and how loud.
func (m *mixer) heardFrom(id sfxID, gain, dist, radius float64) (sfxID, float64) {
	gain *= distanceGain(dist, radius)
	far := soundSpecs[id].far
	if far == 0 {
		return id, gain
	}
	k := (dist/max(radius, 1) - farFrom) / (farTo - farFrom)
	if k > m.rng.Float64() {
		return far, min(1, 1.8*gain) // the low end carries
	}
	return id, gain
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

// soundSources says who recorded each file and under which license.
//
//go:embed sounds/SOURCES.md
var soundSources string
