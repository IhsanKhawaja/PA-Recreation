package netplay

import (
	"errors"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Shared armies: people of one team who play one army together, as in the lobby of Titans.
// Here nothing changes: everybody has a number of their own (Player.ID), which their orders
// carry and by which they leave and come back. Player.Army says whose army that is, and
// whoever plays the turns gives the orders to that one (netmatch).

// armies gives the players their armies: those whose slots have the same number in share, which
// isn't 0, have one together. Nil, or nobody who shares, leaves everything as it is.
func armies(ps []Player, share []uint8) {
	of := func(p *Player) uint8 {
		if p.AI || p.Slot >= len(share) {
			return 0
		}
		return share[p.Slot]
	}
	n, shared := protocol.PlayerID(0), false
	first := map[uint8]protocol.PlayerID{}
	for i := range ps {
		s := of(&ps[i])
		if a := first[s]; s != 0 && a != 0 {
			ps[i].Army, shared = a, true
			continue
		}
		n++
		ps[i].Army, first[s] = n, n
	}
	if !shared {
		for i := range ps {
			ps[i].Army = 0
		}
	}
}

// ArmyOf is the army that the one of ps with this ID plays: the match's own player.
func ArmyOf(ps []Player, id protocol.PlayerID) protocol.PlayerID {
	if i := int(id) - 1; i >= 0 && i < len(ps) && ps[i].Army != 0 {
		return ps[i].Army
	}
	return id
}

// SeatOf is which of the people who share that army it is, from 0 in the order of ps.
func SeatOf(ps []Player, id protocol.PlayerID) (n int) {
	for i := range ps {
		if ps[i].ID < id && ArmyOf(ps, ps[i].ID) == ArmyOf(ps, id) {
			n++
		}
	}
	return n
}

// Armies is the first player of each army, in order.
func Armies(ps []Player) (out []Player) {
	for _, p := range ps {
		if SeatOf(ps, p.ID) == 0 {
			out = append(out, p)
		}
	}
	return out
}

// checkArmies reports whether the armies of ps can be.
func checkArmies(ps []Player) error {
	n := protocol.PlayerID(0)
	for i := range ps {
		switch a := ps[i].Army; {
		case a == 0 && ps[0].Army == 0: // nobody shares one
			n++
		case a == n+1:
			n++
		case a == 0 || a > n:
			return errors.New("armies out of order")
		default:
			for _, o := range ps[:i] {
				if o.Army == a && (o.AI || ps[i].AI) {
					return errors.New("a computer that shares an army")
				}
			}
		}
	}
	if n < 2 {
		return errors.New("a match for nobody")
	}
	return nil
}
