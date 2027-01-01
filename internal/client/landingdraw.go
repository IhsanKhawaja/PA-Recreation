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
// whole zone fits on the screen. Over a team's it is farther out, up to teamViewMost.
const (
	landingView  = 1.85
	teamViewMost = 2.7
)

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
	over, dist := teamView(z, a.curr.Landing.Zones, a.bodyRadius(z.Body))
	a.lookAt(over)
	a.cam.Dist = mathx.Clamp(dist*a.bodyRadius(z.Body), a.cam.MinDist, a.cam.MaxDist)
}

// showTeam flies to where the own team lands on the planet that the player has chosen.
func (a *App) showTeam(secs float64) {
	if z, ok := landingZoneOf(a.curr.Landing, localPlayer); ok {
		over, dist := teamView(z, a.curr.Landing.Zones, a.bodyRadius(z.Body))
		a.moveCamera(z.Body, over, dist, secs)
	}
}

// leaveSystemView brings the camera back to the planet.
func (a *App) leaveSystemView() {
	if a.sys.on {
		a.setSystemView(false)
	}
}

// noteLanding turns to the commander once everybody has landed.
func (a *App) noteLanding(prev, curr protocol.Snapshot) {
	a.noteDrop(&prev.Landing, &curr.Landing) // drop.go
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
				a.podDown(u, floor, curr.Tick)
			}
		}
	}
	a.podAt = curr.Tick
	a.updateFog(true)
	a.stopCamera()
	a.leaveSystemView()
	a.FocusOwnCommander(true)
	a.leanBack()
	a.play(sfxBlast, 0.8)
	a.play(sfxStomp, 0.9)
}

// landingInput replaces handleInput during the phase: a click or Enter chooses
// a spot. The camera keeps working.
func (a *App) landingInput() {
	a.input.enterSpectator()
	if DemoLand != nil {
		a.pending = append(a.pending, DemoLand(a.curr)...)
	}
	zones := landingZones(a.curr.Landing, localPlayer)
	z, ok := zoneOn(zones, a.focus)
	if !ok {
		return
	}
	if a.curr.Landing.Stage != protocol.LandingChoice { // too late; the camera is free all the same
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
	if !a.lookOn() {
		a.plainPods(alpha) // drop.go
	}
	b := &landingDecals
	b.reset()
	cam := a.camView().Pos
	foot := a.catalog[commanderDef].Radius
	zones := landingZones(a.curr.Landing, localPlayer)
	choosing := a.curr.Landing.Stage == protocol.LandingChoice
	for _, z := range a.curr.Landing.Zones { // the player's, and the allies'; an onlooker's are everybody's
		own := z.Player == localPlayer && z.Seat == localSeat || onlooker
		if z.Body != a.focus || !choosing && !z.Chosen {
			continue
		}
		surf, origin := a.surfaceOf(z.Body), a.bodyPos(z.Body, alpha)
		w := 1.8 * decalWidth(cam.Dist(origin.Add(z.Center)), 2.5, 0.8)
		col, spot := teamColors[int(z.Player)%len(teamColors)], selectColor
		if !own {
			spot = col
		}
		if choosing {
			ring := col
			if !own {
				ring.A = 150
			}
			if z.Seat == 0 || own { // an army's are one and the same place
				b.ring(surf, origin, z.Center, z.Radius, w, decalMaxPoints, ring)
			}
		}
		if !own && !z.Chosen {
			continue // only offered to them
		}
		b.ring(surf, origin, z.Spot, foot, w*0.7, 40, spot)
		b.ring(surf, origin, z.Spot, foot*0.4, w*0.7, 24, spot)
		if !choosing { // it closes in until the commander is there
			b.ring(surf, origin, z.Spot, foot*(1+5*landingLeft(&a.curr.Landing, alpha)), w, 48, col)
		}
		if a.curr.Landing.Stage != protocol.LandingDrop {
			up := z.Spot.Norm()
			rl.DrawLine3D(vec(origin.Add(z.Spot)), vec(origin.Add(z.Spot).Add(up.Scale(40))), spot)
		}
	}
	if h := a.hover; h.ok && !watching && choosing {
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
	if !a.sys.on {
		a.drawLandingNames()
	}
	if a.curr.Landing.Stage != protocol.LandingChoice {
		a.drawCountdown()
		return
	}
	title, sub := landingText(z, zones)
	if watching {
		title, sub = "THE PLAYERS ARE LANDING", ""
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
	bw, bh := tw+cw+4*pad+16, int32(size+2*pad)
	if sub != "" {
		bh += small + 8
	}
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
	return measureText(name, zoneChipPx) + measureText(metal, zoneChipPx-3) + 36 + int32(len(alliesOn(a.curr.Landing, z.Body, localPlayer))*chipDot)
}

// chipDot is the room for each ally who has chosen a planet, on its button.
const chipDot = 16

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
	for i, p := range alliesOn(a.curr.Landing, z.Body, localPlayer) {
		at := boxAt(r.Max.X-float64((i+1)*chipDot)-6, (r.Min.Y+r.Max.Y)/2-5, 10, 10)
		visorBar(at, teamColors[int(p)%len(teamColors)])
	}
}

// drawLandingNames writes over each place on the planet in view who lands there: the allies,
// and once nobody can choose any more the player too.
func (a *App) drawLandingNames() {
	cam := a.camera3D()
	eye := mvec(cam.Position).Sub(a.bodyPos(a.focus, 1))
	var drawn []screenRect
	for _, z := range a.curr.Landing.Zones {
		own := z.Player == localPlayer && z.Seat == localSeat && !watching
		if !own && !z.Chosen && (z.Player == localPlayer || z.Seat > 0) { // one name over the place is enough
			continue
		}
		if z.Body != a.focus || own && (!hasMates(&a.curr) || a.curr.Landing.Stage == protocol.LandingDrop) || a.curr.Landing.Stage != protocol.LandingChoice && !z.Chosen {
			continue
		}
		at := z.Spot
		if !z.Chosen {
			at = z.Center
		}
		if at.Norm().Dot(eye) < at.Len() { // on the other side of the planet
			continue
		}
		p := rl.Vector2Scale(rl.GetWorldToScreen(vec(at.Add(a.bodyPos(a.focus, 1))), cam), float32(1/zoom))
		name, col := personName(z.Player, z.Seat), teamColors[int(z.Player)%len(teamColors)]
		if own && playerNames[z.Player] == "" {
			name = "You"
		}
		const size = 18
		w := float64(faceWidth(faceBold, name, size))
		r := above(drawn, boxAt(float64(p.X)-w/2-14, float64(p.Y)-58, w+28, 28))
		drawn = append(drawn, r)
		visorKey(r, keyState{on: z.Chosen})
		visorBar(boxAt(r.Min.X+5, r.Min.Y+6, 4, 16), col)
		faceText(faceBold, name, int32(r.Min.X)+17, int32(r.Min.Y)+4, size, rl.White)
	}
}

// above is r, moved up until it covers none of drawn: partners land next to each other.
func above(drawn []screenRect, r screenRect) screenRect {
	for i := 0; i < len(drawn); i++ {
		if d := drawn[i]; r.Min.X < d.Max.X && d.Min.X < r.Max.X && r.Min.Y < d.Max.Y && d.Min.Y < r.Max.Y {
			h := r.Max.Y - r.Min.Y
			r.Max.Y = d.Min.Y - 3
			r.Min.Y, i = r.Max.Y-h, -1 // and from the start again
		}
	}
	return r
}

// drawCountdown is the seconds until the commanders drop, large, each with a small jump. They
// need no words, and while the pods fall there is nothing to read at all.
func (a *App) drawCountdown() {
	l := &a.curr.Landing
	if l.Stage != protocol.LandingCountdown {
		return
	}
	left := (float64(l.TicksLeft) + 1 - a.acc*float64(a.cfg.TickRate)) / float64(a.cfg.TickRate)
	n := int(math.Ceil(left - 1e-9))
	since := float64(n) - left // since this number came up
	size := int32(110 * (1 + 0.35*math.Exp(-9*since)))
	col := rl.White
	if n <= 3 {
		col = visorWarn
	}
	col.A = uint8(255 * (1 - 0.55*smoothstep(0.6, 1, since)))
	s, x, y := fmt.Sprint(max(n, 1)), int32(winW()/2), int32(winH()*0.15)
	shadowText(faceBold, s, x-faceWidth(faceBold, s, size)/2, y-size/2, size, col)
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
