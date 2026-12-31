package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The artillery player (AI-12). It takes the way to the enemy with guns: an
// Artillery Turret at the outpost closest to them, a radar that finds it targets and a
// Laser Tower in front, then the next gun as far on as the last one covers, until they
// reach the enemy's commander. Its army is Lobbers behind Bulwarks, and later what
// shoots farther still, which takes turrets down from out of their reach (siege.go).
const (
	creepSpots    = 5         // extractors before the first gun
	creepIncome   = 42.0      // and metal per second to spend
	creepArmy     = 2500.0    // metal of the army that is enough while a gun is being built
	creepArmyMore = 300.0     // ... and more by the minute
	creepHands    = 3         // builders on a site at once
	moreHands     = 4         // ... and more of them with more income
	gunnerAir     = 15 * 1200 // before this tick it makes no bombers
	gunnerOrbit   = 18 * 1200 // ... and no satellites
	gunnerSky     = 4         // turrets against satellites, at most
	gunnerSiege   = 110.0     // metal per second to spend before the first Siege Cannon
	handStep      = 25.0      // metal per second to spend for each of those
	gunnerPower   = 900.0     // energy per second beside what everybody plans for: the crew's
	creepStep     = 215.0     // the next gun is at most this far from the last, which covers it
	creepLeast    = 40.0      // ... and this much closer to the enemy, or it goes beside it
	creepWay      = 1.6       // times as long as it reaches is the most that a builder walks further for a step
	campBehind    = 45.0      // the army waits this far behind the foremost gun
	campFar       = 400.0     // ... but no farther from the base than this
	campNear      = 110.0     // ... or this close to there
	easyGuns      = 3         // an easy one has no more guns than this as long as it is a simple one (level.go)
	creepPile     = 5         // guns this many side by side where it can't go on
	creepPileFar  = 90.0      // which means this close together
	creepTower    = 120.0     // each gun has a Laser Tower this close
	creepOff      = 165.0     // no gun is built closer than this to a building of the enemy's, or to where they started
	creepQuiet    = 700.0     // before the first attack time no gun stands this close to an enemy's start
)

func artilleryHabits() habits {
	return habits{
		fabs: 5, fabEvery: 3, turrets: 1, advTurrets: 1, scrapperEvery: 12,
		firstWave: 2000, waveStep: 700, waveCap: 3500, waveIncome: 60, waveWait: 400 * 20, hold: holdRatio, easyTimes: 1,
		advExtractors: 9, advFactories: 2, advIncome: 110, titan: advTitan, silo: siloIncome, siege: gunnerSiege,
		airfields: noAirfields, works: (*Player).creep, saver: (*Player).gunsFirst, camps: true, picks: (*Player).gunnerPick,
	}
}

// creep is what builder b builds of the line of guns, if anything. Those of its crew do
// nothing else: ok without a def tells them to wait.
func (p *Player) creep(b *protocol.UnitState) (def protocol.DefID, dir mathx.Vec3, ok bool) {
	// It has no satellites of its own for long: guns against other people's.
	if (p.launcherSeen || p.satsSeen > 0) && p.count(defs.OrbitTurret) < min(1+p.satsSeen, gunnerSky) {
		if site, ok := p.baseSite(defs.OrbitTurret); ok {
			return defs.OrbitTurret, site, true
		}
	}
	if b.ID == p.commander || !buildsGates(b.Def) || defs.Get(b.Def).Advanced || !p.haveEnemy {
		return "", mathx.Vec3{}, false
	}
	if !p.enlist(b, p.hands()) {
		return "", mathx.Vec3{}, false
	}
	def, dir, ok = p.creepSite()
	return def, dir, ok || p.count(defs.Artillery) > 0 // waits
}

// enlist reports whether builder b is one of the crew that builds towards the enemy, which
// it joins if the crew is smaller than most and it is time for one.
func (p *Player) enlist(b *protocol.UnitState, most int) bool {
	p.crew = slices.DeleteFunc(p.crew, func(id protocol.EntityID) bool {
		is := func(w protocol.UnitState) bool { return w.ID == id }
		return !slices.ContainsFunc(p.builders, is) && !slices.ContainsFunc(p.salvagers, is) && !slices.ContainsFunc(p.working, func(w work) bool { return w.id == id })
	})
	if slices.Contains(p.crew, b.ID) {
		return true
	}
	if len(p.crew) >= most || p.fabsReady-len(p.crew) < 2 || p.extractors() < creepSpots || p.energyStalled() ||
		p.count(defs.BotFactory)+p.count(defs.VehicleFactory) < minFactories || p.budget() < creepIncome {
		return false
	}
	p.crew = append(p.crew, b.ID)
	return true
}

// creepSite is what the line of guns needs next.
func (p *Player) creepSite() (protocol.DefID, mathx.Vec3, bool) {
	at := func(dir mathx.Vec3) mathx.Vec3 { return dir.Scale(p.td.Radius) }
	// What has been begun comes first.
	for _, s := range p.structs {
		if s.owner == p.id && s.built < 1 && (s.def == defs.Artillery || s.def == defs.DefenseTurret && p.hasNear(defs.Artillery, s.dir, creepTower)) && p.workers(s.id) < creepHands && !p.endangered(at(s.dir)) {
			return s.def, s.dir, true
		}
	}
	// The front is the gun that has come farthest, or else the outpost.
	front, left, gun := mathx.Vec3{}, math.Inf(1), false
	for _, s := range p.structs {
		if s.owner != p.id || s.built < 1 || gun && s.def != defs.Artillery || p.threatened(at(s.dir)) || !p.onFoot(at(s.dir)) {
			continue
		}
		if d := p.toGo(s.dir); d < left || !gun && s.def == defs.Artillery {
			front, left, gun = s.dir, d, s.def == defs.Artillery
		}
	}
	if math.IsInf(left, 1) {
		return "", mathx.Vec3{}, false
	}
	p.gunFront, p.gunLine = front, gun
	if gun {
		if !p.radarNear(front) {
			if site, ok := p.siteNear(defs.Radar, front, gunNear, nil); ok {
				return defs.Radar, site, true
			}
		}
		if !p.hasNear(defs.DefenseTurret, front, creepTower) {
			if site, ok := p.siteToward(defs.DefenseTurret, front, 60); ok {
				return defs.DefenseTurret, site, true
			}
		}
	}
	for _, r := range p.reserved {
		if r.def != defs.Artillery || p.standsAt(r) || p.endangered(at(r.dir)) {
			continue
		}
		going := 0
		for _, o := range p.reserved {
			if o.def == r.def && o.dir.AngleTo(r.dir)*p.td.Radius < assistDist {
				going++
			}
		}
		if going < creepHands {
			return r.def, r.dir, true // somebody is on the way there
		}
	}
	if p.simple() && p.count(defs.Artillery) >= easyGuns {
		return "", mathx.Vec3{}, false
	}
	if site, ok := p.siteToward(defs.Artillery, front, creepStep); ok && p.toGo(site) < left-creepLeast {
		return defs.Artillery, site, true
	}
	pile := 0
	for _, s := range p.structs {
		if s.owner == p.id && s.def == defs.Artillery && float64(s.dir.AngleTo(front)*p.td.Radius) <= creepPileFar {
			pile++
		}
	}
	if gun && pile < creepPile || !gun {
		if site, ok := p.siteNear(defs.Artillery, front, creepPileFar, p.gunPlace); ok {
			return defs.Artillery, site, true
		}
	}
	return "", mathx.Vec3{}, false
}

// camp is where an artillery player's army waits: just behind the foremost gun.
func (p *Player) camp() (mathx.Vec3, bool) {
	if !p.how().camps || !p.gunLine {
		return mathx.Vec3{}, false
	}
	back := p.base.Sub(p.gunFront).ProjectOnPlane(p.gunFront)
	if back.Len() < 1e-6 {
		return mathx.Vec3{}, false
	}
	a := max(campBehind, float64(p.gunFront.AngleTo(p.base)*p.td.Radius)-campFar) / p.td.Radius
	at := p.gunFront.Scale(mathx.Cos(a)).Add(back.Norm().Scale(mathx.Sin(a))).Scale(p.td.Radius)
	if !p.onFoot(at) {
		at = p.gunFront.Scale(p.td.Radius)
	}
	return at, true
}

// gatherAtCamp sends those of the army at home there who aren't there yet.
func (p *Player) gatherAtCamp(cmds []protocol.Command) []protocol.Command {
	at, ok := p.camp()
	if !ok || p.threats().atBase > 0 {
		return cmds
	}
	var ids []protocol.EntityID
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleHome || s.layer != protocol.LayerLand || dist(s.pos, at) <= campNear || s.orders > 0 && dist(s.aim, at) <= campNear {
			continue
		}
		s.order(roleHome, at, 0)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: ids, Body: p.td.Body, Pos: at})
}

// gunsFirst reports whether a site of the line of guns is short of metal while there is
// army enough to hold what it has.
func (p *Player) gunsFirst() bool {
	if p.metal.Stored > float64(holdLow*p.usualCap()) || p.threats().atBase > 0 {
		return false
	}
	if !slices.ContainsFunc(p.structs, func(s structure) bool {
		return s.owner == p.id && s.built < 1 && s.def == defs.Artillery
	}) {
		return false
	}
	m := 0.0
	for i := range p.army {
		m += defs.Get(p.army[i].def).Cost.Metal
	}
	return m >= creepArmy+float64(creepArmyMore*float64(p.tick)/1200)
}

// siegeFrom is the metal per second to spend before the first Siege Cannon.
func (p *Player) siegeFrom() float64 {
	if from := p.how().siege; from > 0 {
		return from
	}
	return siegeIncome
}

// hands is how many builders work on the line of guns.
func (p *Player) hands() int {
	if p.easy != nil {
		return 1
	}
	return min(creepHands+moreHands, 2+int(max(0, p.budget()-creepIncome)/handStep))
}

// toGo is how far a place is from the enemy commander: on foot, since a line that goes
// straight at them ends at the first shore, or as a shell flies where nobody can walk there.
func (p *Player) toGo(dir mathx.Vec3) float64 {
	goal := p.enemyCmdr.pos.Norm()
	if p.onFoot(p.enemyCmdr.pos) {
		return p.walkTo(p.loc.Nearest(goal))[p.loc.Nearest(dir)]
	}
	return float64(dir.AngleTo(goal) * p.td.Radius)
}

// gunPlace reports whether a gun may be built at pos.
func (p *Player) gunPlace(pos mathx.Vec3) bool {
	if p.quiet() {
		for i := range p.rivals {
			if r := &p.rivals[i]; r.alive && r.spot != (mathx.Vec3{}) && dist(r.spot, pos) <= creepQuiet {
				return false
			}
		}
		reach := defs.Get(defs.Artillery).Weapon.Range + gunSlack
		for _, k := range p.known {
			if dist(k.pos, pos) <= reach {
				return false
			}
		}
	}
	if p.threatened(pos) || p.endangered(pos) {
		return false
	}
	// It keeps off what it is to shoot: from closer it would only be in the way of whoever comes out.
	return !p.nearRival(pos, creepOff) && !slices.ContainsFunc(p.known, func(k known) bool { return dist(k.pos, pos) <= creepOff })
}

// hasNear reports whether p has a def within r of dir, or one on the way.
func (p *Player) hasNear(def protocol.DefID, dir mathx.Vec3, r float64) bool {
	for _, s := range p.structs {
		if s.owner == p.id && s.def == def && float64(s.dir.AngleTo(dir)*p.td.Radius) <= r {
			return true
		}
	}
	for _, o := range p.reserved {
		if o.def == def && float64(o.dir.AngleTo(dir)*p.td.Radius) <= r {
			return true
		}
	}
	return false
}

// siteToward is the site for def within r of from that is closest to the enemy commander,
// if it is no long detour for a builder.
func (p *Player) siteToward(def protocol.DefID, from mathx.Vec3, r float64) (mathx.Vec3, bool) {
	home, far := p.near, p.walk[p.loc.Nearest(from)]+float64(creepWay*r)
	p.near = slices.DeleteFunc(p.cellsNear(from, r), func(c int32) bool {
		return p.walk[c] > far || !p.gunPlace(p.td.Cells[c].Scale(p.td.Radius))
	})
	slices.SortStableFunc(p.near, func(a, b int32) int { return cmp.Compare(p.toGo(p.td.Cells[a]), p.toGo(p.td.Cells[b])) })
	site, ok := p.baseSite(def)
	p.near = home
	return site, ok
}

// gunnerPick is what an artillery player's factories make: Lobbers and what shoots
// farther, with something in front that takes a hit.
func (p *Player) gunnerPick(f protocol.DefID, combat []protocol.DefID) (protocol.DefID, bool) {
	var mix []protocol.DefID
	switch f {
	case defs.BotFactory:
		if p.produced < 6 {
			return "", false
		}
		mix = []protocol.DefID{defs.BotHeavy, defs.BotHeavy, defs.BotHeavy, defs.BotHeavy, defs.BotTesla}
	case defs.VehicleFactory:
		mix = []protocol.DefID{defs.VehicleTank, defs.VehicleTank, defs.VehicleHover, defs.VehicleTank, defs.VehicleInferno}
	case defs.AdvBotFactory:
		mix = []protocol.DefID{defs.BotMissile, defs.BotSniper, defs.BotAssault}
	case defs.AdvVehicleFactory:
		mix = []protocol.DefID{defs.VehicleMortar, defs.VehicleAssault, defs.VehicleMortar}
	case defs.AirFactory: // builders, scouts and what the enemy's aircraft call for
		return "", p.tick < gunnerAir
	case launcher:
		return "", p.tick < gunnerOrbit
	default:
		return "", false
	}
	mix = slices.DeleteFunc(mix, func(id protocol.DefID) bool { return !slices.Contains(combat, id) }) // locked ones
	if len(mix) == 0 {
		return "", false
	}
	return mix[p.produced%len(mix)], true
}
