package main

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Somebody who is out sees the whole map only once no ally plays on.
func TestSideAlive(t *testing.T) {
	s := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Team: 1}, {ID: 2, Team: 1, Alive: true}, {ID: 3}, {ID: 4, Alive: true}}}
	for id, want := range []bool{0: false, 1: true, 2: true, 3: false, 4: true} {
		if got := sideAlive(s, protocol.PlayerID(id)); got != want {
			t.Errorf("player %d: %v", id, got)
		}
	}
	s.Players[1].Alive = false
	if sideAlive(s, 1) {
		t.Error("the whole team is out")
	}
}
