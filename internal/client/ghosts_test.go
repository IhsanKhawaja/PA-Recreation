package client

import (
	"reflect"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestRightClickGhostAttackMoves(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 3, Def: "raider", Owner: 1, Built: 1},
		{ID: 4, Def: "bots", Owner: 1, Built: 1},
	}
	ghostPos := mathx.V3(0, 100, 0)
	ghost := protocol.UnitState{ID: 50, Def: "plant", Owner: 2, Body: 1, Pos: ghostPos, Built: 1}
	tgt := rightClickTarget{ground: true, body: 1, pos: mathx.V3(0, 0, 100), ghost: &ghost}

	kind, cmds := rightClickCommands(1, selection{1, 3, 4}, units, cat, tgt, false, true)
	want := []protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{1, 3}, Body: 1, Pos: ghostPos, Append: true}}
	if kind != rcAttackGhost || !reflect.DeepEqual(cmds, want) {
		t.Errorf("ghost right-click = %v %+v, want attack-move of the mobile units to the ghost", kind, cmds)
	}
	// Only factories selected: no attack-move, the click sets the rally point.
	if kind, _ := rightClickCommands(1, selection{4}, units, cat, tgt, false, false); kind != rcRally {
		t.Errorf("factories over a ghost: kind %v, want rcRally", kind)
	}
	// A unit in front of the ghost wins.
	tgt.unit = &units[1]
	if kind, _ := rightClickCommands(1, selection{1}, units, cat, tgt, false, false); kind == rcAttackGhost {
		t.Error("hovered unit ignored for a ghost behind it")
	}
}

func TestGhostTintIsFadedTeamColor(t *testing.T) {
	c := ghostTint(2) // red team
	if c.A != ghostTintAlpha {
		t.Errorf("alpha %d, want %d", c.A, ghostTintAlpha)
	}
	team := teamColors[2]
	if !(c.R < team.R && c.G > team.G && c.R > c.G) {
		t.Errorf("tint %v is not a desaturated red (team %v)", c, team)
	}
}

func TestDescribeGhost(t *testing.T) {
	v := &ghostView{lastSeen: 100}
	v.state = ghostState(protocol.GhostState{ID: 5, Def: "plant", Owner: 2, Built: 0.5})
	v.info.Name = "Energy Plant"
	s := describeGhost(v, "Player 2", 300, 20)
	for _, part := range []string{"Energy Plant", "Player 2", "10s ago", "50% built"} {
		if !strings.Contains(s, part) {
			t.Errorf("%q lacks %q", s, part)
		}
	}
	if strings.Contains(s, "hp") {
		t.Errorf("%q shows health: ghosts have none", s)
	}
}
