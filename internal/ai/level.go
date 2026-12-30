package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// How an easy computer player differs from the others besides its income
// (sim.Config.Income). In Titans the lowest level leaves its factories standing for 8 to 15
// seconds between two units, all others go on at once.
const (
	restLeast = 8 * 20 // ticks
	restMore  = 7 * 20

	// easyWave is how big its waves are, of the usual for its income: it comes in small
	// groups instead of one army.
	easyWave = 0.5

	// Nor does it ever send everything it has. Matches against slow hands (simbench
	// -beginner) showed what overran them: an army that had gathered for minutes came all at
	// once, with a fleet, and then a satellite that nothing they had could shoot. So a wave is
	// worth at most easyMost, easyMore more with each, and easyRest lies between two. ...
	easyMost = 400.0
	easyMore = 200.0
	easyRest = 150 * 20

	// ... It keeps no bigger army than this, which grows by the minute from easyFrom on, and
	// no more factories. ...
	easyArmy      = 1500.0 // metal
	easyArmyMore  = 150.0
	easyArmyLate  = 1000.0 // ... and by this much more from easyLate on
	easyFrom      = 5 * 1200
	easyFactories = 3

	// ... And before this tick it has no satellites, nothing advanced and no missiles: by
	// then somebody has to win.
	easyLate = 25 * 1200
)

// ForIncomes tells p what the players' incomes are, times the usual, in the order of their IDs
// (nil: the usual for all). With less than the usual it is an easy one. It returns p.
func (p *Player) ForIncomes(times []float64) *Player {
	i := int(p.id) - 1
	p.easy = i < len(times) && times[i] < 1
	if p.easy {
		p.rests = map[protocol.EntityID]uint64{}
	}
	return p
}

// resting reports whether idle factory f of an easy player is to stand for a while yet.
func (p *Player) resting(f protocol.EntityID) bool {
	if !p.easy {
		return false
	}
	until, worked := p.rests[f]
	if worked && until == 0 { // it has just finished something
		until = p.tick + restLeast + (uint64(f)*7919+p.tick)%restMore
		p.rests[f] = until
	}
	return p.tick < until
}

// works notes that idle factory f got something to build.
func (p *Player) works(f protocol.EntityID) {
	if p.easy {
		p.rests[f] = 0
	}
}

// full reports whether an easy player has all the army it is to have for now.
func (p *Player) full() bool {
	if !p.easy {
		return false
	}
	m := 0.0
	for i := range p.army {
		m += defs.Get(p.army[i].def).Cost.Metal
	}
	most := easyArmy + float64(easyArmyMore*float64(max(p.tick, easyFrom)-easyFrom)/1200)
	if p.tick > easyLate { // it has to end some day
		most += float64(easyArmyLate * float64(p.tick-easyLate) / 1200)
	}
	return m >= most
}

// simple reports whether p does without satellites and everything advanced, because it is
// an easy one and the match is young.
func (p *Player) simple() bool { return p.easy && p.tick < easyLate }
