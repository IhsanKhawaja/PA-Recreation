package client

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func transferFixture() ([]protocol.UnitState, map[protocol.DefID]protocol.DefInfo) {
	catalog := map[protocol.DefID]protocol.DefInfo{
		"lander":  {ID: "lander", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital, CanTransfer: true},
		"fighter": {ID: "fighter", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital},
	}
	units := []protocol.UnitState{
		{ID: 1, Def: "lander", Owner: 1, Body: 1, Built: 1},
		{ID: 2, Def: "fighter", Owner: 1, Body: 1, Built: 1},
		{ID: 3, Def: "lander", Owner: 1, Body: 2, Built: 1}, // already on the moon
		{ID: 4, Def: "lander", Owner: 1, Body: 0, Built: 1}, // in transit
		{ID: 5, Def: "lander", Owner: 1, Body: 1, Built: 1},
	}
	return units, catalog
}

// Right-clicking body 2 sends only the selected landers on other bodies.
func TestTransferCommand(t *testing.T) {
	units, catalog := transferFixture()
	sel := selection{1, 2, 3, 4, 5}
	pos := mathx.V3(0, 250, 0)
	cmd, ok := transferCommand(1, sel, units, catalog, 2, pos, false)
	if !ok || cmd.Kind != protocol.CmdTransfer || cmd.Body != 2 || cmd.Pos != pos || cmd.Player != 1 {
		t.Fatalf("got %+v ok=%v", cmd, ok)
	}
	if !slices.Equal(cmd.Units, []protocol.EntityID{1, 5}) {
		t.Fatalf("units %v, want [1 5]", cmd.Units)
	}
	// Clicking the landers' own body is a plain move: no transfer.
	if _, ok := transferCommand(1, selection{1, 5}, units, catalog, 1, pos, false); ok {
		t.Fatal("transfer to the units' own body")
	}
	if _, ok := transferCommand(1, selection{2}, units, catalog, 2, pos, false); ok {
		t.Fatal("transfer for a unit that cannot transfer")
	}
}

func TestTransferHint(t *testing.T) {
	units, catalog := transferFixture()
	snap := protocol.Snapshot{Units: units, Bodies: []protocol.BodyState{{ID: 1}, {ID: 2, Parent: 1}, {ID: 3, Parent: 1}}}
	if h := transferHint(selection{2}, &snap, catalog, 1, 20); h != "" {
		t.Fatalf("hint for a fighter: %q", h)
	}
	if h := transferHint(selection{1}, &snap, catalog, 1, 20); h == "" {
		t.Fatal("no hint for a lander on the focused body")
	}
	if a, b := transferHint(selection{1}, &snap, catalog, 1, 20), transferHint(selection{1}, &snap, catalog, 2, 20); a == b {
		t.Fatalf("same hint on the lander's body and another body: %q", a)
	}
	if h := transferHint(selection{4}, &snap, catalog, 1, 20); h != "1 on the way to other planets" {
		t.Fatalf("in-transit hint %q", h)
	}
	four := slices.IndexFunc(units, func(u protocol.UnitState) bool { return u.ID == 4 })
	units[four].Bound, units[four].Eta = 3, 265
	if h := transferHint(selection{4}, &snap, catalog, 1, 20); h != "1 on the way to moon 3, there in 14 s" {
		t.Fatalf("in-transit hint %q", h)
	}
}

// T13: the transfer preview mirrors the sim (land only) and snaps a water
// cursor to the nearest land cell within landSnapDist.
func TestTransferLanding(t *testing.T) {
	env := octaPlanet() // +Z water, the rest land; radius 500
	x, z := mathx.V3(1, 0, 0), mathx.V3(0, 0, 1)

	land := toward(x, z, 0.3).Scale(500)
	if l := env.transferLanding(land); !l.OK || l.Snapped || l.Pos != land {
		t.Errorf("land cursor: %+v", l)
	}
	// Mid-ocean: the nearest land is 90 degrees away (785 units): refused, with a reason.
	if l := env.transferLanding(z.Scale(499)); l.OK || l.Reason == "" {
		t.Errorf("mid-ocean: %+v", l)
	}
	// Near the shore (a tiny planet so the 46-degree gap is under landSnapDist): snapped onto +X.
	td := *env.td
	td.Radius = 40
	env.td = &td
	shore := toward(z, x, 44*math.Pi/180).Scale(499)
	if !env.td.Water[env.loc.Nearest(shore.Norm())] {
		t.Fatal("test setup: the shore cursor should be over water")
	}
	l := env.transferLanding(shore)
	if !l.OK || !l.Snapped || l.Pos.Norm().Dist(x) > 1e-9 {
		t.Errorf("shore: %+v, want snapped to +X", l)
	}
	if h := landingHint(l, 2); !strings.Contains(h, "shore") {
		t.Errorf("snapped hint %q", h)
	}
	if h := landingHint(landing{Reason: "landers can't land on water"}, 1); !strings.Contains(h, "can't land") {
		t.Errorf("refused hint %q", h)
	}
}

// Only what comes down needs ground: satellites and empty transports go
// anywhere, landers and loaded transports don't.
func TestLands(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{"lander": {CanTransfer: true, Lands: true}, "transport": {CanTransfer: true, Carries: 10}, "radar": {CanTransfer: true}, "tank": {}}
	units := []protocol.UnitState{{ID: 1, Def: "lander"}, {ID: 2, Def: "transport"}, {ID: 3, Def: "transport", Cargo: 9}, {ID: 4, Def: "radar"}, {ID: 5, Def: "tank"}}
	for _, c := range []struct {
		sel  selection
		want bool
	}{{selection{1}, true}, {selection{2}, false}, {selection{3}, true}, {selection{4, 5}, false}, {selection{1, 4}, true}} {
		if got := lands(c.sel, units, cat); got != c.want {
			t.Errorf("%v: %v, want %v", c.sel, got, c.want)
		}
	}
	if h := landingHint(landing{OK: true, Orbit: true}, 3); !strings.Contains(h, "send 3") {
		t.Errorf("hint %q", h)
	}
}
