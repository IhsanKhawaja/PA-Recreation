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
	tipWidth   = 300.0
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
	measure := func(s string) int32 { return rl.MeasureText(s, tipFont) }
	inner := int32(tipWidth) - 2*tipPad
	model, hasModel := a.icons.icon(t.c.Def) // I1: the 3D model, top-right
	descW := inner
	if hasModel {
		descW -= tipModelPx + tipPad
	}
	var desc, extra []string
	if t.c.Desc != "" {
		desc = wrapText(t.c.Desc, descW, measure)
	}
	if t.extra != "" {
		extra = wrapText(t.extra, inner, measure)
	}
	lineH := int32(tipFont + tipLineGap)
	n := 1 + len(desc) + len(t.c.Lines) + len(extra)
	h := float64(int32(n)*lineH + 2*tipPad + 4)
	if hasModel {
		h = max(h, float64(tipModelPx+2*tipPad))
	}
	r := placeTooltip(t.anchor, tipWidth, h, float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
	x, y := int32(r.Min.X)+tipPad, int32(r.Min.Y)+tipPad
	rl.DrawRectangle(int32(r.Min.X), int32(r.Min.Y), int32(tipWidth), int32(h), tooltipBG)
	rl.DrawRectangleLines(int32(r.Min.X), int32(r.Min.Y), int32(tipWidth), int32(h), rl.NewColor(90, 100, 130, 255))
	rl.DrawText(t.c.Title, x, y, tipFont+3, selectColor)
	if hasModel {
		src := rl.NewRectangle(0, 0, float32(model.Width), -float32(model.Height))
		dst := rl.NewRectangle(float32(r.Min.X)+tipWidth-tipModelPx-tipPad, float32(r.Min.Y)+tipPad, tipModelPx, tipModelPx)
		rl.DrawTexturePro(model, src, dst, rl.Vector2{}, 0, rl.White)
	}
	y += lineH + 4
	for _, s := range desc {
		rl.DrawText(s, x, y, tipFont, textDim)
		y += lineH
	}
	for _, l := range t.c.Lines {
		rl.DrawText(l.Text, x, y, tipFont, tipColor(l.Kind))
		y += lineH
	}
	for _, s := range extra {
		rl.DrawText(s, x, y, tipFont, textDim)
		y += lineH
	}
}
