package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Healers (AI-9): Welders that go with the army. They heal by themselves what is
// damaged close to them (Def.Tends), so all they need is somebody to follow: a
// unit of a wave, or the worst hurt one at home while no wave is out.
const (
	healerPer    = 14   // land units of the army for each healer
	maxHealers   = 4    // more would eat the metal of whole factories
	healerIncome = 50.0 // metal per second to spend before the first
)

// wantHealer reports whether a bot factory should make a Welder.
func (p *Player) wantHealer() bool {
	if p.budget() < healerIncome || p.energyStalled() || p.healersMade >= maxHealers || p.how().noHealers {
		return false
	}
	n := 0
	for i := range p.army {
		if p.army[i].layer == protocol.LayerLand {
			n++
		}
	}
	return n >= healerPer*(p.healersMade+1)
}

// heal sends the healers after the army.
func (p *Player) heal(cmds []protocol.Command) []protocol.Command {
	for i := range p.healers {
		h := &p.healers[i]
		now := protocol.EntityID(0) // whom it follows
		for _, o := range h.OrderQueue {
			if o.Kind == protocol.OrderFollow {
				now = o.Target
			}
		}
		var best *soldier
		score := 0.0
		for j := range p.army {
			s := &p.army[j]
			if s.layer != protocol.LayerLand || s.role != roleHome && s.role != roleWave && s.role != roleDefend && s.role != roleRetreat {
				continue
			}
			v := 1 - s.hp/defs.Get(s.def).MaxHealth - dist(s.pos, h.Pos)/400
			if s.role == roleWave || s.role == roleDefend {
				v += 2
			}
			if s.id == now {
				v += 1 // not back and forth
			}
			if best == nil || v > score {
				best, score = s, v
			}
		}
		if best != nil && best.id != now {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdFollow, Units: []protocol.EntityID{h.ID}, Target: best.id})
		}
	}
	return cmds
}
