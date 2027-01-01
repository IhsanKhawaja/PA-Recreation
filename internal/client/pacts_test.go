package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Alliances made during a match (pacts.go).

func pactSnap() *protocol.Snapshot {
	s := &protocol.Snapshot{Alliances: true}
	for id := protocol.PlayerID(1); id <= 4; id++ {
		s.Players = append(s.Players, protocol.PlayerState{ID: id, Alive: true})
	}
	return s
}

func TestPactMarks(t *testing.T) {
	kinds := map[protocol.PlayerID]string{4: "Hard AI"}
	s := pactSnap()
	for _, c := range []struct {
		allies, offers, asked uint64
		want                  pactState
		count                 int // of the order a click gives
	}{
		{0, 0, 0, pactNone, 1}, {0, 1 << 2, 0, pactOffered, 0}, {0, 0, 1 << 2, pactAsked, 1}, {1 << 2, 0, 0, pactAllied, 0}, {1 << 3, 0, 0, pactNone, 1},
	} {
		s.Players[0].Allies, s.Players[0].Offers, s.Players[0].Asked = c.allies, c.offers, c.asked
		got := pactWith(s, 1, 2, kinds)
		if cmd := pactCommand(1, 2, got); got != c.want || cmd.Count != c.count || cmd.Target != 2 || cmd.Player != 1 || cmd.Kind != protocol.CmdAlly {
			t.Errorf("%+v: %d, order %+v", c, got, cmd)
		}
	}
	if pactWith(s, 1, 4, kinds) != pactNever || pactWith(s, 1, 1, kinds) != pactNever || pactWith(s, 0, 2, kinds) != pactNever {
		t.Error("a mark for a computer, for the reader, or for somebody who watches")
	}
	s.Players[1].Alive = false
	if pactWith(s, 1, 2, kinds) != pactNever {
		t.Error("a mark for somebody who is out")
	}
	s = pactSnap()
	if s.Alliances = false; pactWith(s, 1, 2, kinds) != pactNever {
		t.Error("marks in a match without alliances")
	}
}

// The reader's own snapshot tells of their alliances only, and that is enough for both directions.
func TestPactAllied(t *testing.T) {
	s := pactSnap()
	s.Players[0].Allies = 1 << 2
	learnTeams(s)
	t.Cleanup(func() { learnTeams(&protocol.Snapshot{}) })
	if !allied(1, 2) || !allied(2, 1) || allied(1, 3) || allied(2, 3) || hostile(2, 1) || !hostile(3, 1) {
		t.Error("who is allied")
	}
	boxes := playerBoxes(nil, s, 1)
	if boxes[0].id != 1 || boxes[1].id != 2 {
		t.Errorf("the ally isn't next to the reader: %+v", boxes)
	}
	s.GameOver, s.Winner = true, 2
	if b, _ := gameOverFor(*s, 1); b.title != "VICTORY" {
		t.Errorf("an ally is left and it is %q", b.title)
	}
	if b, _ := gameOverFor(*s, 3); b.title != "DEFEAT" {
		t.Errorf("an enemy is left and it is %q", b.title)
	}
}

func TestPactNews(t *testing.T) {
	var got []string
	hear := func(prev, curr *protocol.Snapshot) []string {
		got = nil
		pactNews(prev, curr, 1, func(k alertKind, text string, _ protocol.UnitState) { got = append(got, text) })
		return got
	}
	none, asked, made := pactSnap(), pactSnap(), pactSnap()
	asked.Players[0].Asked, made.Players[0].Allies = 1<<2, 1<<2
	if hear(none, asked); len(got) != 1 || got[0] != playerName(2)+" offers an alliance" {
		t.Errorf("an offer: %q", got)
	}
	if hear(asked, made); len(got) != 1 || got[0] != "Allied with "+playerName(2) {
		t.Errorf("made: %q", got)
	}
	if hear(made, none); len(got) != 1 {
		t.Errorf("over: %q", got)
	}
	if hear(made, made); len(got) != 0 {
		t.Errorf("nothing new: %q", got)
	}
}

func TestAlliancesRule(t *testing.T) {
	last := len(matchRules) - 1
	if !matchRules[last].pacts || slices.Contains(ruleNames(false), matchRules[last].name) || !slices.Contains(ruleNames(true), matchRules[last].name) {
		t.Error("the lobby has the rule, as the last one, and the setup screen doesn't")
	}
	u, st := newSetupUI(), defaultSetup()
	st.Rules = last
	if u.show(&st); st.Rules != 0 {
		t.Error("a setup without other people has alliances")
	}
}
