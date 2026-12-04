package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Icon legend (-demo-iconlegend, I2): every def's strategic icon labelled by
// display name, in both team colors, at 56 px and at the 12 px minimum game
// size. No sim and no planet; works with -screenshot. Esc quits.

const (
	legendCols  = 5
	legendCellW = 250
	legendCellH = 96
)

func (a *App) runIconLegend() {
	for frameNo := 1; !rl.WindowShouldClose(); frameNo++ {
		if a.cfg.ScreenshotPath == "" && rl.IsKeyPressed(rl.KeyEscape) {
			return
		}
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(52, 62, 52, 255))
		rl.DrawText(fmt.Sprintf("strategic icons: %d defs (shape = class, mark = role); small icons are the 12 px game minimum", len(a.defOrder)), 12, 10, 18, rl.RayWhite)
		for i, d := range a.defOrder {
			x := float32(12 + (i%legendCols)*legendCellW)
			y := float32(44 + (i/legendCols)*legendCellH)
			for t := 0; t < 2; t++ {
				tint := teamColors[1+t]
				tint.A = iconAlpha(255)
				cx := x + 30 + float32(t)*64
				a.stratIcons.draw(d.ID, cx, y+28, 56, tint)
				a.stratIcons.draw(d.ID, cx, y+68, 12, tint)
			}
			rl.DrawText(d.Name, int32(x)+130, int32(y)+10, 14, rl.RayWhite)
			rl.DrawText(string(d.ID), int32(x)+130, int32(y)+28, 10, rl.LightGray)
		}
		rl.EndDrawing()
		if a.cfg.ScreenshotPath != "" && frameNo >= 2 {
			img := rl.LoadImageFromScreen()
			rl.ExportImage(*img, a.cfg.ScreenshotPath)
			rl.UnloadImage(img)
			return
		}
	}
}
