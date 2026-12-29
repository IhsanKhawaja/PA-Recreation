package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// pendingTip is a tooltip queued during the HUD pass, drawn last (flushTooltip).
type pendingTip struct {
	c      tipContent
	extra  string
	anchor screenRect
}

// drawTooltip queues a tooltip for the tile at anchor; extra, if set, is a
// dim footer line.
func (a *App) drawTooltip(c tipContent, extra string, anchor screenRect) {
	a.tip = &pendingTip{c, extra, anchor}
}

const (
	tipWidth   = 320
	tipPad     = 14
	tipFont    = 15
	tipLineGap = 4
	tipModelPx = 92 // the 3D model shown in the corner (I1)
)

func tipColor(k tipKind) rl.Color {
	switch k {
	case tipMetal:
		return metalPaint
	case tipEnergy:
		return energyHue
	case tipDim:
		return armorDim
	}
	return armorText
}

// flushTooltip draws the queued tooltip, clamped to the screen.
func (a *App) flushTooltip() {
	t := a.tip
	if t == nil {
		return
	}
	a.tip = nil
	model, hasModel := a.icons.icon(t.c.Def) // I1: the 3D model, top-right
	lines, lh := layoutTooltip(t.c, t.extra, hasModel,
		tipLayout{Width: tipWidth, Pad: tipPad, Font: tipFont, LineGap: tipLineGap, ModelPx: tipModelPx},
		func(s string, size int32) int32 { return measureText(s, size) })
	h := float64(lh)
	r := placeTooltip(t.anchor, tipWidth, h, float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
	armorPlate(r, shapeCut, paintDark, 12, 14, rl.White)
	if hasModel {
		src := rl.NewRectangle(0, 0, float32(model.Width), -float32(model.Height))
		dst := rl.NewRectangle(float32(r.Min.X)+tipWidth-tipModelPx-tipPad, float32(r.Min.Y)+tipPad, tipModelPx, tipModelPx)
		armorWell(boxAt(float64(dst.X), float64(dst.Y), tipModelPx, tipModelPx), false)
		rl.DrawTexturePro(model, src, dst, rl.Vector2{}, 0, rl.White)
	}
	x := int32(r.Min.X) + tipPad
	for _, l := range lines {
		if l.Title {
			faceText(faceBold, l.Text, x, int32(r.Min.Y)+l.Y, tipFont+3, rl.White)
		} else {
			drawText(l.Text, x, int32(r.Min.Y)+l.Y, tipFont, tipColor(l.Kind))
		}
	}
}
