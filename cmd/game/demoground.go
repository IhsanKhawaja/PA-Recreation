package main

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Scenes that show how units stand on uneven ground and how they turn.
var groundScenes = []scene{
	// Tanks and a Behemoth over the steepest ground they can take.
	{"ledges", func(s *stage) {
		ids := []protocol.EntityID{
			s.put(defs.VehicleTank, s.me, -14, 2, 80, 2), s.put(defs.VehicleTank, s.me, -30, 9, 80, 9), s.put(defs.VehicleTank, s.me, -44, -2, 80, -2),
			s.put(defs.VehicleAssault, s.me, -62, 4, 80, 4), s.put(defs.VehicleScout, s.me, -4, 12, 80, 12)}
		s.order(protocol.CmdMove, s.me, 50, 0, ids...)
		s.look(4, 20, -66, 2, 0)
	}},
	// The same along the foot of a cliff.
	{"wall", func(s *stage) {
		ids := []protocol.EntityID{s.put(defs.VehicleTank, s.me, -20, 4, 80, 4), s.put(defs.VehicleTank, s.me, -34, 8, 80, 8), s.put(defs.VehicleAssault, s.me, -42, -5, 80, -5)}
		s.order(protocol.CmdMove, s.me, 40, 0, ids...)
		s.look(4, 22, -62, 0, 4)
	}},
	// Tanks sent one way and then the other.
	{"turning", func(s *stage) {
		a, b, c := s.put(defs.VehicleTank, s.me, -22, 0, 80, 0), s.put(defs.VehicleAssault, s.me, -24, 16, 80, 16), s.put(defs.VehicleInferno, s.me, -22, -13, 80, -13)
		s.order(protocol.CmdMove, s.me, -10, 0, a)
		s.order(protocol.CmdMove, s.me, -13, 18, b)
		s.order(protocol.CmdMove, s.me, -8, -14, c)
		queue := func(x, z float64, id protocol.EntityID) {
			s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdMove, Units: []protocol.EntityID{id}, Body: 1, Pos: s.dir(x, z).Scale(s.w.Bodies[0].Radius), Append: true}})
		}
		queue(-16, 2, a)
		queue(-20, 16, b)
		queue(-18, -16, c)
		queue(8, -4, a)
		queue(4, 20, b)
		queue(10, -10, c)
		s.look(-8, 20, -56, -7, 0)
	}},
	// Bots of every size up a slope.
	{"climb", func(s *stage) {
		var ids []protocol.EntityID
		for i, d := range []protocol.DefID{defs.BotRaider, defs.BotHeavy, defs.BotAssault, defs.BotSniper, defs.BotTesla} {
			ids = append(ids, s.put(d, s.me, -24-float64(i%2)*8, float64(i)*7-14, 80, float64(i)*7-14))
		}
		ids = append(ids, s.put(defs.Commander, s.me, -44, 4, 80, 4))
		s.order(protocol.CmdMove, s.me, 50, 0, ids...)
		s.look(0, 14, -48, 0, 0)
	}},
	// One bot close by: its feet and the ground.
	{"boots", func(s *stage) {
		a, b := s.put(defs.BotAssault, s.me, -16, 0, 80, 0), s.put(defs.BotHeavy, s.me, -26, 8, 80, 8)
		s.order(protocol.CmdMove, s.me, 22, 0, a)
		s.order(protocol.CmdMove, s.me, 14, 9, b)
		s.look(0, 7, -23, 0, 1)
	}},
	// The Colossus up the same ground.
	{"spider", func(s *stage) {
		s.order(protocol.CmdMove, s.me, 90, 6, s.put(defs.BotTitan, s.me, -40, 6, 80, 6))
		s.look(10, 26, -140, 10, 0)
	}},
}

// uneven is the steepest ground land units can take, with the way up it to one
// side (x), or a way for them that runs along the highest cliff, with the cliff behind.
func uneven(w *sim.World, td protocol.TerrainData, wall bool) (at, toward mathx.Vec3) {
	open := func(c int32) bool { return c >= 0 && !td.Water[c] && (td.Cliff == nil || !td.Cliff[c]) }
	best := 0.0
	for c := range int32(len(td.Cells)) {
		if !open(c) || slices.ContainsFunc(w.Units, func(u *sim.Unit) bool { return u.Pos.Norm().Dot(td.Cells[c]) > math.Cos(90/td.Radius) }) {
			continue // or where someone starts
		}
		var up mathx.Vec3
		free, wet, rise, drop := 0, false, 0.0, 0.0
		for _, n := range td.Neighbors[c] {
			if n < 0 {
				continue
			}
			h := td.Heights[n] - td.Heights[c]
			if open(n) == !wall { // the slope counts, or the cliff
				up = up.Add(td.Cells[n].Sub(td.Cells[c]).Norm().Scale(h))
				rise, drop = max(rise, h), min(drop, h)
			}
			if open(n) {
				free++
			}
			wet = wet || td.Water[n]
		}
		up = up.ProjectOnPlane(td.Cells[c]).Norm()
		if wet || up == (mathx.Vec3{}) || wall && (free < 3 || free > 5) || !wall && free < 6 {
			continue
		}
		along := up
		if wall {
			along = td.Cells[c].Cross(up).Norm()
		}
		// Open ground to come from and to go to.
		way := true
		for k := -4; k <= 4 && way; k++ {
			p, near := td.Cells[c].Add(along.Scale(float64(k)*10/td.Radius)).Norm(), int32(-1)
			for m := range td.Cells {
				if near < 0 || td.Cells[m].Dot(p) > td.Cells[near].Dot(p) {
					near = int32(m)
				}
			}
			way = open(near)
		}
		if score := rise - drop; way && score > best {
			best, at, toward = score, td.Cells[c], up
			if !wall {
				toward = td.Cells[c].Cross(up).Norm()
			}
		}
	}
	return at, toward
}
