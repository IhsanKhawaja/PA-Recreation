package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The Corona (AI-10), the titan of the orbital layer. It is built in orbit by
// Orbital Fabricators, which the launcher sends up once the economy is one for
// titans. A finished one goes for the enemy commander with the satellites
// (isStrike).
const coronaFabs = 3 // Orbital Fabricators for it: one alone takes eleven minutes

// orbitWork is what the AI has for a Corona.
type orbitWork struct {
	fabs  []protocol.UnitState // the finished Orbital Fabricators, by ID
	made  int                  // all of them, those in a queue too
	frame protocol.EntityID    // the one being built, 0 = none
}

// wantOrbitFab reports whether the launcher should send up an Orbital
// Fabricator: for a Corona, one titan at a time and one Corona at a time.
func (p *Player) wantOrbitFab() bool {
	return p.orbit.made < coronaFabs && p.budget() >= p.how().titan && !p.energyStalled() && p.mine[defs.OrbitalTitan] == 0 &&
		(p.orbit.frame != 0 || !p.titanUp())
}

// titanUp reports whether a titan's frame stands on the ground.
func (p *Player) titanUp() bool {
	for _, s := range p.structs {
		if s.owner == p.id && defs.Get(s.def).Becomes != "" {
			return true
		}
	}
	return false
}

// buildCorona gives the idle Orbital Fabricators their work.
func (p *Player) buildCorona(cmds []protocol.Command) []protocol.Command {
	started := p.orbit.frame != 0
	for i := range p.orbit.fabs {
		b := &p.orbit.fabs[i]
		if b.Orders > 0 {
			started = true // it is on its way to put one down
			continue
		}
		cmd := protocol.Command{Player: p.id, Units: []protocol.EntityID{b.ID}, Body: p.td.Body}
		if p.orbit.frame != 0 {
			if p.budget() < titanMin || p.energyStalled() {
				continue
			}
			cmd.Kind, cmd.Target = protocol.CmdAssist, p.orbit.frame
			cmds = append(cmds, cmd)
			continue
		}
		if started || p.budget() < p.how().titan || p.mine[defs.OrbitalTitan] > 0 || p.titanUp() {
			continue
		}
		for _, c := range p.near {
			if site, ok := p.canPlace(defs.OrbitalTitanFrame, p.td.Cells[c]); ok {
				cmd.Kind, cmd.Def, cmd.Pos = protocol.CmdBuild, defs.OrbitalTitanFrame, site
				cmds, started = append(cmds, cmd), true
				break
			}
		}
	}
	return cmds
}
