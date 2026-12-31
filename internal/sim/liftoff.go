package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Rockets. What an Orbital Launcher (Def.Rocket) builds is packed on top of a rocket, which
// takes it straight up from the pad to its orbit. There it puts itself together, and only then
// does what it was told: until then it neither moves on, shoots, builds nor looks around, as in
// Titans, whose units ride up on a rocket and go to their rally point afterwards. It is where
// it is seen all the way, so whatever hits things in orbit can shoot it down on the pad, too.
//
// How far it has got is protocol.UnitState.Launch.

// padClear is how long a launcher waits before the next rocket leaves, ticks: Titans waits 3 s
// (wait_to_rolloff_time); one more here, until the last one is out of the way of the next.
const padClear = 4 * TickRate

// payloadHeight is how high over the pad the payload begins, in the launcher's radii: the
// tip of the rocket.
const payloadHeight = 1.375

// launchState is where a unit is on its way up.
type launchState struct {
	tick int32             // ticks since the engines came on, from 1 on; 0 = it isn't launching
	from float64           // the radius at which it began
	over mathx.Vec3        // the direction of the pad
	pad  protocol.EntityID // the launcher
	then []Order           // what it does once it is ready
}

// launching reports whether u is on its rocket, or still puts itself together.
func (u *Unit) launching() bool { return u.launch.tick > 0 }

// climbing reports whether the rocket is on its way.
func (u *Unit) climbing() bool { return u.launch.tick > 0 && u.launch.tick <= protocol.LiftTicks }

// liftOff puts u, just built by launcher f, on its rocket. Its orders wait.
func (w *World) liftOff(u, f *Unit, b *Body) {
	u.launch = launchState{tick: 1, from: f.Pos.Len() + float64(payloadHeight*f.Def.Radius), over: f.Pos.Norm(), pad: f.ID, then: u.Orders}
	u.Orders = nil
	u.Forward = f.Forward
	f.pad = padClear
	w.rideAt(u, b, 0)
}

// rideAt puts u the share k of the way up.
func (w *World) rideAt(u *Unit, b *Body, k float64) {
	r := u.launch.from + float64((OrbitRadius(b)-u.launch.from)*k)
	u.Pos = u.launch.over.Scale(r)
	u.Cell = b.Terrain.CellAtFrom(u.launch.over, u.Cell)
	u.Alt = r - b.Radius
}

// climb is how far up a rocket is after the share t of its flight: it hardly moves while the
// engines come on, then goes faster and faster, and coasts into its orbit.
func climb(t float64) float64 {
	return ease(float64(t * (0.45 + float64(0.55*t))))
}

// ride moves u one tick along its launch.
func (w *World) ride(u *Unit) {
	b := w.Body(u.Body)
	if b == nil || b.Terrain == nil {
		u.launch = launchState{}
		return
	}
	if u.climbing() {
		if t := u.launch.tick; t < protocol.LiftTicks {
			w.rideAt(u, b, climb(float64(t)/protocol.LiftTicks))
		} else {
			u.Alt = layerOrbitAltitude(b)
			u.settle(b, u.launch.over, u.Cell)
			w.dropRocket(u, b) // rocketfall.go
		}
	}
	if u.launch.tick++; u.launch.tick > protocol.LiftTicks+protocol.UnfoldTicks {
		u.Orders = u.launch.then
		u.launch = launchState{}
	}
}

// launchShare is UnitState.Launch.
func (u *Unit) launchShare() float64 {
	switch t := u.launch.tick; {
	case t == 0:
		return 0
	case t <= protocol.LiftTicks:
		return float64(t) / protocol.LiftTicks
	default:
		return 1 + float64(t-protocol.LiftTicks)/(protocol.UnfoldTicks+1)
	}
}

// orderAloft gives u, on its rocket, an order for when it is ready. It is checked like any
// other, as if u were ready.
func (w *World) orderAloft(u *Unit, c protocol.Command, m uint64) {
	ride := u.launch
	u.Orders, u.launch = ride.then, launchState{}
	if c.Kind == protocol.CmdTransfer && !(c.Append && len(u.Orders) > 0) { // it can't leave for another planet yet
		if u.Def.CanTransfer && w.Body(c.Body) != nil && w.Body(c.Body).Terrain != nil && c.Body != u.Body && c.Pos != (mathx.Vec3{}) {
			dir := c.Pos.Norm()
			if n := slices.Index(c.Units, u.ID); n > 0 {
				dir = spread(dir, n, u.Def.Radius, w.Body(c.Body))
			}
			u.addOrder(Order{Kind: OrderTransfer, Body: c.Body, Pos: dir}, false)
		}
	} else {
		w.applyToUnit(u, c, m)
	}
	ride.then = u.Orders
	u.Orders, u.launch = nil, ride
}

// plans is what u does now and next: its orders, or those that wait until it is up.
func (u *Unit) plans() []Order {
	if u.launching() {
		return u.launch.then
	}
	return u.Orders
}

func (l *launchState) hashInto(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3), order func(*Order)) {
	if l.tick == 0 {
		return
	}
	u64(uint64(l.tick) | 1<<34)
	f64(l.from)
	vec(l.over)
	u64(uint64(l.pad))
	u64(uint64(len(l.then)))
	for i := range l.then {
		order(&l.then[i])
	}
}
