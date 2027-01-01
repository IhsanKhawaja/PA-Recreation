package main

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// markScenes show who has the metal (client/metalmarks.go). With -demo-players 3 -teams 112 and the fog on.
var markScenes = []scene{
	// The six deposits nearest the middle: the player's, an ally's, one of an enemy that is in sight, and
	// three of an enemy that were seen and have gone dark. One more is taken where nobody looks.
	{"metal-marks", func(s *stage) {
		td, _ := s.w.Terrain(1)
		dist := func(c int32, d mathx.Vec3) float64 { return td.Cells[c].AngleTo(d) * td.Radius }
		near := func(c int32) (n int) {
			for _, o := range td.MetalSpots {
				if dist(o, td.Cells[c]) < 330 {
					n++
				}
			}
			return n
		}
		at := td.Cells[slices.MaxFunc(td.MetalSpots, func(a, b int32) int { return cmp.Compare(near(a), near(b)) })]
		s.r = s.r.ProjectOnPlane(at).Norm()
		s.up, s.f = at, s.r.Cross(at)
		x := func(c int32) float64 { return td.Cells[c].Dot(s.r) * td.Radius }
		spots := slices.SortedFunc(slices.Values(td.MetalSpots), func(a, b int32) int { return cmp.Compare(dist(a, at), dist(b, at)) })[:7]
		hidden := spots[6]
		spots = spots[:6]
		slices.SortFunc(spots, func(a, b int32) int { return cmp.Compare(x(a), x(b)) })
		put := func(def protocol.DefID, c int32, owner protocol.PlayerID) protocol.EntityID {
			d := td.Cells[c]
			k := s.w.Bodies[0].Radius / d.Dot(s.up) // as s.dir has it
			return s.put(def, owner, d.Dot(s.r)*k, d.Dot(s.f)*k, 0, 0)
		}
		for i, owner := range []protocol.PlayerID{s.me, 2, 3, 3, 3, 3} {
			put(defs.MetalExtractor, spots[i], owner)
		}
		var eyes []protocol.EntityID
		for _, c := range spots[3:] {
			eyes = append(eyes, put(defs.BotRaider, c, s.me))
		}
		s.play(1)
		for _, id := range eyes {
			if id != 0 {
				s.w.Remove(id)
			}
		}
		put(defs.MetalExtractor, hidden, 3)
		s.play(1)
		stageView = &at
	}},
}
