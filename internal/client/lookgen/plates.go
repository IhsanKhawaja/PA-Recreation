package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Platforms (PD-5): the metal plates that a planet's designer stood on it. The
// ground is drawn as it is without them, and each plate is a mesh of its own
// over it, so its edges are straight and its top is level. Raise then makes the
// ground that everything stands on the plate's.

// natural is td without its platforms.
func natural(td protocol.TerrainData) protocol.TerrainData {
	if td.Ground == nil {
		return td
	}
	td.Heights = td.Ground
	td.Water = make([]bool, len(td.Ground))
	for i, h := range td.Ground {
		td.Water[i] = h < td.SeaLevel
	}
	return td
}

// plateFrame turns between directions and a platform's own coordinates.
type plateFrame struct {
	p          *protocol.Platform
	ex, ez     mathx.Vec3
	radius     float64
	near, high float64 // cosine of its reach
}

func newPlateFrame(p *protocol.Platform, radius float64) plateFrame {
	north := V(0, 1, 0).ProjectOnPlane(p.At)
	if north.Len() < 1e-6 {
		north = p.At.AnyPerp()
	}
	north = north.Norm()
	east := north.Cross(p.At)
	s, c := math.Sincos(p.Turn)
	reach := p.Size * math.Sqrt2
	for _, long := range p.Ramps {
		if long > 0 {
			reach = math.Max(reach, math.Hypot(p.Size+long, p.Half))
		}
	}
	return plateFrame{p: p, radius: radius, near: math.Cos(math.Min((reach+12)/radius, math.Pi)),
		ez: north.Scale(c).Add(east.Scale(s)), ex: east.Scale(c).Sub(north.Scale(s))}
}

// place is where the direction d is, false if it is far away.
func (f *plateFrame) place(d mathx.Vec3) (x, z float64, ok bool) {
	dot := d.Dot(f.p.At)
	if dot < f.near {
		return 0, 0, false
	}
	t := d.Sub(f.p.At.Scale(dot))
	l := t.Len()
	if l < 1e-12 {
		return 0, 0, true
	}
	far := math.Acos(mathx.Clamp(dot, -1, 1)) * f.radius / l
	return t.Dot(f.ex) * far, t.Dot(f.ez) * far, true
}

// dir is the direction of (x, z).
func (f *plateFrame) dir(x, z float64) mathx.Vec3 {
	far := math.Hypot(x, z)
	if far < 1e-9 {
		return f.p.At
	}
	s, c := math.Sincos(far / f.radius)
	return f.p.At.Scale(c).Add(f.ex.Scale(x / far * s)).Add(f.ez.Scale(z / far * s)).Norm()
}

func (s *Surface) frames() []plateFrame {
	out := make([]plateFrame, len(s.td.Platforms))
	for i := range out {
		out[i] = newPlateFrame(&s.td.Platforms[i], s.td.Radius)
	}
	return out
}

// onPlate is the height of the platform or ramp over the direction d, if there
// is one, and how far d is beyond the edge of the nearest.
func onPlate(frames []plateFrame, d mathx.Vec3) (h, over float64) {
	over = math.Inf(1)
	for i := range frames {
		f := &frames[i]
		x, z, ok := f.place(d)
		if !ok {
			continue
		}
		if o := f.p.Over(x, z); o <= 0 {
			h, over = math.Max(h, f.p.Top), math.Min(over, o)
		} else if r, on := f.p.Ramp(x, z); on {
			h, over = math.Max(h, r), 0
		} else {
			over = math.Min(over, o)
		}
	}
	return h, over
}

// Raise puts what is stood on, but not what Build made, on the platforms. It
// comes after Build and Grow.
func (s *Surface) Raise() {
	frames := s.frames()
	if len(frames) == 0 {
		return
	}
	s.plated = make([]bool, len(s.td.Triangles)/3)
	parallel(len(s.plated), func(f int) {
		mid := s.pts[f*s.per].Norm()
		var near []plateFrame
		for _, x := range frames {
			if mid.Dot(x.p.At) >= math.Cos(math.Min(math.Acos(mathx.Clamp(x.near, -1, 1))+2*s.gap/s.td.Radius, math.Pi)) {
				near = append(near, x)
			}
		}
		if near == nil {
			return
		}
		for o := f * s.per; o < (f+1)*s.per; o++ {
			d := s.pts[o].Norm()
			if h, over := onPlate(near, d); h > s.pts[o].Len() {
				s.pts[o], s.plated[f] = d.Scale(h), true
			} else if over < 1 {
				s.plated[f] = true
			}
		}
	})
}

// Parts of a platform, in the third number of a vertex's Clime; the first two
// are where on that part it is, in world units, the fourth how far from its edge.
const (
	plateTop = iota
	plateWall
	plateRamp
)

type plateMesh struct {
	p   Patch
	loc *geo.Locator
	f   *plateFrame
	tri int32
}

func (m *plateMesh) vertex(p, n mathx.Vec3, u, v, part, edge float64) uint16 {
	q := &m.p
	q.Pos = append(q.Pos, float32(p.X), float32(p.Y), float32(p.Z))
	q.Nrm = append(q.Nrm, float32(n.X), float32(n.Y), float32(n.Z))
	q.Mix = append(q.Mix, 0, 0, 0, 0)
	q.Aux = append(q.Aux, 1, 1)
	q.Clime = append(q.Clime, float32(u), float32(v), float32(part), float32(edge))
	m.tri, _ = m.loc.TriangleFrom(p.Norm(), m.loc.Nearest(p.Norm()))
	q.Tri = append(q.Tri, m.tri)
	return uint16(len(q.Pos)/3 - 1)
}

// quad joins four corners, facing the way of n.
func (m *plateMesh) quad(a, b, c, d uint16, n mathx.Vec3) {
	at := func(i uint16) mathx.Vec3 {
		return V(float64(m.p.Pos[3*int(i)]), float64(m.p.Pos[3*int(i)+1]), float64(m.p.Pos[3*int(i)+2]))
	}
	t := func(a, b, c uint16) {
		area := at(b).Sub(at(a)).Cross(at(c).Sub(at(a)))
		if area.LenSq() < 1e-9 {
			return
		}
		if area.Dot(n) < 0 {
			b, c = c, b
		}
		m.p.Idx = append(m.p.Idx, a, b, c)
	}
	t(a, b, c)
	t(a, c, d)
}

// plateStep is about how long the edges of a platform's triangles are: short
// enough for its top to bend with the planet.
const plateStep = 11.0

const plateBevel = 0.9

// Plates are the platforms, one patch each.
func (s *Surface) Plates() []Patch {
	var out []Patch
	for i, f := range s.frames() {
		m := &plateMesh{loc: s.loc, f: &f}
		m.p.Bary = [][2]float32{{0, 0}}
		// Where two are flush, one is a hair higher, or they would flicker.
		s.plateBody(m, 0.03*float64(i%8))
		for side, long := range f.p.Ramps {
			if long > 0 {
				s.plateSlope(m, side, long, 0.02+0.03*float64(i%8))
			}
		}
		p := m.p
		p.Center = f.p.At.Scale(f.p.Top)
		for v := 0; v < len(p.Pos); v += 3 {
			p.Radius = math.Max(p.Radius, V(float64(p.Pos[v]), float64(p.Pos[v+1]), float64(p.Pos[v+2])).Dist(p.Center))
		}
		out = append(out, p)
	}
	return out
}

// foot is how deep a wall at the direction d goes: into the ground, or a little
// way under the sea.
func (s *Surface) foot(d mathx.Vec3) float64 {
	return math.Max(s.loc.Interpolate(d, s.td.Heights), s.td.SeaLevel-14) - 7
}

// plateBody is the top, its bevel and the wall around it.
func (s *Surface) plateBody(m *plateMesh, lift float64) {
	f := m.f
	p, top := f.p, f.p.Top+lift
	in := p.Size - plateBevel
	// rim is the edge at k of n, in from it by d.
	n := 4 * int(math.Ceil(2*p.Size/plateStep))
	if p.Round {
		n = max(24, int(math.Ceil(2*math.Pi*p.Size/plateStep)))
	}
	rim := func(k int, size float64) (x, z float64) {
		if p.Round {
			sn, c := math.Sincos(2 * math.Pi * float64(k) / float64(n))
			return size * sn, size * c
		}
		side, t := k/(n/4)%4, float64(k%(n/4))/float64(n/4)*2-1
		switch side {
		case 0:
			return size * t, size
		case 1:
			return size, -size * t
		case 2:
			return -size * t, -size
		}
		return -size, size * t
	}
	// The top: rings from the middle out.
	rings := int(math.Ceil(in / plateStep))
	var last []uint16
	for r := 0; r <= rings; r++ {
		size := in * float64(r) / float64(rings)
		row := make([]uint16, n+1)
		for k := range row {
			x, z := rim(k, size)
			d := f.dir(x, z)
			row[k] = m.vertex(d.Scale(top), d, x, z, plateTop, p.Size-size)
		}
		if r > 0 {
			for k := range n {
				m.quad(last[k], last[k+1], row[k+1], row[k], p.At)
			}
		}
		last = row
	}
	along := 0.0
	var px, pz float64
	var bev, low [2]uint16
	for k := 0; k <= n; k++ {
		x, z := rim(k, p.Size)
		ix, iz := rim(k, in)
		if k > 0 {
			along += math.Hypot(x-px, z-pz)
		}
		px, pz = x, z
		// A wall faces straight out. At a corner it ends and another begins.
		var ox, oz float64
		if p.Round {
			ox, oz = x/p.Size, z/p.Size
		}
		face := func(side int) (float64, float64) {
			return [4]float64{0, 1, 0, -1}[side%4], [4]float64{1, 0, -1, 0}[side%4]
		}
		each := n / 4
		for pass := range 2 { // the end of the piece before k, the begin of the one after
			if pass == 0 && k == 0 || pass == 1 && k == n {
				continue
			}
			if !p.Round {
				ox, oz = face((k - 1 + pass) / each)
			}
			d, di := f.dir(x, z), f.dir(ix, iz)
			out := f.ex.Scale(ox).Add(f.ez.Scale(oz)).ProjectOnPlane(d).Norm()
			slant := out.Add(d).Norm()
			a := m.vertex(di.Scale(top), slant, ix, iz, plateTop, plateBevel)
			b := m.vertex(d.Scale(top-plateBevel), slant, x, z, plateTop, 0)
			c := m.vertex(d.Scale(top-plateBevel), out, along, 0, plateWall, 0)
			foot := math.Min(s.foot(d), top-2)
			e := m.vertex(d.Scale(foot), out, along, top-foot, plateWall, top-foot)
			if pass == 0 {
				m.quad(bev[0], bev[1], b, a, slant)
				m.quad(low[0], low[1], e, c, out)
			} else {
				bev, low = [2]uint16{a, b}, [2]uint16{c, e}
			}
		}
	}
}

// plateSlope is the ramp on one side, from inside the plate's edge to a little
// under the ground at its end.
func (s *Surface) plateSlope(m *plateMesh, side int, long, lift float64) {
	f, p := m.f, m.f.p
	at := func(out, across float64) (x, z float64) { // RampPlace the other way
		switch side {
		case 0:
			return across, out
		case 1:
			return out, -across
		case 2:
			return -across, -out
		}
		return -out, across
	}
	end := p.Size + long + 5
	nl, nw := max(2, int(math.Ceil((long+5)/plateStep))), max(2, int(math.Ceil(2*p.Half/plateStep)))
	start := func(across float64) float64 {
		if p.Round {
			return math.Sqrt(math.Max(p.Size*p.Size-across*across, 0)) - 1
		}
		return p.Size - 0.5
	}
	height := func(out float64) float64 {
		return p.Top + lift - math.Max(0, out-p.Size)*protocol.RampGrade
	}
	point := func(i, j int, w float64) (float64, float64, mathx.Vec3, float64) { // row i, column j; w narrows it
		across := (float64(j)/float64(nw)*2 - 1) * (p.Half - w)
		from := start(across)
		out := from + (end-from)*float64(i)/float64(nl)
		x, z := at(out, across)
		return out, across, f.dir(x, z), height(out)
	}
	var last []uint16
	for i := range nl + 1 {
		row := make([]uint16, nw+1)
		for j := range row {
			out, across, d, h := point(i, j, 0)
			ahead, _, dn, hn := point(min(i+1, nl), j, 0)
			back, _, db, hb := point(max(i-1, 0), j, 0)
			_, _ = ahead, back
			x0, z0 := at(0, 1)
			sideways := f.ex.Scale(x0).Add(f.ez.Scale(z0))
			n := dn.Scale(hn).Sub(db.Scale(hb)).Cross(sideways).Norm()
			if n.Dot(d) < 0 {
				n = n.Scale(-1)
			}
			row[j] = m.vertex(d.Scale(h), n, across, out-p.Size, plateRamp, p.Half-math.Abs(across))
		}
		if i > 0 {
			for j := range nw {
				m.quad(last[j], last[j+1], row[j+1], row[j], p.At)
			}
		}
		last = row
	}
	for _, j := range []int{0, nw} { // the walls beside it
		var up, low uint16
		x0, z0 := at(0, float64(2*j/nw-1))
		n := f.ex.Scale(x0).Add(f.ez.Scale(z0))
		for i := range nl + 1 {
			out, _, d, h := point(i, j, 0)
			foot := math.Min(s.foot(d), h-1)
			a := m.vertex(d.Scale(h), n, out, 0, plateWall, 0)
			b := m.vertex(d.Scale(foot), n, out, h-foot, plateWall, h-foot)
			if i > 0 {
				m.quad(up, low, b, a, n)
			}
			up, low = a, b
		}
	}
}
