package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The fire, smoke and sparks of rockets (liftoff.go).

// launchTick is what happens to u on its rocket in a tick: the light on the pad, the bangs with
// which pieces come off, and the sparks where a joint locks.
func (f *lookFX) launchTick(a *App, u, was *protocol.UnitState) {
	if u.Body != a.focus {
		return
	}
	local := a.liftLocal(u.Body, u.Pos)
	up := local.Norm()
	frame := a.rocketFrame(local, u.Forward)
	if u.Launch <= 1 {
		if k := 1 - u.Launch/0.35; k > 0 && a.curr.Tick%2 == 0 {
			f.light(lamp{body: u.Body, p: frame.apply(mathx.V3(0, 0.12, 0)), col: [3]float32{34 * float32(k), 17 * float32(k), 6 * float32(k)}, reach: 95, life: 0.22})
		}
	}
	bang := func(p mathx.Vec3, n float64) {
		f.add(puff{kind: fxGlow, body: u.Body, p: p, s0: 5, s1: 3, life: 0.2, col: colHot, a: 0.6})
		for range f.count(n) {
			f.add(puff{kind: fxSmoke, body: u.Body, p: p.Add(f.ball()), v: f.ball().Scale(7), s0: 0.6, s1: f.span(1.8, 3), life: f.span(0.5, 1.1), drag: 1.5, col: colSteam, a: 0.5})
			f.add(puff{kind: fxSpark, body: u.Body, p: p, v: f.ball().Scale(16), s0: 0.09, s1: 0.03, life: f.span(0.3, 0.7), drag: 1, col: white3, a: 0.9})
		}
	}
	crossed := func(at float64) bool { return was.Launch < at && u.Launch >= at }
	if crossed(boostersOff) {
		for k := range 4 {
			bang(frame.apply(lookgen.BoosterAt(k).Add(mathx.V3(0, 0.45, 0))), 3)
		}
	}
	if crossed(shroudOff) {
		for _, x := range []float64{-0.28, 0.28} {
			bang(frame.apply(mathx.V3(x, 1.5, 0)), 4)
		}
	}
	if was.Launch <= 1 && u.Launch > 1 {
		bang(frame.apply(mathx.V3(0, lookgen.RocketTop, 0)), 8)
	}
	kit := a.look.kitOf(u.Def)
	if u.Launch <= 1 || kit == nil || kit.packed == nil {
		return
	}
	info := a.catalog[u.Def]
	place := unpack(frame, modelFrame(local, up, u.Forward, info.Radius, 1), kit.packed, a.catalog[launcherDef].Radius, info.Radius, u.Launch-1)
	a.rockets.pose = kit.packed.Pose(a.rockets.pose, u.Launch-1)
	for i := range kit.packed.Pieces {
		p := &kit.packed.Pieces[i]
		if i == 0 || p.Till <= was.Launch-1 || p.Till > u.Launch-1 || len(p.Mesh.V) == 0 {
			continue
		}
		at := place.apply(ofXf(a.rockets.pose[i]).apply(p.Tip))
		f.add(puff{kind: fxGlow, body: u.Body, p: at, s0: info.Radius * 0.16, s1: info.Radius * 0.28, life: 0.22, col: colIon, a: 0.7})
		for range f.count(3) {
			f.add(puff{kind: fxSpark, body: u.Body, p: at, v: f.ball().Scale(9), s0: 0.06, s1: 0.02, life: f.span(0.25, 0.55), drag: 1.2, col: white3, a: 0.9})
		}
	}
}

// liftoff is the engines of v's rocket and the trail behind it, each frame.
func (f *lookFX) liftoff(a *App, v *unitView, dt float64) {
	if v.launch > 1 { // its own thrusters turn it level
		if s := v.launch - 1; dt > 0 && s < 0.42 && f.rnd() < 14*dt*f.amount {
			side := v.xform.Z.Norm()
			if s > 0.2 {
				side = side.Neg()
			}
			R := v.info.Radius
			f.add(puff{kind: fxSmoke, body: v.state.Body, p: v.local.Add(side.Scale(R * 0.4)), v: side.Scale(R * 2.2), s0: R * 0.05, s1: R * 0.35, life: 0.5, drag: 2, col: colSteam, a: 0.4})
		}
		return
	}
	c := v.ground.Sub(v.at)
	frame := a.rocketFrame(v.at, v.xform.Z)
	r := a.catalog[launcherDef].Radius
	up := v.at.Norm()
	on := smoothstep(0, 0.05, v.launch) * (1 - 0.75*smoothstep(0.86, 1, v.launch))
	flame := func(at mathx.Vec3, wide, long float64) {
		w := frame.apply(at).Add(c)
		l := long * on * (0.86 + 0.28*f.rnd())
		f.now(fxShot, w.Sub(up.Scale(l)), up.Scale(l), wide, colHot, 1, 0, 0)
		f.now(fxShot, w.Sub(up.Scale(l*0.55)), up.Scale(l*0.55), wide*0.55, white3, 1, 0, 0)
	}
	foot := mathx.V3(0, 0.24, 0)
	if effects.on(effEngines) {
		flame(foot, 0.105*r, 0.55*r)
		if v.launch < boostersOff {
			for k := range 4 {
				flame(lookgen.BoosterAt(k), 0.05*r, 0.32*r)
			}
		}
		f.now(fxGlow, frame.apply(foot).Add(c), up, r*0.95*on, colFireLight, 0.75, 0, 0)
	}
	if dt <= 0 {
		return
	}
	body := v.state.Body
	tail := frame.apply(mathx.V3(0, 0.05, 0))
	defer f.as(rankPlain)()
	if v.launch < 0.34 { // the pad: fire and steam out of the trenches
		floor, _ := a.ground(body, v.at)
		strong := 1 - smoothstep(0.12, 0.34, v.launch)
		for range f.count(150 * dt * strong) {
			d := rotateAbout(mathx.Vec3{}, up, (math.Floor(4*f.rnd())+0.5)*math.Pi/2+f.span(-0.35, 0.35)).applyDir(frame.Z.Norm())
			p := up.Scale(floor + f.span(0.5, 2)).Add(d.Scale(r * f.span(0.4, 0.75)))
			f.add(puff{kind: fxSmoke, body: body, p: p, v: d.Scale(f.span(20, 40)).Add(up.Scale(f.span(0.5, 6))), s0: f.span(1.8, 3), s1: f.span(7, 13), life: f.span(1.8, 4), drag: 1.5, fall: -0.8, col: colSteam, a: 0.55, floor: floor + 0.4})
		}
		for range f.count(60 * dt * strong) {
			d := f.ball().ProjectOnPlane(up)
			f.add(puff{kind: fxFire, body: body, p: up.Scale(floor + 2.5).Add(d.Scale(r * 0.35)), v: d.Scale(26).Add(up.Scale(2)), s0: 1.6, s1: 4.2, life: f.span(0.25, 0.5), drag: 2, col: white3, a: 0.9, floor: floor + 0.4})
		}
	}
	if !effects.on(effTrails) {
		return
	}
	const step = 2.6
	from, ok := f.plume[v.state.ID]
	if gap := tail.Dist(from); !ok || gap > 90 {
		f.plume[v.state.ID] = tail
	} else if gap > 0 {
		thick := 1 - 0.6*smoothstep(0.55, 1, v.launch) // thin air
		few := math.Max(f.amount, 0.45)                // on Low fewer, and larger ones
		n, wide := gap/step*few, 1/math.Sqrt(few)
		for i := range int(n*f.thin(f.rank) + f.rnd()) {
			p := from.Lerp(tail, (float64(i)+f.rnd())/math.Max(n, 1))
			f.add(puff{kind: fxFire, body: body, p: p, v: up.Scale(-14).Add(f.ball().Scale(2)), s0: 1.5, s1: 2.8, life: f.span(0.2, 0.42), drag: 1, col: white3, a: 0.9})
			f.add(puff{kind: fxSmoke, body: body, p: p, v: f.ball().Scale(1.6), s0: 1.8 * wide, s1: f.span(5, 8.5) * wide, life: f.span(3.2, 5.5), age: -f.span(0.05, 0.2), drag: 0.9, col: colSteam, a: float32(0.6 * thick)})
		}
		f.plume[v.state.ID] = tail
	}
}

// fallen is the smoke of the pieces that come down, and their end in the air.
func (f *lookFX) fallen(a *App, alpha, dt float64) {
	if dt <= 0 {
		return
	}
	defer f.as(rankMinor)()
	for i := range a.rockets.stages {
		s := &a.rockets.stages[i]
		if s.out {
			continue
		}
		age := (float64(a.curr.Tick-s.born) + alpha) * a.tickTime()
		_, mid := s.at(age)
		up := mid.Norm()
		lands := s.land != (mathx.Vec3{})
		down := s.v.Dot(up)-stageFall*age < -20 // it glows as it gets faster
		if lands {
			down = age > 0.35*s.takes
		}
		if gap := mid.Dist(s.last); gap > 3 {
			if gap < 40 && s.body == a.focus {
				size := 1.0
				if s.part == lookgen.RocketCore {
					size = 1.7
				}
				f.add(puff{kind: fxSmoke, body: s.body, p: mid, v: f.ball(), s0: 0.6 * size, s1: 2.4 * size, life: f.span(0.8, 1.6), drag: 1, col: colSmokeGrey, a: 0.4})
				if down {
					f.add(puff{kind: fxFire, body: s.body, p: mid.Add(f.ball()), v: up.Scale(8), s0: 0.9 * size, s1: 2.1 * size, life: f.span(0.2, 0.45), drag: 1, col: white3, a: 0.85})
				}
			}
			s.last = mid
		}
		if lands && age < s.takes || !lands && mid.Len() > s.low && age < 12 {
			continue
		}
		s.out = true
		if s.body != a.focus {
			continue
		}
		if lands {
			f.rocketDown(a, s)
			continue
		}
		size := 2.2
		if s.part == lookgen.RocketCore {
			size = 5
		}
		f.explode(s.body, mid, size, 0, up, false, s.owner)
	}
}

// rocketDown is a spent rocket hitting the ground.
func (f *lookFX) rocketDown(a *App, s *stage) {
	defer f.as(rankPlain)()
	floor := s.land.Len()
	up, slope := s.land.Norm(), a.slopeAt(s.body, s.land)
	f.explode(s.body, s.land.Add(up.Scale(1.5)), 7, floor, slope, true, s.owner)
	side := up.AnyPerp().Norm()
	for range f.count(26) { // the dirt it throws up
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSmoke, body: s.body, p: s.land.Add(d.Scale(f.span(1, 4))), v: d.Scale(f.span(6, 20)).Add(up.Scale(f.span(4, 20))), s0: 1.2, s1: f.span(4, 7), life: f.span(1, 2.4), drag: 1.6, fall: 5, col: colDust, a: 0.6, floor: floor})
	}
}

// fallColor is the ring around the spot where a spent rocket will land.
var fallColor = rl.NewColor(255, 170, 40, 235)

// drawFalls marks the ground where spent rockets will land: how far each reaches, and a second
// ring that closes in until it is there. It adds to b, and says whether there was any.
func (a *App) drawFalls(b *decalBatch, cam mathx.Vec3, alpha float64) bool {
	any := false
	for i := range a.curr.Falls {
		f := &a.curr.Falls[i]
		if f.Body != a.focus {
			continue
		}
		any = true
		origin, surf := a.bodyPos(f.Body, alpha), a.surfaceOf(f.Body)
		w := decalWidth(cam.Dist(origin.Add(f.To)), orderMarkerPx, orderMarkerMinW)
		left := mathx.Clamp((float64(f.Left)-alpha)/protocol.FallTicks, 0, 1)
		b.ring(surf, origin, f.To, f.Reach, w, 64, fallColor)
		b.ring(surf, origin, f.To, math.Max(f.Reach*left, 0.8), w, 40, fallColor)
	}
	return any
}
