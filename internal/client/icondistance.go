package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Which units have an icon, and how large it is. As in Titans, an icon is a
// small mark of one size at every zoom, and it lies on the model, which stays:
// from near by the icon is a badge in the middle of it, from far away it covers
// it. It comes when the camera is a certain distance from the unit ("Icon
// Display Distance"), long before the model is too small to see, or always, or
// never ("Show Unit Icons"). Distances are world units, so neither the planet's
// size nor the zoom's range matters.

const (
	iconDist = 260.0 // how far from the camera every unit gets its icon
	iconBack = 0.94  // it goes again at this fraction of the distance, so none flickers at the limit
	iconFade = 0.18  // seconds an icon takes to come or go
)

// iconDistRange is the setting's range, a factor on the distance.
var iconDistRange = [2]float64{0.5, 3}

// iconSizeRange is the setting's range, a factor on every icon's side.
var iconSizeRange = [2]float64{0.75, 2}

// The side of an icon, in pixels of a window 1200 high (hudScale). Titans gives
// every kind a picture of its own size, 16 pixels for a small bot and 48 for a
// titan in orbit. These follow its proportions, a little larger for larger units
// and more for the flatter shapes, which look smaller, but are 1.3 times as
// large: our white marks are a smudge at Titans' own size.
const (
	iconBase   = 18.0
	iconGrow   = 1.1 // for each world unit of radius
	iconAir    = 1.2
	iconNaval  = 1.3
	iconOrbit  = 1.4
	iconCmdrPx = 40.0
	iconMostPx = 62.0
)

// iconSide is the side of d's icon at scale 1.
func iconSide(d *protocol.DefInfo) float64 {
	if d.ID == defs.Commander {
		return iconCmdrPx
	}
	px := iconBase + float64(iconGrow*d.Radius)
	if d.Kind != protocol.DefStructure {
		switch d.Layer {
		case protocol.LayerAir:
			px *= iconAir
		case protocol.LayerNaval:
			px *= iconNaval
		case protocol.LayerOrbital:
			px *= iconOrbit
		}
	}
	return math.Min(px, iconMostPx)
}

// iconMemory is whether a unit was an icon in the last frame, and how much of
// it had faded in.
type iconMemory struct {
	id    protocol.EntityID
	on    bool
	shown float64
}

// farIcons is the memories of this frame and the last, by ID.
type farIcons struct{ was, next []iconMemory }

// step is the memory after dt seconds for a unit dist away whose limit is
// limit. known is whether there is one from the last frame: a new unit is what
// it is at once.
func (m iconMemory) step(known bool, dist, limit, dt float64) iconMemory {
	if m.on {
		m.on = dist >= limit*iconBack
	} else {
		m.on = dist >= limit
	}
	switch {
	case !known && m.on:
		m.shown = 1
	case !known:
		m.shown = 0
	case m.on:
		m.shown = math.Min(1, m.shown+dt/iconFade)
	default:
		m.shown = math.Max(0, m.shown-dt/iconFade)
	}
	return m
}

// iconShare is step for what remembers nothing, a building remembered from an
// earlier look: it stands still.
func iconShare(dist, limit float64) float64 {
	return mathx.Clamp((dist-limit*iconBack)/(limit-limit*iconBack), 0, 1)
}

// iconic reports whether v has an icon to the player, and is clicked as one.
func (v *unitView) iconic() bool { return v.icon >= 0.5 }

// iconBare is how far the model has to stand out around its icon, as a share of
// the icon, to keep the health bar over it.
const iconBare = 1.25

// iconAlone reports whether v, whose model is radius pixels on the screen, is
// hardly more than its icon: that has the health bar then.
func (v *unitView) iconAlone(radius float64) bool {
	return v.iconic() && radius < iconBare*v.iconPx/2
}

// iconsOn is whether there are icons in this picture at all.
func (a *App) iconsOn() bool {
	return a.sys.mix < 0.3 && !a.menuOn() && a.lookCam == nil && a.settings.Gameplay.UnitIcons != unitIconsNever
}

// markIcons sets the icon of every unit for the camera as it stands now, dt
// seconds after the last time. Both lists are sorted by ID.
func (a *App) markIcons(dt float64) {
	if !a.iconsOn() {
		for i := range a.units {
			a.units[i].icon = 0
		}
		a.icon.was = a.icon.was[:0]
		return
	}
	pos, always := a.camView().Pos, a.settings.Gameplay.UnitIcons == unitIconsAlways
	limit, k := a.iconLimit(), a.iconScale()
	was, next := a.icon.was, a.icon.next[:0]
	j := 0
	for i := range a.units {
		v := &a.units[i]
		id := v.state.ID
		for j < len(was) && was[j].id < id {
			j++
		}
		m, known := iconMemory{id: id}, false
		if j < len(was) && was[j].id == id {
			m, known = was[j], true
		}
		if always {
			m.on, m.shown = true, 1
		} else {
			m = m.step(known, v.center.Dist(pos), limit, dt)
		}
		v.icon, v.iconPx = m.shown, iconSide(&v.info)*k
		next = append(next, m)
	}
	a.icon.was, a.icon.next = next, was
}

// iconScale is how many pixels one of iconSide is, with the player's setting.
func (a *App) iconScale() float64 {
	k := a.hudScale()
	if own := a.settings.Gameplay.IconSize; own > 0 {
		k *= own
	}
	return k
}

// iconLimit is how far from the camera units get their icons, with the
// player's setting; an App made by a test has none.
func (a *App) iconLimit() float64 {
	if k := a.settings.Gameplay.IconDistance; k > 0 {
		return k * iconDist
	}
	return iconDist
}

// iconPick returns the enemy whose icon lies under the ray from the camera, -1
// if none. Icons lie over everything else, and where they overlap the one
// whose middle is nearest counts, as for a click (pickAt). Friends are left to
// pickUnit: their icons cover so much ground that an army could hardly be sent
// anywhere near them without following one.
func (a *App) iconPick(origin, dir mathx.Vec3) int {
	best, bestOff := -1, math.Inf(1)
	forward := a.camView().Forward
	perPx := math.Tan(float64(a.camera3D().Fovy)*math.Pi/360) * 2 / float64(max(rl.GetScreenHeight(), 1)) // world units at distance 1
	radius := a.bodyRadius(a.focus)
	for i := range a.units {
		v := &a.units[i]
		if !v.iconic() || !hostile(v.state.Owner, localPlayer) || v.off || v.state.Aboard != 0 || v.state.Body != a.focus {
			continue
		}
		to := v.center.Sub(origin)
		depth := to.Dot(forward)
		if depth <= 0 {
			continue
		}
		off := to.Sub(dir.Scale(depth/dir.Dot(forward))).Len() / (depth * perPx) // pixels
		if off < bestOff && off <= v.iconPx/2 && !hiddenByBody(origin, v.center, v.center.Sub(v.local), radius) {
			best, bestOff = i, off
		}
	}
	return best
}
