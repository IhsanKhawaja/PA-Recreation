package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Level is how good a computer player is (sim.Config.Levels). They have Titans' names and
// work as there: the same thinking with other numbers to start from, and never more metal
// or energy than anybody else. The numbers are from Titans' own setup screen (its ai.js),
// where this one has something of the kind.
type Level uint8

const (
	Absurd Level = iota // everything it can do; also where nobody said
	Easy
	Normal
	Hard
	Relentless
	NumLevels
)

// skill is what a level can do.
type skill struct {
	// Ticks between two decisions (micro_type): how fast it answers, and how long a unit
	// that has done its job waits for the next. 0 = every ThinkEvery.
	looks uint64

	// Ticks a factory stands between two units (factory_build_delay_min and _max): the
	// first, and up to the second more.
	restLeast, restMore uint64

	// Ticks between two expansions (per_expansion_delay): metal away from the base, or
	// another planet.
	expandEvery uint64

	advanced float64 // how many times the usual income it wants before the advanced tier (adv_eco_mod); 0 = 1
	careless bool    // the commander's cannon stays silent, and a losing wave fights on (enable_commander_danger_responses, micro_type 0)
	stays    bool    // no armies to other planets, and no planet broken
	gentle   bool    // nothing goes straight for a commander before gentleUntil (surprise)

	// The first tick with Planet Engines (ram.go), and metal per second before it starts one;
	// 0 = enginesFrom and enginesIncome.
	enginesFrom   uint64
	enginesIncome float64

	walks bool // its commander leaves a planet that is going to be hit only through a teleporter

	// The easy enemies of the war (ForIncomes) have more limits, which Titans has not. A
	// wave is this much of the usual for its income, worth at most waveMost, waveMore more
	// with each, and waveRest lies between two. The army stops growing at that size, more
	// each minute from easyFrom on. Before late there are no satellites, nothing advanced
	// and no missiles: by then somebody has to win. 0 = no such limit.
	wave, waveMost, waveMore float64
	waveRest                 uint64
	army, armyMore           float64
	factories                int
	late                     uint64
}

const (
	easyFrom     = 5 * 1200
	easyYoung    = 25 * 1200
	easyArmyLate = 1000.0 // how much more the army may grow by the minute from late on

	second = 20
)

var skills = [NumLevels]skill{
	Easy: {looks: 15 * second, restLeast: 60 * second, restMore: 120 * second, expandEvery: 900 * second, advanced: 3, careless: true, stays: true, gentle: true},
	Normal: {looks: 10 * second, restLeast: 10 * second, restMore: 5 * second, expandEvery: 120 * second, gentle: true,
		enginesFrom: 25 * 1200, enginesIncome: enginesRarely, walks: true},
	Hard:       {looks: 10 * second, restMore: 3 * second, expandEvery: 110 * second, walks: true},
	Relentless: {looks: 8 * second, expandEvery: 90 * second},
}

// warEasy is an easy enemy of the war. Matches against slow hands (simbench -beginner)
// showed what overran them: an army that had gathered for minutes came all at once, with a
// fleet, and then a satellite that nothing they had could shoot.
var warEasy = skill{restLeast: 8 * second, restMore: 7 * second, wave: 0.5, waveMost: 400, waveMore: 200, waveRest: 150 * second,
	army: 1500, armyMore: 150, factories: 3, late: 25 * 1200, stays: true, gentle: true}

// At tells p its level, from all the players' in the order of their IDs (nil: Absurd). It
// returns p.
func (p *Player) At(levels []uint8) *Player {
	if i := int(p.id) - 1; i < len(levels) && Level(levels[i]) < NumLevels {
		p.skill = skills[levels[i]]
	}
	p.rests = map[protocol.EntityID]uint64{}
	return p
}

// ForIncomes is for the enemies of the war that are made easy: with less than the usual
// income, all the players' in the order of their IDs, p is one. It returns p.
func (p *Player) ForIncomes(times []float64) *Player {
	if i := int(p.id) - 1; i < len(times) && times[i] < 1 {
		p.skill = warEasy
		p.rests = map[protocol.EntityID]uint64{}
	}
	return p
}

// resting reports whether idle factory f is to stand for a while yet.
func (p *Player) resting(f protocol.EntityID) bool {
	if p.skill.restMore == 0 {
		return false
	}
	until, worked := p.rests[f]
	if worked && until == 0 { // it has just finished something
		until = p.tick + p.skill.restLeast + (uint64(f)*7919+p.tick)%p.skill.restMore
		p.rests[f] = until
	}
	return p.tick < until
}

// works notes that idle factory f got something to build.
func (p *Player) works(f protocol.EntityID) {
	if p.skill.restMore > 0 {
		p.rests[f] = 0
	}
}

// full reports whether p has all the army it is to have for now.
func (p *Player) full() bool {
	k := &p.skill
	if k.army == 0 {
		return false
	}
	m := 0.0
	for i := range p.army {
		m += defs.Get(p.army[i].def).Cost.Metal
	}
	most := k.army + float64(k.armyMore*float64(max(p.tick, easyFrom)-easyFrom)/1200)
	if p.tick > k.late { // it has to end some day
		most += float64(easyArmyLate * float64(p.tick-k.late) / 1200)
	}
	return m >= most
}

// simple reports whether p does without satellites and everything advanced, because the
// match is young.
func (p *Player) simple() bool { return p.tick < p.skill.late }

// novice reports whether p is an easy one and the match is young: its builders, which are as
// quick as anybody's, make no more than a few guns and towers by the enemy's base.
func (p *Player) novice() bool { return p.skill.stays && p.tick < easyYoung }

// mayExpand reports whether p may take metal at pos, a place away from its base: a slower
// one takes one group of spots, and the next only a good while after.
func (p *Player) mayExpand(pos mathx.Vec3) bool {
	if p.skill.expandEvery == 0 || dist(pos, p.base.Scale(p.td.Radius)) <= homeMetal || p.expandedAt > 0 && dist(pos, p.expandedTo) <= sameMetal {
		return true
	}
	return p.expandedAt == 0 || p.tick >= p.expandedAt+p.skill.expandEvery
}

// expands notes that p builds an extractor at pos.
func (p *Player) expands(pos mathx.Vec3) {
	if p.skill.expandEvery > 0 && dist(pos, p.base.Scale(p.td.Radius)) > homeMetal && (p.expandedAt == 0 || dist(pos, p.expandedTo) > sameMetal) {
		p.expandedAt, p.expandedTo = p.tick, pos
	}
}

const (
	homeMetal = 160.0 // the spots this near the base are no expansion
	sameMetal = 140.0 // and those this near each other are one
)
