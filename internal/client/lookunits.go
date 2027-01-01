package client

import (
	"math"
	"runtime"
	"sync"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Detailed units (lookgen) in the game: building them in the background,
// posing them with the same rig as the primitives (anim.go), and drawing them
// in one instanced call per mesh and owner.
//
// The bottom row of an instance's matrix, always 0 0 0 1 for an affine
// transform, carries per-unit data to the shader instead:
//
//	M3   how far it is built: 0 = done, else 100 + the height reached, in
//	     model units; everything above that height is a hologram.
//	     holoRising + a height: a hologram up to there, and nothing above
//	M7   damage, 0..1
//	M11  a number in 0..1 that is the unit's own, so paint wear differs
//	     between units and stays put as they move

// lookUnit is one def's model on the GPU.
type lookUnit struct {
	def                        protocol.DefID
	make                       func(int) *lookgen.Model
	kit                        func(int) *lookgen.Kit // instead of make: in pieces (liftoff.go)
	packed                     *lookgen.Kit
	lod                        [numUnitLODs]lookLOD
	pivot                      [lookgen.NumGroups]mathx.Vec3
	muzzles, nozzles, exhausts []lookgen.Mark
	belt                       float64       // length of a track link, model units
	legs                       *lookgen.Legs // six-legged models
	walk                       *lookgen.Walk // two-legged ones
	top, bottom                float64
}

// After the models' own levels comes one for wrecks that lie far away.
const (
	lodRuin     = lookgen.NumLODs
	numUnitLODs = lodRuin + 1

	ruinPx = 26.0 // wrecks smaller than this on screen use it
)

// unitLOD is the detail level for a unit, or a wreck, px pixels across.
func unitLOD(px float64, q Quality, wreck bool) int {
	px *= effects.detail()
	switch {
	case px > 230 && q == QualityHigh:
		return lookgen.LOD0
	case px > 70 || px > 34 && q == QualityHigh && !wreck:
		return lookgen.LOD1
	case px < ruinPx && wreck:
		return lodRuin
	}
	return lookgen.LOD2
}

// lookLOD is one detail level: its meshes, and this frame's instances.
type lookLOD struct {
	ready, asked bool
	groups       []lookGroup
	kit          *lookgen.Kit // what groups are pieces of
}

type lookGroup struct {
	g      lookgen.Group // a kit's: the piece
	mesh   lookMesh
	low    float32 // a kit's: how far down and up it reaches
	high   float32
	mats   []rl.Matrix
	shadow [2][]rl.Matrix // per shadow map; Low has only the first
}

// lookJob is a detail level built off the main thread.
type lookJob struct {
	u     *lookUnit
	lod   int
	model packedModel
}

type packedModel struct {
	groups []lookgen.Group
	mesh   []packedMesh
	src    *lookgen.Model
	kit    *lookgen.Kit
}

// lookGroups maps the generator's groups to the animation rig's.
var lookGroups = func() (m [lookgen.NumGroups]partGroup) {
	m[lookgen.Body], m[lookgen.Base] = grpBody, grpBase
	m[lookgen.LegL], m[lookgen.LegR], m[lookgen.ShinL], m[lookgen.ShinR] = grpLegL, grpLegR, grpLegL, grpLegR
	m[lookgen.FootL], m[lookgen.FootR], m[lookgen.Wheels], m[lookgen.Wheels1] = grpLegL, grpLegR, grpBase, grpBase
	m[lookgen.LegL2], m[lookgen.LegR2], m[lookgen.ShinL2], m[lookgen.ShinR2] = grpLegLB, grpLegRB, grpLegLB, grpLegRB
	m[lookgen.FootL2], m[lookgen.FootR2], m[lookgen.Fore], m[lookgen.Aft] = grpLegLB, grpLegRB, grpBody, grpBody
	m[lookgen.Limb], m[lookgen.Calf], m[lookgen.Claw] = grpBody, grpBody, grpBody
	m[lookgen.Turret], m[lookgen.Barrel], m[lookgen.Turret2], m[lookgen.Barrel2] = grpTurret, grpBarrel, grpTurret2, grpBarrel2
	m[lookgen.Turret3], m[lookgen.Barrel3], m[lookgen.Turret4], m[lookgen.Barrel4] = grpTurret3, grpBarrel3, grpTurret4, grpBarrel4
	m[lookgen.Arm] = grpArm
	for g := lookgen.Rotor; g <= lookgen.Rotor3; g++ {
		m[g] = grpRotor
	}
	for g := lookgen.Belt; g < lookgen.NumGroups; g++ {
		m[g] = grpBase
	}
	return m
}()

// lookLive is the renderer in use, for the few places that only need a
// model's marks (build beams, effects); nil = classic.
var lookLive *lookRenderer

// lookBuildPoint is where a factory's beams meet, in its model frame.
var lookBuildPoint = map[protocol.DefID]mathx.Vec3{
	"vehicle_factory":     {Y: 0.2, Z: 0.62},
	"bot_factory":         {Y: 0.32, Z: 0.1},
	"air_factory":         {X: 0.02, Y: 0.28, Z: 0.16},
	"naval_factory":       {Y: 0.12, Z: 0.2},
	"orbital_launcher":    {Y: 0.9},
	"bot_factory_adv":     {Y: 0.32, Z: 0.1},
	"vehicle_factory_adv": {Y: 0.2, Z: 0.62},
	"air_factory_adv":     {Y: 0.32, Z: 0.13},
	"naval_factory_adv":   {Y: 0.12, Z: 0.24},
	"nuke_launcher":       {Y: 1.0},
	"anti_nuke_launcher":  {Y: 0.9, Z: 0.74},
}

func lookNozzles(def protocol.DefID) []lookgen.Mark {
	if lookLive == nil {
		return nil
	}
	if u := lookLive.units[def]; u != nil {
		return u.nozzles
	}
	return nil
}

// lookMark is where a mark of v's model is this frame, in world space.
func lookMark(v *unitView, m lookgen.Mark) mathx.Vec3 {
	f := v.xform
	if v.animated {
		f = f.then(v.pose.group[lookGroups[m.Group]])
	}
	return f.apply(m.P)
}

func packModel(m *lookgen.Model) packedModel {
	out := packedModel{src: m}
	for g := range m.Groups {
		if len(m.Groups[g].I) > 0 {
			out.groups = append(out.groups, lookgen.Group(g))
			out.mesh = append(out.mesh, packLook(&m.Groups[g]))
		}
	}
	return out
}

// buildUnits makes the two lighter detail levels of every def, and the one
// for its wreck, on every core; the finest is made when a unit first comes that close.
func (r *lookRenderer) buildUnits() {
	r.built = make(chan lookJob, 64)
	lods := []int{lookgen.LOD2, lookgen.LOD1}
	jobs := make([]lookJob, 0, 2*len(lookgen.All))
	ruins := make([]lookJob, 2*len(lookgen.All)) // of the LOD2 jobs
	for _, id := range lookDefOrder() {
		u := &lookUnit{def: id, make: lookgen.All[string(id)]}
		r.units[id] = u
		r.order = append(r.order, u)
		for _, l := range lods {
			jobs = append(jobs, lookJob{u: u, lod: l})
		}
	}
	var wg sync.WaitGroup
	gate := make(chan struct{}, runtime.NumCPU())
	for i := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			j := &jobs[i]
			m := j.u.make(j.lod)
			j.model = packModel(m)
			if j.lod == lookgen.LOD2 {
				ruins[i] = lookJob{u: j.u, lod: lodRuin, model: packModel(lookgen.Ruin(m))}
			}
			<-gate
		}()
	}
	wg.Wait()
	for i := range jobs {
		r.install(&jobs[i])
		if ruins[i].u != nil {
			r.install(&ruins[i])
		}
	}
}

// lookDefOrder is lookgen.All's keys in the model table's fixed order.
func lookDefOrder() []protocol.DefID {
	var out []protocol.DefID
	for id := range lookgen.All {
		out = append(out, protocol.DefID(id))
	}
	for i := 1; i < len(out); i++ {
		for k := i; k > 0 && out[k] < out[k-1]; k-- {
			out[k], out[k-1] = out[k-1], out[k]
		}
	}
	return out
}

// pack makes detail level lod, on any goroutine.
func (u *lookUnit) pack(lod int) packedModel {
	if u.kit == nil {
		return packModel(u.make(lod))
	}
	k := u.kit(lod)
	out := packedModel{kit: k}
	for i := range k.Pieces {
		if len(k.Pieces[i].Mesh.I) > 0 {
			out.groups = append(out.groups, lookgen.Group(i))
			out.mesh = append(out.mesh, packLook(&k.Pieces[i].Mesh))
		}
	}
	return out
}

// install uploads a finished detail level.
func (r *lookRenderer) install(j *lookJob) {
	l := &j.u.lod[j.lod]
	if k := j.model.kit; k != nil {
		for i, g := range j.model.groups {
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, v := range k.Pieces[g].Mesh.V {
				lo, hi = math.Min(lo, v.P.Y), math.Max(hi, v.P.Y)
			}
			l.groups = append(l.groups, lookGroup{g: g, mesh: j.model.mesh[i].upload(), low: float32(lo), high: float32(hi)})
		}
		l.ready, l.kit = true, k
		if j.u.packed == nil || j.lod == lookgen.LOD1 {
			j.u.packed = k
		}
		return
	}
	for i, g := range j.model.groups {
		l.groups = append(l.groups, lookGroup{g: g, mesh: j.model.mesh[i].upload()})
	}
	l.ready = true
	if j.lod == lodRuin {
		return // no marks, and nothing of it moves
	}
	if m := j.model.src; len(j.u.muzzles)+len(j.u.nozzles)+len(j.u.exhausts) == 0 || j.lod == lookgen.LOD1 {
		j.u.pivot, j.u.muzzles, j.u.nozzles, j.u.exhausts, j.u.legs, j.u.walk = m.Pivot, m.Muzzles, m.Nozzles, m.Exhausts, m.Legs, m.Walk
	}
	if m := j.model.src; m.BeltLink > 0 && j.lod == lookgen.LOD0 || j.u.belt == 0 {
		j.u.belt = m.BeltLink
	}
	whole := j.model.src.Spread(0)
	for g := range whole.Groups {
		for i := range whole.Groups[g].V {
			y := whole.Groups[g].V[i].P.Y
			j.u.top, j.u.bottom = math.Max(j.u.top, y), math.Min(j.u.bottom, y)
		}
	}
}

// receive uploads detail that finished in the background, a little each frame.
func (r *lookRenderer) receive() {
	for range 2 {
		select {
		case j := <-r.built:
			r.install(&j)
		default:
			return
		}
	}
}

// level is the detail level to draw u at when lod is wanted: lod itself, or
// the next one that is ready while lod is being made.
func (r *lookRenderer) level(u *lookUnit, lod int) *lookLOD {
	if lod == lodRuin && !u.lod[lod].ready { // cannot be made later, but is there from the start
		lod = lookgen.LOD2
	}
	l := &u.lod[lod]
	if !l.ready && !l.asked {
		l.asked = true
		if r.wait {
			from := time.Now()
			defer func() { r.waited += time.Since(from).Seconds() }()
			j := lookJob{u: u, lod: lod, model: u.pack(lod)}
			r.install(&j)
		} else {
			want := lod // lod itself changes below
			go func() {
				j := lookJob{u: u, lod: want, model: u.pack(want)}
				select {
				case r.built <- j:
				case <-r.gone:
				}
			}()
		}
	}
	for ; lod < lookgen.NumLODs-1 && !u.lod[lod].ready; lod++ {
	}
	return &u.lod[lod]
}

// unit is the detailed model for a def; one without its own (the stress
// test's stand-ins) borrows its chassis' fallback.
func (r *lookRenderer) unitOf(id protocol.DefID, c protocol.Chassis) *lookUnit {
	if u := r.units[id]; u != nil {
		return u
	}
	if int(c) < len(chassisFallback) {
		return r.units[chassisFallback[c]]
	}
	return nil
}

// kneeBend is how far a shin folds back as its leg swings forward, radians.
const kneeBend = 52 * math.Pi / 180

// pairParts is how many groups the legs of one pair are.
const pairParts = lookgen.LegL2 - lookgen.LegL

// stillGroup reports whether group g shows on a model that stands still: of the
// tracks' positions only the first.
func stillGroup(g lookgen.Group) bool {
	return g <= lookgen.Belt || g == lookgen.BeltL || g == lookgen.Rocket
}

// frame places one group of u for this frame; ok is false for a track
// position that does not show.
func (u *lookUnit) frame(g lookgen.Group, base affine, pose *animPose) (affine, bool) {
	if pose == nil {
		return base, stillGroup(g)
	}
	if pose.bends && g >= lookgen.LegL && g <= lookgen.Aft {
		if g >= lookgen.Fore {
			return base.then(pose.bots[g-lookgen.Fore]), true
		}
		part, pair := (g-lookgen.LegL)%pairParts, (g-lookgen.LegL)/pairParts // left before right, thighs, shins, feet
		return base.then(pose.legs[2*pair+1-part%2][part/2]), true
	}
	f := base.then(pose.group[lookGroups[g]])
	switch {
	case g >= lookgen.ShinL && g <= lookgen.FootR: // a foot is one with the shin here
		c, knee := math.Cos(2*math.Pi*pose.walk), lookgen.ShinL
		if g == lookgen.ShinR || g == lookgen.FootR {
			c, knee = -c, lookgen.ShinR
		}
		if b := kneeBend * pose.swing * math.Max(0, c); b > 0 {
			f = f.then(rotateAbout(u.pivot[knee], mathx.V3(1, 0, 0), b))
		}
	case g >= lookgen.ShinL2 && g <= lookgen.FootR2: // the second pair, half a step off
		c, knee := -math.Cos(2*math.Pi*pose.walk), lookgen.ShinL2
		if g == lookgen.ShinR2 || g == lookgen.FootR2 {
			c, knee = -c, lookgen.ShinR2
		}
		if b := kneeBend * pose.swing * math.Max(0, c); b > 0 {
			f = f.then(rotateAbout(u.pivot[knee], mathx.V3(1, 0, 0), b))
		}
	case g == lookgen.Wheels || g == lookgen.Wheels1:
		if at := u.pivot[g]; at.Y > 0 { // its radius: it stands on the ground
			roll := math.Mod((pose.rolled[0]+pose.rolled[1])/2/at.Y, 2*math.Pi)
			f = f.then(rotateAbout(at, mathx.V3(1, 0, 0), roll))
		}
	case g >= lookgen.Rotor && g <= lookgen.Rotor3:
		a := pose.spinA * [4]float64{1, -1, -1, 1}[g-lookgen.Rotor]
		f = f.then(rotateAbout(u.pivot[g], mathx.V3(0, 1, 0), a))
	case g >= lookgen.Belt && g < lookgen.Rocket:
		if u.belt <= 0 {
			return f, stillGroup(g)
		}
		first, side := lookgen.Belt, 0
		if g >= lookgen.BeltL {
			first, side = lookgen.BeltL, 1
		}
		step := pose.rolled[side] / u.belt // links the ground has passed under
		step -= math.Floor(step)
		return f, g == first+lookgen.Group(int(step*lookgen.BeltPhases)%lookgen.BeltPhases)
	case lookGroups[g].isBarrel() && pose.kick: // back the way it points at rest
		k := 0.7 * pose.recoil.T.Y
		if u.def == "unit_cannon" {
			k *= 1.6
		}
		f = f.then(translate(gunRest(modelOf(u.def, 0), lookGroups[g], raisedRest(u.def)).Scale(k)))
	}
	return f, true
}

// each runs f with every place that group g of u shows in this frame; st is
// where a six-legged one's legs are (stance).
func (u *lookUnit) each(g lookgen.Group, base affine, pose *animPose, st *spiderStance, f func(affine)) {
	if st != nil {
		if g >= lookgen.Limb && g <= lookgen.Claw {
			for i := range st.part[g-lookgen.Limb] {
				f(base.then(st.part[g-lookgen.Limb][i]))
			}
		} else {
			f(base.then(st.body))
		}
		return
	}
	if at, ok := u.frame(g, base, pose); ok {
		f(at)
	}
}

// footPx is how many pixels across a six-legged unit is from which every foot
// gets its own look at the ground.
const footPx = 120

// stance is where the legs of v, drawn as u and px pixels across, are; nil if it
// has no six. A wreck (dead) and one that is only a picture stand on flat
// ground.
func (r *lookRenderer) stance(u *lookUnit, v *unitView, pose *animPose, px float64, dead bool) *spiderStance {
	if u.legs == nil {
		return nil
	}
	at := spiderPlace{frame: v.xform, hint: &r.hint}
	if s := buildScale(v.state.Built); s < 1 { // full size from the start (queue)
		at.frame.X, at.frame.Y, at.frame.Z = at.frame.X.Scale(1/s), at.frame.Y.Scale(1/s), at.frame.Z.Scale(1/s)
	}
	if !dead && r.terrain != nil && v.state.Body == r.body {
		at.local, at.at = v.ground.Sub(r.planet), r.terrain
		if px < footPx {
			at.smooth()
		}
	}
	var feet *stance
	hull, rear := identity, 0.0
	if pose != nil {
		hull, rear = pose.group[grpBody], pose.rear
		if pose.stands {
			feet = &pose.stance
		}
	}
	if dead { // collapsed between its legs, as its simplest model is (lookgen.Ruin)
		hull = translate(mathx.V3(0, -lookgen.Fallen, 0))
	}
	r.legs.stand(u.legs, feet, hull, rear, &at)
	return &r.legs
}

// wreckSoot is how burnt a wreck is, where 1 is a unit without any health left:
// black all over, so that it can't be taken for one that still fights.
const wreckSoot = 1.45

// queue adds v to this frame's instances. It reports false for a def with no
// detailed model.
func (r *lookRenderer) queue(v *unitView, pose *animPose, wreck bool, cam mathx.Vec3, screenH float64) bool {
	u := r.unitOf(v.state.Def, v.info.Chassis)
	if u == nil {
		return false
	}
	px := modelPx(v.radius, v.center.Dist(cam), screenH, 45)
	lod := unitLOD(px, r.q, wreck)
	owner := float32(2 + int(v.state.Owner)%numOwners) // the shader's team color
	base := v.xform
	cut := float32(0)
	if v.state.Built < 1 { // full size from the start, filled in from the ground up
		s := 1 / buildScale(v.state.Built)
		base.X, base.Y, base.Z = base.X.Scale(s), base.Y.Scale(s), base.Z.Scale(s)
		cut = 100 + float32(u.bottom+(u.top-u.bottom)*mathx.Clamp(v.state.Built, 0, 1))
	}
	if v.forming > 0 {
		cut = 100 + float32(u.bottom+(u.top-u.bottom)*v.forming)
	}
	hurt := float32(0)
	if v.state.Built >= 1 && v.state.MaxHealth > 0 {
		hurt = float32(1 - mathx.Clamp(v.state.Health/v.state.MaxHealth, 0, 1))
	}
	if wreck {
		hurt = wreckSoot
	}
	seed := float32(unitPhase(v.state.ID))
	st := r.stance(u, v, pose, px, wreck)
	if lod == lodRuin {
		st = nil // one lump
	}
	var once [lookgen.NumGroups]rl.Matrix // where each group is: the shadow maps want the same as the picture
	var known, hides [lookgen.NumGroups]bool
	if v.bare {
		known[lookgen.Rocket], hides[lookgen.Rocket] = true, true // liftoff.go draws it
	}
	put := func(l *lookLOD, shadow int) { // the picture, or shadow map 1 or 2
		for i := range l.groups {
			lg := &l.groups[i]
			if st == nil {
				if !known[lg.g] {
					at, ok := u.frame(lg.g, base, pose)
					m := toMatrix(at)
					m.M3, m.M7, m.M11, m.M15 = cut, hurt, seed, owner
					once[lg.g], known[lg.g], hides[lg.g] = m, true, !ok
				}
				switch {
				case hides[lg.g]:
				case shadow > 0:
					lg.shadow[shadow-1] = append(lg.shadow[shadow-1], once[lg.g])
				default:
					lg.mats = append(lg.mats, once[lg.g])
				}
				continue
			}
			u.each(lg.g, base, pose, st, func(f affine) {
				m := toMatrix(f)
				m.M3, m.M7, m.M11, m.M15 = cut, hurt, seed, owner
				if shadow > 0 {
					lg.shadow[shadow-1] = append(lg.shadow[shadow-1], m)
				} else {
					lg.mats = append(lg.mats, m)
				}
			})
		}
	}
	put(r.level(u, lod), 0)
	if r.q == QualityHigh && v.info.Layer != protocol.LayerOrbital && effects.on(effShadows) {
		// Models reach past their footprint, and a building site stands at full
		// size from the start.
		reach := max(v.radius, castReach*v.info.Radius)
		if r.casts.near.holds(&r.casts, v.center, reach) {
			put(r.level(u, max(lod, min(lod+1, lookgen.LOD2))), 1)
		}
		if !r.far.kept && effects[effShadows] == effFull && r.casts.castsFar(v.center, reach) {
			put(r.level(u, max(lod, lookgen.LOD2)), 2)
		}
	} else if r.q == QualityLow && !wreck && v.info.Layer != protocol.LayerOrbital && effects.on(effShadows) && r.casts.near.holds(&r.casts, v.center, max(v.radius, castReach*v.info.Radius)) {
		put(r.level(u, lookgen.LOD2), 1)
	}
	return true
}

func (r *lookRenderer) reset() {
	for _, u := range r.order {
		for l := range u.lod {
			for i := range u.lod[l].groups {
				g := &u.lod[l].groups[i]
				g.shadow[0], g.shadow[1] = g.shadow[0][:0], g.shadow[1][:0]
				g.mats = g.mats[:0]
			}
		}
	}
	r.stats = lookStats{}
	r.solid.reset()
	r.shade[0].reset()
	r.shade[1].reset()
}

// eachGroup visits every group that has instances.
func (r *lookRenderer) eachGroup(f func(g *lookGroup)) {
	for _, u := range r.order {
		for l := range u.lod {
			for i := range u.lod[l].groups {
				f(&u.lod[l].groups[i])
			}
		}
	}
}

// flushUnits draws the queued units.
func (r *lookRenderer) flushUnits() {
	b := &r.solid
	if !b.keep {
		r.eachGroup(func(g *lookGroup) { b.add(&g.mesh, g.mats) })
	}
	// The batch sets no material, and the last single model may have left a tint.
	rl.SetShaderValue(r.unit.Shader, r.unit.Shader.GetLocation(rl.ShaderLocColorDiffuse), []float32{1, 1, 1, 1}, rl.ShaderUniformVec4)
	b.draw(r.unit.Shader, &r.stats)
}

// flushUnitDepth draws shadow map i's queued casters.
func (r *lookRenderer) flushUnitDepth(i int) {
	b := &r.shade[i]
	if !b.keep {
		r.eachGroup(func(g *lookGroup) { b.add(&g.mesh, g.shadow[i]) })
	}
	b.draw(r.depthInst.Shader, &r.stats)
}

// drawNow draws one model straight away, for the few that are not units:
// panel icons, and with holo set placement previews, queued buildings and
// remembered enemy structures, which show as light in color col.
func (r *lookRenderer) drawNow(def protocol.DefID, c protocol.Chassis, frame affine, col rl.Color, holo bool) bool {
	return r.drawMany(def, c, []affine{frame}, col, holo)
}

// drawMany is drawNow for several of the same model, in no more draws than one.
func (r *lookRenderer) drawMany(def protocol.DefID, c protocol.Chassis, frames []affine, col rl.Color, holo bool) bool {
	u := r.unitOf(def, c)
	if u == nil {
		return false
	}
	r.setPlain(0)
	r.unit.mat.GetMap(rl.MapDiffuse).Color = col
	l := r.level(u, lookgen.LOD1)
	for i := range l.groups {
		if g := &l.groups[i]; stillGroup(g.g) {
			r.scratch = r.scratch[:0]
			for _, frame := range frames {
				st := r.stance(u, &unitView{xform: frame, state: protocol.UnitState{Built: 1}}, nil, 0, false)
				u.each(g.g, frame, nil, st, func(f affine) {
					m := toMatrix(f)
					if holo {
						m.M3 = 50 // nothing is built yet
					}
					r.scratch = append(r.scratch, m)
				})
			}
			r.drawInstanced(&g.mesh, r.unit.mat.Material, r.scratch)
		}
	}
	r.setPlain(1)
	return true
}

// drawSpots draws a body's metal deposits, with the markers if marked (metalmarks.go).
func (r *lookRenderer) drawSpots(pm *planetMesh, center mathx.Vec3, ur *unitRenderer, marked bool) {
	r.scratch = r.scratch[:0]
	for i, m := range pm.metal {
		m.T = m.T.Add(center)
		m.Y = m.Y.Norm().Scale(m.X.Len()) // the old pads were flattened
		x := toMatrix(m)
		x.M11 = float32(unitPhase(protocol.EntityID(i + 1)))
		r.scratch = append(r.scratch, x)
	}
	if len(r.scratch) == 0 {
		return
	}
	r.setPlain(0)
	r.unit.mat.GetMap(rl.MapDiffuse).Color = rl.White
	r.drawInstanced(&r.spot, r.unit.mat.Material, r.scratch)
	r.setPlain(1)
	if marked { // too small to find from up here: bright markers instead
		pm.drawMetal(center, ur)
	}
}

// spotPadDist is the camera distance past which metal deposits also show the
// classic gold pads.
const spotPadDist = 420

// drawPreview draws views under studio light, straight to the window (the
// lineup).
func (r *lookRenderer) drawPreview(a *App, views []unitView, cam rl.Camera3D) {
	r.reset()
	r.receive()
	for i, t := range r.tex {
		bindTexture(int32(unitDetail+i), t.ID)
	}
	rl.SetShaderValue(r.unit.Shader, r.unit.camPos, []float32{cam.Position.X, cam.Position.Y, cam.Position.Z}, rl.ShaderUniformVec3)
	for i := range views {
		v := &views[i]
		var pose *animPose
		if v.animated {
			pose = v.pose
		}
		r.queue(v, pose, false, mvec(cam.Position), float64(rl.GetScreenHeight()))
	}
	r.setPlain(0)
	r.flushUnits()
	r.setPlain(1)
}

// drawTreeShadows draws the shadows of Low's trees (lookflora.go), flattened on
// the ground, in two passes so overlaps stay even.
func (r *lookRenderer) drawTreeShadows(a *App, alpha float64) {
	planet := a.bodyPos(a.focus, alpha)
	rl.DrawRenderBatchActive()
	rl.ColorMask(false, false, false, false)
	r.drawFlora(planet, &r.flatInst.Material, 0)
	rl.ColorMask(true, true, true, true)
	rl.DisableDepthMask()
	r.drawFlora(planet, &r.flatInst.Material, 0)
	rl.EnableDepthMask()
}

// drawIcon draws d's model for a panel icon.
func (r *lookRenderer) drawIcon(d protocol.DefInfo, frame affine, c iconCam) bool {
	for i, t := range r.tex {
		bindTexture(int32(unitDetail+i), t.ID)
	}
	rl.SetShaderValue(r.unit.Shader, r.unit.camPos, v3f(c.pos), rl.ShaderUniformVec3)
	return r.drawNow(d.ID, d.Chassis, frame, teamColors[localPlayer], false)
}
