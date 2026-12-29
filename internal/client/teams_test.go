package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// A player without a slot is in nobody's team, and a match needs somebody to
// fight.
func TestTeamsNeedAnEnemy(t *testing.T) {
	st := defaultSetup()
	st.Slots = slots(SlotYou, SlotAI, SlotAI)
	for _, c := range []struct {
		teams [MaxSlots]uint8
		ok    bool
	}{
		{[MaxSlots]uint8{}, true},
		{[MaxSlots]uint8{1, 1, 2}, true},
		{[MaxSlots]uint8{0, 1, 1}, true},
		{[MaxSlots]uint8{1, 1, 0}, true},
		{[MaxSlots]uint8{1, 1, 1}, false},
		{[MaxSlots]uint8{2, 2, 2, 1}, false}, // slot 4 is empty
	} {
		st.Teams = c.teams
		if got, err := st.PlayerTeams(); (err == nil) != c.ok || err == nil && c.teams[1] != 0 && len(got) != 3 {
			t.Errorf("teams %v: %v, %v", c.teams, got, err)
		}
	}
}

// Allies are nobody to attack and win together.
func TestAllies(t *testing.T) {
	defer func() { playerTeams = [MaxSlots + 1]uint8{} }()
	s := protocol.Snapshot{GameOver: true, Winner: 2, Players: []protocol.PlayerState{
		{ID: 1, Team: 1}, {ID: 2, Team: 1, Alive: true}, {ID: 3, Team: 2}, {ID: 4}}}
	learnTeams(&s)
	for _, c := range []struct {
		a, b protocol.PlayerID
		want bool
	}{{1, 1, false}, {1, 2, false}, {2, 1, false}, {1, 3, true}, {4, 1, true}, {4, 4, false}, {0, 1, false}, {1, 9, true}} {
		if hostile(c.a, c.b) != c.want {
			t.Errorf("hostile(%d, %d) = %v", c.a, c.b, !c.want)
		}
	}
	if _, ok := attackCommand(1, selection{7}, protocol.UnitState{ID: 8, Owner: 2}); ok {
		t.Error("an attack order on an ally")
	}
	for id, want := range []string{1: "VICTORY", 2: "VICTORY", 3: "DEFEAT", 4: "DEFEAT"} {
		if b, _ := gameOverFor(s, protocol.PlayerID(id)); id > 0 && b.title != want {
			t.Errorf("player %d: %s, want %s", id, b.title, want)
		}
	}
	if b, _ := gameOverFor(s, 3); b.sub != "Your commander was destroyed - team 1 wins" {
		t.Error(b.sub)
	}
}
