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
	lightTile        = 5.0   // about one flat hex tile, planet units
	lightTilesUnit   = 5.0   // pool radius beyond the footprint, in tiles (L3: was 4, +25%)
	lightTilesStruct = 8.75  // (L3: was 7, +25%)
	lightAirScale    = 0.6   // air units: a smaller pool on the ground below
	lightPeak        = 0.066 // pool center strength at night, 0..1 (L3: 12% of the first version's 0.55; was 0.1375)
	lightSunOff      = 0.5   // direct-sun share at which lights are fully off (L3)
	lightDarkLo      = -0.10 // n.L at which the night side is fully dark ...
	lightDarkHi      = 0.35  // ... and where daylight has taken over
	lightRings       = 5     // gradient steps from center to rim
	lightSegments    = 16
)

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
// direction have dot product dn: full at night, fading smoothly to 0 as the
// local direct sunlight (the S2 sun-facing factor) reaches lightSunOff.
func lightIntensity(dn float64) float64 {
	sunlit := smoothstep(lightDarkLo, lightDarkHi, dn)
	return lightPeak * (1 - smoothstep(0, lightSunOff, sunlit))
}

// lightVisible reports whether a unit casts light: your own always do (also
// in fogged areas); an enemy only while it is in sight.
func lightVisible(owner, local protocol.PlayerID, fogHidden bool) bool {
	return owner == local || !fogHidden
}

// lightColor is the full team color.
func lightColor(team rl.Color) [3]uint8 { return [3]uint8{team.R, team.G, team.B} }

// lightFalloff is the share of the center strength left at fraction t (0
// center, 1 rim) of the radius: smoothstep down to exactly 0, no hot core.
func lightFalloff(t float64) float64 { return 1 - smoothstep(0, 1, t) }

// pool adds a radial gradient (strongest at the center, 0 at the rim) as
// additive triangles over lightRings steps; black = no light.
func (b *decalBatch) pool(surf surfaceFunc, origin, center mathx.Vec3, radius float64, n int, rgb [3]uint8, strength float64) {
	col := func(t float64) rl.Color {
		return rl.NewColor(rgb[0], rgb[1], rgb[2], uint8(255*strength*lightFalloff(t)))
	}
	c := origin.Add(projectPoint(surf, center))
	b.in = projectCircleInto(b.in[:0], surf, center, radius/lightRings, n)
	cc := col(0)
	for i := range n {
		j := (i + 1) % n
		b.verts = append(b.verts, c, origin.Add(b.in[i]), origin.Add(b.in[j]))
		b.cols = append(b.cols, cc, col(1/float64(lightRings)), col(1/float64(lightRings)))
	}
	for k := 2; k <= lightRings; k++ {
		b.out = projectCircleInto(b.out[:0], surf, center, radius*float64(k)/lightRings, n)
		c0, c1 := col(float64(k-1)/lightRings), col(float64(k)/lightRings)
		for i := range n {
			j := (i + 1) % n
			i0, i1 := origin.Add(b.in[i]), origin.Add(b.in[j])
			o0, o1 := origin.Add(b.out[i]), origin.Add(b.out[j])
			b.verts = append(b.verts, i0, o0, o1, i0, o1, i1)
			b.cols = append(b.cols, c0, c1, c1, c0, c1, c0)
		}
		b.in, b.out = b.out, b.in
	}
}

var lightDecals decalCrowd

// drawLights paints the pools before the units (decals write no depth).
func (a *App) drawLights(alpha float64) {
	b := &lightDecals
	b.reset()
	sun := sunPosition(a.curr)
	for i := range a.units {
		v := &a.units[i]
		if v.state.Body == 0 || v.off || v.info.Layer == protocol.LayerOrbital {
			continue
		}
		pm := a.meshOf(v.state.Body)
		if pm == nil {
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
		b.add(decalItem{pm: pm, origin: origin, from: v.ground.Sub(origin), radius: lightRadius(v.info), n: lightSegments, light: s, col: rl.NewColor(col[0], col[1], col[2], 255)})
	}
	if len(b.items) == 0 {
		return
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	b.draw(a.camView().Pos)
	rl.EndBlendMode()
}
