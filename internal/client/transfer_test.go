package client

import (
	"slices"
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
	cmd, ok := transferCommand(1, sel, units, catalog, 2, pos)
	if !ok || cmd.Kind != protocol.CmdTransfer || cmd.Body != 2 || cmd.Pos != pos || cmd.Player != 1 {
		t.Fatalf("got %+v ok=%v", cmd, ok)
	}
	if !slices.Equal(cmd.Units, []protocol.EntityID{1, 5}) {
		t.Fatalf("units %v, want [1 5]", cmd.Units)
	}
	// Clicking the landers' own body is a plain move: no transfer.
	if _, ok := transferCommand(1, selection{1, 5}, units, catalog, 1, pos); ok {
		t.Fatal("transfer to the units' own body")
	}
	if _, ok := transferCommand(1, selection{2}, units, catalog, 2, pos); ok {
		t.Fatal("transfer for a unit that cannot transfer")
	}
}

func TestTransferHint(t *testing.T) {
	units, catalog := transferFixture()
	if h := transferHint(selection{2}, units, catalog, 1); h != "" {
		t.Fatalf("hint for a fighter: %q", h)
	}
	if h := transferHint(selection{1}, units, catalog, 1); h == "" {
		t.Fatal("no hint for a lander on the focused body")
	}
	if a, b := transferHint(selection{1}, units, catalog, 1), transferHint(selection{1}, units, catalog, 2); a == b {
		t.Fatalf("same hint on the lander's body and another body: %q", a)
	}
	if h := transferHint(selection{4}, units, catalog, 1); h != "1 in transit to another body" {
		t.Fatalf("in-transit hint %q", h)
	}
}
