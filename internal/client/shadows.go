package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit and structure shadows. S3: the real model, flattened onto the ground
// plane along the sun direction (silhouette; see shadowProjection and
// drawShadows). S2's soft blob (below) is now only the fallback for a unit
// without a model. S2: a soft dark blob painted on the terrain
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

	shadowAirMinCos = 0.35 // an aircraft's shadow falls so far away that a lower sun there would stand it on edge
	shadowMinCos    = 0.2  // S3: cap on 1/cos(zenith): a shadow is at most 5x its caster's height long
	shadowFlatten   = 0.02 // S3: the flattened model keeps this fraction of its height (a singular matrix would give NaN normals)
	shadowLift      = 0.25 // S3: lift above the tangent plane, against z-fighting with the terrain
	shadowLevels    = 8    // S3: opacity steps (instances of one level share a color)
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

// shadowProjection is the planar shadow transform (S3): it flattens a caster
// onto the tangent plane at ground (normal up, both unit) along the sun
// direction sunDir (unit, toward the sun). A point h above the plane lands
// h/cos(zenith) along the plane away from the sun, with the factor capped at
// 1/shadowMinCos so a grazing sun does not stretch shadows to infinity. The
// result keeps shadowFlatten of the height (and lifts by shadowLift).
func shadowProjection(ground, up, sunDir mathx.Vec3) affine {
	cosz := up.Dot(sunDir)
	k := 1 / math.Max(cosz, shadowMinCos)
	lt := sunDir.Sub(up.Scale(cosz)) // tangent part of the light direction
	// p' = p - w*(up.(p-ground)) + lift*up, with w the way a height unit is carried.
	w := up.Scale(1 - shadowFlatten).Add(lt.Scale(k))
	d := up.Dot(ground)
	col := func(e mathx.Vec3) mathx.Vec3 { return e.Sub(w.Scale(up.Dot(e))) }
	return affine{
		X: col(mathx.V3(1, 0, 0)), Y: col(mathx.V3(0, 1, 0)), Z: col(mathx.V3(0, 0, 1)),
		T: w.Scale(d).Add(up.Scale(shadowLift)),
	}
}

// shadowGround is the point on the ground that v's shadow is flattened at, and
// up there: under v (on the slope it stands on, where that is known), or for aircraft (whose own place is up in the air) where
// the sun puts their shadow. height is how far the ground is from the body's
// center in a direction. ok is false when the shadow misses the planet
// or barely grazes it.
func shadowGround(v *unitView, sunDir mathx.Vec3, height func(mathx.Vec3) (float64, bool)) (ground, up mathx.Vec3, ok bool) {
	if v.info.Layer != protocol.LayerAir {
		if v.slope != (mathx.Vec3{}) {
			return v.ground, v.slope, true
		}
		return v.ground, v.up, true
	}
	r, ok := height(v.up)
	b := v.local.Dot(sunDir)
	in := b*b - (v.local.LenSq() - r*r)
	if !ok || in < 0 || b < 0 {
		return ground, up, false
	}
	up = v.local.Sub(sunDir.Scale(b - math.Sqrt(in))).Norm()
	if up.Dot(sunDir) < shadowAirMinCos {
		return ground, up, false
	}
	if h, ok := height(up); ok {
		r = h
	}
	return v.center.Sub(v.local).Add(up.Scale(r)), up, true
}

// groundOf is the height of the drawn ground of body, for shadowGround.
func (a *App) groundOf(body protocol.BodyID) func(mathx.Vec3) (float64, bool) {
	return func(dir mathx.Vec3) (float64, bool) { return a.ground(body, dir) }
}

// shadowLevel quantizes an opacity 0..1 into 0..shadowLevels (0 = skip).
func shadowLevel(alpha float64) int {
	return int(math.Round(math.Max(0, math.Min(1, alpha)) * shadowLevels))
}

// uneven reports whether the ground around v leaves the plane at g (up is the way
// up there) by so much that a shadow flattened onto that would hang in the air.
func uneven(v *unitView, g, up mathx.Vec3, height func(mathx.Vec3) (float64, bool)) bool {
	origin, r := v.center.Sub(v.local), 1.2*v.info.Radius
	x, z := v.xform.X.ProjectOnPlane(up).Norm(), v.xform.Z.ProjectOnPlane(up).Norm()
	for i := range 4 {
		side := x
		if i >= 2 {
			side = z
		}
		p := g.Add(side.Scale(r * float64(1-i%2*2))).Sub(origin)
		if h, ok := height(p.Norm()); ok && math.Abs(h-p.Len()) > unevenAt*r {
			return true
		}
	}
	return false
}

// unevenAt is that much, over the distance to where it is looked at.
const unevenAt = 0.12

var shadowDecals decalBatch

// drawShadows paints every unit's shadow before the units themselves: the
// model's parts flattened by shadowProjection (animation poses included),
// dark and translucent, through the instanced path with no depth writes.
// Opacity fades across the terminator (shadowFor) and air units are fainter;
// each pixel is shaded once (see flushShadows). Called after the other
// depth-writing draws, since its depth pass would hide ground-level decals.
func (a *App) drawShadows(alpha float64) {
	if a.planetHidden() {
		return
	}
	if a.lookOn() {
		if !effects.on(effShadows) {
			return
		}
		a.look.drawTreeShadows(a, alpha) // lookunits.go: the units' are in a shadow map (drawLowShadows)
		return
	}
	r := a.unitR
	for i := range r.shadowB {
		r.shadowB[i] = r.shadowB[i][:0]
	}
	b := &shadowDecals
	b.reset()
	sun := sunPosition(a.curr)
	for i := range a.units {
		v := &a.units[i]
		if v.state.Body == 0 || v.info.Layer == protocol.LayerOrbital || v.tiny {
			continue
		}
		sd := sunDirAt(sun, v.ground)
		g, up, ok := shadowGround(v, sd, a.groundOf(v.state.Body))
		sb := shadowFor(v.info, up, sd)
		if !ok || sb.alpha < 0.01 {
			continue
		}
		if v.model == nil || v.info.Layer == protocol.LayerLand && v.info.Kind == protocol.DefUnit && uneven(v, g, up, a.groundOf(v.state.Body)) { // S2 blob: it follows the ground
			surf := a.surfaceOf(v.state.Body)
			if surf == nil {
				continue
			}
			origin := a.bodyPos(v.state.Body, alpha)
			center := g.Sub(origin).Add(sb.away.Scale(sb.offset))
			b.blob(surf, origin, center, sb.radius*buildScale(v.state.Built), shadowSegments, uint8(255*sb.alpha))
			continue
		}
		lvl := shadowLevel(sb.alpha / shadowAlpha) // sb.alpha already has the air factor
		if lvl == 0 {
			continue
		}
		var pose *animPose
		if v.animated {
			pose = v.pose
		}
		r.shadowLvl = lvl - 1
		r.add(v.model, shadowProjection(g, up, sd).then(v.xform), v.state.Owner, false, pose)
	}
	r.shadowLvl = -1
	r.flushShadows()
	b.draw(a.camView().Pos)
}

// flushShadows draws the queued shadow instances in two passes so every
// pixel is shaded once (no darker overlaps, within one model or between
// units): pass 1 writes only depth (nearest shadow fragment per pixel, still
// depth-tested against everything already drawn); pass 2 draws the color with
// no depth writes, and the default LEQUAL test lets only that nearest
// fragment through. One call per (opacity level, mesh) per pass.
func (r *unitRenderer) flushShadows() {
	rl.DrawRenderBatchActive()
	rl.ColorMask(false, false, false, false)
	r.drawShadowBuckets(rl.NewColor(0, 0, 0, 255), false)
	rl.ColorMask(true, true, true, true)
	rl.DisableDepthMask()
	r.drawShadowBuckets(rl.Color{}, true)
	rl.EnableDepthMask()
}

func (r *unitRenderer) drawShadowBuckets(col rl.Color, tint bool) {
	for lvl := range shadowLevels {
		if tint {
			col = rl.NewColor(0, 0, 0, uint8(255*shadowAlpha*float64(lvl+1)/shadowLevels))
		}
		for m := range numMeshKinds {
			if mats := r.shadowB[lvl*int(numMeshKinds)+int(m)]; len(mats) > 0 {
				r.drawBucket(m, col, mats)
			}
		}
	}
}
