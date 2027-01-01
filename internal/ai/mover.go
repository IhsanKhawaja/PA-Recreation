package ai

import (
	"slices"

	ways "github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What the AI reads of the rules for bodies that leave their orbits (sim/ram.go).

const (
	halley  = defs.PlanetEngine
	wayStep = 10   // ticks between two looks at where the bodies will be
	wayRoom = 40.0 // a launched one wants to pass everything else this far away
)

// mover is a body that so many engines can move. While it is under way, to is what it will hit
// and hits when.
type mover struct {
	body  protocol.BodyID
	needs int
	to    protocol.BodyID
	hits  uint64
	by    protocol.PlayerID // who sent it
}

func moversOf(s *protocol.Snapshot, out []mover) []mover {
	for i := range s.Bodies {
		b := &s.Bodies[i]
		if b.Engines <= 0 || b.Ends != 0 && b.Ends <= s.Tick {
			continue
		}
		m := mover{body: b.ID, needs: b.Engines}
		if b.Moving() {
			m.by = b.Ram.By
			if m.to, m.hits = b.Hit, b.HitAt; m.to == 0 {
				m.to, m.hits = b.Ram.To, b.Ram.End
			}
		}
		out = append(out, m)
	}
	return out
}

// crashesOf are the bodies that run into another one without anybody having sent them.
func crashesOf(s *protocol.Snapshot, out []crash) []crash {
	for i := range s.Bodies {
		if b := &s.Bodies[i]; !b.Moving() && b.Hit != 0 && !b.Broken(s.Tick) {
			out = append(out, crash{b.ID, b.Hit, b.HitAt})
		}
	}
	return out
}

// bodyState is body b as the last snapshot has it, nil if there is none.
func (p *Player) bodyState(b protocol.BodyID) *protocol.BodyState {
	for i := range p.bodies {
		if p.bodies[i].ID == b {
			return &p.bodies[i]
		}
	}
	return nil
}

// launchBody is the order that sends from into to, and whether it would get there now: another
// body may be in the way.
func (p *Player) launchBody(from, to protocol.BodyID) (protocol.Command, bool) {
	at := p.hitPlace(to)
	c := protocol.Command{Player: p.id, Kind: protocol.CmdRam, Body: to, Pos: at}
	for _, e := range p.engines {
		if e.body == from && e.owner == p.id && e.built >= 1 {
			c.Units = append(c.Units, e.id)
		}
	}
	return c, len(c.Units) > 0 && p.wayTo(from, to, at) == to
}

// hitPlace is where on body b the AI has another one hit it: at an enemy commander, or what stands there.
func (p *Player) hitPlace(b protocol.BodyID) mathx.Vec3 {
	o := p.outpost(b)
	if o == nil {
		for i := range p.rivals {
			if r := &p.rivals[i]; r.alive && r.abroad == 0 && r.cmdr.pos != (mathx.Vec3{}) {
				return r.cmdr.pos
			}
		}
		return p.td.Cells[0].Scale(p.td.Radius)
	}
	for r := range p.kingsOn(o) {
		if r.there != (mathx.Vec3{}) {
			return r.there
		}
	}
	if at := o.enemyPlace(p); at != (mathx.Vec3{}) {
		return at
	}
	return o.td.Cells[0].Scale(o.td.Radius)
}

// wayTo is the body that from would hit first if it were sent off now into to, as the sim will have it
// (sim.World.foresee): all the others go on along their orbits.
func (p *Player) wayTo(from, to protocol.BodyID, at mathx.Vec3) protocol.BodyID {
	index := func(b protocol.BodyID) int {
		return slices.IndexFunc(p.bodies, func(x protocol.BodyState) bool { return b != 0 && x.ID == b })
	}
	ia, ib := index(from), index(to)
	if ia < 0 || ib < 0 {
		return 0
	}
	type orbiter struct {
		ways.Circle
		parent int
	}
	sun, bodies := false, make([]orbiter, len(p.bodies))
	for i := range p.bodies {
		x := &p.bodies[i]
		k, pos, vel := index(x.Parent), x.Pos, x.Vel
		if k >= 0 {
			pos, vel = pos.Sub(p.bodies[k].Pos), vel.Sub(p.bodies[k].Vel)
		} else if vel != (mathx.Vec3{}) {
			sun = true
		}
		bodies[i] = orbiter{ways.NewCircle(pos, vel), k}
	}
	var place func(i int, sec, own float64, deep int) mathx.Vec3
	place = func(i int, sec, own float64, deep int) mathx.Vec3 {
		pos, _ := bodies[i].In(own)
		if k := bodies[i].parent; k >= 0 && deep < len(bodies) {
			pos = pos.Add(place(k, sec, sec, deep+1))
		}
		return pos
	}
	a, b := &p.bodies[ia], &p.bodies[ib]
	r := ways.NewRam(p.tick+1, second, a.Pos, b.Pos, at, a.Radius+b.Radius, sun)
	if k := bodies[ia].parent; k >= 0 && k != ib {
		r = r.Around(a.Pos, b.Pos, p.bodies[k].Pos, a.Radius+p.bodies[k].Radius+ways.Clear)
	}
	for t := p.tick + 1; t <= r.End; t += wayStep {
		sec := float64(t-p.tick) / second
		own := sec
		if a.Parent != 0 {
			own = ways.Ease(sec)
		}
		pos := r.At(place(ia, sec, own, 0), place(ib, sec, sec, 0), r.Done(float64(t)))
		for i := range p.bodies {
			x := &p.bodies[i]
			if i != ia && i != ib && !x.Gone(t) && !x.Moving() && pos.Dist(place(i, sec, sec, 0)) < a.Radius+x.Radius+wayRoom {
				return x.ID
			}
		}
	}
	return to
}
