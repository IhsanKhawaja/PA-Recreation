package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Repair: fabricators near a badly hurt commander heal it before they build
// anything else, since losing it loses the game. Buildings and turrets are
// healed by whoever has nothing to build, because healing costs as much metal
// as building anew.
const (
	mendReach     = 200.0 // from the builder to what it heals
	mendCommander = 0.7   // the commander is healed below this share of its health
	mendOther     = 0.95  // and buildings below this one
	maxMenders    = 2     // builders on the commander at a time
)

// patient is something damaged of the AI's own.
type patient struct {
	id  protocol.EntityID
	pos mathx.Vec3
}

// noteHurt files own finished unit u if it needs healing.
func (p *Player) noteHurt(u *protocol.UnitState, d *defs.Def) {
	left := u.Health / u.MaxHealth
	switch {
	case u.Built < 1:
	case u.Def == defs.Commander:
		if left < mendCommander {
			p.hurtKing = true
		}
	case d.Kind == protocol.DefStructure && left < mendOther:
		p.hurt = append(p.hurt, patient{u.ID, u.Pos})
	}
}

// mend is the repair order for idle builder b, if there is something for it to
// heal. spare means it has nothing to build.
func (p *Player) mend(b *protocol.UnitState, spare bool) (protocol.Command, bool) {
	c := protocol.Command{Player: p.id, Kind: protocol.CmdRepair, Units: []protocol.EntityID{b.ID}}
	if b.Layer == protocol.LayerNaval {
		return c, false
	}
	if p.hurtKing && b.ID != p.commander && b.Pos.Dist(p.kingPos) < mendReach {
		n := 0
		for _, k := range p.working {
			if k.on == p.commander {
				n++
			}
		}
		if n < maxMenders {
			p.working = append(p.working, work{b.ID, p.commander})
			c.Target = p.commander
			return c, true
		}
	}
	if !spare {
		return c, false
	}
	best := mendReach
	for _, h := range p.hurt {
		if d := h.pos.Dist(b.Pos); d < best && !p.endangered(h.pos) {
			best, c.Target = d, h.id
		}
	}
	return c, c.Target != 0
}
