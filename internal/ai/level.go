package ai

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// How an easy computer player differs from the others besides its income
// (sim.Config.Income). In Titans the lowest level leaves its factories standing for 8 to 15
// seconds between two units, all others go on at once.
const (
	restLeast = 8 * 20 // ticks
	restMore  = 7 * 20

	// easyWave is how big its waves are, of the usual for its income: it comes in small
	// groups instead of one army.
	easyWave = 0.5

	// Nor does it ever send everything it has. A match against people showed what is
	// so hard about that for a beginner: an army that has gathered for minutes comes
	// all at once. So a wave is worth at most easyMost, easyMore more with each, and
	// easyRest lies between two.
	easyMost = 400.0
	easyMore = 200.0
	easyRest = 150 * 20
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
