package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestFindCommander(t *testing.T) {
	s := protocol.Snapshot{Units: []protocol.UnitState{
		{ID: 1, Def: defs.Commander, Owner: 2, Body: 1},
		{ID: 2, Def: "tank", Owner: 1, Body: 1},
		{ID: 3, Def: defs.Commander, Owner: 1, Body: 1},
		{ID: 4, Def: defs.Commander, Owner: 1, Body: 1},
	}}
	if u, ok := findCommander(s, 1); !ok || u.ID != 3 {
		t.Fatalf("got %v %v, want unit 3", u.ID, ok)
	}
	if _, ok := findCommander(protocol.Snapshot{}, 1); ok {
		t.Fatal("empty snapshot has no commander")
	}
}
