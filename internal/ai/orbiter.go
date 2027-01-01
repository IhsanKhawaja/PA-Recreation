package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Orbiter (AI-12) builds a launcher before anybody else would, and laser satellites
// that go straight for the enemy's commander. Skylances are the answer to it. A
// match can be over with the first of them, so against somebody who plays the lower
// levels none leaves before gentleUntil.
const (
	orbiterFrom   = 5 * 1200 // the launcher
	orbiterSpots  = 5        // extractors before it
	orbiterIncome = 35.0     // metal per second
	orbiterStrike = 5        // satellites at once
	orbiterFirst  = 2        // until it has had this many they come before the army
	gentleUntil   = 10 * 1200
	gentleBuild   = 270 * 20 // its satellites are begun this long before they may leave: time for two
	orbiterSecond = 70.0     // metal per second for a second launcher
)

func orbiterHabits() habits {
	h := styles[Balanced]
	h.turrets, h.turretsEarly = 3, true
	h.orbitAt, h.orbitSpots, h.orbitIncome, h.strikes, h.snipes = orbiterFrom, orbiterSpots, orbiterIncome, orbiterStrike, true
	h.saver = func(p *Player) bool {
		return p.mine[launcher] > 0 && p.strikesMade < orbiterFirst && p.orbitReady() && p.threats().atBase == 0 && !p.simple() && p.tick+gentleBuild >= p.surprise()
	}
	h.works = (*Player).liftOff
	return h
}

// surprise is the tick before which nothing of p goes straight for a commander: what
// kills them without a battle would be over before somebody who learns the game
// knows what it was.
func (p *Player) surprise() uint64 {
	if p.skill.gentle {
		return gentleUntil
	}
	return 0
}

// liftOff is the launcher, before what else a builder would do.
func (p *Player) liftOff(*protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	if p.tick < orbiterFrom || p.simple() || p.count(launcher) > 1 || p.count(launcher) > 0 && (p.mine[launcher] < 1 || p.metal.Income < orbiterSecond || p.strikesMade < orbiterFirst) || !p.orbitReady() || p.threats().atBase > 0 || slices.Contains(p.locked, launcher) {
		return "", mathx.Vec3{}, false
	}
	site, ok := p.baseSite(launcher)
	return launcher, site, ok
}

// strikesMost is how many laser satellites p has at once.
func (p *Player) strikesMost() int {
	if p.raids() {
		return p.raidSize()
	}
	if n := p.how().strikes; n > 0 {
		return n
	}
	return maxStrike
}

// strikesFrom is the tick from which p makes them.
func (p *Player) strikesFrom() uint64 {
	h := p.how()
	if h.snipes {
		return max(h.noStrike, max(p.surprise(), gentleBuild)-gentleBuild)
	}
	return h.noStrike
}

// orbitFrom are the extractors and the metal per second that orbit takes.
func (p *Player) orbitFrom() (spots int, income float64) {
	if h := p.how(); h.orbitSpots > 0 {
		return h.orbitSpots, h.orbitIncome
	}
	if p.trapped() {
		return trappedSpots, trappedFrom
	}
	if p.alone() {
		return aloneSpots, aloneIncome
	}
	return orbitAfter, orbitIncome
}
