package client

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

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

func TestGameOverKills(t *testing.T) {
	s := protocol.Snapshot{
		GameOver: true, Winner: 2,
		Players: []protocol.PlayerState{{ID: 1, Kills: 29}, {ID: 2, Alive: true, Kills: 1}, {ID: 3}},
	}
	got := gameOverKills(s)
	want := []killEntry{
		{"Player 1: 29 kills", teamColors[1]},
		{"Player 2: 1 kill", teamColors[2]},
		{"Player 3: 0 kills", teamColors[3]},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if n := len(gameOverKills(protocol.Snapshot{})); n != 0 {
		t.Errorf("no players: %d entries, want 0", n)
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

	keys := DefaultActionMap()
	cases := []struct {
		key        int32
		canRestart bool
		want       spectatorAction
	}{
		{rl.KeyEscape, true, specNone}, // Esc opens the pause menu instead of quitting (U1)
		{rl.KeyEnter, true, specRestart},
		{rl.KeyEnter, false, specNone},
		{rl.KeyR, true, specNone}, // letters stay reserved for hotkeys
		{rl.KeyS, true, specNone},
	}
	for _, c := range cases {
		if got := spectatorKey(keys.ActionsFor(c.key), c.canRestart); got != c.want {
			t.Errorf("key %s canRestart %v: %v, want %v", keyName(c.key), c.canRestart, got, c.want)
		}
	}
	// Restart follows a rebind of Confirm.
	_ = keys.Rebind(ActConfirm, rl.KeyF9)
	if spectatorKey(keys.ActionsFor(rl.KeyF9), true) != specRestart || spectatorKey(keys.ActionsFor(rl.KeyEnter), true) != specNone {
		t.Error("restart does not follow the Confirm binding")
	}
	if gameOverHint(true, true, keys) == gameOverHint(false, true, keys) {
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

// With more than two players the texts don't speak of one enemy.
func TestGameOverTextManyPlayers(t *testing.T) {
	s := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2}, {ID: 3}}, GameOver: true, Winner: 1}
	if b, _ := gameOverFor(s, 1); b.sub != "Every enemy commander was destroyed" {
		t.Errorf("victory over two: %q", b.sub)
	}
	s.Tick = 35*1200 + 31*20
	if b, _ := gameOverFor(s, 1); b.sub != "Every enemy commander was destroyed after 35:31" {
		t.Errorf("with a clock: %q", b.sub)
	}
	s.Winner, s.Tick = 0, 0
	if b, _ := gameOverFor(s, 1); b.sub != "No commander survived" {
		t.Errorf("draw of three: %q", b.sub)
	}
}

// Beating somebody who left reads differently from destroying their commander.
func TestVictoryOverSomebodyWhoLeft(t *testing.T) {
	a := &App{net: &session{left: "Bo"}, overAt: 206 * 60}
	a.curr = protocol.Snapshot{Tick: 20000, GameOver: true, Winner: localPlayer, Players: []protocol.PlayerState{{ID: localPlayer, Alive: true}, {ID: 2}}}
	if b, ok := a.verdict(); !ok || b.sub != "Bo left the match after "+clockText(a.overAt) {
		t.Errorf("%v %q", ok, b.sub)
	}
	a.net = nil
	if b, _ := a.verdict(); !strings.HasPrefix(b.sub, "The enemy commander was destroyed") {
		t.Errorf("%q", b.sub)
	}
}

// Every end says how long the match took, and who is out before it how long they were in.
func TestGameOverSaysHowLong(t *testing.T) {
	state := func(over bool, winner protocol.PlayerID, alive ...bool) protocol.Snapshot {
		s := protocol.Snapshot{Tick: 90000, GameOver: over, Winner: winner}
		for i, on := range alive {
			s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Alive: on})
		}
		return s
	}
	for _, c := range []struct {
		s    protocol.Snapshot
		want string
	}{
		{state(true, 2, false, true), "Your commander was destroyed - player 2 wins after 12:05"},
		{state(true, 3, false, false, true), "Your commander was destroyed - player 3 wins after 12:05"},
		{state(true, 1, true, false), "The enemy commander was destroyed after 12:05"},
		{state(true, 0, false, false), "Both commanders were destroyed after 12:05"},
		{state(false, 0, false, true, true), "Your commander was destroyed after 10:00"},
	} {
		a := &App{curr: c.s, overAt: 14500, outAt: 12000}
		if b, ok := a.verdict(); !ok || b.sub != c.want {
			t.Errorf("%q, want %q", b.sub, c.want)
		}
	}
	a := &App{curr: state(false, 0, false, true, true)} // out at 75:00, over a second later
	a.noteOver(0.05)
	a.curr = state(true, 2, false, true, false)
	a.curr.Tick += 20
	a.noteOver(0.05)
	if a.outAt != 90000 || a.overAt != 90020 {
		t.Errorf("out at %d, over at %d", a.outAt, a.overAt)
	}
}

// The kills of eight players fit in the panel, and so does who of a large team is left.
func TestGameOverWithEight(t *testing.T) {
	for players, want := range map[int]int{0: 1, 2: 1, 4: 1, 5: 2, 8: 2} {
		if got := killRows(players); got != want {
			t.Errorf("%d players' kills take %d rows, want %d", players, got, want)
		}
	}
	defer learnTeams(&protocol.Snapshot{})
	s := protocol.Snapshot{}
	for i := range 8 {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: uint8(1 + i/4), Alive: i > 0})
	}
	learnTeams(&s)
	if got, want := fightOn(s, 1), "3 allies fight on: if they win, so do you"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
