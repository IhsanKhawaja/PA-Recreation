package client

import (
	"slices"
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

// A missile's banner stays until it is down, says when that is, and makes no second one
// on its way to another planet. A finished missile is announced too.
func TestMissileBanner(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{
		defs.NukeLauncher: {Name: "Silo", Magazine: 1, Builds: []protocol.DefID{"icbm", "ipbm"}, SpecialRadius: 150},
		"icbm":            {Name: "ICBM"}, "ipbm": {Name: "IPBM", Interplanetary: true},
	}
	a := App{catalog: cat}
	a.cfg.TickRate = 20
	air := func(tick uint64, body protocol.BodyID, eta int) protocol.Snapshot {
		s := snap(tick, au(1, 1, "tank", 100))
		s.Bodies = []protocol.BodyState{{ID: 1}, {ID: 2, Parent: 1}}
		if eta > 0 {
			s.Projectiles = []protocol.ProjectileState{{ID: 7, Owner: 2, Body: body, From: defs.NukeLauncher, Special: true, To: 2, Eta: eta}}
		}
		return s
	}
	const flight = 500
	prev := air(1, 1, 0)
	for tick := uint64(2); tick < 2+flight; tick++ {
		left := flight - int(tick-2)
		body := protocol.BodyID(1)
		if left < 300 {
			body = 0
		}
		if left < 60 {
			body = 2
		}
		curr := air(tick, body, left)
		a.alerts.note(prev, curr, 1, cat)
		if n := len(a.alerts.active); n != 1 {
			t.Fatalf("%d ticks before it lands: %d banners", left, n)
		}
		a.prev, a.curr, prev = prev, curr, curr
		if got, want := a.alertPlace(&a.alerts.active[0], ""), landsText(left, 20); got != want {
			t.Fatalf("%d ticks before it lands the banner says %q, want %q", left, got, want)
		}
	}
	if s := a.alerts.active[0].Text; s != "ENEMY IPBM coming down on moon 2" {
		t.Errorf("at last it says %q", s)
	}
	for tick := uint64(2 + flight); tick < 2+flight+alertFade+2; tick++ {
		curr := air(tick, 0, 0)
		a.alerts.note(prev, curr, 1, cat)
		prev = curr
	}
	if len(a.alerts.active) != 0 {
		t.Errorf("it is down and its banner still stands: %v", a.alerts.active)
	}

	// One that is stopped on its way says so on the same banner, which then goes.
	a.alerts.note(air(600, 1, 0), air(601, 1, 400), 1, cat)
	a.alerts.note(air(601, 1, 400), air(602, 1, 0), 1, cat)
	if len(a.alerts.active) != 1 || a.alerts.active[0].Text != "Enemy IPBM shot down" {
		t.Errorf("shot down: %v", a.alerts.active)
	}
	prev = air(602, 1, 0)
	for tick := uint64(603); tick < 603+alertLife; tick++ {
		curr := air(tick, 1, 0)
		a.alerts.note(prev, curr, 1, cat)
		prev = curr
	}
	if len(a.alerts.active) != 0 {
		t.Errorf("and its banner still stands: %v", a.alerts.active)
	}

	// Bots that a unit cannon throws to another planet are no missiles.
	thrown := snap(800)
	thrown.Projectiles = []protocol.ProjectileState{{ID: 9, Owner: 1, Body: 2, From: "cannon", Cargo: "bot", To: 2}}
	if got := a.alerts.note(snap(799), thrown, 1, cat); len(got) != 0 {
		t.Errorf("for a bot on its way from a unit cannon: %q", got[0].Text)
	}

	silo := au(3, 1, defs.NukeLauncher, 100)
	full := silo
	full.Ammo, full.Loaded = 1, "icbm"
	if got := a.alerts.note(snap(900, silo), snap(901, full), 1, cat); len(got) != 1 || got[0].Text != "ICBM ready" || got[0].Kind != alertReady {
		t.Errorf("a finished missile: %v", got)
	}
}

// What happens on a planet that isn't on screen says which one it is.
func TestAlertPlace(t *testing.T) {
	a := App{focus: 1}
	a.curr.Bodies = []protocol.BodyState{{ID: 1}, {ID: 2, Parent: 1}}
	for _, c := range []struct {
		body protocol.BodyID
		what string
		want string
	}{{1, "lost", "lost"}, {2, "lost", "lost on moon 2"}, {2, "", "on moon 2"}, {0, "lost", "lost"}} {
		if got := a.alertPlace(&alert{Kind: alertLost, Body: c.body}, c.what); got != c.want {
			t.Errorf("on body %d: %q, want %q", c.body, got, c.want)
		}
	}
	a.curr.Bodies = a.curr.Bodies[:1]
	if got := a.alertPlace(&alert{Kind: alertLost, Body: 2}, "lost"); got != "lost" {
		t.Errorf("with one planet: %q", got)
	}
}

// The gold markers are for metal spots with nothing on them.
func TestTakenSpots(t *testing.T) {
	pm := &planetMesh{body: 1, terrain: protocol.TerrainData{Radius: 500, Cells: []mathx.Vec3{mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)}, MetalSpots: []int32{0, 1, 2}}}
	cat := map[protocol.DefID]protocol.DefInfo{"mine": {NeedsMetalSpot: true, Radius: 7}, "tank": {Radius: 5}}
	s := protocol.Snapshot{
		Units:  []protocol.UnitState{{Def: "mine", Body: 1, Pos: mathx.V3(502, 0, 0)}, {Def: "tank", Body: 1, Pos: mathx.V3(0, 500, 0)}, {Def: "mine", Body: 2, Pos: mathx.V3(0, 500, 0)}},
		Ghosts: []protocol.GhostState{{Def: "mine", Body: 1, Pos: mathx.V3(0, 0, 501)}},
	}
	pm.noteTaken(&s, cat)
	if !slices.Equal(pm.taken, []bool{true, false, true}) {
		t.Errorf("taken: %v", pm.taken)
	}
	pm.noteTaken(&protocol.Snapshot{}, cat)
	if slices.Contains(pm.taken, true) {
		t.Errorf("with nothing there: %v", pm.taken)
	}
}
