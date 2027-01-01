package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit animations (A4), pure part (no raylib). Client-only: they are driven
// by frame time, each unit's interpolated velocity and turn rate (position
// and heading deltas between snapshots), and its snapshot state (Building,
// shots it fired). The sim knows nothing about them.
//
// Every model part belongs to a group (modelPart.group). Each frame a unit
// gets an animPose: one rigid transform per group (unit frame -> unit
// frame, composed with its parent group) plus a few per-part effects
// (rotor spin, barrel recoil, nozzle pulse, muzzle flash). unitdraw.go
// applies the pose while filling the instanced buckets, so animation adds
// no draw calls.

// partGroup is a set of parts that move together.
type partGroup uint8

const (
	grpBody    partGroup = iota // hull, torso, fuselage: bobs, tilts, banks
	grpBase                     // tracks and wheels: stay on the ground while the body tilts
	grpLegL                     // left leg (-X): swings about the hip
	grpLegR                     // right leg (+X)
	grpTurret                   // yaws about its pivot (A2 aims it; see animInput.aimYaw)
	grpBarrel                   // the turret's guns (child of grpTurret): recoil when firing
	grpTurret2                  // a second turret (destroyer aft)
	grpBarrel2                  // its guns (child of grpTurret2)
	grpTurret3                  // and two more, with theirs (the orbital battleship's sides)
	grpBarrel3
	grpTurret4
	grpBarrel4
	grpRotor // each part spins about its own mesh Y axis
	grpLegRM // six-legged units: the right middle leg (the front ones are grpLegL and grpLegR)
	grpLegRB // right back
	grpLegLM // left middle
	grpLegLB // left back
	grpArm   // builder arms and cranes: swing or slide while building
	numGroups
)

// groupParent is each group's parent; a group moves with its parent.
// grpBody's own parent is the unit frame (itself, by convention).
var groupParent = [numGroups]partGroup{
	grpBody: grpBody, grpBase: grpBase, grpLegL: grpLegL, grpLegR: grpLegR,
	grpTurret: grpBody, grpBarrel: grpTurret, grpTurret2: grpBody, grpBarrel2: grpTurret2,
	grpTurret3: grpBody, grpBarrel3: grpTurret3, grpTurret4: grpBody, grpBarrel4: grpTurret4,
	grpRotor: grpBody, grpArm: grpBody,
	grpLegRM: grpLegRM, grpLegRB: grpLegRB, grpLegLM: grpLegLM, grpLegLB: grpLegLB,
}

// isBarrel reports whether parts of group g are guns.
func (g partGroup) isBarrel() bool {
	return g == grpBarrel || g == grpBarrel2 || g == grpBarrel3 || g == grpBarrel4
}

// numTurretIdx is how many turrets a model can have; unitAnim.aim[i] drives
// turretGroups[i] and the guns on it, barrelGroups[i].
const numTurretIdx = 4

var (
	turretGroups = [numTurretIdx]partGroup{grpTurret, grpTurret2, grpTurret3, grpTurret4}
	barrelGroups = [numTurretIdx]partGroup{grpBarrel, grpBarrel2, grpBarrel3, grpBarrel4}
)

// groupRig is how a model's group moves: about (or along) axis through
// pivot, in the unit frame of a radius-1 unit.
type groupRig struct {
	used    bool
	pivot   mathx.Vec3
	axis    mathx.Vec3 // unit length
	slide   bool       // arms: translate along axis instead of rotating
	restYaw float64    // turrets: heading of its guns at rest, radians (+ = right of forward)
	lo, hi  mathx.Vec3 // bounds of the group's parts
}

// rigOverride sets a group's pivot and axis explicitly (see modelRigs).
type rigOverride struct {
	group partGroup
	pivot mathx.Vec3
	axis  mathx.Vec3
	slide bool
}

// modelRigs holds the pivots that the defaults (defaultRig) get wrong:
// mostly where builder arms attach. Keyed by def ID like modelParts.
var modelRigs = map[protocol.DefID][]rigOverride{
	"commander":           {{group: grpArm, pivot: v(-0.78, 1.5, 0), axis: v(1, 0, 0)}},             // shoulder
	"fab_bot":             {{group: grpArm, pivot: v(0, 1.1, 0.1), axis: v(1, 0, 0)}},               // both shoulders
	"fab_bot_adv":         {{group: grpArm, pivot: v(0, 1.12, 0), axis: v(1, 0, 0)}},                // both shoulders
	"fab_bot_combat":      {{group: grpArm, pivot: v(0, 1.06, 0.1), axis: v(1, 0, 0)}},              // both shoulders
	"fab_bot_combat_adv":  {{group: grpArm, pivot: v(0, 1.06, -0.05), axis: v(1, 0, 0)}},            // both shoulders
	"fab_vehicle":         {{group: grpArm, pivot: v(0, 0.63, -0.3), axis: v(0, 1, 0)}},             // crane slews
	"fab_ship":            {{group: grpArm, pivot: v(0, 0.3, 0.2), axis: v(0, 1, 0)}},               // crane slews
	"bot_factory":         {{group: grpArm, pivot: v(0, 1.43, 0.1), axis: v(1, 0, 0)}},              // roof arms nod
	"bot_factory_adv":     {{group: grpArm, pivot: v(0, 1.33, 0.1), axis: v(0, 0, 1), slide: true}}, // crane runs along the halls
	"vehicle_factory":     {{group: grpArm, pivot: v(0, 1.0, 0.2), axis: v(1, 0, 0)}},               // roof arms nod
	"naval_factory":       {{group: grpArm, pivot: v(0, 0, 0.2), axis: v(0, 0, 1), slide: true}},    // gantry runs along the dock
	"fab_vehicle_adv":     {{group: grpArm, pivot: v(0, 0.63, -0.36), axis: v(0, 1, 0)}},            // crane slews
	"vehicle_factory_adv": {{group: grpArm, pivot: v(0, 0, 0.2), axis: v(0, 0, 1), slide: true}},    // bridge crane runs along the bay
	"fab_air_adv":         {{group: grpArm, pivot: v(0, 0.42, 0.36), axis: v(1, 0, 0)}},             // both shoulders
	"air_factory_adv":     {{group: grpArm, pivot: v(0, 0, 0.13), axis: v(0, 1, 0)}},                // arms ride the rail around the pad
	"fab_ship_adv":        {{group: grpArm, pivot: v(0, 0.3, 0.22), axis: v(0, 0, 1), slide: true}}, // gantry rides along both hulls
	"naval_factory_adv":   {{group: grpArm, pivot: v(0, 0, 0.24), axis: v(0, 0, 1), slide: true}},   // gantry runs along the dock
	// Guns that rest pointing well up tilt about their trunnions, low on them.
	"anti_orbital_turret": {{group: grpBarrel, pivot: v(0, 1.06, 0), axis: v(1, 0, 0)}},
	"titan_orbital":       {{group: grpTurret, pivot: v(0, 0.3, 0), axis: v(0, 1, 0)}, {group: grpBarrel, pivot: v(0, 0.3, 0), axis: v(1, 0, 0)}}, // under the drum, in the detailed model only
	"orbital_battleship": { // the detailed model's four houses
		{group: grpTurret, pivot: v(0, 0.57, 0.84), axis: v(0, 1, 0)}, {group: grpBarrel, pivot: v(0, 0.66, 0.84), axis: v(1, 0, 0)},
		{group: grpTurret2, pivot: v(0, 0.57, 0.5), axis: v(0, 1, 0)}, {group: grpBarrel2, pivot: v(0, 0.66, 0.5), axis: v(1, 0, 0)},
		{group: grpTurret3, pivot: v(0.31, 0.59, -0.02), axis: v(0, 1, 0)}, {group: grpBarrel3, pivot: v(0.31, 0.68, -0.02), axis: v(1, 0, 0)},
		{group: grpTurret4, pivot: v(-0.31, 0.59, -0.02), axis: v(0, 1, 0)}, {group: grpBarrel4, pivot: v(-0.31, 0.68, -0.02), axis: v(1, 0, 0)},
	},
	"bot_burner":      {{group: grpLegRB, pivot: v(0.24, 0.74, -0.86), axis: v(1, 0, 0)}, {group: grpLegLB, pivot: v(-0.24, 0.74, -0.86), axis: v(1, 0, 0)}}, // its second bot
	"orbital_fighter": {{group: grpBarrel, pivot: v(0, 0.32, 0.42), axis: v(1, 0, 0)}},
	"fighter":         {{group: grpBarrel, pivot: v(0, 0.48, 0.28), axis: v(1, 0, 0)}},
	"missile_tower":   {{group: grpBarrel, pivot: v(0, 1.02, 0), axis: v(1, 0, 0)}},
	"unit_cannon":     {{group: grpBarrel, pivot: v(0, 0.96, 0), axis: v(1, 0, 0)}, {group: grpTurret, pivot: v(0, 0.38, 0), axis: v(0, 1, 0)}},
}

// defaultRig derives a group's pivot and axis from its bounds: legs swing
// about the hip (top middle) on X; turrets yaw about their vertical middle
// line; arms swing on X about their bottom back; the body pivots at the
// middle of the model (planes bank about their center).
func defaultRig(g partGroup, lo, hi, modelLo, modelHi mathx.Vec3) groupRig {
	mid := lo.Add(hi).Scale(0.5)
	r := groupRig{used: true, lo: lo, hi: hi, axis: mathx.V3(1, 0, 0)}
	switch g {
	case grpLegL, grpLegR:
		r.pivot = mathx.V3(mid.X, hi.Y, mid.Z)
	case grpTurret, grpTurret2, grpTurret3, grpTurret4, grpRotor:
		r.pivot = mathx.V3(mid.X, lo.Y, mid.Z)
		r.axis = mathx.V3(0, 1, 0)
	case grpBarrel, grpBarrel2, grpBarrel3, grpBarrel4:
		r.pivot = mathx.V3(mid.X, mid.Y, lo.Z)
	case grpArm:
		r.pivot = mathx.V3(mid.X, lo.Y, lo.Z)
	case grpBody:
		mm := modelLo.Add(modelHi).Scale(0.5)
		r.pivot = mathx.V3(0, mm.Y, mm.Z)
	default:
		r.pivot = mid
	}
	return r
}

// compileRig fills m.rig from its parts and the def's overrides.
func compileRig(m *model, overrides []rigOverride) {
	var lo, hi [numGroups]mathx.Vec3
	var used [numGroups]bool
	for i, p := range m.parts {
		plo, phi := partBounds(p.mesh, m.local[i])
		g := p.group
		if !used[g] {
			lo[g], hi[g], used[g] = plo, phi, true
			continue
		}
		lo[g] = mathx.V3(math.Min(lo[g].X, plo.X), math.Min(lo[g].Y, plo.Y), math.Min(lo[g].Z, plo.Z))
		hi[g] = mathx.V3(math.Max(hi[g].X, phi.X), math.Max(hi[g].Y, phi.Y), math.Max(hi[g].Z, phi.Z))
	}
	for g := range numGroups {
		if used[g] {
			m.rig[g] = defaultRig(g, lo[g], hi[g], m.lo, m.hi)
		}
	}
	m.rig[grpBody].used = true // the body transform is the parent of most groups, even if empty
	for _, o := range overrides {
		r := &m.rig[o.group]
		if !r.used { // only the detailed model has these parts
			r.used, r.lo, r.hi = true, o.pivot, o.pivot
		}
		r.pivot, r.axis, r.slide = o.pivot, o.axis.Norm(), o.slide
	}
	// A turret's guns look ahead at rest, or astern: whichever way they reach.
	for i := range turretGroups {
		if g, b := &m.rig[turretGroups[i]], &m.rig[barrelGroups[i]]; b.used && (b.lo.Z+b.hi.Z)/2 < g.pivot.Z {
			g.restYaw = math.Pi
		}
	}
}

// ---------------------------------------------------------------- motion kinds

// motionKind picks which body animation a unit gets.
type motionKind uint8

const (
	motionNone    motionKind = iota // structures, orbital units
	motionWalker                    // land units with legs
	motionSpider                    // the same with six of them (spider.go)
	motionVehicle                   // land units without legs
	motionHover                     // the same on a cushion of air
	motionNaval                     // ships
	motionAir                       // aircraft
)

// motionOf is the body animation for a def with model m.
func motionOf(info protocol.DefInfo, m *model) motionKind {
	if info.Kind == protocol.DefStructure {
		return motionNone
	}
	switch info.Layer {
	case protocol.LayerAir:
		return motionAir
	case protocol.LayerNaval:
		return motionNaval
	case protocol.LayerLand:
		if sixLegged[info.ID] {
			return motionSpider
		}
		if m.rig[grpLegL].used || m.rig[grpLegR].used {
			return motionWalker
		}
		if info.Hovers {
			return motionHover
		}
		return motionVehicle
	}
	return motionNone
}

// ---------------------------------------------------------------- tuning

const (
	legMaxAngle    = 32 * math.Pi / 180 // leg swing amplitude at full speed
	legFullSpeed   = 1.5                // radii/s at which legs reach full swing
	strideRadii    = 3.0                // ground covered per walk cycle, in radii
	maxWalkHz      = 3.5                // walk cycles per second, at most
	walkBob        = 0.04               // body bob of a walker at full swing, radii
	vehicleBob     = 0.012              // a vehicle's bounce at speed, radii
	accelTiltGain  = 0.012              // vehicle pitch per radii/s² of acceleration, radians
	maxAccelTilt   = 5 * math.Pi / 180  // vehicle pitch at most
	bankGain       = 0.55               // aircraft roll per rad/s of turn
	maxBank        = 35 * math.Pi / 180 // aircraft roll at most
	climbPitchGain = 0.7                // aircraft nose up, as a share of the angle they climb at
	maxClimbPitch  = 32 * math.Pi / 180 // ... at most
	maxDivePitch   = 12 * math.Pi / 180 // ... and down at most
	climbTau       = 0.18               // smoothing of it, seconds
	hoverBobAmp    = 0.08               // rotorcraft hover bob, radii
	hoverBobHz     = 0.6                // its frequency
	navalRoll      = 2.5 * math.Pi / 180
	navalPitch     = 1.2 * math.Pi / 180
	navalRockHz    = 0.22 // of a ship of radius 8: larger ones roll slower and less
	navalHeel      = 0.16 // radians a ship leans out of a turn of 1 rad/s ...
	maxHeel        = 6 * math.Pi / 180
	rotorHz        = 2.2 // air rotor revolutions per second
	extractorHz    = 0.25
	armSwing       = 20 * math.Pi / 180 // builder arm swing amplitude
	armSlew        = 28 * math.Pi / 180 // crane slew amplitude (arms on a vertical axis)
	armSlide       = 0.28               // gantry slide amplitude, radii
	armHz          = 0.7
	pulseAmp       = 0.35 // nozzle scale gain while building
	pulseHz        = 2.5
	recoilTime     = 0.25 // seconds a barrel takes to return after a shot
	recoilLen      = 0.22 // how far a barrel kicks back, fraction of its length
	flashTime      = 0.08 // seconds the muzzle flash shows
	flashSize      = 2.6  // muzzle flash radius, in barrel radii
	longAgo        = 1e6  // "seconds since last shot" for units that never fired
	speedTau       = 0.15 // smoothing time constants, seconds
	accelTau       = 0.3
	turnTau        = 0.35
	workTau        = 0.3
	maxAnimSpeedRS = 40 // radii/s: faster than this is a teleport or transfer, not motion
)

// ---------------------------------------------------------------- pure math

// unitPhase is a per-unit offset in [0, 1) so units don't move in lockstep:
// a multiplicative hash of the ID.
func unitPhase(id protocol.EntityID) float64 {
	h := uint32(id) * 2654435761 // Knuth's golden-ratio hash
	h ^= h >> 15
	h *= 0x2c1b3c6d
	h ^= h >> 12
	return float64(h) / (1 << 32)
}

// walkCycles is how many walk cycles a unit of radius r moving at speed
// (world units/s) completes in dt seconds.
func walkCycles(speed, r, dt float64) float64 {
	if r <= 0 {
		return 0
	}
	return math.Min(speed/(strideRadii*r), maxWalkHz) * dt
}

// speedFrac is how far a walker of radius r at speed is toward full swing (0..1).
func speedFrac(speed, r float64) float64 {
	if r <= 0 {
		return 0
	}
	return mathx.Clamp(speed/r/legFullSpeed, 0, 1)
}

// legAngle is the left leg's swing (radians, + = foot forward) at walk
// phase walk (cycles) for a unit of radius r at speed; the right leg swings
// opposite. Zero when standing still.
func legAngle(speed, r, walk float64) float64 {
	return legMaxAngle * speedFrac(speed, r) * math.Sin(2*math.Pi*walk)
}

// walkBobAt is a walker's body lift (radii): two bounces per cycle, one per step.
func walkBobAt(speed, r, walk float64) float64 {
	return walkBob * speedFrac(speed, r) * (1 - math.Cos(4*math.Pi*walk)) / 2
}

// bankAngle is an aircraft's roll (radians) for a turn rate (rad/s, + = turning
// right): it leans into the turn, so a right turn gives a negative roll about
// forward (right wing down).
func bankAngle(turn float64) float64 {
	return -mathx.Clamp(bankGain*turn, -maxBank, maxBank)
}

// climbPitch is how far up an aircraft's nose points (radians) while it rises at
// climb and flies at speed, both in world units/s.
func climbPitch(climb, speed float64) float64 {
	return mathx.Clamp(climbPitchGain*math.Atan2(climb, math.Abs(speed)), -maxDivePitch, maxClimbPitch)
}

// accelTilt is a vehicle's pitch (radians about +X, + = nose down) for an
// acceleration (world units/s²) at radius r: the nose lifts when speeding
// up and dips when braking.
func accelTilt(accel, r float64) float64 {
	if r <= 0 {
		return 0
	}
	return -mathx.Clamp(accelTiltGain*accel/r, -maxAccelTilt, maxAccelTilt)
}

// wave is sin(2π(clock·hz + phase)).
func wave(clock, hz, phase float64) float64 {
	return math.Sin(2 * math.Pi * (clock*hz + phase))
}

// recoilAt is how far barrels are pulled back (fraction of their length)
// since seconds after a shot.
func recoilAt(since float64) float64 {
	if since < 0 || since >= recoilTime {
		return 0
	}
	f := 1 - since/recoilTime
	return recoilLen * f * f
}

// flashAt is the muzzle flash scale (0..1) since seconds after a shot.
func flashAt(since float64) float64 {
	if since < 0 || since >= flashTime {
		return 0
	}
	return 1 - since/flashTime
}

// turnRate is the signed heading change from f0 to f1 about up, in
// radians (+ = turned right, toward up × f0), divided by dt.
func turnRate(f0, f1, up mathx.Vec3, dt float64) float64 {
	if dt <= 0 || f0.LenSq() < 1e-12 || f1.LenSq() < 1e-12 {
		return 0
	}
	a, b := f0.Norm(), f1.Norm()
	right := up.Cross(a)
	if right.LenSq() < 1e-12 {
		return 0
	}
	return math.Atan2(right.Norm().Dot(b), a.Dot(b)) / dt
}

// smooth moves cur toward target with time constant tau over dt.
func smooth(cur, target, dt, tau float64) float64 {
	if dt <= 0 {
		return cur
	}
	return cur + (target-cur)*(1-math.Exp(-dt/tau))
}

// ---------------------------------------------------------------- poses

// animInput is everything a pose depends on, for one unit this frame.
type animInput struct {
	motion motionKind
	radius float64 // world units per model unit
	clock  float64 // seconds of animation time
	phase  float64 // unitPhase
	speed  float64 // world units/s, smoothed
	accel  float64 // world units/s², smoothed
	turn   float64 // rad/s, + = right, smoothed
	nose   float64 // aircraft: how far up the nose points, radians
	walk   float64 // walk cycle phase, cycles
	work   float64 // 0..1: building (fades in and out)
	fired  float64 // seconds since its last shot (longAgo if none)
	rear   float64 // six-legged units: front legs up for a stomp, 0..1
	rolled [2]float64
	spin   float64 // a Worldbreaker: how far its rings have turned, radians (planetbreak.go)
	drop   float64 // and how far its bomb has fallen, model units
	quiet  bool    // a building whose machinery stands still (Settings > Animation)
	ride   *rider  // vehicles: how they ride on their springs; nil = as they stand
	legs   *walker // where its feet are; nil = it walks as the primitives do

	// A2 hook: turret aim. When aiming is set, aimYaw[i] is the heading
	// (radians, relative to the hull's forward, + = right) that turret i
	// (turretGroups) points its guns at; pose turns each turret
	// from its rest heading to it. A4 never sets it, so turrets rest. Without
	// turrets aimYaw[0] turns the upper body.
	aiming   bool
	aimYaw   [numTurretIdx]float64
	raised   float64               // elevation of the guns at rest
	steady   float64               // 0..1: how far they make up for the roll and pitch of the body under them
	aimPitch [numTurretIdx]float64 // barrel elevation of turret i, radians (+ = up), applied when aiming
}

// animPose is a unit's per-group transforms (unit frame -> unit frame) and
// per-part effects for one frame.
type animPose struct {
	group  [numGroups]affine
	spin   affine  // applied in mesh space to grpRotor parts
	recoil affine  // applied in mesh space to barrels (they lie along mesh Y)
	pulse  affine  // applied in mesh space to build nozzles (colBuild)
	flash  float64 // muzzle flash scale at barrel tips, 0 = none
	kick   bool    // recoil is not the identity
	puls   bool    // pulse is not the identity

	// For the detailed models (lookunits.go), which have parts the
	// primitives lack: knees, separate rotors and track links.
	walk, swing, spinA float64    // walk phase in cycles, leg swing 0..1, rotor angle in radians
	fired              bool       // a shot left this frame
	rolled             [2]float64 // ground that went by under the right and the left side, radii
	landed             uint8      // which feet came down this frame, one bit each
	stands             bool       // stance is set: feet that stay where they are
	stance             stance
	bends              bool         // legs is set
	legs               [4][3]affine // two-legged units: thigh, shin and foot of the right and the left leg, and of a second pair
	bots               [2]affine    // what stands on each pair, when there are two (walker.carry)
	rear               float64      // six-legged units: front legs up for a stomp, 0..1
}

var identity = affine{X: mathx.V3(1, 0, 0), Y: mathx.V3(0, 1, 0), Z: mathx.V3(0, 0, 1)}

// rotateAbout is the rotation by angle (radians, right-handed) about axis
// (unit length) through pivot.
func rotateAbout(pivot, axis mathx.Vec3, angle float64) affine {
	c, s := math.Cos(angle), math.Sin(angle)
	rot := func(v mathx.Vec3) mathx.Vec3 { // Rodrigues
		return v.Scale(c).Add(axis.Cross(v).Scale(s)).Add(axis.Scale(axis.Dot(v) * (1 - c)))
	}
	r := affine{X: rot(mathx.V3(1, 0, 0)), Y: rot(mathx.V3(0, 1, 0)), Z: rot(mathx.V3(0, 0, 1))}
	r.T = pivot.Sub(r.applyDir(pivot))
	return r
}

// translate is the translation by t.
func translate(t mathx.Vec3) affine {
	a := identity
	a.T = t
	return a
}

// wrapAngle maps a to (-π, π].
func wrapAngle(a float64) float64 {
	a = math.Mod(a+math.Pi, 2*math.Pi)
	if a <= 0 {
		a += 2 * math.Pi
	}
	return a - math.Pi
}

// computePose fills out with m's pose for in.
func computePose(m *model, in animInput, out *animPose) {
	for g := range out.group {
		out.group[g] = identity
	}
	r := in.radius
	if r <= 0 {
		r = 1
	}
	out.walk, out.swing, out.spinA, out.fired = in.walk, speedFrac(in.speed, r), 0, in.fired == 0
	out.rolled, out.stands, out.bends, out.rear, out.landed = in.rolled, in.legs != nil, false, in.rear, 0
	if in.legs != nil {
		out.stance, out.landed = in.legs.now, in.legs.landed
	}
	body := identity
	bp := m.rig[grpBody].pivot
	switch in.motion {
	case motionWalker:
		if in.legs != nil && in.legs.walks != nil {
			body = in.legs.body
			in.legs.allLegsOn(&out.legs)
			out.bots = in.legs.bots
			out.bends = true
			break
		}
		body = translate(mathx.V3(0, walkBobAt(in.speed, r, in.walk), 0))
		a := legAngle(in.speed, r, in.walk)
		// rotateAbout X: + turns +Y toward +Z, so a positive angle swings
		// the foot (below the hip) backward; legAngle's + is foot forward.
		if g := &m.rig[grpLegL]; g.used {
			out.group[grpLegL] = rotateAbout(g.pivot, g.axis, -a)
		}
		if g := &m.rig[grpLegR]; g.used {
			out.group[grpLegR] = rotateAbout(g.pivot, g.axis, a)
		}
		if g := &m.rig[grpLegLB]; g.used { // a second pair, half a step off
			out.group[grpLegLB] = rotateAbout(g.pivot, g.axis, a)
			g = &m.rig[grpLegRB]
			out.group[grpLegRB] = rotateAbout(g.pivot, g.axis, -a)
		}
	case motionSpider:
		body = spiderBody(&in, bp)
		if in.legs != nil {
			for i, g := range spiderGroups {
				out.group[g] = translate(in.legs.now.feet[i].at.Sub(spiderStride.home[i]))
			}
		}
	case motionVehicle:
		if in.ride != nil {
			ground := mathx.V3(0, 0, (m.lo.Z+m.hi.Z)/2)
			body = rotateAbout(ground, mathx.V3(1, 0, 0), in.ride.pitch).then(rotateAbout(ground, mathx.V3(0, 0, 1), in.ride.roll))
			break
		}
		lift := vehicleBob * speedFrac(in.speed, r) * (1 + wave(in.walk, 2, 0)) / 2
		ground := mathx.V3(0, 0, (m.lo.Z+m.hi.Z)/2)
		body = translate(mathx.V3(0, lift, 0)).then(rotateAbout(ground, mathx.V3(1, 0, 0), accelTilt(in.accel, r)))
	case motionHover:
		body = translate(mathx.V3(0, hoverSwell*wave(in.clock, 0.45, in.phase), 0))
		if in.ride != nil {
			body = body.then(rotateAbout(bp, mathx.V3(1, 0, 0), in.ride.pitch)).then(rotateAbout(bp, mathx.V3(0, 0, 1), in.ride.roll))
		}
	case motionNaval:
		size := mathx.Clamp(math.Sqrt(8/r), 0.6, 1.3)
		roll := navalRoll*size*wave(in.clock, navalRockHz*size, in.phase) + mathx.Clamp(navalHeel*in.turn, -maxHeel, maxHeel)
		pitch := navalPitch*size*wave(in.clock, navalRockHz*size*1.37, in.phase+0.3) + accelTilt(in.accel, r)
		water := mathx.V3(0, 0, (m.lo.Z+m.hi.Z)/2)
		body = rotateAbout(water, mathx.V3(0, 0, 1), roll).then(rotateAbout(water, mathx.V3(1, 0, 0), pitch))
	case motionAir:
		body = rotateAbout(bp, mathx.V3(1, 0, 0), -in.nose).then(rotateAbout(bp, mathx.V3(0, 0, 1), bankAngle(in.turn)))
		if m.rig[grpRotor].used { // rotorcraft hover
			body = translate(mathx.V3(0, hoverBobAmp*wave(in.clock, hoverBobHz, in.phase), 0)).then(body)
		}
	}
	if in.aiming && in.steady > 0 {
		in.level(m, body)
	}
	if in.aiming && m.twists() && in.aimYaw[0] != 0 {
		body = body.then(rotateAbout(bp, mathx.V3(0, 1, 0), in.aimYaw[0]))
	}
	out.group[grpBody] = body

	// Turrets: rest unless aimed (A2).
	for i, t := range turretGroups {
		g := &m.rig[t]
		yaw := 0.0
		if g.used && in.aiming {
			yaw = wrapAngle(in.aimYaw[i] - g.restYaw)
		}
		local := identity
		if yaw != 0 {
			// Heading + = right = from +Z toward +X: a right-handed
			// rotation about +Y.
			local = rotateAbout(g.pivot, g.axis, yaw)
		}
		out.group[t] = body.then(local)
	}
	// Barrels: elevate about the turret's horizontal axis (A2).
	for i, t := range barrelGroups {
		out.group[t] = out.group[turretGroups[i]]
		if !in.aiming {
			continue
		}
		g, b := &m.rig[turretGroups[i]], &m.rig[t]
		if !b.used || in.aimPitch[i] == 0 {
			continue
		}
		// The barrels' right-hand side at rest; a positive rotation about it
		// dips their muzzles, so elevation turns the other way.
		axis := mathx.V3(math.Cos(g.restYaw), 0, -math.Sin(g.restYaw))
		pivot := mathx.V3(g.pivot.X, b.pivot.Y, g.pivot.Z)
		if !g.used || in.raised == 0 { // about where they leave the house, or the arm
			pivot.Z = b.lo.Z
			if g.restYaw != 0 {
				pivot.Z = b.hi.Z
			}
		}
		out.group[t] = out.group[t].then(rotateAbout(pivot, axis, -in.aimPitch[i]))
	}
	out.group[grpRotor] = body

	// Arms: swing or slide while building.
	arm := identity
	if g := &m.rig[grpArm]; g.used && in.work > 0 {
		w := in.work * wave(in.clock, armHz, in.phase)
		switch {
		case g.slide:
			arm = translate(g.axis.Scale(armSlide * w))
		case math.Abs(g.axis.Y) > 0.9:
			arm = rotateAbout(g.pivot, g.axis, armSlew*w)
		default:
			arm = rotateAbout(g.pivot, g.axis, armSwing*w)
		}
	}
	if in.drop > 0 {
		arm = translate(mathx.V3(0, -in.drop, 0))
	}
	out.group[grpArm] = body.then(arm)

	// Per-part effects.
	out.spin = identity
	if m.rig[grpRotor].used {
		hz := rotorHz
		if in.motion == motionHover {
			hz = hoverFanHz
		} else if in.motion != motionAir { // machinery, a radar on a ship or a vehicle
			hz = extractorHz
			if in.quiet {
				hz = 0
			}
		}
		out.spinA = 2 * math.Pi * math.Mod(in.clock*hz+in.phase, 1)
		if in.spin != 0 {
			out.spinA = in.spin
		}
		out.spin = rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), out.spinA)
	}
	out.recoil, out.kick = identity, false
	if k := recoilAt(in.fired); k > 0 {
		out.recoil, out.kick = translate(mathx.V3(0, -k, 0)), true
	}
	out.flash = flashAt(in.fired)
	out.pulse, out.puls = identity, false
	if in.work > 0 {
		s := 1 + pulseAmp*in.work*(0.5+0.5*wave(in.clock, pulseHz, in.phase))
		out.pulse, out.puls = scaleAffine(s, s, s, mathx.Vec3{}), true
	}
}

// ---------------------------------------------------------------- per-unit state

// unitAnim is one unit's smoothed animation state, kept across frames.
type unitAnim struct {
	id    protocol.EntityID
	speed float64
	accel float64
	turn  float64
	nose  float64 // aircraft: climbPitch
	walk  float64
	work  float64
	fired float64
	rear  float64 // six-legged units: how far the front legs are up for a stomp, 0..1
	ride  rider   // vehicles (ride.go)
	legs  *walker // units on legs, once they were seen (walker.go)
	spin  float64 // animInput.spin
	fall  float64 // a Worldbreaker: seconds since its bomb went down
	hint  int32   // the cell it was in: speeds up looking for the ground

	// Turret aim (A2): each turret's heading and barrel elevation as
	// offsets from rest, and seconds since the unit last had a visible
	// weapon target (aimHold or more: easing back to rest).
	aim    [numTurretIdx]turretAim
	steady float64 // animInput.steady
	lost   float64
}

// animState is the client's animation memory: per-unit state sorted by ID
// (merge-joined with the frame's units, so no maps), the animation clock,
// and shooters seen in the last snapshot.
type animState struct {
	clock    float64
	units    []unitAnim
	next     []unitAnim          // double buffer for units
	shooters []protocol.EntityID // sorted; consumed by the next update
	poses    []animPose          // one for each view

	// What the units stand on, set before each update: the ground of a body (nil:
	// a smooth ball) and the camera, which decides how closely to look.
	ground func(protocol.BodyID) surfaceNearFunc
	// Of the body looked at last: surface is its ground, for this frame.
	under   protocol.BodyID
	surface surfaceNearFunc
	hint    int32
	cam     mathx.Vec3
	fine    float64 // effectLevels.finePx
}

// reset forgets every unit (a restart).
func (s *animState) reset() {
	s.units, s.next, s.shooters = s.units[:0], s.next[:0], s.shooters[:0]
}

// shotReach is how far (world units) a new projectile can be from its
// shooter's previous position: the longest guns' muzzles are 42 from the
// middle of their unit (the vehicle titan's), and a shot flies up to 20 more in
// its first tick.
const shotReach = 62.0

// findShooters appends to out the units in prev that fired the projectiles new
// in curr, and returns out sorted. Where a projectile doesn't name its shooter
// it is a guess: the sim spawns it at the shooter's
// position and then moves it one tick, so the nearest same-owner unit of its
// kind on the same body within shotReach of it is the shooter. Hitscan weapons
// leave no projectile and are not detected. Pure.
func findShooters(prev, curr protocol.Snapshot, out []protocol.EntityID) []protocol.EntityID {
	j := 0
	for _, p := range curr.Projectiles {
		for j < len(prev.Projectiles) && prev.Projectiles[j].ID < p.ID {
			j++
		}
		if j < len(prev.Projectiles) && prev.Projectiles[j].ID == p.ID {
			continue // already in flight
		}
		if p.Second {
			continue // not the gun the model moves
		}
		if p.Shooter != 0 {
			out = append(out, p.Shooter)
			continue
		}
		best, bestD := protocol.EntityID(0), shotReach*shotReach
		for k := range prev.Units {
			u := &prev.Units[k]
			if u.Owner != p.Owner || u.Body != p.Body || p.From != "" && u.Def != p.From {
				continue
			}
			if d := u.Pos.Sub(p.Pos).LenSq(); d < bestD {
				best, bestD = u.ID, d
			}
		}
		if best != 0 {
			out = append(out, best)
		}
	}
	sortIDs(out)
	return out
}

// sortIDs sorts a short ID list in place (insertion sort: a tick fires few shots).
func sortIDs(ids []protocol.EntityID) {
	for i := 1; i < len(ids); i++ {
		for k := i; k > 0 && ids[k] < ids[k-1]; k-- {
			ids[k], ids[k-1] = ids[k-1], ids[k]
		}
	}
}

// maxAnimStep caps one frame's animation time step (seconds), so a stall
// (window drag, breakpoint, slow frame) can't jump walk phases or smoothing.
const maxAnimStep = 0.1

// animStep is the animation time step for a frame of frame seconds: 0 while
// paused (a paused game is a still picture), else clamped to [0, maxAnimStep].
func animStep(frame float64, paused bool) float64 {
	if paused {
		return 0
	}
	return mathx.Clamp(frame, 0, maxAnimStep)
}

// update advances the clock by dt and every view's animation state, then
// fills each view's pose. views must be sorted by unit ID (snapshot order).
func (s *animState) update(views []unitView, dt float64) {
	s.clock += dt
	s.next = s.next[:0]
	if len(s.poses) < len(views) {
		s.poses = make([]animPose, len(views)+len(views)/4)
	}
	still := effects.stillPx()
	s.fine = effects.finePx()
	s.next = slices.Grow(s.next, len(views))[:len(views)]
	if len(views) < crowdMin {
		s.under, s.surface = 0, nil
		s.updateSome(s, views, still, dt, 0, len(views))
	} else {
		sideBySide(len(views), func(from, to int) {
			part := &animState{ground: s.ground, cam: s.cam, fine: s.fine} // what touchDown remembers is its own
			s.updateSome(part, views, still, dt, from, to)
		})
	}
	s.units, s.next = s.next, s.units
	s.shooters = s.shooters[:0]
}

// updateSome is update for views[from:to]. at is what touchDown looks for the ground with.
func (s *animState) updateSome(at *animState, views []unitView, still, dt float64, from, to int) {
	if from == to {
		return
	}
	id := views[from].state.ID
	j, _ := slices.BinarySearchFunc(s.units, id, func(a unitAnim, id protocol.EntityID) int { return cmp.Compare(a.id, id) })
	k, _ := slices.BinarySearch(s.shooters, id)
	for i := from; i < to; i++ {
		v := &views[i]
		id := v.state.ID
		for j < len(s.units) && s.units[j].id < id {
			j++
		}
		a := &s.next[i]
		if j < len(s.units) && s.units[j].id == id {
			*a = s.units[j]
		} else {
			*a = unitAnim{id: id, fired: longAgo, lost: longAgo, hint: -1}
		}
		for k < len(s.shooters) && s.shooters[k] < id {
			k++
		}
		if k < len(s.shooters) && s.shooters[k] == id {
			a.fired = 0
		} else {
			a.fired += dt
		}
		a.step(v, dt)
		px := modelPx(v.radius, v.center.Dist(s.cam), 800, 45)
		v.still = px < still
		at.touchDown(a, v, px, dt)
		a.stepAim(v, views, dt)
		v.pose = &s.poses[i]
		v.animate(a, s.clock)
	}
}

// step advances a's smoothed state by dt from v's motion this frame.
func (a *unitAnim) step(v *unitView, dt float64) {
	r := max(v.info.Radius, 1)
	speed := v.speed
	if speed > maxAnimSpeedRS*r {
		speed = 0
	}
	old := a.speed
	a.speed = smooth(a.speed, speed, dt, speedTau)
	if dt > 0 {
		a.accel = smooth(a.accel, (a.speed-old)/dt, dt, accelTau)
	}
	a.turn = smooth(a.turn, v.turn, dt, turnTau)
	if v.info.Layer == protocol.LayerAir {
		a.nose = smooth(a.nose, climbPitch(v.climb, speed), dt, climbTau)
	}
	if v.info.Breaks > 0 {
		a.stepBreaker(v, dt)
	}
	step := walkCycles(a.speed, r, dt)
	if sixLegged[v.state.Def] {
		a.stepRear(v, dt)
	}
	if v.backward {
		step = -step
	}
	a.walk = math.Mod(a.walk+step+1, 1)
	work := 0.0
	if v.state.Building != 0 {
		work = 1
	}
	a.work = smooth(a.work, work, dt, workTau)
	if a.work < 1e-3 {
		a.work = 0
	}
}

// animate decides whether v moves this frame and, if so, computes its pose.
// Units under construction and idle structures stay still (and cost nothing), and
// so do those that nobody sees.
func (v *unitView) animate(from *unitAnim, clock float64) {
	v.animated = false
	if v.state.Built < 1 || v.model == nil || v.off || v.tiny || v.still {
		return
	}
	a := *from // what follows is for this picture only
	m := v.model
	motion, speed := motionOf(v.info, m), a.speed
	quiet := v.info.Kind == protocol.DefStructure && !effects.on(effMachines) && a.fall == 0
	if quiet {
		a.work = 0
	}
	aiming := a.aim != [numTurretIdx]turretAim{}
	if motion == motionNone && a.work == 0 && (quiet || !m.rig[grpRotor].used) && a.fired >= recoilTime && !aiming {
		return
	}
	in := animInput{
		motion: motion, radius: max(v.info.Radius, 1), clock: clock, phase: unitPhase(v.state.ID),
		speed: speed, accel: a.accel, turn: a.turn, nose: a.nose, walk: a.walk, work: a.work, fired: a.fired, rear: a.rear,
		aiming: aiming, raised: raisedRest(v.state.Def), steady: a.steady, rolled: a.ride.rolled, quiet: quiet,
		spin: a.spin, drop: bombDrop(a.fall),
	}
	if a.ride.on {
		in.ride = &a.ride
	}
	if a.legs != nil && a.legs.on {
		in.legs = a.legs
	}
	for i, t := range turretGroups {
		in.aimYaw[i] = m.rig[t].restYaw + a.aim[i].yaw
		in.aimPitch[i] = a.aim[i].pitch
	}
	computePose(m, in, v.pose)
	v.animated = true
}

// ---------------------------------------------------------------- turret aim (A2)

// Turrets (turretGroups) turn the way the unit's gun points (UnitState.Aim) while
// the hull keeps following Forward, and their barrels elevate the same way.
const (
	turretRate     = 3.0  // how fast a turret goes back to rest, rad/s
	pitchRate      = 1.5  // and its barrels
	followRate     = 12.0 // how fast both follow the sim's aim at most, which has a pace of its own (sim.TurretRate)
	aimHold        = 1.0  // seconds a turret holds its aim after losing its target (or it went into fog: WeaponTarget reads 0)
	aimRestTau     = 0.2  // easing back to rest: time constant (from 90° it settles in about 1 s)
	aimRestMinRate = 0.4  // ... and its slowest speed, rad/s, so it arrives
	steadyTau      = 0.05 // how fast the guns begin and cease to make up for a body that rolls
	maxHullTurn    = 10.0 // rad/s: a faster heading change is a jump, not a turn to compensate
)

// mountArc is how far a def's turrets can turn from rest to either side,
// radians, where their guns are too long to pass the ship's bridge; the others
// turn all the way round.
var mountArc = map[protocol.DefID]float64{"battleship": 105 * math.Pi / 180}

// turretAim is a turret's heading (+ = right) and barrel elevation (+ = up),
// in radians, as offsets from its rest pose. Zero = at rest.
type turretAim struct{ yaw, pitch float64 }

// aimAt is the heading and elevation (radians) from pivot (a point in the
// unit frame) to target (world space), seen in the unit frame that frame
// maps to world space: heading + = right of forward, elevation + = up. Pure.
func aimAt(frame affine, pivot, target mathx.Vec3) (yaw, pitch float64) {
	d := target.Sub(frame.apply(pivot))
	x, y, z := d.Dot(frame.X.Norm()), d.Dot(frame.Y.Norm()), d.Dot(frame.Z.Norm())
	return math.Atan2(x, z), math.Atan2(y, math.Hypot(x, z))
}

// slewAngle moves cur toward want by at most maxStep radians. free turrets
// take the short way round (through ±π); others stay within (-π, π] of
// rest and never cross the point opposite it (the destroyer's aft mount
// does not swing through the bridge). Pure.
func slewAngle(cur, want, maxStep float64, free bool) float64 {
	diff := want - cur
	if free {
		diff = wrapAngle(diff)
	}
	diff = mathx.Clamp(diff, -maxStep, maxStep)
	if free {
		return wrapAngle(cur + diff)
	}
	return cur + diff
}

// easeToRest moves an offset from rest back toward 0 (back the way it came):
// exponentially (time constant aimRestTau), but no faster than maxStep and,
// so it arrives, no slower than aimRestMinRate. Pure.
func easeToRest(cur, dt, maxStep float64) float64 {
	mag := math.Abs(cur)
	step := mathx.Clamp(mag*(1-math.Exp(-dt/aimRestTau)), aimRestMinRate*dt, maxStep)
	if step >= mag {
		return 0
	}
	return math.Copysign(mag-step, cur)
}

// stepTurret advances one turret's aim by dt. has says whether the target
// is visible, with want the aim toward it (offsets from rest); lost is the
// seconds since it was last visible. hullTurn (rad/s, + = right) is how fast
// the hull is turning: a tracking or holding turret counter-turns so it
// keeps its heading in the world. Pure.
func stepTurret(cur, want turretAim, has bool, lost, hullTurn, dt float64, free bool) turretAim {
	if dt <= 0 {
		return cur
	}
	if !has && lost >= aimHold {
		return turretAim{
			yaw:   easeToRest(cur.yaw, dt, turretRate*dt),
			pitch: easeToRest(cur.pitch, dt, pitchRate*dt),
		}
	}
	cur.yaw -= mathx.Clamp(hullTurn, -maxHullTurn, maxHullTurn) * dt
	cur.yaw = wrapAngle(cur.yaw)
	if !has {
		return cur // holding the last aim
	}
	return turretAim{
		yaw:   slewAngle(cur.yaw, wrapAngle(want.yaw), followRate*dt, free),
		pitch: slewAngle(cur.pitch, want.pitch, followRate*dt, false),
	}
}

// findView is the index in views (sorted by ID) of unit id, or -1.
func findView(views []unitView, id protocol.EntityID) int {
	lo, hi := 0, len(views)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if views[mid].state.ID < id {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(views) && views[lo].state.ID == id {
		return lo
	}
	return -1
}

// stepAim advances a's turret aim by dt: along v's Aim, or without one toward
// its WeaponTarget if that is among views (sorted by ID), otherwise holding, then
// easing back to rest. One without a turret turns its body the same way.
func (a *unitAnim) stepAim(v *unitView, views []unitView, dt float64) {
	m := v.model
	if m == nil || !m.rig[grpTurret].used && !m.rig[grpTurret2].used && !m.rig[grpBarrel].used {
		return
	}
	k, aim := -1, v.aim
	if t := v.state.WeaponTarget; aim == (mathx.Vec3{}) && t != 0 {
		k = findView(views, t)
	}
	has := v.state.Built >= 1 && (k >= 0 || aim != (mathx.Vec3{}))
	if has {
		a.lost = 0
	} else {
		a.lost += dt
	}
	if !has && a.aim == [numTurretIdx]turretAim{} {
		return // at rest with nothing to aim at: the common case, kept cheap
	}
	level := 0.0
	if a.lost < aimHold {
		level = 1
	}
	a.steady = smooth(a.steady, level, dt, steadyTau)
	lo, hi := aimLimits(v.state.Def, v.info.Layer)
	rest := raisedRest(v.state.Def)
	point := func(pivot mathx.Vec3, restYaw float64, now turretAim) turretAim {
		var yaw, pitch float64
		if k >= 0 {
			yaw, pitch = aimAt(v.xform, pivot, views[k].center)
		} else {
			yaw, pitch = aimOf(v.xform, aim)
		}
		if math.Abs(pitch) > 88*math.Pi/180 {
			yaw = restYaw + now.yaw // straight up or down: any heading will do
		}
		return turretAim{yaw: wrapAngle(yaw - restYaw), pitch: mathx.Clamp(pitch, lo, hi) - rest}
	}
	if m.twists() {
		var want turretAim
		if has {
			want = point(m.rig[grpBarrel].pivot, 0, a.aim[0])
			want.yaw = mathx.Clamp(want.yaw, -maxTwist, maxTwist)
		}
		a.aim[0] = stepTurret(a.aim[0], want, has, a.lost, v.turn, dt, false)
		a.aim[0].yaw = mathx.Clamp(a.aim[0].yaw, -maxTwist, maxTwist)
		return
	}
	for i, t := range turretGroups {
		g := &m.rig[t]
		if !g.used {
			continue
		}
		var want turretAim
		if has {
			want = point(g.pivot, g.restYaw, a.aim[i])
		}
		arc := mountArc[v.state.Def]
		if arc > 0 && math.Abs(want.yaw) > arc {
			want = turretAim{} // left to the other mount
		}
		a.aim[i] = stepTurret(a.aim[i], want, has, a.lost, v.turn, dt, t == grpTurret && arc == 0)
		if arc > 0 {
			a.aim[i].yaw = mathx.Clamp(a.aim[i].yaw, -arc, arc) // a turning hull can't push the guns through the bridge
		}
	}
}
