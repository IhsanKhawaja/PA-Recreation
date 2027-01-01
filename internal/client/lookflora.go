package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Trees, plants and boulders. They are scenery: every client grows the same
// ones from the terrain, the sim knows nothing of them and they block
// nothing. A building going up clears its site, trees falling outward from
// it and rocks breaking up, and whatever drives into a tree knocks it over.
// What is gone stays gone for the match.

// floraMeshes are the uploaded models, by species, variant and detail level.
type floraMeshes [lookgen.NumSpecies][lookgen.FloraVariants][lookgen.NumLODs]lookMesh

func (m *floraMeshes) load(q Quality) {
	for s := range m {
		for v := range m[s] {
			for l := range m[s][v] {
				if l == lookgen.LOD0 && q == QualityLow {
					continue
				}
				m[s][v][l] = uploadLook(lookgen.Flora(lookgen.Species(s), v, l))
			}
		}
	}
}

func (m *floraMeshes) unload() {
	for s := range m {
		for v := range m[s] {
			for l := range m[s][v] {
				m[s][v][l].unload()
			}
		}
	}
}

const floraBucket = 48.0 // world units

type floraKey [3]int16

func floraKeyOf(p mathx.Vec3) floraKey {
	return floraKey{int16(math.Floor(p.X / floraBucket)), int16(math.Floor(p.Y / floraBucket)), int16(math.Floor(p.Z / floraBucket))}
}

type floraPatch struct {
	center mathx.Vec3
	radius float64
	list   []int32
}

// felled is a plant on its way out.
type felled struct {
	plant int32
	age   float64 // negative while it waits its turn
	dir   mathx.Vec3
	quick bool // hit by a unit
	burst bool // a rock that has broken up, a tree that has hit the ground
}

// flora is everything growing on one body.
type flora struct {
	plants  []lookgen.Plant
	mats    []rl.Matrix // planet-local
	feet    []fogFoot   // where they stand, for the fog (lookfog.go)
	gone    []bool
	patches []*floraPatch
	at      map[floraKey]*floraPatch
	falls   []felled
	known   map[protocol.EntityID]bool // buildings whose site is cleared
	primed  bool                       // what stood here at the start is dealt with
	low     bool

	// The instances in view, kept until the camera moves or something falls.
	dirty        bool
	camPos       mathx.Vec3
	camFwd       mathx.Vec3
	aspect       float64
	focus        mathx.Vec3
	sunAt        mathx.Vec3
	leaves       instBatch
	rocks        instBatch
	shade        [2]instBatch // shadow casters for each shadow map; Low's flat shadows use the first
	fallL, fallR instBatch    // falling now: rebuilt every frame
	sort         [3][lookgen.NumSpecies][lookgen.FloraVariants][lookgen.NumLODs][]rl.Matrix
}

func newFlora(plants []lookgen.Plant, q Quality) *flora {
	f := &flora{at: map[floraKey]*floraPatch{}, known: map[protocol.EntityID]bool{}, low: q == QualityLow, dirty: true}
	for i, p := range plants {
		if f.low && lookgen.Hash3(int32(i), 3, 1) > 0.6 { // fewer on Low
			continue
		}
		n := int32(len(f.plants))
		f.plants = append(f.plants, p)
		f.mats = append(f.mats, plantMatrix(&p, identity, 1))
		k := floraKeyOf(p.Pos)
		b := f.at[k]
		if b == nil {
			b = &floraPatch{}
			f.at[k] = b
			f.patches = append(f.patches, b)
		}
		b.list = append(b.list, n)
		b.center = b.center.Add(p.Pos)
	}
	for _, b := range f.patches {
		b.center = b.center.Scale(1 / float64(len(b.list)))
		for _, i := range b.list {
			b.radius = math.Max(b.radius, f.plants[i].Pos.Dist(b.center)+f.plants[i].Size)
		}
	}
	f.gone = make([]bool, len(f.plants))
	return f
}

// plantMatrix places a plant, turned by tip about its foot and scaled by k,
// with its climate in the bottom row (lookPropVS).
func plantMatrix(p *lookgen.Plant, tip affine, k float64) rl.Matrix {
	fwd := rotateAbout(mathx.Vec3{}, p.Up, p.Turn).applyDir(p.Up.AnyPerp().Norm())
	x := modelFrame(mathx.Vec3{}, p.Up, fwd, p.Size*k, 1)
	x.X, x.Z = x.X.Scale(p.Wide), x.Z.Scale(p.Wide)
	x = tip.then(x)
	x.T = p.Pos
	m := toMatrix(x)
	setClime(&m, p.Clime)
	return m
}

// setClime puts a climate in m's bottom row, with the whole of it in sight (setSight).
// The first number stays under 0.5: above that the shadow shader takes it for a building going up.
func setClime(m *rl.Matrix, c lookgen.Clime) {
	m.M3, m.M7, m.M11, m.M15 = -float32(c.Wood)-2*sightSteps, float32(c.Temp), float32(c.Wet), float32(c.Ash)
}

// near calls do for every standing plant whose foot is within r of p (planet-local).
func (f *flora) near(p mathx.Vec3, r float64, do func(i int32, q *lookgen.Plant)) {
	lo, hi := floraKeyOf(p.Sub(mathx.V3(r, r, r))), floraKeyOf(p.Add(mathx.V3(r, r, r)))
	for x := lo[0]; x <= hi[0]; x++ {
		for y := lo[1]; y <= hi[1]; y++ {
			for z := lo[2]; z <= hi[2]; z++ {
				b := f.at[floraKey{x, y, z}]
				if b == nil {
					continue
				}
				for _, i := range b.list {
					if q := &f.plants[i]; !f.gone[i] && q.Pos.Sub(p).LenSq() < r*r {
						do(i, q)
					}
				}
			}
		}
	}
}

// stand notes where the plants stand on s.
func (f *flora) stand(s *lookgen.Surface) {
	f.feet = make([]fogFoot, len(f.plants))
	for i := range f.plants {
		f.feet[i] = footOf(s, f.plants[i].Pos)
	}
}

// drop takes plant i away: at once, or falling along dir after wait seconds.
func (f *flora) drop(i int32, dir mathx.Vec3, wait float64, quick, now bool) {
	f.gone[i], f.dirty = true, true
	if !now && effects.on(effFalling) {
		f.falls = append(f.falls, felled{plant: i, age: -wait, dir: dir, quick: quick})
	}
}

const floraReach = 5.0 // the widest crown's radius: how far past a site to look

// clearSites clears the ground under new buildings and in front of units.
// It reports whether a building's site was cleared.
func (f *flora) clearSites(units []unitView, body protocol.BodyID, center mathx.Vec3) bool {
	fresh := false
	for i := range units {
		v := &units[i]
		if v.state.Body != body || v.info.Layer == protocol.LayerAir || v.info.Layer == protocol.LayerOrbital {
			continue
		}
		at := v.ground.Sub(center)
		if v.info.Kind == protocol.DefStructure {
			if f.known[v.state.ID] {
				continue
			}
			f.known[v.state.ID], fresh = true, true
			// One that was built out of sight has been here a while.
			now := !f.primed || v.state.Built > 0.35
			site := v.info.Radius * 1.4
			f.near(at, site+floraReach, func(i int32, p *lookgen.Plant) {
				d := p.Pos.Dist(at)
				if d > site+0.2*p.Size*p.Wide {
					return
				}
				out := p.Pos.Sub(at).ProjectOnPlane(p.Up)
				if out.LenSq() < 1e-6 {
					out = p.Up.AnyPerp()
				}
				f.drop(i, out.Norm(), 0.15+0.7*d/site+0.3*lookgen.Hash3(i, 1, 1), false, now)
			})
			continue
		}
		if f.primed && v.speed < 0.5 {
			continue
		}
		wide := v.info.Radius * 0.7
		f.near(at, wide+0.5, func(i int32, p *lookgen.Plant) {
			if p.Kind.IsRock() && p.Size < 1.3 {
				return // drives over it
			}
			dir := v.xform.Z.Norm().Add(p.Pos.Sub(at).ProjectOnPlane(p.Up).Norm().Scale(0.6))
			f.drop(i, dir.Norm(), 0, true, !f.primed)
		})
	}
	f.primed = true
	return fresh
}

const (
	fallTime = 1.15 // seconds from upright to flat
	fallRest = 0.9  // lying there
	fallSink = 0.8  // going
)

// step moves the falling plants on and throws their dust. It reports the
// instances through draw.
func (f *flora) step(fx *lookFX, body protocol.BodyID, dt float64, draw func(p *lookgen.Plant, m rl.Matrix)) {
	live := f.falls[:0]
	for _, x := range f.falls {
		x.age += dt
		p := &f.plants[x.plant]
		put := func(p *lookgen.Plant, m rl.Matrix) {
			setSight(&m, sightOf(&f.mats[x.plant]))
			draw(p, m)
		}
		up := p.Up
		if x.age < 0 { // shivers just before it goes
			k := 0.02 * math.Sin(x.age*70) * math.Max(0, 1+x.age*4)
			put(p, plantMatrix(p, rotateAbout(mathx.Vec3{}, up.Cross(x.dir).Norm(), k), 1))
			live = append(live, x)
			continue
		}
		floor := p.Pos.Len()
		if p.Kind.IsRock() {
			if !x.burst {
				x.burst = true
				fx.crumble(body, p, x.dir)
			}
			if k := 1 - x.age/0.28; k > 0 {
				put(p, plantMatrix(p, identity, k))
				live = append(live, x)
			}
			continue
		}
		if p.Kind == lookgen.Bush || p.Kind == lookgen.Fern {
			if !x.burst {
				x.burst = true
				fx.rustle(body, p, p.Pos.Add(up.Scale(p.Size*0.4)), p.Size*0.5, 5)
			}
			if k := 1 - x.age/0.35; k > 0 {
				put(p, plantMatrix(p, identity, k))
				live = append(live, x)
			}
			continue
		}
		dur := fallTime
		if x.quick {
			dur = 0.7
		}
		t := x.age / dur
		flat := 86 * math.Pi / 180
		ang := flat * math.Pow(math.Min(t, 1), 2.4)
		if t > 1 { // settles
			s := x.age - dur
			ang -= 0.09 * math.Abs(math.Sin(s*9)) * math.Exp(-s*6)
			if !x.burst {
				x.burst = true
				for q := range 4 {
					fx.rustle(body, p, p.Pos.Add(x.dir.Scale(p.Size*(0.3+0.2*float64(q)))).Norm().Scale(floor+0.4), p.Size*0.16, 5)
				}
			}
		}
		k := 1.0
		tip := rotateAbout(mathx.Vec3{}, up.Cross(x.dir).Norm(), ang)
		if s := x.age - dur - fallRest; s > 0 {
			if s >= fallSink {
				continue
			}
			k = 1 - s/fallSink
			k = math.Sqrt(k)
		}
		put(p, plantMatrix(p, tip, k))
		live = append(live, x)
	}
	f.falls = live
}

// crumble breaks a boulder up.
func (f *lookFX) crumble(body protocol.BodyID, p *lookgen.Plant, dir mathx.Vec3) {
	r, up, floor := p.Size*0.55, p.Up, p.Pos.Len()
	c := p.Pos.Add(up.Scale(r * 0.6))
	if p.Kind == lookgen.Spire {
		r = p.Size * 0.22
		c = p.Pos.Add(up.Scale(p.Size * 0.3))
	}
	for range f.count(4 + 2*r) {
		f.chunks = append(f.chunks, chunk{body: body, p: c.Add(f.ball().Scale(r * 0.6)), v: f.ball().Scale(5).Add(up.Scale(f.span(4, 9))).Add(dir.Scale(f.span(0, 5))), axis: f.ball().Norm(), w: f.span(-9, 9),
			size: r * f.span(0.18, 0.42), life: f.span(1.6, 3), floor: floor, mesh: 3, seed: float32(f.rnd()), stone: true})
	}
	for range f.count(6 + 2*r) {
		f.add(puff{kind: fxSmoke, body: body, p: c.Add(f.ball().Scale(r * 0.7)), v: f.ball().Scale(3).Add(up.Scale(1.5)), s0: r * 0.5, s1: r * f.span(1.2, 2), life: f.span(0.7, 1.5), drag: 1.8, col: dustOf(p.Clime), a: 0.5, floor: floor})
	}
}

// rustle throws up leaves and dust where a plant lands or is torn out.
func (f *lookFX) rustle(body protocol.BodyID, p *lookgen.Plant, at mathx.Vec3, r float64, n float64) {
	floor := p.Pos.Len()
	for range f.count(n) {
		col := dustOf(p.Clime)
		if f.rnd() < 0.35 {
			col = [3]float32{0.34, 0.42, 0.20}
		}
		f.add(puff{kind: fxSmoke, body: body, p: at.Add(f.ball().Scale(r)), v: f.ball().Scale(3).Add(p.Up.Scale(1.4)), s0: r * 0.7, s1: r * f.span(1.8, 3.2), life: f.span(0.9, 1.9), drag: 1.7, col: col, a: 0.6, floor: floor})
	}
}

// dustOf is the color of dust off the ground at a climate.
func dustOf(c lookgen.Clime) [3]float32 {
	switch c.Biome() {
	case lookgen.Ice, lookgen.Tundra:
		return [3]float32{0.86, 0.89, 0.93}
	case lookgen.Volcanic:
		return [3]float32{0.30, 0.28, 0.28}
	case lookgen.Desert, lookgen.Savanna:
		return [3]float32{0.80, 0.62, 0.42}
	}
	return colDust
}

// lodOf is a plant's detail level at distance d; false = too small to see.
func (f *flora) lodOf(p *lookgen.Plant, d float64) (int, bool) {
	d *= effects.plantReach()
	s := p.Size
	switch {
	case d > 330*s || f.low && (d > 160*s || p.Kind == lookgen.Bush && d > 45):
		return 0, false
	case d < math.Max(8*s, 45) && !f.low:
		return lookgen.LOD0, true
	case d < math.Max(14*s, 100) && (!f.low || d < math.Max(11*s, 40)):
		return lookgen.LOD1, true
	}
	return lookgen.LOD2, true
}

// arrive makes the next clearSites treat everyone as there from the start: a
// commander that has just landed (G12) stands still, and still needs the
// plants under it gone.
func (r *lookRenderer) arrive() {
	for _, b := range r.bodies {
		b.flora.primed = false
	}
}

// updateFlora clears what is in the way and gathers the plants in view.
func (r *lookRenderer) updateFlora(a *App, alpha, dt float64) {
	for id, b := range r.bodies {
		if b.flora.clearSites(a.units, id, a.bodyPos(id, alpha)) {
			r.props.stale = true // the grass there too
		}
	}
	r.floraOf = a.focus
	b := r.bodies[a.focus]
	if b == nil {
		return
	}
	f := b.flora
	center := a.bodyPos(a.focus, alpha)
	cam := a.camView()
	eye := cam.Pos.Sub(center)

	for s := range f.sort {
		for k := range f.sort[s] {
			for v := range f.sort[s][k] {
				for l := range f.sort[s][k][v] {
					f.sort[s][k][v][l] = f.sort[s][k][v][l][:0]
				}
			}
		}
	}
	f.fallL.reset()
	f.fallR.reset()
	if len(f.falls) > 0 {
		f.step(r.fx, a.focus, dt, func(p *lookgen.Plant, m rl.Matrix) {
			if l, ok := f.lodOf(p, p.Pos.Dist(eye)); ok {
				f.sort[0][p.Kind][p.Variant][l] = append(f.sort[0][p.Kind][p.Variant][l], m)
			}
		})
		f.pack(&r.flora, 0, &f.fallL, &f.fallR)
		for k := range f.sort[0] {
			for v := range f.sort[0][k] {
				for l := range f.sort[0][k][v] {
					f.sort[0][k][v][l] = f.sort[0][k][v][l][:0]
				}
			}
		}
	}

	aspect := float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	focus := r.focus.Sub(center)
	moved := math.Max(1.5, 0.02*(eye.Len()-b.td.Radius))
	sun := sunDirAt(sunPosition(a.curr), r.focus)
	turned := 0.9995 // High: its shadow maps turn with the sun, and 4*moved below covers less than two degrees
	if f.low {
		turned = 0.99999
	}
	if !f.dirty && eye.Dist(f.camPos) < moved && cam.Forward.Dot(f.camFwd) > 0.9996 && aspect == f.aspect && focus.Dist(f.focus) < 4*moved && sun.Dot(f.sunAt) > turned {
		return
	}
	f.dirty, f.camPos, f.camFwd, f.aspect, f.focus, f.sunAt = false, eye, cam.Forward, aspect, focus, sun
	reach := mathx.Clamp(r.dist*4.2, 110, 1100) * 1.42 // the wide shadow map (drawShadowMaps)
	for _, p := range f.patches {
		mid := center.Add(p.center)
		seen := inView(cam, aspect*1.2, mid, p.radius+moved, center, b.td.Radius)
		casts := !f.low && effects.on(effShadows) && p.center.Dist(focus) < reach+p.radius
		if !seen && !casts {
			continue
		}
		for _, i := range p.list {
			if f.gone[i] {
				continue
			}
			q := &f.plants[i]
			l, ok := f.lodOf(q, q.Pos.Dist(eye))
			if !ok {
				continue
			}
			if seen {
				f.sort[0][q.Kind][q.Variant][l] = append(f.sort[0][q.Kind][q.Variant][l], f.mats[i])
			}
			switch {
			case casts:
				// The list outlives small moves of the camera, so it takes in
				// what those could need.
				at, r2 := center.Add(q.Pos), 1.5*q.Size+4*moved
				l = min(l+1, lookgen.LOD2)
				if r.casts.near.holds(&r.casts, at, r2) {
					f.sort[1][q.Kind][q.Variant][l] = append(f.sort[1][q.Kind][q.Variant][l], f.mats[i])
				}
				if r.casts.castsFar(at, r2) {
					f.sort[2][q.Kind][q.Variant][l] = append(f.sort[2][q.Kind][q.Variant][l], f.mats[i])
				}
			case f.low && effects.on(effShadows) && seen && q.Up.Dot(sun) > 0.05 && q.Size > 2.5:
				x := shadowProjection(q.Pos, q.Up, sun).then(fromMatrix(&f.mats[i]))
				m := toMatrix(x)
				m.M7 = 0.42 * float32(smoothstep(0.05, 0.3, q.Up.Dot(sun)))
				f.sort[1][q.Kind][q.Variant][lookgen.LOD2] = append(f.sort[1][q.Kind][q.Variant][lookgen.LOD2], m)
			}
		}
	}
	f.leaves.reset()
	f.rocks.reset()
	f.shade[0].reset()
	f.shade[1].reset()
	f.pack(&r.flora, 0, &f.leaves, &f.rocks)
	f.pack(&r.flora, 1, &f.shade[0], &f.shade[0])
	f.pack(&r.flora, 2, &f.shade[1], &f.shade[1])
}

func fromMatrix(m *rl.Matrix) affine {
	return affine{X: mathx.V3(float64(m.M0), float64(m.M1), float64(m.M2)), Y: mathx.V3(float64(m.M4), float64(m.M5), float64(m.M6)),
		Z: mathx.V3(float64(m.M8), float64(m.M9), float64(m.M10)), T: mathx.V3(float64(m.M12), float64(m.M13), float64(m.M14))}
}

func (f *flora) pack(m *floraMeshes, set int, leaves, rocks *instBatch) {
	for k := range f.sort[set] {
		to := leaves
		if lookgen.Species(k).IsRock() {
			to = rocks
		}
		for v := range f.sort[set][k] {
			for l := range f.sort[set][k][v] {
				to.add(&m[k][v][l], f.sort[set][k][v][l])
			}
		}
	}
}

// drawFlora draws the plants and boulders, or with mat their
// shadows into shadow map 0 or 1.
func (r *lookRenderer) drawFlora(planet mathx.Vec3, mat *rl.Material, shadowMap int) {
	if !inMenus && r.dist > 800 { // from orbit the woods are a color of the ground, not trees standing off its edge
		return
	}
	b := r.bodies[r.floraOf]
	if b == nil || b.flora == nil {
		return
	}
	f := b.flora
	sh := r.prop.Shader
	if mat != nil {
		sh = mat.Shader
	}
	origin := rl.GetShaderLocation(sh, "origin")
	rl.SetShaderValue(sh, origin, v3f(planet), rl.ShaderUniformVec3)
	defer rl.SetShaderValue(sh, origin, []float32{0, 0, 0}, rl.ShaderUniformVec3)
	rl.DrawRenderBatchActive()
	if mat != nil {
		rl.DisableBackfaceCulling()
		f.shade[shadowMap].draw(sh, &r.stats)
		if !f.low { // standing up, they are no shadows
			f.fallL.draw(sh, &r.stats)
			f.fallR.draw(sh, &r.stats)
		}
		rl.EnableBackfaceCulling()
		return
	}
	kind := rl.GetShaderLocation(sh, "kind")
	rl.SetShaderValue(sh, kind, []float32{1}, rl.ShaderUniformFloat)
	f.rocks.draw(sh, &r.stats)
	f.fallR.draw(sh, &r.stats)
	rl.SetShaderValue(sh, kind, []float32{2}, rl.ShaderUniformFloat)
	rl.DisableBackfaceCulling()
	f.leaves.draw(sh, &r.stats)
	f.fallL.draw(sh, &r.stats)
	rl.EnableBackfaceCulling()
}

func (f *flora) unload() {
	for _, b := range []*instBatch{&f.leaves, &f.rocks, &f.shade[0], &f.shade[1], &f.fallL, &f.fallR} {
		b.unload()
	}
}
