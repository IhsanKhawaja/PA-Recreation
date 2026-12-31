package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Turtle (AI-12) makes a fortress of its base: a ring of Laser Towers with walls
// before them, most of it on the side the enemy comes from, artillery behind it, and
// what it takes against aircraft and satellites. It sends nobody before turtlePatience,
// and then an army that has gathered all the while. What it has of metal later goes
// into Siege Cannons, which reach a base from its own, into missiles and into a titan.
const (
	turtlePatience = 10 * 1200
	ringSpots      = 3      // extractors before the first tower
	ringEvery      = 0.9    // towers for each extractor after that
	ringMost       = 14     // towers in the ring
	ringNear       = 135    // the ring is this far from the base ...
	ringMore       = 55     // ... and what is one round further this much farther
	ringFind       = 45.0   // a tower stands this close to its place in the ring
	ringWalls      = 3      // walls before each tower ...
	wallsAfter     = 4      // ... once so many towers stand
	wallOff        = 19.0   // this far before it
	wallGap        = 9.5    // and this far from each other
	masonsFirst    = 2      // builders besides the commander who see to the fortress
	masonsMore     = 9      // one more for this many extractors
	fortWorks      = 6      // land factories beyond the first two, one for this many extractors
	fortHold       = 340.0  // the army fights within this of the base ...
	fortSure       = 4.0    // ... or where it is this many times as strong
	fortArmy       = 1200.0 // metal of the army that is enough while the fortress grows
	fortArmyMore   = 300.0  // ... and more by the minute
	fortGuns       = 5
	fortGunFrom    = 45.0 // metal per second to spend for the first gun behind the ring
	fortGunMore    = 14.0 // ... and for each further one
	fortGunNear    = 95.0 // which stand this far from the base
	fortFlak       = 8    // turrets against aircraft, one for every two seen
	fortSky        = 3    // against satellites
	fortSkyFrom    = 9 * 1200
	fortSiege      = 120.0 // metal per second to spend before the first Siege Cannon
)

func turtleHabits() habits {
	return habits{
		fabs: 4, fabEvery: 2, turrets: maxTurrets, advTurrets: 6, scrapperEvery: 12,
		firstWave: 6000, waveStep: 2000, waveCap: 9000, waveIncome: 100, waveWait: 400 * 20, hold: 1.7, easyTimes: 2,
		advExtractors: 7, advFactories: 2, advIncome: 65, titan: 190, silo: 160, siege: fortSiege, patience: turtlePatience,
		airfields: noAirfields, works: (*Player).fortify, saver: (*Player).wallsFirst,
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

// guardsSky is a turret that p wants against what it has seen in the air or in orbit:
// at most flak and sky of them.
func (p *Player) guardsSky(flak, sky int) (protocol.DefID, mathx.Vec3, bool) {
	if (p.launcherSeen || p.satsSeen > 0) && p.count(defs.OrbitTurret) < min(1+p.satsSeen, sky) {
		if site, ok := p.baseSite(defs.OrbitTurret); ok {
			return defs.OrbitTurret, site, true
		}
	}
	if p.airSeen > 0 && p.count(defs.AATurret) < min(1+p.airSeen/2, flak) {
		if site, ok := p.aaSite(); ok {
			return defs.AATurret, site, true
		}
	}
	return "", mathx.Vec3{}, false
}

// fortify is what builder b adds to the fortress, if anything.
func (p *Player) fortify(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	none := func() (protocol.DefID, mathx.Vec3, bool) { return "", mathx.Vec3{}, false }
	if p.energyStalled() || p.wantEnergy() || p.count(defs.BotFactory)+p.count(defs.VehicleFactory) < minFactories {
		return none()
	}
	p.walled = p.approach()
	if def, site, ok := p.guardsSky(fortFlak, fortSky); ok {
		return def, site, true
	}
	if p.tick >= fortSkyFrom && !p.simple() && p.count(defs.OrbitTurret) < 1 {
		if site, ok := p.baseSite(defs.OrbitTurret); ok {
			return defs.OrbitTurret, site, true
		}
	}
	// The commander and a few others see to the fortress: the rest go for metal.
	if b.ID != p.commander && !p.enlist(b, masonsFirst+p.extractors()/masonsMore) {
		return none()
	}
	if n := p.count(defs.BotFactory) + p.count(defs.VehicleFactory); p.easy == nil && n < min(minFactories+p.extractors()/fortWorks, maxFactories) {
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
		turn := float64(n+1) / 2 * 0.07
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
			off := float64(i-ringWalls/2) * wallGap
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

// wallsFirst reports whether something of the fortress is short of metal while there is
// army enough behind it.
func (p *Player) wallsFirst() bool {
	if p.metal.Stored > float64(holdLow*p.usualCap()) || p.threats().atBase > 0 {
		return false
	}
	if !slices.ContainsFunc(p.structs, func(s structure) bool {
		return s.owner == p.id && s.built < 1 && (s.def == defs.Artillery || s.def == defs.DefenseTurret || defs.Get(s.def).Advanced)
	}) {
		return false
	}
	m := 0.0
	for i := range p.army {
		m += defs.Get(p.army[i].def).Cost.Metal
	}
	return m >= fortArmy+float64(fortArmyMore*float64(p.tick)/1200)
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
