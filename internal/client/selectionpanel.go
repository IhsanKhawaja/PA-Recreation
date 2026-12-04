package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Selection panel (U4). Pure (no raylib calls); selectionpaneldraw.go
// renders the icons and draws it.
//
// The panel sits at the bottom center of the screen, between the build menu
// (bottom-left) and the factory panel (bottom-right). It shows one box per
// unit type in the selection, in selection order (compareSelectionOrder:
// commander, builders, combat units, structures), each with that type's icon
// and a count in its bottom-right corner. Clicking a box narrows the
// selection to that type; shift+click or right-click removes that type.

// selGroup is one unit type in the selection.
type selGroup struct {
	def protocol.DefInfo
	ids []protocol.EntityID // selected units of that type, in ID order
}

// selectionGroups groups the selected units in units by def, in selection
// order. A def missing from catalog (should not happen) still gets a group,
// named by its ID.
func selectionGroups(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []selGroup {
	var groups []selGroup
	for _, u := range units {
		if !sel.has(u.ID) {
			continue
		}
		i := slices.IndexFunc(groups, func(g selGroup) bool { return g.def.ID == u.Def })
		if i < 0 {
			info, ok := catalog[u.Def]
			if !ok {
				info = protocol.DefInfo{ID: u.Def, Name: string(u.Def)}
			}
			groups = append(groups, selGroup{def: info})
			i = len(groups) - 1
		}
		groups[i].ids = append(groups[i].ids, u.ID)
	}
	slices.SortFunc(groups, func(a, b selGroup) int { return compareSelectionOrder(a.def, b.def) })
	for i := range groups {
		slices.Sort(groups[i].ids) // snapshots are in ID order already; this makes it a promise
	}
	return groups
}

// narrowTo is the selection after clicking group g's box: only that type.
func narrowTo(g selGroup) selection {
	return selection(nil).set(g.ids, false)
}

// removeGroup is the selection after shift+clicking or right-clicking group
// g's box: everything except that type.
func removeGroup(sel selection, g selGroup) selection {
	out := make(selection, 0, len(sel))
	for _, id := range sel {
		if _, found := slices.BinarySearch(g.ids, id); !found {
			out = append(out, id)
		}
	}
	return out
}

// Selection panel layout, in pixels.
const (
	selBox    = 60.0 // box side
	selGap    = 6.0  // between boxes
	selMargin = 12.0 // screen edge to the side panels, and side panels to the selection panel
)

// selectionPanelRects lays out n boxes centered horizontally on a screen
// screenW wide, in the gap between the build menu column (x = selMargin,
// panelWidth wide) and the factory panel column (the same at the right
// edge), with the last row's bottom edge at bottom. When more boxes than fit
// in one row, rows wrap upward: the first row is the top one, so the boxes
// read left to right, top to bottom.
func selectionPanelRects(n int, screenW, bottom float64) []screenRect {
	if n <= 0 {
		return nil
	}
	side := selMargin + panelWidth + selMargin
	avail := screenW - 2*side
	perRow := max(1, int((avail+selGap)/(selBox+selGap)))
	rows := (n + perRow - 1) / perRow
	top := bottom - float64(rows)*selBox - float64(rows-1)*selGap
	out := make([]screenRect, n)
	for i := range out {
		row, col := i/perRow, i%perRow
		inRow := min(perRow, n-row*perRow)
		width := float64(inRow)*selBox + float64(inRow-1)*selGap
		x := screenW/2 - width/2 + float64(col)*(selBox+selGap)
		y := top + float64(row)*(selBox+selGap)
		out[i] = screenRect{Min: screenPt{x, y}, Max: screenPt{x + selBox, y + selBox}}
	}
	return out
}
