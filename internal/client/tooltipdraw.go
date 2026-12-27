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
	tipWidth   = 300
	tipPad     = 8
	tipFont    = 15
	tipLineGap = 3
	tipModelPx = 84 // the 3D model shown in the corner (I1)
)

func tipColor(k tipKind) rl.Color {
	switch k {
	case tipMetal:
		return metalCol
	case tipEnergy:
		return energyCol
	case tipDim:
		return textDim
	}
	return rl.RayWhite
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
		func(s string, size int32) int32 { return rl.MeasureText(s, size) })
	h := float64(lh)
	r := placeTooltip(t.anchor, tipWidth, h, float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
	rl.DrawRectangle(int32(r.Min.X), int32(r.Min.Y), int32(tipWidth), int32(h), tooltipBG)
	rl.DrawRectangleLines(int32(r.Min.X), int32(r.Min.Y), int32(tipWidth), int32(h), rl.NewColor(90, 100, 130, 255))
	if hasModel {
		src := rl.NewRectangle(0, 0, float32(model.Width), -float32(model.Height))
		dst := rl.NewRectangle(float32(r.Min.X)+tipWidth-tipModelPx-tipPad, float32(r.Min.Y)+tipPad, tipModelPx, tipModelPx)
		rl.DrawTexturePro(model, src, dst, rl.Vector2{}, 0, rl.White)
	}
	x := int32(r.Min.X) + tipPad
	for _, l := range lines {
		if l.Title {
			rl.DrawText(l.Text, x, int32(r.Min.Y)+l.Y, tipFont+3, selectColor)
		} else {
			rl.DrawText(l.Text, x, int32(r.Min.Y)+l.Y, tipFont, tipColor(l.Kind))
		}
	}
}
