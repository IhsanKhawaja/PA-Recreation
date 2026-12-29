package client

import (
	"fmt"
	"math"
	"slices"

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
	z, ok := landingZoneOf(a.curr.Landing, localPlayer)
	if !ok {
		return
	}
	a.leaveSystemView()
	if z.Body != a.focus {
		a.setFocus(z.Body)
	}
	a.cam.Dir = vec(z.Center.Norm())
	a.cam.orthonormalize()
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
	a.leaveSystemView()
	a.FocusOwnCommander(true)
	a.play(sfxBlast, 0.8)
}

// landingInput replaces handleInput during the phase: a click or Enter chooses
// a spot. The camera keeps working.
func (a *App) landingInput() {
	a.input.enterSpectator()
	z, ok := landingZoneOf(a.curr.Landing, localPlayer)
	if !ok {
		return
	}
	for _, k := range a.pressed {
		if slices.Contains(a.keys.ActionsFor(k), ActConfirm) {
			a.pending = append(a.pending, landCommand(localPlayer, z.Body, z.Spot))
		}
	}
	if h := a.hover; h.ok && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		if ok, _ := landingCheck(z, h.planet.loc, h.planet.body, h.local); ok {
			a.pending = append(a.pending, landCommand(localPlayer, h.planet.body, h.local))
		}
	}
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
	if z, ok := landingZoneOf(a.curr.Landing, localPlayer); ok {
		surf, origin := a.surfaceOf(z.Body), a.bodyPos(z.Body, alpha)
		d := cam.Dist(origin.Add(z.Center))
		w := 1.8 * decalWidth(d, 2.5, 0.8)
		b.ring(surf, origin, z.Center, z.Radius, w, decalMaxPoints, teamColors[int(z.Player)%len(teamColors)])
		b.ring(surf, origin, z.Spot, foot, w*0.7, 40, selectColor)
		b.ring(surf, origin, z.Spot, foot*0.4, w*0.7, 24, selectColor)
		up := z.Spot.Norm()
		rl.DrawLine3D(vec(origin.Add(z.Spot)), vec(origin.Add(z.Spot).Add(up.Scale(40))), selectColor)
		if h := a.hover; h.ok {
			col := ghostBad
			if ok, _ := landingCheck(z, h.planet.loc, h.planet.body, h.local); ok {
				col = ghostOK
			}
			col.A = 255
			b.ring(a.surfaceOf(h.planet.body), a.bodyPos(h.planet.body, alpha), h.local, foot, w, 40, col)
		}
	}
	b.draw(cam)
}

// drawLandingBanner draws what to do, the time left and, beside the cursor,
// why a spot won't do (2D pass).
func (a *App) drawLandingBanner() {
	z, ok := landingZoneOf(a.curr.Landing, localPlayer)
	if !ok {
		return
	}
	title, sub := landingText(z, keyName(a.keys.Key(ActConfirm)))
	secs := fmt.Sprint(landingSeconds(a.curr.Landing.TicksLeft, a.cfg.TickRate))
	const size, small, count, pad = 30, 19, 46, 20
	tw, cw := max(faceWidth(faceBold, title, size), measureText(sub, small)), faceWidth(faceBold, "00", count)
	bw, bh := tw+cw+4*pad+16, int32(size+small+2*pad+8)
	x, y := (int32(rl.GetScreenWidth())-bw)/2, int32(px(78)+10)
	box := boxAt(float64(x), float64(y), float64(bw), float64(bh))
	armorPlate(box, shapeCut, paintDark, 18, 16, rl.White)
	armorLamp(boxAt(box.Min.X+12, box.Min.Y+18, 5, float64(bh-36)), teamColors[int(localPlayer)%len(teamColors)])
	faceText(faceBold, title, x+pad+10, y+pad-2, size, rl.White)
	drawText(sub, x+pad+10, y+pad+size+6, small, armorDim)
	col := rl.White
	if a.curr.Landing.TicksLeft <= 10*a.cfg.TickRate {
		col = armorWarn
	}
	clock := boxAt(box.Max.X-float64(cw)-2*pad, box.Min.Y+12, float64(cw)+pad+4, float64(bh-24))
	armorWell(clock, false)
	textMid(faceBold, secs, int32((clock.Min.X+clock.Max.X)/2), y+(bh-count)/2+2, count, col)
	if h := a.hover; h.ok && !a.sys.on {
		if ok, why := landingCheck(z, h.planet.loc, h.planet.body, h.local); !ok {
			m := mousePt()
			shadowText(faceBody, why, int32(math.Min(m.X+16, float64(rl.GetScreenWidth()-int(measureText(why, 16))-8))), int32(m.Y)+16, 16, warnCol)
		}
	}
}
