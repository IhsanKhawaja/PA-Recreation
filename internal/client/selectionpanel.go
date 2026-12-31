package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Selection panel (U4). Pure (no raylib calls); selectionpaneldraw.go
// renders the icons and draws it.
//
// The panel sits at the bottom center of the screen, between the build menu
// (bottom-left) and the map with the order buttons (bottom-right). It shows one box per
// unit type in the selection, in selection order (compareSelectionOrder:
// commander, builders, combat units, structures), each with that type's icon
// and a count in its bottom-right corner. Clicking a box narrows the
// selection to that type, and when it is the only one the camera goes there;
// shift+click or right-click removes that type.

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

// Selection panel layout, in design pixels.
const (
	selBoxW     = 132.0 // a box's width while there is room, and the least it has
	selBoxLeast = 62.0
	selBoxH     = 92.0 // its height in one row, and in several
	selBoxLow   = 76.0
	selGap      = 7.0
)

// selectionPanelRects lays out n boxes centered horizontally on a screen
// screenW wide, between the build menu's plate at the left edge and the factory
// or order plate at the right one, with the last row's bottom edge at bottom.
// Boxes get narrower as there are more of them. When more than fit in one row,
// rows wrap upward: the first row is the top one, so the boxes read left to
// right, top to bottom.
func selectionPanelRects(n int, screenW, bottom float64) []screenRect {
	return selectionRectsBeside(podWidth(), n, screenW, bottom)
}

// selectionRectsBeside is the same beside a build menu whose plate is pod wide.
func selectionRectsBeside(pod float64, n int, screenW, bottom float64) []screenRect {
	if n <= 0 {
		return nil
	}
	gap := px(selGap)
	avail := screenW - 2*(pod+px(28))
	perRow := max(1, int((avail+gap)/(px(selBoxLeast)+gap)))
	rows := (n + perRow - 1) / perRow
	w := mathx.Clamp(math.Floor((avail+gap)/float64(min(n, perRow))-gap), px(selBoxLeast), px(selBoxW))
	h := px(selBoxH)
	if rows > 1 {
		h = px(selBoxLow)
	}
	top := bottom - float64(rows)*h - float64(rows-1)*gap
	out := make([]screenRect, n)
	for i := range out {
		row, col := i/perRow, i%perRow
		inRow := min(perRow, n-row*perRow)
		width := float64(inRow)*w + float64(inRow-1)*gap
		out[i] = boxAt(screenW/2-width/2+float64(col)*(w+gap), top+float64(row)*(h+gap), w, h)
	}
	return out
}

// groupHealth is each group's health, 0..1: what its units have of what they
// had when whole.
func groupHealth(groups []selGroup, units []protocol.UnitState, out []float64) []float64 {
	out = out[:0]
	for _, g := range groups {
		have, whole, j := 0.0, 0.0, 0
		for _, id := range g.ids {
			k, ok := slices.BinarySearchFunc(units[j:], id, func(u protocol.UnitState, id protocol.EntityID) int { return cmp.Compare(u.ID, id) })
			j += k
			if ok {
				have += units[j].Health
				whole += units[j].MaxHealth
			}
		}
		if whole <= 0 {
			whole = 1
		}
		out = append(out, mathx.Clamp(have/whole, 0, 1))
	}
	return out
}
