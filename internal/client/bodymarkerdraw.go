package client

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// bodyMarkersMost is how many bodies get a marker at once: more would be a pile of names
// over the planet.
const bodyMarkersMost = 4

var bodyMarkerCol = rl.NewColor(200, 215, 255, 230)

// drawBodyMarkers draws a screen-edge arrow with name and distance for each
// body other than the focus whose center is off screen (2D pass; the logic
// is edgeMarker in bodymarker.go).
func (a *App) drawBodyMarkers(alpha float64) {
	cam3 := a.camera3D()
	cam := a.camView()
	project := func(p mathx.Vec3) screenPt {
		s := rl.GetWorldToScreen(vec(p), cam3)
		return screenPt{float64(s.X), float64(s.Y)}
	}
	w, h := float64(rl.GetScreenWidth()), hudBottom() // keep clear of the help line
	taken := a.covered(w, float64(rl.GetScreenHeight()))
	type away struct {
		b   protocol.BodyState
		pos mathx.Vec3
		pt  screenPt
		ang float64
	}
	var list []away
	for _, b := range a.curr.Bodies {
		if b.ID == a.focus || b.Gone(a.curr.Tick) {
			continue
		}
		pos := a.bodyPos(b.ID, alpha)
		if pt, ang, off := edgeMarker(cam, project, pos, w, h, bodyMarkerMargin); off {
			list = append(list, away{b, pos, pt, ang})
		}
	}
	if len(list) > bodyMarkersMost { // the near ones; the others are on the minimap
		slices.SortStableFunc(list, func(p, q away) int { return cmp.Compare(p.pos.Dist(cam.Pos), q.pos.Dist(cam.Pos)) })
		list = list[:bodyMarkersMost]
	}
	for _, o := range list {
		b, pos, pt, ang := o.b, o.pos, o.pt, o.ang
		size := lineSize(16)
		text := bodyMarkerText(bodyLabel(b.ID, a.curr), cam.Pos.Dist(pos), b.Radius)
		pt, label := placeMarker(pt, ang, float64(measureText(text, size)), float64(size), w, h, taken)
		taken = append(taken, label, squareAt(pt, 14))
		d := mathx.V3(math.Cos(ang), math.Sin(ang), 0)
		at := func(along, across float64) rl.Vector2 {
			return rl.NewVector2(float32(pt.X+d.X*along-d.Y*across), float32(pt.Y+d.Y*along+d.X*across))
		}
		tip, l, r := at(14, 0), at(-6, 9), at(-6, -9)
		fillTriangle(tip, l, r, bodyMarkerCol) // one winding is culled; draw both
		fillTriangle(tip, r, l, bodyMarkerCol)
		shadowText(faceBody, text, int32(label.Min.X), int32(label.Min.Y), size, bodyMarkerCol)
	}
}

// covered is where a marker at the edge of a screen w x h would lie under something: the
// panels, the gauges, the lists at the left and whatever else is over the match.
func (a *App) covered(w, h float64) []screenRect {
	out := append(a.input.panels(), a.input.solid...)
	if a.mini.shown { // whoever only watches has a map, but none of the input's panels
		out = append(out, cornerPlate(w, h))
	}
	out = append(out, resourceBarArea(w), a.tempo.bar, a.banner)
	out = append(out, screenRect{Max: screenPt{px(18) + 17*float64(lineSize(15)), infoLine(3)}}) // the lines at the top left (drawInfo)
	if a.players.shown {
		r := a.players.box
		out = append(out, screenRect{Min: r.Min, Max: screenPt{r.Max.X + px(24), r.Max.Y + px(24)}}) // its shade reaches farther
	}
	for _, b := range a.alertBoxes { // where last frame's banners are
		out = append(out, b.screenRect)
	}
	return out
}

// cursorText is a line of text beside the cursor, for what a click does there.
func (a *App) cursorText(s string, mouse screenPt, col rl.Color) {
	size := lineSize(16)
	p := besideCursor(mouse, float64(measureText(s, size)), float64(size), float64(rl.GetScreenWidth()), hudBottom(), a.input.panels())
	shadowText(faceBody, s, int32(p.X), int32(p.Y), size, col)
}
