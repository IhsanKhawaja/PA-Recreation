package ai

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Keeping out of it: ground that radiates (Snapshot.Fallouts, which everybody sees), and an enemy Drone Burner
// that the AI sees coming. Whoever is in such a circle walks straight out, the commander first;
// whoever was about to go in stays out. A bomb on its way is shot by a few with the longest reach, and the
// others make room: together they would only die together.
//
// The army and the builders notice nothing of it: orders into a circle are taken back at the end of a
// decision, and those who have got out are idle, so that they get new ones.
const (
	duckRoom    = 14.0  // they stop this far outside
	duckNear    = 45.0  // who walks about this close to the edge may be on his way in
	bombRoom    = 165.0 // as far as a Drone Burner's blast does anything worth running from
	bombGuns    = 3     // this many shoot at it
	bombSight   = 300.0 // those who are this close
	duckNothing = 3     // ticks left of a circle that is as good as gone
)

// duck is somebody who was told to get out of circle from, which is a fallout's ID, or a bomb's.
type duck struct {
	id   protocol.EntityID
	from uint64
	to   mathx.Vec3
}

// circle is a place to keep out of.
type circle struct {
	key    uint64
	body   protocol.BodyID
	pos    mathx.Vec3
	radius float64
	bomb   protocol.EntityID
}

// dangers are the circles of this snapshot.
func (p *Player) dangers(s *protocol.Snapshot) (out []circle) {
	for i := range s.Fallouts {
		if f := &s.Fallouts[i]; f.Ends-f.Age > duckNothing {
			out = append(out, circle{key: uint64(f.ID), body: f.Body, pos: f.Pos, radius: f.Radius})
		}
	}
	if p.skill.stays { // an easy one doesn't know what it sees
		return out
	}
	for i := range s.Units {
		if u := &s.Units[i]; u.Def == defs.BotBurner && p.foe(u.Owner) && u.Built >= 1 && u.Body != 0 {
			out = append(out, circle{key: 1<<40 | uint64(u.ID), body: u.Body, pos: u.Pos, radius: bombRoom, bomb: u.ID})
		}
	}
	return out
}

// duck gets the AI's units out of harm's way.
func (p *Player) duck(cmds []protocol.Command, s *protocol.Snapshot) []protocol.Command {
	bad := p.dangers(s)
	if len(bad) == 0 {
		p.ducked = p.ducked[:0]
		return cmds
	}
	old := p.ducked
	p.ducked = nil
	var out []protocol.Command
	var stay []protocol.EntityID // who gets no other order now, by ID
	for c := range bad {
		out = p.shootBomb(out, s, &bad[c], &stay)
	}
	boss := len(out)
	for i := range s.Units { // by ID
		u := &s.Units[i]
		d := defs.Get(u.Def)
		if u.Owner != p.id || u.Built < 1 || u.Body == 0 || d == nil || d.Speed <= 0 || d.Layer == protocol.LayerOrbital || u.Def == defs.BotBurner || slices.Contains(stay, u.ID) {
			continue
		}
		for c := range bad {
			b := &bad[c]
			edge := b.radius + d.Radius
			off := float64(b.pos.Norm().AngleTo(u.Pos.Norm()) * b.pos.Len())
			if b.body != u.Body || off >= edge+duckNear {
				continue
			}
			into := off < edge || u.Orders > 0 && p.orderedInto(u, b, edge)
			if !into {
				continue
			}
			k := duck{id: u.ID, from: b.key}
			if i := slices.IndexFunc(old, func(o duck) bool { return o.id == k.id && o.from == k.from }); i >= 0 && u.Orders > 0 && (b.bomb == 0 || off >= edge) {
				p.ducked, stay = append(p.ducked, old[i]), append(stay, u.ID) // on his way out
				break
			}
			k.to = outOf(b, u.Pos, edge+duckRoom)
			p.ducked, stay = append(p.ducked, k), append(stay, u.ID)
			order := protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: u.Body, Pos: k.to}
			if u.Def == defs.Commander {
				out = slices.Insert(out, boss, order)
			} else {
				out = append(out, order)
			}
			break
		}
	}
	slices.Sort(stay)
	return append(p.keepOut(cmds, s, bad, stay), out...)
}

// orderedInto reports whether what u is doing, or somebody for it, takes it into b.
func (p *Player) orderedInto(u *protocol.UnitState, b *circle, edge float64) bool {
	for _, o := range u.OrderQueue {
		if o.Body == b.body {
			return crosses(b, u.Pos, o.Pos, edge)
		}
	}
	return false
}

// crosses reports whether the straight way from one place to the other leads through b.
func crosses(b *circle, from, to mathx.Vec3, edge float64) bool {
	return float64(arcDistance(b.pos.Norm(), from.Norm(), to.Norm())*b.pos.Len()) < edge
}

// outOf is the place r from the middle of b on the side where pos is.
func outOf(b *circle, pos mathx.Vec3, r float64) mathx.Vec3 {
	up := b.pos.Norm()
	side := pos.Norm().ProjectOnPlane(up)
	if side.Len() < 1e-6 {
		side = up.AnyPerp()
	}
	a := r / b.pos.Len()
	return up.Scale(mathx.Cos(a)).Add(side.Norm().Scale(mathx.Sin(a))).Scale(b.pos.Len())
}

// keepOut takes those in stay out of cmds, and everybody whose order would take him through a circle that he is
// close to, or to a place in one.
func (p *Player) keepOut(cmds []protocol.Command, s *protocol.Snapshot, bad []circle, stay []protocol.EntityID) []protocol.Command {
	kept := cmds[:0]
	for _, c := range cmds {
		switch c.Kind {
		case protocol.CmdMove, protocol.CmdAttackMove, protocol.CmdAttack, protocol.CmdBuild, protocol.CmdAssist, protocol.CmdFollow, protocol.CmdReclaim, protocol.CmdRepair, protocol.CmdPatrol:
		default:
			kept = append(kept, c)
			continue
		}
		at := c.Pos
		if t := findUnit(s, c.Target); t != nil {
			at = t.Pos
		}
		ids := make([]protocol.EntityID, 0, len(c.Units))
		for _, id := range c.Units {
			u := findUnit(s, id)
			if _, no := slices.BinarySearch(stay, id); no {
				continue
			}
			if u != nil && u.Def != defs.BotBurner && u.Layer != protocol.LayerOrbital && at != (mathx.Vec3{}) && slices.ContainsFunc(bad, func(b circle) bool {
				r := b.radius + defs.Get(u.Def).Radius
				return b.bomb == 0 && b.body == u.Body && dist(u.Pos, b.pos) < r+2*duckNear && crosses(&b, u.Pos, at, r)
			}) {
				continue
			}
			ids = append(ids, id)
		}
		if len(ids) > 0 || len(c.Units) == 0 {
			c.Units = ids
			kept = append(kept, c)
		}
	}
	return kept
}

// findUnit is the unit with this ID, nil if it isn't in s.
func findUnit(s *protocol.Snapshot, id protocol.EntityID) *protocol.UnitState {
	if id == 0 {
		return nil
	}
	if i, ok := slices.BinarySearchFunc(s.Units, id, func(u protocol.UnitState, id protocol.EntityID) int { return cmp.Compare(u.ID, id) }); ok {
		return &s.Units[i]
	}
	return nil
}

// shootBomb has a few of those near shoot at b, if it is a bomb: whoever reaches farthest, and of
// those the cheapest.
func (p *Player) shootBomb(out []protocol.Command, s *protocol.Snapshot, b *circle, stay *[]protocol.EntityID) []protocol.Command {
	if b.bomb == 0 {
		return out
	}
	type shooter struct {
		id          protocol.EntityID
		reach, cost float64
	}
	var all []shooter
	for i := range s.Units {
		u := &s.Units[i]
		d := defs.Get(u.Def)
		if u.Owner != p.id || u.Built < 1 || u.Body != b.body || d == nil || d.Speed <= 0 || u.Def == defs.Commander || d.Weapon.SelfDestruct || !d.Weapon.TargetLayers.Has(protocol.LayerLand) ||
			d.Weapon.Range <= 0 || dist(u.Pos, b.pos) > max(bombSight, d.Weapon.Range+50) {
			continue
		}
		all = append(all, shooter{u.ID, min(d.Weapon.Range, bombRoom+20), d.Cost.Metal}) // farther is no safer
	}
	if len(all) == 0 {
		return out
	}
	slices.SortStableFunc(all, func(x, y shooter) int { return cmp.Or(-cmp.Compare(x.reach, y.reach), cmp.Compare(x.cost, y.cost)) })
	order := protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Body: b.body, Target: b.bomb}
	for _, x := range all[:min(bombGuns, len(all))] {
		if *stay = append(*stay, x.id); !slices.ContainsFunc(out, func(c protocol.Command) bool { return slices.Contains(c.Units, x.id) }) {
			order.Units = append(order.Units, x.id)
		}
	}
	slices.Sort(order.Units)
	if len(order.Units) == 0 {
		return out
	}
	return append(out, order)
}
