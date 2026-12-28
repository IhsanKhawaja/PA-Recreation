package client

import (
	"reflect"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func gateScene() ([]protocol.UnitState, map[protocol.DefID]protocol.DefInfo) {
	catalog := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		catalog[d.ID] = d
	}
	u := func(id protocol.EntityID, def protocol.DefID, owner protocol.PlayerID, body protocol.BodyID, link protocol.EntityID) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: owner, Body: body, Layer: catalog[def].Layer, Built: 1, Link: link, Open: link != 0}
	}
	return []protocol.UnitState{
		u(1, defs.Teleporter, 1, 1, 2), u(2, defs.Teleporter, 1, 2, 1), u(3, defs.Teleporter, 1, 1, 0), u(4, defs.Teleporter, 2, 1, 0),
		u(5, defs.VehicleTank, 1, 1, 0), u(6, defs.AirFighter, 1, 1, 0), u(7, defs.VehicleFabricator, 1, 1, 0),
	}, catalog
}

// What a right-click on a teleporter does, by what is selected.
func TestRightClickTeleporter(t *testing.T) {
	units, catalog := gateScene()
	pos := mathx.V3(500, 0, 0)
	cmd := func(kind protocol.CommandKind, target protocol.EntityID, ids ...protocol.EntityID) protocol.Command {
		return protocol.Command{Player: 1, Kind: kind, Units: ids, Target: target}
	}
	move := func(ids ...protocol.EntityID) protocol.Command {
		return protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: ids, Body: 1, Pos: pos}
	}
	for _, c := range []struct {
		name  string
		sel   selection
		over  int
		kind  rcKind
		cmds  []protocol.Command
		hover string
	}{
		{"link", selection{3}, 1, rcLink, []protocol.Command{cmd(protocol.CmdLink, 2, 3)}, "link the"},
		{"take the link away", selection{1}, 0, rcUnlink, []protocol.Command{cmd(protocol.CmdLink, 1, 1)}, "take the link"},
		{"nothing to take away", selection{3}, 2, rcNone, nil, ""},
		{"attack an enemy's", selection{5}, 3, rcAttack, []protocol.Command{cmd(protocol.CmdAttack, 4, 5)}, ""},
		{"go through", selection{5}, 0, rcTeleport, []protocol.Command{cmd(protocol.CmdTeleport, 1, 5)}, "go through"},
		{"builders too", selection{5, 7}, 0, rcTeleport, []protocol.Command{cmd(protocol.CmdTeleport, 1, 5, 7)}, "go through"},
		{"aircraft move there", selection{5, 6}, 0, rcTeleport, []protocol.Command{cmd(protocol.CmdTeleport, 1, 5), move(6)}, "go through"},
		{"at the far end", selection{5}, 1, rcTeleport, []protocol.Command{cmd(protocol.CmdTeleport, 2, 5)}, "go through"},
		{"linked already", selection{1}, 1, rcNone, nil, ""},
		{"not linked: move there", selection{5}, 2, rcMove, []protocol.Command{move(5)}, "not linked"},
	} {
		h := units[c.over]
		kind, cmds := rightClickCommands(1, c.sel, units, catalog, rightClickTarget{unit: &h, ground: true, body: 1, pos: pos}, false, false)
		if kind != c.kind || !reflect.DeepEqual(cmds, c.cmds) {
			t.Errorf("%s: %d %+v, want %d %+v", c.name, kind, cmds, c.kind, c.cmds)
		}
		if h.Owner == 1 {
			if hint := gateHint(c.sel, units, catalog, &h); c.hover == "" && hint != "" || !strings.Contains(hint, c.hover) {
				t.Errorf("%s: hint %q", c.name, hint)
			}
		}
	}
}

func TestTeleporterHints(t *testing.T) {
	units, catalog := gateScene()
	if s := wayHint(selection{5}, units, catalog, 2); !strings.Contains(s, "through") {
		t.Errorf("a way: %q", s)
	}
	if s := wayHint(selection{5}, units, catalog, 3); !strings.HasPrefix(s, "no linked") {
		t.Errorf("no way: %q", s)
	}
	if s := wayHint(selection{5}, units, catalog, 1) + wayHint(selection{6}, units, catalog, 2); s != "" {
		t.Errorf("nothing to say: %q", s)
	}
	for id, want := range map[protocol.EntityID]string{1: "open", 3: "not linked", 5: ""} {
		if s := gateStatus(selection{id}, units, catalog); !strings.HasPrefix(s, want) || want == "" && s != "" {
			t.Errorf("%d: %q", id, s)
		}
	}
	units[0].Open, units[1].Built = false, 0.5
	if s := gateStatus(selection{1}, units, catalog); !strings.Contains(s, "not finished") {
		t.Errorf("unfinished: %q", s)
	}
	units[1].Built = 1
	if s := gateStatus(selection{1}, units, catalog); !strings.Contains(s, "energy") {
		t.Errorf("no energy: %q", s)
	}
}

// The line to a teleporter is drawn; the order behind it starts at the other
// end, so no line joins the two.
func TestTeleportOrderLines(t *testing.T) {
	a, b, c := mathx.V3(500, 0, 0), mathx.V3(400, 300, 0), mathx.V3(0, 500, 0)
	legs := orderChain(nil, a, a, 1, []protocol.OrderState{
		{Kind: protocol.OrderTeleport, Body: 1, Pos: b, Target: 9}, {Kind: protocol.OrderMove, Body: 1, Pos: c}, {Kind: protocol.OrderMove, Body: 1, Pos: a},
	}, nil)
	if len(legs) != 3 || !legs[0].line || legs[1].line || !legs[2].line {
		t.Fatalf("%+v", legs)
	}
	if legs = orderChain(nil, a, a, 1, []protocol.OrderState{{Kind: protocol.OrderTeleport, Body: 1, Pos: b, Target: 9}, {Kind: protocol.OrderMove, Body: 2, Pos: c}}, nil); len(legs) != 1 {
		t.Fatalf("%+v", legs)
	}
}
