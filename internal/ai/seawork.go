package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Whether ships are of any use. A fleet can only shoot what is near its water. The AI used
// to make ships for as long as it had a naval factory, and in a match against an enemy well
// inland they lay at the closest water, hundreds of units short of him, while nine
// tenths of its metal went into more of them and none was left for an army that could walk
// there. So a naval factory now makes a ship only for what that ship can do, and
// the advanced one, when that is nothing, a Corsair, which drives up the beach and goes with
// the army.
const (
	seaWatch = 3   // so many ships it keeps in any case, for whoever comes by sea
	seaMatch = 1.5 // and against a fleet this many times the metal of that
)

// pickShip is what naval factory f makes next, "" if nothing.
func (p *Player) pickShip(f *protocol.UnitState) protocol.DefID {
	d := defs.Get(f.Def)
	sea := p.sea[p.loc.Nearest(f.Pos.Norm())]
	if sea < 0 {
		return ""
	}
	tries := []protocol.DefID{p.nextShip(d), defs.NavalDestroyer}
	if d.Advanced {
		tries[1] = defs.NavalBattleship
	}
	for _, id := range tries {
		if p.shipOfUse(id, sea) {
			return id
		}
	}
	if d.Advanced && !p.barred(defs.NavalHover) {
		return defs.NavalHover
	}
	return ""
}

// shipOfUse reports whether there is anything for one more ship of def to do on water body sea.
func (p *Player) shipOfUse(def protocol.DefID, sea int32) bool {
	d := defs.Get(def)
	own, theirs, ships := 0.0, 0.0, 0
	for i := range p.army {
		if s := &p.army[i]; s.role == roleFleet && p.sea[p.loc.Nearest(s.pos.Norm())] == sea {
			own += defs.Get(s.def).Cost.Metal
			ships++
		}
	}
	for _, h := range p.hulls {
		if p.sea[p.loc.Nearest(h.pos.Norm())] == sea {
			theirs += defs.Get(h.def).Cost.Metal
		}
	}
	switch {
	case !d.Advanced && ships < seaWatch, own < float64(seaMatch*theirs):
		return true
	}
	return canHit(def, protocol.LayerLand) && p.seaWork(sea, d.Weapon.Range)
}

// seaWork reports whether guns that reach so far can hit any of the marks from water body sea.
func (p *Player) seaWork(sea int32, reach float64) bool {
	found := false
	p.marks(func(pos mathx.Vec3) bool {
		found = p.offShore(sea, pos, reach)
		return !found
	})
	return found
}

// offShore reports whether guns that reach so far can hit pos from water body sea.
func (p *Player) offShore(sea int32, pos mathx.Vec3, reach float64) bool {
	return dist(pos, p.td.Cells[p.shore(sea)[p.loc.Nearest(pos.Norm())]].Scale(p.td.Radius)) <= reach-shipSlack
}

// marks are what a fleet goes for, until yield says no: the enemy buildings the AI knows of,
// from a scout too, and the places where it last saw each commander, or where he came
// down.
func (p *Player) marks(yield func(pos mathx.Vec3) bool) {
	for _, k := range p.known {
		if k.def != "" && !yield(k.pos) {
			return
		}
	}
	for i := range p.rivals {
		r := &p.rivals[i]
		there := r.seenAt == p.tick && p.tick > 0 || !p.inView(r.spot) // not where he was and is no more
		if r.alive && r.spot != (mathx.Vec3{}) && there && !yield(r.spot) {
			return
		}
	}
}
