package ai

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Advanced ships (AI-8). Only a Shipwright can put up the advanced naval factory,
// so on a map whose sea reaches the enemy the naval factory makes one once the
// economy allows for that factory, and one is enough: afterwards it helps the
// new factory along. The Dreadnought's guns reach 400, far past the beaches the
// basic ships are stuck at, and the Tempest shoots at satellites too.
const (
	shipIncome = 110.0 // metal per second to spend before the advanced naval factory
)

// wantShipyard reports whether it is time for the advanced naval factory.
func (p *Player) wantShipyard() bool {
	if p.mine[defs.NavalFactory] == 0 || p.energyStalled() || p.urgent() {
		return false
	}
	return p.mine[defs.AdvNavalFactory] == 0 && p.budget() >= shipIncome && slices.ContainsFunc(p.structs, func(s structure) bool {
		sea := p.sea[p.loc.Nearest(s.dir)]
		return s.owner == p.id && s.def == defs.NavalFactory && sea >= 0 && p.shipOfUse(defs.NavalBattleship, sea)
	})
}

// wantShipwright reports whether a naval factory should make a Shipwright.
func (p *Player) wantShipwright() bool {
	if p.mine[defs.NavalFabricator] > 0 || slices.ContainsFunc(p.factories, func(f protocol.UnitState) bool { return slices.Contains(f.Queue, defs.NavalFabricator) }) {
		return false
	}
	return p.wantShipyard() || p.subsNear() && p.count(defs.TorpedoTower) < maxTorpedo
}

// subsNear reports whether the AI has seen a submarine lately, close to its base.
func (p *Player) subsNear() bool {
	return slices.ContainsFunc(p.hulls, func(h hull) bool {
		return defs.Get(h.def).Sub && float64(h.pos.Norm().AngleTo(p.base)*p.td.Radius) <= baseRadius+200
	})
}

// shipwrights gives the idle ones their work.
func (p *Player) shipwrights(cmds []protocol.Command) []protocol.Command {
	for _, b := range p.shipyard {
		if p.subsNear() && p.count(defs.TorpedoTower) < maxTorpedo {
			if site, ok := p.seaSite(defs.TorpedoTower, b.Pos.Norm()); ok {
				p.reserved = append(p.reserved, reservation{defs.TorpedoTower, site, p.tick + reserveTicks})
				cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdBuild, Units: []protocol.EntityID{b.ID}, Body: p.td.Body, Def: defs.TorpedoTower, Pos: site})
				continue
			}
		}
		cmd := protocol.Command{Player: p.id, Kind: protocol.CmdAssist, Units: []protocol.EntityID{b.ID}, Body: p.td.Body}
		i := slices.IndexFunc(p.structs, func(s structure) bool { return s.owner == p.id && s.def == defs.AdvNavalFactory })
		if i >= 0 {
			cmd.Target = p.structs[i].id
			cmds = append(cmds, cmd)
			continue
		}
		if !p.wantShipyard() || slices.ContainsFunc(p.reserved, func(r reservation) bool { return r.def == defs.AdvNavalFactory }) {
			continue
		}
		if site, ok := p.seaSite(defs.AdvNavalFactory, b.Pos.Norm()); ok {
			p.reserved = append(p.reserved, reservation{defs.AdvNavalFactory, site, p.tick + reserveTicks})
			cmd.Kind, cmd.Def, cmd.Pos = protocol.CmdBuild, defs.AdvNavalFactory, site
			cmds = append(cmds, cmd)
		}
	}
	return cmds
}

// seaSite is the free water cell closest to at for def, in the same water body.
func (p *Player) seaSite(def protocol.DefID, at mathx.Vec3) (mathx.Vec3, bool) {
	sea := p.sea[p.loc.Nearest(at)]
	d := defs.Get(def)
	for _, c := range p.cellsNear(at, baseRadius) {
		dir := p.td.Cells[c]
		if p.sea[c] != sea || p.reservedNear(def, dir, spacing) {
			continue
		}
		if slices.ContainsFunc(p.structs, func(s structure) bool {
			return float64(dir.AngleTo(s.dir)*p.td.Radius) < d.Radius+s.radius+2*spacing
		}) {
			continue
		}
		if site, ok := p.canPlace(def, dir); ok {
			return site, true
		}
	}
	return mathx.Vec3{}, false
}

// hull is an enemy ship the AI has seen.
type hull struct {
	id  protocol.EntityID
	def protocol.DefID
	pos mathx.Vec3
	at  uint64 // when it was last in view
}

const (
	maxTorpedo    = 2        // Torpedo Launchers, once there are submarines about
	hullMemory    = 120 * 20 // ticks
	carrierIncome = 170.0    // metal per second to spend before a drone carrier, whose drones cost 30 each
)

// watchSea notes the enemy's ships, for what to build against them.
func (p *Player) watchSea() {
	p.hulls = slices.DeleteFunc(p.hulls, func(h hull) bool { return p.tick >= h.at+hullMemory })
	for _, e := range p.enemies { // by ID
		if e.structure || defs.Get(e.def).Layer != protocol.LayerNaval {
			continue
		}
		i, found := slices.BinarySearchFunc(p.hulls, e.id, func(h hull, id protocol.EntityID) int { return cmp.Compare(h.id, id) })
		if !found {
			p.hulls = slices.Insert(p.hulls, i, hull{id: e.id, def: e.def})
		}
		p.hulls[i].at, p.hulls[i].pos = p.tick, e.pos
	}
}

// nextShip is the next ship in turn for a naval factory (see pickShip). Only torpedoes hit a submarine:
// against submarines the AI builds Sentinels, which have them, and against a
// fleet that mostly has none, Morays of its own.
func (p *Player) nextShip(factory *defs.Def) protocol.DefID {
	var subs, hunters, helpless, own, ownSubs, ownHunters int // metal of the enemy's ships and the AI's
	for _, h := range p.hulls {
		d := defs.Get(h.def)
		m := int(d.Cost.Metal)
		if d.Sub {
			subs += m
		} else if d.HitsSub() {
			hunters += m
		} else {
			helpless += m
		}
	}
	for i := range p.army {
		if s := &p.army[i]; s.role == roleFleet {
			d := defs.Get(s.def)
			m := int(d.Cost.Metal)
			own += m
			if d.Sub {
				ownSubs += m
			}
			if d.HitsSub() {
				ownHunters += m
			}
		}
	}
	if factory.Advanced {
		if p.budget() >= carrierIncome && p.shipsMade%4 == 3 {
			return defs.NavalCarrier
		}
		if helpless > hunters && ownSubs*2 < own || p.shipsMade%3 == 2 {
			return defs.NavalNukeSub
		}
		return defs.NavalBattleship
	}
	switch {
	case subs > ownHunters:
		return defs.NavalFrigate
	case helpless > hunters && ownSubs*3 <= own:
		return defs.NavalSub
	case p.shipsMade%2 == 0:
		return defs.NavalFrigate
	}
	return defs.NavalDestroyer
}
