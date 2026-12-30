package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// tabCatalog adds an air fabricator to testCatalog. It sorts before the bot
// fabricator ("fab", "Bot Fabricator") by name.
func tabCatalog() map[protocol.DefID]protocol.DefInfo {
	cat := testCatalog()
	cat["airfab"] = protocol.DefInfo{ID: "airfab", Name: "Air Fabricator", Kind: protocol.DefUnit, Layer: protocol.LayerAir,
		Builds: []protocol.DefID{"plant"}}
	return cat
}

func tabIDs(tabs []builderTab) []protocol.DefID {
	var out []protocol.DefID
	for _, t := range tabs {
		out = append(out, t.def.ID)
	}
	return out
}

func TestCommanderDefMatchesSim(t *testing.T) {
	if commanderDef != defs.Commander {
		t.Fatalf("commanderDef = %q, sim says %q", commanderDef, defs.Commander)
	}
}

func TestBuilderTabs(t *testing.T) {
	cat := tabCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 2, Def: "raider", Owner: 1, Built: 1},
		{ID: 3, Def: "fab", Owner: 1, Built: 1},
		{ID: 4, Def: "airfab", Owner: 1, Built: 1},
		{ID: 5, Def: "bots", Owner: 1, Built: 1}, // factory: its own panel, not a tab
		{ID: 6, Def: "fab", Owner: 1, Built: 1},
		{ID: 7, Def: "raider", Owner: 1, Built: 1},
	}
	cases := []struct {
		name     string
		sel      selection
		tabs     []protocol.DefID
		builders [][]protocol.EntityID // per tab
	}{
		{"commander alone", selection{1}, []protocol.DefID{"commander"}, [][]protocol.EntityID{{1}}},
		{"nothing selected: no menu", nil, nil, nil},
		{"combat units only: no menu", selection{2, 7}, nil, nil},
		{"factory only: no menu (factory panel instead)", selection{5}, nil, nil},
		{"tanks plus one fabricator", selection{2, 3, 7}, []protocol.DefID{"fab"}, [][]protocol.EntityID{{3}}},
		{"commander first, then fabs by name", selection{1, 3, 4, 6}, []protocol.DefID{"commander", "airfab", "fab"},
			[][]protocol.EntityID{{1}, {4}, {3, 6}}},
		{"everything", selection{1, 2, 3, 4, 5, 6, 7}, []protocol.DefID{"commander", "airfab", "fab"},
			[][]protocol.EntityID{{1}, {4}, {3, 6}}},
	}
	for _, c := range cases {
		r := selectionRoles(c.sel, units, cat)
		if got := tabIDs(r.tabs); !slices.Equal(got, c.tabs) {
			t.Errorf("%s: tabs = %v, want %v", c.name, got, c.tabs)
			continue
		}
		for i, want := range c.builders {
			if got := r.tabs[i].builders; !slices.Equal(got, want) {
				t.Errorf("%s: tab %d builders = %v, want %v", c.name, i, got, want)
			}
		}
	}
}

func TestActiveTab(t *testing.T) {
	cat := tabCatalog()
	tabs := []builderTab{{def: cat["commander"]}, {def: cat["fab"]}}
	cases := []struct {
		name string
		tabs []builderTab
		want protocol.DefID
		idx  int
	}{
		{"no builders: hidden", nil, "fab", -1},
		{"remembered type still selected", tabs, "fab", 1},
		{"remembered type gone: first tab", tabs, "airfab", 0},
		{"nothing remembered: first tab", tabs, "", 0},
	}
	for _, c := range cases {
		if got := activeTab(c.tabs, c.want); got != c.idx {
			t.Errorf("%s: activeTab = %d, want %d", c.name, got, c.idx)
		}
	}
	if tabMenu(tabs, -1) != nil || tabMenu(tabs, 2) != nil || tabMenu(nil, 0) != nil {
		t.Error("out-of-range tab must have no menu")
	}
}

// A build order goes to every selected builder that can build it, whichever tab shows.
func TestBuildGoesToAllWhoCan(t *testing.T) {
	cat := tabCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 2, Def: "raider", Owner: 1, Built: 1},
		{ID: 3, Def: "fab", Owner: 1, Built: 1},
		{ID: 4, Def: "airfab", Owner: 1, Built: 1}, // plants only
		{ID: 6, Def: "fab", Owner: 1, Built: 1},
	}
	r := selectionRoles(selection{1, 2, 3, 4, 6}, units, cat)
	for def, want := range map[protocol.DefID][]protocol.EntityID{"plant": {1, 3, 4, 6}, "mex": {1, 3, 6}, "raider": nil} {
		if cmd, _ := buildCommand(1, buildersOf(r.tabs, def), def, 1, mathx.V3(0, 500, 0), false); !slices.Equal(cmd.Units, want) {
			t.Errorf("%s: units %v, want %v", def, cmd.Units, want)
		}
	}
}

func TestSelectionOrder(t *testing.T) {
	cat := tabCatalog()
	in := []protocol.DefInfo{cat["bots"], cat["raider"], cat["fab"], cat["commander"], cat["airfab"]}
	slices.SortFunc(in, compareSelectionOrder)
	var got []protocol.DefID
	for _, d := range in {
		got = append(got, d.ID)
	}
	want := []protocol.DefID{"commander", "airfab", "fab", "raider", "bots"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestTabRects(t *testing.T) {
	if tabRects(0, 12, 500) != nil {
		t.Error("one builder type needs no tab strip")
	}
	rs := tabRects(3, 12, 500)
	if len(rs) != 3 || rs[0].Min.X != 12 || rs[2].Max.X > 12+panelWidth() || rs[1].Max.Y != 500 || rs[0].Max.X >= rs[1].Min.X {
		t.Errorf("tab rects = %+v", rs)
	}
}
