package client

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// Icon tiles for the build menu and factory production list (U5). Pure (no
// raylib calls); buildtilesdraw.go draws them. They replace the old text rows
// with grids of icon tiles in the selection panel's style (U4), one grid per
// panel column, wrapping upward from the bottom edge.

// tileCols is how many tiles stand side by side.
const tileCols = 5

// tileStep is a tile's size and the way to the next, in this window's pixels.
func tileStep() (w, h, dx, dy float64) { return px(80), px(100), px(80) + px(4), px(100) + px(5) }

// panelWidth is how wide a full row of tiles is, and podWidth the plate it is on.
func panelWidth() float64 { w, _, dx, _ := tileStep(); return w + (tileCols-1)*dx }

func podWidth() float64 { return px(14) + panelWidth() + px(22) }

// tileRects lays out n tiles in a grid growing upward from the bottom-left
// corner (x, bottom). Index 0 is the top-left tile, so tiles read left to
// right, top to bottom; the last row may be short.
func tileRects(n int, x, bottom float64) []screenRect {
	if n <= 0 {
		return nil
	}
	w, h, dx, dy := tileStep()
	top := bottom - h - float64((n-1)/tileCols)*dy
	out := make([]screenRect, n)
	for i := range out {
		out[i] = boxAt(x+float64(i%tileCols)*dx, top+float64(i/tileCols)*dy, w, h)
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
