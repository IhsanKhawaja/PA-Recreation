package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The groups of the build menu. Pure (no raylib calls); drawBuildMenu draws them.
//
// Titans' build bar has a fabricator's buildings in three groups, Factory, Combat and
// Utility, with the advanced ones in rows of their own. Here the groups are the same,
// one over the other, and in each the advanced buildings come last, in a darker blue.
// All of them are in view and every building keeps its letter, so nothing takes a
// second key. A menu of one row is plain to see without any groups.

type buildGroup uint8

const (
	groupFactories buildGroup = iota
	groupDefense
	groupUtility
	buildGroups
)

var buildGroupNames = [buildGroups]string{"FACTORIES", "DEFENSE", "UTILITY"}

// groupHead is the height of a group's name over its tiles.
const groupHead = 25.0

// groupOf is where d is in the build menu: what makes units, what fights or is in the
// way, and the rest, which is metal, energy, sight and travel.
func groupOf(d protocol.DefInfo) buildGroup {
	switch {
	case d.Becomes != "", len(d.Builds) > 0 && d.Magazine == 0:
		return groupFactories
	case d.WeaponRange > 0, d.Magazine > 0, d.Breaks > 0, d.Hidden, d.ID == defs.Wall:
		return groupDefense
	}
	return groupUtility
}

// advancedBuilding reports whether d is a building of the second tier, one whose map
// icon has the double border.
func advancedBuilding(d protocol.DefInfo) bool {
	return d.Kind == protocol.DefStructure && iconSpecFor(d).Adv
}

// byGroup is a builder's menu in the order of its groups, the advanced buildings of
// each last and otherwise as it was. It runs every frame, so it looks at each once.
func byGroup(menu []protocol.DefInfo) []protocol.DefInfo {
	ranks := make([]int, len(menu))
	for i := range menu {
		ranks[i] = 2 * int(groupOf(menu[i]))
		if advancedBuilding(menu[i]) {
			ranks[i]++
		}
	}
	out := make([]protocol.DefInfo, 0, len(menu))
	for r := range 2 * int(buildGroups) {
		for i := range menu {
			if ranks[i] == r {
				out = append(out, menu[i])
			}
		}
	}
	return out
}

// groupSpan is a group in a sorted menu: n tiles from the first on.
type groupSpan struct {
	group    buildGroup
	first, n int
}

// groupSpans are the groups of a sorted menu, or none for one of a single row.
func groupSpans(menu []protocol.DefInfo) []groupSpan {
	if len(menu) <= tileCols {
		return nil
	}
	var out []groupSpan
	for i, d := range menu {
		if g := groupOf(d); len(out) == 0 || out[len(out)-1].group != g {
			out = append(out, groupSpan{g, i, 0})
		}
		out[len(out)-1].n++
	}
	return out
}

// The longest menus, those of the advanced fabricators, have wideCols tiles in a row
// where the window leaves wideRoom beside them for the selection: they are as high
// then as they were without groups.
const (
	wideCols = 8
	wideFrom = 24    // tiles
	wideRoom = 600.0 // design pixels
)

// menuCols is how many tiles a menu of n has in a row, in a window sw wide.
func menuCols(n int, sw float64) int {
	if n > wideFrom && sw-2*podWidthOf(wideCols) >= px(wideRoom) {
		return wideCols
	}
	return tileCols
}

// menuRects lays out a menu of n tiles in these groups, cols in a row, growing upward
// from the bottom-left corner (x, bottom), and the line over each group for its name. Without
// groups it is one grid (tileRects).
func menuRects(spans []groupSpan, n, cols int, x, bottom float64) (tiles, heads []screenRect) {
	if len(spans) == 0 {
		return tileGrid(n, cols, x, bottom), nil
	}
	tiles, heads = make([]screenRect, n), make([]screenRect, len(spans))
	for i := len(spans) - 1; i >= 0; i-- {
		s := spans[i]
		rs := tileGrid(s.n, cols, x, bottom)
		copy(tiles[s.first:], rs)
		heads[i] = boxAt(x, rs[0].Min.Y-px(groupHead), panelWidthOf(cols), px(groupHead))
		bottom = heads[i].Min.Y - px(3)
	}
	return tiles, heads
}
