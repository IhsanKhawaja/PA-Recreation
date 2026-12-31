package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Finding out about the enemy (AI-8): scout planes and radar. Both only ever
// tell the AI what they would tell a player. A scout sees what is around it for
// as long as it lives, and what it saw stays in memory (fog.go). Radar shows
// blips: that something is there, not what or whose. The AI takes a blip that
// hasn't moved for blipStill for a building, and one on a metal spot for an
// extractor, as a player would.
const (
	scoutEvery  = 150 * 20 // the next scout is ordered this long after the last one, at the earliest (ticks)
	scoutFirst  = 8 * 1200 // and nobody before that
	scoutBase   = 45 * 20  // a scout looks at an enemy base again after this long ...
	scoutSpot   = 180 * 20
	scoutSpeed  = 90.0    // what a scout flies in a second, about: near places first
	blipStill   = 10 * 20 // ticks
	blipWorth   = 300.0   // the metal a building known only as a blip counts for
	radarIncome = 90.0    // metal per second before the first radar
	radarAfter  = 8       // and extractors
	frontIncome = 140.0   // ... before the second one, at the front
	frontMin    = 250.0   // which has to be this far from the first to be worth it
)

// Who has seen an enemy building so far (Player.saw).
const (
	byScout uint8 = iota + 1 // only a scout
	byArmy                   // somebody else too
)

// blip is a radar contact.
type blip struct {
	pos   mathx.Vec3
	since uint64 // tick it was first exactly here
}

// known is an enemy building the AI knows of: in sight, remembered, or a blip
// that doesn't move (def ""). worth is its metal.
type known struct {
	def   protocol.DefID
	pos   mathx.Vec3
	owner protocol.PlayerID // 0 = a blip
	worth float64
}

// gatherIntel takes in the snapshot's blips and lists the enemy buildings the AI
// knows of, after observe's unit pass.
func (p *Player) gatherIntel(s *protocol.Snapshot) {
	old := p.blips
	p.blips, p.blipsBuf = p.blipsBuf[:0], old
	for _, b := range s.Blips { // sorted by position, like old
		if b.Body != p.td.Body {
			continue
		}
		since := p.tick
		for len(old) > 0 && before(old[0].pos, b.Pos) {
			old = old[1:]
		}
		if len(old) > 0 && old[0].pos == b.Pos {
			since = old[0].since
		}
		p.blips = append(p.blips, blip{b.Pos, since})
	}
	p.known = p.known[:0]
	add := func(def protocol.DefID, pos mathx.Vec3, owner protocol.PlayerID) {
		p.known = append(p.known, known{def, pos, owner, defs.Get(def).Cost.Metal})
	}
	for _, list := range [][]contact{p.enemies, p.scouted} {
		for _, e := range list {
			if e.structure {
				add(e.def, e.pos, e.owner)
			}
		}
	}
	for _, list := range [][]contact{p.ghosts, p.spiedOn} {
		for _, g := range list {
			add(g.def, g.pos, g.owner)
		}
	}
	for _, b := range p.blips {
		if p.tick >= b.since+blipStill {
			p.known = append(p.known, known{pos: b.pos, worth: blipWorth})
		}
	}
	for i := range p.rivals {
		if r := &p.rivals[i]; p.inView(r.spot) {
			p.look(r.id, true)
		}
	}
	if len(p.spotSeen) != len(p.td.MetalSpots) {
		p.spotSeen = make([]uint64, len(p.td.MetalSpots))
	}
	if len(p.scouts) > 0 {
		for i, c := range p.td.MetalSpots {
			if p.inView(p.td.Cells[c].Scale(p.td.Radius)) {
				p.spotSeen[i] = p.tick
			}
		}
		for i := range p.isles {
			if l := &p.isles[i]; len(l.cells) >= landLeast && p.inView(l.mid) {
				l.seen = p.tick
			}
		}
	}
}

// setAside moves the enemies that only a scout sees out of enemies into
// scouted, and the buildings that only a scout ever saw out of ghosts into
// spiedOn. Artillery, missiles and their defence go by them. The army does not:
// an AI that did everything on a scout's word lost 46 games of 80 to one
// without scouts, raiding extractors because the enemy base looked strong and
// building anti-air against aircraft that stayed at home.
func (p *Player) setAside(s *protocol.Snapshot) {
	p.scouted, p.spiedOn, p.ghosts = p.scouted[:0], p.spiedOn[:0], p.ghosts[:0]
	p.enemies = slices.DeleteFunc(p.enemies, func(e contact) bool {
		if p.unseenPad(e) {
			return true
		}
		if p.saw[e.id] == byArmy {
			return false
		}
		if !p.spied(e.pos) {
			if e.structure {
				p.saw[e.id] = byArmy
			}
			return false
		}
		if e.structure {
			p.saw[e.id] = byScout
		}
		p.scouted = append(p.scouted, e)
		switch {
		case e.dps <= 0:
		case e.layer == protocol.LayerAir:
			p.enemyAir--
		case e.layer == protocol.LayerOrbital:
			p.enemyOrbit--
			if isStrike(e.def) {
				p.enemyStrike--
			}
		}
		return true
	})
	for _, g := range s.Ghosts { // sorted by ID
		if g.Body != p.td.Body || out(*s, g.Owner) || station(defs.Get(g.Def)) {
			continue
		}
		c := contact{def: g.Def, pos: g.Pos, layer: protocol.LayerLand, structure: true, owner: g.Owner}
		if p.saw[g.ID] == byScout {
			p.spiedOn = append(p.spiedOn, c)
		} else {
			p.ghosts = append(p.ghosts, c)
		}
	}
}

// spied reports whether nothing of the AI but a scout is near pos.
func (p *Player) spied(pos mathx.Vec3) bool {
	if len(p.scouts) == 0 {
		return false
	}
	for i := range p.eyes {
		if e := &p.eyes[i]; !e.scout && e.pos.Sub(pos).LenSq() <= float64(e.reach*e.reach)/(lookFrac*lookFrac) {
			return false
		}
	}
	return true
}

// before orders positions the way Snapshot.Blips is sorted.
func before(a, b mathx.Vec3) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	if a.Y != b.Y {
		return a.Y < b.Y
	}
	return a.Z < b.Z
}

// look notes that the base of rival id was looked at now, or tells when.
func (p *Player) look(id protocol.PlayerID, now bool) uint64 {
	for len(p.baseSeen) <= int(id) {
		p.baseSeen = append(p.baseSeen, 0)
	}
	if now {
		p.baseSeen[id] = p.tick
	}
	return p.baseSeen[id]
}

// isScout reports whether d is an unarmed aircraft with nothing else to do.
func isScout(d *defs.Def) bool {
	return d.Kind == protocol.DefUnit && d.Layer == protocol.LayerAir && d.Weapon.Range <= 0 && len(d.Builds) == 0 && !d.CanTransfer && !d.Ammo &&
		d.Carries == 0 && !d.Tends
}

// wantScout reports whether an air factory should make a scout: there is none,
// and the last one was a while ago.
func (p *Player) wantScout() bool {
	return p.tick >= scoutFirst && len(p.scouts) == 0 && (p.scoutAt == 0 || p.tick >= p.scoutAt+scoutEvery || p.needsLook() && p.tick >= p.scoutAt+scoutEvery/5)
}

// scout sends idle scouts to the place that has gone unseen for too long and is
// soonest reached: the enemies' bases first, then metal spots, where builders go.
func (p *Player) scout(cmds []protocol.Command) []protocol.Command {
	p.missScouts()
	for _, u := range p.scouts {
		if u.Orders > 0 {
			continue
		}
		var to mathx.Vec3
		best := 0.0
		offer := func(pos mathx.Vec3, seen, every uint64, weight float64) {
			if age := p.tick - seen; age >= every {
				t := float64(pos.Norm().AngleTo(u.Pos.Norm())*p.td.Radius) / scoutSpeed
				if v := weight / (5 + t); v > best {
					best, to = v, pos
				}
			}
		}
		for _, r := range p.rivals {
			if r.alive && r.spot != (mathx.Vec3{}) {
				every, weight := uint64(scoutBase), 4.0
				if p.needsLook() {
					every, weight = 0, 100
				}
				offer(r.spot, p.look(r.id, false), every, weight)
			}
		}
		for i, c := range p.td.MetalSpots {
			offer(p.td.Cells[c].Scale(p.td.Radius), p.spotSeen[i], scoutSpot, 1)
		}
		if p.lost() { // he may be where nobody walks past
			for i := range p.isles {
				if l := &p.isles[i]; int32(i+1) != p.homeLand && len(l.cells) >= landLeast {
					offer(l.mid, l.seen, islandLook, islandWeight)
				}
			}
		}
		if best > 0 {
			if p.apart(to) {
				p.out = append(p.out, u)
			}
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: p.td.Body, Pos: to})
		}
	}
	return cmds
}

// radarSite is where the next radar goes: at the base, and once the AI is
// better off one more beside its structure closest to the enemy.
func (p *Player) radarSite() (mathx.Vec3, bool) {
	switch n := p.count(defs.Radar); {
	case n == 0:
		if p.extractors() >= radarAfter && p.metal.Income >= radarIncome {
			return p.baseSite(defs.Radar)
		}
	case n == 1 && p.haveEnemy && p.metal.Income >= frontIncome:
		if at, ok := p.front(); ok && float64(at.AngleTo(p.base)*p.td.Radius) >= frontMin {
			return p.siteNear(defs.Radar, at, gunNear, nil)
		}
	}
	return mathx.Vec3{}, false
}

// front is where the AI's finished structure closest to the enemy stands.
func (p *Player) front() (mathx.Vec3, bool) {
	best, bestD := mathx.Vec3{}, -1.0
	to := p.enemyCmdr.pos.Norm()
	for _, s := range p.structs {
		if s.owner != p.id || s.built < 1 || p.threatened(s.dir.Scale(p.td.Radius)) {
			continue
		}
		if d := s.dir.AngleTo(to); bestD < 0 || d < bestD {
			best, bestD = s.dir, d
		}
	}
	return best, bestD >= 0
}

// threatened reports whether a known enemy turret reaches pos.
func (p *Player) threatened(pos mathx.Vec3) bool {
	return slices.ContainsFunc(p.known, func(k known) bool {
		if k.def == "" || !canHit(k.def, protocol.LayerLand) {
			return false
		}
		return dist(k.pos, pos) <= defs.Get(k.def).Weapon.Range+turretSlack
	})
}

// siteNear is baseSite around at instead of the base: the free cell closest to
// at, within r of it, that a builder can walk to and that suits (nil = any).
func (p *Player) siteNear(def protocol.DefID, at mathx.Vec3, r float64, suits func(pos mathx.Vec3) bool) (mathx.Vec3, bool) {
	home := p.near
	p.near = slices.DeleteFunc(p.cellsNear(at, r), func(c int32) bool {
		return math.IsInf(p.walk[c], 1) || suits != nil && !suits(p.td.Cells[c].Scale(p.td.Radius))
	})
	site, ok := p.baseSite(def)
	p.near = home
	return site, ok
}

// echo is the radar contact that doesn't move with the shortest walk from the
// base: where waves go when they know of nothing else to attack.
func (p *Player) echo() (mathx.Vec3, bool) {
	best, bestD := mathx.Vec3{}, -1.0
	for _, k := range p.known {
		if k.def != "" || !p.onFoot(k.pos) {
			continue
		}
		if d := p.walkFromBase(k.pos); bestD < 0 || d < bestD {
			best, bestD = k.pos, d
		}
	}
	return best, bestD >= 0
}
