package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Build beams (V4): while a unit puts build progress into something this
// tick (UnitState.Building != 0), a glowing beam runs from each of its build
// nozzles (the colBuild parts in models.go) to the target. A factory
// producing a unit (Building == its own ID) beams to its build point, just
// in front of it. When the owner's economy is throttled (efficiency < 1) the
// beams get thinner and flicker, so a stalled economy reads at a glance.
// Every beam on screen is one instanced cylinder draw.

// beam is one build beam in world space.
type beam struct {
	from, to mathx.Vec3
	owner    protocol.PlayerID
	phase    float64 // seconds added to the frame time, so builders don't flicker in sync
}

// Beam look.
const (
	beamRadius    = 0.9  // world units at full efficiency
	beamMinRadius = 0.3  // fraction of beamRadius at the weakest (keeps thin beams visible)
	beamFlickerHz = 9.0  // fast flicker of a throttled beam
	beamWobbleHz  = 2.3  // slow beat on top, so the flicker looks irregular
	beamAlpha     = 210  // beams are slightly see-through
	beamThrottled = 0.8  // max intensity of any throttled beam: below 100% always reads weaker
	beamFlickerAm = 0.65 // flicker depth at efficiency 0
)

// beamColor is a brighter version of the nozzle yellow (colBuild).
var beamColor = rl.NewColor(255, 214, 90, beamAlpha)

// reclaimBeamColor is what metal coming out of a wreck looks like (R6).
var reclaimBeamColor = rl.NewColor(90, 235, 215, beamAlpha)

// factoryBuildPoint is where a factory's beams meet, in its model frame
// (radius 1): just past the front of the model, low, where units roll out.
func factoryBuildPoint(m *model) mathx.Vec3 {
	return mathx.V3(0, 0.35*m.hi.Y, m.hi.Z+0.25)
}

// beamFor appends b's build beams to dst: one per build nozzle, from the
// nozzle to the target's drawn center, or to the build point of a producing
// factory (the factory itself, or one b assists). A model without nozzles beams from the top of its model.
// target looks up this frame's view of an entity; a target that is not drawn
// or is on another body gets no beam. Nothing is appended unless
// b.state.Building is set. top (may be nil) is where what a factory has on its
// pad ends (holoTop).
func beamFor(dst []beam, b *unitView, target func(protocol.EntityID) (*unitView, bool), top func(*unitView) (mathx.Vec3, bool)) []beam {
	id := b.state.Building
	if id == 0 || b.model == nil {
		return dst
	}
	var to mathx.Vec3
	inWorks := func(f *unitView) mathx.Vec3 { // where factory f is at work
		if top != nil {
			if at, ok := top(f); ok {
				return at
			}
		}
		if p, ok := lookBuildPoint[f.state.Def]; ok && len(lookNozzles(f.state.Def)) > 0 {
			return f.xform.apply(p)
		}
		return f.xform.apply(factoryBuildPoint(f.model))
	}
	if id == b.state.ID {
		to = inWorks(b)
	} else {
		t, ok := target(id)
		if !ok || t.state.Body != b.state.Body {
			return dst
		}
		to = t.center
		if t.state.Building == t.state.ID && t.model != nil {
			// Assisting a producing factory: help with the unit at its build point.
			to = inWorks(t)
		}
	}
	phase := float64(b.state.ID%16) * 0.137
	n := len(dst)
	if nz := lookNozzles(b.state.Def); len(nz) > 0 { // the detailed models' emitters (lookunits.go)
		for _, p := range nz {
			dst = append(dst, beam{from: lookMark(b, p), to: to, owner: b.state.Owner, phase: phase})
		}
		return dst
	}
	for i, p := range b.model.parts {
		if p.color == colBuild {
			dst = append(dst, beam{from: b.xform.apply(b.model.local[i].T), to: to, owner: b.state.Owner, phase: phase})
		}
	}
	if len(dst) == n {
		dst = append(dst, beam{from: b.xform.apply(mathx.V3(0, b.model.hi.Y, 0)), to: to, owner: b.state.Owner, phase: phase})
	}
	return dst
}

// beamIntensity is how strong a beam looks (0..1) at build efficiency eff
// and time t (seconds; the frame clock, never an RNG). At full efficiency it
// is a steady 1. Below that it is at most beamThrottled, scales with eff,
// and flickers: the lower eff, the deeper the flicker.
func beamIntensity(eff, t float64) float64 {
	if !(eff < 1) { // also catches NaN: treat an unknown efficiency as unthrottled
		return 1
	}
	eff = max(eff, 0)
	base := beamThrottled * (0.4 + 0.6*eff)
	wave := math.Sin(2*math.Pi*beamFlickerHz*t) * math.Sin(2*math.Pi*beamWobbleHz*t) // -1..1
	depth := beamFlickerAm * (1 - eff)
	return mathx.Clamp(base*(1-depth*(0.5+0.5*wave)), 0, 1)
}

// playerEfficiency is the build efficiency the sim granted player p this
// tick: the lower of metal and energy (1 if p is not in the snapshot).
func playerEfficiency(s protocol.Snapshot, p protocol.PlayerID) float64 {
	for _, ps := range s.Players {
		if ps.ID == p {
			return min(ps.Metal.Efficiency, ps.Energy.Efficiency)
		}
	}
	return 1
}

// beamTransform maps the cylinder mesh (radius 1, y = 0..1) onto the
// segment from -> to with radius r.
func beamTransform(from, to mathx.Vec3, r float64) affine {
	d := to.Sub(from)
	if d.LenSq() < 1e-12 {
		return scaleAffine(r, r, r, from)
	}
	f := d.Norm()
	x := f.AnyPerp().Norm()
	z := x.Cross(f)
	return affine{X: x.Scale(r), Y: d, Z: z.Scale(r), T: from}
}

// unitView looks up this frame's view of entity id (a.units is sorted by ID).
func (a *App) unitView(id protocol.EntityID) (*unitView, bool) {
	i := findView(a.units, id)
	if i < 0 {
		return nil, false
	}
	return &a.units[i], true
}

// reclaimBeams appends b's beams to the wreck or unit it is reclaiming (R6): the same
// nozzles, another color.
func (a *App) reclaimBeams(dst []beam, b *unitView) []beam {
	at, ok := a.wreckCenter(b.state.Reclaiming)
	if v, stands := a.unitView(b.state.Reclaiming); stands && b.state.Reclaiming != 0 { // it still stands
		u := *b
		u.state.Building = b.state.Reclaiming
		return beamFor(dst, &u, func(protocol.EntityID) (*unitView, bool) { return v, true }, nil)
	}
	if b.state.Reclaiming == 0 || !ok {
		return dst
	}
	u, k := *b, unitView{center: b.ground.Sub(a.liftLocal(b.state.Body, b.state.Pos)).Add(at)}
	u.state.Building, k.state.Body = b.state.Reclaiming, b.state.Body
	return beamFor(dst, &u, func(protocol.EntityID) (*unitView, bool) { return &k, true }, nil)
}

// drawBuildBeams draws every build and reclaim beam, in one instanced draw
// for each color (3D pass).
func (a *App) drawBuildBeams() {
	a.beams = a.beams[:0]
	for i := range a.units {
		a.beams = beamFor(a.beams, &a.units[i], a.unitView, a.holoTop)
	}
	n := len(a.beams)
	for i := range a.units {
		if v := &a.units[i]; v.state.Reclaiming != 0 {
			a.beams = a.reclaimBeams(a.beams, v)
		}
	}
	a.drawBeams(a.beams[:n], beamColor)
	a.drawBeams(a.beams[n:], reclaimBeamColor)
}

func (a *App) drawBeams(beams []beam, color rl.Color) {
	if len(beams) == 0 {
		return
	}
	t := rl.GetTime()
	a.beamMats = a.beamMats[:0]
	for _, b := range beams {
		k := beamIntensity(playerEfficiency(a.curr, b.owner), t+b.phase)
		r := beamRadius * (beamMinRadius + (1-beamMinRadius)*k)
		if a.lookOn() {
			r *= 0.16 // a thin, bright line that glows
		}
		a.beamMats = append(a.beamMats, toMatrix(beamTransform(b.from, b.to, r)))
	}
	if a.lookOn() {
		a.light.setEmissive(5)
		a.unitR.drawBucket(meshCylinder, color, a.beamMats)
		a.beamMats = a.beamMats[:0]
		for i, b := range beams { // a spark where they meet
			if i == 0 || beams[i-1].to != b.to {
				s := 0.5 + 0.12*math.Sin(t*31+b.phase*9)
				a.beamMats = append(a.beamMats, toMatrix(scaleAffine(s, s, s, b.to)))
			}
		}
		a.unitR.drawBucket(meshSphere, color, a.beamMats)
		a.light.setEmissive(0)
		return
	}
	a.light.setEmissive(1) // beams glow regardless of the sun
	a.unitR.drawBucket(meshCylinder, color, a.beamMats)
	a.light.setEmissive(0)
}
