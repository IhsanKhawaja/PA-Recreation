package sim

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Shared armies, as in the lobby of Titans: several people play one army together. To the
// simulation that army is one player, with as many commanders as there are people
// (Config.Commanders), and it is out when the last of them is gone. Everything else
// follows from that: one storage, one income, and everybody in it commands every unit.
// Who the people are is the business of whoever makes the match (netmatch); here each of
// them is a seat, a number from 0, and a commander goes with it.
//
//   - They land in the same zone, each where they like (landing.go).
//   - Sudden death takes the army out with its first commander, and a bounty is paid for its last (rules.go).
//   - The metal a match starts with is each commander's.

// MaxCommanders is how many commanders an army can have.
const MaxCommanders = 32

// partnerApart is how far from each other the commanders of an army land if nobody chooses.
const partnerApart = 45.0

// commanders is how many player i (index) has.
func (cfg Config) commanders(i int) int {
	if i < len(cfg.Commanders) {
		return min(max(int(cfg.Commanders[i]), 1), MaxCommanders)
	}
	return 1
}

// people is how many commanders there are in all.
func (cfg Config) people() (n int) {
	for i := range cfg.Players {
		n += cfg.commanders(i)
	}
	return n
}

// addPartners gives the players who have several commanders the others, near their starts.
func (w *World) addPartners() {
	for i := range w.Players {
		p := &w.Players[i]
		n := w.cfg.commanders(i)
		if n == 1 || p.Commander == 0 {
			continue
		}
		u := w.Unit(p.Commander)
		p.kings = append(p.kings, u.ID)
		for _, c := range spotsAround(w.Bodies[0].Terrain, landComponents(w.Bodies[0].Terrain), w.Bodies[0].Terrain.CellAt(u.Pos.Norm()), nil, n)[1:] {
			p.kings = append(p.kings, w.SpawnUnit(defs.Get(defs.Commander), p.ID, 1, w.Bodies[0].Terrain.Cells[c]).ID)
		}
	}
}

// spotsAround is n places to land, start and the closest ones to it that are partnerApart from each
// other, among cells (nil = everywhere on its landmass). Where there are too few they are closer.
func spotsAround(pl *planet.Planet, comp []int32, start int32, cells []int32, n int) []int32 {
	if cells == nil {
		for c := range pl.Cells {
			if comp[c] == comp[start] && groundFor(pl, int32(c)) {
				cells = append(cells, int32(c))
			}
		}
	}
	near := slices.Clone(cells)
	away := make(map[int32]float64, len(near))
	for _, c := range near {
		away[c] = pl.Cells[c].Dot(pl.Cells[start])
	}
	slices.SortFunc(near, func(a, b int32) int { return cmp.Or(cmp.Compare(away[b], away[a]), cmp.Compare(a, b)) })
	out := []int32{start}
	for apart := partnerApart; len(out) < n && apart > 1; apart = float64(apart * 0.7) {
		least := mathx.Cos(apart / pl.Radius)
		for _, c := range near {
			if len(out) < n && !slices.ContainsFunc(out, func(o int32) bool { return pl.Cells[o].Dot(pl.Cells[c]) > least }) {
				out = append(out, c)
			}
		}
	}
	for len(out) < n {
		out = append(out, start) // they push each other aside
	}
	return out
}

// king is the commander in seat, 0 if it is gone.
func (p *Player) king(seat int) protocol.EntityID {
	if p.kings == nil {
		return p.Commander
	}
	return p.kings[seat]
}

// rules reports whether id is one of p's commanders.
func (p *Player) rules(id protocol.EntityID) bool {
	return id != 0 && (id == p.Commander || slices.Contains(p.kings, id))
}

// loses takes the dead among p's commanders off and reports whether any has died, and
// whether none is left. dead is sorted.
func (p *Player) loses(dead []protocol.EntityID) (some, all bool) {
	if p.kings == nil {
		_, died := slices.BinarySearch(dead, p.Commander)
		return died, died
	}
	p.Commander = 0
	for i, id := range p.kings {
		if id == 0 {
			continue
		}
		if _, died := slices.BinarySearch(dead, id); died {
			p.kings[i], some = 0, true
		} else if p.Commander == 0 {
			p.Commander = id
		}
	}
	return some, p.Commander == 0
}

// reign calls f for each commander that p still has.
func (w *World) reign(p *Player, f func(u *Unit)) {
	if p.kings == nil {
		if u := w.Unit(p.Commander); u != nil {
			f(u)
		}
		return
	}
	for _, id := range p.kings {
		if u := w.Unit(id); id != 0 && u != nil {
			f(u)
		}
	}
}
