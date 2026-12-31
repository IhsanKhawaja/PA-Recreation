package client

import (
	"errors"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Teams (NET-3): who plays together. In the setup screen and the lobby a button
// beside every player says which team they are on; in the match allies are
// nobody to attack.

// playerTeams are everybody's teams in the match, by player, 0 = none.
var playerTeams [MaxSlots + 1]uint8

// learnTeams takes them from a snapshot.
func learnTeams(s *protocol.Snapshot) {
	playerTeams = [MaxSlots + 1]uint8{}
	for _, p := range s.Players {
		if int(p.ID) < len(playerTeams) {
			playerTeams[p.ID] = p.Team
		}
	}
}

// allied reports whether a and b are one player or on one team.
func allied(a, b protocol.PlayerID) bool {
	if a == b {
		return true
	}
	return int(a) < len(playerTeams) && int(b) < len(playerTeams) && playerTeams[a] != 0 && playerTeams[a] == playerTeams[b]
}

// hostile reports whether owner is somebody player fights. What belongs to
// nobody is no enemy.
func hostile(owner, player protocol.PlayerID) bool { return owner != 0 && !allied(owner, player) }

// maxTeams is how many teams there are to be on.
const maxTeams = 8

// teamLabels are the team button's words, by team.
var teamLabels = [maxTeams + 1]string{"No team", "Team 1", "Team 2", "Team 3", "Team 4", "Team 5", "Team 6", "Team 7", "Team 8"}

// nextTeam puts slot i on the next team.
func (st *GameSetup) nextTeam(i int) { st.Teams[i] = (st.Teams[i] + 1) % (maxTeams + 1) }

var errOneTeam = errors.New("everybody is on one team, so there is nobody to fight")

// teamsOf are the teams of the players in the slots that filled says are
// taken, in the order of their IDs (nil when nobody is on one), or an error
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
	if !enemies {
		return nil, errOneTeam
	}
	if slices.Max(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// PlayerTeams are the teams of the setup screen's players, in the order of
// their IDs.
func (st GameSetup) PlayerTeams() ([]uint8, error) {
	return st.teamsOf(func(i int) bool { return st.Slots[i] != SlotEmpty })
}
