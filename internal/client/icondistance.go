package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Which units show as icons, and how large. Every unit goes by its own
// distance from the camera, as in Titans ("Icon Display Distance"): in a view
// toward the horizon the near ones are models and the far ones icons. All
// distances are world units, so neither the planet's size nor the zoom's range
// matters.

const (
	// iconDist is how far away a unit becomes an icon. Up to a radius of
	// iconDistRadius they all do there, so that an army of bots and tanks
	// changes as one. Larger ones go by the root of their size: they are told
	// apart from farther away, but even titans turn into icons before the
	// whole planet is in view.
	iconDist       = 620.0
	iconDistRadius = 7.5

	iconBack = 0.94 // it is a model again at this fraction of the distance, so none flickers at the limit
	iconFade = 0.18 // seconds an icon takes to come or go
)

// iconDistRange is the setting's range, a factor on every distance.
var iconDistRange = [2]float64{0.5, 2}

// iconLimit is how far from the camera d becomes an icon, at k times the
// standard distance (Settings > Graphics > Icon distance).
func iconLimit(d *protocol.DefInfo, k float64) float64 {
	return k * iconDist * math.Sqrt(math.Max(d.Radius/iconDistRadius, 1))
}

// Icon size, in pixels of a window 800 high: small while the camera is low, a
// little larger the higher it gets, so that they stay readable when the models
// are gone. It is the same for near and far units of one picture.
const (
	iconMinPx       = 16.0
	iconMaxPx       = 26.0
	iconLowAlt      = 300.0  // up to this height above the ground they are smallest
	iconHighAlt     = 2400.0 // and from here on largest
	iconStructScale = 1.2
	iconCmdrScale   = 1.4
)

// iconPxAt is the side of a unit's icon for a camera alt above the ground.
func iconPxAt(alt float64) float64 {
	t := mathx.Clamp(math.Log(math.Max(alt, 1)/iconLowAlt)/math.Log(iconHighAlt/iconLowAlt), 0, 1)
	return iconMinPx + float64(t*(iconMaxPx-iconMinPx))
}

// iconScreenPx is the side of d's icon where a unit's is unit pixels.
func iconScreenPx(d *protocol.DefInfo, unit float64) float64 {
	switch {
	case d.ID == defs.Commander:
		return unit * iconCmdrScale
	case d.Kind == protocol.DefStructure:
		return unit * iconStructScale
	}
	return unit
}

// iconMemory is whether a unit was an icon in the last frame, and how much of
// it had faded in.
type iconMemory struct {
	id    protocol.EntityID
	on    bool
	shown float64
}

// farIcons is this frame's icons: a unit's size, and the memories by ID.
type farIcons struct {
	px        float64
	was, next []iconMemory
}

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

// iconic reports whether v is an icon to the player: it is clicked as one, and
// its health bar is the icon's.
func (v *unitView) iconic() bool { return v.icon >= 0.5 }

// iconsOn is whether there are icons in this picture at all.
func (a *App) iconsOn() bool { return a.sys.mix < 0.3 && !a.menuOn() && a.lookCam == nil }

// markIcons sets unitView.icon of every unit for the camera as it stands now,
// dt seconds after the last time, and the size of this frame's icons. Both
// lists are sorted by ID.
func (a *App) markIcons(alpha, dt float64) {
	if !a.iconsOn() {
		for i := range a.units {
			a.units[i].icon = 0
		}
		a.icon.was = a.icon.was[:0]
		return
	}
	pos, always := a.camView().Pos, a.settings.Graphics.AlwaysIcons
	a.icon.px = a.unitIconPx(pos, alpha)
	k := a.iconFactor()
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
			m = m.step(known, v.center.Dist(pos), iconLimit(&v.info, k), dt)
		}
		v.icon = m.shown
		next = append(next, m)
	}
	a.icon.was, a.icon.next = next, was
}

// iconFactor is the player's setting; an App made by a test has none.
func (a *App) iconFactor() float64 {
	if k := a.settings.Graphics.IconDistance; k > 0 {
		return k
	}
	return 1
}

// unitIconPx is the side of a unit's icon in this window, seen from pos.
func (a *App) unitIconPx(pos mathx.Vec3, alpha float64) float64 {
	alt := pos.Dist(a.bodyPos(a.focus, alpha)) - a.bodyRadius(a.focus)
	return iconPxAt(alt) * a.hudScale() * 1.5 // hudScale is 2/3 in a window 800 high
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
		if off < bestOff && off <= iconScreenPx(&v.info, a.icon.px)/2 && !hiddenByBody(origin, v.center, v.center.Sub(v.local), radius) {
			best, bestOff = i, off
		}
	}
	return best
}
