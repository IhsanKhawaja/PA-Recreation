package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The waves of a rusher (AI-11). They don't gather outside the enemy's base for one big
// attack: each looks at a few metal spots around it, the closest first, where the
// extractors and the builders are, and then goes for the commander. Where the metal is
// and where the others came down everybody knows.
const (
	pesterFrom = 60.0  // a spot this short a walk from the enemy commander is left for the end
	pesterTo   = 550.0 // and one with a longer walk is no business of the enemy's
	pesterWay  = 300.0 // nor is one worth a longer detour than this
	pesterSeen = 90.0  // a wave this close to a spot has looked at it

	rushFor   = 5 * 1200 // ticks for which it makes hardly anything but what is quick ...
	rushSpeed = 14.0     // ... which means this fast
	rushCost  = 110.0    // ... and this cheap
)

// pester is where rusher's wave w, at center, goes now: the next of its spots, or t, what
// other waves would go for.
func (p *Player) pester(w *wave, center mathx.Vec3, t contact) contact {
	if w.harass <= 0 || w.raid || !p.haveEnemy {
		return t
	}
	at := func(i int) mathx.Vec3 { return p.td.Cells[p.td.MetalSpots[i]].Scale(p.td.Radius) }
	if w.spot >= 0 && dist(center, at(w.spot)) <= pesterSeen && !slices.ContainsFunc(p.enemies, func(e contact) bool {
		return e.structure && dist(e.pos, at(w.spot)) <= pesterSeen // not before it is down
	}) {
		w.been = append(w.been, w.spot)
		w.harass--
		w.spot = -1
	}
	if w.harass <= 0 {
		w.harass = -1 // done, and still in a hurry
		return t
	}
	if w.spot < 0 {
		best := -1.0
		walk := p.walkTo(p.loc.Nearest(p.enemyCmdr.pos.Norm()))
		straight := p.walkFromBase(p.enemyCmdr.pos)
		for i := range p.td.MetalSpots { // ties go to the lower index
			pos := at(i)
			left, come := walk[p.td.MetalSpots[i]], p.walkFromBase(pos)
			if left < pesterFrom || left > pesterTo || come < left || come+left > straight+pesterWay || !p.onFoot(pos) || slices.Contains(w.been, i) {
				continue
			}
			if d := dist(pos, center); best < 0 || d < best {
				best, w.spot = d, i
			}
		}
		if w.spot < 0 {
			w.harass = -1
			return t
		}
	}
	t.pos, t.id = at(w.spot), 0
	return t
}

// quickPick is what a rusher's basic factory makes: for the first rushFor ticks what is
// cheap and fast, two Scrappers to one of the others, and from then on what everybody
// makes. combat is what it could make.
func (p *Player) quickPick(_ protocol.DefID, combat []protocol.DefID) (protocol.DefID, bool) {
	if p.tick >= rushFor || p.airSeen > 0 && p.produced%5 == 4 {
		return "", false
	}
	var few []protocol.DefID
	for _, id := range combat {
		if isQuick(defs.Get(id)) {
			few = append(few, id)
		}
	}
	if len(few) == 0 {
		return "", false
	}
	if few[0] == defs.BotRaider && p.produced%3 != 2 {
		return few[0], true
	}
	return few[p.produced/3%len(few)], true
}

func isQuick(d *defs.Def) bool {
	return !d.Advanced && d.Layer == protocol.LayerLand && d.Speed >= rushSpeed && d.Cost.Metal <= rushCost
}

// quick reports whether s is one of the units that go ahead.
func quick(s *soldier) bool { return isQuick(defs.Get(s.def)) }
