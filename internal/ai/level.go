package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// How an easy computer player differs from the others besides its income
// (sim.Config.Income). In Titans the lowest level leaves its factories standing for 8 to 15
// seconds between two units, all others go on at once.
type handicap struct {
	restLeast, restMore uint64 // ticks a factory stands between two units

	// wave is how big its waves are, of the usual for its income: it comes in small
	// groups instead of one army.
	wave float64

	// Nor does it ever send everything it has. Matches against slow hands (simbench
	// -beginner) showed what overran them: an army that had gathered for minutes came all at
	// once, with a fleet, and then a satellite that nothing they had could shoot. So a wave is
	// worth at most this much, waveMore more with each, and waveRest lies between two. ...
	waveMost, waveMore float64
	waveRest           uint64

	// ... It keeps no bigger army than this, which grows by the minute from easyFrom on, and
	// no more factories. ...
	army, armyMore float64 // metal
	factories      int

	// ... And before this tick it has no satellites, nothing advanced and no missiles: by
	// then somebody has to win.
	late uint64
}

// CasualIncome is the income that makes a Casual player, between Easy and Normal. Every
// other one below 1 is an easy player's (the war has several, none of them this).
const CasualIncome = 0.75

var (
	easyHands = &handicap{restLeast: 8 * 20, restMore: 7 * 20, wave: 0.5, waveMost: 400, waveMore: 200, waveRest: 150 * 20,
		army: 1500, armyMore: 150, factories: 3, late: 25 * 1200}
	casualHands = &handicap{restLeast: 3 * 20, restMore: 3 * 20, wave: 0.75, waveMost: 900, waveMore: 450, waveRest: 100 * 20,
		army: 3000, armyMore: 400, factories: 4, late: 16 * 1200}
)

const (
	easyFrom     = 5 * 1200
	easyArmyLate = 1000.0 // how much more the army may grow by the minute from late on
)

// ForIncomes tells p what the players' incomes are, times the usual, in the order of their IDs
// (nil: the usual for all). With less than the usual it is an easy one, or a casual one. It
// returns p.
func (p *Player) ForIncomes(times []float64) *Player {
	i := int(p.id) - 1
	p.easy = nil
	if i < len(times) {
		p.income = times[i]
	}
	if i < len(times) && times[i] < 1 {
		p.easy = easyHands
		if times[i] == CasualIncome {
			p.easy = casualHands
		}
		p.rests = map[protocol.EntityID]uint64{}
	}
	return p
}

// resting reports whether idle factory f of an easy player is to stand for a while yet.
func (p *Player) resting(f protocol.EntityID) bool {
	if p.easy == nil {
		return false
	}
	until, worked := p.rests[f]
	if worked && until == 0 { // it has just finished something
		until = p.tick + p.easy.restLeast + (uint64(f)*7919+p.tick)%p.easy.restMore
		p.rests[f] = until
	}
	return p.tick < until
}

// works notes that idle factory f got something to build.
func (p *Player) works(f protocol.EntityID) {
	if p.easy != nil {
		p.rests[f] = 0
	}
}

// full reports whether an easy player has all the army it is to have for now.
func (p *Player) full() bool {
	if p.easy == nil {
		return false
	}
	m := 0.0
	for i := range p.army {
		m += defs.Get(p.army[i].def).Cost.Metal
	}
	most := p.easy.army + float64(p.easy.armyMore*float64(max(p.tick, easyFrom)-easyFrom)/1200)
	if p.tick > p.easy.late { // it has to end some day
		most += float64(easyArmyLate * float64(p.tick-p.easy.late) / 1200)
	}
	return m >= most
}

// simple reports whether p does without satellites and everything advanced, because it is
// an easy one and the match is young.
func (p *Player) simple() bool { return p.easy != nil && p.tick < p.easy.late }
