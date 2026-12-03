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

func TestSpectatorMode(t *testing.T) {
	playing := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}}
	over := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2}}, GameOver: true, Winner: 1}
	if spectating(playing, localPlayer) {
		t.Error("spectating while the game is on")
	}
	if !spectating(over, localPlayer) {
		t.Error("not spectating after game over (even as the winner)")
	}

	cases := []struct {
		key        rune
		canRestart bool
		want       spectatorAction
	}{
		{keyEsc, true, specQuit},
		{keyEsc, false, specQuit},
		{keyEnter, true, specRestart},
		{keyEnter, false, specNone},
		{'r', true, specNone}, // letters stay reserved for hotkeys
		{'s', true, specNone},
	}
	for _, c := range cases {
		if got := spectatorKey(c.key, c.canRestart); got != c.want {
			t.Errorf("key %q canRestart %v: %v, want %v", c.key, c.canRestart, got, c.want)
		}
	}
	if gameOverHint(true) == gameOverHint(false) {
		t.Error("the hint should mention restart only when it is available")
	}
}

func TestEnterSpectatorDropsOrders(t *testing.T) {
	in := inputState{
		sel: selection{1, 2}, dragging: true, attackMode: true,
		menuOpen: true, placing: "mex", placeShown: true,
		roles:     roles{builders: []protocol.EntityID{1}, factories: []protocol.EntityID{2}},
		buildRows: []screenRect{{}}, factoryRows: []screenRect{{}},
	}
	in.enterSpectator()
	if len(in.sel) != 0 || in.dragging || in.attackMode || in.menuOpen || in.placing != "" || in.placeShown ||
		len(in.roles.builders) != 0 || len(in.roles.factories) != 0 || len(in.buildRows) != 0 || len(in.factoryRows) != 0 {
		t.Errorf("spectator state still holds orders or menus: %+v", in)
	}
}
