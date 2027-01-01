package sim

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Teams (NET-3). Players of a team (Config.Teams) don't shoot at each other,
// their shots fly through each other's units, and they share what they see and
// what their radars find. Each keeps their own units, metal and energy, and
// loses with their own commander, or with the first of the team's (sudden death,
// rules.go). The match is over when everybody who is left
// is on one team, or alone. Deaths with a bang and nukes hurt everybody, as
// they hurt their own side.

// team is p's team, 0 = none.
func (w *World) team(p protocol.PlayerID) uint8 {
	if i := int(p) - 1; i >= 0 && i < len(w.Players) {
		return w.Players[i].Team
	}
	return 0
}

// allied reports whether a and b are one player, on one team, or have an alliance.
func (w *World) allied(a, b protocol.PlayerID) bool {
	if a == b {
		return true
	}
	t := w.team(a)
	return t != 0 && t == w.team(b) || w.pact(a, b)
}

// lead is the first player of p's team, or p.
func (w *World) lead(p protocol.PlayerID) protocol.PlayerID {
	for i := range w.Players {
		if q := w.Players[i].ID; q < p && w.team(p) != 0 && w.team(p) == w.team(q) { // alliances are looked after one by one
			return q
		}
	}
	return p
}

// foe reports whether t belongs to somebody u fights.
func (u *Unit) foe(t *Unit) bool {
	return t.Owner != u.Owner && (u.team == 0 || u.team != t.team) && u.pacts&(1<<t.Owner) == 0
}

// decided is the survivor when everybody alive is on one side (0 when nobody
// is), and whether that is so.
func (w *World) decided() (survivor protocol.PlayerID, over bool) { return w.decidedWithout(0) }

// OneSide reports whether the match would be over if player without were gone.
func (w *World) OneSide(without protocol.PlayerID) bool {
	_, over := w.decidedWithout(without)
	return over
}

func (w *World) decidedWithout(without protocol.PlayerID) (survivor protocol.PlayerID, over bool) {
	for i := range w.Players {
		p := &w.Players[i]
		if !p.Alive || p.ID == without {
			continue
		}
		for j := range i { // each with each: two enemies can have the same ally
			if q := &w.Players[j]; q.Alive && q.ID != without && !w.allied(q.ID, p.ID) {
				return 0, false
			}
		}
		if survivor == 0 {
			survivor = p.ID
		}
	}
	return survivor, true
}

// checkTeams is teams for n players, or none at all when nobody would have an
// enemy.
func checkTeams(teams []uint8, n int) []uint8 {
	if len(teams) < n {
		return nil
	}
	if teams = slices.Clone(teams[:n]); teams[0] != 0 && !slices.ContainsFunc(teams, func(t uint8) bool { return t != teams[0] }) {
		return nil
	}
	return teams
}

// ParseTeams reads teams as the tools take them: a digit for each player, or numbers with commas between them, or
// 4x8 for four teams of eight, one after the other.
func ParseTeams(s string) ([]uint8, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	if a, b, ok := strings.Cut(s, "x"); ok {
		teams, err := strconv.Atoi(a)
		each, err2 := strconv.Atoi(b)
		if err != nil || err2 != nil || teams < 1 || each < 1 || teams*each > MaxPlayers {
			return nil, fmt.Errorf("%s: want so many teams of so many players, like 4x8", s)
		}
		parts = nil
		for t := range teams {
			for range each {
				parts = append(parts, strconv.Itoa(t+1))
			}
		}
	} else if len(parts) == 1 {
		parts = strings.Split(s, "")
	}
	var out []uint8
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > MaxPlayers {
			return nil, fmt.Errorf("%s: want a number from 0 to %d for each player", s, MaxPlayers)
		}
		out = append(out, uint8(n))
	}
	return out, nil
}
