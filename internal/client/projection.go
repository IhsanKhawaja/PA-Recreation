package client

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Projection: the look of the menus before a match. Everything is drawn with
// light. On the main menu half the planet turns into a map of itself, with its
// coasts and heights as lines, and the entries stand on orbits around it.
//
// Buttons, lists and fields are the same widgets as in a match (widgets.go) and
// take whichever look belongs to where they are (inMenus).

var (
	lightCol  = rl.NewColor(166, 245, 228, 255)
	lightText = rl.NewColor(228, 252, 246, 255)
	lightDim  = rl.NewColor(132, 188, 178, 255)
)

// inMenus says that this frame shows the menus before a match.
var inMenus bool

// lightPlate draws a clear panel with a lit edge. fill and edge are how strong
// its inside and its line are.
func lightPlate(r screenRect, round float32, fill, edge uint8, hot bool) {
	lo := [3]uint8{3, 19, 24}
	if hot {
		lo = [3]uint8{26, 112, 104}
	}
	drawPlate(plateSpec{w: int32(r.Max.X - r.Min.X), h: int32(r.Max.Y - r.Min.Y),
		cut: round, drop: 12, top: [3]uint8{lightCol.R, lightCol.G, lightCol.B}, lo: lo, fill: fill, edge: edge},
		float32(r.Min.X), float32(r.Min.Y), rl.White)
}

// ---------------------------------------------------------------- the main menu

// menuMap holds the lines on the planet's ground, planet-local, made once for a
// planet. The menu's planet turns, so where they are on the screen is worked out
// every frame.
type menuMap struct {
	key    mapKey
	lines  []mapLines
	metals []mathx.Vec3
}

// mapKey tells one planet's ground from another's.
type mapKey struct {
	radius, first, middle float64
	body                  protocol.BodyID
}

// mapLines are pairs of points drawn the same way.
type mapLines struct {
	pts  []mathx.Vec3
	wide float32
	col  rl.Color
}

// menuSide is how much of the left of the screen the menus' planet leaves free:
// a third, or room for the entries in a narrow window.
func menuSide(sw, sh float32) float32 {
	return max(0.32*sw, float32(620*hudScaleFor(float64(sw), float64(sh))))
}

// disc is where a planet is on the screen.
type disc struct {
	c rl.Vector2
	r float32
}

// menuDisc is the main planet's disc.
func (a *App) menuDisc() disc {
	cam := a.camera3D()
	at := a.bodyPos(a.focus, 1)
	d := mvec(cam.Position).Dist(at)
	r := a.bodyRadius(a.focus)
	h := float64(rl.GetScreenHeight())
	k := math.Tan(math.Asin(mathx.Clamp(r/d, 0, 0.99))) / math.Tan(float64(cam.Fovy)*math.Pi/360)
	return disc{c: rl.GetWorldToScreen(vec(at), cam), r: float32(h / 2 * k)}
}

// contours are the lines on the ground of td where its height is level, over
// the triangles between the cells: pairs of points, planet-local.
func contours(td *protocol.TerrainData, level float64) []mathx.Vec3 {
	var out []mathx.Vec3
	for i := 0; i+2 < len(td.Triangles); i += 3 {
		var hit [3]mathx.Vec3
		n := 0
		for e := range 3 {
			p, q := td.Triangles[i+e], td.Triangles[i+(e+1)%3]
			h0, h1 := td.Heights[p], td.Heights[q]
			if (h0 < level) == (h1 < level) {
				continue
			}
			t := (level - h0) / (h1 - h0)
			hit[n] = td.Cells[p].Scale(1 - t).Add(td.Cells[q].Scale(t)).Norm().Scale(math.Max(level, td.SeaLevel))
			n++
		}
		if n == 2 {
			out = append(out, hit[0], hit[1])
		}
	}
	return out
}

// mapFade is how much of the planet at x is a map: all of it at the side of the
// menu, nothing past the middle.
func mapFade(d disc, x, y float32) float32 {
	return min(max((d.c.X-0.10*d.r-x-0.22*(y-d.c.Y))/(0.55*d.r), 0), 1)
}

// drawMenuMap turns the side of the planet toward the menu into a map of light.
func (a *App) drawMenuMap(d disc) {
	var td *protocol.TerrainData
	for _, pm := range a.planets {
		if pm.body == a.focus {
			td = &pm.terrain
		}
	}
	if td == nil || len(td.Heights) == 0 || d.r < 20 {
		return
	}
	w, h := rl.GetScreenWidth(), rl.GetScreenHeight()
	// The picture under it goes dark there.
	const q = 4
	full := rl.NewRectangle(0, 0, float32(w), float32(h))
	w, h = w/q, h/q
	shade := cachedTexture(struct {
		w, h int
		d    disc
	}{w, h, disc{rl.Vector2{X: float32(math.Round(float64(d.c.X))), Y: float32(math.Round(float64(d.c.Y)))}, float32(math.Round(float64(d.r)))}}, func() *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				fx, fy := (float32(x)+0.5)*q, (float32(y)+0.5)*q
				out := float32(math.Hypot(float64(fx-d.c.X), float64(fy-d.c.Y))) - d.r*1.02
				in := min(max(0.5-out/(2*q), 0), 1) * 0.93
				at := img.PixOffset(x, y)
				img.Pix[at], img.Pix[at+1], img.Pix[at+2] = 2, 17, 21
				img.Pix[at+3] = uint8(255 * in * mapFade(d, fx, fy))
			}
		}
		return img
	})
	drawPicture(shade, rl.NewRectangle(0, 0, float32(w), float32(h)), full, rl.White)
	m := &a.menu.planetMap
	m.build(td, a.focus)
	rl.BeginBlendMode(rl.BlendAdditive)
	m.draw(a.camera3D(), a.bodyPos(a.focus, 1), td.Radius, d)
	rl.EndBlendMode()
}

// build makes the lines of td, unless they are there already.
func (m *menuMap) build(td *protocol.TerrainData, body protocol.BodyID) {
	key := mapKey{radius: td.Radius, first: td.Heights[0], middle: td.Heights[len(td.Heights)/2], body: body}
	if m.key == key && len(m.lines) > 0 {
		return
	}
	*m = menuMap{key: key}
	const steps = 72
	at := func(lat, lon float64) mathx.Vec3 {
		return mathx.V3(math.Cos(lat)*math.Cos(lon), math.Sin(lat), math.Cos(lat)*math.Sin(lon)).Scale(td.SeaLevel)
	}
	var grid []mathx.Vec3
	for i := -5; i <= 5; i++ {
		lat := float64(i) * math.Pi / 12
		for j := range steps {
			grid = append(grid, at(lat, 2*math.Pi*float64(j)/steps), at(lat, 2*math.Pi*float64(j+1)/steps))
		}
	}
	for i := range 24 {
		lon := float64(i) * math.Pi / 12
		for j := range steps / 2 {
			grid = append(grid, at(math.Pi*(float64(j)/(steps/2)-0.5), lon), at(math.Pi*(float64(j+1)/(steps/2)-0.5), lon))
		}
	}
	m.lines = append(m.lines, mapLines{grid, 1, rl.Fade(lightCol, 0.16)})
	top := td.SeaLevel
	for _, h := range td.Heights {
		top = math.Max(top, h)
	}
	const levels = 6
	for i := 1; i < levels; i++ {
		t := float64(i) / levels
		m.lines = append(m.lines, mapLines{contours(td, td.SeaLevel+(top-td.SeaLevel)*t*t), 1, rl.Fade(lightCol, float32(0.30+0.35*t))})
	}
	coast := contours(td, td.SeaLevel)
	m.lines = append(m.lines, mapLines{coast, 7, rl.Fade(lightCol, 0.10)}, mapLines{coast, 1.8, rl.Fade(lightCol, 0.95)})
	for _, c := range td.MetalSpots {
		m.metals = append(m.metals, td.Cells[c].Scale(math.Max(td.Heights[c], td.SeaLevel)))
	}
}

// screener returns a function that turns a point into where it is on the
// screen: GetWorldToScreen without making its matrices for every point.
func screener(cam rl.Camera3D) func(p mathx.Vec3) rl.Vector2 {
	w, h := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	eye := mvec(cam.Position)
	front := mvec(cam.Target).Sub(eye).Norm()
	right := front.Cross(mvec(cam.Up)).Norm()
	up := right.Cross(front)
	k := h / 2 / math.Tan(float64(cam.Fovy)*math.Pi/360)
	return func(p mathx.Vec3) rl.Vector2 {
		p = p.Sub(eye)
		z := math.Max(p.Dot(front), 1e-6)
		return rl.Vector2{X: float32(w/2 + p.Dot(right)/z*k), Y: float32(h/2 - p.Dot(up)/z*k)}
	}
}

// draw draws the lines on the near side, where the map is.
func (m *menuMap) draw(cam rl.Camera3D, center mathx.Vec3, radius float64, d disc) {
	eye := mvec(cam.Position).Sub(center)
	horizon := radius / eye.Len()
	toEye := eye.Norm()
	place := screener(cam)
	see := func(p mathx.Vec3) (rl.Vector2, float32) {
		up := p.Dot(toEye)/p.Len() - horizon
		if up < -0.05 {
			return rl.Vector2{}, -1 // well behind
		}
		s := place(p.Add(center))
		return s, mapFade(d, s.X, s.Y) * float32(mathx.Clamp((up+0.02)*12, 0, 1))
	}
	for _, l := range m.lines {
		for i := 0; i+1 < len(l.pts); i += 2 {
			p, a := see(l.pts[i])
			q, b := see(l.pts[i+1])
			if a < 0 || b < 0 || a+b < 0.02 {
				continue
			}
			softLine([]rl.Vector2{p, q}, l.wide, l.col, func(k int) float32 { return [2]float32{a, b}[k] })
		}
	}
	for _, c := range m.metals {
		if p, a := see(c); a > 0 {
			glowDot(p, 9, rl.Fade(energyHue, 0.5*a))
			fillCircle(p, 2.2, rl.Fade(energyHue, a))
		}
	}
	const n = 120
	pts := make([]rl.Vector2, n+1)
	for i := range pts {
		t := math.Pi/2 + math.Pi*float64(i)/n
		pts[i] = rl.Vector2{X: d.c.X + d.r*1.004*float32(math.Cos(t)), Y: d.c.Y + d.r*1.004*float32(math.Sin(t))}
	}
	fade := func(i int) float32 { return mapFade(d, pts[i].X, pts[i].Y) }
	softLine(pts, 14, rl.Fade(lightCol, 0.10), fade)
	softLine(pts, 1.8, rl.Fade(lightCol, 0.9), fade)
}

// menuItem is an entry of the main menu: a point on an orbit, with its name
// beside it.
type menuItem struct {
	at  rl.Vector2 // the point
	hit wRect
}

// mainItems places the entries for a sw × sh screen: down the left, each on an
// orbit of its own.
func mainItems(sw, sh float64) []menuItem {
	k := hudScaleFor(sw, sh)
	curve := []pt2{{566, -206}, {530, -98}, {502, 10}, {484, 118}, {474, 226}, {470, 324}, {478, 412}, {486, 440}}
	out := make([]menuItem, len(mainButtons))
	step := (curve[len(curve)-1].y - curve[0].y) / float64(len(out)-1) // however many there are
	for i := range out {
		at, j := curve[0].y+step*float64(i), 1
		for j < len(curve)-1 && curve[j].y < at {
			j++
		}
		a, b := curve[j-1], curve[j]
		x, y := (a.x+(b.x-a.x)*(at-a.y)/(b.y-a.y))*k, sh/2+at*k
		h := min(step-2, 104) * k
		out[i] = menuItem{at: rl.NewVector2(float32(x), float32(y)), hit: wRect{float32(x - 420*k), float32(y - h/2), float32(456 * k), float32(h)}}
	}
	return out
}

// orbitTilt and orbitFlat are how the orbits lie: turned, and seen from the side.
const (
	orbitTilt = -0.2
	orbitFlat = 0.3
)

// orbitThrough is the size of the orbit around c that goes through p, and where
// on it p is.
func orbitThrough(c, p rl.Vector2) (r, t float64) {
	dx, dy := float64(p.X-c.X), float64(p.Y-c.Y)
	s, co := math.Sincos(orbitTilt)
	u, v := dx*co+dy*s, (-dx*s+dy*co)/orbitFlat
	return math.Hypot(u, v), math.Atan2(v, u)
}

func onOrbit(c rl.Vector2, r, t float64) rl.Vector2 {
	s, co := math.Sincos(orbitTilt)
	u, v := r*math.Cos(t), r*orbitFlat*math.Sin(t)
	return rl.NewVector2(c.X+float32(u*co-v*s), c.Y+float32(u*s+v*co))
}

// drawOrbit draws an orbit of size r around d: whole in front of the planet and
// faint behind it. lit (0..1) brightens the front.
func drawOrbit(d disc, r float64, lit float32) {
	const n = 160
	pts := make([]rl.Vector2, n+1)
	for i := range pts {
		pts[i] = onOrbit(d.c, r, 2*math.Pi*float64(i)/n)
	}
	softLine(pts, 1.2, lightCol, func(i int) float32 {
		if i <= n/2 {
			return 0.26
		}
		if math.Hypot(float64(pts[i].X-d.c.X), float64(pts[i].Y-d.c.Y)) < float64(d.r) {
			return 0 // the planet is before it
		}
		return 0.15
	})
	if lit > 0.01 {
		front := pts[:n/2+1]
		fade := func(i int) float32 { return lit * min(1, float32(n/2-i)/34) }
		softLine(front, 8, rl.Fade(lightCol, 0.12), fade)
		softLine(front, 2, rl.Fade(lightCol, 0.9), fade)
	}
}

// drawMainScreen draws the main menu and returns the entry that was clicked.
func (a *App) drawMainScreen() menuAction {
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	k := hudScaleFor(sw, sh)
	d := a.menuDisc()
	a.drawMenuMap(d)
	m := &a.menu
	items := mainItems(sw, sh)
	mouse := rl.GetMousePosition()
	hot := -1
	for i := range items {
		if items[i].hit.contains(mouse.X, mouse.Y) {
			hot = i
		}
	}
	on := hot
	if on < 0 {
		on = max(m.focus.Cur, 0)
	}
	step := min(float32(a.frameDt)*9, 1)
	if a.cfg.ScreenshotPath != "" {
		step = 1
	}
	for i := range items {
		want := float32(0)
		if i == on {
			want = 1
		}
		m.lit[i] += (want - m.lit[i]) * step
		r, _ := orbitThrough(d.c, items[i].at)
		drawOrbit(d, r, m.lit[i])
	}
	// A moon goes around on the orbit that is lit.
	r, t := orbitThrough(d.c, items[on].at)
	t -= 0.5 + rl.GetTime()*0.16
	moon := onOrbit(d.c, r, t)
	if math.Sin(t) > 0 || math.Hypot(float64(moon.X-d.c.X), float64(moon.Y-d.c.Y)) > float64(d.r)*1.02 {
		glowDot(moon, float32(26*k), rl.Fade(lightCol, 0.5*m.lit[on]))
		fillCircle(moon, float32(4.5*k), rl.Fade(rl.White, m.lit[on]))
	}
	act := maNone
	for i, b := range mainButtons {
		it, l := items[i], m.lit[i]
		glowDot(it.at, float32(k)*(20+26*l), rl.Fade(lightCol, 0.35+0.4*l))
		fillCircle(it.at, float32(k)*(6+5*l), mixColor(lightCol, rl.White, float64(l)))
		softRing(it.at, float32(k)*(13+9*l), 1.4, lightCol)
		size := int32(math.Round((33 + 11*float64(l)) * k))
		x := int32(it.at.X) - int32(k*(36+8*float64(l)))
		y := int32(it.at.Y) - size*47/100
		if b.note != "" {
			y -= int32(14 * k)
		}
		w := faceWidth(faceWide, b.label, size)
		if i == on {
			glowText(faceWide, b.label, x-w, y, size, rl.White, rl.Fade(lightCol, 0.55), max(int32(9*k), 3))
		} else {
			shadowText(faceWide, b.label, x-w, y, size, lightText)
		}
		if b.note != "" {
			note := max(int32(21*k), 13)
			textRight(faceBody, b.note, x, y+size+int32(11*k), note, lightDim)
		}
		if i == hot {
			touch(boxAt(0, float64(100*i), 0, 0)) // the words move when they light up, so not where they are
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				act = b.act
			}
		}
	}
	if a.menu.back != nil {
		if got := a.drawLostMatch(); got != maNone { // rejoin.go
			act = got
		}
	} else if got := a.drawOffer(); got != maNone { // tutorialmenu.go
		act = got
	}
	title := int32(math.Round(104 * k))
	glowText(faceWide, "ORBITFALL", int32(100*k), int32(sh/2-438*k), title, rl.NewColor(242, 255, 252, 255), rl.Fade(lightCol, 0.6), max(int32(20*k), 6))
	return act
}
