package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Menus, tooltips and the panels over a match are laid out in fixed pixels for
// a 1280 × 800 window. In a larger one they are drawn larger, as a whole: inside
// zoomed the window seems smaller by zoom, and one pixel there is zoom pixels of
// the screen. Text and plates are made at the size they end up with, so they stay
// sharp.

// zoom is the scale of what is being drawn now.
var zoom = 1.0

// zoomFor is the scale in a window. Like the match's panels it doesn't grow forever, and
// in a window too narrow for the setup's team cards the menus shrink, as far as they can
// still be read.
func zoomFor(w, h float64) float64 {
	if w < 1280 {
		return math.Max(0.7, w/1280)
	}
	return math.Max(1, hudScaleFor(w, h)*1.5)
}

// zoomed runs f, which draws or reads the mouse, at the window's scale.
func zoomed(f func()) {
	zoomedBy(zoomFor(float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())), f)
}

// zoomedHUD is zoomed for what belongs to the panels of a match, whose size the
// player can set: the menus keep theirs, or the slider would move from under the
// cursor.
func (a *App) zoomedHUD(f func()) {
	zoomedBy(math.Max(1, a.hudScale()*1.5), f)
}

// hudScale is the scale of a match's panels in this window.
func (a *App) hudScale() float64 {
	k := hudScaleFor(float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
	if own := a.settings.General.UIScale; own > 0 { // no settings: an App made by a test
		k *= own
	}
	return k
}

func zoomedBy(k float64, f func()) {
	if k == 1 || zoom != 1 { // zoomed already
		f()
		return
	}
	was := hudK
	place := panels2D.place
	panels2D.place.K *= float32(k)
	zoom, hudK = k, hudK/k
	rl.PushMatrix()
	rl.Scalef(float32(k), float32(k), 1)
	f()
	rl.PopMatrix()
	zoom, hudK, panels2D.place = 1, was, place
}

// winW and winH are the size of the window, in the pixels of what is being drawn.
func winW() float64 { return float64(rl.GetScreenWidth()) / zoom }
func winH() float64 { return float64(rl.GetScreenHeight()) / zoom }

// cursor is where the mouse is, in the same pixels.
func cursor() rl.Vector2 {
	if tourHand.on {
		return tourHand.at
	}
	m := rl.GetMousePosition()
	return rl.Vector2{X: m.X / float32(zoom), Y: m.Y / float32(zoom)}
}

// scaled is r with every number times k.
func (r screenRect) scaled(k float64) screenRect {
	return screenRect{Min: screenPt{r.Min.X * k, r.Min.Y * k}, Max: screenPt{r.Max.X * k, r.Max.Y * k}}
}

// onPixel is v on a whole pixel of the screen.
func onPixel(v float64) float32 { return float32(math.Round(v*zoom) / zoom) }

// scissorPx is v in the pixels of the screen: for scissors, which know no zoom.
func scissorPx(v float32) int32 { return int32(float64(v) * zoom) }
