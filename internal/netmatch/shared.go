package netmatch

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Shared armies (netplay/shared.go, sim/shared.go): the turns have the orders of people, and
// the world those of armies. All that is different between the two is here.
//
//   - An order goes to the army, so anybody in it commands everything it has.
//   - Whoever leaves takes nothing along, unless they were the last: then the army gives up.
//   - In the landing phase everybody chooses for their own commander. One who leaves
//     then takes the spot that was offered, so that nobody has to wait for them.

// commanders is sim.Config.Commanders: one for each of the people in an army. nil = nobody shares one.
func commanders(ps []netplay.Player) []uint8 {
	if !slices.ContainsFunc(ps, func(p netplay.Player) bool { return p.Army != 0 }) {
		return nil
	}
	out := make([]uint8, len(netplay.Armies(ps)))
	for _, p := range ps {
		out[p.Army-1]++
	}
	return out
}

// orders is turn for the world. turn stays as it is: it is kept for saved matches.
func (g *Game) orders(turn []protocol.Command) []protocol.Command {
	if !g.shares {
		return turn
	}
	out := make([]protocol.Command, 0, len(turn))
	for _, c := range turn {
		who := c.Player
		c.Player = netplay.ArmyOf(g.people, who)
		switch c.Kind {
		case protocol.CmdLand:
			c.Target = protocol.EntityID(netplay.SeatOf(g.people, who))
		case protocol.CmdSurrender:
			if g.left |= 1 << who; g.staying(c.Player) != 0 {
				out = append(out, g.landsAnyhow(c.Player, netplay.SeatOf(g.people, who))...)
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

// staying is the people of army who haven't left, a bit for each.
func (g *Game) staying(army protocol.PlayerID) (out uint64) {
	for _, p := range g.people {
		if netplay.ArmyOf(g.people, p.ID) == army && g.left&(1<<p.ID) == 0 {
			out |= 1 << p.ID
		}
	}
	return out
}

// landsAnyhow is the choice of the commander in that seat, whose player is gone: what was offered, if
// they haven't chosen.
func (g *Game) landsAnyhow(army protocol.PlayerID, seat int) []protocol.Command {
	first := -1
	l := g.World.Snapshot().Landing
	for i, z := range l.Zones {
		if z.Player != army || z.Seat != seat {
			continue
		}
		if z.Chosen {
			return nil
		}
		if first < 0 {
			first = i
		}
	}
	if first < 0 {
		return nil
	}
	z := l.Zones[first]
	return []protocol.Command{{Player: army, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot, Target: protocol.EntityID(seat)}}
}

// bits is the people who play army, a bit for each.
func (g *Game) bits(army protocol.PlayerID) (out uint16) {
	for _, p := range g.people {
		if netplay.ArmyOf(g.people, p.ID) == army {
			out |= 1 << p.ID
		}
	}
	return out
}

// alone is the one who still plays army, if there is no more than one.
func (g *Game) alone(army protocol.PlayerID) uint16 {
	if on := g.staying(army); on&(on-1) == 0 {
		return uint16(on)
	}
	return 0
}
