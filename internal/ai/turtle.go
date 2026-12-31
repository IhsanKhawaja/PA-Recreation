package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Turtle (AI-12) makes a fortress of its base: a ring of Laser Towers with walls
// before them, most of it on the side the enemy comes from, artillery behind it, and
// what it takes against aircraft and satellites. The first five minutes are a Builder's: a
// ring begun at once cost it the metal around it, and 19 matches of 20. It sends nobody before turtlePatience,
// and then an army that has gathered all the while. What it has of metal later goes
// into Siege Cannons, which reach a base from its own, into missiles and into a titan.
const (
	turtlePatience = 10 * 1200
	fortFrom       = 5 * 1200 // until then it has the towers of a Builder, and goes for metal
	ringSpots      = 5        // extractors before the first tower
	ringEvery      = 1.3      // towers for each extractor after that
	ringMost       = 14       // towers in the ring
	ringNear       = 135      // the ring is this far from the base ...
	ringMore       = 55       // ... and what is one round further this much farther
	ringFind       = 45.0     // a tower stands this close to its place in the ring
	ringWalls      = 3        // walls before each tower ...
	wallsAfter     = 4        // ... once so many towers stand
	wallOff        = 19.0     // this far before it
	wallGap        = 9.5      // and this far from each other
	masonsFirst    = 1        // builders besides the commander who see to the fortress
	masonsMore     = 9        // one more for this many extractors
	fortWorks      = 12       // land factories beyond the first two, one for this many extractors
	fortHold       = 560.0    // the army fights within this of the base ...
	fortSure       = 1.6      // ... or where it is this many times as strong
	fortGuns       = 5
	fortGunFrom    = 45.0  // metal per second to spend for the first gun behind the ring
	fortGunMore    = 14.0  // ... and for each further one
	fortGunNear    = 95.0  // which stand this far from the base
	fortFlak       = 4     // turrets against aircraft, one for every two seen
	fortSiege      = 120.0 // metal per second to spend before the first Siege Cannon
)

func turtleHabits() habits {
	return habits{
		fabs: 5, fabEvery: 2, turrets: 4, turretsEarly: true, advTurrets: 6, scrapperEvery: 12,
		firstWave: 6000, waveStep: 2000, waveCap: 9000, waveIncome: 100, waveWait: 400 * 20, hold: 1.7, easyTimes: 2,
		advExtractors: 7, advFactories: 2, advIncome: 65, titan: 190, silo: 160, siege: fortSiege, patience: turtlePatience,
		airfields: noAirfields, works: (*Player).fortify,
	}
}

// ringAngles are where the towers of the ring go, in turns from the side of the enemy.
var ringAngles = [...]float64{0, 0.07, -0.07, 0.14, -0.14, 0.24, -0.24, 0.035, -0.035, 0.1, -0.1, 0.36, -0.36, 0.5}

// approach is a direction on the way that the enemy's army walks to p's base, a little
// before it gets there.
func (p *Player) approach() mathx.Vec3 {
	far := p.enemyCmdr.pos.Norm()
	if !p.haveEnemy {
		far = p.base.AnyPerp()
	}
	if !p.haveEnemy || !p.onFoot(p.enemyCmdr.pos) {
		return far
	}
	walk := p.walkTo(p.loc.Nearest(p.enemyCmdr.pos.Norm()))
	c := p.loc.Nearest(p.base)
	for float64(p.td.Cells[c].AngleTo(p.base)*p.td.Radius) < ringNear {
		best := c
		for _, n := range p.td.Neighbors[c] {
			if walk[n] < walk[best] {
				best = n
			}
		}
		if best == c {
			return far
		}
		c = best
	}
	return p.td.Cells[c]
}

// around is the place r from the base, a share of a turn from where the enemy is.
func (p *Player) around(turn, r float64) mathx.Vec3 {
	to := p.walled.ProjectOnPlane(p.base).Norm()
	side := p.base.Cross(to)
	a := float64(2 * math.Pi * turn)
	dir := to.Scale(mathx.Cos(a)).Add(side.Scale(mathx.Sin(a)))
	b := r / p.td.Radius
	return p.base.Scale(mathx.Cos(b)).Add(dir.Scale(mathx.Sin(b)))
}

// moreFlak is a turret against aircraft that p wants after what it has seen of them: at most most.
func (p *Player) moreFlak(most int) (protocol.DefID, mathx.Vec3, bool) {
	if p.airSeen > 0 && p.count(defs.AATurret) < min(1+p.airSeen/2, most) {
		if site, ok := p.aaSite(); ok {
			return defs.AATurret, site, true
		}
	}
	return "", mathx.Vec3{}, false
}

// fortify is what builder b adds to the fortress, if anything.
func (p *Player) fortify(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	none := func() (protocol.DefID, mathx.Vec3, bool) { return "", mathx.Vec3{}, false }
	if p.tick < fortFrom || p.energyStalled() || p.wantEnergy() || p.count(defs.BotFactory)+p.count(defs.VehicleFactory) < minFactories {
		return none()
	}
	p.walled = p.approach()
	if def, site, ok := p.moreFlak(fortFlak); ok {
		return def, site, true
	}
	// The commander and a few others see to the fortress: the rest go for metal.
	if b.ID != p.commander && !p.enlist(b, masonsFirst+p.extractors()/masonsMore) {
		return none()
	}
	if n := p.count(defs.BotFactory) + p.count(defs.VehicleFactory); !p.skill.stays && n < min(minFactories+p.extractors()/fortWorks, maxFactories) {
		def := p.nextFactory()
		if site, ok := p.baseSite(def); ok {
			return def, site, true
		}
	}
	if b.ID == p.commander { // out at the ring it would be the first to be shot
		return none()
	}
	towers := p.count(defs.DefenseTurret)
	if n := p.count(defs.Artillery); n < min(fortGuns, towers/2) && buildsGates(b.Def) && p.extractors() >= gunAfter-2 && p.budget() >= fortGunFrom+float64(fortGunMore*float64(n)) {
		turn := float64(float64(n+1) / 2 * 0.07)
		if n%2 == 1 {
			turn = -turn
		}
		if site, ok := p.siteNear(defs.Artillery, p.around(turn, fortGunNear).Scale(p.td.Radius), 60, nil); ok {
			return defs.Artillery, site, true
		}
	}
	if towers >= wallsAfter {
		if site, ok := p.wallSite(); ok {
			return defs.Wall, site, true
		}
	}
	if want := min(int(ringEvery*float64(p.extractors()-ringSpots)), ringMost); towers < want {
		for i, turn := range ringAngles {
			at := p.around(turn, float64(ringNear+ringMore*(i/7%2)))
			if p.hasNear(defs.DefenseTurret, at, ringFind+5) {
				continue
			}
			if site, ok := p.siteNear(defs.DefenseTurret, at.Scale(p.td.Radius), ringFind, nil); ok {
				return defs.DefenseTurret, site, true
			}
		}
	}
	return none()
}

// wallSite is the next place for a wall before a tower of the ring.
func (p *Player) wallSite() (mathx.Vec3, bool) {
	for _, s := range p.structs { // by ID
		if s.owner != p.id || s.def != defs.DefenseTurret || s.built < 1 {
			continue
		}
		out := s.dir.Sub(p.base).ProjectOnPlane(s.dir)
		if out.Len() < 1e-6 {
			continue
		}
		out = out.Norm()
		side := s.dir.Cross(out)
		for i := range ringWalls {
			off := float64(float64(i-ringWalls/2) * wallGap)
			dir := s.dir.Add(out.Scale(wallOff / p.td.Radius)).Add(side.Scale(off / p.td.Radius)).Norm()
			if p.hasNear(defs.Wall, dir, wallGap*0.6) || p.coversSpot(dir, defs.Get(defs.Wall).Radius+spacing) {
				continue
			}
			if site, ok := p.canPlace(defs.Wall, dir); ok {
				return site, true
			}
		}
	}
	return mathx.Vec3{}, false
}

// staysIn reports whether threat t is no reason to leave the fortress: it is outside,
// and there is more of it than p's army can be sure to beat out there.
func (p *Player) staysIn(t contact) bool {
	if p.fromBase(t.pos) <= fortHold || t.layer == protocol.LayerAir || t.layer == protocol.LayerOrbital {
		return false
	}
	var army strength
	for i := range p.army {
		if s := &p.army[i]; s.layer == protocol.LayerLand && (s.role == roleHome || s.role == roleDefend || s.role == roleRetreat) {
			army.add(s.hp, s.dps)
		}
	}
	foes := p.foesNear(t.pos, scoutRange)
	return army.value() < float64(fortSure*foes.value())
}
