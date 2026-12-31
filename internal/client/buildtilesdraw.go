package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// hoveredTile is the def whose build-menu or factory tile is under the
// cursor, with the tile's rect and the build rate of whatever would build it
// (the shown builder tab, or the selected factory), for U6's tooltip.
func (a *App) hoveredTile() (d protocol.DefInfo, r screenRect, rate float64, ok bool) {
	in := &a.input
	mouse := mousePt()
	if in.menuOpen {
		menu := tabMenu(in.roles.tabs, in.tab)
		if i := hitRow(in.buildRows, mouse); i >= 0 && i < len(menu) {
			return menu[i], in.buildRows[i], in.roles.tabs[in.tab].def.BuildRate, true
		}
	}
	if i := hitRow(in.factoryRows, mouse); i >= 0 && i < len(in.roles.factoryMenu) {
		return in.roles.factoryMenu[i], in.factoryRows[i], in.roles.factory.BuildRate, true
	}
	return protocol.DefInfo{}, screenRect{}, 0, false
}

// tileLook is how a tile stands out.
type tileLook struct {
	hover bool
	on    bool // being placed, or in the queue
}

// spotFill is how dark the shade is between a tile's picture and what is written on
// it: the picture fades out there, however bright it is.
const spotFill = 208

// clearSpot clears the picture away behind the letter or the count in r.
func clearSpot(r screenRect) {
	drawGlass(glass{soft: int32(px(7)), inset: int32(px(1)), fill: spotFill, tint: glassInk}, r, rl.White)
}

// drawTile draws one tile: the unit's picture, its hotkey in the corner top left, a
// count badge (queued items) top right, and its cost below (red where stored
// resources fall short). A progress bar per producing factory runs along the
// foot of the picture.
func (a *App) drawTile(r screenRect, look tileLook, d protocol.DefInfo, count int, progress []float64, metal, energy float64) {
	if look.hover {
		touch(r)
	}
	visorPick(r, look.hover, look.on)
	in := px(5)
	well := screenRect{Min: screenPt{r.Min.X + in, r.Min.Y + in}, Max: screenPt{r.Max.X - in, r.Min.Y + in + px(54)}}
	size := well.Max.Y - well.Min.Y
	pic := boxAt((well.Min.X+well.Max.X-size)/2, well.Min.Y, size, size)
	if !a.drawTileIcon(d.ID, pic) {
		stamp(faceBody, fitFace(faceBody, d.Name, visorSize(15), int32(well.Max.X-well.Min.X)-4), (r.Min.X+r.Max.X)/2, (well.Min.Y+well.Max.Y)/2, 15, visorText, alignMid)
	}
	// Both shades come before both texts, so that neither dims the other's.
	key, keySize := hotkeyLabel(d), visorSize(20)
	keyAt := keyBox(r, float64(faceWidth(faceBold, key, keySize)), float64(keySize))
	if key != "" {
		clearSpot(keyAt)
	}
	if count > 0 {
		s := fmt.Sprintf("×%d", count)
		b := countBox(r, float64(faceWidth(faceBold, s, visorSize(22))))
		clearSpot(b)
		stamp(faceBold, s, b.Min.X+px(3), (b.Min.Y+b.Max.Y)/2, 22, rl.White, alignLeft)
	}
	if key != "" {
		shadowText(faceBold, key, int32(keyAt.Min.X+px(3)), int32(keyAt.Min.Y+px(2)), keySize, visorWarm)
	}
	mShort, eShort := shortOf(d, metal, energy)
	cost := func(v float64, x float64, short bool, col rl.Color, al align) {
		if short {
			col = visorWarn
		}
		stamp(faceBold, fmt.Sprintf("%.0f", v), x, r.Max.Y-px(12), 20, col, al)
	}
	if d.Cost.Energy > 0 { // items cost metal only (E2); energy is the builder's drain
		cost(d.Cost.Metal, r.Min.X+px(7), mShort, visorText, alignLeft)
		cost(d.Cost.Energy, r.Max.X-px(7), eShort, energyHue, alignRight)
	} else {
		cost(d.Cost.Metal, (r.Min.X+r.Max.X)/2, mShort, visorText, alignMid)
	}
	drawProgress(well, progress)
}

// drawProgress draws production progress bars (each 0..1) along the foot of r:
// one segment per factory producing the tile's item, side by side.
func drawProgress(r screenRect, ps []float64) {
	h := float32(max(px(7), 4))
	for _, s := range progressSegments(r.Min.X+2, r.Max.X-2, len(ps)) {
		y := float32(r.Max.Y) - h - 1
		w := float32(s.x1 - s.x0)
		rl.DrawRectangleRec(rl.NewRectangle(float32(s.x0), y, w, h), rl.NewColor(3, 11, 17, 225))
		rl.DrawRectangleRec(rl.NewRectangle(float32(s.x0)+1, y+1, (w-2)*float32(mathx.Clamp(ps[s.i], 0, 1)), h-2), visorWarm)
	}
}
