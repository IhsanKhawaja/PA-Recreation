package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Racers (AI-12): the styles that put everything into one huge thing, a missile (nuker.go)
// or a titan (titan.go). Both go the same way there: a second land factory, an
// advanced one as soon as the economy bears it, a few advanced extractors, and then
// all hands on the thing itself, the commander's too. Meanwhile they stay at home, with a
// small army and advanced laser towers: the time to beat them is before it stands.
type race struct {
	prize    func(p *Player) protocol.DefID // what it races for now, "" = nothing it could start
	upgrades int                            // advanced extractors before it
	towers   int                            // advanced laser towers before it
	budget   float64                        // metal per second to spend before it starts one
	hands    int                            // builders on it at once
	fabs     int                            // advanced fabricators

	// The army it keeps meanwhile, in metal: so much up to raceArmyFrom, and more by the minute.
	army, armyMore float64

	launchFrom uint64 // no missile flies before this tick: there has to be time to see the silo and to answer
}

const (
	raceArmyFrom = 5 * 1200
	raceSafe     = 2.0       // enemies at the base are no reason to make units while what is there is this many times as strong
	raceDare     = 1.2       // ... or this many, while the thing itself is going up
	raceThin     = 0.75      // and then this share of the army will do
	raceLeast    = 2         // advanced extractors before it begins, however well things go
	raceLook     = 10 * 20   // a missile waits this long for a fresh look (ticks)
	raceBombed   = 5         // so many armed aircraft seen at once are a flyer's
	raceLate     = 25 * 1200 // from here on it was no race, and the army is as good as the next thing
	raceUntil    = 20 * 1200 // from this tick on it does all that others do besides
	raceSky      = 9 * 1200  // from here on somebody can have a satellite
	raceFollow   = 40 * 20   // this long after a missile has flown off everybody goes after it (ticks)
)

// racing is p's race, nil if it is no racer or too easy a one for now (simple).
func (p *Player) racing() *race {
	if p.simple() {
		return nil
	}
	return p.how().race
}

// raceFirst reports whether p does without everything that doesn't bring it closer to
// what it races for, or keep it alive: until it has had one, or it has taken too long.
func (p *Player) raceFirst() bool {
	return p.racing() != nil && !p.raced && p.tick < raceUntil
}

// saves reports whether p makes no more units for now because all its metal is to go
// into its race.
func (p *Player) saves() bool {
	r := p.racing()
	if r == nil || p.tick >= raceLate || p.floating() || !p.advancing() { // the builders can't spend more than that on it
		return false
	}
	work, safe := p.atWork(), raceSafe
	if work {
		safe = raceDare
	}
	if th := p.threats(); th.atBase > 0 && float64(safe*th.power.value()) > p.homeStrength().value() {
		return false
	}
	m := 0.0
	for i := range p.army {
		if s := &p.army[i]; !p.isTitan(s) && s.role != roleFleet && s.role != roleStrike {
			m += defs.Get(s.def).Cost.Metal
		}
	}
	if work {
		return m >= float64(raceThin*r.army)
	}
	return m >= r.army+float64(r.armyMore*float64(max(p.tick, raceArmyFrom)-raceArmyFrom)/1200)
}

// advancing reports whether p has an advanced factory on land or in the air, or one on the way.
func (p *Player) advancing() bool {
	return p.count(defs.AdvBotFactory)+p.count(defs.AdvVehicleFactory)+p.count(defs.AdvAirFactory) > 0
}

// atWork reports whether what p races for is being built or loaded right now.
func (p *Player) atWork() bool {
	return slices.ContainsFunc(p.structs, func(s structure) bool {
		return s.owner == p.id && s.built < 1 && (s.def == defs.NukeLauncher || defs.Get(s.def).Becomes != "")
	}) || slices.ContainsFunc(p.launchers, func(l protocol.UnitState) bool { return l.Def == defs.NukeLauncher && len(l.Queue) > 0 })
}

// isTitan reports whether s is one, of whatever kind.
func (p *Player) isTitan(s *soldier) bool { return titanDef(s.def) }

func titanDef(def protocol.DefID) bool {
	return slices.ContainsFunc(defs.All, func(d defs.Def) bool { return d.Becomes == def })
}

// allOut reports whether a racer's whole army leaves now, however small it is: with a titan
// that has just been finished, or behind a missile.
func (p *Player) allOut() bool {
	if p.racing() == nil {
		return false
	}
	if p.flownAt > 0 && p.tick < p.flownAt+raceFollow {
		return true
	}
	return slices.ContainsFunc(p.army, func(s soldier) bool { return s.role == roleHome && p.isTitan(&s) })
}

func (p *Player) isLauncher(id protocol.EntityID) bool {
	return slices.ContainsFunc(p.launchers, func(l protocol.UnitState) bool { return l.ID == id })
}

// bombed reports whether the enemy comes by air: then an army at home is no use, and one at
// the enemy's is.
func (p *Player) bombed() bool { return p.airSeen >= raceBombed }

// raceOn is what idle advanced builder b of a racer puts up before anything else but power.
func (p *Player) raceOn(b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	r := p.racing()
	if r == nil {
		return "", mathx.Vec3{}, false
	}
	at := func(def protocol.DefID) (protocol.DefID, mathx.Vec3, bool) {
		site, ok := p.baseSite(def)
		return def, site, ok
	}
	if p.count(defs.AdvTurret) < min(r.towers, 2+p.count(defs.AdvExtractor)) {
		return at(defs.AdvTurret)
	}
	rich := p.floating() && p.count(defs.AdvExtractor) >= raceLeast // more than they can spend: the thing itself can begin
	if p.count(defs.AdvExtractor) < r.upgrades && !rich {
		if site, ok := p.upgradeSite(b.Pos.Norm()); ok {
			return defs.AdvExtractor, site, true
		}
	}
	least := r.budget
	if p.easy { // which makes half as much
		least /= 2
	}
	if p.budget() < least || p.threats().atBase > 0 {
		return "", mathx.Vec3{}, false
	}
	def := r.prize(p)
	if def == "" || p.count(def) > 0 {
		return "", mathx.Vec3{}, false
	}
	if def == anyTitan {
		if def = titanOf(b.Def); def == "" || p.titanUp() || slices.ContainsFunc(p.reserved, func(r reservation) bool { return defs.Get(r.def).Becomes != "" }) {
			return "", mathx.Vec3{}, false
		}
	}
	return at(def)
}

// raceWorks is what any builder of a racer puts up before the usual list: a Skylance
// or two against the laser satellites, which would otherwise be at the commander's throat before the
// race is over. A guard in orbit costs a launcher first.
func (p *Player) raceWorks(*protocol.UnitState) (protocol.DefID, mathx.Vec3, bool) {
	want := 0
	switch {
	case p.racing() == nil || p.energyStalled():
	case p.satsSeen > 0:
		want = 2
	case p.launcherSeen || p.tick >= raceSky:
		want = 1
	}
	if p.count(defs.OrbitTurret) >= want {
		return "", mathx.Vec3{}, false
	}
	site, ok := p.baseSite(defs.OrbitTurret)
	return defs.OrbitTurret, site, ok
}

// digs reports whether b, of a racer, has to see to the extractors before anything else: too
// many of them are gone, and without them there is no race.
func (p *Player) digs(b *protocol.UnitState) bool {
	return p.racing() != nil && b.ID != p.commander && !defs.Get(b.Def).Advanced && p.extractors() < p.how().advExtractors
}

// breakOffHelp makes builders idle again that help a silo, a battery or a factory which has nothing
// to do, and a racer's also when it makes units by now: such an order has no end of its own.
func (p *Player) breakOffHelp() {
	racer := p.racing() != nil
	busy := func(id protocol.EntityID) bool {
		for _, list := range [][]protocol.UnitState{p.launchers, p.factories} {
			for i := range list {
				if f := &list[i]; f.ID == id {
					return len(f.Queue) > 0 && (!racer || defs.Get(f.Def).Magazine > 0 || len(defs.Get(f.Queue[0]).Builds) > 0)
				}
			}
		}
		return true // not finished yet
	}
	for i := range p.assisting {
		if b := &p.assisting[i]; !busy(b.OrderQueue[0].Target) || p.digs(b) && p.isLauncher(b.OrderQueue[0].Target) {
			delete(p.helping, b.ID)
			p.builders = append(p.builders, *b)
		}
	}
	slices.SortFunc(p.builders, func(a, b protocol.UnitState) int { return cmp.Compare(a.ID, b.ID) })
}

// anyTitan as the prize of a race is whichever titan the builder can make.
const anyTitan protocol.DefID = "titan"

// advFabsWanted is how many advanced fabricators p keeps.
func (p *Player) advFabsWanted() int {
	if r := p.racing(); r != nil {
		if p.floating() {
			return r.fabs + 2
		}
		return r.fabs
	}
	return advFabs
}

// raceHands is how many builders a racer sets on structure s of its race, 0 = as many as
// everybody else would.
func (p *Player) raceHands(def protocol.DefID) int {
	r := p.racing()
	if d := defs.Get(def); r == nil || d.Becomes == "" && def != defs.NukeLauncher && !isAdvFactory(d) {
		return 0
	}
	if p.tick >= raceLate {
		return min(r.hands, titanHelpers)
	}
	return r.hands
}

// never is an income that nobody has.
var never = math.Inf(1)
