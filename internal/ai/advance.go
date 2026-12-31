package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The advanced (T2) tier. Once the basic economy stands, a fabricator puts
// up its class's advanced factory with the other builders' help. That factory
// makes an advanced fabricator first, which turns the extractors near the base
// into advanced ones, and then advanced combat units. With a really big income
// the advanced fabricators build titans, one at a time.
//
// It is a big investment: played against an AI without it, one that started
// at 80 metal per second with everybody helping lost 8 games of 80 it would
// have won, and one with these numbers none.
const (
	advExtractors = 10    // finished extractors before the first advanced factory
	advFactories  = 3     // and land factories
	advIncome     = 130.0 // and metal per second to spend (budget)
	advLate       = 80.0  // ... from tick longMatch on
	longMatch     = 18 * 1200
	advMore       = 150.0 // more for each further advanced factory
	advHelpers    = 2     // builders on an advanced factory at once; the commander stays out of it (but see rich)
	advFabs       = 2     // advanced fabricators
	advTurrets    = 2     // advanced laser towers
	advTitan      = 250.0 // metal per second to spend before a titan is worth its 30,000
	titanHelpers  = 4     // builders on a titan at once, and on such a factory when rich
	moreFabs      = 3     // basic fabricators beside the first wantFabs, one for every fabStep metal per second above fabFrom
	fabFrom       = 90.0
	fabStep       = 40.0
	loadHelpers   = 2     // advanced fabricators that help a launcher make its missile
	titanMin      = 120.0 // and what it takes to go on with one
)

func isExtractor(def protocol.DefID) bool {
	return def == defs.MetalExtractor || def == defs.AdvExtractor
}

func (p *Player) extractors() int { return p.count(defs.MetalExtractor) + p.count(defs.AdvExtractor) }

// isAdvFactory reports whether d is an advanced factory, not a missile launcher.
func isAdvFactory(d *defs.Def) bool {
	return d.Advanced && len(d.Builds) > 0 && d.Magazine == 0 && d.Holds == 0
}

// advFactoryOf is the advanced factory def can build, "" if none.
func advFactoryOf(def protocol.DefID) protocol.DefID {
	for _, id := range defs.Get(def).Builds {
		if d := defs.Get(id); isAdvFactory(d) && d.Layer != protocol.LayerNaval {
			return id
		}
	}
	return ""
}

// titanOf is the frame of the titan def can build, "" if none.
func titanOf(def protocol.DefID) protocol.DefID {
	for _, id := range defs.Get(def).Builds {
		if defs.Get(id).Becomes != "" {
			return id
		}
	}
	return ""
}

// advance is what idle builder b does for the advanced tier, if anything.
func (p *Player) advance(b *protocol.UnitState, leash float64) (protocol.Command, bool) {
	if p.urgent() || p.energyStalled() {
		return protocol.Command{}, false
	}
	cmd := protocol.Command{Player: p.id, Kind: protocol.CmdBuild, Units: []protocol.EntityID{b.ID}, Body: p.td.Body}
	factories, titan, busy, dir := 0, p.orbit.frame != 0, false, b.Pos.Norm()
	rich := p.rich() || p.racing() != nil
	for _, s := range p.structs {
		d := defs.Get(s.def)
		if s.owner != p.id || !d.Advanced {
			continue
		}
		most := 1 // somebody else's work, abandoned
		if isAdvFactory(d) && d.Layer == protocol.LayerNaval {
			continue // out at sea: a Shipwright's work, and it doesn't help the economy
		}
		if isAdvFactory(d) {
			factories++
			busy = busy || s.built < 1
			most = advHelpers
			if rich {
				most = titanHelpers
			}
		}
		if d.Becomes != "" {
			titan, most = true, titanHelpers
			if p.budget() < titanMin {
				continue // it can wait, the economy can't
			}
		}
		if d.Magazine > 0 || d.Holds > 0 {
			most = titanHelpers
		}
		if n := p.raceHands(s.def); n > 0 {
			most = n
		}
		if p.digs(b) && (d.Becomes != "" || s.def == defs.NukeLauncher) {
			continue
		}
		if s.built < 1 && (rich || b.ID != p.commander) && p.workers(s.id) < most && dir.AngleTo(s.dir)*p.td.Radius < leash {
			p.helping[b.ID] = s.id
			cmd.Kind, cmd.Target = protocol.CmdAssist, s.id
			return cmd, true
		}
	}
	for _, r := range p.reserved {
		if d := defs.Get(r.def); isAdvFactory(d) && r.def != defs.AdvNavalFactory && !p.standsAt(r) {
			factories++
			busy = true
		} else if d.Becomes != "" {
			titan = true
		}
	}
	if f := advFactoryOf(b.Def); f != "" && !busy && p.suits(f, factories) && p.wantAdvanced(factories) {
		if site, ok := p.baseSite(f); ok {
			cmd.Def, cmd.Pos = f, site
			return cmd, true
		}
	}
	if r := p.racing(); r != nil && !p.digs(b) && (!p.wantEnergy() || defs.Get(b.Def).Advanced) { // everybody loads the silo
		for _, f := range p.factories { // the commander is quick, and seldom has a better thing to do
			if b.ID == p.commander && len(f.Queue) > 0 && isAdvFactory(defs.Get(f.Def)) && len(defs.Get(f.Queue[0]).Builds) > 0 && defs.Get(f.Queue[0]).Weapon.Range <= 0 {
				p.helping[b.ID] = f.ID
				cmd.Kind, cmd.Target = protocol.CmdAssist, f.ID
				return cmd, true
			}
		}
		for _, l := range p.launchers {
			if l.Def == defs.NukeLauncher && len(l.Queue) > 0 && p.workers(l.ID) < r.hands && dir.AngleTo(l.Pos.Norm())*p.td.Radius < leash {
				p.helping[b.ID] = l.ID
				cmd.Kind, cmd.Target = protocol.CmdAssist, l.ID
				return cmd, true
			}
		}
	}
	if !defs.Get(b.Def).Advanced {
		return protocol.Command{}, false
	}
	if p.wantEnergy() {
		if site, ok := p.baseSite(defs.AdvPlant); ok {
			cmd.Def, cmd.Pos = defs.AdvPlant, site
			return cmd, true
		}
	}
	if def, site, ok := p.raceOn(b); ok {
		cmd.Def, cmd.Pos = def, site
		return cmd, true
	}
	arms := p.arsenal()
	if arms != "" {
		if site, ok := p.baseSite(arms); ok {
			cmd.Def, cmd.Pos = arms, site
			return cmd, true
		}
	}
	for _, l := range slices.Concat(p.launchers, p.throwers) { // a missile takes the silo alone more than five minutes
		if len(l.Queue) > 0 && p.workers(l.ID) < loadHelpers {
			p.helping[b.ID] = l.ID
			cmd.Kind, cmd.Target = protocol.CmdAssist, l.ID
			return cmd, true
		}
	}
	if p.budget() >= siegeIncome+float64(siegeMore*float64(p.count(defs.AdvArtillery))) {
		if site, ok := p.gunSite(defs.AdvArtillery, siegeLeast); ok {
			cmd.Def, cmd.Pos = defs.AdvArtillery, site
			// The commander's own storage holds hardly more than one shot.
			if store, ok := p.baseSite(defs.EnergyStorage); ok && p.count(defs.EnergyStorage) < 1 {
				cmd.Def, cmd.Pos = defs.EnergyStorage, store
			}
			return cmd, true
		}
	}
	if site, ok := p.upgradeSite(dir); ok {
		cmd.Def, cmd.Pos = defs.AdvExtractor, site
		return cmd, true
	}
	if t := titanOf(b.Def); t != "" && !titan && p.budget() >= p.how().titan {
		if site, ok := p.baseSite(t); ok {
			cmd.Def, cmd.Pos = t, site
			return cmd, true
		}
	}
	if p.count(defs.AdvTurret) < p.how().advTurrets {
		if site, ok := p.baseSite(defs.AdvTurret); ok {
			cmd.Def, cmd.Pos = defs.AdvTurret, site
			return cmd, true
		}
	}
	return protocol.Command{}, false
}

// rich reports whether metal is no object, however the AI came by it: then
// everybody helps with the tier, the commander too.
func (p *Player) rich() bool { return p.budget() >= 2*advIncome }

// wantAdvanced reports whether it is time for one more advanced factory, with
// n standing or on the way. It costs as much as thirty tanks, so the income
// that pays for it has to be there first.
func (p *Player) wantAdvanced(n int) bool {
	if p.simple() {
		return false
	}
	extractors, factories := 0, 0
	for _, s := range p.structs {
		if s.owner == p.id && s.built >= 1 {
			if isExtractor(s.def) {
				extractors++
			} else if s.def == defs.BotFactory || s.def == defs.VehicleFactory {
				factories++
			}
		}
	}
	if p.alarm && n == 0 && p.advFabs == 0 { // only an advanced fabricator builds a battery
		return factories >= minFactories && p.budget() >= alarmIncome
	}
	least := p.how().advExtractors
	if p.tick >= longMatch { // it has all there is to have
		least = min(least, advExtractors-3)
	}
	return (extractors >= least || p.rich()) && factories >= p.how().advFactories && p.budget() >= p.advFrom()+float64(advMore*float64(n))
}

// advFrom is the metal per second for the first advanced factory. In a long match it
// is less: nobody is about to win, and the basic economy has stopped growing.
func (p *Player) advFrom() float64 {
	if p.tick >= longMatch && p.how().advIncome > advLate {
		return advLate
	}
	return p.how().advIncome
}

// fabsWanted is how many basic fabricators the AI keeps: more once there is more
// metal to spend than two of them, always on their way somewhere, can put to use.
func (p *Player) fabsWanted() int {
	if p.easy && p.how().race != nil { // it has nothing to race for yet
		return wantFabs
	}
	return p.how().fabs + min(moreFabs, int(max(0, p.budget()-fabFrom)/fabStep))
}

// standsAt reports whether the structure of reservation r has been started.
func (p *Player) standsAt(r reservation) bool {
	return slices.ContainsFunc(p.structs, func(s structure) bool {
		return s.owner == p.id && s.def == r.def && s.dir.AngleTo(r.dir)*p.td.Radius < assistDist
	})
}

// upgradeSite is the AI's basic extractor nearest to from that no builder is
// on its way to replace.
func (p *Player) upgradeSite(from mathx.Vec3) (mathx.Vec3, bool) {
	best, least := mathx.Vec3{}, -1.0
	for _, s := range p.structs {
		if s.owner != p.id || s.def != defs.MetalExtractor || s.built < 1 {
			continue
		}
		if d := s.dir.AngleTo(from); least < 0 || d < least {
			if site, ok := p.canPlace(defs.AdvExtractor, s.dir); ok && !p.reservedNear(defs.AdvExtractor, s.dir, 0) {
				best, least = site, d
			}
		}
	}
	return best, least >= 0
}

// workers is how many of the AI's builders work on structure id or are on
// their way to help with it.
func (p *Player) workers(id protocol.EntityID) (n int) {
	for _, w := range p.working {
		if w.on == id || p.helping[w.id] == id {
			n++
		}
	}
	return n
}
