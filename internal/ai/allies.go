package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Helping allies. With five or more players those of a team start next to each
// other (sim/spawncrowd.go), so an army is seldom far from an ally in trouble. When
// enemies stand at an ally's commander, the waves close to it go there first, and the
// one that is gathering leaves with half of what it would wait for. In smaller matches
// the computer players keep to themselves, as they were tuned to.
const (
	helpFrom  = 5     // players from which on allies help
	helpReach = 700.0 // how far a wave goes out of its way for it
)

// watchAllies finds the enemies that are at an ally's commander: for each ally with at
// least seriousUnits of them there, the closest one on the ground.
func (p *Player) watchAllies(s *protocol.Snapshot) {
	p.calls = p.calls[:0]
	if len(s.Players) < helpFrom {
		return
	}
	for i := range s.Units {
		u := &s.Units[i]
		if u.Def != defs.Commander || u.Owner == p.id || p.foe(u.Owner) || u.Body != p.td.Body {
			continue
		}
		n, bestD := 0, 0.0
		var best contact
		for _, e := range p.enemies { // by ID: ties go to the lower ID
			if e.structure || e.dps <= 0 || e.layer != protocol.LayerLand {
				continue
			}
			d := dist(e.pos, u.Pos)
			if d > defendRadius {
				continue
			}
			if n++; n == 1 || d < bestD {
				best, bestD = e, d
			}
		}
		if n >= seriousUnits && p.onFoot(best.pos) {
			p.calls = append(p.calls, best)
		}
	}
}

// help is the closest enemy at an ally's base that is within helpReach of from.
func (p *Player) help(from mathx.Vec3) (best contact, ok bool) {
	least := helpReach
	for _, c := range p.calls {
		if d := dist(c.pos, from); d <= least {
			best, least, ok = c, d, true
		}
	}
	return best, ok
}
