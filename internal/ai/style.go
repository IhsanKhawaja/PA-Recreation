package ai

// How a computer player plays (AI-11), besides how good it is (level.go). A style is a
// set of habits: what it builds first, when it comes and with how much. All of them see
// and earn the same, and go by the same rules.

// Style is how a computer player plays.
type Style uint8

const (
	Balanced Style = iota // a bit of everything
	Rusher                // small groups of cheap units, early and often
	Builder               // economy, turrets and technology first, then a big army
	Flyer                 // bombers from an early airfield, and not much on the ground
	NumStyles
)

// Playing tells p how the players play and before which tick each doesn't attack, both
// in the order of their IDs as sim.Config has them (nil: Balanced, and right away). It
// returns p.
func (p *Player) Playing(styles []uint8, firstAttacks []uint64) *Player {
	i := int(p.id) - 1
	if i < len(styles) && Style(styles[i]) < NumStyles {
		p.style = Style(styles[i])
	}
	if i < len(firstAttacks) {
		p.firstAttack = firstAttacks[i]
	}
	return p
}
