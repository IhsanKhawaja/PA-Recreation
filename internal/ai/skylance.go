package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Skylances, the towers that shoot satellites. Everybody is told when somebody starts to
// build an Orbital Launcher or an Orbital Factory (Def.Announced), and it takes over two
// minutes from there to a Laser Satellite: time enough for a tower next to the commander.
// Before, a launcher at minute 4 and one satellite straight at the commander beat a
// computer half the time, because it built none.
//
// It goes by the announcement alone, and for nothing else: its army doesn't learn from it
// where the enemy's base is (unseenPad).
//
// One is enough: it kills a satellite in a second. With two, matches took longer and early
// satellites won as often. And from skyUntil on a Skylance that is lost is not replaced:
// satellites have to be able to end a match.
const skyUntil = 12 * 1200

// notePad takes in u, if it is something of an enemy's that makes satellites, on whatever
// body: they fly to the others. Planet Engines are announced too.
func (p *Player) notePad(s *protocol.Snapshot, u *protocol.UnitState, d *defs.Def) {
	if d.Engine {
		if p.foe(u.Owner) && !out(*s, u.Owner) {
			p.enemyEngines++
		}
		return
	}
	if d.Announced && p.foe(u.Owner) && !out(*s, u.Owner) && (u.Built >= 1 || !p.skill.stays) { // an easy one is slow to see what it means
		p.pads++
	}
}

// unseenPad reports whether e is a launcher that p has only been told of.
func (p *Player) unseenPad(e contact) bool {
	return e.structure && defs.Get(e.def).Announced && e.def != defs.PlanetEngine && p.saw[e.id] == 0 && !p.inView(e.pos)
}

// wantSkylances is how many Skylances p wants at its base.
func (p *Player) wantSkylances() int {
	p.skyHad = p.skyHad || p.mine[defs.OrbitTurret] > 0
	if p.pads == 0 && p.satsSeen == 0 || p.tick >= skyUntil && p.skyHad {
		return 0
	}
	return 1
}

// The other side of it: a Skylance kills a Laser Satellite long before that has anything in
// reach, and each is 4,000 metal. So a computer's satellites leave alone what stands under one,
// and go for the enemy's buildings that nothing guards: his extractors, mostly. They see less
// far than it shoots, so where one was lost counts as guarded for a while too.
const (
	skyReach  = 260.0    // from a Skylance, or from where a satellite was lost (it reaches 300, and is deadly from 180 on)
	skyMemory = 5 * 1200 // ticks
)

// skyHole is a place where a satellite was lost.
type skyHole struct {
	pos mathx.Vec3
	at  uint64
}

// flight is where a satellite was when p last looked.
type flight struct {
	id  protocol.EntityID
	pos mathx.Vec3
}

// countSats notes where satellites were lost since the last look, after observe's unit pass.
func (p *Player) countSats() {
	p.sky = slices.DeleteFunc(p.sky, func(h skyHole) bool { return p.tick >= h.at+skyMemory })
	for _, f := range p.flown {
		if !slices.ContainsFunc(p.army, func(s soldier) bool { return s.id == f.id }) {
			p.sky = append(p.sky, skyHole{f.pos, p.tick})
		}
	}
	p.flown = p.flown[:0]
	for i := range p.army {
		if s := &p.army[i]; isStrike(s.def) {
			p.flown = append(p.flown, flight{s.id, s.pos})
		}
	}
}

// skyGuns are the places under which a satellite is shot, as far as p knows.
func (p *Player) skyGuns() (out []mathx.Vec3) {
	for _, list := range [][]contact{p.enemies, p.scouted, p.ghosts, p.spiedOn} {
		for _, e := range list {
			if e.structure && canHit(e.def, protocol.LayerOrbital) {
				out = append(out, e.pos.Norm())
			}
		}
	}
	for _, h := range p.sky {
		out = append(out, h.pos.Norm())
	}
	return out
}

// stayClear changes the targets of the satellites sats that lie under a Skylance, or behind
// one: the closest extractor of the enemy's that doesn't, in sight or remembered, and one that
// no other has, else any building. Without any they go home. What ends a match is worth a satellite as ever.
func (p *Player) stayClear(sats []*soldier, targets []contact) {
	guns := p.skyGuns()
	if len(guns) == 0 {
		return
	}
	clear := func(s *soldier, to mathx.Vec3) bool {
		from, to := s.pos.Norm(), to.Norm()
		return !slices.ContainsFunc(guns, func(g mathx.Vec3) bool {
			d := float64(arcDistance(g, from, to) * p.td.Radius)
			return d < skyReach && (float64(g.AngleTo(to)*p.td.Radius) < skyReach || float64(g.AngleTo(from)*p.td.Radius) > d+1) // one that flies away from it may
		})
	}
	taken := map[mathx.Vec3]bool{} // lookup only
	for i, s := range sats {
		if t := &targets[i]; t.def == defs.NukeLauncher || endsPlanets(t.def) || t.pos != (mathx.Vec3{}) && clear(s, t.pos) {
			taken[t.pos] = true
			continue
		}
		best, near := contact{pos: p.base.Scale(p.td.Radius)}, math.Inf(1)
		for _, list := range [][]contact{p.enemies, p.scouted, p.ghosts, p.spiedOn} {
			for _, e := range list {
				d := e.pos.Norm().AngleTo(s.pos.Norm())
				if !isExtractor(e.def) {
					d += math.Pi // the enemy lives on these
				}
				if e.structure && d < near && !taken[e.pos] && clear(s, e.pos) {
					best, near = e, d
				}
			}
		}
		taken[best.pos] = true
		targets[i] = best
	}
}

// Late in a match, when satellites are there to end it, a computer opens the way for them:
// its bombers go all together at a Skylance beside the enemy commander, whatever that costs.
const (
	openBombers = 6  // that many at least: two bombs are enough, and most don't get there
	openMore    = 3  // ... more each time that wasn't enough
	openMost    = 15 // ... at most
	openFields  = 3  // air factories for them, once it wasn't
)

// openSky sends them, every reaimEvery ticks. Flyers do it with their own groups (bombTarget).
func (p *Player) openSky(cmds []protocol.Command) []protocol.Command {
	if p.flies() || p.quiet() || p.tick < p.lastOpen+reaimEvery {
		return cmds
	}
	p.lastOpen = p.tick
	var home []*soldier
	for i := range p.army {
		s := &p.army[i]
		if s.role == roleWing && s.orders == 0 {
			s.role = roleHome
		}
		if s.role == roleHome && s.layer == protocol.LayerAir && canHit(s.def, protocol.LayerLand) {
			home = append(home, s)
		}
	}
	gun, ok := p.kingsGun()
	if p.opened != (mathx.Vec3{}) && (!ok || gun.pos != p.opened) { // that one is down: so nothing shoots there now
		p.sky = slices.DeleteFunc(p.sky, func(h skyHole) bool { return dist(h.pos.Norm().Scale(p.td.Radius), p.opened) < skyReach })
		p.opened, p.tries = mathx.Vec3{}, 0
	}
	p.opening = ok && p.tick >= strikeCommanderAfter && (p.myStrike > 0 || p.mine[launcher] > 0)
	if !p.opening || len(home) < min(openBombers+openMore*p.tries, openMost) || p.myStrike == 0 {
		return cmds
	}
	p.opened = gun.pos
	p.tries++
	c := protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Body: p.td.Body, Pos: gun.pos}
	if gun.id != 0 {
		c = protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Target: gun.id}
	}
	for _, s := range home {
		s.order(roleWing, gun.pos, gun.id)
		c.Units = append(c.Units, s.id)
	}
	return append(cmds, c)
}

// kingsGun is the Skylance that keeps satellites from the enemy commander: the closest to him
// that p knows of.
func (p *Player) kingsGun() (best contact, ok bool) {
	if !p.haveEnemy {
		return best, false
	}
	near := skyReach
	for _, list := range [][]contact{p.enemies, p.scouted, p.ghosts, p.spiedOn} {
		for _, e := range list {
			if d := dist(e.pos, p.enemyCmdr.pos); e.structure && canHit(e.def, protocol.LayerOrbital) && d < near {
				best, near, ok = e, d, true
			}
		}
	}
	return best, ok
}
