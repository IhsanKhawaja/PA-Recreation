package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// pendingTip is a tooltip queued during the HUD pass, drawn last (flushTooltip).
type pendingTip struct {
	c      tipContent
	extra  string
	anchor screenRect
}

// tipPlace is where the tooltip on screen is, and what it is for.
type tipPlace struct {
	def    protocol.DefID
	anchor screenRect
	rect   screenRect // empty while it hasn't come up yet
	since  float64    // when the cursor came onto the tile, rl.GetTime
}

// tipDelay is how long the cursor rests on a tile before its tooltip comes up,
// in seconds, so that one that only passes by covers nothing. From one tile to
// the next the tooltip stays up.
const tipDelay = 0.3

// next is the place of the tooltip for def's tile at anchor, h high, at time
// now, and whether it shows yet. spot works out where it goes.
func (p tipPlace) next(def protocol.DefID, anchor screenRect, h, now float64, atOnce bool, spot func() screenRect) (tipPlace, bool) {
	up := p.rect != (screenRect{})
	if p.def != def || p.anchor != anchor {
		p = tipPlace{def: def, anchor: anchor, since: now}
	} else if up && p.rect.Max.Y-p.rect.Min.Y == h {
		return p, true // it stays where it came up
	}
	if !atOnce && !up && now-p.since < tipDelay {
		return p, false
	}
	p.rect = spot()
	return p, true
}

// drawTooltip queues a tooltip for the tile at anchor; extra, if set, is a
// dim footer line.
func (a *App) drawTooltip(c tipContent, extra string, anchor screenRect) {
	a.tip = &pendingTip{c, extra, anchor}
}

const (
	tipWidth   = 270
	tipPad     = 11
	tipFont    = 15
	tipLineGap = 4
	tipModelPx = 66 // the 3D model shown in the corner (I1)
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

// flushTooltip draws the queued tooltip, clamped to the screen, as large as the
// window asks for (zoom.go).
func (a *App) flushTooltip() { a.zoomedHUD(a.drawTip) }

func (a *App) drawTip() {
	t := a.tip
	if t == nil {
		a.tipSpot = tipPlace{}
		return
	}
	a.tip = nil
	t.anchor = t.anchor.scaled(1 / zoom)
	model, hasModel := a.icons.icon(t.c.Def) // I1: the 3D model, top-right
	lines, lh := layoutTooltip(t.c, t.extra, hasModel,
		tipLayout{Width: tipWidth, Pad: tipPad, Font: tipFont, LineGap: tipLineGap, ModelPx: tipModelPx},
		func(s string, size int32) int32 { return measureText(s, size) })
	h := float64(lh)
	var up bool
	a.tipSpot, up = a.tipSpot.next(t.c.Def, t.anchor, h, rl.GetTime(), a.cfg.ScreenshotPath != "", func() screenRect {
		pod := t.anchor
		if i := hitRow(a.input.pods, t.anchor.scaled(zoom).Min); i >= 0 {
			pod = a.input.pods[i].scaled(1 / zoom)
		}
		return tipSpot(t.anchor, pod, tipWidth, h, winW(), winH(),
			func(r screenRect) int { return unitsIn(a.unitsOnScreen(), r.scaled(zoom)) })
	})
	if !up {
		return
	}
	r := a.tipSpot.rect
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
