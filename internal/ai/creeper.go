package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Creeper (AI-12) comes with towers: Laser Towers one step after the other along the
// way to the enemy, each in reach of the last, with its army around the foremost.
// Artillery outranges them.
const (
	towersMost = 40
	towersFrom = 6 // extractors before the first
	towerNear  = 110.0
	towerPair  = 55.0 // two towers this close to each other make a step
	towerHands = 2    // builders on one
	towerOff   = 70.0 // no tower closer than this to a building of the enemy's
	towerCrew  = 3
)

var towerSteps = [...]float64{80, 55, 30}

func creeperHabits() habits {
	h := styles[Balanced]
	h.fabs, h.fabEvery = 4, 2
	h.noAir, h.noSea = 10*1200, 10*1200
	h.firstWave, h.waveStep, h.waveCap = 1500, 700, 3000
	h.works, h.camps = (*Player).towerOn, true
	h.saver = func(p *Player) bool {
		return p.tick > 3*1200 && p.produced%3 == 2 && !p.floating() && p.gunLine && p.threats().atBase == 0
	}
	return h
}

// towerOn is the next tower of the line, if builder b is one of its crew.
func (p *Player) towerOn(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	if def, site, ok := p.guardsSky(maxAATurr, 2); ok {
		return def, site, true
	}
	if b.ID == p.commander || !p.haveEnemy || p.energyStalled() || p.extractors() < towersFrom || p.count(defs.BotFactory)+p.count(defs.VehicleFactory) < minFactories || !p.enlist(b, p.creepers()) {
		return "", mathx.Vec3{}, false
	}
	at := func(dir mathx.Vec3) mathx.Vec3 { return dir.Scale(p.td.Radius) }
	front, left := mathx.Vec3{}, math.Inf(1)
	for _, s := range p.structs {
		if s.owner != p.id || s.def != defs.DefenseTurret {
			continue
		}
		if s.built < 1 {
			if p.workers(s.id) < towerHands && !p.endangered(at(s.dir)) {
				return s.def, s.dir, true
			}
			continue
		}
		if d := p.toGo(s.dir); d < left {
			front, left = s.dir, d
		}
	}
	p.gunLine = !math.IsInf(left, 1) && left < p.toGo(p.base)-60
	if p.gunLine {
		p.gunFront = front
	} else if d := p.toGo(p.base); d < left || math.IsInf(left, 1) {
		front, left = p.base, d
	}
	if math.IsInf(left, 1) || p.count(defs.DefenseTurret) >= towersMost || p.simple() && p.count(defs.DefenseTurret) >= 2*easyGuns {
		return "", mathx.Vec3{}, false
	}
	free := func(pos mathx.Vec3) bool {
		if p.threatened(pos) || p.endangered(pos) || p.nearRival(pos, towerOff) {
			return false
		}
		return !p.quiet() || p.gunPlace(pos)
	}
	beside := 0
	for _, s := range p.structs {
		if s.owner == p.id && s.def == defs.DefenseTurret && float64(s.dir.AngleTo(front)*p.td.Radius) <= towerPair {
			beside++
		}
	}
	if beside == 1 {
		if site, ok := p.siteNear(defs.DefenseTurret, at(front), towerPair, free); ok {
			return defs.DefenseTurret, site, true
		}
	}
	for _, step := range towerSteps {
		if site, ok := p.siteNear(defs.DefenseTurret, at(front), towerNear, func(pos mathx.Vec3) bool {
			d := p.toGo(pos.Norm())
			return d <= left-step && free(pos)
		}); ok {
			return defs.DefenseTurret, site, true
		}
	}
	return "", mathx.Vec3{}, false
}

// creepers is how many builders the line has.
func (p *Player) creepers() int {
	if p.easy != nil {
		return 1
	}
	return towerCrew
}
