package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Plants and landmark rocks. Every model is one unit tall and stands on Y = 0.
// Leaves are single triangles and narrow cards lit as if they were part of a
// round crown, which is what makes a tree read as soft. In a vertex: Mat.Team
// marks a leaf (it takes the climate's tint), Edge is how far the wind moves
// it, AO runs dark inside the crown. Leaves are one-sided: draw them with
// back faces on.

// Species of plant, and the rocks big enough to be cleared like one.
type Species int

const (
	Pine Species = iota
	Broadleaf
	JungleTree
	Palm
	Acacia
	Cactus
	DeadTree
	Bush
	Fern
	Boulder
	Spire
	NumSpecies
)

// FloraVariants is how many different models each species has.
const FloraVariants = 2

// IsRock reports whether s crumbles rather than falls.
func (s Species) IsRock() bool { return s >= Boulder }

type sprout struct {
	m    *Mesh
	seed int
	n    int
}

func (s *sprout) r() float64                { s.n++; return Hash3(int32(s.seed*977+s.n), 11, 23) }
func (s *sprout) span(a, b float64) float64 { return a + (b-a)*s.r() }

func (s *sprout) v(p, n mathx.Vec3, mat Mat, sway, ao float64) uint32 {
	s.m.V = append(s.m.V, Vert{P: p, N: n.Norm(), Mat: mat, Edge: float32(sway), AO: float32(mathx.Clamp(ao, 0, 1))})
	return uint32(len(s.m.V) - 1)
}

var (
	barkBrown = Mat{Col: [3]uint8{92, 72, 54}, Rough: 0.9}
	barkGrey  = Mat{Col: [3]uint8{120, 112, 102}, Rough: 0.9}
	barkPalm  = Mat{Col: [3]uint8{138, 116, 88}, Rough: 0.9}
	barkBurnt = Mat{Col: [3]uint8{46, 40, 38}, Rough: 0.95}
	stoneMat  = Mat{Col: [3]uint8{128, 122, 114}, Rough: 0.85}
)

func leaf(r, g, b float64) Mat {
	c := func(x float64) uint8 { return uint8(mathx.Clamp(x, 0, 255)) }
	return Mat{Col: [3]uint8{c(r), c(g), c(b)}, Rough: 0.7, Team: true}
}

// limb is a tapering tube through pts.
func (s *sprout) limb(pts []mathx.Vec3, r0, r1 float64, sides int, mat Mat) {
	last := make([]uint32, sides+1)
	for i, p := range pts {
		var d mathx.Vec3
		if i > 0 {
			d = d.Add(p.Sub(pts[i-1]).Norm())
		}
		if i+1 < len(pts) {
			d = d.Add(pts[i+1].Sub(p).Norm())
		}
		d = d.Norm()
		e1 := V(0.3, 0.1, 1).ProjectOnPlane(d).Norm() // the same side all the way, or the tube twists
		e2 := d.Cross(e1)
		t := float64(i) / float64(len(pts)-1)
		r := r0 + (r1-r0)*t
		ring := make([]uint32, sides+1)
		for k := range sides + 1 {
			a := 2 * math.Pi * float64(k) / float64(sides)
			n := e1.Scale(math.Cos(a)).Add(e2.Scale(math.Sin(a)))
			ring[k] = s.v(p.Add(n.Scale(r)), n, mat, 0.12*p.Y*p.Y, 0.55+0.45*math.Min(1, p.Y*4))
		}
		if i > 0 {
			for k := range sides {
				s.m.I = append(s.m.I, last[k], ring[k], last[k+1], last[k+1], ring[k], ring[k+1])
			}
		}
		last = ring
	}
}

// blade is a leaf: a kite from p along d, w wide, facing about n.
func (s *sprout) blade(p, d, n mathx.Vec3, l, w float64, mat Mat, sway, ao0, ao1 float64) {
	side := d.Cross(n)
	if side.LenSq() < 1e-9 {
		side = d.AnyPerp()
	}
	side = side.Norm().Scale(w / 2)
	mid := p.Add(d.Scale(l * 0.45))
	a := s.v(p, n, mat, sway, ao0)
	b := s.v(mid.Add(side), n, mat, sway, (ao0+ao1)/2)
	c := s.v(p.Add(d.Scale(l)), n, mat, sway*1.2, ao1)
	e := s.v(mid.Sub(side), n, mat, sway, (ao0+ao1)/2)
	s.m.I = append(s.m.I, a, b, c, a, c, e)
}

// blob is a lumpy ball of radius r (squashed by flat): the solid inside of a
// crown, or all of it far away.
func (s *sprout) blob(c mathx.Vec3, r, flat float64, cuts int, mat Mat, dark float64) {
	oct := [6]mathx.Vec3{V(1, 0, 0), V(0, 0, 1), V(-1, 0, 0), V(0, 0, -1), V(0, 1, 0), V(0, -1, 0)}
	off := V(s.r()*40, s.r()*40, s.r()*40)
	at := func(d mathx.Vec3) uint32 {
		d = d.Norm()
		k := r * (1 + 0.28*Noise(d.Scale(1.9).Add(off)))
		p := c.Add(V(d.X*k, d.Y*k*flat, d.Z*k))
		return s.v(p, V(d.X, d.Y/flat+0.15, d.Z), mat, 0.12+0.2*p.Y*p.Y, dark*(0.62+0.38*d.Y))
	}
	for _, top := range []uint32{4, 5} {
		for q := range 4 {
			x, y, z := oct[q], oct[(q+1)%4], oct[top]
			for i := range cuts {
				for j := 0; i+j < cuts; j++ {
					g := func(i, j int) mathx.Vec3 {
						a, b := float64(i)/float64(cuts), float64(j)/float64(cuts)
						return x.Scale(1 - a - b).Add(y.Scale(a)).Add(z.Scale(b))
					}
					s.m.I = append(s.m.I, at(g(i, j)), at(g(i+1, j)), at(g(i, j+1)))
					if i+j+1 < cuts {
						s.m.I = append(s.m.I, at(g(i+1, j)), at(g(i+1, j+1)), at(g(i, j+1)))
					}
				}
			}
		}
	}
}

// crown fills a ball with leaves standing off a dark core.
func (s *sprout) crown(c mathx.Vec3, r, flat float64, lod int, base [3]float64) {
	from := s.n // the same crown at every detail level
	defer func() { s.n = from + 1 }()
	n := []int{170, 26, 0}[lod]
	size := []float64{0.27, 0.66, 0}[lod]
	core := []float64{0.74, 0.80, 1.0}[lod]
	cuts := []int{2, 2, 1}[lod]
	shade := s.span(0.88, 1.12)
	m := leaf(base[0]*shade, base[1]*shade, base[2]*shade)
	if lod == LOD2 {
		s.blob(c, r*1.05, flat, cuts, m, 0.86)
		return
	}
	s.blob(c, r*core, flat, cuts, m, 0.40)
	for range n {
		z := s.span(-0.65, 1)
		a := s.r() * 2 * math.Pi
		q := math.Sqrt(1 - z*z)
		d := V(q*math.Cos(a), z, q*math.Sin(a))
		p := c.Add(V(d.X, d.Y*flat, d.Z).Scale(r * s.span(0.66, 1.0) * (1 + 0.16*Noise(d.Scale(2.6).Add(c.Scale(9))))))
		out := d.Add(V(s.r()-0.5, s.r()-0.35, s.r()-0.5).Scale(1.5)).Norm()
		k := s.span(0.78, 1.25)
		s.blade(p, out, d.Add(V(0, 0.25, 0)).Norm(), r*size*s.span(0.7, 1.2), r*size*0.72, leaf(base[0]*shade*k, base[1]*shade*k, base[2]*shade*k), 0.12+0.2*p.Y*p.Y, 0.55+0.2*z, 0.85+0.15*z)
	}
}

// Flora builds variant i of a species at a detail level.
func Flora(sp Species, i, lod int) *Mesh {
	s := &sprout{m: &Mesh{}, seed: int(sp)*31 + i*7 + 1}
	up := V(0, 1, 0)
	sides := []int{7, 5, 3}[lod]
	polar := func(a, r, y float64) mathx.Vec3 { return V(r*math.Cos(a), y, r*math.Sin(a)) }
	switch sp {
	case Pine:
		s.limb([]mathx.Vec3{V(0, -0.03, 0), V(0, 0.4, 0), V(0, 0.8, 0)}, 0.035, 0.010, sides, barkBrown)
		wide := 0.29 + 0.05*float64(i)
		if lod > LOD0 { // jagged cones, one in the other
			tiers, arms := 6, 10
			if lod == LOD2 {
				tiers, arms = 3, 5
			}
			for k := range tiers {
				t := float64(k) / float64(tiers)
				y0 := 0.13 + t*0.70
				y1, r := y0+(1-y0)*(0.62+0.38*t)+0.02, wide*(math.Pow(1-t, 0.9)+0.06)
				tip := s.v(V(0, math.Min(y1, 1), 0), up, leaf(76, 96, 64), 0.3*y1*y1, 1)
				rim := make([]uint32, arms)
				for q := range arms {
					a, rr, y := float64(q)*2*math.Pi/float64(arms)+t*5, r, y0
					if lod == LOD1 && q%2 == 1 {
						rr, y = r*0.68, y0+0.045
					}
					g := 0.92 + 0.16*Hash3(int32(q), int32(k), 9)
					rim[q] = s.v(polar(a, rr, y), polar(a, 1, 0.6), leaf(64*g, 83*g, 55*g), 0.2*y0*y0, 0.55)
				}
				for q := range arms {
					s.m.I = append(s.m.I, tip, rim[(q+1)%arms], rim[q])
				}
			}
			return s.m
		}
		tiers, arms := 13, 11
		for k := range tiers {
			t := float64(k) / float64(tiers-1)
			y := 0.17 + 0.78*t
			r := wide*math.Pow(1-t, 0.85) + 0.035
			for q := range arms {
				a := (float64(q)+0.5*float64(k%2)+s.span(-0.2, 0.2))*2*math.Pi/float64(arms) + float64(k)*0.4
				rr := r * s.span(0.78, 1.12)
				droop := -0.55 + 0.5*t
				d := polar(a, 1, droop).Norm()
				g := s.span(0.85, 1.15)
				n := polar(a, 0.55, 1).Norm()
				s.blade(V(0, y+0.05, 0), d, n, rr*1.12, rr*0.66, leaf(78*g, 98*g, 66*g), 0.12+0.25*y*y, 0.28, 0.95)
				// The needles hanging under the bough.
				s.blade(V(0, y+0.01, 0).Add(d.Scale(rr*0.25)), polar(a, 1, droop-0.55).Norm(), polar(a, 0.9, 0.3).Norm(), rr*0.72, rr*0.5, leaf(62*g, 80*g, 54*g), 0.12+0.25*y*y, 0.2, 0.7)
			}
		}
		s.blade(V(0, 0.9, 0), up, V(0.3, 0.6, 0.7), 0.12, 0.05, leaf(64, 100, 56), 0.35, 0.8, 1)
	case Broadleaf, JungleTree:
		base := [3]float64{104, 122, 58}
		trunk, r0, rad, spread, low := barkBrown, 0.045, 0.235, 0.20, 0.52
		if sp == JungleTree { // a tall clean trunk under a wide crown
			base = [3]float64{88, 116, 54}
			trunk, r0, rad, spread, low = barkGrey, 0.036, 0.20, 0.24, 0.70
		}
		bend := V(s.span(-0.05, 0.05), 0, s.span(-0.05, 0.05))
		s.limb([]mathx.Vec3{V(0, -0.03, 0), bend.Add(V(0, low*0.55, 0)), bend.Scale(1.6).Add(V(0, low+0.08, 0))}, r0, r0*0.55, sides, trunk)
		n := 5
		if lod == LOD2 {
			n = 3
		}
		s.crown(V(bend.X, 1-rad*0.95, bend.Z), rad, 0.86, lod, base)
		for k := range n {
			a := (float64(k) + s.span(-0.25, 0.25)) * 2 * math.Pi / float64(n)
			y := low + s.span(0.0, 0.14)
			c := polar(a, spread*s.span(0.8, 1.1), y).Add(bend)
			if lod < LOD2 {
				s.limb([]mathx.Vec3{bend.Add(V(0, low*0.72, 0)), c}, r0*0.4, r0*0.2, 4, trunk)
			}
			s.crown(c, rad*s.span(0.72, 0.95), 0.8, lod, base)
		}
	case Palm:
		lean := polar(s.r()*6.28, 0.16+0.08*s.r(), 0)
		var pts []mathx.Vec3
		cuts := []int{6, 4, 2}[lod]
		for k := range cuts + 1 {
			t := float64(k) / float64(cuts)
			pts = append(pts, lean.Scale(t*t).Add(V(0, -0.03+0.87*t, 0)))
		}
		s.limb(pts, 0.032, 0.018, sides, barkPalm)
		top := pts[len(pts)-1]
		fronds, segs := []int{11, 8, 6}[lod], []int{5, 3, 2}[lod]
		for q := range fronds {
			a := (float64(q)+s.span(-0.2, 0.2))*2*math.Pi/float64(fronds) + 0.3
			l, rise := s.span(0.30, 0.40), s.span(0.25, 0.75)
			g := s.span(0.88, 1.15)
			mat := leaf(84*g, 122*g, 46*g)
			dir := polar(a, 1, 0)
			side := V(-math.Sin(a), 0, math.Cos(a))
			at := func(t float64) mathx.Vec3 { // up, over and down
				return top.Add(dir.Scale(l * t)).Add(V(0, l*(rise*t-1.25*t*t), 0))
			}
			var l0, m0, r0 uint32
			for k := range segs + 1 {
				t := float64(k) / float64(segs)
				p := at(t)
				w := 0.062 * math.Sin(math.Pi*math.Min(1, 0.18+t*0.80)) * 1.15
				if lod == LOD0 && k%2 == 1 { // a ragged edge
					w *= 0.72
				}
				n := up.Add(dir.Scale(t * 1.1)).Norm()
				sw := 0.25 + 0.5*t
				m1 := s.v(p, n, mat, sw, 0.6+0.4*t)
				l1 := s.v(p.Add(side.Scale(w)).Add(V(0, -w*0.55, 0)), n.Add(side.Scale(0.5)), mat, sw, 0.6+0.4*t)
				r1 := s.v(p.Sub(side.Scale(w)).Add(V(0, -w*0.55, 0)), n.Sub(side.Scale(0.5)), mat, sw, 0.6+0.4*t)
				if k > 0 {
					s.m.I = append(s.m.I, m0, m1, l1, m0, l1, l0, m0, r1, m1, m0, r0, r1)
				}
				l0, m0, r0 = l1, m1, r1
			}
		}
	case Acacia:
		fork := V(s.span(-0.04, 0.04), 0.38, s.span(-0.04, 0.04))
		s.limb([]mathx.Vec3{V(0, -0.03, 0), fork}, 0.042, 0.032, sides, barkBrown)
		for k := range 3 + i {
			a := float64(k)*2*math.Pi/float64(3+i) + s.span(-0.4, 0.4)
			c := polar(a, s.span(0.24, 0.36), s.span(0.80, 0.90))
			s.limb([]mathx.Vec3{fork, fork.Lerp(c, 0.55).Add(V(0, -0.02, 0)), c}, 0.024, 0.010, max(3, sides-2), barkBrown)
			s.crown(c, s.span(0.24, 0.31), 0.30, lod, [3]float64{116, 116, 58})
		}
		s.crown(V(fork.X, 0.90, fork.Z), 0.27, 0.32, lod, [3]float64{116, 116, 58})
	case Cactus:
		green := Mat{Col: [3]uint8{86, 116, 66}, Rough: 0.75}
		if i == 0 {
			col := func(pts []mathx.Vec3, r float64) {
				s.limb(pts, r, r*0.9, sides+1, green)
				top := pts[len(pts)-1]
				s.limb([]mathx.Vec3{top, top.Add(V(0, r*0.5, 0)), top.Add(V(0, r*0.8, 0))}, r*0.9, r*0.2, sides+1, green)
			}
			col([]mathx.Vec3{V(0, -0.03, 0), V(0, 0.5, 0), V(0, 0.93, 0)}, 0.085)
			for k := range 2 {
				a := float64(k)*math.Pi + s.span(-0.4, 0.4)
				y := s.span(0.32, 0.48)
				col([]mathx.Vec3{polar(a, 0.04, y), polar(a, 0.20, y+0.02), polar(a, 0.23, y+0.10), polar(a, 0.23, y+s.span(0.24, 0.36))}, 0.055)
			}
			return s.m
		}
		// A cluster of agave blades.
		n := []int{22, 13, 8}[lod]
		for k := range n {
			a := float64(k) * 2.399
			e := 0.25 + 0.75*float64(k)/float64(n)
			d := polar(a, 1-0.55*e, 0.35+e).Norm()
			g := s.span(0.85, 1.15)
			s.blade(V(0, 0.02, 0), d, polar(a, -0.4, 1).Norm(), 0.75*s.span(0.8, 1.15), 0.15, Mat{Col: [3]uint8{uint8(104 * g), uint8(132 * g), uint8(98 * g)}, Rough: 0.6}, 0.02, 0.5, 1)
		}
	case DeadTree:
		s.branch(V(0, -0.03, 0), V(s.span(-0.1, 0.1), 1, s.span(-0.1, 0.1)).Norm(), 0.46, 0.042, []int{3, 2, 1}[lod], sides)
	case Bush:
		n := []int{4, 3, 2}[lod]
		for k := range n {
			a := float64(k) * 2.4
			s.crown(polar(a, 0.30*math.Min(1, float64(k)), 0.45-0.08*float64(k)), s.span(0.40, 0.55), 0.72, lod, [3]float64{108, 122, 62})
		}
	case Fern:
		n, segs := []int{11, 8, 6}[lod], []int{3, 2, 1}[lod]
		for k := range n {
			a := (float64(k) + s.span(-0.3, 0.3)) * 2 * math.Pi / float64(n)
			l := s.span(0.8, 1.2)
			g := s.span(0.85, 1.2)
			mat := leaf(66*g, 122*g, 44*g)
			at := func(t float64) mathx.Vec3 { return polar(a, l*t, l*(1.35*t-1.05*t*t)) }
			for q := range segs {
				t0, t1 := float64(q)/float64(segs), float64(q+1)/float64(segs)
				p0, p1 := at(t0), at(t1)
				w := 0.34 * math.Sin(math.Pi*(0.15+0.75*(t0+t1)/2))
				s.blade(p0, p1.Sub(p0).Norm(), polar(a, -0.5+t1, 1).Norm(), p1.Dist(p0)*1.25, w, mat, 0.3*t1, 0.45+0.4*t0, 0.6+0.4*t1)
			}
		}
	case Boulder:
		return boulder(11+i*3, 4-lod)
	case Spire: // leaning slabs of rock, worn into waists
		for k := range 1 + 2*(1-i) + i {
			a := float64(k)*2.2 + 0.4
			tall, r := 1.0, 0.17
			var at mathx.Vec3
			if k > 0 {
				tall, r, at = s.span(0.35, 0.62), 0.13, polar(a, 0.24, 0)
			}
			var pts []mathx.Vec3
			sides := []int{9, 7, 5}[lod]
			cuts := []int{7, 5, 3}[lod]
			var last []uint32
			lean := polar(s.r()*6.28, 0.10, 0)
			for q := range cuts + 1 {
				t := float64(q) / float64(cuts)
				pts = append(pts, at.Add(lean.Scale(t*t)).Add(V(0, -0.04+t*tall, 0)))
				w := r * (1.25 - 0.55*t) * (0.86 + 0.22*math.Sin(t*17+float64(k)*2))
				if q == cuts {
					w *= 0.55
				}
				var ring []uint32
				for x := range sides + 1 {
					b := 2 * math.Pi * float64(x%sides) / float64(sides)
					rr := w * (1 + 0.45*Noise(polar(b, 1.3, t*tall*2.4).Add(V(float64(i*9+k*5), 0, 0))))
					ring = append(ring, s.v(pts[q].Add(polar(b, rr, 0)), polar(b, 1, 0.15), stoneMat, 0, 0.6+0.4*t))
				}
				if q > 0 {
					for x := range sides {
						s.m.I = append(s.m.I, last[x], ring[x], last[x+1], last[x+1], ring[x], ring[x+1])
					}
				}
				last = ring
			}
			top := s.v(pts[cuts].Add(V(0, 0.03*tall, 0)), up, stoneMat, 0, 1)
			for x := range sides {
				s.m.I = append(s.m.I, last[x], top, last[x+1])
			}
		}
	}
	return s.m
}

// branch grows bare wood.
func (s *sprout) branch(p, d mathx.Vec3, l, r float64, depth, sides int) {
	mid := p.Add(d.Scale(l * 0.5)).Add(V(s.span(-1, 1), 0, s.span(-1, 1)).Scale(l * 0.06))
	end := p.Add(d.Scale(l))
	s.limb([]mathx.Vec3{p, mid, end}, r, r*0.5, sides, barkBurnt)
	if depth == 0 {
		return
	}
	for k := range 3 {
		a := float64(k)*2.1 + s.r()*1.5
		out := V(math.Cos(a), 0, math.Sin(a)).ProjectOnPlane(d).Norm()
		from := p.Lerp(end, 0.62+0.19*float64(k))
		s.branch(from, d.Scale(0.9).Add(out.Scale(0.75)).Norm(), l*s.span(0.5, 0.68), r*0.5, depth-1, max(3, sides-1))
	}
}

// Plant is one thing growing or lying on the ground, planet-local.
type Plant struct {
	Pos, Up mathx.Vec3
	Turn    float64
	Size    float64 // height in world units
	Wide    float64 // how wide it is for its height, 1 = as modeled
	Kind    Species
	Variant int
	Clime   Clime
}

// growth is a chance per plot of plotArea square units.
type growth struct {
	sp     Species
	p      float64
	lo, hi float64 // height
}

// treeKinds are the kinds of planetspec.Trees by its Style, after 0.
var treeKinds = [...]growth{{sp: Broadleaf, lo: 8, hi: 12.5}, {sp: Pine, lo: 8, hi: 15}, {sp: JungleTree, lo: 10, hi: 15}, {sp: Palm, lo: 9, hi: 13}, {sp: Cactus, lo: 3, hi: 6.5}, {sp: DeadTree, lo: 6, hi: 10}}

// NumTreeKinds is how many there are.
const NumTreeKinds = len(treeKinds)

// How likely a brush at its thickest makes something grow on a plot.
const (
	plantedTrees = 0.42
	placedRocks  = 0.30
)

// brushed is list with what the brushes over the direction up add to it, which
// is the first byHand of them. bare says that the last one there cleared the ground.
func brushed(list []growth, brushes []*protocol.Growth, up mathx.Vec3, radius float64, c Clime) (out []growth, byHand int, bare bool) {
	var placed []growth
	for _, b := range brushes {
		far := up.Dist(b.At) * radius / b.Size
		if far > 1 {
			continue
		}
		if b.Amount < 0 { // what comes after it grows on the bare ground
			list, placed, bare = nil, nil, true
			continue
		}
		bare = false
		thick := b.Amount * sstep(1, 0.8, far) // thinner at the rim
		switch {
		case b.Rocks:
			placed = append(placed, growth{Boulder, thick * placedRocks * 0.85, 1, 4}, growth{Spire, thick * placedRocks * 0.15, 4, 10})
		case b.Kind == 0 || int(b.Kind) > NumTreeKinds:
			sp := treeOf(c)
			sp.p = thick * plantedTrees
			placed = append(placed, sp)
		default:
			sp := treeKinds[b.Kind-1]
			sp.p = thick * plantedTrees
			placed = append(placed, sp)
		}
	}
	return append(placed, list...), len(placed), bare
}

// treeOf is the tree that suits a climate.
func treeOf(c Clime) growth {
	switch c.Biome() {
	case Volcanic:
		return treeKinds[5]
	case Ice, Tundra, Taiga:
		return treeKinds[1]
	case Savanna:
		return growth{sp: Acacia, lo: 7, hi: 10.5}
	case Desert:
		return treeKinds[4]
	case Jungle:
		return treeKinds[2]
	}
	return treeKinds[0]
}

const plotArea = 26.0

// grows lists what grows at a climate. w is the ground there, inland as in
// Surface.ground, high the height of the land 0..1.
func grows(c Clime, w weights, beach bool) []growth {
	wood := c.Wood
	if beach {
		if c.Temp > 0.60 {
			return []growth{{Palm, 0.055 + 0.10*sstep(0.4, 0.6, c.Wet), 9, 13}, {Boulder, 0.012, 1, 2.2}}
		}
		return []growth{{Boulder, 0.03, 0.9, 2.4}}
	}
	if w[2] > 0.45 && c.Ash < 0.4 { // bare rock
		return []growth{{Boulder, 0.09, 1, 3.4}, {Spire, 0.012, 5, 10}, {Pine, 0.02 * sstep(0.62, 0.45, c.Temp), 6, 9}}
	}
	switch c.Biome() {
	case Volcanic:
		return []growth{{DeadTree, 0.045, 6, 10}, {Spire, 0.022, 5, 11}, {Boulder, 0.06, 1, 3}}
	case Ice:
		return []growth{{Boulder, 0.030, 1, 3.4}, {Spire, 0.018, 3, 10}, {Pine, 0.07 * sstep(0.10, 0.22, c.Temp) * sstep(0.35, 0.6, c.Wet), 6, 11}}
	case Tundra:
		return []growth{{Bush, 0.05, 0.8, 1.5}, {Boulder, 0.045, 0.9, 2.8}, {Pine, 0.02 + 0.25*wood, 6, 10}}
	case Taiga:
		return []growth{{Pine, 0.018 + 0.28*wood, 8, 14}, {Boulder, 0.018, 0.9, 2.6}, {Bush, 0.03, 1, 1.8}}
	case Meadow:
		return []growth{{Broadleaf, 0.010 + 0.22*wood, 7, 11}, {Bush, 0.035, 1.2, 2.4}, {Boulder, 0.012, 0.9, 2.4}}
	case Forest:
		return []growth{{Broadleaf, 0.012 + 0.22*wood, 8, 12.5}, {Pine, 0.05 * wood, 10, 15}, {Bush, 0.05, 1.2, 2.6}, {Fern, 0.06 * wood, 0.8, 1.4}, {Boulder, 0.010, 0.9, 2.4}}
	case Savanna:
		return []growth{{Acacia, 0.030, 7, 10.5}, {Bush, 0.05, 1.1, 2.1}, {Boulder, 0.012, 0.9, 2.6}}
	case Desert:
		return []growth{{Cactus, 0.028, 3, 6.5}, {Bush, 0.012, 0.8, 1.4}, {Boulder, 0.026, 1, 3.4}, {Spire, 0.007, 6, 13}}
	}
	return []growth{{JungleTree, 0.02 + 0.17*wood, 10, 15}, {Palm, 0.02 + 0.07*wood, 8, 13}, {Fern, 0.06 + 0.10*wood, 1.2, 2.4}, {Bush, 0.05, 1.4, 2.8}, {Boulder, 0.008, 0.9, 2.2}}
}

// Grow lists everything that stands on the body, the same every time.
// Nothing grows in the water, on cliffs or on metal deposits.
func (s *Surface) Grow() []Plant {
	if s.kind.Gas() {
		return nil
	}
	t := s.td.Triangles
	nf := len(t) / 3
	parts := make([][]Plant, nf)
	tries := s.gap * s.gap * 0.433 / plotArea
	frames := s.frames()
	parallel(nf, func(f int) {
		n := int(tries)
		if Hash3(int32(f), 5, 77) < tries-float64(n) {
			n++
		}
		mid := s.pts[f*s.per].Norm()
		var brushes []*protocol.Growth // PD-5: what was planted or cleared by hand around here
		for i := range s.td.Growth {
			if g := &s.td.Growth[i]; mid.Dist(g.At)*s.td.Radius < g.Size+2*s.gap {
				brushes = append(brushes, g)
			}
		}
	plots:
		for i := range n {
			h := func(k int) float64 { return Hash3(int32(f), int32(i+900), int32(k)) }
			p, nrm, w, cl := s.spotAt(f, i+900)
			up := p.Norm()
			high := p.Len() - s.td.SeaLevel
			if high < 0.7 || nrm.Dot(up) < 0.86 {
				continue
			}
			for _, x := range s.ring[t[3*f]] {
				if x >= 0 && s.metal[x] && s.td.Cells[x].Scale(p.Len()).Dist(p) < 11 {
					continue plots
				}
			}
			list := grows(cl, w, w[3] > 0.6 && cl.desert() < 0.5)
			switch s.kind {
			case protocol.KindMoon:
				list = []growth{{Boulder, 0.028 + 0.05*w[2], 0.8, 3.2}}
				if s.pits != nil {
					list = []growth{{Boulder, 0.05 + 0.10*w[2], 0.7, 4.6}}
				}
			case protocol.KindMetal:
				list = nil
			}
			lush := 1 + s.td.Look.Trees
			list, byHand, bare := brushed(list, brushes, up, s.td.Radius, cl)
			if bare {
				continue
			}
			if len(frames) > 0 {
				if _, over := onPlate(frames, up); over < 2.5 {
					continue
				}
			}
			roll := h(3)
			for i, g := range list {
				if i >= byHand { // the slider for all plants leaves those alone
					g.p *= lush
				}
				if roll -= g.p; roll >= 0 {
					continue
				}
				q := h(4)
				if g.sp == Boulder { // mostly small ones
					q = math.Pow(q, 2.2)
				}
				pl := Plant{Pos: p, Up: up, Turn: h(5) * 2 * math.Pi, Size: g.lo + (g.hi-g.lo)*q, Wide: 0.85 + 0.35*h(6), Kind: g.sp, Variant: int(h(7) * FloraVariants), Clime: cl}
				if g.sp.IsRock() { // lie with the slope
					pl.Up = up.Add(nrm).Norm()
				}
				pl.Pos = p.Sub(up.Scale(0.02 * pl.Size))
				parts[f] = append(parts[f], pl)
				break
			}
		}
	})
	var out []Plant
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}
