package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit views: each frame, units are interpolated between snapshots and given
// a chassis transform; unitdraw.go draws them instanced.

// unitView is one unit as drawn this frame.
type unitView struct {
	state  protocol.UnitState
	info   protocol.DefInfo
	center mathx.Vec3 // world-space center of the drawn shape (for picking)
	local  mathx.Vec3 // the same center, planet-local (for aiming new shots)
	radius float64    // picking radius: covers the drawn shape
	model  *model     // what it looks like (models.go)
	xform  affine     // unit frame -> world space for its model (modelFrame)
	ground mathx.Vec3 // world-space point on the surface under the unit
	up     mathx.Vec3 // surface normal
	off    bool       // out of view, not even its shadow or light shows (cullUnits)
	still  bool       // too small on screen to see its parts move (Settings > Animation)
	tiny   bool       // an icon that covers its model: neither that nor its shadow is drawn (markTinyModels)
	icon   float64    // how much of its icon shows, 0 to 1: far from the camera, all of it (markIcons)
	iconPx float64    // the icon's side on the screen

	// Animation (A4, anim.go). speed and turn come from the snapshot pair
	// this frame interpolates between; pose is filled by animState.update.
	speed    float64    // world units/s
	slope    mathx.Vec3 // land units: the ground's normal under it, once it is looked up (touchDown)
	vel      mathx.Vec3 // the same with its direction, planet-local
	climb    float64    // aircraft: how fast it gains height over the ground, world units/s
	aim      mathx.Vec3 // which way its gun points (UnitState.Aim), as drawn; zero = at rest, or unknown
	turn     float64    // heading change, rad/s, + = right
	backward bool       // moving against its heading (a strafing bot backing off): legs cycle in reverse
	animated bool       // pose applies (false: drawn at rest)
	made     float64    // factories: how much of state.Making is there, 0..1 (assembly.go)
	forming  float64    // just finished: how much of the hologram it was is solid, 0 = it all is
	launch   float64    // on a rocket or unfolding (UnitState.Launch), as drawn
	at       mathx.Vec3 // then: where it is, planet-local (local is its middle)
	pad      float64    // launchers: how much of a rocket stands there
	bare     bool       // ... and it isn't drawn with them (liftoff.go)
	inside   bool       // on its way out of the factory that made it, over floor and ramp instead of the ground
	pose     *animPose  // per-group transforms and effects, in animState.poses
}

// interpolateUnits builds this frame's unit views, lerping each unit between
// the previous and current snapshot. Both Units slices are sorted by ID, so a
// merge-join pairs them in O(n). Units new this tick are drawn where they are.
func (a *App) interpolateUnits(alpha float64, out []unitView) []unitView {
	a.updateLowAir(alpha)
	n := len(a.curr.Units)
	out = slices.Grow(out[:0], n)[:n]
	sideBySide(n, func(from, to int) { a.interpolate(alpha, out, from, to) })
	carryCargo(out)
	a.drawLeaving(out, alpha) // assembly.go
	return out
}

// interpolate fills out[from:to].
func (a *App) interpolate(alpha float64, out []unitView, from, to int) {
	prev := a.prev.Units
	j, _ := findUnit(prev, a.curr.Units[from].ID)
	tick := 1 / float64(max(a.cfg.TickRate, 1))
	var kinds infoMemo
	var body protocol.BodyID // the last one looked up, where it is, and the cell that the last unit on it was in
	var at mathx.Vec3
	var turn affine // how what stands there is turned
	var askew bool
	hint, looked := int32(-1), false
	for i := from; i < to; i++ {
		u := &a.curr.Units[i]
		for j < len(prev) && prev[j].ID < u.ID {
			j++
		}
		var was *protocol.UnitState
		if j < len(prev) && prev[j].ID == u.ID {
			was = &prev[j]
		}
		local, fwd := u.Pos, u.Forward
		aim := u.Aim
		var speed, turns, climb float64
		var vel mathx.Vec3
		backward := false
		if was != nil && was.Body == u.Body && !leapt(was.Pos, u.Pos) {
			local = was.Pos.Lerp(u.Pos, alpha)
			fwd = was.Forward.Lerp(u.Forward, alpha)
			vel = u.Pos.Sub(was.Pos).Scale(1 / tick)
			speed = vel.Len()
			turns = turnRate(was.Forward, u.Forward, u.Pos, tick)
			if aim != (mathx.Vec3{}) && was.Aim != (mathx.Vec3{}) {
				if d := was.Aim.Lerp(aim, alpha); d.LenSq() > 1e-6 {
					aim = d.Norm()
				}
			}
			climb = (u.Alt - was.Alt) / tick
			backward = u.Pos.Sub(was.Pos).Dot(u.Forward) < 0
		}
		if was != nil && was.Body != u.Body && u.Layer == was.Layer && u.Bound|was.Bound != 0 {
			// It leaves a planet or gets to one: the same place, seen from another one's middle.
			local = a.systemPos(was.Body, 0).Add(was.Pos).Sub(a.systemPos(u.Body, 0)).Lerp(u.Pos, alpha)
			fwd = was.Forward.Lerp(u.Forward, alpha)
		}
		local = a.liftNear(u.Body, local, &hint) // onto the drawn tiles (V6)
		if u.Layer == protocol.LayerAir {
			local = a.lowered(u.Body, local)
		}
		if !looked || body != u.Body {
			body, at, looked = u.Body, a.systemPos(u.Body, alpha), true
			of := a.frameOf(u.Body, alpha)
			if askew = of != a.frame; askew {
				turn = of.to(a.frame)
			} else if u.Body != 0 {
				at = a.frame.in(at)
			}
		}
		ground := at.Add(local)
		around := local
		if travels(u) {
			if u.Layer == protocol.LayerAir {
				local = a.loweredOut(local, alpha)
				ground = local
			}
			turned := fwd
			if was != nil {
				turned = was.Forward
			}
			a.trips.mu.Lock() // few travel at a time
			fwd = a.trips.turnTo(u.ID, turned, fwd, (float64(a.curr.Tick)+alpha)/float64(max(a.cfg.TickRate, 1)))
			around = upright(local, fwd, a.spheres(alpha)) // tripsdraw.go: its middle isn't the sun
			a.trips.mu.Unlock()
		}
		v := &out[i]
		v.set(u, kinds.of(a, u.Owner, u.Def), ground, around, fwd)
		if askew {
			v.turnOn(turn)
		}
		if travels(u) {
			v.local = v.center
		}
		v.aim = a.aimDrawn(u, aim)
		v.speed, v.vel, v.turn, v.climb, v.backward = speed, vel, turns, climb, backward
		if v.made = u.Made; u.Making != "" && was != nil && was.Making == u.Making && was.Made <= u.Made {
			v.made = was.Made + (u.Made-was.Made)*alpha
		}
		if u.Launch > 0 {
			v.launch, v.at = u.Launch, local
			if was != nil && was.Launch > 0 {
				v.launch = was.Launch + (u.Launch-was.Launch)*alpha
			}
		}
	}
}

// makeView places one unit for drawing and picking. ground is the world-space
// point under it, local the same point planet-local (its direction is "up"),
// and fwd its heading (zero for structures).
func makeView(u protocol.UnitState, info protocol.DefInfo, ground, local, fwd mathx.Vec3) (v unitView) {
	v.set(&u, &info, ground, local, fwd)
	return v
}

// set makes v what makeView returns, whatever it was before.
func (v *unitView) set(u *protocol.UnitState, info *protocol.DefInfo, ground, local, fwd mathx.Vec3) {
	r := info.Radius
	if r <= 0 {
		r = 5
	}
	m := modelOf(u.Def, info.Chassis)
	s := buildScale(u.Built)
	up := local.Norm()
	k := r * s
	mid := (m.lo.Y + m.hi.Y) / 2 * k // the model's vertical middle (air models float above their origin)
	half := (m.hi.Y - m.lo.Y) / 2 * k
	*v = unitView{
		state:  *u,
		info:   *info,
		center: ground.Add(up.Scale(mid)),
		local:  local.Add(up.Scale(mid)),
		radius: max(half, k*1.2),
		model:  m,
		xform:  modelFrame(ground, up, fwd, r, s),
		ground: ground,
		up:     up,
	}
}

// cullKey is what cullUnits' work depends on within a frame.
type cullKey struct {
	cam   camView
	focus protocol.BodyID
	units int
}

// cullUnits marks the units that cannot be seen from the camera: behind it,
// outside its cone or past the planet's horizon.
func (a *App) cullUnits(alpha float64) {
	if a.sys.mix > 0 {
		return
	}
	cam := a.camView()
	if key := (cullKey{cam, a.focus, len(a.units)}); a.culled == key { // done already, before the poses (Run)
		return
	} else {
		a.culled = key
	}
	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	center, radius := a.bodyPos(a.focus, alpha), a.bodyRadius(a.focus)
	sideBySide(len(a.units), func(from, to int) {
		for i := from; i < to; i++ {
			v := &a.units[i]
			if v.state.Body != a.focus || v.info.Layer == protocol.LayerOrbital {
				continue
			}
			reach := v.radius*3 + 30 // its shadow and light pool reach past it
			if v.info.Layer == protocol.LayerAir {
				reach += 120
			}
			v.off = !inView(cam, aspect, v.ground, reach, center, radius)
		}
	})
}

func (a *App) drawUnits() {
	a.unitR.draw(a.units)
	if i := a.hoverUnit; i >= 0 && !a.cfg.Clean && a.units[i].state.Body != 0 { // the others have a ring (tripsdraw.go)
		v := &a.units[i]
		rl.DrawSphereWires(vec(v.center), float32(pickRadius(v)*1.15), 8, 12, rl.White)
	}
}

// pickUnit returns the index in a.units of the nearest unit on the focused
// body (or in transit) hit by the ray, and the distance along the (normalized) ray; -1 if none.
func (a *App) pickUnit(origin, dir mathx.Vec3) (int, float64) {
	best, bestT := -1, 0.0
	for i := range a.units {
		v := &a.units[i]
		if v.state.Aboard != 0 || v.state.Body != a.focus && v.state.Body != 0 { // in-transit units are pickable by their marker
			continue
		}
		if t, ok := geo.RaySphere(origin, dir, v.center, pickRadius(v)); ok && (best < 0 || t < bestT) {
			best, bestT = i, t
		}
		if at, r, ok := v.barrelBall(); ok {
			if t, ok := geo.RaySphere(origin, dir, at, r); ok && (best < 0 || t < bestT) {
				best, bestT = i, t
			}
		}
	}
	if best >= 0 {
		best = a.upgradeOf(best)
	}
	return best, bestT
}

// upgradeOf is the unfinished structure going up on top of unit i (an
// advanced extractor on a basic one), which is hidden inside it, or i.
func (a *App) upgradeOf(i int) int {
	old := &a.units[i].state
	if old.Built < 1 || a.units[i].info.Kind != protocol.DefStructure {
		return i
	}
	for k := range a.units {
		u := &a.units[k].state
		if u.Built < 1 && u.Owner == old.Owner && u.Body == old.Body && a.units[k].info.Upgrades == old.Def && u.Pos.Dist(old.Pos) < 2 {
			return k
		}
	}
	return i
}

func (v *unitView) describe(s *protocol.Snapshot) string {
	name := v.info.Name
	if name == "" {
		name = string(v.state.Def)
	}
	if seat, ok := seatOf(s, v.state.Owner, v.state.ID); ok {
		return name + "   " + personName(v.state.Owner, seat)
	}
	return name + "   " + sideName(s, v.state.Owner)
}

// tinyModelFrac is how small a model may be, as a fraction of the strategic
// icon over it, before it is not drawn. The size goes by the ball around the
// model, which few fill, so the icon hides nearly all of one a fifth larger.
const tinyModelFrac = 1.2

// modelPx is the projected diameter in pixels of a shape of the given radius,
// dist away from a camera with vertical field of view fovyDeg, on a
// screenH-pixel-tall screen. Pure.
func modelPx(radius, dist, screenH, fovyDeg float64) float64 {
	if dist <= 0 {
		return math.Inf(1)
	}
	return 2 * radius * screenH / (2 * dist * math.Tan(fovyDeg*math.Pi/360))
}

// modelTooSmall reports whether a model of mPx pixels across hides under an
// icon of iconPx pixels. Pure.
func modelTooSmall(mPx, iconPx float64) bool { return mPx < tinyModelFrac*iconPx }

// markTinyModels sets unitView.tiny for every unit this frame, after cullUnits and
// markIcons: those out of view count as tiny, and nothing draws them. So do those
// whose icon is all there and covers the model: skipping it (and its shadow) is
// nearly invisible and saves most of what a far unit costs.
func (a *App) markTinyModels() {
	if !a.unitsShown(a.home) { // from space only the engines of what they push
		for i := range a.units {
			v := &a.units[i]
			b, _ := findBody(a.curr, v.state.Body)
			v.tiny = v.state.Def != defs.PlanetEngine || v.state.Built < 1 || !b.Moving() || a.camView().Pos.Dist(v.center) > 400*v.radius
		}
		return
	}
	if !a.iconsOn() {
		for i := range a.units {
			a.units[i].tiny = a.units[i].off
		}
		return
	}
	pos := a.camView().Pos
	h := float64(rl.GetScreenHeight())
	fovy := float64(a.camera3D().Fovy)
	sideBySide(len(a.units), func(from, to int) {
		for i := from; i < to; i++ {
			v := &a.units[i]
			v.tiny = v.off || v.icon == 1 && modelTooSmall(modelPx(v.radius, v.center.Dist(pos), h, fovy), v.iconPx)
		}
	})
}
