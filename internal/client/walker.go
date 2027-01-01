package client

import (
	"math"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How legs walk. A foot that is down stays where it is on the planet, and the
// body moves over it, whichever way the unit walks, turns or is pushed. When the
// body has gone as far as the leg reaches, the foot lifts, swings to where it
// will be needed next, and comes down on the ground there. Faster means longer
// steps first, then quicker ones; a run is when both feet are off the ground
// between two steps. A unit that stops brings its feet back under it.
//
// The state is per unit and only kept while it is on screen; it starts from a
// standing pose. Two-legged bots and the six-legged titan use the same code with
// other numbers (stride).

// maxFeet is how many legs a walker can have.
const maxFeet = lookgen.NumLegs

// stride is how a kind of unit walks. Lengths are in radii.
type stride struct {
	feet   int
	home   [maxFeet]mathx.Vec3 // where each foot stands at rest, unit frame
	when   [maxFeet]float64    // when in the cycle each foot lifts off, 0..1
	reach  float64             // how far the body goes over a foot that is down, at most
	down   float64             // share of the cycle a foot is down, walking
	quick  float64             // cycles per second at most, walking or running
	settle float64             // cycles per second while it brings its feet home
	lift   float64             // how high a foot swings
	slack  float64             // a foot this near its home may stay there
	pairs  bool                // two bots, one behind the other: each steps with its own two
}

// crew is which of them foot i belongs to.
func (s *stride) crew(i int) int {
	if s.pairs {
		return i / 2
	}
	return 0
}

// foot is one foot of a walker, planet-local.
type foot struct {
	at, up, dir    mathx.Vec3 // where it is, the ground's normal there, and where its toes point
	from, fromDir  mathx.Vec3 // where it lifted off
	to, toUp       mathx.Vec3 // where it comes down
	swing          float64    // how far along in the air, 0..1
	air, done, set bool       // in the air; stepped in this cycle; to is known
	past           float64    // on the ground: how much of its time there is over, 0..1
}

// walker is the legs of one unit.
type walker struct {
	on    bool // in use since the last frame
	phase float64
	feet  [maxFeet]foot
	hint  int32

	landed uint8 // which feet came down this frame, one bit each

	// How the body rides on them, smoothed: how far it is up and to the right, in
	// radii; of both bots where there are two. load is what they carry, which follows late.
	rise, sway [2]float64
	load       float64

	stride *stride
	walks  *lookgen.Walk // two-legged: how its legs are put together
	now    stance        // where the feet are this frame
	body   affine        // two-legged: what the body does on them, or what two carry between them
	bots   [2]affine     // and then those two
}

// stance is where a walker's feet are this frame in the unit frame, in radii.
type stance struct {
	feet [maxFeet]footing
	n    int
}

// footing is one foot of a stance: its sole's place, the way up there and the
// way its toes point, and whether it is in the air.
type footing struct {
	at, up, dir mathx.Vec3
	air         float64 // 0 on the ground .. 1 at the top of its swing
	past        float64 // on the ground: how much of its time there is over
}

// walkPlace is where a walker's body is this frame, planet-local.
type walkPlace struct {
	at, right, up, fwd mathx.Vec3
	vel                mathx.Vec3 // world units per second
	turn               float64    // rad/s, + = right
	r                  float64    // the unit's radius
	ground             surfaceNearFunc
}

// world is unit-frame point p (radii) on the plane the unit stands on.
func (w *walkPlace) world(p mathx.Vec3) mathx.Vec3 {
	return w.at.Add(w.right.Scale(p.X * w.r)).Add(w.fwd.Scale(p.Z * w.r))
}

// touch is the ground under planet-local point p.
func (w *walkPlace) touch(p mathx.Vec3, hint *int32) (at, up mathx.Vec3) {
	n := p.Norm()
	if w.ground != nil {
		if q, u, ok := w.ground(n, hint); ok {
			return q, u
		}
	}
	return n.Scale(w.at.Len()), n
}

// legPace is how fast the feet have to work, in radii per second: turning on the
// spot moves them too.
func (s *stride) legPace(w *walkPlace) float64 {
	arm := math.Hypot(s.home[0].X, s.home[0].Z)
	return w.vel.Len()/w.r + math.Abs(w.turn)*arm
}

// cycle is how many cycles a second the legs make at pace, and what share of one
// each foot is down.
func (s *stride) cycle(pace float64) (hz, down float64) {
	if pace < 1e-6 {
		return s.settle, s.down
	}
	step := s.reach * math.Min(1, 0.5+0.25*pace)
	hz = s.down * pace / step
	if hz > s.quick { // as quick as it gets: into a run
		return s.quick, mathx.Clamp(s.reach*s.quick/pace, 0.15, s.down)
	}
	return math.Max(hz, s.settle), s.down
}

// stand puts the feet where they are at rest.
func (k *walker) stand(s *stride, w *walkPlace) {
	*k = walker{on: true, hint: k.hint, stride: k.stride, walks: k.walks}
	for i := range s.feet {
		f := &k.feet[i]
		f.at, f.up = w.touch(w.world(s.home[i]), &k.hint)
		f.dir = w.fwd
	}
}

// step moves the feet on by dt.
func (k *walker) step(s *stride, w *walkPlace, dt float64) {
	k.landed = 0
	far := 4 * s.reach * w.r
	if !k.on || k.feet[0].at.Dist(w.world(s.home[0])) > far+4*w.r { // new, or it was put somewhere else
		k.stand(s, w)
		return
	}
	if dt <= 0 {
		return
	}
	pace := s.legPace(w)
	hz, down := s.cycle(pace)
	moving := pace > 0.05
	if !moving && !k.astray(s, w) {
		return
	}
	k.phase += hz * dt
	k.phase -= math.Floor(k.phase)
	var aloft [2]int // feet in the air, of each crew
	for i := range s.feet {
		if k.feet[i].air {
			aloft[s.crew(i)]++
		}
	}
	for i := range s.feet {
		f := &k.feet[i]
		at := k.phase - s.when[i]
		at -= math.Floor(at)  // 0 as its swing begins
		swings := at < 1-down // it should be in the air
		if !swings {
			f.done = false
			f.past = (at - (1 - down)) / down
		}
		if !f.air {
			home, inAir := w.world(s.home[i]), &aloft[s.crew(i)]
			off := f.at.Sub(home).ProjectOnPlane(w.up).Len()
			late := off > 0.8*s.reach*w.r && *inAir < max(s.feet/3, 1) // left behind: don't wait for its turn
			free := s.feet == 2 || s.pairs || *inAir < s.feet/3        // enough others carry it
			if swings && free && !f.done && (moving || off > s.slack*w.r) || late {
				f.air, f.set, f.swing = true, false, 0
				f.from, f.fromDir = f.at, f.dir
				*inAir++
			}
		}
		if f.air {
			k.swing(s, w, i, dt, (1-down)/hz, down/hz)
		}
	}
}

// astray reports whether a foot is in the air or not where it stands at rest.
func (k *walker) astray(s *stride, w *walkPlace) bool {
	for i := range s.feet {
		f := &k.feet[i]
		if f.air || f.at.Sub(w.world(s.home[i])).ProjectOnPlane(w.up).Len() > s.slack*w.r || f.dir.Dot(w.fwd) < 0.94 {
			return true
		}
	}
	return false
}

// swing moves foot i through the air for dt of a swing of whole seconds. It will
// be down for stay seconds, and comes down so that the body is over it halfway
// through.
func (k *walker) swing(s *stride, w *walkPlace, i int, dt, whole, stay float64) {
	f := &k.feet[i]
	f.swing += dt / whole
	// The hip pulls it along, more and more: a running bot's foot doesn't stay
	// behind while the body flies on.
	if v := w.vel.Len(); v > 0 {
		lag := 0.3 * s.reach * w.r / v
		f.from = f.from.Add(w.vel.Scale(dt * (1 - math.Exp(-f.swing*whole/lag))))
	}
	left := math.Max(1-f.swing, 0) * whole
	ahead := left + stay/2
	// Where its home will be by then: the body goes on and turns on.
	sin, cos := math.Sincos(mathx.Clamp(w.turn*ahead, -1, 1))
	h := s.home[i]
	turned := mathx.V3(h.X*cos+h.Z*sin, 0, h.Z*cos-h.X*sin)
	lead := w.vel.Scale(ahead)
	goal := w.world(turned).Add(lead)
	toes := w.fwd.Scale(cos).Add(w.right.Scale(sin))
	if !f.set || f.swing >= 1 {
		f.to, f.toUp = w.touch(goal, &k.hint)
		f.set = true
	}
	if f.swing >= 1 {
		f.at, f.up, f.dir = f.to, f.toUp, toes.ProjectOnPlane(f.toUp).Norm()
		f.air, f.done, f.past = false, true, 0
		k.landed |= 1 << i
		return
	}
	goal = goal.Norm().Scale(f.to.Len())
	e := ease(f.swing)
	flat := f.from.Lerp(goal, e)
	f.at = flat.Add(w.up.Scale(s.lift * w.r * math.Sin(math.Pi*f.swing)))
	f.up = f.up.Lerp(f.toUp, math.Min(4*dt/whole, 1)).Norm()
	f.dir = f.fromDir.Lerp(toes, e).ProjectOnPlane(w.up).Norm()
	if f.dir == (mathx.Vec3{}) {
		f.dir = w.fwd
	}
}

// footings writes where the feet are to out, in the unit frame.
func (k *walker) footings(s *stride, w *walkPlace, out *stance) {
	out.n = s.feet
	in := func(v mathx.Vec3) mathx.Vec3 { return mathx.V3(v.Dot(w.right), v.Dot(w.up), v.Dot(w.fwd)) }
	for i := range s.feet {
		f := &k.feet[i]
		g := &out.feet[i]
		g.at, g.up, g.dir = in(f.at.Sub(w.at)).Scale(1/w.r), in(f.up), in(f.dir)
		g.air, g.past = 0, f.past
		if f.air {
			g.air = math.Sin(math.Pi * f.swing)
			g.past = 1 - f.swing // the heel comes down as it swings
		}
	}
}

// ---------------------------------------------------------------- two legs

// How a two-legged body rides on its feet, in radii and radians.
const (
	legCrouch  = 0.02  // it never quite straightens its legs
	hipSway    = 0.045 // it leans over the foot it stands on
	hipRoll    = 2.2 * math.Pi / 180
	heelLift   = 34 * math.Pi / 180 // how far a foot rolls over its toes before it lifts off
	toeUp      = 14 * math.Pi / 180 // toes up as it swings
	walkLean   = 0.02               // forward lean per radius a second
	walkLeanUp = 0.012              // and per radius a second squared, speeding up
	maxLean    = 9 * math.Pi / 180
	slopeLean  = 0.3 // share of the slope the body leans with
	maxRise    = 0.4 // how far up or down it follows the ground
	riseTau    = 0.05
	swayTau    = 0.09

	maxRisePair = 0.75 // that of two bots, whose feet are farther from the unit's middle
	loadTau     = 0.3  // what they carry swings after their steps
	loadRoll    = 5 * math.Pi / 180
)

// botStride is the stride of a bot with legs like l.
func botStride(l *lookgen.Walk) *stride {
	drop := 0.94 * (l.Hip.Y - l.Ankle.Y)
	reach := 2 * math.Sqrt(math.Max(l.Reach()*l.Reach()-drop*drop, 0.01))
	s := &stride{feet: 2, reach: reach, down: 0.6, quick: 3, settle: 1.5, lift: 0.14, slack: 0.1}
	s.home[0] = mathx.V3(l.Ankle.X, 0, l.Ankle.Z)
	s.home[1] = mathx.V3(-l.Ankle.X, 0, l.Ankle.Z)
	s.when[1] = 0.5
	if n := l.Next; n != nil { // the one behind steps halfway between the steps of the other
		s.feet, s.pairs = 4, true
		s.home[2], s.home[3] = mathx.V3(n.Ankle.X, 0, n.Ankle.Z), mathx.V3(-n.Ankle.X, 0, n.Ankle.Z)
		s.when[2], s.when[3] = 0.25, 0.75
	}
	return s
}

// ride works out how a two-legged body rides on its feet, and returns what moves
// it (about pivot) from its rest pose.
func (k *walker) ride(l *lookgen.Walk, st *stance, pivot mathx.Vec3, speed, accel, dt float64) affine {
	if l.Next != nil {
		return k.carry(l, st, pivot, speed, accel, dt)
	}
	return k.rideOn(0, l, st, pivot, maxRise, speed, accel, dt)
}

// carry is that for two bots with a load between them: each rides on its own feet, and what
// it returns moves the load, which hangs between their shoulders.
func (k *walker) carry(l *lookgen.Walk, st *stance, pivot mathx.Vec3, speed, accel, dt float64) affine {
	for i, w := range [2]*lookgen.Walk{l, l.Next} {
		pivot.Z = w.Hip.Z
		k.bots[i] = k.rideOn(i, w, st, pivot, maxRisePair, speed, accel, dt)
	}
	fore, aft := k.bots[0].apply(l.Carry[0]), k.bots[1].apply(l.Carry[1])
	z := fore.Sub(aft).Norm()
	x := mathx.V3(0, 1, 0).Cross(z).Norm()
	rest := l.Carry[0].Lerp(l.Carry[1], 0.5)
	out := affine{X: x, Y: z.Cross(x), Z: z}
	out.T = fore.Lerp(aft, 0.5).Sub(out.applyDir(rest))
	k.load = smooth(k.load, (k.sway[0]+k.sway[1])/2, dt, loadTau)
	return out.then(rotateAbout(rest, mathx.V3(0, 0, 1), loadRoll*k.load))
}

// rideOn is ride for the crew's bot number n, with legs l, up and down by most at most.
func (k *walker) rideOn(n int, l *lookgen.Walk, st *stance, pivot mathx.Vec3, most, speed, accel, dt float64) affine {
	mean, top := 0.0, math.Inf(1)
	side, stands := 0.0, 0
	var slope mathx.Vec3
	for i := range 2 {
		f := &st.feet[2*n+i]
		mean += f.at.Y * (1 - f.air) / 2
		slope = slope.Add(f.up.Scale(0.5))
		if f.air > 0 {
			continue
		}
		hip := l.At(i)[0]
		out := math.Hypot(f.at.X-hip.X, f.at.Z-hip.Z)
		reach := l.Reach()
		top = math.Min(top, f.at.Y+l.Ankle.Y+math.Sqrt(math.Max(reach*reach-out*out, 0.05))-hip.Y)
		stands++
		side += math.Copysign(1, hip.X)
	}
	rise := math.Min(mean, top) - legCrouch
	if stands == 0 { // between two steps of a run
		rise = mean
	}
	if stands != 1 {
		side = 0
	}
	k.rise[n] = smooth(k.rise[n], mathx.Clamp(rise, -most, most), dt, riseTau)
	k.sway[n] = smooth(k.sway[n], side, dt, swayTau)
	lean := mathx.Clamp(walkLean*speed+walkLeanUp*accel, -maxLean, maxLean) + slopeLean*math.Atan2(slope.Z, slope.Y)
	return translate(mathx.V3(hipSway*k.sway[n], k.rise[n], 0)).
		then(rotateAbout(pivot, mathx.V3(1, 0, 0), lean)).
		then(rotateAbout(pivot, mathx.V3(0, 0, 1), hipRoll*k.sway[n]-slopeLean*math.Atan2(slope.X, slope.Y)))
}

// allLegsOn is legsOn for every bot of k.
func (k *walker) allLegsOn(out *[4][3]affine) {
	if n := k.walks.Next; n != nil {
		legsOn(k.walks, k.stride, &k.now, 0, k.bots[0], out)
		legsOn(n, k.stride, &k.now, 2, k.bots[1], out)
		return
	}
	legsOn(k.walks, k.stride, &k.now, 0, k.body, out)
}

// legsOn bends both legs from the body's hips to the feet of st, from its foot first on: what moves
// each part from where the model has it.
func legsOn(l *lookgen.Walk, s *stride, st *stance, first int, body affine, out *[4][3]affine) {
	for i := range 2 {
		f := &st.feet[first+i]
		behind := mathx.Clamp((s.home[first+i].Z-f.at.Z)/(0.5*s.reach), 0, 1)
		k := 0.0 // how far along its swing
		if f.air > 0 {
			k = 1 - f.past
		}
		roll := heelLift*behind*behind*(1-k)*(1-k) - toeUp*f.air
		up, dir := f.up, f.dir.ProjectOnPlane(f.up).Norm()
		// Over the toes: the ankle rises and comes forward.
		sin, cos := math.Sincos(roll)
		toe := f.at.Add(dir.Scale(l.Toe))
		h := l.Ankle.Y
		if roll < 0 { // on the heel instead
			toe = f.at
		}
		arm := toe.Sub(f.at).Len()
		ankle := toe.Add(dir.Scale(h*sin - arm*cos)).Add(up.Scale(h*cos + arm*sin))
		tipUp, tipDir := up.Scale(cos).Add(dir.Scale(sin)), dir.Scale(cos).Sub(up.Scale(sin))
		ahead := dir.Add(mathx.V3(0, 0, 1)).Norm()
		part := l.Bend(i, body.apply(l.At(i)[0]), ankle, ahead, tipUp, tipDir)
		for j := range part {
			out[first+i][j] = affine(part[j])
		}
	}
}

// botStrides are the strides of the two-legged models, by def. Several cores ask for them at a time
// when there are many units (sideBySide).
var botStrides sync.Map // protocol.DefID to *stride

// strideFor is the stride of def, whose legs are l.
func strideFor(def protocol.DefID, l *lookgen.Walk) *stride {
	s, ok := botStrides.Load(def)
	if !ok {
		s, _ = botStrides.LoadOrStore(def, botStride(l))
	}
	return s.(*stride)
}

// strideOf is how the legs of v's model work: nil if it has none that step.
func strideOf(v *unitView) (*stride, *lookgen.Walk) {
	id := v.state.Def
	if sixLegged[id] {
		return spiderStride, nil
	}
	if lookLive == nil {
		return nil, nil // the primitives' legs are one piece each
	}
	u := lookLive.unitOf(id, v.info.Chassis)
	if u == nil || u.walk == nil {
		return nil, nil
	}
	return strideFor(u.def, u.walk), u.walk
}

// closePx is how large a unit is on screen, in pixels, from which the ground is
// looked up under each of its corners, on a window of ordinary height.
const closePx = 40

// trackHalf is how far a vehicle's tracks are from its middle, in radii.
const trackHalf = 0.66

// leaveGround forgets how a stands: it starts afresh when it is next seen.
func (a *unitAnim) leaveGround() {
	a.ride.on = false
	if a.legs != nil {
		a.legs.on = false
	}
}

// touchDown brings v and the ground together for this frame: vehicles lie on it,
// feet stand on it. px is how large v is on screen: small ones only follow the
// slope, or swing their legs.
func (s *animState) touchDown(a *unitAnim, v *unitView, px, dt float64) {
	if v.state.Built < 1 || v.model == nil || v.state.Body == 0 || v.info.Kind == protocol.DefStructure || v.info.Layer != protocol.LayerLand {
		a.leaveGround()
		return
	}
	if s.ground != nil && s.under != v.state.Body {
		s.under, s.surface = v.state.Body, s.ground(v.state.Body)
	}
	ground := s.surface
	if v.inside { // the factory's floor (assembly.go)
		ground = nil
	}
	at := v.ground.Sub(v.center.Sub(v.local)) // planet-local
	r := max(v.info.Radius, 1)
	vel, turn := v.vel, mathx.Clamp(v.turn, -maxHullTurn, maxHullTurn)
	if v.speed > maxAnimSpeedRS*r { // put somewhere else, not driven there
		vel, turn = mathx.Vec3{}, 0
	}
	motion := motionOf(v.info, v.model)
	along := vel.Dot(v.xform.Z.Norm()) / r
	if (motion == motionVehicle || motion == motionHover) && effects.on(effTracks) {
		a.ride.turnTracks(along, turn, trackHalf, dt)
	}
	if v.off || v.tiny || v.still {
		a.leaveGround()
		return
	}
	switch motion {
	case motionVehicle, motionHover:
		far := effects[effTilt] < effFull || px < closePx
		if !effects.on(effTilt) {
			ground = nil
		}
		s.hint = a.hint // a's own address would put every unit on the heap
		a.ride.step(v, at, ground, &s.hint, far, dt)
		a.hint = s.hint
		v.slope = a.ride.normal
		if px < s.fine {
			a.ride.settle(along)
			return
		}
		if !effects.on(effSprings) {
			along, turn = 0, 0
		}
		a.ride.rock(along, turn, a.aim[0].yaw, a.fired == 0 && effects.on(effKick), kick(&v.info), motion == motionHover, dt)
	case motionWalker, motionSpider:
		st, walks := strideOf(v)
		if st == nil || walks != nil && (px < s.fine || !effects.on(effLegs)) { // or its legs only swing
			a.leaveGround()
			return
		}
		if effects[effLegs] < effFull {
			ground = nil
		}
		if a.legs == nil {
			a.legs = &walker{hint: -1}
		}
		k := a.legs
		k.stride, k.walks = st, walks
		w := walkPlace{at: at, right: v.xform.X.Norm(), up: v.xform.Y.Norm(), fwd: v.xform.Z.Norm(), vel: vel, turn: turn, r: r, ground: ground}
		k.step(st, &w, dt)
		k.footings(st, &w, &k.now)
		for i := range st.feet {
			v.slope = v.slope.Add(k.feet[i].up)
		}
		v.slope = v.slope.Norm()
		if walks != nil {
			k.body = k.ride(walks, &k.now, v.model.rig[grpBody].pivot, a.speed/r, a.accel/r, dt)
		}
	}
}

// groundNear is the drawn ground of body, for animState.
func (a *App) groundNear(body protocol.BodyID) surfaceNearFunc {
	if pm := a.meshOf(body); pm != nil {
		return pm.surfaceNear
	}
	return nil
}
