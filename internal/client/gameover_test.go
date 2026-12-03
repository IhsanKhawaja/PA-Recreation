package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestGameOverBanner(t *testing.T) {
	players := func(p1, p2 bool) []protocol.PlayerState {
		return []protocol.PlayerState{{ID: 1, Alive: p1}, {ID: 2, Alive: p2}}
	}
	cases := []struct {
		name string
		s    protocol.Snapshot
		want string // "" = no overlay
	}{
		{"playing", protocol.Snapshot{Players: players(true, true)}, ""},
		{"victory", protocol.Snapshot{Players: players(true, false), GameOver: true, Winner: 1}, "VICTORY"},
		{"defeat", protocol.Snapshot{Players: players(false, true), GameOver: true, Winner: 2}, "DEFEAT"},
		{"draw", protocol.Snapshot{Players: players(false, false), GameOver: true}, "DRAW"},
		{"eliminated, others fight on", protocol.Snapshot{Players: append(players(false, true), protocol.PlayerState{ID: 3, Alive: true})}, "DEFEAT"},
	}
	for _, c := range cases {
		b, ok := gameOverFor(c.s, localPlayer)
		if got := b.title; ok != (c.want != "") || got != c.want {
			t.Errorf("%s: got %q (ok %v), want %q", c.name, got, ok, c.want)
		}
	}
	// The same victory snapshot is a defeat for the other player.
	if b, _ := gameOverFor(cases[1].s, 2); b.title != "DEFEAT" {
		t.Errorf("player 2 on player 1's victory: %q, want DEFEAT", b.title)
	}
}
