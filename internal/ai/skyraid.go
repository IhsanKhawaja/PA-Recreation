package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Laser satellites that go to another planet (planets.go). With every enemy on another one, and
// late in the match or when nothing else can end it, the AI gathers them at home and sends
// them all at once at an enemy commander: a Skylance beside him takes one a second, so each
// time that was too few more go together.
const (
	raidFirst = 4         // satellites the first time
	raidMore  = 4         // ... more each time after that
	raidMost  = 16        // ... at most
	raidAfter = 24 * 1200 // from this tick on, when there are missiles as well
	raidPads  = 3         // orbital launchers to make them
	raidWait  = 60 * 20   // a satellite that got no order for this long looks somewhere else
)

// raids reports whether the AI makes satellites for that.
func (p *Player) raids() bool {
	return p.alone() && !p.finds() && !p.skill.stays && !p.simple() &&
		(p.engineAbroad() != nil || p.how().snipes || p.tick >= raidAfter || p.tick >= siloAfter && p.barred(defs.NukeLauncher))
}

// raidSize is how many it takes this time.
func (p *Player) raidSize() int { return min(raidFirst+raidMore*p.raided, raidMost) }

// wantPad reports whether the AI builds one more launcher for them.
func (p *Player) wantPad() bool {
	return p.raids() && p.armed() && p.mine[launcher] == p.count(launcher) && p.count(launcher) < raidPads
}

// skyRaid sends the satellites that wait at home, once there are enough, and has those that
// have arrived go for the commander, or while he isn't to be seen for his buildings.
func (p *Player) skyRaid(cmds []protocol.Command) []protocol.Command {
	for i := range p.others {
		o := &p.others[i]
		cmds = p.raidOn(cmds, o)
	}
	var ids []protocol.EntityID
	for i := range p.army {
		if s := &p.army[i]; s.role == roleStrike {
			ids = append(ids, s.id)
		}
	}
	if o := p.engineAbroad(); o != nil && len(ids) >= engineSats { // that can't wait (ram.go)
		at, _ := p.enemyBreaker(o)
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTransfer, Units: ids, Body: o.td.Body, Pos: at})
	}
	if !p.raids() || p.quiet() || p.tick < p.surprise() {
		return cmds
	}
	if len(ids) < p.raidSize() {
		return cmds
	}
	var to *outpost
	for i := range p.others {
		if o := &p.others[i]; p.ruled(o) && !o.closed && (to == nil || o.raidAt < to.raidAt) { // in turn
			to = o
		}
	}
	if to == nil {
		return cmds
	}
	at := mathx.Vec3{}
	for r := range p.kingsOn(to) {
		if at = r.there; at != (mathx.Vec3{}) {
			break
		}
	}
	if at == (mathx.Vec3{}) {
		if at = to.enemyPlace(p); at == (mathx.Vec3{}) {
			return cmds
		}
	}
	to.raidAt = p.tick
	p.raided++
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTransfer, Units: ids, Body: to.td.Body, Pos: at.Norm().Scale(to.td.Radius)})
}

// raidOn is what the satellites on o do.
func (p *Player) raidOn(cmds []protocol.Command, o *outpost) []protocol.Command {
	engine := o.engineOn(p.foe)
	if len(o.raiders) == 0 || !p.ruled(o) && engine == nil {
		return cmds
	}
	c := protocol.Command{Player: p.id, Body: o.td.Body}
	if engine != nil {
		c.Kind, c.Target = protocol.CmdAttack, engine.id
		if o.raidOn == c.Target {
			o.raiders = slices.DeleteFunc(o.raiders, func(s soldier) bool { return s.orders > 0 })
		}
	} else if i := slices.IndexFunc(o.army.foes, func(f contact) bool { return f.def == defs.Commander }); i >= 0 {
		c.Kind, c.Target = protocol.CmdAttack, o.army.foes[i].id
		if o.raidOn == c.Target { // those who are at it already go on
			o.raiders = slices.DeleteFunc(o.raiders, func(s soldier) bool { return s.orders > 0 })
		}
	} else {
		c.Kind = protocol.CmdAttackMove
		o.raiders = slices.DeleteFunc(o.raiders, func(s soldier) bool { return s.orders > 0 })
		for r := range p.kingsOn(o) {
			if r.there != (mathx.Vec3{}) {
				c.Pos = r.there
			}
		}
		if c.Pos == (mathx.Vec3{}) {
			c.Pos = o.enemyPlace(p)
		}
	}
	if o.raidOn = c.Target; len(o.raiders) == 0 || c.Target == 0 && c.Pos == (mathx.Vec3{}) {
		return cmds
	}
	for _, s := range o.raiders {
		c.Units = append(c.Units, s.id)
	}
	return append(cmds, c)
}

// enemyPlace is one of the enemy's buildings on o, another one every raidWait ticks.
func (o *outpost) enemyPlace(p *Player) mathx.Vec3 {
	var all []mathx.Vec3
	for _, s := range o.structs {
		if p.foe(s.owner) {
			all = append(all, s.dir.Scale(o.td.Radius))
		}
	}
	if len(all) == 0 {
		return mathx.Vec3{}
	}
	return all[int(p.tick/raidWait)%len(all)]
}
