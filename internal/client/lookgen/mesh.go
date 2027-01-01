// Package lookgen generates the models, textures and terrain of the graphics
// look test (docs/looktest). Everything is made in code: no files are loaded,
// nothing comes from an artist or a model pack. It is pure Go (no raylib), so
// it can be tested without a window; internal/client/look*.go uploads and
// draws what it returns.
package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

type vec3 = mathx.Vec3

// V is shorthand for a vector.
func V(x, y, z float64) mathx.Vec3 { return mathx.V3(x, y, z) }

// Mat is a surface material. Team surfaces multiply Col by the owner's color.
type Mat struct {
	Col   [3]uint8
	Team  bool
	Metal float32 // 0 paint, plastic, rubber; 1 bare metal
	Rough float32 // 0 mirror .. 1 chalk
	Emit  float32 // glow strength, 0 = none
}

// Vert is one vertex. Edge is 1 on a chamfer and falls to 0 a little way into
// the faces beside it: the shader wears paint off there. AO is baked ambient
// occlusion, 1 = open sky.
type Vert struct {
	P, N mathx.Vec3
	Mat  Mat
	Edge float32
	AO   float32
}

// Mesh is an indexed triangle mesh.
type Mesh struct {
	V []Vert
	I []uint32
}

// Tris is the number of triangles.
func (m *Mesh) Tris() int { return len(m.I) / 3 }

// Detail levels. LOD0 has every bolt and grille and is finely divided for the
// baked occlusion, LOD1 keeps the chamfers and the bigger fittings, LOD2 is
// the bare silhouette.
const (
	LOD0 = iota
	LOD1
	LOD2
	NumLODs
)

// Group indexes match the client's animation groups by name, see Model.
type Group int

const (
	Body Group = iota
	Base
	LegL // the thigh; the shin hangs from it
	LegR
	ShinL
	ShinR
	FootL // hangs from the shin's ankle; the bare models have it in the shin
	FootR
	LegL2 // the same of a second pair: two bots that carry something between them; see Walk.Next
	LegR2
	ShinL2
	ShinR2
	FootL2
	FootR2
	Fore // what stands on the first pair, when what they carry is the Body
	Aft  // and on the second
	Limb // a six-legged model's one leg, in three parts; see Legs
	Calf
	Claw
	Turret
	Barrel
	Turret2
	Barrel2
	Turret3
	Barrel3
	Turret4
	Barrel4
	Arm
	Rotor // four of them, each spinning about its own Pivot
	Rotor1
	Rotor2
	Rotor3
	Wheels                         // the wheels of the front axle, turning about its Pivot
	Wheels1                        // and of the back one
	Belt                           // the right track, in BeltPhases positions along one link
	BeltL     = Belt + BeltPhases  // the left one
	Rocket    = BeltL + BeltPhases // what stands on a launcher's pad, and leaves it
	NumGroups = Rocket + 1
)

// BeltPhases is how many steps a track takes to roll by one link.
const BeltPhases = 4

// Xf is a transform: p' = X*p.x + Y*p.y + Z*p.z + T.
type Xf struct{ X, Y, Z, T mathx.Vec3 }

func ident() Xf { return Xf{X: V(1, 0, 0), Y: V(0, 1, 0), Z: V(0, 0, 1)} }

func (a Xf) dir(d mathx.Vec3) mathx.Vec3 {
	return a.X.Scale(d.X).Add(a.Y.Scale(d.Y)).Add(a.Z.Scale(d.Z))
}
func (a Xf) at(p mathx.Vec3) mathx.Vec3 { return a.dir(p).Add(a.T) }

// mul applies b first, then a.
func (a Xf) mul(b Xf) Xf { return Xf{X: a.dir(b.X), Y: a.dir(b.Y), Z: a.dir(b.Z), T: a.at(b.T)} }

func move(p mathx.Vec3) Xf { x := ident(); x.T = p; return x }

func deg(d float64) (float64, float64) { r := d * math.Pi / 180; return math.Cos(r), math.Sin(r) }

func rotX(d float64) Xf {
	c, s := deg(d)
	return Xf{X: V(1, 0, 0), Y: V(0, c, s), Z: V(0, -s, c)}
}
func rotY(d float64) Xf {
	c, s := deg(d)
	return Xf{X: V(c, 0, -s), Y: V(0, 1, 0), Z: V(s, 0, c)}
}
func rotZ(d float64) Xf {
	c, s := deg(d)
	return Xf{X: V(c, s, 0), Y: V(-s, c, 0), Z: V(0, 0, 1)}
}

// builder collects shapes into one mesh per group.
type builder struct {
	lod                     int
	mat                     Mat
	xf                      Xf
	mirror                  bool // also add every shape mirrored across X = 0
	group                   Group
	out                     [NumGroups]Mesh
	bevel                   float64 // chamfer width
	wear                    float64 // how far the worn band reaches into a face
	maxLen                  float64 // longest edge at LOD0, for baked occlusion
	seen                    [NumGroups]map[vkey]uint32
	pivot                   [NumGroups]mathx.Vec3
	muzzle, nozzle, exhaust []Mark
	beltLink                float64
	legSet                  *Legs
	walk                    *Walk
	plain                   bool    // no chamfers: for the many small links of a track
	kit                     kitting // unfold.go
	half, quarter           bool    // only what is on the side of +X, or within 45 degrees of it
}

type vkey struct {
	px, py, pz, nx, ny, nz int32
	mat                    Mat
	edge                   int8
	piece                  uint8
}

func newBuilder(lod int, bevel float64) *builder {
	kit := lod&kitFlag != 0
	lod &^= kitFlag
	b := &builder{lod: lod, xf: ident(), bevel: bevel, wear: bevel * 2.2, maxLen: 0.16}
	for i := range b.seen {
		b.seen[i] = map[vkey]uint32{}
	}
	if kit {
		b.kit = kitting{on: true, joints: make([]Piece, 1)}
	}
	return b
}

// with runs f with t applied on top of the current transform.
func (b *builder) with(t Xf, f func()) {
	old := b.xf
	b.xf = old.mul(t)
	f()
	b.xf = old
}

// at runs f moved to p.
func (b *builder) at(x, y, z float64, f func()) { b.with(move(V(x, y, z)), f) }

// both runs f so that everything it adds is mirrored across X = 0 too.
func (b *builder) both(f func()) {
	old := b.mirror
	b.mirror = true
	f()
	b.mirror = old
}

func (b *builder) vertex(p, n mathx.Vec3, edge float32) uint32 {
	g := b.group
	q := func(x float64) int32 { return int32(math.Round(x * 20000)) }
	k := vkey{q(p.X), q(p.Y), q(p.Z), int32(math.Round(n.X * 500)), int32(math.Round(n.Y * 500)), int32(math.Round(n.Z * 500)), b.mat, int8(edge * 100), b.kit.piece}
	if i, ok := b.seen[g][k]; ok {
		return i
	}
	m := &b.out[g]
	m.V = append(m.V, Vert{P: p, N: n, Mat: b.mat, Edge: edge, AO: 1})
	i := uint32(len(m.V) - 1)
	b.seen[g][k] = i
	if b.kit.on {
		b.kit.of[g] = append(b.kit.of[g], b.kit.piece)
	}
	return i
}

type cv struct {
	p, n mathx.Vec3
	e    float32
}

func midcv(a, b cv) cv {
	n := a.n.Add(b.n)
	if n.LenSq() < 1e-12 {
		n = a.n
	}
	return cv{a.p.Lerp(b.p, 0.5), n.Norm(), (a.e + b.e) / 2}
}

// tri adds a triangle in local space, split until its edges are short enough.
func (b *builder) tri(x, y, z cv) {
	if b.kit.side != 2 {
		b.emit(x, y, z, b.xf, false)
	}
	if b.mirror && b.kit.side != 1 {
		b.emit(x, y, z, b.xf, true)
	}
}

func (b *builder) emit(x, y, z cv, t Xf, mir bool) {
	tr := func(c cv) cv {
		c.p, c.n = t.at(c.p), t.dir(c.n).Norm()
		if mir {
			c.p.X, c.n.X = -c.p.X, -c.n.X
		}
		return c
	}
	x, y, z = tr(x), tr(y), tr(z)
	if b.half && x.p.X+y.p.X+z.p.X < 0 || b.quarter && math.Abs(x.p.Z+y.p.Z+z.p.Z) > x.p.X+y.p.X+z.p.X {
		return
	}
	// Counter-clockwise seen from outside, whatever the transform did.
	if y.p.Sub(x.p).Cross(z.p.Sub(x.p)).Dot(x.n.Add(y.n).Add(z.n)) < 0 {
		y, z = z, y
	}
	b.split(x, y, z, 0)
}

func (b *builder) split(x, y, z cv, depth int) {
	if b.lod == LOD0 && depth < 12 {
		xy, yz, zx := x.p.Dist(y.p), y.p.Dist(z.p), z.p.Dist(x.p)
		if m := math.Max(xy, math.Max(yz, zx)); m > b.maxLen {
			switch m {
			case xy:
				c := midcv(x, y)
				b.split(x, c, z, depth+1)
				b.split(c, y, z, depth+1)
			case yz:
				c := midcv(y, z)
				b.split(x, y, c, depth+1)
				b.split(x, c, z, depth+1)
			default:
				c := midcv(z, x)
				b.split(x, y, c, depth+1)
				b.split(c, y, z, depth+1)
			}
			return
		}
	}
	if y.p.Sub(x.p).Cross(z.p.Sub(x.p)).LenSq() < 1e-16 {
		return
	}
	i, j, k := b.vertex(x.p, x.n, x.e), b.vertex(y.p, y.n, y.e), b.vertex(z.p, z.n, z.e)
	if i == j || j == k || i == k {
		return
	}
	m := &b.out[b.group]
	m.I = append(m.I, i, j, k)
}

func (b *builder) quad(p, q, r, s cv) { b.tri(p, q, r); b.tri(p, r, s) }

// hull adds a convex solid given its corners and its faces (corner indexes,
// either winding). Every edge is chamfered, and the chamfer's normals lean on
// the flat faces beside it, so edges catch the light like machined metal while
// faces stay flat.
func (b *builder) hull(pts []mathx.Vec3, faces [][]int) {
	var mid mathx.Vec3
	for _, p := range pts {
		mid = mid.Add(p)
	}
	mid = mid.Scale(1 / float64(len(pts)))
	nrm := make([]mathx.Vec3, len(faces))
	shortest := math.Inf(1)
	for i, f := range faces {
		n := pts[f[1]].Sub(pts[f[0]]).Cross(pts[f[2]].Sub(pts[f[0]])).Norm()
		if n.Dot(pts[f[0]].Sub(mid)) < 0 {
			g := make([]int, len(f))
			for j := range f {
				g[j] = f[len(f)-1-j]
			}
			faces[i], n = g, n.Scale(-1)
		}
		nrm[i] = n
		for j := range f {
			shortest = math.Min(shortest, pts[f[j]].Dist(pts[f[(j+1)%len(f)]]))
		}
	}
	bev := math.Min(b.bevel, shortest*0.22)
	if b.lod == LOD2 || b.plain {
		bev = 0
	}
	inset := func(f []int, d float64) []mathx.Vec3 {
		out := make([]mathx.Vec3, len(f))
		for j := range f {
			p := pts[f[j]]
			d0 := p.Sub(pts[f[(j+len(f)-1)%len(f)]]).Norm()
			d1 := pts[f[(j+1)%len(f)]].Sub(p).Norm()
			s := math.Max(d0.Cross(d1).Len(), 0.2)
			out[j] = p.Add(d1.Sub(d0).Scale(d / s))
		}
		return out
	}
	fan := func(ps []mathx.Vec3, n mathx.Vec3, e float32) {
		for j := 1; j+1 < len(ps); j++ {
			b.tri(cv{ps[0], n, e}, cv{ps[j], n, e}, cv{ps[j+1], n, e})
		}
	}
	rims := make([][]mathx.Vec3, len(faces))
	for i, f := range faces {
		rims[i] = inset(f, bev)
		wear := math.Min(bev+b.wear, shortest*0.42)
		if b.lod > LOD0 || b.plain || wear <= bev*1.05 || shortest < 0.05 { // too small to show a worn band
			fan(rims[i], nrm[i], 0)
			continue
		}
		in := inset(f, wear)
		for j := range f {
			k := (j + 1) % len(f)
			b.quad(cv{rims[i][j], nrm[i], 0.85}, cv{rims[i][k], nrm[i], 0.85}, cv{in[k], nrm[i], 0}, cv{in[j], nrm[i], 0})
		}
		fan(in, nrm[i], 0)
	}
	if bev == 0 {
		return
	}
	find := func(f []int, v int) int {
		for j, x := range f {
			if x == v {
				return j
			}
		}
		return -1
	}
	for i, f := range faces {
		for j := range f {
			u, w := f[j], f[(j+1)%len(f)]
			for k := i + 1; k < len(faces); k++ {
				ku, kw := find(faces[k], u), find(faces[k], w)
				if ku < 0 || kw < 0 {
					continue
				}
				b.quad(cv{rims[i][j], nrm[i], 1}, cv{rims[i][(j+1)%len(f)], nrm[i], 1}, cv{rims[k][kw], nrm[k], 1}, cv{rims[k][ku], nrm[k], 1})
			}
		}
	}
	for v := range pts {
		var c []cv
		var axis mathx.Vec3
		for i, f := range faces {
			if j := find(f, v); j >= 0 {
				c = append(c, cv{rims[i][j], nrm[i], 1})
				axis = axis.Add(nrm[i])
			}
		}
		if len(c) < 3 {
			continue
		}
		axis = axis.Norm()
		e1 := c[0].p.Sub(pts[v]).ProjectOnPlane(axis).Norm()
		e2 := axis.Cross(e1)
		ang := func(x cv) float64 { d := x.p.Sub(pts[v]); return math.Atan2(d.Dot(e2), d.Dot(e1)) }
		for i := range c { // few corners: insertion sort by angle
			for j := i; j > 0 && ang(c[j]) < ang(c[j-1]); j-- {
				c[j], c[j-1] = c[j-1], c[j]
			}
		}
		for j := 1; j+1 < len(c); j++ {
			b.tri(c[0], c[j], c[j+1])
		}
	}
}

// loft is a convex solid between two polygons with the same number of corners.
func (b *builder) loft(lo, hi []mathx.Vec3) {
	n := len(lo)
	pts := append(append([]mathx.Vec3{}, lo...), hi...)
	faces := [][]int{{}, {}}
	for i := range n {
		faces[0] = append(faces[0], i)
		faces[1] = append(faces[1], n+i)
		j := (i + 1) % n
		faces = append(faces, []int{i, j, n + j, n + i})
	}
	b.hull(pts, faces)
}

// box is a chamfered box centered at (x, y, z).
func (b *builder) box(x, y, z, sx, sy, sz float64) { b.taper(x, y, z, sx, sy, sz, 1, 1, 0) }

// taper is a box whose top is scaled by (tx, tz) and shifted by shift in z.
func (b *builder) taper(x, y, z, sx, sy, sz, tx, tz, shift float64) {
	sx, sy, sz = sx/2, sy/2, sz/2
	r := func(yy, kx, kz, dz float64) []mathx.Vec3 {
		return []mathx.Vec3{V(x-sx*kx, yy, z-sz*kz+dz), V(x+sx*kx, yy, z-sz*kz+dz), V(x+sx*kx, yy, z+sz*kz+dz), V(x-sx*kx, yy, z+sz*kz+dz)}
	}
	b.loft(r(y-sy, 1, 1, 0), r(y+sy, tx, tz, shift))
}

// slab extrudes a convex outline in (z, y) from x0 to x1: a side profile.
func (b *builder) slab(x0, x1 float64, zy ...[2]float64) {
	var a, c []mathx.Vec3
	for _, p := range zy {
		a, c = append(a, V(x0, p[1], p[0])), append(c, V(x1, p[1], p[0]))
	}
	b.loft(a, c)
}

// plan extrudes a convex outline in (x, z) from y0 to y1, the top scaled by k
// about (cx, cz).
func (b *builder) plan(y0, y1, k, cx, cz float64, xz ...[2]float64) {
	var a, c []mathx.Vec3
	for _, p := range xz {
		a = append(a, V(p[0], y0, p[1]))
		c = append(c, V(cx+(p[0]-cx)*k, y1, cz+(p[1]-cz)*k))
	}
	b.loft(a, c)
}

// segs is the number of sides of a round shape at this detail level.
func (b *builder) segs(n int) int {
	switch b.lod {
	case LOD1:
		return max(6, n/2)
	case LOD2:
		return max(5, n/4)
	}
	return n
}

// lathe spins a profile of (radius, height) points around +Y. Sharp profile
// corners are chamfered like hull's.
func (b *builder) lathe(n int, prof ...[2]float64) {
	n = b.segs(n)
	type sec struct {
		p [2]float64
		n [2]float64
		e float32
	}
	segN := func(i int) [2]float64 { // outward normal of segment i -> i+1 (profile runs bottom to top)
		dr, dy := prof[i+1][0]-prof[i][0], prof[i+1][1]-prof[i][1]
		l := math.Hypot(dr, dy)
		if l == 0 {
			return [2]float64{1, 0}
		}
		return [2]float64{dy / l, -dr / l}
	}
	var s []sec
	last := len(prof) - 1
	for i := range prof {
		switch {
		case i == 0:
			s = append(s, sec{prof[0], segN(0), 0})
		case i == last:
			s = append(s, sec{prof[last], segN(last - 1), 0})
		default:
			n0, n1 := segN(i-1), segN(i)
			dot := n0[0]*n1[0] + n0[1]*n1[1]
			if dot > 0.8 { // a gentle bend: round it off
				m := [2]float64{n0[0] + n1[0], n0[1] + n1[1]}
				l := math.Hypot(m[0], m[1])
				s = append(s, sec{prof[i], [2]float64{m[0] / l, m[1] / l}, 0})
				continue
			}
			back := math.Hypot(prof[i][0]-prof[i-1][0], prof[i][1]-prof[i-1][1])
			fwd := math.Hypot(prof[i+1][0]-prof[i][0], prof[i+1][1]-prof[i][1])
			d := math.Min(b.bevel, math.Min(back, fwd)*0.3)
			if b.lod == LOD2 {
				d = 0
			}
			lerp := func(a, c [2]float64, t float64) [2]float64 {
				return [2]float64{a[0] + (c[0]-a[0])*t, a[1] + (c[1]-a[1])*t}
			}
			e := float32(1)
			if n0[0]*n1[1]-n0[1]*n1[0] < 0 { // an inside corner collects dirt, not wear
				e = 0
			}
			s = append(s, sec{lerp(prof[i], prof[i-1], d/math.Max(back, 1e-9)), n0, e}, sec{lerp(prof[i], prof[i+1], d/math.Max(fwd, 1e-9)), n1, e})
		}
	}
	// Wear stays near the edges: a long face between two of them is clean in
	// the middle.
	if b.lod == LOD0 {
		var t []sec
		for i := range s {
			t = append(t, s[i])
			if i+1 == len(s) || s[i].e+s[i+1].e == 0 || s[i].n != s[i+1].n {
				continue
			}
			l := math.Hypot(s[i+1].p[0]-s[i].p[0], s[i+1].p[1]-s[i].p[1])
			if l < 2.4*b.wear {
				continue
			}
			k := b.wear / l
			mid := func(f float64) sec {
				return sec{[2]float64{s[i].p[0] + (s[i+1].p[0]-s[i].p[0])*f, s[i].p[1] + (s[i+1].p[1]-s[i].p[1])*f}, s[i].n, 0}
			}
			t = append(t, mid(k), mid(1-k))
		}
		s = t
	}
	pt := func(q sec, k int) cv {
		a := 2 * math.Pi * float64(k) / float64(n)
		c, sn := math.Cos(a), math.Sin(a)
		return cv{V(q.p[0]*c, q.p[1], q.p[0]*sn), V(q.n[0]*c, q.n[1], q.n[0]*sn), q.e}
	}
	for i := 0; i+1 < len(s); i++ {
		if s[i].p == s[i+1].p {
			continue
		}
		for k := range n {
			b.quad(pt(s[i], k), pt(s[i], k+1), pt(s[i+1], k+1), pt(s[i+1], k))
		}
	}
}

// disc is a capped cylinder along +Y from y = 0 to h.
func (b *builder) disc(n int, r, h float64) {
	b.lathe(n, [2]float64{0, 0}, [2]float64{r, 0}, [2]float64{r, h}, [2]float64{0, h})
}

// rod is a cylinder from p to q.
func (b *builder) rod(n int, r float64, p, q mathx.Vec3) {
	d := q.Sub(p)
	l := d.Len()
	if l == 0 {
		return
	}
	y := d.Scale(1 / l)
	x := y.AnyPerp().Norm()
	b.with(Xf{X: x, Y: y, Z: x.Cross(y), T: p}, func() { b.disc(n, r, l) })
}

// pipe is a chain of rods with ball joints.
func (b *builder) pipe(n int, r float64, pts ...mathx.Vec3) {
	for i := 0; i+1 < len(pts); i++ {
		b.rod(n, r, pts[i], pts[i+1])
		if i > 0 && b.lod == LOD0 {
			b.at(pts[i].X, pts[i].Y, pts[i].Z, func() { b.ball(n, r*1.02) })
		}
	}
}

// ball is a sphere of radius r.
func (b *builder) ball(n int, r float64) {
	var prof [][2]float64
	k := max(4, b.segs(n)/2)
	for i := 0; i <= k; i++ {
		a := math.Pi * (float64(i)/float64(k) - 0.5)
		prof = append(prof, [2]float64{r * math.Cos(a), r * math.Sin(a)})
	}
	prof[0][0], prof[k][0] = 0, 0
	b.lathe(n, prof...)
}

// bolt is a small hexagonal bolt head standing on local +Y.
func (b *builder) bolt(x, y, z, r float64) {
	if b.lod > LOD0 {
		return
	}
	b.at(x, y, z, func() { b.disc(6, r, r*0.7) })
}
