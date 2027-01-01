package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// stratCell is the side of one icon cell in the atlas. Each def has two
// cells: the shape (white with a grey outline, tinted by team color when
// drawn) and the glyph (white with a dark halo, never tinted).
const stratCell = 64

// stratIcons is the cached atlas of every def's 2D icon, rendered once.
type stratIcons struct {
	index map[protocol.DefID]int
	rt    rl.RenderTexture2D
}

func newStratIcons(catalog []protocol.DefInfo) *stratIcons {
	s := &stratIcons{index: make(map[protocol.DefID]int, len(catalog))}
	s.rt = rl.LoadRenderTexture(int32(2*len(catalog)*stratCell), stratCell)
	rl.BeginTextureMode(s.rt)
	rl.ClearBackground(rl.Blank)
	for i, d := range catalog {
		s.index[d.ID] = i
		spec := iconSpecFor(d)
		drawIconShape(spec.Shape, spec.Adv, float32(2*i*stratCell)+stratCell/2, stratCell/2)
		drawIconGlyph(spec.Glyph, float32((2*i+1)*stratCell)+stratCell/2, stratCell/2)
	}
	rl.EndTextureMode()
	rl.GenTextureMipmaps(&s.rt.Texture)
	rl.SetTextureFilter(s.rt.Texture, rl.FilterTrilinear)
	return s
}

func (s *stratIcons) unload() {
	if s != nil {
		rl.UnloadRenderTexture(s.rt)
	}
}

// draw draws def's icon centered at (cx, cy), size px square: the shape in
// tint, the glyph in white (both at tint's alpha). It reports whether def
// has an icon.
func (s *stratIcons) draw(def protocol.DefID, cx, cy, size float32, tint rl.Color) bool {
	i, ok := s.cell(def)
	if !ok {
		return false
	}
	dst := rl.NewRectangle(cx-size/2, cy-size/2, size, size)
	for k, col := range [2]rl.Color{tint, {R: 255, G: 255, B: 255, A: tint.A}} {
		src := rl.NewRectangle(float32((2*i+k)*stratCell), 0, stratCell, -stratCell) // render textures are upside down
		drawPicture(s.rt.Texture, src, dst, col)
	}
	return true
}

// cell is where def's icon is in the atlas.
func (s *stratIcons) cell(def protocol.DefID) (int, bool) {
	if s == nil {
		return 0, false
	}
	i, ok := s.index[def]
	return i, ok
}

// drawTileIcon fills r with def's cached picture, the unit itself (U4/U5 menus).
// It reports whether def has one.
func (a *App) drawTileIcon(def protocol.DefID, r screenRect) bool {
	tex, ok := a.icons.icon(def)
	if !ok {
		return false
	}
	src := rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)) // render textures are upside down
	dst := rl.NewRectangle(float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X-r.Min.X), float32(r.Max.Y-r.Min.Y))
	drawPicture(tex, src, dst, a.iconTint(def))
	return true
}

// advancedBlue tints the pictures of advanced buildings, which are the pale blue of
// ice like all others: a darker blue, still bright on the dark plates.
var advancedBlue = rl.NewColor(136, 188, 242, 255)

// iconTint is the color of def's picture in the panels.
func (a *App) iconTint(def protocol.DefID) rl.Color {
	if advancedBuilding(a.catalog[def]) {
		return advancedBlue
	}
	return rl.White
}

var (
	iconOutline = rl.NewColor(22, 24, 32, 255)
	iconHalo    = rl.NewColor(0, 0, 0, 230)
)

func drawIconShape(sh iconShape, adv bool, cx, cy float32) {
	c := rl.NewVector2(cx, cy)
	fill := func(r float32, col rl.Color) {
		switch sh {
		case shapeCircle:
			rl.DrawCircleV(c, r, col)
		case shapeSquare:
			rl.DrawRectangleV(rl.NewVector2(cx-r*0.9, cy-r*0.9), rl.NewVector2(r*1.8, r*1.8), col)
		case shapeTriangle:
			triangle(rl.NewVector2(cx, cy-r*1.05), rl.NewVector2(cx-r*1.05, cy+r*0.85), rl.NewVector2(cx+r*1.05, cy+r*0.85), col)
		case shapeHull:
			iconHull(cx, cy, r*1.08, col)
		case shapeRing:
			rl.DrawCircleV(c, r*0.74, col)
		case shapeHexagon:
			rl.DrawPoly(c, 6, r, 0, col)
		case shapePlate:
			rl.DrawRectangleRounded(rl.NewRectangle(cx-r, cy-r*0.8, r*2, r*1.6), 0.3, 6, col)
		}
	}
	// A bright line around dark glass, both in the side's color once tinted.
	glassy, line := rl.NewColor(92, 92, 92, 255), rl.White
	fill(31, iconOutline)
	fill(28, line)
	if adv {
		fill(24.5, iconOutline)
		fill(21.5, line)
		fill(18.5, glassy)
	} else {
		fill(23, glassy)
	}
	if sh == shapeRing {
		rl.DrawRing(c, 26, 29, 0, 360, 32, rl.White)
	}
}

// iconHull fills a boat hull: a trapezoid, wide at the deck and narrow at the keel.
func iconHull(cx, cy, r float32, col rl.Color) {
	tl, tr := rl.NewVector2(cx-r, cy-r*0.55), rl.NewVector2(cx+r, cy-r*0.55)
	bl, br := rl.NewVector2(cx-r*0.55, cy+r*0.65), rl.NewVector2(cx+r*0.55, cy+r*0.65)
	triangle(tl, tr, br, col)
	triangle(tl, br, bl, col)
}

// triangle fills a triangle whichever way its points wind.
func triangle(a, b, c rl.Vector2, col rl.Color) {
	if (b.X-a.X)*(c.Y-a.Y)-(b.Y-a.Y)*(c.X-a.X) > 0 {
		rl.DrawTriangle(a, c, b, col)
		return
	}
	rl.DrawTriangle(a, b, c, col)
}

// drawIconGlyph draws the glyph twice: a dark halo, then white.
func drawIconGlyph(g iconGlyph, cx, cy float32) {
	glyphPass(g, cx, cy, iconHalo, 7)
	glyphPass(g, cx, cy, rl.White, 0)
}

func glyphPass(g iconGlyph, cx, cy float32, col rl.Color, grow float32) {
	const u = 19.0 // glyph radius
	P := func(x, y float32) rl.Vector2 { return rl.NewVector2(cx+x*u, cy+y*u) }
	line := func(a, b rl.Vector2, w float32) { rl.DrawLineEx(a, b, w+grow, col) }
	poly := func(w float32, pts ...rl.Vector2) {
		for i := 0; i+1 < len(pts); i++ {
			line(pts[i], pts[i+1], w)
			rl.DrawCircleV(pts[i+1], (w+grow)/2, col)
		}
		rl.DrawCircleV(pts[0], (w+grow)/2, col)
	}
	dot := func(p rl.Vector2, r float32) { rl.DrawCircleV(p, r+grow/2, col) }
	switch g {
	case glyphDot:
		dot(P(0, 0), 8)
	case glyphPlus:
		line(P(-1, 0), P(1, 0), 8)
		line(P(0, -1), P(0, 1), 8)
	case glyphArrow:
		poly(8, P(0, 1), P(0, -1))
		poly(8, P(-0.75, -0.2), P(0, -1), P(0.75, -0.2))
	case glyphDownArrow:
		poly(8, P(0, -1), P(0, 1))
		poly(8, P(-0.75, 0.2), P(0, 1), P(0.75, 0.2))
	case glyphDoubleBar:
		line(P(-0.9, -0.5), P(0.9, -0.5), 8)
		line(P(-0.9, 0.5), P(0.9, 0.5), 8)
	case glyphBar:
		line(P(-0.9, 0), P(0.9, 0), 9)
	case glyphDotArc:
		dot(P(-0.85, 0.4), 5.5)
		dot(P(0, -0.45), 5.5)
		dot(P(0.85, 0.4), 5.5)
	case glyphUpChevron:
		poly(8, P(-1, 0.5), P(0, -0.6), P(1, 0.5))
	case glyphFactoryBot:
		dot(P(0, 0), 0.8*u)
	case glyphFactoryVehicle:
		rl.DrawRectangleV(P(-0.75, -0.75), rl.NewVector2(1.5*u+grow, 1.5*u+grow), col)
	case glyphFactoryAir:
		triangle(P(0, -0.95), P(-0.95, 0.75), P(0.95, 0.75), col)
	case glyphFactoryOrbital:
		rl.DrawRing(P(0, 0), u*0.55-grow/2, u*0.95+grow/2, 0, 360, 24, col)
	case glyphFactoryNaval:
		iconHull(cx, cy, 0.95*u+grow/2, col)
	case glyphM:
		poly(7, P(-0.9, 0.9), P(-0.9, -0.9), P(0, 0.1), P(0.9, -0.9), P(0.9, 0.9))
	case glyphBolt:
		poly(7.5, P(0.4, -1.05), P(-0.45, 0.1), P(0.45, 0.1), P(-0.4, 1.05))
	case glyphBarrel:
		rl.DrawRectangleLinesEx(rl.NewRectangle(cx-0.65*u-grow/2, cy-0.95*u-grow/2, 1.3*u+grow, 1.9*u+grow), 6+grow, col)
		line(P(-0.65, 0), P(0.65, 0), 6)
	case glyphBattery:
		rl.DrawRectangleLinesEx(rl.NewRectangle(cx-0.9*u-grow/2, cy-0.65*u-grow/2, 1.5*u+grow, 1.3*u+grow), 6+grow, col)
		rl.DrawRectangleV(P(0.7, -0.3), rl.NewVector2(0.35*u+grow, 0.6*u+grow), col)
	case glyphRadar:
		dot(P(0, 0.75), 5)
		rl.DrawRing(P(0, 0.75), u*0.62-grow/2, u*0.92+grow/2, 215, 325, 24, col)
		rl.DrawRing(P(0, 0.75), u*1.28-grow/2, u*1.58+grow/2, 215, 325, 24, col)
	case glyphMortar:
		rl.DrawRing(P(-0.05, 0.75), u*0.85-grow/2, u*1.15+grow/2, 180, 330, 24, col)
		dot(P(0.85, 0.55), 6.5)
	case glyphCrosshair:
		rl.DrawRing(P(0, 0), u*0.5-grow/2, u*0.85+grow/2, 0, 360, 24, col)
		line(P(-1.15, 0), P(-0.4, 0), 6)
		line(P(0.4, 0), P(1.15, 0), 6)
		line(P(0, -1.15), P(0, -0.4), 6)
		line(P(0, 1.15), P(0, 0.4), 6)
	case glyphFlame:
		rl.DrawCircleV(P(0, 0.4), u*0.62+grow/2, col)
		triangle(P(0.1, -1.15), P(-0.58, 0.2), P(0.58, 0.2), col)
		if grow > 0 {
			line(P(0.1, -1.15), P(-0.58, 0.2), 1)
			line(P(0.1, -1.15), P(0.58, 0.2), 1)
		}
	case glyphGate:
		for _, s := range []float32{1, -1} {
			poly(6.5, P(-0.95*s, -0.45*s), P(0.9*s, -0.45*s))
			poly(6.5, P(0.4*s, -0.95*s), P(0.95*s, -0.45*s))
		}
	case glyphEye:
		rl.DrawRing(P(0, 0.85), u*1.2-grow/2, u*1.5+grow/2, 225, 315, 24, col)
		rl.DrawRing(P(0, -0.85), u*1.2-grow/2, u*1.5+grow/2, 45, 135, 24, col)
		dot(P(0, 0), 6)
	case glyphWrench: // a cross in a ring: it heals
		rl.DrawRing(P(0, 0), u*0.95-grow/2, u*1.2+grow/2, 0, 360, 24, col)
		line(P(-0.55, 0), P(0.55, 0), 6)
		line(P(0, -0.55), P(0, 0.55), 6)
	case glyphJam: // a ring struck through
		rl.DrawRing(P(0, 0), u*0.62-grow/2, u*0.92+grow/2, 0, 360, 24, col)
		line(P(-1, 1), P(1, -1), 6)
	case glyphFactoryBotUp:
		dot(P(0, 0.55), 0.42*u)
		poly(7, P(-0.75, -0.1), P(0, -0.85), P(0.75, -0.1))
	case glyphRank:
		poly(6, P(-0.9, 0.1), P(0, -0.8), P(0.9, 0.1))
		poly(6, P(-0.9, 0.85), P(0, -0.05), P(0.9, 0.85))
	case glyphTorpedo:
		poly(6, P(0, 0.9), P(0, -0.95))
		poly(6, P(-0.5, -0.4), P(0, -0.95), P(0.5, -0.4))
		poly(5, P(-1, 0.45), P(-0.5, 0.15), P(0, 0.45), P(0.5, 0.15), P(1, 0.45))
	case glyphBurst:
		for i := range 4 {
			a := float64(i) * math.Pi / 4
			x, y := float32(math.Cos(a)), float32(math.Sin(a))
			line(P(-x, -y), P(x, y), 5)
		}
	case glyphCrown:
		line(P(-1, 0.75), P(1, 0.75), 6)
		triangle(P(-1.1, -0.65), P(-0.95, 0.5), P(-0.1, 0.5), col)
		triangle(P(0, -1.05), P(-0.6, 0.5), P(0.6, 0.5), col)
		triangle(P(1.1, -0.65), P(0.1, 0.5), P(0.95, 0.5), col)
		if grow > 0 {
			line(P(-1.1, -0.65), P(-0.95, 0.5), 1)
			line(P(0, -1.05), P(-0.6, 0.5), 1)
			line(P(0, -1.05), P(0.6, 0.5), 1)
			line(P(1.1, -0.65), P(0.95, 0.5), 1)
		}
	case glyphNozzle:
		poly(7, P(-0.95, 0.05), P(-0.38, 0.95), P(0.38, 0.95), P(0.95, 0.05))
		triangle(P(0, -1.2), P(-0.46, 0.3), P(0.46, 0.3), col)
		line(P(0, 0.25), P(0, 0.5), 9)
		if grow > 0 {
			line(P(0, -1.2), P(-0.46, 0.3), 1)
			line(P(0, -1.2), P(0.46, 0.3), 1)
		}
	case glyphCargo:
		poly(6, P(-0.72, 0.3), P(-0.72, -0.62), P(0.72, -0.62), P(0.72, 0.3))
		rl.DrawRectangleV(rl.NewVector2(cx-0.34*u-grow/2, cy-0.1*u-grow/2), rl.NewVector2(0.68*u+grow, 0.68*u+grow), col)
	case glyphCarried:
		line(P(-0.9, 0), P(0.9, 0), 4)
		triangle(P(0, -0.8), P(-0.6, 0), P(0.6, 0), col)
		triangle(P(0, 0.8), P(0.6, 0), P(-0.6, 0), col)
		dot(P(-1.05, 0), 5)
		dot(P(1.05, 0), 5)
	case glyphQuestion:
		rl.DrawRing(P(0, -0.45), u*0.3-grow/2, u*0.75+grow/2, -200, 90, 24, col)
		line(P(0, 0.25), P(0, 0.45), 8)
		dot(P(0, 1.0), 5)
	case glyphStar:
		var pts [10]rl.Vector2
		for i := range pts {
			r, a := 1.2, -math.Pi/2+float64(i)*math.Pi/5
			if i%2 == 1 {
				r = 0.55
			}
			pts[i] = P(float32(math.Cos(a)*r), float32(math.Sin(a)*r))
		}
		for i := range pts {
			triangle(P(0, 0), pts[i], pts[(i+1)%10], col)
		}
	}
}

// drawStrategicIcons draws an icon over every visible unit and structure, and
// every G8 ghost, that has one (markIcons). Structures
// go first so units sit on top; selected ones get a ring.
func (a *App) drawStrategicIcons(alpha float64) {
	in := &a.input
	if len(in.projected) != len(a.units) {
		return
	}
	cam := a.camView()
	camera := a.camera3D()
	b := &a.overlay
	b.reset()
	always, limit, k := a.settings.Gameplay.UnitIcons == unitIconsAlways, a.iconLimit(), a.iconScale()
	for i := range a.ghosts { // faded, under everything else
		v := &a.ghosts[i]
		if v.state.Body != a.focus || iconBehind(cam, v.center) {
			continue
		}
		share := 1.0
		if !always {
			share = iconShare(cam.Pos.Dist(v.center), limit)
		}
		if share == 0 {
			continue
		}
		if c, r := a.bodyPos(v.state.Body, alpha), a.bodyRadius(v.state.Body); hiddenByBody(cam.Pos, v.center, c, r) {
			continue
		}
		if cell, ok := a.stratIcons.cell(v.state.Def); ok {
			p := rl.GetWorldToScreen(vec(v.center), camera)
			tint := iconGhostTint(v.state.Owner)
			tint.A = faded(tint.A, share)
			b.add(overlayUnit{X: p.X, Y: p.Y, Size: float32(iconSide(&v.info) * k), Cell: float32(cell), Tint: tint})
		}
	}
	shows := func(i int) bool { v := &a.units[i]; return v.icon > 0 && in.projected[i].Visible && !travels(&v.state) }
	for i := range a.units { // the rings of a crowd lie under all of its icons, or they would hide them
		if v, p := &a.units[i], &in.projected[i]; a.decals.picked[i] && v.iconic() && shows(i) {
			size := float32(v.iconPx)
			b.add(overlayUnit{X: float32(p.Screen.X), Y: float32(p.Screen.Y), Ring: max(size*0.62, 7)})
		}
	}
	for pass := 0; pass < 2; pass++ {
		for i := range a.units {
			v := &a.units[i]
			p := &in.projected[i]
			if !shows(i) || (v.info.Kind == protocol.DefStructure) != (pass == 0) {
				continue
			}
			size := float32(v.iconPx)
			u := overlayUnit{X: float32(p.Screen.X), Y: float32(p.Screen.Y), Tint: iconTint(v.state.Owner)}
			u.Tint.A = iconAlpha(255)
			if v.state.Built < 1 {
				u.Tint.A = iconAlpha(ghostAlpha + 40)
			}
			u.Tint.A = faded(u.Tint.A, v.icon)
			if k, ok := a.stratIcons.cell(v.state.Def); ok {
				u.Size, u.Cell = size, float32(k)
			} else {
				rl.DrawCircleV(rl.NewVector2(u.X, u.Y), size/3, u.Tint)
			}
			if v.iconAlone(p.Radius) && iconBarVisible(v.state) {
				u.iconBar(size, healthBarFraction(v.state))
			}
			b.add(u)
		}
	}
	b.draw(a.stratIcons.rt.Texture)
}

// iconBar (I4) gives the unit a health bar just under an icon size px wide: a
// dark frame and a green-to-red fill.
func (u *overlayUnit) iconBar(size float32, f float64) {
	w, h := iconBarSize(float64(size))
	left, top := float32(math.Round(float64(u.X-w/2))), float32(math.Round(float64(u.Y+size/2+1)))
	u.bar(left, top, w, h, iconBarFill(w, f), 220, healthColor(f))
}

// faded is the opacity a when only a share of it shows.
func faded(a uint8, share float64) uint8 { return uint8(float64(a)*share + 0.5) }

func iconBehind(cam camView, p mathx.Vec3) bool { return cam.Pos.Sub(p).Dot(cam.Forward) >= 0 }

func iconGhostTint(o protocol.PlayerID) rl.Color {
	c := ghostTint(o)
	c.A = iconAlpha(c.A)
	return c
}
