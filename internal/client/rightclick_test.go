package client

import (
	"math"
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestRightClickCommands(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 2, Def: "fab", Owner: 1, Built: 1},
		{ID: 3, Def: "raider", Owner: 1, Built: 1},
		{ID: 4, Def: "bots", Owner: 1, Built: 1},             // finished own factory
		{ID: 5, Def: "plant", Owner: 1, Built: 0.4},          // unfinished own structure
		{ID: 6, Def: "plant", Owner: 1, Built: 1},            // finished own non-factory
		{ID: 7, Def: "raider", Owner: 2, Built: 1},           // enemy
		{ID: 8, Def: "bots", Owner: 1, Built: 0.5},           // unfinished own factory
		{ID: 9, Def: "plant", Owner: 2, Built: 0.5},          // enemy unfinished structure
		{ID: 10, Def: "boats", Owner: 1, Built: 1},           // second factory type
		{ID: 11, Def: "raider", Owner: 1, Built: 0.0},        // own mobile unit to hover
		{ID: 12, Def: "raider", Owner: 1, Built: 1, Body: 2}, // own mobile unit on another body
	}
	unit := func(id protocol.EntityID) *protocol.UnitState {
		for i := range units {
			if units[i].ID == id {
				return &units[i]
			}
		}
		t.Fatalf("no unit %d", id)
		return nil
	}
	pos := mathx.V3(0, 0, 100)
	ground := rightClickTarget{ground: true, body: 1, pos: pos}
	over := func(id protocol.EntityID) rightClickTarget {
		g := ground
		g.unit = unit(id)
		return g
	}
	ids := func(v ...protocol.EntityID) []protocol.EntityID { return v }

	cases := []struct {
		name   string
		sel    selection
		tgt    rightClickTarget
		attack bool
		kind   rcKind
		want   []protocol.Command
	}{
		{"nothing selected", nil, ground, false, rcNone, nil},
		{"ground move", selection{1, 3}, ground, false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(1, 3), Body: 1, Pos: pos}}},
		{"attack-move mode", selection{3}, ground, true, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids(3), Body: 1, Pos: pos}}},
		{"enemy attack", selection{3}, over(7), false, rcAttack,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: ids(3), Target: 7}}},
		{"builders assist unfinished structure", selection{1, 2}, over(5), false, rcAssist,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAssist, Units: ids(1, 2), Target: 5}}},
		{"builders assist factory production", selection{2}, over(4), false, rcAssist,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAssist, Units: ids(2), Target: 4}}},
		{"builders assist unfinished factory", selection{1}, over(8), false, rcAssist,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAssist, Units: ids(1), Target: 8}}},
		{"mixed selection: builders assist, others move", selection{1, 3}, over(5), false, rcAssist,
			[]protocol.Command{
				{Player: 1, Kind: protocol.CmdAssist, Units: ids(1), Target: 5},
				{Player: 1, Kind: protocol.CmdMove, Units: ids(3), Body: 1, Pos: pos},
			}},
		{"no builders over own structure: move", selection{3}, over(5), false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(3), Body: 1, Pos: pos}}},
		{"finished non-factory: move", selection{1}, over(6), false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(1), Body: 1, Pos: pos}}},
		{"own mobile unit: follow", selection{1}, over(11), false, rcFollow,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: ids(1), Target: 11}}},
		{"follow: builders and combat units all follow", selection{1, 2, 3}, over(11), false, rcFollow,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: ids(1, 2, 3), Target: 11}}},
		{"follow: the hovered unit itself is left out", selection{3, 11}, over(11), false, rcFollow,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: ids(3), Target: 11}}},
		{"follow: factories in the selection don't follow", selection{3, 4}, over(11), false, rcFollow,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: ids(3), Target: 11}}},
		{"only the hovered unit selected: move", selection{11}, over(11), false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(11), Body: 1, Pos: pos}}},
		{"own unit on another body: move", selection{3}, over(12), false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(3), Body: 1, Pos: pos}}},
		{"only factories over own unit: new units stay with it", selection{4}, over(11), false, rcRallyWith,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(4), Target: 11}}},
		{"only factories over another one: new units help it", selection{4}, over(8), false, rcRallyWith,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(4), Target: 8}}},
		{"only factories, attack mode: new units fight their way", selection{4}, ground, true, rcRally,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(4), Body: 1, Pos: pos, Count: 1}}},
		{"attack-move mode over own unit: attack-move", selection{3}, over(11), true, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids(3), Body: 1, Pos: pos}}},
		{"follow on the sky edge", selection{3}, rightClickTarget{unit: unit(11)}, false, rcFollow,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: ids(3), Target: 11}}},
		{"enemy unfinished structure: attack, not assist", selection{1}, over(9), false, rcAttack,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: ids(1), Target: 9}}},
		{"attack-move mode over unfinished structure: attack-move", selection{1}, over(5), true, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids(1), Body: 1, Pos: pos}}},
		{"only factories: rally", selection{4, 10}, ground, false, rcRally,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(4, 10), Body: 1, Pos: pos}}},
		{"only factories over own structure: rally", selection{4}, over(6), false, rcRally,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(4), Body: 1, Pos: pos}}},
		{"unfinished factory alone: rally", selection{8}, ground, false, rcRally,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: ids(8), Body: 1, Pos: pos}}},
		{"factory plus unit: move, no rally", selection{3, 4}, ground, false, rcMove,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids(3, 4), Body: 1, Pos: pos}}},
		{"non-factory structure alone: nothing", selection{6}, ground, false, rcNone, nil},
		{"sky: nothing", selection{1}, rightClickTarget{}, false, rcNone, nil},
		{"assist on the sky edge: no extra move", selection{1, 3}, rightClickTarget{unit: unit(5)}, false, rcAssist,
			[]protocol.Command{{Player: 1, Kind: protocol.CmdAssist, Units: ids(1), Target: 5}}},
	}
	for _, c := range cases {
		kind, got := rightClickCommands(1, c.sel, units, cat, c.tgt, c.attack, false)
		if kind != c.kind {
			t.Errorf("%s: kind %d, want %d", c.name, kind, c.kind)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got  %+v\n want %+v", c.name, got, c.want)
		}
	}

	// Shift queues assists and moves.
	_, got := rightClickCommands(1, selection{2}, units, cat, over(5), false, true)
	if len(got) != 1 || !got[0].Append {
		t.Errorf("shift assist not appended: %+v", got)
	}
	if _, got := rightClickCommands(1, selection{4}, units, cat, ground, false, true); len(got) != 1 || got[0].Kind != protocol.CmdSetRally || !got[0].Append {
		t.Errorf("shift rally not appended: %+v", got)
	}
	// Shift queues follows too.
	if _, got := rightClickCommands(1, selection{3}, units, cat, over(11), false, true); len(got) != 1 || got[0].Kind != protocol.CmdFollow || !got[0].Append {
		t.Errorf("shift follow not appended: %+v", got)
	}
}

// Right-clicking a selected factory with only factories selected clears
// their rally points, one command per body (the sim checks the body).
func TestRightClickClearsRally(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1, Body: 1},
		{ID: 4, Def: "bots", Owner: 1, Built: 1, Body: 1},
		{ID: 5, Def: "boats", Owner: 1, Built: 1, Body: 2},
		{ID: 6, Def: "bots", Owner: 1, Built: 0.5, Body: 1}, // unfinished factory: cleared too
		{ID: 7, Def: "plant", Owner: 1, Built: 1, Body: 1},
		{ID: 8, Def: "bots", Owner: 1, Built: 1, Body: 1}, // not selected
	}
	over := func(i int) rightClickTarget {
		return rightClickTarget{unit: &units[i], ground: true, body: 1, pos: mathx.V3(0, 0, 100)}
	}
	kind, got := rightClickCommands(1, selection{4, 5, 6}, units, cat, over(1), false, false)
	want := []protocol.Command{
		{Player: 1, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{4, 6}, Body: 1},
		{Player: 1, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{5}, Body: 2},
	}
	if kind != rcRallyClear || !reflect.DeepEqual(got, want) {
		t.Errorf("clear: kind %d cmds %+v, want %+v", kind, got, want)
	}
	// Clicking a factory that isn't selected sends the new units there, to help.
	if kind, _ := rightClickCommands(1, selection{4}, units, cat, over(5), false, false); kind != rcRallyWith {
		t.Errorf("unselected factory: kind %d, want rally", kind)
	}
	// A mobile unit in the selection: no clear (the factory is a move target).
	if kind, _ := rightClickCommands(1, selection{1, 4}, units, cat, over(1), false, false); kind == rcRallyClear {
		t.Errorf("mixed selection cleared the rally")
	}
	// Attack-move mode never clears.
	if kind, _ := rightClickCommands(1, selection{4}, units, cat, over(1), true, false); kind == rcRallyClear {
		t.Errorf("attack-move mode cleared the rally")
	}
}

// The factory panel shows every selected factory's production (T13): the
// queues are summed and each factory's current item and progress are kept.
func TestSelectionRolesProgress(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 4, Def: "bots", Owner: 1, Built: 1, Queue: []protocol.DefID{"raider", "fab"}, QueueProgress: 0.25},
		{ID: 5, Def: "bots", Owner: 1, Built: 1, Queue: []protocol.DefID{"fab"}, QueueProgress: 0.75},
		{ID: 6, Def: "bots", Owner: 1, Built: 1}, // idle
		{ID: 7, Def: "bots", Owner: 1, Built: 1, Queue: []protocol.DefID{"raider"}, QueueProgress: 0.5},
	}
	r := selectionRoles(selection{4, 5, 6, 7}, units, cat)
	if len(r.queue) != 4 || queueCount(r.queue, "raider") != 2 || queueCount(r.queue, "fab") != 2 {
		t.Errorf("queue %v, want all four factories' queues", r.queue)
	}
	want := []factoryFront{{def: "raider", progress: 0.25}, {def: "fab", progress: 0.75}, {}, {def: "raider", progress: 0.5}}
	if !reflect.DeepEqual(r.fronts, want) {
		t.Errorf("fronts %+v, want %+v", r.fronts, want)
	}
	if got := frontProgress(r.fronts, "raider"); !reflect.DeepEqual(got, []float64{0.25, 0.5}) {
		t.Errorf("raider progress %v, want [0.25 0.5]", got)
	}
	if got := frontProgress(r.fronts, "heavy"); got != nil {
		t.Errorf("nothing producing heavy, got %v", got)
	}
	h := factoryHeader("Bot Factory", 4, len(r.queue), r.fronts, "", 0)
	if h[0] != "Bot Factory x4  queue 4  (3 producing)" {
		t.Errorf("header %q", h[0])
	}
	if h := factoryHeader("Bot Factory", 1, 2, r.fronts[:1], "", 0); h[0] != "Bot Factory x1  queue 2" {
		t.Errorf("single-factory header %q", h[0])
	}
}

func TestProgressSegments(t *testing.T) {
	if progressSegments(0, 100, 0) != nil {
		t.Error("no factories producing: no segments")
	}
	if s := progressSegments(10, 110, 1); len(s) != 1 || s[0].x0 != 10 || s[0].x1 != 110 {
		t.Errorf("one segment spans the row: %+v", s)
	}
	s := progressSegments(0, 102, 3) // 3 x 32.67 + 2 gaps of 2
	if len(s) != 3 || s[2].i != 2 || math.Abs(s[2].x1-102) > 1e-9 || math.Abs(s[1].x0-s[0].x1-2) > 1e-9 {
		t.Errorf("three segments: %+v", s)
	}
}
