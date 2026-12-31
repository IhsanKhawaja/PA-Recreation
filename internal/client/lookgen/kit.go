package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The kit: fittings the models share, so an army looks like it came out of
// the same factories.

var (
	hullGrey  = Mat{Col: [3]uint8{186, 190, 194}, Metal: 0, Rough: 0.5}
	solar     = Mat{Col: [3]uint8{16, 30, 78}, Metal: 0.35, Rough: 0.16}
	deck      = Mat{Col: [3]uint8{92, 95, 98}, Metal: 0, Rough: 0.8}
	foil      = Mat{Col: [3]uint8{214, 158, 72}, Metal: 1, Rough: 0.3}
	engineHot = Mat{Col: [3]uint8{255, 150, 66}, Rough: 0.4, Emit: 7}
	engineIon = Mat{Col: [3]uint8{96, 172, 255}, Rough: 0.4, Emit: 7}
	ore       = Mat{Col: [3]uint8{206, 196, 176}, Metal: 1, Rough: 0.3}
)

func flipX() Xf { return Xf{X: V(-1, 0, 0), Y: V(0, 1, 0), Z: V(0, 0, 1)} }
func grow(k float64) Xf {
	return Xf{X: V(k, 0, 0), Y: V(0, k, 0), Z: V(0, 0, k)}
}

func (b *builder) spot(x, y, z float64) Mark { return Mark{b.group, b.xf.at(V(x, y, z))} }

// The marks: a mirrored one counts on both sides.
func (b *builder) mark(list *[]Mark, x, y, z float64) {
	s := b.spot(x, y, z)
	*list = append(*list, s)
	if b.mirror {
		s.P.X = -s.P.X
		*list = append(*list, s)
	}
}
func (b *builder) muzzleAt(x, y, z float64)  { b.mark(&b.muzzle, x, y, z) }
func (b *builder) nozzleAt(x, y, z float64)  { b.mark(&b.nozzle, x, y, z) }
func (b *builder) exhaustAt(x, y, z float64) { b.mark(&b.exhaust, x, y, z) }

func (b *builder) in(g Group, f func()) {
	old := b.group
	b.group = g
	f()
	b.group = old
}

// fine and some gate small fittings by detail level.
func (b *builder) fine() bool { return b.lod == LOD0 }
func (b *builder) some() bool { return b.lod < LOD2 }

// cylX is a cylinder lying across X, centered at (x, y, z).
func (b *builder) cylX(n int, x, y, z, r, l float64) {
	b.with(move(V(x-l/2, y, z)).mul(rotZ(-90)), func() { b.disc(n, r, l) })
}

// ahead runs f with +Y pointing forward (+Z) from (x, y, z).
func (b *builder) ahead(x, y, z float64, f func()) { b.with(move(V(x, y, z)).mul(rotX(90)), f) }

// astern runs f with +Y pointing back (-Z) from (x, y, z).
func (b *builder) astern(x, y, z float64, f func()) { b.with(move(V(x, y, z)).mul(rotX(-90)), f) }

// band is a raised ring around +Y: radius r, height h, standing t proud.
func (b *builder) band(n int, r, y, h, t float64) {
	b.at(0, y, 0, func() {
		b.lathe(n, [2]float64{r * 0.98, 0}, [2]float64{r + t, h * 0.08}, [2]float64{r + t, h * 0.92}, [2]float64{r * 0.98, h})
	})
}

// bolts puts a bolt at each corner of a w x d plate lying at y.
func (b *builder) bolts(x, y, z, w, d, r float64) {
	if !b.fine() {
		return
	}
	old := b.mat
	b.mat = steel
	for _, sx := range []float64{-1, 1} {
		for _, sz := range []float64{-1, 1} {
			b.bolt(x+sx*w/2, y, z+sz*d/2, r)
		}
	}
	b.mat = old
}

// vent is a recessed grille lying at y, slats across X.
func (b *builder) vent(x, y, z, w, d float64) {
	if !b.some() {
		return
	}
	old := b.mat
	b.mat = dark
	b.box(x, y, z, w, 0.02, d)
	b.mat = black
	b.box(x, y+0.006, z, w*0.9, 0.012, d*0.88)
	if b.fine() {
		b.mat = gunmetal
		n := max(3, int(d*0.88/0.03))
		for i := range n {
			b.with(move(V(x, y+0.014, z+d*0.88*((float64(i)+0.5)/float64(n)-0.5))).mul(rotX(32)), func() { b.box(0, 0, 0, w*0.88, 0.005, 0.02) })
		}
	}
	b.mat = old
}

// whip is a thin antenna with a base.
func (b *builder) whip(x, y, z, h float64) {
	if !b.some() {
		return
	}
	old := b.mat
	b.fold(Joint{At: V(x, y+0.02, z), Axis: V(1, 0, 0), Fold: -86, From: 0.72, Till: 0.9}, func() {
		b.mat = black
		b.rod(6, 0.012, V(x, y, z), V(x, y+0.06, z))
		b.rod(5, 0.0048, V(x, y+0.06, z), V(x+0.015*sign(x), y+h, z-h*0.22))
	})
	b.mat = old
}

// umbrella is a dish that is folded to the share k of its width until it opens.
func (b *builder) umbrella(r, k, from, till float64) {
	b.fold(Joint{Shrink: V(k, 1.5, k), From: from, Till: till}, func() { b.dish(r) })
}

func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	return 1
}

// lamp is a round light facing +Z.
func (b *builder) lamp(x, y, z, r float64, m Mat) {
	old := b.mat
	b.ahead(x, y, z, func() {
		b.mat = dark
		b.lathe(16, [2]float64{0, 0}, [2]float64{r * 1.35, 0}, [2]float64{r * 1.35, r * 0.8}, [2]float64{r, r * 0.8}, [2]float64{r, r * 0.5})
		b.mat = m
		b.disc(14, r, r*0.55)
	})
	b.mat = old
}

// ram is a hydraulic cylinder from p to q, the shiny rod at q.
func (b *builder) ram(r float64, p, q mathx.Vec3) {
	if !b.some() {
		return
	}
	old := b.mat
	b.mat = dark
	b.rod(10, r, p, p.Lerp(q, 0.58))
	b.mat = steel
	b.rod(10, r*0.62, p.Lerp(q, 0.5), q)
	b.mat = old
}

// emitter is a build nozzle pointing along +Y, about 4r long, marked as the
// start of a build beam.
func (b *builder) emitter(r float64) {
	old := b.mat
	b.mat = gunmetal
	b.lathe(18, [2]float64{0, 0}, [2]float64{r * 0.8, 0}, [2]float64{r, r * 0.3}, [2]float64{r, r * 1.5}, [2]float64{r * 0.62, r * 2.8}, [2]float64{0, r * 2.8})
	b.mat = glowBuild
	b.at(0, r*2.75, 0, func() { b.ball(14, r*0.66) })
	b.band(18, r, r*0.65, r*0.32, r*0.07)
	if b.fine() {
		b.mat = hazard
		for i := range 3 {
			b.with(rotY(float64(i)*120), func() {
				b.with(move(V(r*0.95, r*2.1, 0)).mul(rotZ(14)), func() { b.box(0, 0, 0, r*0.16, r*2.2, r*0.34) })
			})
		}
	}
	b.nozzleAt(0, r*3.2, 0)
	b.mat = old
}

// gun is a cannon barrel along +Y: length l, bore radius r, with a jacket, a
// muzzle brake, and energy rings when lit. It marks its muzzle.
func (b *builder) gun(r, l float64, lit bool) {
	old := b.mat
	b.mat = gunmetal
	if !b.some() {
		b.lathe(20, [2]float64{r * 1.4, 0}, [2]float64{r, l * 0.4}, [2]float64{r, l * 0.86}, [2]float64{r * 1.35, l * 0.86}, [2]float64{r * 1.35, l}, [2]float64{0, l})
	} else {
		b.lathe(22, [2]float64{r * 1.7, 0}, [2]float64{r * 1.7, l * 0.12}, [2]float64{r * 1.35, l * 0.16}, [2]float64{r * 1.25, l * 0.4},
			[2]float64{r, l * 0.44}, [2]float64{r, l * 0.82})
		b.mat = dark
		b.lathe(22, [2]float64{r, l * 0.8}, [2]float64{r * 1.42, l * 0.815}, [2]float64{r * 1.42, l * 0.865}, [2]float64{r * 1.05, l * 0.87},
			[2]float64{r * 1.05, l * 0.9}, [2]float64{r * 1.42, l * 0.905}, [2]float64{r * 1.42, l * 0.99}, [2]float64{r * 0.72, l})
		b.mat = black
		b.lathe(22, [2]float64{r * 0.72, l}, [2]float64{r * 0.68, l * 0.93}, [2]float64{0, l * 0.93})
		if lit {
			for i := range 3 {
				b.mat = glow
				b.band(22, r*1.25, l*(0.2+0.06*float64(i)), l*0.022, r*0.12)
			}
		}
	}
	b.muzzleAt(0, l*1.02, 0)
	b.mat = old
}

// tube is a missile or launch tube along +Y with a warhead showing.
func (b *builder) tube(r, l float64, tip Mat) {
	old := b.mat
	b.mat = dark
	b.lathe(18, [2]float64{0, 0}, [2]float64{r * 0.9, 0}, [2]float64{r, r * 0.3}, [2]float64{r, l - r*0.3}, [2]float64{r * 1.1, l - r*0.25}, [2]float64{r * 1.1, l},
		[2]float64{r * 0.84, l}, [2]float64{r * 0.8, l - r*0.7}, [2]float64{0, l - r*0.7})
	if b.some() {
		b.mat = tip
		b.at(0, l-r*0.7, 0, func() {
			b.lathe(14, [2]float64{r * 0.6, 0}, [2]float64{r * 0.55, r * 0.3}, [2]float64{r * 0.3, r * 0.75}, [2]float64{0, r * 0.9})
		})
		b.mat = hazard
		b.band(18, r, l*0.3, r*0.3, r*0.03)
	}
	b.muzzleAt(0, l+r*0.4, 0)
	b.mat = old
}

// engine is a jet or rocket nozzle along +Y with a hot core.
func (b *builder) engine(r, l float64, hot Mat) {
	old := b.mat
	b.mat = gunmetal
	b.lathe(22, [2]float64{0, 0}, [2]float64{r * 0.8, 0}, [2]float64{r * 0.96, l * 0.2}, [2]float64{r, l * 0.5}, [2]float64{r * 0.86, l},
		[2]float64{r * 0.74, l}, [2]float64{r * 0.7, l * 0.6}, [2]float64{0, l * 0.6})
	b.mat = hot
	b.at(0, l*0.58, 0, func() { b.disc(18, r*0.62, l*0.05) })
	if b.fine() {
		b.mat = dark
		for i := range 8 {
			b.with(rotY(float64(i)*45), func() { b.box(r*0.92, l*0.72, 0, r*0.1, l*0.42, r*0.12) })
		}
	}
	b.exhaustAt(0, l, 0)
	b.mat = old
}

// plinth is the deep footing under a round building, so it sits on slopes.
func (b *builder) plinth(r float64) {
	b.mat = concrete
	b.lathe(36, [2]float64{0, -0.22}, [2]float64{r, -0.22}, [2]float64{r * 0.985, 0.03}, [2]float64{r * 0.94, 0.06}, [2]float64{0, 0.06})
}

// slabFoot is the same under a square building.
func (b *builder) slabFoot(w, d float64) {
	b.mat = concrete
	b.taper(0, -0.07, 0, w, 0.28, d, 0.97, 0.97, 0)
}

// round runs f n times around +Y.
func (b *builder) round(n int, f func(i int)) {
	for i := range n {
		b.with(rotY(360*float64(i)/float64(n)), func() { f(i) })
	}
}

// ladder climbs from y0 to y1, facing +Z.
func (b *builder) ladder(x, y0, y1, z, w float64) {
	if !b.fine() {
		return
	}
	old := b.mat
	b.mat = hazard
	for _, s := range []float64{-0.5, 0.5} {
		b.rod(6, 0.006, V(x+s*w, y0, z), V(x+s*w, y1, z))
	}
	for y := y0 + 0.04; y < y1; y += 0.06 {
		b.rod(5, 0.0045, V(x-w/2, y, z), V(x+w/2, y, z))
	}
	b.mat = old
}

// rail is a safety rail along the given points.
func (b *builder) rail(h float64, pts ...mathx.Vec3) {
	if !b.fine() {
		return
	}
	old := b.mat
	b.mat = hazard
	up := V(0, h, 0)
	for i, p := range pts {
		b.rod(5, 0.005, p, p.Add(up))
		if i+1 < len(pts) {
			q := pts[i+1]
			b.rod(5, 0.005, p.Add(up), q.Add(up))
			b.rod(5, 0.0035, p.Add(up.Scale(0.5)), q.Add(up.Scale(0.5)))
			m := p.Lerp(q, 0.5)
			b.rod(5, 0.004, m, m.Add(up))
		}
	}
	b.mat = old
}

// stripes paints n hazard stripes along X at (y, z), w wide in all.
func (b *builder) stripes(x, y, z, w, h, t float64, n int) {
	if !b.some() {
		return
	}
	old := b.mat
	for i := range n {
		b.mat = hazard
		if i%2 == 1 {
			b.mat = black
		}
		b.box(x-w/2+w*(float64(i)+0.5)/float64(n), y, z, w/float64(n), h, t)
	}
	b.mat = old
}

// dish is a radar dish opening along +Y.
func (b *builder) dish(r float64) {
	old := b.mat
	b.mat = armor
	b.lathe(26, [2]float64{r * 0.08, 0}, [2]float64{r * 0.5, r * 0.1}, [2]float64{r, r * 0.42}, [2]float64{r * 0.96, r * 0.46}, [2]float64{r * 0.46, r * 0.17}, [2]float64{0, r * 0.12})
	if b.some() {
		b.mat = gunmetal
		b.rod(6, r*0.05, V(0, r*0.1, 0), V(0, r*0.75, 0))
		for i := range 3 {
			b.with(rotY(float64(i)*120), func() { b.rod(5, r*0.025, V(r*0.8, r*0.34, 0), V(0, r*0.72, 0)) })
		}
		b.mat = glowRed
		b.at(0, r*0.78, 0, func() { b.ball(8, r*0.07) })
	}
	b.mat = old
}

// legs runs f for the right leg, then mirrored for the left.
func (b *builder) legs(f func(leg, shin Group)) {
	f(LegR, ShinR)
	b.with(flipX(), func() { f(LegL, ShinL) })
}

// legSpec is a bot's leg: hip, knee and foot positions, and how thick it is.
type legSpec struct {
	x, hip, knee, kneeZ, w float64
	plate                  Mat
}

func (b *builder) botLegs(s legSpec) {
	b.walk = NewWalk(V(s.x, s.hip, 0), V(s.x, s.knee, s.kneeZ), V(s.x, s.w*0.45, -s.w*0.35), s.w*1.4)
	b.legs(func(leg, shin Group) {
		w := s.w
		b.in(leg, func() {
			b.mat = gunmetal
			b.cylX(18, s.x, s.hip, 0, w*0.62, w*1.15)
			b.mat = steel
			b.cylX(12, s.x+w*0.1, s.hip, 0, w*0.3, w*1.25)
			b.mat = dark
			b.rod(12, w*0.36, V(s.x, s.hip, 0), V(s.x, s.knee, s.kneeZ))
			ang := math.Atan2(s.kneeZ, s.hip-s.knee) * 180 / math.Pi
			l := math.Hypot(s.kneeZ, s.hip-s.knee)
			b.with(move(V(s.x, s.hip, 0)).mul(rotX(-ang)), func() {
				b.mat = s.plate
				b.taper(0, -l*0.5, w*0.12, w*1.02, l*0.62, w*0.95, 1.1, 1.12, 0)
				if b.some() {
					b.mat = armor
					b.box(w*0.52, -l*0.48, w*0.1, w*0.1, l*0.4, w*0.6)
				}
			})
		})
		b.pivot[shin] = b.xf.at(V(s.x, s.knee, s.kneeZ))
		b.in(shin, func() {
			b.mat = gunmetal
			b.cylX(16, s.x, s.knee, s.kneeZ, w*0.46, w*1.12)
			b.mat = s.plate
			b.with(move(V(s.x, s.knee, s.kneeZ+w*0.42)).mul(rotX(10)), func() { b.taper(0, 0.0, 0, w*0.8, w*0.85, w*0.24, 0.8, 0.8, 0) })
			az := -w * 0.35 // the ankle sits back from the knee
			b.mat = dark
			b.rod(12, w*0.3, V(s.x, s.knee, s.kneeZ), V(s.x, w*0.45, az))
			ang := math.Atan2(s.kneeZ-az, s.knee-w*0.45) * 180 / math.Pi
			l := math.Hypot(s.kneeZ-az, s.knee-w*0.45)
			b.with(move(V(s.x, s.knee, s.kneeZ)).mul(rotX(ang)), func() {
				b.mat = armor
				b.taper(0, -l*0.55, w*0.1, w*0.7, l*0.66, w*0.72, 1.3, 1.2, 0)
				b.ram(w*0.12, V(0, -l*0.1, -w*0.5), V(0, -l*0.85, -w*0.42))
			})
			b.mat = gunmetal
			b.cylX(14, s.x, w*0.45, az, w*0.32, w*0.9)
			if b.some() { // the foot turns about the ankle
				old := b.group
				defer func() { b.group = old }()
				b.group = FootR
				if leg == LegL {
					b.group = FootL
				}
			}
			// Foot: heel, sole and two toes.
			b.mat = s.plate
			b.taper(s.x, w*0.3, az+w*0.25, w*1.05, w*0.42, w*1.5, 0.72, 0.6, -w*0.1)
			b.mat = dark
			b.box(s.x, w*0.06, az+w*0.2, w*1.12, w*0.12, w*1.7)
			if b.some() {
				b.mat = gunmetal
				for _, d := range []float64{-0.32, 0.32} {
					b.taper(s.x+w*d, w*0.15, az+w*1.2, w*0.46, w*0.28, w*0.6, 0.8, 0.5, -w*0.1)
				}
			}
		})
	})
}

// trackSpec is a pair of tracks around a row of road wheels.
type trackSpec struct {
	x, w, z0, z1, cy, r float64
	wheels              int
	wheelR              float64
}

func (b *builder) tracks(s trackSpec) {
	defer func(g Group) { b.group = g }(b.group)
	b.group = Base
	n := int(math.Round((2*(s.z1-s.z0) + 2*math.Pi*s.r) / 0.0935))
	if b.lod == LOD1 {
		n = n * 3 / 5
	}
	l := (2*(s.z1-s.z0) + 2*math.Pi*s.r) / float64(n)
	b.beltLink = l
	belt := Belt
	b.both(func() {
		if belt = Belt; b.xf.X.X < 0 {
			belt = BeltL
		}
		x, w := s.x, s.w
		if b.lod == LOD2 {
			b.mat = trackMat
			top := s.cy + s.r + 0.01
			b.slab(x-w/2, x+w/2, [2]float64{s.z0, 0}, [2]float64{s.z1, 0}, [2]float64{s.z1 + s.r, s.cy}, [2]float64{s.z1, top}, [2]float64{s.z0, top}, [2]float64{s.z0 - s.r, s.cy})
			return
		}
		for ph := range BeltPhases {
			b.group = belt + Group(ph)
			for i := range n {
				pz, py, nz, ny := stadium(math.Mod((float64(i)+0.5+float64(ph)/BeltPhases)/float64(n), 1), s.z0, s.z1, s.cy, s.r)
				t := Xf{X: V(1, 0, 0), Y: V(0, ny, nz), Z: V(0, -nz, ny), T: V(x, py, pz)}
				b.with(t, func() {
					old := b.maxLen
					b.maxLen, b.plain = 1, true
					b.mat = trackMat
					b.box(0, 0, 0, w, 0.03, l*0.86)
					if b.fine() {
						b.mat = rubber
						b.box(-w*0.25, 0.022, 0, w*0.4, 0.026, l*0.5)
						b.box(w*0.25, 0.022, 0, w*0.4, 0.026, l*0.5)
						b.mat = steel
						b.box(0, -0.03, 0, 0.03, 0.045, l*0.3)
						b.box(w*0.5, 0, 0, 0.018, 0.024, l*0.4)
					}
					b.maxLen, b.plain = old, false
				})
			}
		}
		b.group = Base
		wheel := func(z, y, r float64, sprocket bool) {
			b.with(move(V(x-w*0.36, y, z)).mul(rotZ(-90)), func() {
				b.mat = rubber
				b.lathe(22, [2]float64{0, 0.02}, [2]float64{r * 0.8, 0.02}, [2]float64{r, 0.02}, [2]float64{r, w * 0.7}, [2]float64{r * 0.8, w * 0.7})
				b.mat = dark
				b.lathe(22, [2]float64{r * 0.8, w * 0.7}, [2]float64{r * 0.74, w * 0.62}, [2]float64{r * 0.42, w * 0.56}, [2]float64{r * 0.36, w * 0.76}, [2]float64{r * 0.2, w * 0.8}, [2]float64{0, w * 0.8})
				b.mat = steel
				for i := range 6 {
					a := float64(i) * math.Pi / 3
					b.bolt(r*0.57*math.Cos(a), w*0.585, r*0.57*math.Sin(a), r*0.07)
				}
				if sprocket && b.fine() {
					b.mat = gunmetal
					for i := range 12 {
						b.with(rotY(float64(i)*30), func() { b.box(r*1.04, w*0.36, 0, r*0.2, w*0.12, r*0.16) })
					}
				}
			})
		}
		a, c := s.z0+0.16, s.z1-0.16
		for i := range s.wheels {
			z := a + (c-a)*float64(i)/float64(s.wheels-1)
			wheel(z, s.wheelR+0.02, s.wheelR, false)
			if b.fine() {
				b.mat = gunmetal
				b.rod(8, 0.022, V(x-0.15, s.cy+0.035, z-0.09), V(x-0.15, s.wheelR+0.02, z))
			}
		}
		wheel(s.z1, s.cy, s.r*0.79, true)
		wheel(s.z0, s.cy, s.r*0.79, true)
	})
}

// sym completes the right half of an outline (front to back) with its mirror.
func sym(xz ...[2]float64) [][2]float64 {
	out := append([][2]float64{}, xz...)
	for i := len(xz) - 1; i >= 0; i-- {
		if xz[i][0] != 0 {
			out = append(out, [2]float64{-xz[i][0], xz[i][1]})
		}
	}
	return out
}
