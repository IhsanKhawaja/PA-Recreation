package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestTakeApartOrder(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "fab", Owner: 1, Built: 1, Body: 1},
		{ID: 2, Def: "fab", Owner: 1, Built: 1, Body: 1},
		{ID: 3, Def: "plant", Owner: 1, Built: 1, Body: 1, Health: 1e9},
		{ID: 4, Def: "plant", Owner: 2, Built: 1, Body: 1},
		{ID: 5, Def: commanderDef, Owner: 2, Built: 1, Body: 1},
	}
	cat["plant"] = func() protocol.DefInfo { d := cat["plant"]; d.Cost.Metal, d.MaxHealth = 400, 100; return d }()
	for i, want := range map[int]bool{2: true, 3: true, 4: false} {
		if got := takeable(&units[i], 1, cat); got != want {
			t.Errorf("unit %d: %v", i, got)
		}
	}
	fab := cat["fab"]
	fab.BuildRate = 10
	cat["fab"] = fab
	cmd, ok := takeCommand(1, selection{1, 2}, units, cat, 2, true)
	if !ok || len(cmd.Units) != 1 || cmd.Units[0] != 1 || cmd.Target != 2 || !cmd.Append || cmd.Kind != protocol.CmdReclaim {
		t.Errorf("%+v", cmd)
	}
	if h := takeHint(&units[2], cat); !strings.Contains(h, "Energy Plant") || !strings.Contains(h, "200 metal") {
		t.Error(h)
	}
}
