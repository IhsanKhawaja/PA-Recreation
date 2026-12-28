package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Guards against satellites (AI-6). Laser satellites decide half of the
// games between two AIs: three of them kill a commander in under 20 seconds,
// and nothing on the ground can shoot back. Two orbital fighters, at a
// seventh of the price, kill a satellite in 14. The AI only built fighters
// once an armed enemy was in orbit in sight, one for each, and sent them out
// with its own satellites. Now it starts when it finds an enemy launcher, and
// some fighters always stay home.
const (
	launcherGuards = 1           // fighters kept at home once an enemy launcher has been seen
	guardsPerSat   = 2           // ... and per enemy satellite seen
	maxGuards      = 6           // ... at most
	satMemory      = 5 * 60 * 20 // satellites count for this many ticks after the last sighting: they rarely die
)

// watchOrbit notes enemy launchers and satellites, after observe's unit pass.
func (p *Player) watchOrbit(s protocol.Snapshot) {
	if p.enemyStrike > 0 && p.enemyStrike >= p.satsSeen {
		p.satsSeen, p.satsSeenAt = p.enemyStrike, p.tick
	} else if p.enemyStrike > 0 && p.tick < p.satsSeenAt+satMemory {
		// some of them: keep the higher count until it is old
	} else if p.tick >= p.satsSeenAt+satMemory {
		p.satsSeen, p.satsSeenAt = p.enemyStrike, p.tick
	}
	p.launcherSeen = false
	for _, e := range p.enemies {
		p.launcherSeen = p.launcherSeen || e.def == launcher
	}
	for _, g := range s.Ghosts {
		p.launcherSeen = p.launcherSeen || g.Def == launcher && g.Owner != p.id && g.Body == p.td.Body
	}
}

// guardsWanted is how many units that can hit orbit the AI keeps at home.
func (p *Player) guardsWanted() int {
	n := min(maxGuards, guardsPerSat*p.satsSeen)
	if p.launcherSeen {
		n = max(n, launcherGuards)
	}
	return n
}

// wantGuard reports whether the AI should build a guard: it has fewer units
// that can hit orbit (finished or queued) than guards wanted, and can afford
// to think of it.
func (p *Player) wantGuard() bool {
	return p.myAO < p.guardsWanted() &&
		p.mine[defs.BotFactory]+p.mine[defs.VehicleFactory] >= minFactories
}
