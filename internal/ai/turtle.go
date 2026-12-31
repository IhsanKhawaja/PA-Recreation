package ai

import (
	"math"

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
	ringSpots      = 4    // extractors before the first tower
	ringEvery      = 1.1  // towers for each extractor after that
	ringMost       = 14   // towers in the ring
	ringNear       = 135  // the ring is this far from the base ...
	ringMore       = 55   // ... and what is one round further this much farther
	ringFind       = 45.0 // a tower stands this close to its place in the ring
	ringWalls      = 3    // walls before each tower ...
	wallsAfter     = 6    // ... once so many towers stand
	wallOff        = 19.0 // this far before it
	wallGap        = 9.5  // and this far from each other
	fortGuns       = 5
	fortGunFrom    = 55.0 // metal per second to spend for the first gun behind the ring
	fortGunMore    = 20.0 // ... and for each further one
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
		advExtractors: 9, advFactories: 2, advIncome: 100, titan: 190, silo: 160, siege: fortSiege, patience: turtlePatience,
		airfields: noAirfields, works: (*Player).fortify,
	}
}

// ringAngles are where the towers of the ring go, in turns from the side of the enemy.
var ringAngles = [...]float64{0, 0.11, -0.11, 0.22, -0.22, 0.05, -0.05, 0.36, -0.36, 0.5, 0.16, -0.16, 0.29, -0.29}

// around is the place r from the base, a share of a turn from where the enemy is.
func (p *Player) around(turn, r float64) mathx.Vec3 {
	to := p.rally().Norm().ProjectOnPlane(p.base).Norm()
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
	if def, site, ok := p.guardsSky(fortFlak, fortSky); ok {
		return def, site, true
	}
	if p.tick >= fortSkyFrom && !p.simple() && p.count(defs.OrbitTurret) < 1 {
		if site, ok := p.baseSite(defs.OrbitTurret); ok {
			return defs.OrbitTurret, site, true
		}
	}
	towers := p.count(defs.DefenseTurret)
	if want := min(int(ringEvery*float64(p.extractors()-ringSpots)), ringMost); towers < want {
		for i, turn := range ringAngles {
			at := p.around(turn, float64(ringNear+ringMore*(i/7)))
			if p.hasNear(defs.DefenseTurret, at, ringFind+5) {
				continue
			}
			if site, ok := p.siteNear(defs.DefenseTurret, at.Scale(p.td.Radius), ringFind, nil); ok {
				return defs.DefenseTurret, site, true
			}
		}
	}
	if n := p.count(defs.Artillery); n < fortGuns && buildsGates(b.Def) && p.extractors() >= gunAfter-2 && p.budget() >= fortGunFrom+float64(fortGunMore*float64(n)) {
		turn := float64(n+1) / 2 * 0.07
		if n%2 == 1 {
			turn = -turn
		}
		if site, ok := p.siteNear(defs.Artillery, p.around(turn, fortGunNear).Scale(p.td.Radius), 60, nil); ok {
			return defs.Artillery, site, true
		}
	}
	if towers >= wallsAfter && p.metal.Stored > float64(0.2*p.usualCap()) {
		if site, ok := p.wallSite(); ok {
			return defs.Wall, site, true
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
