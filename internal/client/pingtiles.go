package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A ping's alert, where Titans has its alerts: at the top of the screen in the middle. Each
// player's last ping is a tile there with a pin in their color and their name, and a click
// on it takes the camera to the place. It drops in with a flash of light.

// pingTile is one of them.
type pingTile struct {
	who  protocol.PlayerID
	body protocol.BodyID
	pos  mathx.Vec3
	at   uint64  // tick it was put up
	born float64 // and when that was on the clock
	slot int     // its place: 0 in the middle, 1 right of it, 2 left, and so on. It never moves
}

// Sizes in design pixels, and seconds.
const (
	tileWide  = 236.0
	tileHigh  = 62.0
	tileApart = 14.0
	tileTop   = 112.0 // under the gauges
	tileDrop  = 0.22  // how long it takes to come down
	tileFlash = 1.4   // and how long it flashes
)

// tileRoom is how many fit side by side on a screen that is w wide: the one in the middle
// and as many on each side.
func tileRoom(w float64) int {
	return 1 + 2*max(0, int((w/2-px(tileWide)/2-px(8))/(px(tileWide)+px(tileApart))))
}

// addTile puts t up: in the place of the same player's last one, in a free one, or in
// that of the oldest.
func addTile(tiles []pingTile, t pingTile, room int) []pingTile {
	i := slices.IndexFunc(tiles, func(o pingTile) bool { return o.who == t.who })
	if i < 0 && len(tiles) >= room {
		i = 0 // the oldest
	}
	if i >= 0 {
		t.slot = tiles[i].slot
		tiles = slices.Delete(tiles, i, i+1)
	} else {
		for slices.ContainsFunc(tiles, func(o pingTile) bool { return o.slot == t.slot }) {
			t.slot++
		}
	}
	return append(tiles, t)
}

// tileBox is where the tile in a slot is on a screen w wide.
func tileBox(slot int, w, top float64) screenRect {
	side := float64((slot + 1) / 2)
	if slot%2 == 0 {
		side = -side
	}
	return boxAt(math.Round(w/2-px(tileWide)/2+side*(px(tileWide)+px(tileApart))), top, px(tileWide), px(tileHigh))
}

// tilesDown is how far what is usually under the gauges moves down for the tiles.
func (a *App) tilesDown() float64 {
	if slices.ContainsFunc(a.ping.tiles, func(t pingTile) bool { return a.curr.Tick-t.at < pointFor }) {
		return px(tileHigh + 12)
	}
	return 0
}

// drawPingTiles draws them, and takes away the old ones.
func (a *App) drawPingTiles() {
	p := &a.ping
	p.tiles = slices.DeleteFunc(p.tiles, func(t pingTile) bool { return a.curr.Tick-t.at >= pointFor+alertLate || bodyGone(a.curr, t.body) })
	top := px(tileTop)
	if a.curr.Landing.On {
		top = math.Max(top, a.banner.Max.Y+px(10))
	}
	mouse, now := mousePt(), rl.GetTime()
	for i := range p.tiles {
		t := &p.tiles[i]
		box := tileBox(t.slot, float64(rl.GetScreenWidth()), top)
		// A click finds it wherever it is on its way, and a moment after it has gone.
		a.alertBoxes = append(a.alertBoxes, alertBox{box, alert{Kind: alertPoint, At: t.at, Body: t.body, Pos: t.pos}})
		age := a.curr.Tick - t.at
		if age >= pointFor {
			continue
		}
		fade := min(1, float32(pointFor-age)/alertFade)
		since := now - t.born
		if a.cfg.ScreenshotPath != "" {
			since = tileFlash
		}
		in := mathx.Clamp(since/tileDrop, 0, 1)
		back := (1 - in) * (1 - in) * (1 - 2*in) // a little too far, then back
		up := math.Round(px(70) * back)
		r := screenRect{Min: screenPt{box.Min.X, box.Min.Y - up}, Max: screenPt{box.Max.X, box.Max.Y - up}}
		fade *= float32(in)
		flash := float32(mathx.Clamp(1-since/tileFlash, 0, 1))
		flash *= float32(0.55 + 0.45*math.Cos(since*2*math.Pi*2.5)) // it beats

		col, hot := teamColors[int(t.who)%len(teamColors)], box.contains(mouse)
		lit := mixColor(col, rl.White, 0.25)
		if hot {
			touch(box)
		}
		visorPane(r, rl.Fade(rl.White, fade))
		frame := rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y))
		fillRect(frame, rl.Fade(col, fade*(0.16+0.5*flash)))
		line := float32(2)
		if hot {
			line = 3
		}
		strokeRect(frame, line, rl.Fade(lit, fade*max(0.75, flash)))
		mid := (r.Min.Y + r.Max.Y) / 2
		drawPin(rl.NewVector2(float32(r.Min.X+px(30)), float32(mid+px(18))), float32(px(11)), rl.Fade(col, fade), rl.Fade(rl.White, fade))

		who, where := playerName(t.who), ""
		if t.who == localPlayer {
			who = "You"
		}
		if t.body != a.focus && !a.sys.on {
			where = capital(bodyLabel(t.body, a.curr))
		}
		x, room := r.Min.X+px(56), int32(r.Max.X-r.Min.X-px(56)-px(12))
		ink := rl.Fade(visorText, fade)
		if where == "" {
			stamp(faceBold, fitFace(faceBold, who, visorSize(28), room), x, mid, 28, ink, alignLeft)
			continue
		}
		stamp(faceBold, fitFace(faceBold, who, visorSize(26), room), x, mid-px(11), 26, ink, alignLeft)
		stamp(faceBody, fitFace(faceBody, where, visorSize(20), room), x, mid+px(15), 20, rl.Fade(visorDim, fade), alignLeft)
	}
}
