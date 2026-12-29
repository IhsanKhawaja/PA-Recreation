package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Units have weight: they take a moment to reach their speed and to stop
// (Def.Accel, Def.Brake), and what drives on tracks, wheels or a keel also takes
// one to start and stop turning (Def.TurnAccel). Legs turn as they are told.

// inertia is how a unit moves right now.
type inertia struct {
	pace float64 // speed along its heading, world units per second
	spin float64 // how fast its heading turns, radians per second, + = left
	turn bool    // it turned since the last movement phase: spin holds
}

// steady reports whether u turns only by driving: its hull follows its path and
// never faces something else on the way, as legs can.
func (u *Unit) steady() bool { return u.Def.TurnAccel > 0 }

// turnHull turns u's heading fwd toward want about up for one tick.
func (u *Unit) turnHull(up, fwd, want mathx.Vec3) mathx.Vec3 {
	rate := turnRate(u.Def)
	if u.Def.TurnAccel <= 0 {
		return turnToward(up, fwd, want, float64(rate*TickDT))
	}
	u.motion.turn = true
	left := fwd.AngleTo(want)
	sign := 1.0
	if up.Dot(fwd.Cross(want)) < 0 { // exactly behind: always the same way round
		sign = -1
	}
	step := float64(u.Def.TurnAccel * TickDT)
	top := float64(sign * math.Min(rate, math.Sqrt(float64(float64(2*u.Def.TurnAccel)*left))))
	spin := mathx.Clamp(top, u.motion.spin-step, u.motion.spin+step)
	turn := float64(spin * TickDT)
	if float64(turn*sign) >= left {
		u.motion.spin = float64(sign*left) / TickDT
		return want
	}
	u.motion.spin = spin
	if turn == 0 {
		return fwd
	}
	side := up.Cross(fwd) // fwd turned a quarter to the left
	return fwd.Scale(mathx.Cos(turn)).Add(side.Scale(mathx.Sin(turn))).Norm()
}

// drive brings u's speed one tick closer to want and returns it. With left of
// its way to go it slows down in time to stop there (negative: it drives on).
func (u *Unit) drive(want, left float64) float64 {
	d, m := u.Def, &u.motion
	if d.Brake > 0 && left >= 0 {
		want = math.Min(want, math.Sqrt(float64(float64(2*d.Brake)*left)))
	}
	switch {
	case want > m.pace && d.Accel > 0:
		want = math.Min(want, m.pace+float64(d.Accel*TickDT))
	case want < m.pace && d.Brake > 0:
		want = math.Max(want, m.pace-float64(d.Brake*TickDT))
	}
	m.pace = want
	return want
}

// rest ends the spin of a unit that stopped turning.
func (m *inertia) rest() {
	if !m.turn {
		m.spin = 0
	}
	m.turn = false
}

// turning reports whether u is in the middle of a turn too sharp to get
// anywhere: that is no sign of a crowd in its way.
func (u *Unit) turning() bool {
	return u.steady() && math.Abs(u.motion.spin) > 0.5*turnRate(u.Def)
}

// roll moves a unit that has nowhere to go: it runs out of its speed.
func (w *World) roll(u *Unit) {
	m := &u.motion
	b := w.Body(u.Body)
	if m.pace <= 0 || u.Def.Brake <= 0 || b == nil || b.Terrain == nil {
		m.pace = 0
		return
	}
	pace := u.drive(0, 0)
	if pace <= 0 {
		return
	}
	cur := u.Pos.Norm()
	fwd := u.Forward.ProjectOnPlane(cur).Norm()
	next, nextFwd := advance(cur, fwd, float64(pace*TickDT)/u.Pos.Len())
	if fwd == (mathx.Vec3{}) || !w.passableStep(u, b, next) || w.solidHit(u, b, cur, next) != nil {
		m.pace = 0
		return
	}
	w.place(u, b, next, nextFwd)
}
