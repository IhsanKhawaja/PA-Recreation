package client

import (
	"errors"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Teams (NET-3): who plays together. The setup screen and the lobby have a card for each
// (teamcards.go); in the match allies are nobody to attack.

// playerTeams are everybody's teams in the match, by player, 0 = none.
var playerTeams [MaxSlots + 1]uint8

// playerPacts are the alliances that the reader knows of, by player, a bit for each ally (pacts.go).
var playerPacts [MaxSlots + 1]uint64

// learnTeams takes them from a snapshot.
func learnTeams(s *protocol.Snapshot) {
	playerTeams, playerPacts = [MaxSlots + 1]uint8{}, [MaxSlots + 1]uint64{}
	for _, p := range s.Players {
		if int(p.ID) < len(playerTeams) {
			playerTeams[p.ID] = p.Team
			for q := range playerPacts {
				if p.Allies&(1<<q) != 0 { // the other one's snapshot says nothing of it
					playerPacts[p.ID] |= 1 << q
					playerPacts[q] |= 1 << p.ID
				}
			}
		}
	}
}

// allied reports whether a and b are one player, on one team, or have an alliance.
func allied(a, b protocol.PlayerID) bool {
	if a == b {
		return true
	}
	return int(a) < len(playerTeams) && int(b) < len(playerTeams) && (playerTeams[a] != 0 && playerTeams[a] == playerTeams[b] || playerPacts[a]&(1<<b) != 0)
}

// hostile reports whether owner is somebody player fights. What belongs to
// nobody is no enemy.
func hostile(owner, player protocol.PlayerID) bool { return owner != 0 && !allied(owner, player) }

// maxTeams is how many teams there are to be on.
const maxTeams = 8

// teamLabels are the team button's words, by team.
var teamLabels = [maxTeams + 1]string{"No team", "Team 1", "Team 2", "Team 3", "Team 4", "Team 5", "Team 6", "Team 7", "Team 8"}

var errOneTeam = errors.New("everybody is on one team, so there is nobody to fight")

var errNobody = errors.New("there is nobody to play against: add a player")

// teamsOf are the teams of the players in the slots that filled says are
// taken, in the order of their IDs (nil when everybody is alone), or an error
// when nobody has an enemy.
func (st GameSetup) teamsOf(filled func(i int) bool) ([]uint8, error) {
	var out []uint8
	enemies := false
	for i := range st.Teams {
		if !filled(i) {
			continue
		}
		out = append(out, st.Teams[i])
		enemies = enemies || out[0] == 0 || st.Teams[i] != out[0]
	}
	switch {
	case len(out) < 2:
		return nil, errNobody
	case !enemies:
		return nil, errOneTeam
	}
	return Together(out), nil
}

// Together is teams, by player, or nil when nobody shares one: then nobody is on a team.
func Together(teams []uint8) []uint8 {
	for i, t := range teams {
		if t != 0 && slices.Contains(teams[:i], t) {
			return teams
		}
	}
	return nil
}

// PlayerTeams are the teams of the setup screen's players, in the order of
// their IDs.
func (st GameSetup) PlayerTeams() ([]uint8, error) {
	return st.teamsOf(func(i int) bool { return st.Slots[i] != SlotEmpty })
}
