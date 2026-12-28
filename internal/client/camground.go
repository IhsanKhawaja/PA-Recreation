package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The orbit camera turns about a ball of the planet's radius, and at the
// closest zoom it hangs about five units over it. Hills and plateaus are
// higher than that, so there the camera rides over the ground instead.

const (
	camClear = 4.0 // least height over the ground, world units
	camReach = 12.0
	camSlope = 1.5 // how steeply the camera climbs toward a cliff within camReach
)

// camLift remembers the last answer, as the camera is asked for many times a
// frame.
type camLift struct {
	at, center rl.Vector3
	by         mathx.Vec3
}

// overGround moves the camera, and what it looks at, straight up as far as it
// takes to clear the ground.
func (a *App) overGround(c rl.Camera3D) rl.Camera3D {
	l := &a.lift
	if l.at != c.Position || l.center != a.cam.Target {
		*l = camLift{at: c.Position, center: a.cam.Target}
		pos := mvec(c.Position).Sub(mvec(a.cam.Target))
		if td, ok := a.terrainOf(a.focus); ok && pos.Len() < a.cam.Radius*1.12 && pos.Len() > 0 {
			need := heightOver(pos, func(dir mathx.Vec3) float64 {
				g, _ := a.ground(a.focus, dir)
				return math.Max(g, td.SeaLevel)
			})
			if up := need - pos.Len(); up > 0 {
				l.by = pos.Norm().Scale(up)
			}
		}
	}
	if l.by != (mathx.Vec3{}) {
		c.Position, c.Target = rl.Vector3Add(c.Position, vec(l.by)), rl.Vector3Add(c.Target, vec(l.by))
	}
	return c
}

// heightOver is how far from the planet's center a camera over pos has to be.
// ground gives the ground's height in a direction. What lies around pos counts
// too, less the farther it is, so the camera climbs a cliff in time instead of
// jumping up it.
func heightOver(pos mathx.Vec3, ground func(dir mathx.Vec3) float64) float64 {
	up := pos.Norm()
	e1, e2 := tangentBasis(up)
	most := ground(up)
	const rings, spokes = 8, 12
	for r := 1; r <= rings; r++ {
		away := camReach * float64(r) / rings
		for s := range spokes {
			t := 2 * math.Pi * float64(s) / spokes
			p := pos.Add(e1.Scale(away * math.Cos(t))).Add(e2.Scale(away * math.Sin(t)))
			most = math.Max(most, ground(p.Norm())-camSlope*away)
		}
	}
	return most + camClear
}
