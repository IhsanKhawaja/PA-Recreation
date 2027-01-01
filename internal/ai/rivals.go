package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Which enemy to fight (AI-4). With three or four players the AI used to
// remember one enemy commander: the nearest start first, then whichever
// commander was in view with the lowest ID, and once that one was gone it
// searched the map for the others. It now remembers every rival by itself
// (where its commander was last seen, or its start), and picks one to attack:
// the closest on foot (of several, the next player after itself), with a pull toward whoever attacks the AI's base. It
// sticks to a rival until that one is out of the game, its base turns out
// empty, or another is much closer.
const (
	switchShare = 0.6     // another rival must be this much closer to switch to it
	grudgePull  = 0.4     // a rival that raided the AI's base lately counts as down to this much closer. Below switchShare, or it could never change the choice
	grudgeFull  = 20000.0 // the grudge that has the whole pull (ten tanks for some ten seconds); less has its share of it
	tooLate     = 450.0   // no other rival while a wave is this close to the commander it attacks
	grudgeKeep  = 0.98    // what is left of a grudge after each Think (half after 34 s)
	sameWalk    = 0.05    // walks this much apart are as good as each other. On a planet of equal parts all enemies can be equally far, and everybody would attack player 1: the next player after oneself it is then
	noWalk      = 2000.0  // added to the straight line for a rival that can't be reached on foot
)

// rival is one enemy player.
type rival struct {
	id    protocol.PlayerID
	cmdr  contact           // its commander, as last seen (or its start)
	known bool              // cmdr is still believed
	seen  bool              // ... and in this snapshot
	was   protocol.EntityID // cmdr before this snapshot
	alive bool

	// The same for missiles and guns, who go by what scouts see too (intel.go).
	spot   mathx.Vec3 // where its commander was last seen, or its start
	seenAt uint64     // when that was (0 = never)

	// While its commander is on another planet (planets.go): which, and where he was seen
	// last, or his start; zero once he was looked for there in vain.
	abroad  protocol.BodyID // 0 = on the AI's own, as far as it knows
	there   mathx.Vec3
	thereAt uint64

	fled    protocol.BodyID // where a transport of his was last seen flying to (leave.go)
	fledAt  uint64
	guess   bool // abroad is only where he may be, since guessAt
	guessAt uint64

	grudge float64 // health of its units seen near the AI's base lately
}

// rival returns the entry for player id, adding one if needed (sorted by ID).
func (p *Player) rival(id protocol.PlayerID) *rival {
	for i := range p.rivals {
		if p.rivals[i].id == id {
			return &p.rivals[i]
		}
		if p.rivals[i].id > id {
			p.rivals = append(p.rivals, rival{})
			copy(p.rivals[i+1:], p.rivals[i:])
			p.rivals[i] = rival{id: id, alive: true}
			return &p.rivals[i]
		}
	}
	p.rivals = append(p.rivals, rival{id: id, alive: true})
	return &p.rivals[len(p.rivals)-1]
}

// foe reports whether owner is somebody to fight: another player, and none of
// the AI's team.
func (p *Player) foe(owner protocol.PlayerID) bool {
	if owner == 0 || owner == p.id {
		return false
	}
	team := func(id protocol.PlayerID) uint8 {
		if i := int(id) - 1; i < len(p.teams) {
			return p.teams[i]
		}
		return 0
	}
	return team(p.id) == 0 || team(p.id) != team(owner)
}

// guessRivals notes every other player's start as its commander's place,
// once: start positions are known map information (SetStarts).
func (p *Player) guessRivals() {
	for i, pos := range p.starts {
		id := protocol.PlayerID(i + 1)
		if !p.foe(id) || pos == (mathx.Vec3{}) {
			continue
		}
		if r, on := p.rival(id), p.startBody(id); on != p.td.Body {
			if !r.known && r.abroad == 0 {
				r.abroad, r.there = on, pos
			}
		} else if !r.known {
			r.cmdr = contact{def: defs.Commander, pos: pos, layer: protocol.LayerLand, owner: id}
			r.known, r.spot = true, pos
		}
	}
}

// updateRivals takes in this snapshot: who is still in the game, which
// commanders are in view, which remembered spots turned out empty, and who is
// at the AI's base.
func (p *Player) updateRivals(s protocol.Snapshot) {
	for i := range p.rivals {
		p.rivals[i].seen, p.rivals[i].was = false, p.rivals[i].cmdr.id
		p.rivals[i].grudge = float64(p.rivals[i].grudge * grudgeKeep)
	}
	for _, pl := range s.Players {
		if p.foe(pl.ID) && !pl.Alive {
			if r := p.rival(pl.ID); r.alive {
				r.alive, r.known = false, false
			}
		}
	}
	base := p.base.Scale(p.td.Radius)
	for _, e := range p.enemies {
		if e.def == defs.Commander {
			r := p.rival(e.owner)
			if r.seen && e.id != r.was { // a shared army has several: on with the one it went for
				continue
			}
			r.cmdr, r.known, r.seen, r.abroad = e, true, true, 0
			r.spot, r.seenAt = e.pos, p.tick
		}
		if !e.structure && e.dps > 0 && p.started && dist(e.pos, base) <= defendRadius {
			p.rival(e.owner).grudge += e.hp
		}
	}
	for _, e := range p.scouted {
		if e.def == defs.Commander {
			r := p.rival(e.owner)
			r.spot, r.seenAt, r.abroad = e.pos, p.tick, 0
			if !r.known { // the army has lost it
				r.cmdr, r.known = e, true
			}
		}
	}
	for i := range p.rivals {
		if r := &p.rivals[i]; r.known && !r.seen && p.inView(r.cmdr.pos) {
			r.known = false // looked there: it's gone
		}
	}
}

// chooseRival picks the rival to attack among those whose commander's place
// is believed known. nil if there is none, or if the commander of the one it
// attacks wasn't where it was believed to be but buildings around there are
// left to destroy (waveTarget then goes for those).
func (p *Player) chooseRival() *rival {
	var best, cur *rival
	bestD, curD := 0.0, 0.0
	far := func(r *rival) float64 {
		pull := 1 - float64((1-grudgePull)*min(1, r.grudge/grudgeFull))
		return float64(p.walkFromBase(r.cmdr.pos) * pull)
	}
	for i := range p.rivals {
		r := &p.rivals[i]
		if !r.alive {
			continue
		}
		if !r.known {
			if r.id == p.prey && p.baseLeft() {
				return nil
			}
			continue
		}
		d := far(r)
		if best == nil || d < bestD {
			best, bestD = r, d
		}
		if r.id == p.prey {
			cur, curD = r, d
		}
	}
	for i := range p.rivals {
		if r := &p.rivals[i]; r.alive && r.known && p.turnOf(r.id) < p.turnOf(best.id) && far(r) <= float64((1+sameWalk)*bestD) {
			best = r
		}
	}
	if cur != nil && (bestD >= float64(switchShare*curD) || p.committed(cur)) {
		best = cur
	}
	if best != nil {
		p.prey = best.id
	}
	return best
}

// turnOf is how many players after this one id comes, the first after the last.
func (p *Player) turnOf(id protocol.PlayerID) int {
	n := max(len(p.starts), int(p.id), int(id))
	return (int(id) - int(p.id) + n) % n
}

// committed reports whether a wave is close to r's commander (or where it is
// believed to be): too late to turn round for anyone else.
func (p *Player) committed(r *rival) bool {
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && dist(s.pos, r.cmdr.pos) <= tooLate {
			return true
		}
	}
	return false
}

// baseLeft reports whether the AI knows of buildings around the place where
// it last believed the commander of the rival it attacks.
func (p *Player) baseLeft() bool {
	left := func(c contact) bool { return c.structure && p.ofBase(c) }
	return slices.ContainsFunc(p.enemies, left) || slices.ContainsFunc(p.ghosts, left)
}

// ofBase reports whether building b is one baseLeft looks for: the rival's, a
// short way from there and to be reached on foot.
func (p *Player) ofBase(b contact) bool {
	return b.owner == p.prey && p.lastKnown != (mathx.Vec3{}) && dist(b.pos, p.lastKnown) <= enemyBase &&
		p.onFoot(b.pos)
}

// out reports whether player id is out of the game.
func out(s protocol.Snapshot, id protocol.PlayerID) bool {
	i := slices.IndexFunc(s.Players, func(p protocol.PlayerState) bool { return p.ID == id })
	return i >= 0 && !s.Players[i].Alive
}

// walkFromBase is the land walk from the AI's base to pos, or the straight
// line plus noWalk if there is none (or the base isn't known yet).
func (p *Player) walkFromBase(pos mathx.Vec3) float64 {
	if p.walk != nil {
		if d := p.walk[p.loc.Nearest(pos.Norm())]; !math.IsInf(d, 1) {
			return d
		}
	}
	return dist(pos, p.base.Scale(p.td.Radius)) + noWalk
}

// nearRival reports whether a rival's commander is believed to be within r of
// pos.
func (p *Player) nearRival(pos mathx.Vec3, r float64) bool {
	for i := range p.rivals {
		if c := &p.rivals[i]; c.known && dist(pos, c.cmdr.pos) <= r {
			return true
		}
	}
	return false
}
