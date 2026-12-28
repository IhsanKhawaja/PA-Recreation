package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Guards against satellites (AI-5). Laser satellites decide half of the
// games between two AIs: three of them kill a commander in under 20 seconds,
// and nothing on the ground can shoot back. Two orbital fighters, at a
// seventh of the price, kill a satellite in 14. The AI only built fighters
// once an armed enemy was in orbit in sight, one for each, and sent them out
// with its own satellites. Now it starts when it finds an enemy launcher, and
// some fighters always stay home.
const (
	launcherGuards = 1            // fighters kept at home once an enemy launcher has been seen
	guardsPerSat   = 2            // ... and per enemy satellite seen
	maxGuards      = 6            // ... at most
	guardsUntil    = 18 * 60 * 20 // from here on nobody is kept home: with guards on both sides 1 game in 40 never ended
	guardReach     = 500.0        // guards answer satellites this close to the base (a laser reaches 200) and leave the rest to others
	satMemory      = 5 * 60 * 20  // satellites count for this many ticks after the last sighting: they rarely die
)

// watchOrbit notes enemy launchers and satellites, after observe's unit pass.
func (p *Player) watchOrbit() {
	if p.enemyStrike > 0 && p.enemyStrike >= p.satsSeen {
		p.satsSeen, p.satsSeenAt = p.enemyStrike, p.tick
	} else if p.enemyStrike > 0 && p.tick < p.satsSeenAt+satMemory {
		// some of them: keep the higher count until it is old
	} else if p.tick >= p.satsSeenAt+satMemory {
		p.satsSeen, p.satsSeenAt = p.enemyStrike, p.tick
	}
	isLauncher := func(c contact) bool { return c.def == launcher }
	p.launcherSeen = slices.ContainsFunc(p.enemies, isLauncher) || slices.ContainsFunc(p.ghosts, isLauncher)
}

// postGuards picks the guards for this Think: the first guardsWanted units
// that can hit orbit, by ID.
func (p *Player) postGuards() {
	n := p.guardsWanted()
	for i := range p.army {
		s := &p.army[i]
		s.guard = n > 0 && s.role != roleWave && s.role != roleStrike && canHit(s.def, protocol.LayerOrbital)
		if s.guard {
			n--
		}
	}
}

// fromBase is the distance from the base to the ground below pos.
func (p *Player) fromBase(pos mathx.Vec3) float64 {
	return float64(pos.Norm().AngleTo(p.base) * p.td.Radius)
}

// guardsWanted is how many units that can hit orbit the AI keeps at home: none
// after guardsUntil, when satellites have to be able to end a stalemate
// (strikeCommanderAfter).
func (p *Player) guardsWanted() int {
	if p.tick >= guardsUntil {
		return 0
	}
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
