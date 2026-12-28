package client

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Build menu tabs (U2). Pure (no raylib calls).
//
// The build menu opens on its own whenever the selection holds at least one
// mobile builder, and closes when it holds none. It shows one tab per builder
// type in the selection. A tab lists that type's build options, and an order
// placed from it goes to the selected builders of that type only.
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
	return append(tabs, builderTab{def: info, builders: []protocol.EntityID{id}, menu: builderMenu(info, catalog)})
}

// specialLetter is the key special weapons have unless the player moves them.
const specialLetter = "d"

// builderMenu is what builder d offers. Next to a special weapon nothing has that
// one's letter (the commander's teleporter, whose D is the Uber Cannon's): it is
// click only there.
func builderMenu(d protocol.DefInfo, catalog map[protocol.DefID]protocol.DefInfo) []protocol.DefInfo {
	menu := menuDefs(d.Builds, catalog)
	for i := range menu {
		if d.SpecialRange > 0 && menu[i].Hotkey == specialLetter {
			menu[i].Hotkey = ""
		}
	}
	return menu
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

// tabBuilders is who receives a build order placed from tab i: the selected
// builders of that type only. Nil when i is out of range.
func tabBuilders(tabs []builderTab, i int) []protocol.EntityID {
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return tabs[i].builders
}

// tabMenu is tab i's build options. Nil when i is out of range.
func tabMenu(tabs []builderTab, i int) []protocol.DefInfo {
	if i < 0 || i >= len(tabs) {
		return nil
	}
	return tabs[i].menu
}

// tabRects lays out n tab buttons in a row of width panelWidth whose bottom
// edge is at bottom, starting at x. No rects for a single tab: one builder
// type needs no tab strip.
func tabRects(n int, x, bottom float64) []screenRect {
	if n < 2 {
		return nil
	}
	w := panelWidth / float64(n)
	out := make([]screenRect, n)
	for i := range out {
		x0 := x + float64(i)*w
		out[i] = screenRect{Min: screenPt{x0, bottom - panelRow + 2}, Max: screenPt{x0 + w - 2, bottom}}
	}
	return out
}
