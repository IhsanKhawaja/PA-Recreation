package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit and structure light (L2): a soft additive pool on the terrain around
// every unit and structure, painted with the V1 decal helpers in one batch.
// Strong on the night side, faint by day (the inverse of S2's shadow fade).

const (
	lightTile        = 5.0 // about one flat hex tile, planet units
	lightTilesUnit   = 4.0 // pool radius beyond the footprint, in tiles
	lightTilesStruct = 7.0
	lightAirScale    = 0.6   // air units: a smaller pool on the ground below
	lightPeak        = 0.55  // pool center strength at night, 0..1
	lightDayFloor    = 0.12  // share of that left in full daylight
	lightDarkLo      = -0.10 // n.L at which the night side is fully dark ...
	lightDarkHi      = 0.35  // ... and where daylight has taken over
	lightTeamTint    = 0.25  // warm white -> team color
	lightSegments    = 16
)

var lightWarm = [3]float64{255, 225, 170}

// lightRadius is the pool radius of a def: its footprint plus a few tiles,
// more for structures.
func lightRadius(d protocol.DefInfo) float64 {
	r := d.Radius
	if r <= 0 {
		r = fallbackRadius
	}
	switch {
	case d.Layer == protocol.LayerAir:
		return (r + lightTilesUnit*lightTile) * lightAirScale
	case d.Kind == protocol.DefStructure:
		return r + lightTilesStruct*lightTile
	}
	return r + lightTilesUnit*lightTile
}

// lightIntensity is the pool strength 0..1 where the surface normal and sun
// direction have dot product dn: full at night, lightDayFloor by day.
func lightIntensity(dn float64) float64 {
	dark := 1 - smoothstep(lightDarkLo, lightDarkHi, dn)
	return lightPeak * (lightDayFloor + (1-lightDayFloor)*dark)
}

// lightVisible reports whether a unit casts light: your own always do (also
// in fogged areas); an enemy only while it is in sight.
func lightVisible(owner, local protocol.PlayerID, fogHidden bool) bool {
	return owner == local || !fogHidden
}

// lightColor tints warm white toward the team color.
func lightColor(team rl.Color) [3]uint8 {
	t := [3]float64{float64(team.R), float64(team.G), float64(team.B)}
	var out [3]uint8
	for i := range out {
		out[i] = uint8(lightWarm[i] + (t[i]-lightWarm[i])*lightTeamTint)
	}
	return out
}

// pool adds a radial gradient (bright center, transparent rim) as additive
// triangles; premultiplied by alpha so black = no light.
func (b *decalBatch) pool(surf surfaceFunc, origin, center mathx.Vec3, radius float64, n int, rgb [3]uint8, strength float64) {
	b.in = projectCircleInto(b.in[:0], surf, center, radius, n)
	c := origin.Add(projectPoint(surf, center))
	mid := rl.NewColor(rgb[0], rgb[1], rgb[2], uint8(255*strength))
	rim := rl.NewColor(rgb[0], rgb[1], rgb[2], 0)
	for i := range n {
		j := (i + 1) % n
		b.verts = append(b.verts, c, origin.Add(b.in[i]), origin.Add(b.in[j]))
		b.cols = append(b.cols, mid, rim, rim)
	}
}

var lightDecals decalBatch

// drawLights paints the pools before the units (decals write no depth).
func (a *App) drawLights(alpha float64) {
	b := &lightDecals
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
		s := lightIntensity(v.up.Dot(sunDirAt(sun, v.ground))) * buildScale(v.state.Built)
		if s < 0.01 {
			continue
		}
		origin := a.bodyPos(v.state.Body, alpha)
		if !lightVisible(v.state.Owner, localPlayer, a.fogHidden(v.state.Body, v.ground.Sub(origin), v.state.Owner)) {
			continue
		}
		col := lightColor(teamColors[int(v.state.Owner)%len(teamColors)])
		b.pool(surf, origin, v.ground.Sub(origin), lightRadius(v.info), lightSegments, col, s)
	}
	if len(b.verts) == 0 {
		return
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	b.draw(a.camView().Pos)
	rl.EndBlendMode()
}
