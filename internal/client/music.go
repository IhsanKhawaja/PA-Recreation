package client

import (
	"math"
	"math/rand/v2"
)

// The music: calm pieces while there is peace and louder ones in battle, real
// orchestras all of them (sounds/SOURCES.md). This file decides what plays and
// how loud; audio.go plays it. Pure.

type mood int

const (
	moodCalm mood = iota
	moodBattle
	moods
)

var musicFiles = [moods][]string{
	moodCalm:   {"calm-borodin", "calm-brahms", "calm-dvorak", "calm-grieg"},
	moodBattle: {"battle-mussorgsky", "battle-dvorak", "battle-egmont", "battle-coriolan", "battle-brahms"},
}

const (
	heatBattle = 14.0 // the battle music starts above this
	heatPeace  = 4.0  // and may stop below this
	heatFades  = 6.0  // seconds until half of the heat is gone
	peaceAfter = 12.0 // it has to be quiet for so long
	battleMin  = 35.0 // and the battle music has played for so long
	battleIn   = 3.0  // seconds to fade in, and out
	battleOut  = 8.0
	calmIn     = 6.0
	calmOut    = 3.0
	staleAfter = 120.0 // a piece that was broken off longer ago isn't taken up again
)

// deck is one mood's music: a piece at a time, in a new order every round.
type deck struct {
	order  []int
	piece  int     // in musicFiles[mood], -1 = none
	level  float64 // 0..1
	silent float64 // seconds at level 0
	pause  float64 // seconds of quiet still to come before the next piece
}

// conductor chooses between the moods.
type conductor struct {
	rng           *rand.Rand
	mood          mood
	heat          float64
	quiet, lasted float64 // seconds below heatPeace, and in this mood
	decks         [moods]deck
}

func newConductor(seed uint64) *conductor {
	c := &conductor{rng: rand.New(rand.NewPCG(seed, 9))}
	for m := range c.decks {
		c.decks[m].piece = -1
	}
	return c
}

// fight adds the shots and deaths of one tick on the planet in view.
func (c *conductor) fight(shots, deaths int) {
	c.heat = min(c.heat+min(0.12*float64(shots)+0.7*float64(deaths), 2.5), 60)
}

// peace forgets the fighting, for a new match or the main menu.
func (c *conductor) peace() { c.heat, c.quiet, c.lasted = 0, peaceAfter, battleMin }

// step advances by dt seconds.
func (c *conductor) step(dt float64) {
	c.heat *= math.Pow(0.5, dt/heatFades)
	c.lasted += dt
	if c.heat < heatPeace {
		c.quiet += dt
	} else {
		c.quiet = 0
	}
	switch {
	case c.mood == moodCalm && c.heat > heatBattle:
		c.mood, c.lasted = moodBattle, 0
	case c.mood == moodBattle && c.quiet >= peaceAfter && c.lasted >= battleMin:
		c.mood, c.lasted = moodCalm, 0
	}
	in, out := [moods]float64{calmIn, battleIn}, [moods]float64{calmOut, battleOut}
	for m := range c.decks {
		d := &c.decks[m]
		if mood(m) == c.mood {
			d.pause = max(0, d.pause-dt)
			if d.level == 0 && d.silent > staleAfter {
				d.piece = -1
			}
			if d.piece < 0 && d.pause == 0 {
				d.piece = c.nextPiece(mood(m))
			}
			d.level, d.silent = min(1, d.level+dt/in[m]), 0
			continue
		}
		d.level = max(0, d.level-dt/out[m])
		if d.level == 0 {
			d.silent += dt
		}
	}
}

// ended notes that the piece of m is over. Calm music leaves some quiet
// before the next one.
func (c *conductor) ended(m mood) {
	c.decks[m].piece, c.decks[m].pause = -1, 0
	if m == moodCalm {
		c.decks[m].pause = 5 + 12*c.rng.Float64()
	}
}

// nextPiece deals the pieces of m in a random order, all of them before one
// comes again, and never the same one twice in a row.
func (c *conductor) nextPiece(m mood) int {
	d := &c.decks[m]
	if len(d.order) < 2 {
		last := -1
		if len(d.order) == 1 {
			last = d.order[0]
		}
		next := c.rng.Perm(len(musicFiles[m]))
		if next[0] == last {
			next[0], next[len(next)-1] = next[len(next)-1], next[0]
		}
		d.order = append([]int{-1}, next...)
	}
	d.order = d.order[1:]
	return d.order[0]
}
