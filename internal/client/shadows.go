package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit and structure shadows (S2): a soft dark blob painted on the terrain
// under each one with the V1 decal helpers, pushed away from the sun and
// faded out on the night side (no direct light, no shadow). One decalBatch
// per frame. Pure math first; the draw is at the bottom.

const (
	shadowRadiusUnit   = 1.5 // blob radius / def footprint radius
	shadowRadiusStruct = 1.3
	shadowRadiusAir    = 0.6  // air units: small blob on the ground below
	shadowAlpha        = 0.6  // peak opacity with the sun overhead
	shadowAlphaAir     = 0.5  // air units' share of that
	shadowOffsetK      = 0.6  // blob shift, in blob radii, at a grazing sun
	shadowFadeLo       = 0.0  // n.L at which the shadow is gone ...
	shadowFadeHi       = 0.25 // ... and fully there
	shadowSegments     = 14   // rim samples per blob
)

// shadowBlob is a unit's blob: radius and shift away from the sun in ground
// units, peak alpha 0..1, and the unit tangent direction of the shift.
type shadowBlob struct {
	radius, offset, alpha float64
	away                  mathx.Vec3
}

// shadowFor computes the blob of def d at a spot with surface normal up and
// unit direction sunDir toward the sun. Air units get a small, faint blob
// (the ground is far below them).
func shadowFor(d protocol.DefInfo, up, sunDir mathx.Vec3) shadowBlob {
	r := d.Radius
	if r <= 0 {
		r = fallbackRadius
	}
	k, a := shadowRadiusUnit, shadowAlpha
	switch {
	case d.Layer == protocol.LayerAir:
		k, a = shadowRadiusAir, shadowAlpha*shadowAlphaAir
	case d.Kind == protocol.DefStructure:
		k = shadowRadiusStruct
	}
	dn := up.Dot(sunDir)
	away := sunDir.Sub(up.Scale(dn)).Scale(-1) // tangent, away from the sun
	var off float64
	if l := away.Len(); l > 1e-9 {
		away = away.Scale(1 / l)
		off = shadowOffsetK * r * k * l // l = sine of the sun's zenith angle
	} else {
		away = mathx.Vec3{}
	}
	return shadowBlob{radius: r * k, offset: off, alpha: a * smoothstep(shadowFadeLo, shadowFadeHi, dn), away: away}
}

// blob adds a soft disc (dark center, transparent rim) projected onto the
// surface around the planet-local point center; origin moves it to world.
func (b *decalBatch) blob(surf surfaceFunc, origin, center mathx.Vec3, radius float64, n int, alpha uint8) {
	b.in = projectCircleInto(b.in[:0], surf, center, radius, n)
	c := origin.Add(projectPoint(surf, center))
	mid, rim := rl.NewColor(0, 0, 0, alpha), rl.NewColor(0, 0, 0, 0)
	for i := range n {
		j := (i + 1) % n
		b.verts = append(b.verts, c, origin.Add(b.in[i]), origin.Add(b.in[j]))
		b.cols = append(b.cols, mid, rim, rim)
	}
}

var shadowDecals decalBatch

// drawShadows paints a blob under every unit that stands on terrain, before
// the units themselves (decals write no depth).
func (a *App) drawShadows(alpha float64) {
	b := &shadowDecals
	b.reset()
	sun := sunPosition(a.curr)
	for i := range a.units {
		v := &a.units[i]
		if v.state.Body == 0 || v.info.Layer == protocol.LayerOrbital {
			continue
		}
		surf := a.surfaceOf(v.state.Body)
		if surf == nil {
			continue
		}
		sb := shadowFor(v.info, v.up, sunDirAt(sun, v.ground))
		if sb.alpha < 0.01 {
			continue
		}
		origin := a.bodyPos(v.state.Body, alpha)
		center := v.ground.Sub(origin).Add(sb.away.Scale(sb.offset))
		b.blob(surf, origin, center, sb.radius*buildScale(v.state.Built), shadowSegments, uint8(255*sb.alpha))
	}
	b.draw(a.camView().Pos)
}
