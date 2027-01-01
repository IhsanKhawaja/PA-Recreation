package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Walk is how a two-legged model's legs are put together: the right one, in the
// model's frame, standing. The left one is its mirror.
type Walk struct {
	Hip, Knee, Ankle mathx.Vec3
	Toe              float64 // how far the tip of the foot is ahead of the ankle
	Thigh, Shin      float64
	back             [2][3]Xf // what takes each part to its own joint; see Back

	// Next is the legs of a second bot, behind, when two carry a load between them, and Carry where the
	// load rests on the first and on the second, at one height (in the first one's Walk only).
	Next  *Walk
	Carry [2]mathx.Vec3
}

// NewWalk is the Walk of a leg with these joints.
func NewWalk(hip, knee, ankle mathx.Vec3, toe float64) *Walk {
	w := &Walk{Hip: hip, Knee: knee, Ankle: ankle, Toe: toe, Thigh: hip.Dist(knee), Shin: knee.Dist(ankle)}
	for side := range 2 {
		a := w.At(side)
		w.back[side] = [3]Xf{bone(a[0], a[1], V(0, 0, 1)).back(), bone(a[1], a[2], V(0, 0, 1)).back(), move(a[2].Neg())}
	}
	return w
}

// At is the hip, knee and ankle of the right (0) or left (1) leg at rest.
func (w *Walk) At(side int) [3]mathx.Vec3 {
	out := [3]mathx.Vec3{w.Hip, w.Knee, w.Ankle}
	if side == 1 {
		for i := range out {
			out[i].X = -out[i].X
		}
	}
	return out
}

// bone is the frame of a part that runs from p to q, its Z as near to ahead as
// that allows.
func bone(p, q, ahead mathx.Vec3) Xf {
	y := p.Sub(q).Norm()
	x := y.Cross(ahead).Norm()
	if x == (mathx.Vec3{}) {
		x = V(1, 0, 0)
	}
	return Xf{X: x, Y: y, Z: x.Cross(y), T: p}
}

// Reach is how far the ankle can be from the hip.
func (w *Walk) Reach() float64 { return 0.985 * (w.Thigh + w.Shin) }

// Bend is what moves the thigh, the shin and the foot of a leg from where they
// are at rest, for a hip at hip and an ankle at ankle, the knee bending toward
// ahead. The foot stands along up and points along dir. An ankle out of reach is
// brought into it.
func (w *Walk) Bend(side int, hip, ankle, ahead, up, dir mathx.Vec3) [3]Xf {
	to := ankle.Sub(hip)
	d := to.Len()
	if d < 1e-6 {
		to, d = V(0, -1, 0), 1
	}
	to = to.Scale(1 / d)
	d = mathx.Clamp(d, math.Abs(w.Thigh-w.Shin)*1.05, w.Reach())
	ankle = hip.Add(to.Scale(d))
	along := (w.Thigh*w.Thigh - w.Shin*w.Shin + d*d) / (2 * d)
	off := math.Sqrt(math.Max(w.Thigh*w.Thigh-along*along, 0))
	fold := ahead.Sub(to.Scale(ahead.Dot(to))).Norm()
	knee := hip.Add(to.Scale(along)).Add(fold.Scale(off))
	x := up.Cross(dir).Norm()
	foot := Xf{X: x, Y: up, Z: x.Cross(up), T: ankle}
	return [3]Xf{
		bone(hip, knee, ahead).mul(w.back[side][0]),
		bone(knee, ankle, ahead).mul(w.back[side][1]),
		foot.mul(w.back[side][2]),
	}
}
