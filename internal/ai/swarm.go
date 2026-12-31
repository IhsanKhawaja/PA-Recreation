package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A swarm (AI-12) puts all it earns into basic factories and cheap units: Arclights and
// Scrappers from the bot factories, Rippers from the others. It builds no turrets and no
// healers, and nothing advanced or in orbit before a match is long. It gathers for floods,
// each bigger than the last, and an army of a hundred and more is usual.
//
// Metal for metal its units are about as good as everybody else's mixture, and Arclights
// the best of them. What decides is that every factory has something to eat: with two more
// than the income feeds it lost 20 matches of 20 against Balanced, and with one more from
// minute 4 on instead of minute 6 33 of 40 instead of 23.
const (
	swarmMost   = 24       // land factories
	swarmFirst  = 6        // that many units are quick ones, to see what is about
	swarmMore   = 6 * 1200 // after each such time it takes one factory more than it can feed: by then 600 metal is little
	swarmPeace  = longMatch
	swarmRiches = 500.0 // metal per second for an advanced factory before a match is long (see advFrom)
)

func swarmHabits() habits {
	return habits{
		fabs: 3, fabEvery: 5, turrets: 0, advTurrets: 1, scrapperEvery: 3,
		firstWave: 1300, waveStep: 1000, waveCap: 3500, waveIncome: 70, waveWait: 240 * 20, hold: holdRatio, easyTimes: 1.5,
		advExtractors: 14, advFactories: 4, advIncome: swarmRiches, titan: 300, silo: 300,
		noStrike: swarmPeace, noHealers: true, airfields: noAirfields, nextFactory: swarmNext,
		works: (*Player).hatch, picks: (*Player).swarmPick,
	}
}

// swarmNext: two bot factories for each one for vehicles.
func swarmNext(p *Player) protocol.DefID {
	if p.count(defs.BotFactory) < 2*(p.count(defs.VehicleFactory)+1) {
		return defs.BotFactory
	}
	return defs.VehicleFactory
}

// swarmFactories is how many land factories a swarm can feed besides its airfields and
// shipyards. When metal piles up all the same it is one more.
func (p *Player) swarmFactories() int {
	if p.skill.factories > 0 {
		return p.skill.factories
	}
	eat := defs.Get(defs.BotFactory).BuildRate
	free := p.budget() - float64(eat*float64(p.count(defs.AirFactory))) - float64(defs.Get(defs.NavalFactory).BuildRate*float64(p.count(defs.NavalFactory)))
	n := int(max(free, 0)/eat+0.5) + int(p.tick/swarmMore)
	if p.floating() {
		n = max(n, p.mine[defs.BotFactory]+p.mine[defs.VehicleFactory]+1)
	}
	return min(n, swarmMost)
}

// hatch is the next factory of a swarm, which it builds before it has metal to spare for one.
func (p *Player) hatch(*protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	n := p.count(defs.BotFactory) + p.count(defs.VehicleFactory)
	if n < minFactories || n >= p.swarmFactories() || p.wantEnergy() {
		return "", mathx.Vec3{}, false
	}
	def := swarmNext(p)
	site, ok := p.baseSite(def)
	return def, site, ok
}

// swarmPick is what a swarm's basic land factories make.
func (p *Player) swarmPick(f protocol.DefID, _ []protocol.DefID) (protocol.DefID, bool) {
	switch {
	case f == defs.VehicleFactory:
		return defs.VehicleRaider, true
	case f != defs.BotFactory:
		return "", false
	case p.produced < swarmFirst || p.produced%3 == 2:
		return defs.BotRaider, true
	}
	return defs.BotTesla, true
}
