package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// One click is one missile, only from a silo that has one, and never by the way
// when a commander fires its Uber Cannon (R8).
func TestLaunchCommand(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	silo := protocol.UnitState{Def: defs.NukeLauncher, Owner: 1, Body: 1, Built: 1}
	units := []protocol.UnitState{{ID: 1, Def: defs.Commander, Owner: 1, Body: 1, Built: 1}, silo, silo, silo}
	for i := range units {
		units[i].ID = protocol.EntityID(i + 1)
	}
	units[2].Ammo, units[3].Ammo = 1, 1
	for _, c := range []struct {
		sel    selection
		label  string // of the button, "" for none
		orders selection
	}{
		{selection{2}, "", nil},
		{selection{2, 3, 4}, "Launch ICBM", selection{3}},
		{selection{1, 3}, "Uber Cannon", selection{1}},
	} {
		label := ""
		for _, b := range buttonsFor(c.sel, units, cat) {
			if b.mode == modeSpecial {
				label = b.label
			} else if !c.sel.has(1) && b.kind != actPower {
				t.Errorf("a silo has a %s button", b.label)
			}
		}
		cmd, ok := specialCommand(1, c.sel, units, cat, nil, 1, mathx.V3(0, 500, 0), false)
		if label != c.label || ok != (c.orders != nil) || len(cmd.Units) != len(c.orders) || ok && cmd.Units[0] != c.orders[0] {
			t.Errorf("%v: button %q, order to %v", c.sel, label, cmd.Units)
		}
	}
}

// Every launch raises a warning, which other news doesn't push off the screen.
func TestMissileWarning(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{defs.NukeLauncher: {Magazine: 1}}
	var tr alertTracker
	air := func(tick uint64, us ...protocol.UnitState) protocol.Snapshot {
		s := snap(tick, us...)
		s.Projectiles = []protocol.ProjectileState{{ID: 4, Owner: 1, Body: 1}, {ID: 7, Owner: 2, Body: 1, From: defs.NukeLauncher, Special: true}}
		return s
	}
	before := snap(1, au(1, 1, "tank", 100), au(2, 1, "bot", 100))
	before.Projectiles = []protocol.ProjectileState{{ID: 4, Owner: 1, Body: 1}}
	first := air(2, au(1, 1, "tank", 100), au(2, 1, "bot", 100))
	if got := kinds(tr.note(before, first, 1, cat)); len(got) != 1 || got[0] != alertNuke {
		t.Fatalf("at the launch: %v", got)
	}
	tr.note(first, air(3, au(1, 1, "tank", 50), au(5, 2, "x", 100), au(6, 2, commanderDef, 100)), 1, cat)
	if len(tr.active) != alertMax || tr.active[0].Kind != alertNuke {
		t.Errorf("a moment later: %v", kinds(tr.active))
	}
}
