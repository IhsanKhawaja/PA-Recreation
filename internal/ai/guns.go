package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Artillery buildings (AI-8). A gun that can't move is only worth its metal
// where it reaches something: an earlier try that put Artillery Turrets at the
// base lost two games in three. So the AI builds one beside a structure of its
// own from where it reaches enemy buildings it knows of (intel.go), and a radar
// goes with it, because these guns shoot farther than they see.
const (
	gunIncome   = 100.0 // metal per second before the first Artillery Turret
	gunAfter    = 8     // and extractors
	gunMore     = 40.0  // more for each further one
	gunWorth    = 160.0 // least metal of enemy buildings within its reach that no other gun reaches
	siegeIncome = 160.0 // the same for the Siege Cannon
	siegeMore   = 170.0
	siegeLeast  = 6000.0
	prize       = 10000.0 // what an enemy commander within reach counts for
	gunSlack    = 15.0    // targets count this far inside the range
	gunNear     = 70.0    // a gun stands this close to the structure it is built beside
	gunWalk     = 1100.0  // nor is anybody sent to build one for a building farther from the base than this
	gunLook     = 6
	gunRadar    = 200.0 // it needs a radar this close
)

// gunSite is the best place for a gun of def: near one of the AI's finished
// structures that no enemy turret reaches, with the most enemy metal in range
// that no other such gun has in range yet, and at least least.
func (p *Player) gunSite(def protocol.DefID, least float64) (mathx.Vec3, bool) {
	if p.quiet() {
		return mathx.Vec3{}, false
	}
	reach := defs.Get(def).Weapon.Range - gunSlack
	type mark struct {
		pos   mathx.Vec3
		worth float64
	}
	var marks []mark
	open := func(pos mathx.Vec3) bool {
		for _, s := range p.structs {
			if s.owner == p.id && s.def == def && dist(s.dir.Scale(p.td.Radius), pos) <= reach {
				return false
			}
		}
		for _, r := range p.reserved {
			if r.def == def && dist(r.dir.Scale(p.td.Radius), pos) <= reach {
				return false
			}
		}
		return true
	}
	for _, k := range p.known {
		if open(k.pos) {
			marks = append(marks, mark{k.pos, k.worth})
		}
	}
	if def == defs.AdvArtillery {
		for _, r := range p.rivals {
			if r.alive && r.spot != (mathx.Vec3{}) && open(r.spot) {
				marks = append(marks, mark{r.spot, prize})
			}
		}
	}
	if len(marks) == 0 {
		return mathx.Vec3{}, false
	}
	best, bestV := mathx.Vec3{}, least
	value := func(at mathx.Vec3) (v float64) {
		for _, m := range marks {
			if dist(m.pos, at) <= reach {
				v += m.worth
			}
		}
		return v
	}
	try := func(dir mathx.Vec3) {
		at := dir.Scale(p.td.Radius)
		if v := value(at); v > bestV && p.onFoot(at) && !p.threatened(at) && !p.endangered(at) {
			best, bestV = dir, v
		}
	}
	for _, s := range p.structs { // by ID
		if s.owner == p.id && s.built >= 1 {
			try(s.dir)
		}
	}
	if def == defs.Artillery {
		for _, dir := range p.outworks(reach) {
			try(dir)
		}
	}
	if best == (mathx.Vec3{}) {
		return best, false
	}
	return p.siteNear(def, best, gunNear, func(at mathx.Vec3) bool { return value(at) >= least && !p.threatened(at) })
}

// lookout is the radar or gun fabricator b builds next, if any.
func (p *Player) lookout(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	if p.energyStalled() || !buildsGates(b.Def) {
		return "", mathx.Vec3{}, false
	}
	if dir, ok := p.radarSite(); ok {
		return defs.Radar, dir, true
	}
	return p.guns(b)
}

// guns is what fabricator b builds of artillery, if anything: a gun, or the
// radar one of them lacks.
func (p *Player) guns(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	if p.threats().atBase > 0 {
		return "", mathx.Vec3{}, false
	}
	for _, s := range p.structs {
		if s.owner == p.id && (s.def == defs.Artillery || s.def == defs.AdvArtillery) && !p.radarNear(s.dir) {
			if site, ok := p.siteNear(defs.Radar, s.dir, gunNear, nil); ok {
				return defs.Radar, site, true
			}
		}
	}
	if site, ok := p.shoreGun(); ok {
		return defs.Artillery, site, true
	}
	if p.extractors() >= gunAfter && p.budget() >= gunIncome+float64(gunMore*float64(p.count(defs.Artillery))) {
		if site, ok := p.gunSite(defs.Artillery, gunWorth); ok {
			return defs.Artillery, site, true
		}
	}
	return "", mathx.Vec3{}, false
}

// radarNear reports whether the AI has a radar close enough to direction dir to
// aim for a gun there, or one on the way.
func (p *Player) radarNear(dir mathx.Vec3) bool {
	for _, s := range p.structs {
		if s.owner == p.id && s.def == defs.Radar && float64(s.dir.AngleTo(dir)*p.td.Radius) <= gunRadar {
			return true
		}
	}
	for _, r := range p.reserved {
		if r.def == defs.Radar && float64(r.dir.AngleTo(dir)*p.td.Radius) <= gunRadar {
			return true
		}
	}
	return false
}

// gunEnergy is what the AI's guns shoot away in energy per second.
func (p *Player) gunEnergy() float64 {
	e := 0.0
	if p.style == Artillery {
		e = gunnerPower
	}
	for _, s := range p.structs {
		if w := &defs.Get(s.def).Weapon; s.owner == p.id && w.EnergyPerShot > 0 && w.Reload > 0 {
			e += w.EnergyPerShot / w.Reload
		}
	}
	return e
}

// aimGuns points the Siege Cannons at what is worth most of what the AI sees in
// their range, every reaimEvery ticks: by themselves they shoot whoever is
// closest. What only radar finds they pick themselves.
func (p *Player) aimGuns(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastAim+reaimEvery || p.quiet() {
		return cmds
	}
	p.lastAim = p.tick
	for _, g := range p.turrets {
		if g.def != defs.AdvArtillery {
			continue
		}
		best, bestV := protocol.EntityID(0), 1000.0
		for _, e := range p.enemies { // by ID: ties go to the lower ID
			d := defs.Get(e.def)
			if !e.structure && e.def != defs.Commander || !canHit(g.def, e.layer) || dist(e.pos, g.pos) > d.Radius+defs.Get(g.def).Weapon.Range {
				continue
			}
			v := d.Cost.Metal
			if e.def == defs.Commander {
				v = prize
			}
			if v > bestV {
				best, bestV = e.id, v
			}
		}
		if best != 0 && p.gunAim[g.id] != best {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: []protocol.EntityID{g.id}, Target: best})
		}
		p.gunAim[g.id] = best
	}
	return cmds
}

// outworks are places away from the AI's structures from where a gun reaches an
// enemy building outside the enemy's bases: for each of the gunLook such
// buildings closest on foot, the first place on the way there.
func (p *Player) outworks(reach float64) []mathx.Vec3 {
	type aim struct {
		pos  mathx.Vec3
		walk float64
		at   int32
	}
	var aims []aim
	for _, k := range p.known {
		if k.def != "" && !isExtractor(k.def) || p.nearRival(k.pos, outlyingDist) {
			continue
		}
		if w := p.walkFromBase(k.pos); w <= gunWalk {
			aims = append(aims, aim{k.pos, w, -1})
		}
	}
	slices.SortStableFunc(aims, func(a, b aim) int { return cmp.Compare(a.walk, b.walk) })
	aims = aims[:min(len(aims), gunLook)]
	for c := range p.td.Cells {
		if math.IsInf(p.walk[c], 1) {
			continue
		}
		at := p.td.Cells[c].Scale(p.td.Radius)
		for i := range aims {
			if a := &aims[i]; (a.at < 0 || p.walk[c] < p.walk[a.at]) && dist(at, a.pos) <= reach {
				a.at = int32(c)
			}
		}
	}
	var out []mathx.Vec3
	for _, a := range aims {
		if a.at >= 0 {
			out = append(out, p.td.Cells[a.at])
		}
	}
	return out
}
