package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Build menu tabs (U2). Pure (no raylib calls).
//
// The build menu opens on its own whenever the selection holds at least one
// mobile builder, and closes when it holds none. It shows one tab per builder
// type in the selection. A tab lists that type's build options, and an order
// placed from it goes to every selected builder that has the structure on its own
// list, whatever type it is, as in Planetary Annihilation.
//
// Factories are not builders here: a selected factory keeps its own factory
// panel (factorypanel.go), and a selection of factories alone shows no build
// menu.

// commanderDef is the commander's def ID (sim/defs.Commander; a test compares them).
const commanderDef protocol.DefID = "commander"

// builderTab is one builder type in the selection.
type builderTab struct {
	def      protocol.DefInfo    // the builder type
	builders []protocol.EntityID // selected units of that type, in ID order
	menu     []protocol.DefInfo  // what they can build, in menu order
	groups   []groupSpan         // the groups of menu (buildgroups.go); none in the sandbox and in one row
}

// selectionRank is a def's group in selection order, shared with the
// selection panel (U4): commander, then other builders, then combat units,
// then structures.
func selectionRank(d protocol.DefInfo) int {
	switch {
	case d.Kind == protocol.DefStructure:
		return 3
	case d.ID == commanderDef:
		return 0
	case len(d.Builds) > 0:
		return 1
	}
	return 2
}

// compareSelectionOrder orders defs by selectionRank, then by name, then by
// ID, so the order is fixed whatever order the units were selected in.
func compareSelectionOrder(a, b protocol.DefInfo) int {
	return cmp.Or(
		cmp.Compare(selectionRank(a), selectionRank(b)),
		cmp.Compare(a.Name, b.Name),
		cmp.Compare(a.ID, b.ID),
	)
}

// addBuilder puts builder id of type info into its tab, creating the tab on
// first use. Callers pass ids in increasing order.
func addBuilder(tabs []builderTab, info protocol.DefInfo, id protocol.EntityID, catalog map[protocol.DefID]protocol.DefInfo) []builderTab {
	for i := range tabs {
		if tabs[i].def.ID == info.ID {
			tabs[i].builders = append(tabs[i].builders, id)
			return tabs
		}
	}
	menu := builderMenu(info, catalog)
	return append(tabs, builderTab{def: info, builders: []protocol.EntityID{id}, menu: menu, groups: groupSpans(menu)})
}

// specialLetter is the key special weapons have unless the player moves them.
const specialLetter = "d"

// builderMenu is what builder d offers, group by group (buildgroups.go). Next to a special weapon nothing has that
// one's letter (the commander's teleporter, whose D is the Uber Cannon's): it is
// click only there.
func builderMenu(d protocol.DefInfo, catalog map[protocol.DefID]protocol.DefInfo) []protocol.DefInfo {
	menu := menuDefs(d.Builds, catalog)
	for i := range menu {
		if d.SpecialRange > 0 && menu[i].Hotkey == specialLetter {
			menu[i].Hotkey = ""
		}
	}
	return byGroup(menu)
}

// sortTabs puts tabs in selection-panel order.
func sortTabs(tabs []builderTab) {
	slices.SortFunc(tabs, func(a, b builderTab) int { return compareSelectionOrder(a.def, b.def) })
}

// activeTab is the index of the tab for builder type want, or 0 when that
// type is no longer selected (the first tab is the default). -1 means there
// are no tabs, so the menu is hidden.
func activeTab(tabs []builderTab, want protocol.DefID) int {
	if len(tabs) == 0 {
		return -1
	}
	if i := slices.IndexFunc(tabs, func(t builderTab) bool { return t.def.ID == want }); i >= 0 {
		return i
	}
	return 0
}

// buildersOf is who receives an order to build def: every selected builder that
// can, in ID order.
func buildersOf(tabs []builderTab, def protocol.DefID) []protocol.EntityID {
	var out []protocol.EntityID
	for _, t := range tabs {
		if slices.ContainsFunc(t.menu, func(d protocol.DefInfo) bool { return d.ID == def }) {
			out = append(out, t.builders...)
		}
	}
	slices.Sort(out)
	return out
}

// tabMenu is tab i's build options. Nil when i is out of range.
func tabMenu(tabs []builderTab, i int) []protocol.DefInfo {
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return tabs[i].menu
}

// tabRects lays out n tabs, one per builder type, in a row whose bottom edge is
// at bottom, starting at x.
func tabRects(n int, x, bottom float64) []screenRect {
	if n < 1 {
		return nil
	}
	w := math.Min(panelWidth()/float64(n), px(200))
	out := make([]screenRect, n)
	for i := range out {
		out[i] = boxAt(x+float64(i)*w, bottom-px(38), w-px(6), px(38))
	}
	return out
}
