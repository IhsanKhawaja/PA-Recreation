package main

import (
	"flag"
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A commander nobody can walk to. At minute -island player 2's moves to the largest piece of
// land that is cut off from where he started, by water or by cliffs, puts up a few towers
// around him and stays there. Everything else of player 2's plays on as before. The sweep
// tells when he fell.
var islandFlag = flag.Float64("island", 0, "sweep: at this minute player 2's commander moves to separate land and digs in there (0 = he doesn't)")

// islandFort is what he has around him there. With -fort it is apart.go's.
var islandFort = []ring{{defs.DefenseTurret, 4, 45}, {defs.AATurret, 3, 30}, {defs.OrbitTurret, 1, 20}}

// islander keeps player 2's commander where he is.
type islander struct {
	*sim.World
	at    mathx.Vec3 // where he goes, zero = there is no such land
	size  int        // its cells
	off   float64    // how far he is from the land he came from
	since uint64     // when he went, 0 = not yet
	fell  uint64     // and when he fell
	by    string     // what of the enemy's was around him then
}

func newIslander(w *sim.World) *islander {
	s := &islander{World: w}
	t := w.Body(1).Terrain
	nav := w.Body(1).Nav
	land := func(c int32) int32 { return nav.Component(protocol.LayerLand, c) }
	home := land(t.CellAt(w.StartPositions()[1].Norm()))
	cells := map[int32][]int32{}
	var order []int32
	for c := range t.Cells {
		if k := land(int32(c)); nav.Passable(protocol.LayerLand, int32(c)) && k != home {
			if cells[k] == nil {
				order = append(order, k)
			}
			cells[k] = append(cells[k], int32(c))
		}
	}
	for _, k := range order {
		if len(cells[k]) <= s.size || len(cells[k]) < 15 {
			continue
		}
		s.size = len(cells[k])
		most := -1.0
		for _, c := range cells[k] { // the place farthest from its edge
			least := math.Inf(1)
			for i := range t.Cells {
				if d := t.Cells[i].AngleTo(t.Cells[c]); d < least && land(int32(i)) != k {
					least = d
				}
			}
			if least > most {
				most, s.at = least, t.Cells[c]
			}
		}
	}
	s.off = math.Inf(1)
	for i := range t.Cells {
		if nav.Passable(protocol.LayerLand, int32(i)) && land(int32(i)) == home {
			s.off = min(s.off, t.Cells[i].AngleTo(s.at)*w.Body(1).Radius)
		}
	}
	return s
}

func (s *islander) Step(cmds []protocol.Command) {
	w := s.World
	if s.at != (mathx.Vec3{}) && s.since == 0 && float64(w.Tick()) >= *islandFlag*60*sim.TickRate {
		s.move()
	}
	king := w.Players[1].Commander
	if s.since > 0 {
		cmds = slices.Clone(cmds)
		for i := range cmds {
			if c := &cmds[i]; c.Player == 2 && slices.Contains(c.Units, king) {
				c.Units = slices.DeleteFunc(slices.Clone(c.Units), func(id protocol.EntityID) bool { return id == king })
			}
		}
		cmds = slices.DeleteFunc(cmds, func(c protocol.Command) bool { return c.Player == 2 && len(c.Units) == 0 })
	}
	near := map[protocol.DefID]int{}
	if s.since > 0 && s.fell == 0 && w.Tick()%20 == 0 {
		for _, u := range w.Units {
			if u.Owner != 2 && u.Body == 1 && u.Def.Weapon.Range > 0 && u.Pos.Dist(s.at.Scale(w.Body(1).Radius)) < u.Def.Weapon.Range+60 {
				near[u.Def.ID]++
			}
		}
		s.by = ""
		for _, d := range defs.All {
			if near[d.ID] > 0 {
				s.by += fmt.Sprintf(" %s %d", d.ID, near[d.ID])
			}
		}
	}
	w.Step(cmds)
	if k := w.Unit(king); s.since > 0 && s.fell == 0 && (k == nil || k.Health <= 0) {
		s.fell = w.Tick()
	}
}

// move takes him there. The new one is as healthy as the old.
func (s *islander) move() {
	w := s.World
	old := w.Unit(w.Players[1].Commander)
	s.since = max(w.Tick(), 1)
	if old == nil {
		return
	}
	u := w.SpawnUnit(defs.Get(defs.Commander), 2, 1, s.at)
	u.Health = old.Health
	w.Players[1].Commander = u.ID
	w.Units = slices.DeleteFunc(w.Units, func(v *sim.Unit) bool { return v == old })
	t, nav := w.Body(1).Terrain, w.Body(1).Nav
	a := s.at.AnyPerp().Norm()
	b := s.at.Cross(a)
	walls := islandFort
	if *fortFlag {
		walls = fort
	}
	for _, f := range walls {
		for i := range f.n {
			turn := 2*math.Pi*float64(i)/float64(f.n) + f.reach
			pos := u.Pos.Add(a.Scale(math.Cos(turn) * f.reach)).Add(b.Scale(math.Sin(turn) * f.reach))
			if nav.Component(protocol.LayerLand, t.CellAt(pos.Norm())) == nav.Component(protocol.LayerLand, t.CellAt(s.at)) {
				w.SpawnUnit(defs.Get(f.def), 2, 1, pos)
			}
		}
	}
}

// report is what the sweep says about him.
func (s *islander) report() string {
	switch {
	case s.at == (mathx.Vec3{}):
		return "no separate land"
	case s.fell > 0:
		return fmt.Sprintf("on %d cells of separate land, %.0f off, he fell after %.1f min to%s", s.size, s.off, float64(s.fell-s.since)/1200, s.by)
	}
	return fmt.Sprintf("on %d cells of separate land, %.0f off, he LIVES after %.1f min, around him%s", s.size, s.off, float64(s.World.Tick()-s.since)/1200, s.by)
}

var _ ai.Sim = (*islander)(nil)
