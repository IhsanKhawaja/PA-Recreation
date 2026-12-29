package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The silo's two missiles: a click takes the one that can go there, and the
// button, the panel and the hint name what is ready.
func TestMissileKinds(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	silo := func(id protocol.EntityID, missile protocol.DefID) protocol.UnitState {
		u := protocol.UnitState{ID: id, Def: defs.NukeLauncher, Owner: 1, Body: 1, Built: 1, Loaded: missile}
		if missile != "" {
			u.Ammo = 1
		}
		return u
	}
	units := []protocol.UnitState{silo(1, defs.NukeMissile), silo(2, defs.NukeAcross), silo(3, ""), silo(4, defs.NukeAcross)}
	for _, c := range []struct {
		sel         selection
		label       string
		ready       string
		home, other selection
	}{
		{selection{1}, "Launch ICBM", "ICBM", selection{1}, nil},
		{selection{2}, "Launch IPBM", "IPBM", nil, selection{2}},
		{selection{1, 2, 3, 4}, "Launch", "1 ICBM, 2 IPBM", selection{1}, selection{2}},
		{selection{3}, "", "none", nil, nil},
	} {
		label := ""
		for _, b := range buttonsFor(c.sel, units, cat) {
			if b.mode == modeSpecial {
				label = b.label
			}
		}
		if label != c.label {
			t.Errorf("%v: button %q, want %q", c.sel, label, c.label)
		}
		if r := missilesReady(c.sel, units, cat); r != c.ready {
			t.Errorf("%v: ready %q, want %q", c.sel, r, c.ready)
		}
		for body, want := range []selection{1: c.home, 2: c.other} {
			if body == 0 {
				continue
			}
			cmd, ok := specialCommand(1, c.sel, units, cat, nil, protocol.BodyID(body), mathx.V3(0, 500, 0), false)
			if ok != (want != nil) || ok && (len(cmd.Units) != 1 || cmd.Units[0] != want[0] || cmd.Body != protocol.BodyID(body)) {
				t.Errorf("%v at body %d: %v %+v, want %v", c.sel, body, ok, cmd, want)
			}
			foe := protocol.UnitState{ID: 9, Owner: 2, Body: protocol.BodyID(body)}
			if cmd, ok := specialCommand(1, c.sel, units, cat, &foe, 0, mathx.Vec3{}, false); ok != (want != nil) || ok && cmd.Units[0] != want[0] {
				t.Errorf("%v at an enemy on body %d: %v %+v", c.sel, body, ok, cmd)
			}
		}
	}
	for _, c := range []struct {
		here, across, over, canGo bool
		want                      string
		ok                        bool
	}{
		{true, false, true, true, "ICBM: click", true},
		{true, false, true, false, "own planet", false},
		{false, true, true, false, "Tab", false},
		{false, true, false, true, "IPBM: click", true},
		{true, true, true, true, "MISSILE: click", true},
		{true, true, true, false, "None of these", false}, // an ICBM on 1, an IPBM on 2, aimed at 2
	} {
		if s, ok := launchHint(c.here, c.across, c.over, c.canGo); !strings.Contains(s, c.want) || ok != c.ok {
			t.Errorf("%+v: hint %q", c, s)
		}
	}
}

// An IPBM is announced twice, with where it is going: at the launch, and when it
// comes down there.
func TestAcrossWarning(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	bodies := []protocol.BodyState{{ID: 1}, {ID: 2, Parent: 1}}
	at := func(tick uint64, body protocol.BodyID) protocol.Snapshot {
		s := snap(tick)
		s.Bodies = bodies
		s.Projectiles = []protocol.ProjectileState{{ID: 7, Owner: 2, Body: body, From: defs.NukeLauncher, Special: true, To: 2}}
		return s
	}
	var tr alertTracker
	prev := snap(1)
	prev.Bodies = bodies
	var got []string
	for i, body := range []protocol.BodyID{1, 1, 0, 0, 2, 2} {
		s := at(uint64(i+2), body)
		for _, a := range tr.note(prev, s, 1, cat) {
			got = append(got, a.Text)
		}
		prev = s
	}
	want := []string{"ENEMY IPBM LAUNCHED, bound for moon 2", "ENEMY IPBM coming down on moon 2"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("warnings %q, want %q", got, want)
	}
}
