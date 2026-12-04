package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// eclipseMiss is how close (in home radii) the moon's shadow axis must pass
// to the home planet's center for -demo-eclipse.
const eclipseMiss = 0.8

// eclipseTick finds the tick within the next year when the moon is between
// the sun (origin) and the home planet with its shadow axis closest to the
// planet's center, if that is within eclipseMiss. Orbit formulas only.
func eclipseTick(w *sim.World) (uint64, bool) {
	home, moon := w.Body(1), w.Body(sim.MoonID)
	if home == nil || moon == nil || home.Orbit == nil || moon.Orbit == nil {
		return 0, false
	}
	best, bestMiss := uint64(0), eclipseMiss*home.Radius
	for t := w.Tick() + 1; t <= w.Tick()+sim.HomePeriodTicks; t++ {
		hp, _ := home.Orbit.At(t)
		mp, _ := moon.Orbit.At(t)
		l := hp.Neg().Norm() // home -> sun
		along := mp.Dot(l)   // the moon's offset from home, toward the sun
		if along <= 0 {
			continue
		}
		if miss := mp.Sub(l.Scale(along)).Len(); miss < bestMiss {
			best, bestMiss = t, miss
		}
	}
	return best, best != 0
}

// demoEclipse steps g (no commands) to the next eclipse and returns the
// direction from the home planet toward the sun, to aim the camera.
func demoEclipse(w *sim.World, g client.Sim) (mathx.Vec3, bool) {
	t, ok := eclipseTick(w)
	if !ok {
		return mathx.Vec3{}, false
	}
	for w.Tick() < t {
		g.Step(nil)
	}
	return w.Body(1).Pos.Neg().Norm(), true
}
