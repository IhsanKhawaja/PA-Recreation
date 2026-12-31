package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The landing phase (G12): the raylib side of landing.go.

// landingView is how far out the camera hangs over the zone, in body radii: the
// whole zone fits on the screen.
const landingView = 1.85

// focusZone puts the camera over the local player's landing zone.
func (a *App) focusZone() {
	if z, ok := landingZoneOf(a.curr.Landing, localPlayer); ok {
		a.lookAtZone(z)
	}
}

func (a *App) lookAtZone(z protocol.LandingZone) {
	a.stopCamera()
	a.leaveSystemView()
	if z.Body != a.focus {
		a.setFocus(z.Body)
	}
	a.lookAt(z.Center)
	a.cam.Dist = mathx.Clamp(landingView*a.bodyRadius(z.Body), a.cam.MinDist, a.cam.MaxDist)
}

// leaveSystemView brings the camera back to the planet.
func (a *App) leaveSystemView() {
	if a.sys.on {
		a.setSystemView(false)
	}
}

// noteLanding turns to the commander once everybody has landed.
func (a *App) noteLanding(prev, curr protocol.Snapshot) {
	if !prev.Landing.On || curr.Landing.On || a.menuOn() {
		return
	}
	if a.lookOn() {
		a.look.arrive()
		for i := range curr.Units {
			if u := &curr.Units[i]; u.Def == commanderDef {
				floor, ok := a.ground(u.Body, u.Pos)
				if !ok {
					floor = u.Pos.Len()
				}
				a.look.fx.touchdown(u.Body, u.Pos, a.unitRadius(u.Def), floor, a.slopeAt(u.Body, u.Pos))
			}
		}
	}
	a.updateFog(true)
	a.stopCamera()
	a.leaveSystemView()
	a.FocusOwnCommander(true)
	a.play(sfxBlast, 0.8)
}

// landingInput replaces handleInput during the phase: a click or Enter chooses
// a spot. The camera keeps working.
func (a *App) landingInput() {
	a.input.enterSpectator()
	zones := landingZones(a.curr.Landing, localPlayer)
	z, ok := zoneOn(zones, a.focus)
	if !ok {
		return
	}
	for _, k := range a.pressed {
		if to, ok := landingKey(zones, int(k-rl.KeyZero)); ok && k >= rl.KeyZero && k <= rl.KeyNine {
			a.lookAtZone(to)
			return
		}
		if slices.Contains(a.keys.ActionsFor(k), ActConfirm) {
			a.pending = append(a.pending, landCommand(localPlayer, z.Body, z.Spot))
		}
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		for _, b := range a.landingAt {
			if b.box.contains(mousePt()) {
				a.lookAtZone(b.zone)
				return
			}
		}
		if a.banner.contains(mousePt()) {
			return
		}
	}
	if h := a.hover; h.ok && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		z, _ := zoneOn(zones, h.planet.body)
		if ok, _ := landingCheck(z, h.planet.loc, h.planet.body, h.local); ok {
			a.pending = append(a.pending, landCommand(localPlayer, h.planet.body, h.local))
		}
	}
}

// zoneButton is where something on the screen goes to a landing zone.
type zoneButton struct {
	box  screenRect
	zone protocol.LandingZone
}

var landingDecals decalBatch

// drawLanding paints the player's zone on the ground, the spot chosen or offered, and
// the commander's footprint under the cursor (3D pass).
func (a *App) drawLanding(alpha float64) {
	if !a.curr.Landing.On || a.menuOn() {
		return
	}
	b := &landingDecals
	b.reset()
	cam := a.camView().Pos
	foot := a.catalog[commanderDef].Radius
	zones := landingZones(a.curr.Landing, localPlayer)
	if onlooker { // everybody's
		zones = a.curr.Landing.Zones
	}
	for _, z := range zones {
		surf, origin := a.surfaceOf(z.Body), a.bodyPos(z.Body, alpha)
		d := cam.Dist(origin.Add(z.Center))
		w := 1.8 * decalWidth(d, 2.5, 0.8)
		b.ring(surf, origin, z.Center, z.Radius, w, decalMaxPoints, teamColors[int(z.Player)%len(teamColors)])
		b.ring(surf, origin, z.Spot, foot, w*0.7, 40, selectColor)
		b.ring(surf, origin, z.Spot, foot*0.4, w*0.7, 24, selectColor)
		up := z.Spot.Norm()
		rl.DrawLine3D(vec(origin.Add(z.Spot)), vec(origin.Add(z.Spot).Add(up.Scale(40))), selectColor)
	}
	if h := a.hover; h.ok && !watching {
		if z, ok := zoneOn(zones, h.planet.body); ok {
			col := ghostBad
			if ok, _ := landingCheck(z, h.planet.loc, h.planet.body, h.local); ok {
				col = ghostOK
			}
			col.A = 255
			origin := a.bodyPos(h.planet.body, alpha)
			w := 1.8 * decalWidth(cam.Dist(origin.Add(h.local)), 2.5, 0.8)
			b.ring(a.surfaceOf(h.planet.body), origin, h.local, foot, w, 40, col)
		}
	}
	b.draw(cam)
}

// drawLandingBanner draws what to do, the time left and, beside the cursor,
// why a spot won't do (2D pass).
func (a *App) drawLandingBanner() {
	a.banner, a.landingAt = screenRect{}, a.landingAt[:0]
	zones := landingZones(a.curr.Landing, localPlayer)
	z, ok := zoneOn(zones, a.focus)
	if !ok || a.notYet() {
		return
	}
	title, sub := landingText(z, zones, keyName(a.keys.Key(ActConfirm)))
	if watching {
		title, sub = "THE PLAYERS CHOOSE WHERE TO LAND", "The match begins once all of them have, or when the time is up"
	}
	secs := fmt.Sprint(landingSeconds(a.curr.Landing.TicksLeft, a.cfg.TickRate))
	const size, small, count, pad, chipH, chipGap = 30, 19, 46, 20, 40, 8
	digits := "00"
	if len(zones) > 1 {
		digits = "000"
	}
	if watching { // the buttons are for who lands
		zones = zones[:1]
	}
	tw, cw := max(faceWidth(faceBold, title, size), measureText(sub, small)), faceWidth(faceBold, digits, count)
	bw, bh := tw+cw+4*pad+16, int32(size+small+2*pad+8)
	var chips []float64
	if len(zones) > 1 {
		long := -float64(chipGap)
		for _, z := range zones {
			w := float64(a.zoneChipWidth(z))
			chips = append(chips, w)
			long += w + chipGap
		}
		bw = max(bw, int32(long)+2*pad+16)
	}
	x, y := (int32(winW())-bw)/2, int32(px(78)+10)
	box := boxAt(float64(x), float64(y), float64(bw), float64(bh))
	whole := box
	if len(chips) > 0 {
		whole.Max.Y += chipH + 14
	}
	a.banner = whole.scaled(zoom)
	visorPane(whole, rl.White)
	visorBar(boxAt(box.Min.X+12, box.Min.Y+18, 5, float64(bh-36)), teamColors[int(localPlayer)%len(teamColors)])
	faceText(faceBold, title, x+pad+10, y+pad-2, size, rl.White)
	drawText(sub, x+pad+10, y+pad+size+6, small, visorDim)
	col := rl.White
	if a.curr.Landing.TicksLeft <= 10*a.cfg.TickRate {
		col = visorWarn
	}
	clock := boxAt(box.Max.X-float64(cw)-2*pad, box.Min.Y+12, float64(cw)+pad+4, float64(bh-24))
	textMid(faceBold, secs, int32((clock.Min.X+clock.Max.X)/2), y+(bh-count)/2+2, count, col)
	at := box.Min.X + pad + 10
	for i, w := range chips {
		r := boxAt(at, box.Max.Y, w, chipH)
		at += w + chipGap
		a.drawZoneChip(r, zones[i], zones[i].Body == a.focus && !a.sys.on)
		a.landingAt = append(a.landingAt, zoneButton{r.scaled(zoom), zones[i]})
	}
	if a.sys.on {
		a.drawZoneTags(zones)
		return
	}
	if h := a.hover; h.ok && !watching && !whole.contains(mousePt()) {
		why := ""
		if on, _ := zoneOn(zones, h.planet.body); on.Body != h.planet.body {
			why = "you can't start on this planet"
		} else if ok, no := landingCheck(on, h.planet.loc, h.planet.body, h.local); !ok {
			why = no
		}
		if why != "" {
			m, size := mousePt(), lineSize(16)
			shadowText(faceBody, why, int32(math.Min(m.X+16, winW()-float64(measureText(why, size))-8)), int32(m.Y)+16, size, warnCol)
		}
	}
}

// zoneChipPx is the size of the text on the button of a planet.
const zoneChipPx = 19

// zoneChipText is what stands there: the planet, and how much metal it has.
func (a *App) zoneChipText(z protocol.LandingZone) (name, metal string) {
	name = bodyLabel(z.Body, a.curr)
	name = strings.ToUpper(name[:1]) + name[1:]
	if td, ok := a.terrainOf(z.Body); ok {
		metal = fmt.Sprintf("%d metal", len(td.MetalSpots))
	}
	return name, metal
}

func (a *App) zoneChipWidth(z protocol.LandingZone) int32 {
	name, metal := a.zoneChipText(z)
	return measureText(name, zoneChipPx) + measureText(metal, zoneChipPx-3) + 36
}

// drawZoneChip draws the button that goes to z: in view, chosen, or neither.
func (a *App) drawZoneChip(r screenRect, z protocol.LandingZone, inView bool) {
	visorKey(r, keyState{hot: r.contains(mousePt()), on: inView})
	name, metal := a.zoneChipText(z)
	x, y := int32(r.Min.X)+12, int32(r.Min.Y)+10
	col := rl.White
	if z.Chosen {
		col = ghostOK
		col.A = 255
	}
	drawText(name, x, y, zoneChipPx, col)
	drawText(metal, x+measureText(name, zoneChipPx)+12, y+2, zoneChipPx-3, visorDim)
}

// drawZoneTags names the planets to start on in the view of the whole system: a click on the
// name goes there.
func (a *App) drawZoneTags(zones []protocol.LandingZone) {
	if len(zones) < 2 {
		return
	}
	cam := a.camera3D()
	eye, to := mvec(cam.Position), mvec(cam.Target)
	for _, z := range zones {
		at := a.bodyPos(z.Body, 1)
		if at.Sub(eye).Dot(to.Sub(eye)) <= 0 {
			continue // behind the camera
		}
		p := rl.Vector2Scale(rl.GetWorldToScreen(vec(at), cam), float32(1/zoom))
		name, _ := a.zoneChipText(z)
		w := float64(measureText(name, zoneChipPx)) + 24
		r := boxAt(float64(p.X)-w/2, float64(p.Y)+16, w, 34)
		if a.banner.overlaps(r.scaled(zoom)) {
			continue // its button there is the same
		}
		visorKey(r, keyState{hot: r.contains(mousePt())})
		col := rl.White
		if z.Chosen {
			col = ghostOK
			col.A = 255
		}
		drawText(name, int32(r.Min.X)+12, int32(r.Min.Y)+7, zoneChipPx, col)
		a.landingAt = append(a.landingAt, zoneButton{r.scaled(zoom), z})
	}
}
