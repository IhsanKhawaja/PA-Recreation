package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Whoever watches other people is on nobody's side: no DEFEAT for them, whoever they look at.
func TestOnlookerSeesWhoWins(t *testing.T) {
	watching, onlooker = true, true
	defer func(me protocol.PlayerID, names map[protocol.PlayerID]string) {
		watching, onlooker, localPlayer, playerNames = false, false, me, names
	}(localPlayer, playerNames)
	playerNames = map[protocol.PlayerID]string{1: "Ann", 2: "Bo", 3: "Lena"}
	s := protocol.Snapshot{Tick: 900, Players: []protocol.PlayerState{{ID: 1}, {ID: 2, Alive: true}, {ID: 3, Alive: true}}}
	for localPlayer = 1; localPlayer <= 3; localPlayer++ {
		if b, ok := gameOverFor(s, localPlayer); ok {
			t.Errorf("looking at %d, who are still at it: %v", localPlayer, b)
		}
		end := s
		end.GameOver, end.Winner = true, 2
		if b, ok := gameOverFor(end, localPlayer); !ok || b.title != "BO WINS" || b.sub != "The match took 0:45" {
			t.Errorf("looking at %d: %v %v", localPlayer, b, ok)
		}
		end.Players = []protocol.PlayerState{{ID: 1, Team: 1}, {ID: 2, Team: 2, Alive: true}}
		if b, _ := gameOverFor(end, localPlayer); b.title != "TEAM 2 WINS" {
			t.Errorf("teams: %v", b)
		}
		end.Winner = 0
		if b, ok := gameOverFor(end, localPlayer); !ok || b.title != "DRAW" {
			t.Errorf("nobody: %v", b)
		}
	}
}
