package client

import (
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Shared armies (sim/shared.go, netplay/shared.go): in the lobby a team of people can play one
// army together, as in Titans. In the match localPlayer is that army. Each of them has a
// commander of their own to begin with, sees the same and commands the same units; what is
// selected is everybody's own. This file is who is who.

var (
	people      []netplay.Player      // of a match with other people, nil in one without
	localPerson protocol.PlayerID = 1 // which of them this player is, by netplay.Player.ID
	localSeat   int                   // and their place in the army: whose commander is theirs
)

// whoIs makes this player the one of people with the ID you, 0 for somebody who watches.
func whoIs(you protocol.PlayerID) {
	localPerson = you
	localPlayer = max(netplay.ArmyOf(people, you), 1)
	localSeat = netplay.SeatOf(people, max(you, 1))
}

// peopleOf is who plays the army of player id.
func peopleOf(id protocol.PlayerID) (out []netplay.Player) {
	for _, p := range people {
		if netplay.ArmyOf(people, p.ID) == id {
			out = append(out, p)
		}
	}
	return out
}

// partners is how many others play the local army.
func partners() int {
	if watching {
		return 0
	}
	return max(len(peopleOf(localPlayer))-1, 0)
}

// armyName is what to call an army after the people who play it.
func armyName(ps []netplay.Player) string {
	var names []string
	for _, p := range ps {
		names = append(names, p.Name)
	}
	if len(names) > 3 {
		names = append(names[:2], fmt.Sprintf("%d others", len(names)-2))
	}
	return listed(names)
}

// personName is who a landing zone or a commander in seat of player id's army is for.
func personName(id protocol.PlayerID, seat int) string {
	if ps := peopleOf(id); len(ps) > 1 && seat < len(ps) {
		return ps[seat].Name
	}
	return playerName(id)
}

// seatOf is whose commander id is in s, if it is one of a shared army's that the reader may know of.
func seatOf(s *protocol.Snapshot, owner protocol.PlayerID, id protocol.EntityID) (seat int, ok bool) {
	for _, p := range s.Players {
		if p.ID == owner {
			for i, c := range p.Commanders {
				if c == id && id != 0 {
					return i, true
				}
			}
		}
	}
	return 0, false
}

// whoseCommander is "Bo's commander" for one of a shared army's, or else "Commander".
func whoseCommander(s *protocol.Snapshot, u *protocol.UnitState) string {
	if seat, ok := seatOf(s, u.Owner, u.ID); ok {
		if u.Owner == localPlayer && seat == localSeat {
			return "Your commander"
		}
		return personName(u.Owner, seat) + "'s commander"
	}
	return "Commander"
}

// kingsLeft is how many commanders p still has, 0 if that isn't known or it has only one to lose.
func kingsLeft(p *protocol.PlayerState) (n int) {
	for _, id := range p.Commanders {
		if id != 0 {
			n++
		}
	}
	return n
}

// kingFell raises that the local army has lost one of its commanders and plays on.
func kingFell(prev, curr *protocol.Snapshot, me protocol.PlayerID, raise func(alertKind, string, protocol.UnitState)) {
	p, ok := findPlayer(*curr, me)
	was, _ := findPlayer(*prev, me)
	if !ok || !p.Alive || len(was.Commanders) != len(p.Commanders) {
		return
	}
	for seat, id := range was.Commanders {
		if id == 0 || p.Commanders[seat] != 0 {
			continue
		}
		u := unitWith(prev.Units, id)
		if u == nil {
			u = &protocol.UnitState{ID: id, Owner: me}
		}
		raise(alertOwnCommander, whoseCommander(prev, u)+" was destroyed", *u)
	}
}

// ---------------------------------------------------------------- the lobby

// shares reports whether team t has one army together.
func (st *GameSetup) shares(t int) bool { return t > 0 && t < 64 && st.Shared&(1<<t) != 0 }

// canShare reports whether team t can: computers have armies of their own, as in Titans.
func (st *GameSetup) canShare(s *seats, t int) bool {
	for _, i := range st.members(s, t) {
		if s[i] == seatComputer || s[i] == seatYou {
			return false
		}
	}
	return true
}

// share switches it, and gives everybody in the team the same income: an army has one.
func (st *GameSetup) share(s *seats, t int) {
	if st.Shared ^= 1 << t; st.shares(t) {
		st.sameRate(s, t, -1)
	}
}

// sameRate gives the people of team t, if they share an army, the income of slot i, or of the first
// of them.
func (st *GameSetup) sameRate(s *seats, t, i int) {
	in := st.members(s, t)
	if !st.shares(t) || len(in) == 0 {
		return
	}
	if i < 0 {
		i = in[0]
	}
	for _, j := range in {
		st.Rates[j] = st.Rates[i]
	}
}

// partnersIn is how many of the people in l have an army together with one before them.
func (st *GameSetup) partnersIn(l *netplay.Lobby) (n int) {
	var had uint64
	for i, s := range l.Slots {
		if t := int(st.Teams[i]); s.Kind == netplay.SlotPlayer && st.shares(t) {
			if had&(1<<t) != 0 {
				n++
			}
			had |= 1 << t
		}
	}
	return n
}

// sharing is netplay's Host.StartShared's: by slot, the team of those who share an army.
func (st *GameSetup) sharing() (out []uint8) {
	for _, t := range st.Teams {
		if !st.shares(int(t)) {
			t = 0
		}
		out = append(out, t)
	}
	return out
}
