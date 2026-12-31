package lookgen

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What rides to orbit on a rocket is packed small, and puts itself together up there: booms
// slide out, solar wings unfold like an accordion, dishes open like umbrellas, legs and arms
// swing out. A model says so with fold: everything drawn inside it hangs from a joint. The
// ordinary models take no notice of it; Packed makes one whose pieces are meshes of their own.

// Joint is how a piece moves while it unfolds, in the frame it is made in.
type Joint struct {
	Name string // pieces of the same name on the same parent are one
	At   mathx.Vec3
	Axis mathx.Vec3 // it is turned by Fold degrees about this while packed
	Fold float64
	// While packed it is also moved by Slide, and scaled by Shrink (0 = not).
	Slide, Shrink mathx.Vec3
	From, Till    float64 // when it moves, as shares of the unfolding
}

// Piece is one part of a Kit, in the frame of the whole model.
type Piece struct {
	Mesh Mesh
	// Tip is the middle of the joint, where it locks.
	Tip        mathx.Vec3
	From, Till float64

	joint  Joint
	parent int
	frame  Xf // the joint's own
}

// Kit is a model in pieces. The first is the hull, which stays.
type Kit struct {
	Pieces []Piece
	// Pack turns the packed kit upright, nose up if it is a long one, with its foot in the
	// origin. Wide and Tall are its radius and height then.
	Pack       Xf
	Wide, Tall float64
}

// kitFlag is added to a detail level to have a model made in pieces.
const kitFlag = 1 << 8

// kitting is what a builder notes about the pieces.
type kitting struct {
	on     bool
	nose   bool
	piece  uint8
	side   int8 // both() draws two sides: 1 only the first, 2 only the mirrored one, 0 as told
	joints []Piece
	of     [NumGroups][]uint8 // the piece of each vertex
}

// noseUp has the model packed with its nose up.
func (b *builder) noseUp() { b.kit.nose = true }

// fold has what f draws hang from joint j.
func (b *builder) fold(j Joint, f func()) {
	k := &b.kit
	if !k.on {
		f()
		return
	}
	run := func(side int8, mirrored bool) {
		was, ws := k.piece, k.side
		k.piece, k.side = b.joint(j, mirrored), side
		f()
		k.piece, k.side = was, ws
	}
	switch {
	case k.side != 0:
		run(k.side, k.side == 2)
	case b.mirror:
		run(1, false)
		run(2, true)
	default:
		run(0, false)
	}
}

func (b *builder) joint(j Joint, mirrored bool) uint8 {
	k := &b.kit
	fr := b.xf.mul(move(j.At))
	if mirrored {
		for _, v := range []*mathx.Vec3{&fr.X, &fr.Y, &fr.Z, &fr.T} {
			v.X = -v.X
		}
		j.Name += "'"
	}
	for i := range k.joints {
		if q := &k.joints[i]; i > 0 && j.Name != "" && j.Name != "'" && q.joint.Name == j.Name && q.parent == int(k.piece) {
			return uint8(i)
		}
	}
	if j.Axis != (mathx.Vec3{}) {
		j.Axis = j.Axis.Norm()
	}
	k.joints = append(k.joints, Piece{Tip: fr.T, From: j.From, Till: j.Till, joint: j, parent: int(k.piece), frame: fr})
	return uint8(len(k.joints) - 1)
}

// leaf is a solar wing as panels draws it, whose cells fold up one on the other.
func (b *builder) leaf(x0, x1, y, z, w float64, n int, from, till float64) {
	if !b.kit.on {
		b.panels(x0, x1, y, z, w, n)
		return
	}
	l := (x1 - x0) / float64(n)
	var cell func(i int)
	cell = func(i int) {
		if i == n {
			return
		}
		x := x0 + l*float64(i)
		j := Joint{At: V(x, y, z), Axis: V(0, 0, 1), Fold: 90, From: from, Till: till}
		if i > 0 {
			j.Fold, j.At.Y = 180, y+0.021
			if i%2 == 1 {
				j.Fold, j.At.Y = -180, y-0.013
			}
		}
		b.fold(j, func() {
			b.panels(x, x+l, y, z, w, 1)
			cell(i + 1)
		})
	}
	cell(0)
}

// Packed makes a model in pieces.
func Packed(make func(int) *Model, lod int) *Kit {
	m := make(lod | kitFlag)
	k := &Kit{Pieces: m.kit.joints}
	at := map[[2]uint32]uint32{}
	for g := range m.Groups {
		src := &m.Groups[g]
		clear(at)
		for t := 0; t < len(src.I); t += 3 {
			p := m.kit.of[g][src.I[t]]
			dst := &k.Pieces[p].Mesh
			for _, i := range src.I[t : t+3] {
				key := [2]uint32{uint32(p), i}
				n, ok := at[key]
				if !ok {
					n = uint32(len(dst.V))
					dst.V = append(dst.V, src.V[i])
					at[key] = n
				}
				dst.I = append(dst.I, n)
			}
		}
	}
	k.pack(m.kit.nose)
	return k
}

// pack finds how the kit stands in its rocket.
func (k *Kit) pack(nose bool) {
	turn := ident()
	if nose {
		turn = rotX(-90)
	}
	pose := k.Pose(nil, 0)
	lo, hi := V(math.Inf(1), math.Inf(1), math.Inf(1)), V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	each := func(f func(p mathx.Vec3)) {
		for i := range k.Pieces {
			at := turn.mul(pose[i])
			for j := range k.Pieces[i].Mesh.V {
				f(at.at(k.Pieces[i].Mesh.V[j].P))
			}
		}
	}
	each(func(p mathx.Vec3) {
		lo = V(math.Min(lo.X, p.X), math.Min(lo.Y, p.Y), math.Min(lo.Z, p.Z))
		hi = V(math.Max(hi.X, p.X), math.Max(hi.Y, p.Y), math.Max(hi.Z, p.Z))
	})
	foot := V((lo.X+hi.X)/2, lo.Y, (lo.Z+hi.Z)/2)
	k.Tall = hi.Y - lo.Y
	each(func(p mathx.Vec3) { k.Wide = math.Max(k.Wide, math.Hypot(p.X-foot.X, p.Z-foot.Z)) })
	k.Pack = move(foot.Scale(-1)).mul(turn)
}

// Pose appends to dst where each piece is after the share t of the unfolding: 0 packed, 1 the
// finished model.
func (k *Kit) Pose(dst []Xf, t float64) []Xf {
	dst = slices.Grow(dst[:0], len(k.Pieces))
	for i := range k.Pieces {
		p := &k.Pieces[i]
		if i == 0 {
			dst = append(dst, ident())
			continue
		}
		e := 1.0
		if p.Till > p.From {
			e = mathx.Clamp((t-p.From)/(p.Till-p.From), 0, 1)
			e = e * e * (3 - 2*e)
		}
		if e == 1 {
			dst = append(dst, dst[p.parent])
			continue
		}
		in := move(p.joint.Slide.Scale(1 - e)).mul(turnAbout(p.joint.Axis, p.joint.Fold*(1-e)))
		if s := p.joint.Shrink; s != (mathx.Vec3{}) {
			in = in.mul(Xf{X: V(s.X+(1-s.X)*e, 0, 0), Y: V(0, s.Y+(1-s.Y)*e, 0), Z: V(0, 0, s.Z+(1-s.Z)*e)})
		}
		dst = append(dst, dst[p.parent].mul(p.frame).mul(in).mul(p.frame.back()))
	}
	return dst
}

// turnAbout turns by d degrees about the unit vector n.
func turnAbout(n mathx.Vec3, d float64) Xf {
	if n == (mathx.Vec3{}) || d == 0 {
		return ident()
	}
	c, s := deg(d)
	rot := func(v mathx.Vec3) mathx.Vec3 {
		return v.Scale(c).Add(n.Cross(v).Scale(s)).Add(n.Scale(n.Dot(v) * (1 - c)))
	}
	return Xf{X: rot(V(1, 0, 0)), Y: rot(V(0, 1, 0)), Z: rot(V(0, 0, 1))}
}
