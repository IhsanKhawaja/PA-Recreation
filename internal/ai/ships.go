package ai

import (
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
	return p.mine[defs.AdvNavalFactory] == 0 && p.budget() >= shipIncome
}

// wantShipwright reports whether a naval factory should make a Shipwright.
func (p *Player) wantShipwright() bool {
	if p.mine[defs.NavalFabricator] > 0 || slices.ContainsFunc(p.factories, func(f protocol.UnitState) bool { return slices.Contains(f.Queue, defs.NavalFabricator) }) {
		return false
	}
	return p.wantShipyard()
}

// shipwrights gives the idle ones their work.
func (p *Player) shipwrights(cmds []protocol.Command) []protocol.Command {
	for _, b := range p.shipyard {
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
