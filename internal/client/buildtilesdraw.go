package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// hoveredDef is the def whose build-menu or factory tile is under the cursor.
// U6's rich tooltips hook in here.
func (a *App) hoveredDef() (protocol.DefInfo, bool) {
	in := &a.input
	mouse := mousePt()
	if in.menuOpen {
		if d, ok := tileDefAt(in.buildRows, tabMenu(in.roles.tabs, in.tab), mouse); ok {
			return d, true
		}
	}
	return tileDefAt(in.factoryRows, in.roles.factoryMenu, mouse)
}

// drawTile draws one icon tile: the def's cached icon (U4's iconSet), its
// hotkey top-left, a count badge (queued items) top-right, and a cost strip
// along the bottom (red where stored resources fall short). A progress bar
// for producing factories runs along the very bottom.
func (a *App) drawTile(r screenRect, bg rl.Color, d protocol.DefInfo, count int, progress []float64, metal, energy float64) {
	x, y, w, h := int32(r.Min.X), int32(r.Min.Y), int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y)
	rl.DrawRectangle(x, y, w, h, bg)
	if tex, ok := a.icons.icon(d.ID); ok {
		const pad = 3
		src := rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height))
		dst := rl.NewRectangle(float32(x)+pad, float32(y)+pad, float32(w)-2*pad, float32(h)-2*pad-8)
		rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, rl.White)
	} else {
		rl.DrawText(fitText(d.Name, 12, w-6), x+3, y+4, 12, rl.RayWhite)
	}
	rl.DrawRectangleLines(x, y, w, h, rl.NewColor(90, 100, 130, 255))
	if k := hotkeyLabel(d); k != "" {
		rl.DrawRectangle(x+1, y+1, 16, 16, rl.NewColor(10, 14, 24, 190))
		rl.DrawText(k, x+4, y+2, 14, rl.White)
	}
	mShort, eShort := shortOf(d, metal, energy)
	mc, ec := metalCol, energyCol
	if mShort {
		mc = warnCol
	}
	if eShort {
		ec = warnCol
	}
	const ch = 12
	rl.DrawRectangle(x+1, y+h-ch-6, w-2, ch, rl.NewColor(10, 14, 24, 190))
	rl.DrawText(fmt.Sprintf("%.0f", d.Cost.Metal), x+3, y+h-ch-5, 10, mc)
	e := fmt.Sprintf("%.0f", d.Cost.Energy)
	rl.DrawText(e, x+w-rl.MeasureText(e, 10)-3, y+h-ch-5, 10, ec)
	if count > 0 {
		s := fmt.Sprintf("x%d", count)
		cw := rl.MeasureText(s, 16)
		rl.DrawRectangle(x+w-cw-6, y+1, cw+5, 18, rl.NewColor(10, 14, 24, 200))
		rl.DrawText(s, x+w-cw-4, y+2, 16, selectColor)
	}
	drawProgress(r, progress)
}

// drawTileName shows d's name and cost near the cursor, as the selection
// panel does for its boxes.
func (a *App) drawTileName(d protocol.DefInfo) {
	msg := fmt.Sprintf("%s   metal %.0f  energy %.0f", d.Name, d.Cost.Metal, d.Cost.Energy)
	sw := float64(rl.GetScreenWidth())
	mw := rl.MeasureText(msg, 16)
	x := mathx.Clamp(float64(rl.GetMouseX())-float64(mw)/2, 10, sw-float64(mw)-10)
	y := rl.GetMouseY() - 36
	rl.DrawRectangle(int32(x)-6, y-3, mw+12, 22, tooltipBG)
	rl.DrawText(msg, int32(x), y, 16, rl.RayWhite)
}
