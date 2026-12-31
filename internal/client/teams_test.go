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

// An ally's things are helped, healed, followed and walked through; an enemy's
// teleporter takes units on a move order only.
func TestOrdersOnAlliedThings(t *testing.T) {
	was := playerTeams
	defer func() { playerTeams = was }()
	cat := testCatalog()
	fab := cat["fab"]
	fab.BuildRate = 10
	cat["fab"] = fab
	cat["gate"] = protocol.DefInfo{ID: "gate", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 10, Teleporter: true}
	units := []protocol.UnitState{
		{ID: 1, Def: "fab", Owner: 1, Built: 1, Body: 1, Layer: protocol.LayerLand, Health: 1, MaxHealth: 1},
		{ID: 2, Def: "plant", Owner: 2, Built: 0.5, Body: 1},
		{ID: 3, Def: "plant", Owner: 2, Built: 1, Body: 1, Health: 1, MaxHealth: 2},
		{ID: 4, Def: "raider", Owner: 2, Built: 1, Body: 1, Health: 1, MaxHealth: 1},
		{ID: 5, Def: "gate", Owner: 2, Built: 1, Body: 1, Health: 1, MaxHealth: 1, Link: 9, Open: true},
	}
	for _, friends := range []bool{true, false} {
		playerTeams = [MaxSlots + 1]uint8{}
		if friends {
			playerTeams[1], playerTeams[2] = 1, 1
		}
		for i, want := range map[int]rcKind{1: rcAssist, 2: rcRepair, 3: rcFollow, 4: rcTeleport} {
			if !friends {
				want = rcAttack
			}
			if kind, cmds := rightClickCommands(1, selection{1}, units, cat, rightClickTarget{unit: &units[i], ground: true, body: 1}, false, false); kind != want {
				t.Errorf("allies %v, %s: %v %+v", friends, units[i].Def, kind, cmds)
			}
		}
		if n := len(enemyGateCommands(1, selection{1}, units, cat, &units[4], false)); (n == 0) != friends {
			t.Errorf("allies %v: %d orders into the teleporter with a move", friends, n)
		}
	}
}
