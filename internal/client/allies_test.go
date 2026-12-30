package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// teamSnap is a match of players 1 and 2 against 3 and 4.
func teamSnap(t *testing.T, tick uint64, alive [4]bool, us ...protocol.UnitState) protocol.Snapshot {
	t.Helper()
	s := snap(tick, us...)
	s.Bodies = []protocol.BodyState{{ID: 1, Radius: 1000}}
	for i, ok := range alive {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: uint8(1 + i/2), Alive: ok})
	}
	learnTeams(&s)
	t.Cleanup(func() { learnTeams(&protocol.Snapshot{}) })
	return s
}

func texts(as []alert) (out []string) {
	for _, a := range as {
		out = append(out, a.Text)
	}
	return out
}

func TestAlliesInTheWarnings(t *testing.T) {
	all := [4]bool{true, true, true, true}
	cat := map[protocol.DefID]protocol.DefInfo{
		"tank":       {Name: "Tank", Kind: protocol.DefUnit, WeaponRange: 50},
		"plant":      {Name: "Plant", Kind: protocol.DefStructure},
		commanderDef: {Name: "Commander", Kind: protocol.DefUnit, WeaponRange: 50},
	}
	here := func(u protocol.UnitState, x float64) protocol.UnitState {
		u.Body, u.Pos = 1, mathx.V3(x, 1000, 0).Norm().Scale(1000)
		return u
	}
	var tr alertTracker
	want := func(got []alert, text ...string) {
		t.Helper()
		if g := texts(got); strings.Join(g, "|") != strings.Join(text, "|") {
			t.Errorf("got %q, want %q", g, text)
		}
	}
	// Their tanks are theirs to worry about, their base is news, and not twice.
	a := teamSnap(t, 2, all, au(1, 2, "tank", 100), au(2, 2, "plant", 100), au(3, 2, commanderDef, 100))
	b := teamSnap(t, 3, all, au(1, 2, "tank", 50), au(2, 2, "plant", 50), au(3, 2, commanderDef, 80))
	want(tr.note(a, b, 1, cat), "Your ally's base under attack")
	c := teamSnap(t, 4, all, au(1, 2, "tank", 40), au(2, 2, "plant", 40), au(3, 2, commanderDef, 55))
	want(tr.note(b, c, 1, cat), "Your ally's commander at 55% under attack")
	for _, x := range texts(new(alertTracker).note(a, b, 3, cat)) {
		if strings.Contains(x, "under attack") {
			t.Errorf("an enemy hears %q", x)
		}
	}

	// Eight tanks beside an enemy's building are an attack, seven or far away are not.
	tr = alertTracker{seenDefs: map[protocol.DefID]bool{"plant": true}}
	army := func(tick uint64, n int, x float64) protocol.Snapshot {
		us := []protocol.UnitState{here(au(1, 4, "plant", 100), 0)}
		for i := range n {
			us = append(us, here(au(protocol.EntityID(10+i), 2, "tank", 100), x+float64(i)))
		}
		return teamSnap(t, tick, all, us...)
	}
	want(tr.note(army(20, 7, 50), army(21, 7, 50), 1, cat))
	want(tr.note(army(40, 9, 600), army(41, 9, 600), 1, cat))
	want(tr.note(army(60, 9, 50), army(61, 9, 50), 1, cat), "Attacks Player 4: Your ally")
	want(tr.note(army(80, 12, 50), army(81, 12, 50), 1, cat))

	// Who is out is said while the match goes on.
	tr = alertTracker{}
	before := teamSnap(t, 100, all, here(au(5, 4, commanderDef, 5), 10))
	tr.cmdrShown = true
	want(tr.note(before, teamSnap(t, 101, [4]bool{true, true, true, false}), 1, cat), "Out of the match: Player 4")
	want(tr.note(before, teamSnap(t, 102, [4]bool{true, false, true, true}), 1, cat), "Out of the match: Your ally")
	over := teamSnap(t, 103, [4]bool{true, true, false, false})
	over.GameOver, over.Winner = true, 1
	want(tr.note(before, over, 1, cat))
}

func TestWhoseSide(t *testing.T) {
	s := teamSnap(t, 1, [4]bool{true, true, true, true})
	for id, want := range map[protocol.PlayerID]string{1: "Player 1", 2: "Player 2, ally", 3: "Player 3, enemy"} {
		if got := sideName(&s, id); got != want {
			t.Errorf("player %d is %q, want %q", id, got, want)
		}
	}
	two := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}}
	learnTeams(&two)
	if got := sideName(&two, 2); got != "Player 2" {
		t.Errorf("in a duel the other is %q", got)
	}
}

// Who is out while an ally plays on has not lost yet, and can watch.
func TestOutWithAnAlly(t *testing.T) {
	a := markApp()
	a.curr = teamSnap(t, 500, [4]bool{false, true, true, true})
	if b, ok := gameOverFor(a.curr, 1); !ok || b.title != "YOU ARE OUT" || !strings.Contains(b.sub, "Player 2 fights on") {
		t.Errorf("%+v", b)
	}
	for range 100 {
		a.noteOver(0.1)
	}
	if !a.overShown() {
		t.Error("10 s later the panel is gone")
	}
	for range 100 {
		a.noteOver(0.1)
	}
	if a.overShown() {
		t.Error("20 s later the panel still hides the match")
	}
	a.curr = teamSnap(t, 900, [4]bool{false, true, false, false})
	a.curr.GameOver, a.curr.Winner = true, 2
	if a.noteOver(0.1); a.overShown() {
		t.Error("the end can't be seen")
	}
	for range 50 {
		a.noteOver(0.1)
	}
	if b, _ := gameOverFor(a.curr, 1); !a.overShown() || b.title != "VICTORY" || !strings.HasPrefix(b.sub, "Your team won: every enemy commander") {
		t.Errorf("the ally won: %+v", b)
	}
	a.curr = teamSnap(t, 900, [4]bool{false, false, true, false})
	a.curr.GameOver, a.curr.Winner = true, 3
	if b, _ := gameOverFor(a.curr, 1); b.title != "DEFEAT" || b.sub != "Your team lost its commanders - team 2 wins after "+clockText(900) {
		t.Errorf("both are out: %+v", b)
	}
}
