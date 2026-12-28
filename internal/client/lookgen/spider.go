package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Six legs would be six times the triangles to store and eighteen parts to
// draw. They are all alike, so a model has one of them, in the groups Limb,
// Calf and Claw, standing where the middle right one does at rest, and Legs says
// where its six copies go.

// NumLegs is how many legs a model with Legs has.
const NumLegs = 6

// Legs is a six-legged model's stance, in the model's frame. The legs come in
// the order right front, middle, back, left front, middle, back.
type Legs struct {
	Hip, Foot           [NumLegs]mathx.Vec3 // Foot is where it stands at rest, on the ground
	Thigh, Shin, Height float64             // lengths; Height is the ankle's above the sole
	copies              [3]Xf               // see Copies
}

// Bend is leg i with its ankle at at: the frames of its limb (from the hip
// along +Z), its calf (hanging from the knee along -Y) and its claw (from the
// ankle, upright). A leg that cannot reach that far, or bend that much, ends as
// close as it can.
func (l *Legs) Bend(i int, at mathx.Vec3) (limb, calf, claw Xf) {
	hip := l.Hip[i]
	to := at.Sub(hip)
	d := math.Hypot(to.X, to.Z)
	out := l.Foot[i].Sub(hip)
	out.Y = 0
	if d > 1e-6 {
		out = V(to.X/d, 0, to.Z/d)
	} else {
		out = out.Norm()
	}
	side := V(out.Z, 0, -out.X)
	// In the leg's upright plane: a is along out, b is up.
	in := func(a, b float64) mathx.Vec3 { return V(out.X*a, b, out.Z*a) }
	reach := math.Max(math.Hypot(d, to.Y), 1e-6)
	a, b := d/reach, to.Y/reach
	reach = mathx.Clamp(reach, math.Abs(l.Shin-l.Thigh)*1.02, (l.Shin+l.Thigh)*0.995)
	along := (l.Thigh*l.Thigh - l.Shin*l.Shin + reach*reach) / (2 * reach)
	off := math.Sqrt(math.Max(l.Thigh*l.Thigh-along*along, 0))
	ka, kb := a*along-b*off, b*along+a*off // the knee, above the line from hip to ankle
	ta, tb := ka/l.Thigh, kb/l.Thigh
	sa, sb := (a*reach-ka)/l.Shin, (b*reach-kb)/l.Shin // down the calf
	limb = Xf{X: side, Y: in(-tb, ta), Z: in(ta, tb), T: hip}
	calf = Xf{X: side, Y: in(-sa, -sb), Z: in(-sb, sa), T: hip.Add(in(ka, kb))}
	claw = Xf{X: side, Y: V(0, 1, 0), Z: out, T: hip.Add(in(a*reach, b*reach))}
	return limb, calf, claw
}

// back undoes a, a turn and a shift.
func (a Xf) back() Xf {
	b := Xf{X: V(a.X.X, a.Y.X, a.Z.X), Y: V(a.X.Y, a.Y.Y, a.Z.Y), Z: V(a.X.Z, a.Y.Z, a.Z.Z)}
	b.T = b.dir(a.T).Neg()
	return b
}

// kept is the leg that a model has.
const kept = 1

// Copies turns where Bend puts leg parts into what moves the model's one leg
// there.
func (l *Legs) Copies() (limb, calf, claw Xf) { return l.copies[0], l.copies[1], l.copies[2] }

// ready works out Copies, once the stance is set.
func (l *Legs) ready() *Legs {
	limb, calf, claw := l.Rest(kept)
	l.copies = [3]Xf{limb.back(), calf.back(), claw.back()}
	return l
}

// Rest is Bend as the model stands.
func (l *Legs) Rest(i int) (limb, calf, claw Xf) {
	return l.Bend(i, l.Foot[i].Add(V(0, l.Height, 0)))
}

// Fallen is how far a dead one's body hangs down between its legs.
const Fallen = 0.42

// Spread is m with its six legs in place, as part of the body, which hangs down
// lower than at rest: for whatever needs the whole shape and none of the motion.
func (m *Model) Spread(down float64) *Model {
	if m.Legs == nil {
		return m
	}
	out := *m
	out.Legs = nil
	b := &out.Groups[Body]
	b.V, b.I = append([]Vert{}, b.V...), append([]uint32{}, b.I...)
	toLimb, toCalf, toClaw := m.Legs.Copies()
	for i := range NumLegs { // around a body that stays where it is
		limb, calf, claw := m.Legs.Bend(i, m.Legs.Foot[i].Add(V(0, m.Legs.Height+down, 0)))
		b.add(&m.Groups[Limb], limb.mul(toLimb))
		b.add(&m.Groups[Calf], calf.mul(toCalf))
		b.add(&m.Groups[Claw], claw.mul(toClaw))
	}
	for i := range b.V {
		b.V[i].P.Y -= down
	}
	for g := Limb; g <= Claw; g++ {
		out.Groups[g] = Mesh{}
	}
	return &out
}

// add appends o, moved by x.
func (m *Mesh) add(o *Mesh, x Xf) {
	n := uint32(len(m.V))
	for _, v := range o.V {
		v.P, v.N = x.at(v.P), x.dir(v.N)
		m.V = append(m.V, v)
	}
	for _, i := range o.I {
		m.I = append(m.I, n+i)
	}
}

// bakeLegs is finish's work for a six-legged model: the body is shaded by all
// its legs, and the one leg where it stands.
func (m *Model) bakeLegs(rays int, reach float64) {
	limb, calf, claw := m.Legs.Rest(kept)
	for i, x := range [...]Xf{limb, calf, claw} {
		var stood Mesh
		stood.add(&m.Groups[Limb+Group(i)], x)
		m.Groups[Limb+Group(i)] = stood
	}
	whole := m.Spread(0)
	bakeAO([]*Mesh{&m.Groups[Body]}, []*Mesh{&whole.Groups[Body]}, rays, reach, true)
	leg := []*Mesh{&m.Groups[Limb], &m.Groups[Calf], &m.Groups[Claw]}
	bakeAO(leg, []*Mesh{leg[0], leg[1], leg[2], &m.Groups[Body]}, rays, reach, true)
}
