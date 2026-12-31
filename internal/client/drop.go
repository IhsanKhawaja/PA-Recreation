package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	rules "github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The commanders come down (sim/landing.go, G12): once all have chosen, the camera shows
// where the own team lands while a countdown runs, then each commander falls out of the sky
// in a pod on fire, catches itself with its engines, and throws the pod's shell off on the
// ground. Where, and when each is down, is the sim's. All the rest is a picture.

const (
	dropHeight = 1.0 // where a pod is first seen: over the ground, and to the side, in body radii
	dropSide   = 2.4
	dropBend   = 1.7                // it comes in flat and falls straight down in the end: the side goes with this power of the height
	dropView   = 1.36               // the camera over the own pod, in body radii
	dropLean   = 72 * math.Pi / 180 // and how far it leans towards the horizon there: the pods come out of the sky
	catchAt    = 0.16               // of the way left when the engines come on
)

// fall is a commander on its way down.
type fall struct {
	owner protocol.PlayerID
	body  protocol.BodyID
	spot  mathx.Vec3 // planet-local
	left  float64    // of the way, as time: 1 at the start, 0 on the ground
}

// falls are the pods in the air at alpha that the viewer is told of.
func falls(s *protocol.Snapshot, alpha float64) (out []fall) {
	if !s.Landing.On || s.Landing.Stage != protocol.LandingDrop {
		return nil
	}
	left := mathx.Clamp((float64(s.Landing.TicksLeft)+1-alpha)/protocol.DropTicks, 0, 1)
	for _, z := range s.Landing.Zones {
		if z.Chosen {
			out = append(out, fall{z.Player, z.Body, z.Spot, left})
		}
	}
	return out
}

// height is how much of the way down is left: fast at first, slower once the engines are on.
func (f fall) height() float64 { return f.left * (0.45 + 0.55*smoothstep(0, 0.4, f.left)) }

// at is where the pod is, planet-local, and which way its nose points. toward is the side of
// the sky it comes from.
func (f fall) at(toward mathx.Vec3, radius float64) (pos, nose mathx.Vec3) {
	up := f.spot.Norm()
	side := toward.ProjectOnPlane(up).Norm()
	if side == (mathx.Vec3{}) {
		side = up.AnyPerp().Norm()
	}
	h := f.height()
	pos = f.spot.Add(up.Scale(dropHeight * radius * h)).Add(side.Scale(dropSide * radius * math.Pow(h, dropBend)))
	nose = up.Scale(dropHeight).Add(side.Scale(dropSide * dropBend * math.Pow(h, dropBend-1))).Norm() // against the way it goes
	return pos, nose.Lerp(up, 1-smoothstep(0, catchAt, f.left)).Norm()
}

// podFrame is the pod's frame, planet-local, in the commander's measure.
func (a *App) podFrame(f fall) affine {
	pos, nose := f.at(a.podSky, a.bodyRadius(f.body))
	return modelFrame(pos, nose, rules.DefaultFacing(f.spot), a.catalog[commanderDef].Radius, 1)
}

// noteDrop follows the landing from snapshot prev to curr: the camera shows the team's places,
// then the own pod, and a click tells each second of the countdown.
func (a *App) noteDrop(prev, curr *protocol.LandingState) {
	if !curr.On || a.menuOn() {
		return
	}
	if curr.Stage != prev.Stage || !prev.On {
		switch curr.Stage {
		case protocol.LandingCountdown:
			a.showTeam(1.2)
		case protocol.LandingDrop:
			a.showPod()
			a.play(sfxLiftoff, 0.7)
		}
	}
	if curr.Stage == protocol.LandingCountdown && landingSeconds(curr.TicksLeft, a.cfg.TickRate) != landingSeconds(prev.TicksLeft, a.cfg.TickRate) {
		a.play(sfxClick, 1)
	}
}

// showPod takes the camera over the own pod's place. The pods come out of the top of the picture.
func (a *App) showPod() {
	z, ok := landingZoneOf(a.curr.Landing, localPlayer)
	if !ok {
		return
	}
	a.moveCamera(z.Body, z.Spot, dropView, 1.2)
	to := &a.cam
	if a.flight.on {
		to = &a.flight.to
	}
	to.TiltOff = dropLean - leanAt(to.Dist-to.Radius)
	a.podSky = mvec(to.Up).Add(mvec(to.Right()).Scale(-0.32)) // a little from the left, so that the trail shows
}

// leanBack is the camera in its usual place again, once the commander is down.
func (a *App) leanBack() {
	was := a.cam
	a.cam.TiltOff = 0
	a.flight.glide(was, &a.cam, 1.6)
}

// podGaze is how far the camera looks up from the place it is over, radians: after the own pod
// while that comes down.
func (a *App) podGaze(eye, place mathx.Vec3) float64 {
	alpha := a.acc * float64(a.cfg.TickRate)
	for _, d := range falls(&a.curr, alpha) {
		if d.owner != localPlayer || d.body != a.focus || a.sys.on || a.menuOn() {
			continue
		}
		pos, _ := d.at(a.podSky, a.bodyRadius(d.body))
		up := place.Sub(eye).Norm().AngleTo(pos.Add(a.bodyPos(d.body, alpha)).Sub(eye).Norm())
		return math.Min(0.8*up, 0.42) * smoothstep(1, 0.72, d.left)
	}
	return 0
}

// moveCamera flies to a place over the planet in view, dist body radii out, in secs, or is
// there at once on another.
func (a *App) moveCamera(body protocol.BodyID, over mathx.Vec3, dist, secs float64) {
	near := body == a.focus && !a.sys.on && a.sys.mix == 0
	a.stopCamera()
	was := a.cam
	a.leaveSystemView()
	if body != a.focus {
		a.setFocus(body)
	}
	a.lookAt(over)
	a.cam.Dist = mathx.Clamp(dist*a.bodyRadius(body), a.cam.MinDist, a.cam.MaxDist)
	if near {
		a.flight.glide(was, &a.cam, secs)
	}
}

// podDown throws the pod's shell off a commander that has just touched the ground.
func (a *App) podDown(u *protocol.UnitState, floor float64, tick uint64) {
	fx := a.look.fx
	r := a.unitRadius(u.Def)
	up := u.Pos.Norm()
	fx.quake(u.Body, u.Pos, r*7, floor, a.slopeAt(u.Body, u.Pos))
	if !effects.on(effLeaving) {
		return
	}
	frame := modelFrame(up.Scale(floor), up, u.Forward, r, 1)
	for k := range 4 {
		f := frame.then(rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), (float64(k)+0.5)*math.Pi/2))
		away := f.X.ProjectOnPlane(up).Norm()
		s := stage{part: lookgen.PodPetal, body: u.Body, owner: u.Owner, born: tick, frame: f, mid: lookgen.RocketMid(lookgen.PodPetal),
			v:    away.Scale(fx.span(20, 27)).Add(up.Scale(fx.span(22, 30))),
			axis: up.Cross(away).Norm(), spin: fx.span(1.8, 3.2), low: floor + 1.5}
		s.last = f.apply(s.mid)
		a.rockets.stages = append(a.rockets.stages, s)
	}
}

// DemoLand is a hand that chooses where to land, for pictures (cmd/game/demolanding.go).
var DemoLand func(protocol.Snapshot) []protocol.Command

// queuePods draws the pods in the air.
func (r *lookRenderer) queuePods(a *App, cam mathx.Vec3, screenH, alpha float64) {
	for _, d := range falls(&a.curr, alpha) {
		if d.body != a.focus || !r.rocketReady() {
			continue
		}
		f := a.podFrame(d)
		f.T = f.T.Add(a.bodyPos(d.body, alpha))
		lod := unitLOD(modelPx(a.catalog[commanderDef].Radius, f.T.Dist(cam), screenH, 45), r.q, false)
		ink := rocketInk(d.owner)
		r.piece(r.some(r.rocket.parts[lookgen.PodShield], lod), 0, f, ink, true)
		for k := range 4 {
			r.piece(r.some(r.rocket.parts[lookgen.PodPetal], lod), 0, f.then(rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), (float64(k)+0.5)*math.Pi/2)), ink, true)
		}
	}
}

// podPlume is where the smoke of a player's pod is kept among those of the rockets.
func podPlume(p protocol.PlayerID) protocol.EntityID { return 0xF0000000 + protocol.EntityID(p) }

// pods is the fire round the pods, the smoke behind them, and the engines that catch them.
func (f *lookFX) pods(a *App, alpha, dt float64) {
	r := a.catalog[commanderDef].Radius
	for _, d := range falls(&a.curr, alpha) {
		if d.body != a.focus {
			continue
		}
		frame := a.podFrame(d)
		c := a.bodyPos(d.body, alpha)
		nose, up := frame.Y.Norm(), d.spot.Norm()
		foot := frame.apply(mathx.V3(0, -0.1, 0))
		hot := smoothstep(0.1, 0.35, d.left)
		if hot > 0 && effects.on(effEngines) { // the air burns before the shield, and streams along the sides
			flicker := 0.88 + 0.24*f.rnd()
			f.now(fxGlow, foot.Add(c), nose, r*9*hot*flicker, colFireLight, 0.55, 0, 0)
			f.now(fxGlow, foot.Add(c), nose, r*4.4*hot, colHot, 0.9, 0, 0)
			f.now(fxGlow, foot.Add(c), nose, r*2.2*hot, white3, 0.8, 0, 0)
			for k := range 9 {
				at := frame.apply(rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), float64(k)*2*math.Pi/9+f.rnd()).applyDir(mathx.V3(1.35, 0.1, 0)))
				long := r * (3 + 3.5*f.rnd()) * hot
				f.now(fxShot, at.Add(c).Add(nose.Scale(long*0.85)), nose.Scale(long), r*0.75, colFireLight, 0.8, 0, 0)
				f.now(fxShot, at.Add(c).Add(nose.Scale(long*0.4)), nose.Scale(long*0.5), r*0.4, colHot, 0.9, 0, 0)
			}
		}
		catch := smoothstep(0, 0.02, d.left) * (1 - smoothstep(catchAt, catchAt+0.05, d.left))
		if catch > 0 && effects.on(effEngines) {
			for k := range 4 {
				at := frame.apply(rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), (float64(k)+0.5)*math.Pi/2).applyDir(mathx.V3(1.3, 0, 0)))
				long := r * (1.5 + 0.5*f.rnd()) * catch
				f.now(fxShot, at.Add(c).Sub(nose.Scale(long)), nose.Scale(long), r*0.3, colHot, 1, 0, 0)
				f.now(fxShot, at.Add(c).Sub(nose.Scale(long*0.5)), nose.Scale(long*0.5), r*0.16, white3, 1, 0, 0)
			}
			f.now(fxGlow, foot.Add(c), nose, r*2.4*catch, colFireLight, 0.7, 0, 0)
		}
		if dt <= 0 {
			continue
		}
		f.podSmoke(d, foot, nose, up, r, dt)
	}
}

// podSmoke is what a pod leaves behind in the air, and what its engines blow off the ground.
func (f *lookFX) podSmoke(d fall, foot, nose, up mathx.Vec3, r, dt float64) {
	defer f.as(rankPlain)()
	id := podPlume(d.owner)
	from, ok := f.plume[id]
	f.plume[id] = foot
	if gap := foot.Dist(from); ok && gap < 200 && effects.on(effTrails) {
		few := math.Max(f.amount, 0.45)
		n, wide := gap/(0.32*r)*few, 1/math.Sqrt(few)
		for i := range int(n*f.thin(f.rank) + f.rnd()) {
			p := from.Lerp(foot, (float64(i)+f.rnd())/math.Max(n, 1)).Add(nose.Scale(2.4 * r))
			f.add(puff{kind: fxFire, body: d.body, p: p.Add(f.ball().Scale(r * 0.4)), v: f.ball().Scale(3), s0: r * 1.1, s1: r * 0.4, life: f.span(0.35, 0.9), drag: 1, col: white3, a: 0.95})
			f.add(puff{kind: fxSmoke, body: d.body, p: p.Add(f.ball().Scale(r * 0.3)), v: f.ball().Scale(1.6), s0: r * 0.45 * wide, s1: r * f.span(1.3, 2.1) * wide, life: f.span(2.6, 4.6), age: -f.span(0.05, 0.25), drag: 0.9, col: colSmokeGrey, a: 0.5})
		}
	}
	if f.rnd() < 12*dt {
		f.light(lamp{body: d.body, p: foot, col: [3]float32{44, 24, 9}, reach: r * 12, life: 0.16})
	}
	if floor := d.spot.Len(); foot.Len()-floor < 5*r && effects.on(effDust) {
		side := up.AnyPerp().Norm()
		for range f.count(170 * dt) {
			away := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
			f.add(puff{kind: fxSmoke, body: d.body, p: up.Scale(floor + 0.8).Add(away.Scale(r * f.span(0.3, 1))), v: away.Scale(r * f.span(2.5, 5)).Add(up.Scale(f.span(0.5, 3))),
				s0: r * 0.25, s1: r * f.span(0.8, 1.4), life: f.span(0.8, 1.8), drag: 1.5, col: colDust, a: 0.5, floor: floor})
		}
	}
}

// plainPods are the pods without the detailed look.
func (a *App) plainPods(alpha float64) {
	for _, d := range falls(&a.curr, alpha) {
		if d.body != a.focus {
			continue
		}
		f, c := a.podFrame(d), a.bodyPos(d.body, alpha)
		r := a.catalog[commanderDef].Radius
		foot, tip := vec(f.T.Add(c)), vec(f.apply(mathx.V3(0, 2.7, 0)).Add(c))
		rl.DrawCylinderEx(foot, tip, float32(1.3*r), float32(0.3*r), 12, teamColors[int(d.owner)%len(teamColors)])
		rl.DrawCylinderEx(tip, vec(f.apply(mathx.V3(0, 9, 0)).Add(c)), float32(0.9*r), 0, 10, rl.NewColor(255, 170, 60, 150))
	}
}

// podJolt is how the camera shakes when the own pod hits the ground.
func (a *App) podJolt(alpha float64) mathx.Vec3 {
	if a.podAt == 0 || a.curr.Tick < a.podAt || a.sys.on {
		return mathx.Vec3{}
	}
	t := (float64(a.curr.Tick-a.podAt) + alpha) * a.tickTime()
	k := 0.012 * math.Exp(-5*t) * math.Max(a.cam.Dist-0.9*a.bodyRadius(a.focus), 20)
	if t > 1.5 {
		return mathx.Vec3{}
	}
	at := func(hz, off float64) float64 { return k * math.Sin(2*math.Pi*hz*t+off) }
	return mathx.V3(at(9.1, 0.3), at(11.3, 1.9), at(8.4, 4.1))
}
