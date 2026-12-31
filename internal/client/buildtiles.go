package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Icon tiles for the build menu and factory production list (U5). Pure (no
// raylib calls); buildtilesdraw.go draws them. They replace the old text rows
// with grids of icon tiles in the selection panel's style (U4), one grid per
// panel column, wrapping upward from the bottom edge.

// tileCols is how many tiles stand side by side.
const tileCols = 6

// tileStep is a tile's size and the way to the next, in this window's pixels.
func tileStep() (w, h, dx, dy float64) { return px(66), px(84), px(66) + px(3), px(84) + px(4) }

// panelWidth is how wide a full row of tiles is, and podWidth the plate it is on.
func panelWidth() float64 { return panelWidthOf(tileCols) }

func podWidth() float64 { return podWidthOf(tileCols) }

// panelWidthOf and podWidthOf are the same for rows of cols tiles.
func panelWidthOf(cols int) float64 { w, _, dx, _ := tileStep(); return w + float64(cols-1)*dx }

func podWidthOf(cols int) float64 { return px(14) + panelWidthOf(cols) + px(22) }

// tileRects lays out n tiles in a grid growing upward from the bottom-left
// corner (x, bottom). Index 0 is the top-left tile, so tiles read left to
// right, top to bottom; the last row may be short.
func tileRects(n int, x, bottom float64) []screenRect { return tileGrid(n, tileCols, x, bottom) }

// tileGrid is tileRects with cols tiles in a row.
func tileGrid(n, cols int, x, bottom float64) []screenRect {
	if n <= 0 {
		return nil
	}
	w, h, dx, dy := tileStep()
	top := bottom - h - float64((n-1)/cols)*dy
	out := make([]screenRect, n)
	for i := range out {
		out[i] = boxAt(x+float64(i%cols)*dx, top+float64(i/cols)*dy, w, h)
	}
	return out
}

// hotkeyLabel is def's hotkey as a capital letter, or "" without one.
func hotkeyLabel(d protocol.DefInfo) string {
	if d.Hotkey == "" {
		return ""
	}
	c := d.Hotkey[0]
	if c >= 'a' && c <= 'z' {
		c = c - 'a' + 'A'
	}
	return string(rune(c))
}

// keyBox is the corner of tile r that its letter has to itself, for a letter w wide
// and h tall.
func keyBox(r screenRect, w, h float64) screenRect {
	return boxAt(r.Min.X, r.Min.Y+px(4), w+px(6), h+px(2))
}

// countBox is where tile r has how many are queued, for a count w wide: top right.
func countBox(r screenRect, w float64) screenRect {
	return boxAt(r.Max.X-px(5)-w-px(8), r.Min.Y+px(5)+px(2), w+px(6), px(21))
}

// spare is what is stored of r while the player has more of it than they spend, or
// something put by: no price is too high then, because building takes it bit by bit.
// Once it has run out and slows the builds down, it is what there is, about nothing.
func spare(r protocol.Resource) float64 {
	if efficiency(r) < 1 {
		return r.Stored
	}
	return math.Inf(1)
}

// shortOf reports which resources the player's stored amount cannot cover
// for def's full cost. Builds are flow-based (no upfront payment), so this is
// a warning on the tile, not a block.
func shortOf(d protocol.DefInfo, metal, energy float64) (m, e bool) {
	return metal < d.Cost.Metal, energy < d.Cost.Energy
}

// tileDefAt is the def under p in a tile list (rects index defs), if any.
func tileDefAt(rects []screenRect, defs []protocol.DefInfo, p screenPt) (protocol.DefInfo, bool) {
	i := hitRow(rects, p)
	if i < 0 || i >= len(defs) {
		return protocol.DefInfo{}, false
	}
	return defs[i], true
}
