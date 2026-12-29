package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How vehicles ride: they lie on the ground under their tracks or wheels instead
// of standing level, dip as they brake, lean out of turns, and rock when they
// fire. Hovercraft float over the same ground on a softer cushion.

const (
	contactX   = 0.6   // where the ground holds a vehicle: this far to each side of its middle, in radii
	contactZ   = 0.75  // and this far ahead and behind
	steepest   = 0.75  // height the ground may rise over the distance to a corner: more is a wall, not a slope
	leanTau    = 0.1   // seconds a vehicle takes to settle on new ground
	feelEvery  = 0.025 // seconds between two looks at the ground under it
	hoverTau   = 0.3   // a hovercraft
	rockFreq   = 8.0   // rad/s its springs swing at
	rockDamp   = 0.38  // 1 = they don't overshoot
	rockPitch  = 0.02  // radians of pitch per radius a second squared
	rockRoll   = 0.035 // radians of roll per radius/s times rad/s
	maxRock    = 5 * math.Pi / 180
	hoverRock  = 2.2  // a hovercraft leans this much more ...
	hoverLean  = 0.1  // ... and into its turns, radians per rad/s
	hoverSwell = 0.03 // how far it bobs, radii
	hoverFanHz = 5.0
)

// rider is how a vehicle rides, kept between frames.
type rider struct {
	on            bool
	normal        mathx.Vec3 // up, as it lies on the ground, planet-local
	lift          float64    // how far its middle is over the ground there, radii
	pitch, roll   float64    // on its springs, + = nose down, + = right side up
	vPitch, vRoll float64
	along         float64 // its speed along its hull in the last frame, radii per second
	accel         float64
	rolled        [2]float64 // ground that went by under the right and the left side, radii
	still         bool       // it lies as it will: nothing to work out until it moves

	// The ground it last felt, and how many seconds ago: it need not feel it in
	// every frame, for it takes leanTau to settle on it.
	want  mathx.Vec3
	under float64
	since float64
}

// lieOn is how a vehicle of radius r at p lies on the ground: its up, and how far
// its middle is above p, both from the ground under its four corners (or, seen
// from far, the slope under its middle).
func lieOn(p, right, up, fwd mathx.Vec3, r float64, ground surfaceNearFunc, hint *int32, far bool) (mathx.Vec3, float64) {
	if far {
		if _, n, ok := ground(up, hint); ok {
			k := 1.0
			if d := n.Dot(up); d < 0.83 { // as steep as it gets below
				k = 0.6
			}
			return up.Lerp(n, k).Norm(), 0
		}
		return up, 0
	}
	x, z := contactX*r, contactZ*r
	most := steepest * math.Hypot(x, z)
	var h [4]float64 // front right, front left, back right, back left
	for i := range h {
		sx, sz := x, z
		if i&1 == 1 {
			sx = -x
		}
		if i&2 == 2 {
			sz = -z
		}
		q, _, ok := ground(p.Add(right.Scale(sx)).Add(fwd.Scale(sz)).Norm(), hint)
		if ok {
			h[i] = mathx.Clamp(q.Sub(p).Dot(up), -most, most)
		}
	}
	gx, gz := (h[0]+h[2]-h[1]-h[3])/(4*x), (h[0]+h[1]-h[2]-h[3])/(4*z)
	mean := (h[0] + h[1] + h[2] + h[3]) / 4
	// How far the ground stands out of that plane: in the middle, or at two corners.
	over := math.Max(-mean, math.Abs(h[0]-h[1]-h[2]+h[3])/4)
	return up.Sub(right.Scale(gx)).Sub(fwd.Scale(gz)).Norm(), (mean + 0.6*over) / r
}

// step lets the vehicle v settle on the ground and turns its frame with it. at is
// where it stands, planet-local.
func (d *rider) step(v *unitView, at mathx.Vec3, ground surfaceNearFunc, hint *int32, far bool, dt float64) {
	r := max(v.info.Radius, 1)
	right, up, fwd := v.xform.X.Norm(), v.xform.Y.Norm(), v.xform.Z.Norm()
	float := v.info.Hovers
	want, lift := up, 0.0
	moves := v.speed > 0.01 || v.turn != 0
	switch {
	case ground == nil || float && v.state.Layer == protocol.LayerNaval:
	case d.on && d.still && !moves:
		want, lift = d.normal, d.lift
	case d.on && d.since+dt < feelEvery && d.want != (mathx.Vec3{}):
		want, lift = d.want, d.under
		d.since += dt
	default:
		want, lift = lieOn(at, right, up, fwd, r, ground, hint, far)
		d.want, d.under, d.since = want, lift, 0
	}
	tau := leanTau
	if float {
		tau = hoverTau
	}
	if !d.on || dt <= 0 && d.normal == (mathx.Vec3{}) {
		*d = rider{on: true, normal: want, lift: lift, rolled: d.rolled, want: d.want, under: d.under,
			since: feelEvery * unitPhase(v.state.ID)} // not all in the same frame
	} else if dt > 0 {
		k := 1 - math.Exp(-dt/tau)
		d.normal, d.lift = d.normal.Lerp(want, k).Norm(), d.lift+(lift-d.lift)*k
		d.still = !moves && d.normal.Dot(want) > 1-1e-7 && math.Abs(d.lift-lift) < 1e-3
	}
	n := d.normal
	f := fwd.ProjectOnPlane(n).Norm()
	size := v.xform.Y.Len()
	v.xform.X, v.xform.Y, v.xform.Z = n.Cross(f).Scale(size), n.Scale(size), f.Scale(size)
	v.xform.T = v.xform.T.Add(up.Scale(d.lift * r))
}

// rock moves the hull on its springs: what a change of speed, a turn and a shot
// do to it. gun is where its gun points, + = right of ahead.
func (d *rider) rock(along, turn, gun float64, fired bool, power float64, float bool, dt float64) {
	if dt <= 0 {
		return
	}
	d.accel = smooth(d.accel, mathx.Clamp((along-d.along)/dt, -30, 30), dt, 0.12)
	d.along = along
	pitch, roll := -rockPitch*d.accel, rockRoll*along*turn
	most := maxRock
	if float {
		pitch, roll, most = pitch*hoverRock, -hoverLean*turn, 1.8*maxRock
	}
	if fired {
		sin, cos := math.Sincos(gun)
		d.vPitch -= power * cos
		d.vRoll += power * sin
	}
	spring := func(x, v *float64, to float64) {
		to = mathx.Clamp(to, -most, most)
		for left := dt; left > 0; left -= 1.0 / 60 { // small steps: a slow frame can't blow it up
			h := math.Min(left, 1.0/60)
			*v += (rockFreq*rockFreq*(to-*x) - 2*rockDamp*rockFreq**v) * h
			*x += *v * h
		}
		if math.Abs(*x) < 1e-5 && math.Abs(*v) < 1e-4 && to == 0 {
			*x, *v = 0, 0
		}
	}
	spring(&d.pitch, &d.vPitch, pitch)
	spring(&d.roll, &d.vRoll, roll)
}

// settle stops the hull on its springs, once it is too small on screen to see it.
func (d *rider) settle(along float64) {
	d.pitch, d.roll, d.vPitch, d.vRoll, d.accel, d.along = 0, 0, 0, 0, 0, along
}

// turnTracks counts the ground that goes by under each side: a tank that turns
// on the spot runs its tracks against each other. half is how far they are from
// its middle, radii.
func (d *rider) turnTracks(along, turn, half, dt float64) {
	d.rolled[0] += (along - turn*half) * dt
	d.rolled[1] += (along + turn*half) * dt
}

// kick is how hard a shot of w rocks the hull that fires it, rad/s: heavy shells
// from light hulls the most, machine guns hardly.
func kick(d *protocol.DefInfo) float64 {
	if d.WeaponDPS <= 0 || d.WeaponDamage <= 0 {
		return 0
	}
	between := d.WeaponDamage / d.WeaponDPS // seconds between two shots
	return mathx.Clamp(0.09*between, 0, 0.32)
}
