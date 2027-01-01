package client

import (
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Effects of the detailed look: explosions, smoke, sparks, shots, dust,
// wakes and wreckage. All of it is client-side and drawn from what the
// snapshots show; the sim knows nothing about it. Positions are local to a
// body, since bodies move.

type fxKind uint8

// Kinds, numbered as in lookFXFS.
const (
	fxSmoke fxKind = iota
	fxFire
	fxSpark
	fxShot
	fxFlash
	fxGlow
	fxRing
	fxScorch
	fxWake
	fxGate // the light in an open teleporter
	fxWave // the front of a shockwave, on the ground
	fxDome // and above it
)

// puff is one live particle.
type puff struct {
	kind        fxKind
	body        protocol.BodyID
	p, v        mathx.Vec3
	axis        mathx.Vec3 // surface normal of flat kinds
	s0, s1      float64    // size when born and when it dies
	age, life   float64    // seconds; a negative age waits
	turn, turnV float64
	drag, fall  float64 // 1/s, units/s²
	col         [3]float32
	a           float32
	seed        float32
	rank        fxRank
	floor       float64 // ground radius below, 0 = in the open
}

// chunk is a piece of wreckage in flight.
type chunk struct {
	body      protocol.BodyID
	p, v      mathx.Vec3
	axis      mathx.Vec3
	angle, w  float64
	size      float64
	age, life float64
	floor     float64
	mesh      int
	owner     int
	seed      float32
	stone     bool // a bit of a boulder, not of a machine
}

// lamp is a short-lived light.
type lamp struct {
	body      protocol.BodyID
	p         mathx.Vec3
	col       [3]float32
	reach     float64
	soft      float64 // > 0: it gets weaker with the square of the distance, as if it came from a ball of this size, and shines on the sea too
	age, life float64
	rank      fxRank
}

// fxRank is what an effect is worth when there are more than can be drawn,
// which is always so in a battle of a thousand units.
type fxRank uint8

const (
	rankMinor fxRank = iota // guns, hits, dust, exhausts and trails
	rankPlain               // the rest: above all, a unit blowing up
	rankBlast               // a commander or a titan going up
	rankNuke                // a nuclear missile, in flight and going off
	numRanks
)

const maxLamps = 8 // as in lookLib

// shotStyle is how a weapon's shots look.
type shotStyle uint8

const (
	shotBolt    shotStyle = iota // energy bolt in the team's color
	shotShell                    // cannon shell: a hot tracer
	shotMissile                  // smoke trail
	shotLance                    // the satellite's beam
	shotBomb
	shotMortar  // an arcing shell that trails smoke
	shotFire    // a ball of burning fuel
	shotUber    // the commander's Uber Cannon: a ball of light
	shotNuke    // a planet-killer: the missile itself, on a column of fire (nuke.go)
	shotStomp   // a titan's foot: nothing to see until it lands
	shotStorm   // lightning
	shotTorpedo // a line of foam
	shotUnit    // a unit out of the unit cannon, on fire at first
	shotFlak    // a shell that bursts into a dark cloud up in the air
)

var shotStyles = map[protocol.DefID]shotStyle{
	"light_tank": shotShell, "artillery_bot": shotMortar, "artillery_turret": shotMortar, "destroyer": shotShell, "frigate": shotShell, "commander": shotShell,
	"tank_adv": shotShell, "mortar_tank": shotMortar, "flame_tank": shotFire,
	"missile_ship": shotMissile, "anti_nuke_launcher": shotMissile, "missile_tower": shotMissile, "anti_orbital_turret": shotLance, "battleship": shotShell, "siege_cannon": shotMortar, "bomber_adv": shotBomb, "flak_cannon": shotFlak,
	"aa_turret": shotMissile, "aa_vehicle": shotMissile, "orbital_laser": shotLance, "orbital_platform": shotLance, "orbital_railgun": shotLance, "orbital_battleship": shotLance, "bomber": shotBomb,
	"titan_bot": shotStomp, "titan_vehicle": shotShell, "titan_air": shotStorm, "titan_orbital": shotLance,
	"bot_tesla": shotStorm, "bot_aa": shotMissile, "bot_bomb": shotBomb, "tank_armor": shotFire, "sea_scout": shotShell,
	"land_mine": shotBomb, "tank_hover": shotShell, "attack_sub": shotTorpedo, "drone": shotMissile, "drone_carrier": shotMissile, "nuclear_sub": shotMissile, "torpedo_launcher": shotTorpedo, "torpedo_launcher_adv": shotTorpedo, "hover_ship": shotShell, "bot_nanoswarm": shotLance, "unit_lobber": shotMissile, "unit_cannon": shotUnit, "solar_drone": shotLance, "strafer": shotShell, "bomber_missile": shotMissile, "bot_missile": shotMissile, "tank_flak": shotFlak, "tank_nuke": shotBomb, "support_commander": shotShell,
}

type shotInfo struct {
	style shotStyle
	power float64    // about 1 for a tank's gun
	at    mathx.Vec3 // where it was in the last snapshot, and its flight during that tick
	step  mathx.Vec3
	start mathx.Vec3 // where it was first seen
	reach float64    // of its splash
}

// landing is where a shot that vanished most likely burst: at its target if
// its next tick of flight would have passed through it, else where that tick
// would have taken it. ok is false when the target is gone.
func (s shotInfo) landing(at, target mathx.Vec3, radius float64, ok bool) mathx.Vec3 {
	end := at.Add(s.step)
	if !ok {
		return end
	}
	near := at
	if l := s.step.LenSq(); l > 1e-9 {
		near = at.Lerp(end, mathx.Clamp(target.Sub(at).Dot(s.step)/l, 0, 1))
	}
	if s.step == (mathx.Vec3{}) && at.Dist(target) < 40 {
		near = target // gone on its first tick: it was fired at something close
	}
	if near.Dist(target) > 1.3*radius {
		return end
	}
	return target.Add(at.Sub(target).Norm().Scale(math.Min(at.Dist(target), 3)))
}

type lookFX struct {
	shader   lookShader
	quad     rl.Mesh
	sheet    rl.Mesh // the same as a grid, for marks so large that the ground curves under them
	keep     []any
	right    int32
	up       int32
	amount   float64 // particles per event: 1 on High
	limit    int
	rank     fxRank        // of what is being added
	cold     bool          // and that burns blue (fallout.go)
	ranks    [numRanks]int // puffs alive of each
	puffs    []puff
	chunks   []chunk
	lamps    []lamp
	chunkM   [4]lookMesh // three bits of machine, and a stone
	chunkMat [4][numOwners][]rl.Matrix
	shots    map[protocol.ProjectileID]shotInfo
	mats     []rl.Matrix
	order    []fxOrder
	keys     []uint64
	sheets   []rl.Matrix // the large marks on the ground
	high     []rl.Matrix // what is above the clouds, when the camera is below them
	cover    []float64   // how much of the window each large puff covers
	rng      uint64
	trail    map[protocol.ProjectileID]mathx.Vec3 // where a missile last left smoke
	plume    map[protocol.EntityID]mathx.Vec3     // where a rocket last left smoke
	kite     map[protocol.EntityID]float64        // seconds until a hitscan gun's next tracer
	waves    []waveView                           // this frame's shockwaves (shockwave.go)
	dusty    map[protocol.WaveID]float64          // how far out each has stirred up dust

	// lay is the ground under a point and the way it leans, nil in tests
	lay func(protocol.BodyID, mathx.Vec3) (float64, mathx.Vec3)
}

type fxOrder struct {
	d float32
	m rl.Matrix
}

// farFirst is a key that sorts what is d away and the i-th of its list far to near.
func farFirst(d float32, i int) uint64 {
	return uint64(math.Float32bits(max(4e5-d, 0)))<<32 | uint64(uint32(i))
}

func newLookFX(q Quality) *lookFX {
	f := &lookFX{rank: rankPlain, shots: map[protocol.ProjectileID]shotInfo{}, trail: map[protocol.ProjectileID]mathx.Vec3{}, rng: 0x9E3779B97F4A7C15, kite: map[protocol.EntityID]float64{}, plume: map[protocol.EntityID]mathx.Vec3{}, dusty: map[protocol.WaveID]float64{}}
	own := levelsOf(q, nil)
	f.amount, f.limit = own.particleAmount()
	return f
}

func (f *lookFX) load(q Quality) (err error) {
	if f.shader, err = newLookShader(strings.ReplaceAll(lookFXVS, "SHEET", glf(sheetSize)), lookFS(q, lookLib, strings.NewReplacer("SHEET", glf(sheetSize), "WAVE", glf(waveMargin)).Replace(lookFXFS))); err != nil {
		return err
	}
	f.right, f.up = rl.GetShaderLocation(f.shader.Shader, "camRight"), rl.GetShaderLocation(f.shader.Shader, "camUp")
	pos := []float32{-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0}
	idx := []uint16{0, 1, 2, 0, 2, 3}
	mesh := &rl.Mesh{VertexCount: 4, TriangleCount: 2, Vertices: &pos[0], Indices: &idx[0]}
	rl.UploadMesh(mesh, false)
	f.quad, f.keep = *mesh, []any{pos, idx}
	const n = 16
	var gridPos []float32
	var gridIdx []uint16
	for y := range n + 1 {
		for x := range n + 1 {
			gridPos = append(gridPos, float32(2*x)/n-1, float32(2*y)/n-1, 0)
			if i := uint16(y*(n+1) + x); x < n && y < n {
				gridIdx = append(gridIdx, i, i+1, i+n+2, i, i+n+2, i+n+1)
			}
		}
	}
	grid := &rl.Mesh{VertexCount: int32(len(gridPos) / 3), TriangleCount: int32(len(gridIdx) / 3), Vertices: &gridPos[0], Indices: &gridIdx[0]}
	rl.UploadMesh(grid, false)
	f.sheet, f.keep = *grid, append(f.keep, gridPos, gridIdx)
	for i := range f.chunkM {
		if i == 3 {
			f.chunkM[i] = uploadLook(lookgen.Rock(5, lookgen.LOD2))
			break
		}
		f.chunkM[i] = uploadLook(lookgen.Chunk(i))
	}
	return nil
}

// rnd is a cheap random number in 0..1 (looks only: never the sim's).
func (f *lookFX) rnd() float64 {
	f.rng ^= f.rng << 13
	f.rng ^= f.rng >> 7
	f.rng ^= f.rng << 17
	return float64(f.rng>>11) / (1 << 53)
}

func (f *lookFX) span(lo, hi float64) float64 { return lo + (hi-lo)*f.rnd() }

// ball is a random point in the unit sphere.
func (f *lookFX) ball() mathx.Vec3 {
	for {
		v := mathx.V3(f.rnd()*2-1, f.rnd()*2-1, f.rnd()*2-1)
		if v.LenSq() < 1 {
			return v
		}
	}
}

// count is how many puffs an effect that would like n gets.
func (f *lookFX) count(n float64) int { return int(n*f.amount*f.thin(f.rank) + f.rnd()) }

// thin is the share of its puffs an effect of rank r gets: all of them until
// what matters as much takes up two fifths of the room, then fewer, and none
// from four fifths on. So in a
// crowd every explosion is thinner, instead of most of them missing.
func (f *lookFX) thin(r fxRank) float64 {
	n := 0
	for _, k := range f.ranks[r:] {
		n += k
	}
	return 1 - mathx.Clamp(2.5*float64(n)/float64(f.limit)-1, 0, 1)
}

// as gives what is added until the returned function is called rank r.
func (f *lookFX) as(r fxRank) func() {
	was := f.rank
	f.rank = r
	return func() { f.rank = was }
}

func (f *lookFX) add(p puff) {
	switch {
	case p.kind == fxScorch && !effects.on(effMarks), p.kind == fxRing && !effects.on(effRings),
		p.kind == fxSpark && !effects.on(effSparks), p.kind == fxWake && !effects.on(effWakes):
		return
	}
	if len(f.puffs) >= f.limit && !f.makeRoom() {
		return
	}
	if f.cold {
		switch p.kind {
		case fxFire, fxSpark, fxRing, fxScorch, fxGlow, fxFlash:
			p.col = colBurner
		case fxSmoke:
			p.col = [3]float32{0.72 * p.col[0], 0.84 * p.col[1], 1.12 * p.col[2]}
		}
	}
	if p.kind == fxScorch { // they lie there longest: a battle's would leave no room for anything else
		p.life *= max(0.1, f.thin(f.rank))
	}
	if (p.kind == fxRing || p.kind == fxScorch) && max(p.s0, p.s1) > sheetSize {
		p.axis = p.p.Norm() // the slope of one spot would lift a large mark's far side into the air
	}
	p.rank = f.rank
	f.ranks[p.rank]++
	p.seed = float32(f.rnd())
	if p.kind <= fxFire {
		p.turn, p.turnV = f.rnd()*6.28, f.span(-0.5, 0.5)
	}
	f.puffs = append(f.puffs, p)
}

// makeRoom takes a tenth of all puffs away for one that matters more than
// they do, those closest to fading out first. It reports whether it could.
func (f *lookFX) makeRoom() bool {
	below := 0
	for _, n := range f.ranks[:f.rank] {
		below += n
	}
	if below == 0 {
		return false
	}
	const steps = 32
	var n [steps]int // by how far gone they are
	gone := func(p *puff) int { return int(mathx.Clamp(p.age/p.life, 0, 0.999) * steps) }
	for i := range f.puffs {
		if p := &f.puffs[i]; p.rank < f.rank {
			n[gone(p)]++
		}
	}
	want, from := min(below, max(1, f.limit/10)), steps
	for sum := 0; from > 0 && sum < want; {
		from--
		sum += n[from]
	}
	was := len(f.puffs)
	f.puffs = slices.DeleteFunc(f.puffs, func(p puff) bool {
		if want == 0 || p.rank >= f.rank || gone(&p) < from {
			return false
		}
		want--
		f.ranks[p.rank]--
		return true
	})
	return len(f.puffs) < was
}

func (f *lookFX) light(l lamp) {
	if f.cold && l.life != burnLife {
		l.col = [3]float32{0.45 * l.col[0], 1.2 * l.col[1], 3 * l.col[2]}
	}
	l.rank = f.rank
	if len(f.lamps) < 64 {
		f.lamps = append(f.lamps, l)
		return
	}
	if i := slices.IndexFunc(f.lamps, func(o lamp) bool { return o.rank < l.rank }); i >= 0 {
		f.lamps[i] = l
	}
}

func (f *lookFX) reset() {
	f.puffs, f.chunks, f.lamps = f.puffs[:0], f.chunks[:0], f.lamps[:0]
	f.ranks = [numRanks]int{}
	clear(f.shots)
	clear(f.trail)
	clear(f.plume)
	clear(f.kite)
	clear(f.dusty)
}

var (
	colSmokeDark = [3]float32{0.26, 0.25, 0.24}
	colSmokeGrey = [3]float32{0.55, 0.54, 0.53}
	colSteam     = [3]float32{0.92, 0.93, 0.95}
	colDust      = [3]float32{0.66, 0.57, 0.44}
	colFireLight = [3]float32{1.0, 0.52, 0.18}
	colHot       = [3]float32{1.0, 0.72, 0.38}
	colWeld      = [3]float32{1.0, 0.76, 0.34}
	colIon       = [3]float32{0.45, 0.72, 1.0}
	white3       = [3]float32{1, 1, 1}
)

func teamLight(owner protocol.PlayerID) [3]float32 {
	c := teamColors[int(owner)%len(teamColors)]
	return [3]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// explode blows up something of radius r at local position p. grounded
// things also scorch the ground and throw dust.
func (f *lookFX) explode(body protocol.BodyID, p mathx.Vec3, r, floor float64, slope mathx.Vec3, grounded bool, owner protocol.PlayerID) {
	up := p.Norm()
	big := math.Sqrt(r / 6) // 1 for a tank
	at := func(k float64) mathx.Vec3 { return p.Add(f.ball().Scale(r * k)) }
	lift := func(k float64) mathx.Vec3 { return f.ball().Add(up.Scale(0.5)).Scale(k * big) }
	fl := 0.0
	if grounded {
		fl = floor
	}
	f.add(puff{kind: fxFlash, body: body, p: p, s0: r * 3.6, s1: r * 4.6, life: 0.16 * big, col: colHot, a: 0.5})
	full := f.rnd() < 2*f.thin(f.rank) // when hundreds die at once, some get the flash alone, so that all have one
	if full {
		f.add(puff{kind: fxGlow, body: body, p: p, s0: r * 5, s1: r * 4, life: 0.4 * big, col: colFireLight, a: 0.4})
	}
	f.light(lamp{body: body, p: p.Add(up.Scale(r * 0.8)), col: [3]float32{40, 19, 6.5}, reach: r * 9, life: 0.7 * big})
	for range f.count(15 * big) {
		f.add(puff{kind: fxFire, body: body, p: at(0.55), v: lift(13), s0: r * f.span(0.25, 0.5), s1: r * f.span(0.8, 1.35), life: f.span(0.45, 0.95) * big, age: -f.rnd() * 0.12, drag: 2.6, fall: -4, col: white3, a: 1, floor: fl})
	}
	for range f.count(11 * big) {
		f.add(puff{kind: fxSmoke, body: body, p: at(0.6), v: lift(5).Add(up.Scale(3 * big)), s0: r * f.span(0.4, 0.7), s1: r * f.span(1.3, 2.2), life: f.span(1.6, 3.4) * big, age: -f.span(0.12, 0.4), drag: 1.1, fall: -1.2, col: colSmokeDark, a: 0.75, floor: fl})
	}
	if grounded { // a column that hangs over the wreck
		for i := range f.count(10 * big) {
			f.add(puff{kind: fxSmoke, body: body, p: at(0.35), v: up.Scale(f.span(4, 7) * big), s0: r * 0.35, s1: r * f.span(1.2, 2), life: f.span(2.5, 4.5) * big, age: -0.3 - 0.22*float64(i), drag: 0.35, col: colSmokeDark, a: 0.6, floor: fl})
		}
	}
	for range f.count(26 * big) {
		f.add(puff{kind: fxSpark, body: body, p: at(0.3), v: lift(38), s0: 0.13 * big, s1: 0.05, life: f.span(0.4, 1.2), drag: 0.7, fall: 26, a: 1})
	}
	for range f.count(5 * big) {
		f.chunks = append(f.chunks, chunk{body: body, p: at(0.5), v: lift(11).Add(up.Scale(7)), axis: f.ball().Norm(), w: f.span(-14, 14),
			size: r * f.span(0.12, 0.3), life: f.span(3, 6), floor: floor, mesh: int(f.rnd() * 3), owner: int(owner) % numOwners, seed: float32(f.rnd())})
	}
	if !grounded || !full {
		return
	}
	g := up.Scale(floor + 0.25)
	f.add(puff{kind: fxRing, body: body, p: g, axis: slope, s0: r * 0.8, s1: r * 5.5, life: 0.5 * big, a: 1})
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.15), axis: slope, s0: r * 1.5, s1: r * 1.5, life: 28, turn: f.rnd() * 6, a: 1})
	side := up.AnyPerp().Norm()
	for range f.count(12 * big) {
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(r * 0.8)), v: d.Scale(f.span(9, 17) * big).Add(up.Scale(1.5)), s0: r * 0.3, s1: r * f.span(0.8, 1.3), life: f.span(0.8, 1.7), drag: 2.2, col: colDust, a: 0.5, floor: floor})
	}
}

// blast is a death explosion that reaches reach: a flash, dust running outward,
// and a rolling cloud (R3). Its shockwave is drawn from the snapshots (shockwave.go).
func (f *lookFX) blast(body protocol.BodyID, p mathx.Vec3, reach, floor float64, slope mathx.Vec3) {
	defer f.as(rankBlast)()
	up := p.Norm()
	c := up.Scale(floor + reach*0.06)
	f.add(puff{kind: fxFlash, body: body, p: c, s0: reach * 0.7, s1: reach * 1.3, life: 0.35, col: white3, a: 1})
	f.add(puff{kind: fxGlow, body: body, p: c, s0: reach * 1.5, s1: reach * 1.1, life: 1.6, col: colFireLight, a: 0.8})
	f.light(lamp{body: body, p: up.Scale(floor + reach*0.25), col: [3]float32{90, 60, 34}, reach: reach * 1.6, life: 1.4})
	g := up.Scale(floor + 0.3)
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.16), axis: slope, s0: reach * 0.3, s1: reach * 0.3, life: 45, a: 1})
	side := up.AnyPerp().Norm()
	for range f.count(70) {
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(reach * f.span(0.05, 0.2))), v: d.Scale(reach * f.span(0.5, 0.9)).Add(up.Scale(f.span(2, 7))),
			s0: reach * 0.05, s1: reach * f.span(0.1, 0.18), life: f.span(1.4, 2.8), drag: 1.1, col: colDust, a: 0.6, floor: floor})
	}
	for range f.count(60) {
		q := c.Add(f.ball().Scale(reach * 0.13))
		f.add(puff{kind: fxFire, body: body, p: q, v: q.Sub(c).Scale(1.6).Add(up.Scale(reach * f.span(0.1, 0.32))), s0: reach * 0.06, s1: reach * f.span(0.12, 0.22),
			life: f.span(0.8, 1.7), age: -f.rnd() * 0.2, drag: 1.5, col: white3, a: 1, floor: floor})
	}
	for i := range f.count(50) { // the column and its cap
		h := reach * f.span(0.05, 0.5)
		q := up.Scale(floor + h).Add(f.ball().Scale(reach * (0.04 + 0.2*h/reach)))
		f.add(puff{kind: fxSmoke, body: body, p: q, v: up.Scale(reach * f.span(0.05, 0.13)), s0: reach * 0.08, s1: reach * f.span(0.18, 0.28),
			life: f.span(3, 6), age: -0.25 - 0.012*float64(i), drag: 0.5, col: colSmokeDark, a: 0.7, floor: floor})
	}
	for range f.count(90) {
		f.add(puff{kind: fxSpark, body: body, p: c, v: f.ball().Add(up.Scale(0.5)).Scale(reach * 0.8), s0: 0.35, s1: 0.1, life: f.span(0.7, 2), drag: 0.6, fall: 26, a: 1})
	}
}

// quakeReach is how far a stomp does its full damage (sim/defs, the Colossus).
const quakeReach = 80

// quake is a titan's stomp that flattens everything within reach: rings that run
// over the ground, a wall of dust and flying dirt.
func (f *lookFX) quake(body protocol.BodyID, p mathx.Vec3, reach, floor float64, slope mathx.Vec3) {
	up := p.Norm()
	g := up.Scale(floor + 0.3)
	for i := range 3 {
		f.add(puff{kind: fxRing, body: body, p: g, axis: slope, s0: reach * 0.12, s1: reach * (1.15 - 0.2*float64(i)), life: 0.7 + 0.2*float64(i), age: -0.1 * float64(i), a: 0.9})
	}
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.16), axis: slope, s0: reach * 0.22, s1: reach * 0.22, life: 14, turn: f.rnd() * 6, a: 0.6})
	side := up.AnyPerp().Norm()
	for range f.count(46) {
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(reach * f.span(0.12, 0.3))), v: d.Scale(reach * f.span(0.7, 1.3)).Add(up.Scale(f.span(2, 6))),
			s0: reach * 0.04, s1: reach * f.span(0.09, 0.16), life: f.span(0.9, 1.8), drag: 1.7, col: colDust, a: 0.6, floor: floor})
	}
	for range f.count(40) {
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSpark, body: body, p: g.Add(d.Scale(reach * 0.2)), v: d.Scale(f.span(10, 34)).Add(up.Scale(f.span(8, 26))), s0: 0.3, s1: 0.12, life: f.span(0.6, 1.3), fall: 30, a: 0.7})
	}
}

// bolt is a jagged line of lightning between two points, as legs.
func (f *lookFX) bolt(from, to mathx.Vec3, leg func(mid, half mathx.Vec3)) {
	const n = 7
	way, at := to.Sub(from), from
	for i := 1; i <= n; i++ {
		next := from.Add(way.Scale(float64(i) / n))
		if i < n {
			next = next.Add(f.ball().Scale(way.Len() * 0.07))
		}
		h := next.Sub(at).Scale(0.5)
		leg(at.Add(h), h)
		at = next
	}
}

// burn scorches the ground r around p in many marks, each lying on its own piece of
// ground: one so large hangs over the dips, and a hill cuts it off with a sharp edge.
func (f *lookFX) burn(body protocol.BodyID, p mathx.Vec3, r, floor, life float64, slope mathx.Vec3) {
	const size, step = sheetSize - 0.5, 20.0
	up := p.Norm()
	side := up.AnyPerp().Norm()
	for ring := 0; float64(ring)*step <= max(r-size, 0); ring++ {
		n := max(6*ring, 1)
		for i := range n {
			d := rotateAbout(mathx.Vec3{}, up, 2*math.Pi*(float64(i)+f.span(-0.2, 0.2))/float64(n)).applyDir(side)
			q := up.Scale(floor).Add(d.Scale(float64(ring) * step))
			h, lean := floor, slope
			if f.lay != nil {
				h, lean = f.lay(body, q)
			}
			f.add(puff{kind: fxScorch, body: body, p: q.Norm().Scale(h + 0.2), axis: lean, s0: size, s1: size, life: life, turn: f.rnd() * 6, a: 1})
		}
	}
}

// touchdown is a commander arriving from orbit (G12): the trail it came down
// in, and the dust it stands in.
func (f *lookFX) touchdown(body protocol.BodyID, p mathx.Vec3, r, floor float64, slope mathx.Vec3) {
	up := p.Norm()
	g := up.Scale(floor + 0.3)
	f.add(puff{kind: fxFlash, body: body, p: up.Scale(floor + r), s0: r * 2, s1: r * 4, life: 0.25, col: white3, a: 1})
	f.light(lamp{body: body, p: up.Scale(floor + r*2), col: [3]float32{40, 28, 16}, reach: r * 9, life: 0.9})
	f.add(puff{kind: fxRing, body: body, p: g, axis: slope, s0: r * 0.5, s1: r * 6, life: 0.7, a: 0.8})
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.16), axis: slope, s0: r * 1.6, s1: r * 1.6, life: 30, a: 0.9})
	side := up.AnyPerp().Norm()
	for range f.count(60) {
		d := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(r * f.span(0.6, 1.4))), v: d.Scale(r * f.span(2, 5)).Add(up.Scale(f.span(1, 5))),
			s0: r * 0.3, s1: r * f.span(0.9, 1.6), life: f.span(1.2, 2.6), drag: 1.6, col: colDust, a: 0.6, floor: floor})
	}
	n := f.count(46)
	for i := range n { // the trail, thinner the higher
		h := float64(i) / float64(n)
		q := up.Scale(floor + r*(1+26*h)).Add(f.ball().Scale(r * 0.35))
		f.add(puff{kind: fxSmoke, body: body, p: q, v: f.ball().Scale(1.2), s0: r * (0.75 - 0.5*h), s1: r * (1.5 - 0.7*h), life: f.span(1.6, 3.2), drag: 0.8, fall: -1, col: colSmokeGrey, a: float32(0.6 - 0.35*h)})
		if h < 0.5 {
			f.add(puff{kind: fxFire, body: body, p: q, v: up.Scale(-6), s0: r * 0.6, s1: r * 0.2, life: f.span(0.2, 0.55), col: white3, a: 1})
		}
	}
	for range f.count(30) {
		f.add(puff{kind: fxSpark, body: body, p: g, v: f.ball().Add(up.Scale(0.8)).Scale(r * 4), s0: 0.3, s1: 0.1, life: f.span(0.5, 1.3), drag: 0.6, fall: 26, a: 1})
	}
}

// hit is a shot landing.
func (f *lookFX) hit(body protocol.BodyID, p mathx.Vec3, s shotInfo, floor float64, slope mathx.Vec3, team [3]float32) {
	if s.style == shotStomp {
		f.quake(body, p, quakeReach, floor, slope)
		return
	}
	if s.style == shotNuke && p.Len()-floor < nukeLow {
		f.mushroom(body, p, s.reach, floor, slope)
		return
	}
	switch s.style {
	case shotUber:
	case shotNuke: // shot down
		defer f.as(rankNuke)()
	default:
		defer f.as(rankMinor)()
	}
	up := p.Norm()
	k := s.power
	low := p.Len()-floor < 3.5
	fl := 0.0
	if low {
		fl = floor
	}
	col := colHot
	if s.style == shotBolt || s.style == shotLance {
		col = team
	}
	if s.style == shotStorm {
		col = colIon
		f.add(puff{kind: fxRing, body: body, p: up.Scale(floor + 0.3), axis: slope, s0: 3 * k, s1: 9 * k, life: 0.3, a: 0.8})
		for range 2 {
			f.bolt(s.start, p, func(mid, half mathx.Vec3) {
				f.add(puff{kind: fxShot, body: body, p: mid, v: half, s0: 0.4 * k, s1: 0.06 * k, life: f.span(0.15, 0.3), col: colIon, a: 1})
			})
		}
	}
	f.add(puff{kind: fxFlash, body: body, p: p, s0: 3.2 * k, s1: 4 * k, life: 0.12, col: col, a: 0.9})
	f.light(lamp{body: body, p: p.Add(up), col: [3]float32{14 * col[0] * float32(k), 14 * col[1] * float32(k), 14 * col[2] * float32(k)}, reach: 12 * k, life: 0.18})
	for range f.count(7 * k) {
		f.add(puff{kind: fxSpark, body: body, p: p, v: f.ball().Add(up.Scale(0.6)).Scale(22), s0: 0.08, s1: 0.03, life: f.span(0.2, 0.6), fall: 26, a: 0.9})
	}
	if s.style != shotBolt {
		for range f.count(4 * k) {
			f.add(puff{kind: fxFire, body: body, p: p.Add(f.ball().Scale(0.6 * k)), v: f.ball().Add(up).Scale(5), s0: 0.6 * k, s1: 1.9 * k, life: f.span(0.25, 0.5), drag: 2, col: white3, a: 0.9, floor: fl})
		}
	}
	if s.style == shotFlak && !low { // a black cloud that hangs there for a while
		for range f.count(3) {
			f.add(puff{kind: fxSmoke, body: body, p: p.Add(f.ball().Scale(1.6 * k)), v: f.ball().Scale(1.5), s0: 1.2 * k, s1: f.span(3, 4.4) * k, life: f.span(0.9, 1.7), drag: 1.5, col: colSmokeDark, a: 0.7})
		}
	}
	if !low {
		return
	}
	for range f.count(4 * k) {
		f.add(puff{kind: fxSmoke, body: body, p: p, v: f.ball().Scale(3).Add(up.Scale(4)), s0: 0.6 * k, s1: 2.6 * k, life: f.span(0.6, 1.3), drag: 1.6, col: colDust, a: 0.45, floor: fl})
	}
	if k >= 1.2 {
		f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.12), axis: slope, s0: 1.8 * k, s1: 1.8 * k, life: 12, turn: f.rnd() * 6, a: 0.8})
	}
}

// muzzle is a gun firing from p along d.
func (f *lookFX) muzzle(body protocol.BodyID, p, d mathx.Vec3, s shotInfo, team [3]float32) {
	if s.style == shotStomp {
		return
	}
	if !effects.on(effFlashes) {
		return
	}
	defer f.as(rankMinor)()
	k := s.power
	col := colHot
	if s.style == shotStorm {
		col = colIon
	} else if s.style == shotBolt || s.style == shotLance {
		col = [3]float32{0.5 + team[0]/2, 0.5 + team[1]/2, 0.5 + team[2]/2}
	}
	b, fire := math.Min(k, 1.5), colFireLight // a short tongue of fire, not a ball of light
	if s.style == shotBolt || s.style == shotLance || s.style == shotStorm {
		fire = col
	}
	f.add(puff{kind: fxShot, body: body, p: p.Add(d.Scale(1.4 * b)), axis: d.Scale(1.6 * b), s0: 0.65 * b, s1: 0.85 * b, life: 0.07, col: fire, a: 1})
	f.light(lamp{body: body, p: p.Add(d.Scale(1.5)), col: [3]float32{12 * col[0] * float32(k), 12 * col[1] * float32(k), 12 * col[2] * float32(k)}, reach: 13 * k, life: 0.12})
	if s.style == shotBolt || s.style == shotLance || s.style == shotBomb || s.style == shotStorm {
		return
	}
	for i := range f.count(3 * k) {
		f.add(puff{kind: fxFire, body: body, p: p.Add(d.Scale(float64(i) * 0.5 * k)), v: d.Scale(14 - 3*float64(i)), s0: 0.35 * k, s1: 0.9 * k, life: 0.14, col: white3, a: 1})
	}
	for range f.count(4 * k) {
		f.add(puff{kind: fxSmoke, body: body, p: p, v: d.Scale(f.span(2, 9)).Add(f.ball().Scale(1.5)), s0: 0.4 * k, s1: 1.7 * k, life: f.span(0.5, 1.1), drag: 2.5, fall: -1, col: colSmokeGrey, a: 0.35})
	}
}

// cannonBlast is the unit cannon going off: a flash and a jet of fire out of
// the muzzle, two more sideways out of its brake, smoke that rolls on, and dust
// off the ground around its foot. p and foot are body-local, d is the barrel's way.
func (f *lookFX) cannonBlast(body protocol.BodyID, p, d, foot, up mathx.Vec3) {
	defer f.as(rankMinor)()
	f.add(puff{kind: fxFlash, body: body, p: p.Add(d.Scale(3)), s0: 9, s1: 15, life: 0.11, col: colHot, a: 1})
	f.light(lamp{body: body, p: p.Add(d.Scale(4)), col: [3]float32{42 * colHot[0], 42 * colHot[1], 42 * colHot[2]}, reach: 65, life: 0.16})
	for i := range f.count(7) {
		k := float64(i)
		f.add(puff{kind: fxFire, body: body, p: p.Add(d.Scale(1.7 * k)), v: d.Scale(46 - 5*k).Add(f.ball().Scale(3)), s0: 2.2 + 0.25*k, s1: 5 - 0.35*k, life: f.span(0.16, 0.3), drag: 3, col: white3, a: 1})
	}
	side := d.Cross(up)
	if side.LenSq() < 1e-6 {
		side = up.AnyPerp()
	}
	side = side.Norm()
	for _, s := range [2]float64{1, -1} {
		for range f.count(2) {
			f.add(puff{kind: fxFire, body: body, p: p.Sub(d.Scale(2.5)).Add(side.Scale(4.5 * s)), v: side.Scale(26 * s).Sub(d.Scale(5)), s0: 1.2, s1: 3, life: f.span(0.12, 0.22), drag: 3, col: white3, a: 0.9})
		}
	}
	for range f.count(9) {
		f.add(puff{kind: fxSmoke, body: body, p: p, v: d.Scale(f.span(6, 30)).Add(f.ball().Scale(5)), s0: 2, s1: f.span(6, 9), life: f.span(0.9, 1.9), drag: 2.4, fall: -1.5, col: colSmokeGrey, a: 0.34})
	}
	for range f.count(10) {
		out := f.ball().ProjectOnPlane(up).Norm()
		f.add(puff{kind: fxSmoke, body: body, p: foot.Add(out.Scale(16)).Add(up.Scale(0.6)), v: out.Scale(f.span(14, 24)).Add(up.Scale(1.5)), s0: 1.6, s1: f.span(4, 6.5), life: f.span(0.6, 1.2), drag: 3, col: colDust, a: 0.3, floor: foot.Len()})
	}
}

// shotPowers is how hard weapons hit; the others count as 1.
var shotPowers = map[protocol.DefID]float64{
	"commander": 1.5, "assault_bot": 0.55, "artillery_bot": 1.25, "destroyer": 1.7, "frigate": 1.15,
	"laser_tower": 1.4, "artillery_turret": 2.6, "aa_turret": 0.7, "aa_vehicle": 0.9, "bomber": 2.4, "orbital_laser": 3.6, "orbital_platform": 1.4, "orbital_railgun": 3, "orbital_battleship": 2, "orbital_fighter": 0.7, "fighter": 0.5,
	"assault_bot_adv": 0.8, "sniper_bot": 1.8, "laser_tower_adv": 1.2, "tank_adv": 1.5, "mortar_tank": 2.8, "flame_tank": 2.6,
	"missile_ship": 3, "battleship": 1.9, "siege_cannon": 5, "bomber_adv": 4, "flak_cannon": 1.3, "gunship": 0.6, "fighter_adv": 0.7,
	"titan_vehicle": 3.6, "titan_air": 3.4, "titan_orbital": 1.6,
	"bot_tesla": 0.9, "bot_aa": 0.5, "bot_bomb": 2.6, "attack_vehicle": 0.5, "tank_armor": 1, "sea_scout": 0.7, "tank_flak": 0.7, "land_mine": 2.6, "tank_hover": 1.2, "attack_sub": 1.8, "drone": 0.6, "drone_carrier": 1, "nuclear_sub": 1.1, "torpedo_launcher": 1.8, "torpedo_launcher_adv": 1.8, "hover_ship": 1.6, "bot_nanoswarm": 0.35, "unit_lobber": 1, "unit_cannon": 2, "solar_drone": 0.5, "strafer": 0.6, "bomber_missile": 3, "bot_missile": 2.4, "support_commander": 2, "tank_nuke": 3,
}

// secondStyle is how the shots of d's second weapon look.
func secondStyle(d protocol.DefInfo) shotStyle {
	if d.SecondTorpedo {
		return shotTorpedo
	}
	return shotMissile
}

// styleOf is how def's shots look and how hard they hit.
func (a *App) styleOf(def protocol.DefID) shotInfo {
	p := shotPowers[def]
	if p == 0 {
		p = 1
	}
	return shotInfo{style: shotStyles[def], power: p}
}

// styleOfShot is styleOf for the shot p: a gun that shoots at the ground too sends
// missiles after aircraft.
func (a *App) styleOfShot(p *protocol.ProjectileState) shotInfo {
	d, s := a.catalog[p.From], a.styleOf(p.From)
	if p.Second {
		s.style, s.power = secondStyle(d), 1
	} else if d.WeaponHomes && s.style == shotShell && !p.Special && a.shotInAir(p) {
		s.style = shotMissile
	}
	return s
}

// slopeAt is the ground's normal under a body-local point.
func (a *App) slopeAt(body protocol.BodyID, p mathx.Vec3) mathx.Vec3 {
	up := p.Norm()
	e1 := up.AnyPerp().Norm()
	e2 := up.Cross(e1)
	at := func(d mathx.Vec3) mathx.Vec3 {
		q := p.Add(d.Scale(3)).Norm()
		g, ok := a.ground(body, q)
		if !ok {
			g = p.Len()
		}
		return q.Scale(g)
	}
	n := at(e1).Sub(at(e1.Scale(-1))).Cross(at(e2).Sub(at(e2.Scale(-1))))
	if n.LenSq() < 1e-9 {
		return up
	}
	n = n.Norm()
	if n.Dot(up) < 0 {
		n = n.Scale(-1)
	}
	return n
}

// note turns what changed between two snapshots into effects. It runs after
// every sim step.
func (f *lookFX) note(a *App) {
	hidden := func(b protocol.BodyID, p mathx.Vec3, o protocol.PlayerID) bool { return a.fogHidden(b, p, o) }
	floorAt := func(b protocol.BodyID, p mathx.Vec3) float64 { g, _ := a.ground(b, p); return g }
	f.lay = func(b protocol.BodyID, p mathx.Vec3) (float64, mathx.Vec3) { return floorAt(b, p), a.slopeAt(b, p) }
	// Shots first: a missile's cloud comes before the units it kills use up the room.
	vanished(a.prev.Projectiles, a.curr.Projectiles, func(p *protocol.ProjectileState) protocol.ProjectileID { return p.ID }, func(p protocol.ProjectileState) {
		s, ok := f.shots[p.ID]
		if !ok {
			s = shotInfo{power: 1}
		}
		s.reach = p.Splash
		delete(f.shots, p.ID)
		delete(f.trail, p.ID)
		if hidden(p.Body, p.Pos, p.Owner) && s.style != shotNuke { // that one everybody sees
			return
		}
		t, seen := a.unitLocal(p.Target, p.Body)
		at := s.landing(a.shotAt(&p), t, a.targetRadius(p.Target), seen)
		g := floorAt(p.Body, at)
		f.hit(p.Body, liftAbove(at, g+0.6), s, g, a.slopeAt(p.Body, at), teamLight(p.Owner))
	})
	vanished(a.prev.Units, a.curr.Units, func(u *protocol.UnitState) protocol.EntityID { return u.ID }, func(u protocol.UnitState) {
		if u.Body == 0 || bodyGone(a.curr, u.Body) || hidden(u.Body, u.Pos, u.Owner) || u.Built < 1 && u.Health > 0.5*u.MaxHealth*u.Built || leftWhole(&u, a.doorways(&a.curr), a.catalog) {
			return
		}
		if a.cfg.FakeUnits > 0 && u.ID >= fakeIDBase {
			return
		}
		r, pos := a.unitRadius(u.Def), a.unitAt(&u)
		lay := a.catalog[u.Def].Layer
		grounded := lay == protocol.LayerLand
		f.cold = a.cold(u.Def)
		defer func() { f.cold = false }()
		if b := a.catalog[u.Def].BlastRadius; b > 0 && !f.cold {
			f.blast(u.Body, pos, b, floorAt(u.Body, pos), a.slopeAt(u.Body, pos))
		}
		f.explode(u.Body, pos.Add(pos.Norm().Scale(r*0.6)), r, floorAt(u.Body, pos), a.slopeAt(u.Body, pos), grounded, u.Owner)
	})
	for i := range a.curr.Fallouts { // the blast itself: everybody sees it, wherever it is
		if v := &a.curr.Fallouts[i]; v.Age <= 2 && !hadFallout(&a.prev, v.ID) {
			f.cold = true
			g := floorAt(v.Body, v.Pos)
			f.blast(v.Body, v.Pos, v.Radius, g, a.slopeAt(v.Body, v.Pos))
			f.cold = false
		}
	}
	for _, p := range a.curr.Projectiles {
		s, ok := f.shots[p.ID]
		at := a.shotAt(&p)
		if !ok {
			s = a.styleOfShot(&p)
			if a.catalog[p.From].Magazine > 0 && p.Special {
				s.style, s.power = shotNuke, 6
			} else if p.Special {
				s.style, s.power = shotUber, 4.5
			}
			s.start = at
		} else {
			s.step = at.Sub(s.at)
		}
		s.at = at
		f.shots[p.ID] = s
	}
}

// each is what a unit gives off as it moves, works, burns and fires.
func (f *lookFX) each(a *App, r *lookRenderer, dt float64, cam mathx.Vec3) {
	defer f.as(rankMinor)()
	often := dt * f.amount * f.thin(rankMinor)
	every := func(perSecond float64) bool { return f.rnd() < perSecond*often }
	for i := range a.units {
		v := &a.units[i]
		if travels(&v.state) && v.center.Dist(cam) < 1500 {
			f.voyage(r, v)
		}
		if v.launch > 0 && v.state.Body == a.focus && v.center.Dist(cam) < 2500 && r.rides(v) {
			f.liftoff(a, v, dt)
			continue
		}
		if v.off || v.tiny || v.state.Body == 0 || v.state.Built < 1 {
			continue
		}
		u := r.unitOf(v.state.Def, v.info.Chassis)
		if u == nil {
			continue
		}
		d := v.center.Dist(cam)
		if v.state.Open {
			f.gate(a, v, d, dt)
		}
		if d > 420 {
			continue
		}
		body := v.state.Body
		c := v.center.Sub(v.local) // the body's center
		R := max(v.info.Radius, 1)
		floor := v.ground.Sub(c).Len()
		if v.info.Layer == protocol.LayerAir || v.info.Layer == protocol.LayerOrbital {
			floor = 0
		}
		local := func(m lookgen.Mark) mathx.Vec3 { return lookMark(v, m).Sub(c) }
		team := teamLight(v.state.Owner)

		if v.info.Holds > 0 && v.animated && v.pose.fired { // the other guns: startShot (gunaim.go)
			for _, m := range u.muzzles {
				p := local(m)
				back := gunRest(v.model, lookGroups[m.Group], raisedRest(v.state.Def)).Scale(0.3)
				f.cannonBlast(body, p, p.Sub(local(lookgen.Mark{Group: m.Group, P: m.P.Sub(back)})).Norm(), v.up.Scale(floor), v.up)
			}
		}
		if hitscan(v.state.Def) && v.state.WeaponTarget != 0 && dt > 0 { // hitscan: no projectile to draw
			f.kite[v.state.ID] -= dt
			if t, ok := a.unitView(v.state.WeaponTarget); ok && f.kite[v.state.ID] <= 0 && t.center.Dist(v.center) < v.info.WeaponRange+10 {
				if to := t.center.Sub(v.center); to.Norm().Dot(v.xform.Z.Norm()) > 0.7 {
					f.kite[v.state.ID] = 0.5
					p := local(u.muzzles[int(f.rnd()*float64(len(u.muzzles)))%len(u.muzzles)])
					f.muzzle(body, p, v.xform.Z.Norm(), a.styleOf(v.state.Def), team)
					f.add(puff{kind: fxShot, body: body, p: p.Add(to.Scale(0.5)), v: to.Scale(0.5), s0: 0.22, s1: 0.1, life: 0.09, col: team, a: 0.8})
					f.hit(body, t.local, shotInfo{style: shotBolt, power: 0.5}, 0, v.up, team)
				}
			}
		}
		// Damage: smoke below half health, fire below a quarter.
		if v.state.MaxHealth > 0 && effects.on(effBurning) {
			h := v.state.Health / v.state.MaxHealth
			if h < 0.5 && every(14*(0.6-h)) {
				p := v.local.Add(f.ball().Scale(R * 0.4))
				f.add(puff{kind: fxSmoke, body: body, p: p, v: v.up.Scale(f.span(4, 7)), s0: R * 0.18, s1: R * f.span(0.6, 1), life: f.span(1.2, 2.6), drag: 0.6, col: colSmokeDark, a: 0.6})
			}
			if h < 0.25 && every(16) {
				f.add(puff{kind: fxFire, body: body, p: v.local.Add(f.ball().Scale(R * 0.35)), v: v.up.Scale(4), s0: R * 0.12, s1: R * 0.3, life: f.span(0.3, 0.6), drag: 1, col: white3, a: 0.8})
			}
		}
		pace := speedFrac(v.speed, R)
		working := v.state.Building != 0
		lay := v.info.Layer
		if v.info.Hovers {
			lay = v.state.Layer // a wake over water, dust over land
			if pace > 0.2 && lay == protocol.LayerLand && effects.on(effDust) && every(14*pace) {
				f.add(puff{kind: fxSmoke, body: body, p: v.local.Add(f.ball().Scale(R * 0.7)).Norm().Scale(floor + 0.3), v: v.up.Scale(1).Add(f.ball().Scale(3)), s0: R * 0.12, s1: R * f.span(0.4, 0.7), life: f.span(0.8, 1.6), drag: 1, col: colDust, a: 0.28, floor: floor})
			}
		}
		dusts := effects.on(effDust)
		switch lay {
		case protocol.LayerLand:
			if !dusts {
				break
			}
			if v.info.Kind == protocol.DefStructure {
				for _, m := range u.exhausts {
					if working && every(7) {
						f.add(puff{kind: fxSmoke, body: body, p: local(m), v: v.up.Scale(f.span(3, 5)), s0: R * 0.05, s1: R * f.span(0.18, 0.3), life: f.span(1.4, 2.6), drag: 0.4, col: colSmokeGrey, a: 0.4})
					}
				}
				break
			}
			if v.animated && v.pose.landed != 0 && R > heavyFoot {
				f.footfall(v, c, floor, R)
			}
			if u.belt > 0 { // tracks grind the ground as they turn, too
				pace = math.Max(pace, 0.7*math.Min(math.Abs(v.turn), 1))
			}
			if u.belt > 0 && pace > 0.2 && every(16*pace) { // dust behind the tracks
				back := v.xform.apply(mathx.V3(0.6*math.Copysign(1, f.rnd()-0.5), 0.08, -0.95)).Sub(c)
				f.add(puff{kind: fxSmoke, body: body, p: back, v: v.up.Scale(1.4).Add(f.ball()), s0: R * 0.1, s1: R * f.span(0.35, 0.6), life: f.span(0.8, 1.7), drag: 1, col: colDust, a: 0.32, floor: floor})
			}
			for _, m := range u.exhausts {
				if every(1 + 7*pace) {
					f.add(puff{kind: fxSmoke, body: body, p: local(m), v: v.up.Scale(2).Sub(v.xform.Z.Norm().Scale(1.5)), s0: R * 0.04, s1: R * 0.2, life: f.span(0.5, 1), drag: 1, col: colSmokeGrey, a: 0.28})
				}
			}
		case protocol.LayerNaval:
			if v.info.Kind == protocol.DefStructure {
				if len(u.exhausts) > 0 && dusts && working && every(6) {
					f.add(puff{kind: fxSmoke, body: body, p: local(u.exhausts[0]), v: v.up.Scale(4), s0: R * 0.05, s1: R * 0.25, life: 2, drag: 0.4, col: colSmokeGrey, a: 0.4})
				}
				break
			}
			if pace > 0.15 {
				sea := v.up.Scale(floor + 0.18)
				if every(20 * pace) { // a trail astern, and foam peeling off the bow
					f.add(puff{kind: fxWake, body: body, p: sea.Sub(v.xform.Z.Scale(0.95)).Add(v.xform.X.Scale(f.span(-0.2, 0.2))), axis: v.up, s0: R * 0.25, s1: R * 0.75, life: f.span(2.2, 3.6), turn: f.rnd() * 6, a: 0.55})
				}
				if every(16 * pace) {
					s := math.Copysign(1, f.rnd()-0.5)
					f.add(puff{kind: fxWake, body: body, p: sea.Add(v.xform.Z.Scale(0.78)).Add(v.xform.X.Scale(0.2 * s)), v: v.xform.X.Norm().Scale(2.4 * s), axis: v.up, s0: R * 0.12, s1: R * 0.4, life: f.span(1.2, 2), turn: f.rnd() * 6, a: 0.7})
				}
			}
			for _, m := range u.exhausts {
				if dusts && every(1.5+4*pace) {
					f.add(puff{kind: fxSmoke, body: body, p: local(m), v: v.up.Scale(2.5), s0: R * 0.05, s1: R * 0.22, life: f.span(1, 1.8), drag: 0.8, col: colSmokeGrey, a: 0.32})
				}
			}
		default: // engines: a flame every frame, longer with speed
			if !effects.on(effEngines) {
				break
			}
			for _, m := range u.exhausts {
				p := lookMark(v, m)
				back := lookMark(v, lookgen.Mark{Group: m.Group, P: m.P.Sub(mathx.V3(0, 0, 0.2))}).Sub(p).Norm()
				if v.state.Def == "orbital_lander" {
					back = v.up.Scale(-1)
				}
				hot := colIon
				if v.state.Def == "bomber" || v.state.Def == "bomber_adv" || v.state.Def == "orbital_lander" {
					hot = colFireLight
				}
				l := R * (0.10 + 0.22*pace) * (0.85 + 0.3*f.rnd())
				f.now(fxShot, p.Add(back.Scale(l)), back.Scale(-l), R*0.075, hot, 0.8, 0, 0)
				f.now(fxGlow, p, v.up, R*0.22, hot, 0.5, 0, 0)
			}
		}
	}
	if dt <= 0 {
		return
	}
	for i, b := range a.beams { // welding where build beams meet
		if i > 0 && a.beams[i-1].to == b.to {
			continue
		}
		c := a.bodyPos(a.focus, 0)
		if every(26) {
			p := b.to.Sub(c)
			f.add(puff{kind: fxSpark, body: a.focus, p: p, v: f.ball().Add(p.Norm().Scale(0.8)).Scale(9), s0: 0.05, s1: 0.02, life: f.span(0.25, 0.6), fall: 22, a: 0.8})
		}
	}
}

// heavyFoot is the radius from which a walker's steps throw dust.
const heavyFoot = 4.5

// footfall is the dust under the feet of v that just came down.
func (f *lookFX) footfall(v *unitView, center mathx.Vec3, floor, r float64) {
	feet := &v.pose.stance
	for i := range feet.n {
		if v.pose.landed&(1<<i) == 0 {
			continue
		}
		at := v.xform.apply(feet.feet[i].at).Sub(center)
		size := r * math.Sqrt(4/float64(max(feet.n, 2))) * 0.16 // six feet carry less each
		for range f.count(0.25 * r) {
			out := f.ball().ProjectOnPlane(v.up)
			f.add(puff{kind: fxSmoke, body: v.state.Body, p: at.Add(out.Scale(size)), v: out.Scale(2.2 * math.Sqrt(r)).Add(v.up.Scale(0.8)), s0: size, s1: size * f.span(2.2, 3.4), life: f.span(0.6, 1.3), drag: 2, col: colDust, a: 0.34, floor: floor})
		}
	}
}

// now queues a quad for this frame only.
func (f *lookFX) now(k fxKind, world, axis mathx.Vec3, size float64, col [3]float32, a float32, t, floor float64) {
	f.mats = append(f.mats, fxMatrix(k, world, axis, size, 0, col, a, float32(t), 0.37, float32(floor)))
}

func fxMatrix(k fxKind, p, axis mathx.Vec3, size, turn float64, col [3]float32, a, t, seed, floor float32) rl.Matrix {
	return rl.Matrix{
		M0: float32(p.X), M1: float32(p.Y), M2: float32(p.Z), M3: float32(size),
		M4: float32(axis.X), M5: float32(axis.Y), M6: float32(axis.Z), M7: float32(turn),
		M8: col[0], M9: col[1], M10: col[2], M11: a,
		M12: float32(k), M13: t, M14: seed, M15: floor,
	}
}

// step moves everything on by dt.
func (f *lookFX) step(dt float64) {
	live := f.puffs[:0]
	f.ranks = [numRanks]int{}
	for _, p := range f.puffs {
		p.age += dt
		if p.age >= p.life {
			continue
		}
		f.ranks[p.rank]++
		if p.age > 0 && p.kind != fxShot && p.v != (mathx.Vec3{}) {
			up := p.p.Norm()
			p.v = p.v.Scale(math.Exp(-p.drag * dt)).Sub(up.Scale(p.fall * dt))
			p.p = p.p.Add(p.v.Scale(dt))
			p.turn += p.turnV * dt
			if p.floor > 0 && p.kind <= fxFire && p.p.Len() < p.floor {
				p.p = up.Scale(p.floor)
			}
		}
		live = append(live, p)
	}
	f.puffs = live
	bits := f.chunks[:0]
	defer f.as(rankMinor)()
	for _, c := range f.chunks {
		c.age += dt
		if c.age >= c.life {
			continue
		}
		up := c.p.Norm()
		c.v = c.v.Sub(up.Scale(26 * dt))
		c.p = c.p.Add(c.v.Scale(dt))
		c.angle += c.w * dt
		if h := c.floor + c.size*0.15; c.p.Len() < h { // bounce, and settle
			c.p = c.p.Norm().Scale(h)
			out := c.v.Dot(up)
			c.v = c.v.Sub(up.Scale(out)).Scale(0.55).Add(up.Scale(math.Max(0, -out*0.3)))
			c.w *= 0.4
			if c.v.Len() < 1.5 {
				c.v, c.w = mathx.Vec3{}, 0
			}
		} else if !c.stone && c.age < 1.2 && len(f.puffs) < f.limit/4 && f.rnd() < 24*dt*f.amount {
			// The first to go without in a battle: the bits of a thousand units would take all the room there is.
			f.add(puff{kind: fxSmoke, body: c.body, p: c.p, s0: c.size * 0.4, s1: c.size * 1.5, life: 0.7, col: colSmokeDark, a: 0.4})
		}
		bits = append(bits, c)
	}
	f.chunks = bits
	on := f.lamps[:0]
	for _, l := range f.lamps {
		if l.age += dt; l.age < l.life {
			on = append(on, l)
		}
	}
	f.lamps = on
}

// prepare runs the effects for a frame and queues the wreckage with the
// units. dt is 0 while the game is paused.
func (f *lookFX) prepare(a *App, r *lookRenderer, dt, alpha float64) {
	f.mats = f.mats[:0]
	if !effects.on(effDebris) {
		f.chunks = f.chunks[:0]
	}
	f.step(dt)
	f.each(a, r, dt, a.camView().Pos)
	f.fallen(a, alpha, dt)
	f.pods(a, alpha, dt)       // drop.go
	f.engineBurn(a, alpha, dt) // engineburn.go
	f.fallouts(a, alpha, dt)   // fallout.go
	for m := range f.chunkMat {
		for o := range f.chunkMat[m] {
			f.chunkMat[m][o] = f.chunkMat[m][o][:0]
		}
	}
	for _, c := range f.chunks {
		x := rotateAbout(mathx.Vec3{}, c.axis, c.angle)
		s := c.size * mathx.Clamp((c.life-c.age)*2, 0, 1)
		x.X, x.Y, x.Z = x.X.Scale(s), x.Y.Scale(s), x.Z.Scale(s)
		x.T = a.bodyPos(c.body, alpha).Add(c.p)
		m := toMatrix(x)
		m.M11 = c.seed
		if !c.stone {
			m.M7 = 0.75
		}
		f.chunkMat[c.mesh][c.owner] = append(f.chunkMat[c.mesh][c.owner], m)
	}
}

// brightest is the lights on body that are drawn, as indices: those of the
// highest rank, and of these the newest.
func (f *lookFX) brightest(body protocol.BodyID) []int {
	var out []int
	for r := numRanks; r > 0; r-- {
		for i := len(f.lamps) - 1; i >= 0 && len(out) < effects.lamps(); i-- {
			if l := &f.lamps[i]; l.rank == r-1 && l.body == body {
				out = append(out, i)
			}
		}
	}
	return out
}

// lampUniforms gives the scene shaders the strongest lights.
func (f *lookFX) lampUniforms(a *App, alpha float64, shaders ...*lookShader) {
	pos, col := make([]float32, 4*maxLamps), make([]float32, 4*maxLamps)
	n := 0
	for _, i := range f.brightest(a.focus) {
		l := &f.lamps[i]
		k := float32(1 - l.age/l.life)
		k *= k
		if a.look.q == QualityLow { // no light buffer to spread a bright spot over
			k *= 0.4
		}
		p := a.bodyPos(l.body, alpha).Add(l.p)
		copy(pos[4*n:], []float32{float32(p.X), float32(p.Y), float32(p.Z), float32(l.reach)})
		copy(col[4*n:], []float32{l.col[0] * k, l.col[1] * k, l.col[2] * k, float32(l.soft * l.soft)})
		n++
	}
	for _, s := range shaders {
		if s.lampN < 0 || s.ID == 0 {
			continue
		}
		rl.SetShaderValue(s.Shader, s.lampN, []float32{float32(n)}, rl.ShaderUniformFloat)
		if n > 0 {
			rl.SetShaderValueV(s.Shader, s.lampAt, pos, rl.ShaderUniformVec4, maxLamps)
			rl.SetShaderValueV(s.Shader, s.lampCol, col, rl.ShaderUniformVec4, maxLamps)
		}
	}
}

// drawChunks draws the wreckage with the unit shader.
func (f *lookFX) drawChunks(r *lookRenderer, mat *rl.Material) {
	for m := range f.chunkMat {
		for o, mats := range f.chunkMat[m] {
			if len(mats) == 0 {
				continue
			}
			use := r.unit.mat.Material
			if mat != nil {
				use = *mat
			} else {
				r.unit.mat.GetMap(rl.MapDiffuse).Color = teamColors[o]
			}
			r.drawInstanced(&f.chunkM[m], use, mats)
		}
	}
}

// drawShots queues this frame's projectiles and shockwaves.
func (f *lookFX) drawShots(a *App, alpha, dt float64) {
	f.drawWaves(a, alpha, dt)
	defer f.as(rankMinor)()
	for i, s := range a.combat.shots {
		w := a.bodyPos(s.body, alpha).Add(s.local)
		in, ok := f.shots[a.curr.Projectiles[i].ID]
		if !ok {
			in = shotInfo{power: 1}
		}
		k := in.power
		team := teamLight(s.owner)
		dir := s.dir
		if dir == (mathx.Vec3{}) {
			dir = s.local.Norm()
		}
		switch in.style {
		case shotShell, shotFlak:
			f.now(fxShot, w.Sub(dir.Scale(2.6*k)), dir.Scale(2.6*k), 0.30*k, colFireLight, 1, 0, 0)
			f.now(fxGlow, w, dir, 1.3*k, colFireLight, 0.55, 0, 0)
		case shotUber:
			f.now(fxGlow, w, dir, 9, colIon, 0.8, 0, 0)
			f.now(fxGlow, w, dir, 4.5, white3, 1, 0, 0)
			f.now(fxShot, w.Sub(dir.Scale(7)), dir.Scale(7), 1.1, colIon, 1, 0, 0)
			f.smokeTrail(a.curr.Projectiles[i].ID, s, dir, dt, 1.6, 0.2)
		case shotNuke:
			f.nukeFlame(a.curr.Projectiles[i].ID, s, w, dir, dt)
		case shotMortar:
			f.now(fxShot, w.Sub(dir.Scale(1.6*k)), dir.Scale(1.6*k), 0.42*k, colHot, 1, 0, 0)
			f.now(fxGlow, w, dir, 1.7*k, colFireLight, 0.7, 0, 0)
			f.smokeTrail(a.curr.Projectiles[i].ID, s, dir, dt, 2.6, 0.26)
		case shotMissile:
			f.now(fxShot, w.Sub(dir.Scale(1.4)), dir.Scale(1.4), 0.3, colHot, 1, 0, 0)
			f.now(fxGlow, w.Sub(dir), dir, 1.2, colFireLight, 0.8, 0, 0)
			f.smokeTrail(a.curr.Projectiles[i].ID, s, dir, dt, 1, 0.42)
		case shotUnit:
			// The unit itself is drawn like a missile (nuke.go).
			if hot := 1 - s.local.Dist(in.start)/170; hot > 0 {
				f.now(fxShot, w.Sub(dir.Scale(9*hot)), dir.Scale(9*hot), 1.5*hot, colFireLight, float32(hot), 0, 0)
				f.now(fxGlow, w.Sub(dir.Scale(1.5)), dir, 4*hot, colFireLight, float32(0.8*hot), 0, 0)
			}
			f.smokeTrail(a.curr.Projectiles[i].ID, s, dir, dt, 1.6, 0.4)
		case shotTorpedo:
			f.now(fxGlow, w, dir, 1.1, white3, 0.35, 0, 0)
			if at := a.curr.Projectiles[i].ID; dt > 0 && len(f.puffs) < f.limit/2 { // foam where it has been
				if from, ok := f.trail[at]; !ok || from.Dist(s.local) > 1.6 {
					f.trail[at] = s.local
					f.add(puff{kind: fxWake, body: s.body, p: s.local.Add(s.local.Norm().Scale(0.3)), axis: s.local.Norm(), s0: 0.9, s1: 2.3, life: f.span(1.2, 2.2), turn: f.rnd() * 6, a: 0.85})
				}
			}
		case shotFire:
			f.now(fxGlow, w, dir, 2.6*k, colFireLight, 0.9, 0, 0)
			f.now(fxShot, w.Sub(dir.Scale(1.8*k)), dir.Scale(1.8*k), 0.9*k, colHot, 1, 0, 0)
			if len(f.puffs) < f.limit/2 {
				for range f.count(2) {
					f.add(puff{kind: fxFire, body: s.body, p: s.local.Add(f.ball().Scale(0.5 * k)), v: dir.Scale(14), s0: 0.6 * k, s1: 1.3 * k, life: f.span(0.2, 0.4), drag: 2, col: white3, a: 0.9})
				}
			}
		case shotBomb:
			f.now(fxShot, w, dir.Scale(1), 0.35, colSmokeGrey, 0.4, 0, 0)
			f.now(fxGlow, w, dir, 0.7, [3]float32{1, 0.2, 0.1}, 0.9, 0, 0)
		case shotStomp:
		case shotStorm:
			f.bolt(w.Add(in.start.Sub(s.local)).Sub(dir.Scale(4*k)), w, func(mid, half mathx.Vec3) { // drawn anew each frame, so it flickers
				f.now(fxShot, mid, half, 0.24*k, white3, 1, 0, 0)
				f.now(fxShot, mid, half, 0.65*k, colIon, 0.55, 0, 0)
			})
			f.now(fxGlow, w, dir, 2*k, colIon, 0.9, 0, 0)
		case shotLance:
			f.now(fxShot, w.Sub(dir.Scale(22)), dir.Scale(22), 1.5, team, 1.4, 0, 0)
			f.now(fxGlow, w, dir, 7, team, 1, 0, 0)
		default:
			f.now(fxShot, w.Sub(dir.Scale(3.2*k)), dir.Scale(3.2*k), 0.34*k, team, 1, 0, 0)
			f.now(fxGlow, w.Sub(dir), dir, 1.6*k, team, 0.45, 0, 0)
		}
	}
}

// smokeTrail leaves puffs behind shot s, a fixed way apart so that the trail
// has no gaps at any speed: every spread-th of a missile's, a opaque. In a big
// battle the trails stop first, so that explosions keep room for theirs.
func (f *lookFX) smokeTrail(id protocol.ProjectileID, s projectileView, dir mathx.Vec3, dt, spread float64, a float32) {
	if dt <= 0 || !effects.on(effTrails) || len(f.puffs) > f.limit/2 {
		return
	}
	tail, step := s.local.Sub(dir.Scale(1.8)), (1.9-0.9*math.Min(f.amount, 1))*spread*0.6
	from, ok := f.trail[id]
	gap := tail.Dist(from)
	if !ok || gap > 40 {
		f.trail[id] = tail
		return
	}
	for t := step; t <= gap; t += step {
		f.trail[id] = from.Lerp(tail, t/gap)
		f.add(puff{kind: fxSmoke, body: s.body, p: f.trail[id], v: f.ball().Scale(0.5), s0: 0.4, s1: f.span(1.5, 2.3), life: f.span(1.2, 2.1), col: colSteam, a: 0.45 * a})
	}
}

func (p *puff) sizeNow() float64 { return p.s0 + (p.s1-p.s0)*math.Sqrt(max(p.age, 0)/p.life) }

// Smoke costs the graphics card by how much of the window it covers, times
// the layers. Close to a missile's cloud that would be 80 windows full, of
// which nobody can see more than the first few. So there is a most, about 6 ms
// of an M5 Pro's time on High, and beyond it some of the large puffs fade away.
const (
	mostLayers = 24.0
	largePuff  = 0.02 // of the window; smaller ones cost little and always show
)

// windowShare is how much of the window a square of half-size r covers, at
// x right, y up and z ahead of the camera, whose view is wide and tall at 1 ahead.
func windowShare(x, y, z, r, wide, tall float64) float64 {
	if z < 0.5 {
		return 0
	}
	span := func(at, half float64) float64 {
		return math.Max(0, math.Min(at+r/z, half)-math.Max(at-r/z, -half)) / (2 * half)
	}
	return span(x/z, wide) * span(y/z, tall)
}

// layerShown is how much a large puff shows when all of them together cover
// the window layers times. Its seed says when its turn to go comes.
func layerShown(seed float32, layers float64) float32 {
	most := effects.smokeLayers()
	return float32(mathx.Clamp((1.1*most/math.Max(layers, most)-float64(seed))*10, 0, 1))
}

// sort puts every quad of this frame in order, far to near: what is above the
// clouds in f.high, the rest in f.mats.
func (f *lookFX) sort(a *App, alpha float64, cam rl.Camera3D) {
	pos, fwd := mvec(cam.Position), mvec(cam.Target).Sub(mvec(cam.Position)).Norm()
	right := fwd.Cross(mvec(cam.Up)).Norm()
	up := right.Cross(fwd)
	tall := math.Tan(float64(cam.Fovy) * math.Pi / 360)
	wide := tall * float64(rl.GetScreenWidth()) / float64(max(rl.GetScreenHeight(), 1))
	var last protocol.BodyID // the body looked up last: they come in long rows
	at := a.bodyPos(last, alpha)
	bodyAt := func(b protocol.BodyID) mathx.Vec3 {
		if b != last {
			last, at = b, a.bodyPos(b, alpha)
		}
		return at
	}
	clouds := 0.0 // how many times over large clouds of smoke and fire cover the window
	f.cover = f.cover[:0]
	for i := range f.puffs {
		p, c := &f.puffs[i], 0.0
		if p.kind <= fxFire && p.age >= 0 {
			d := bodyAt(p.body).Add(p.p).Sub(pos)
			c = windowShare(d.Dot(right), d.Dot(up), d.Dot(fwd), p.sizeNow(), wide, tall)
			c *= smoothstep(largePuff, 3*largePuff, c)
			clouds += c
		}
		f.cover = append(f.cover, c)
	}
	f.order = f.order[:0]
	put := func(m rl.Matrix, flat bool) {
		d := float32((float64(m.M0)-pos.X)*fwd.X + (float64(m.M1)-pos.Y)*fwd.Y + (float64(m.M2)-pos.Z)*fwd.Z)
		if d < -30 {
			return
		}
		if flat { // marks on the ground go under everything
			d += 1e5
		}
		f.order = append(f.order, fxOrder{d, m})
	}
	for i := range f.puffs {
		p := &f.puffs[i]
		if p.age < 0 {
			continue
		}
		t := p.age / p.life
		size := p.sizeNow()
		alpha01 := p.a
		axis := p.axis
		switch p.kind {
		case fxSmoke:
			alpha01 *= float32(math.Min(1, t*8) * (1 - t*t) * 1.35)
		case fxSpark:
			axis = p.v.Scale(0.022)
		case fxShot:
			axis = p.v
		}
		if f.cover[i] > 0 {
			// f.cover starts from nothing at largePuff, so a puff that grows past it fades instead of vanishing.
			k := 1 - (1-layerShown(p.seed, clouds))*float32(math.Min(1, f.cover[i]/(3*largePuff)))
			if k <= 0 {
				continue
			}
			alpha01 *= k
		}
		put(fxMatrix(p.kind, bodyAt(p.body).Add(p.p), axis, size, p.turn, p.col, alpha01, float32(t), p.seed, float32(p.floor)), p.kind >= fxRing)
	}
	for _, m := range f.mats {
		put(m, false)
	}
	f.keys = f.keys[:0]
	for i := range f.order {
		f.keys = append(f.keys, farFirst(f.order[i].d, i))
	}
	slices.Sort(f.keys)
	f.mats, f.high, f.sheets = f.mats[:0], f.high[:0], f.sheets[:0]
	ceiling, show := a.look.clouds(a, alpha)
	center := a.bodyPos(a.focus, alpha)
	for _, key := range f.keys {
		o := &f.order[uint32(key)]
		if k := fxKind(o.m.M12); (k == fxRing || k == fxScorch || k == fxWave) && o.m.M3 > sheetSize {
			f.sheets = append(f.sheets, o.m)
			continue
		}
		if show > 0 && mathx.V3(float64(o.m.M0), float64(o.m.M1), float64(o.m.M2)).Dist(center) > ceiling {
			f.high = append(f.high, o.m)
			continue
		}
		f.mats = append(f.mats, o.m)
	}
	rl.SetShaderValue(f.shader.Shader, f.right, v3f(right), rl.ShaderUniformVec3)
	rl.SetShaderValue(f.shader.Shader, f.up, v3f(up), rl.ShaderUniformVec3)
}

// sheetSize is the size from which a mark on the ground is bent to it.
const sheetSize = 20.0

func (f *lookFX) draw() {
	f.drawQuads(f.sheet, f.sheets) // on the ground, so under everything
	f.drawQuads(f.quad, f.mats)
}

func (f *lookFX) drawHigh() { f.drawQuads(f.quad, f.high) }

func (f *lookFX) drawQuads(mesh rl.Mesh, mats []rl.Matrix) {
	if len(mats) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAlphaPremultiply)
	rl.DrawMeshInstanced(mesh, f.shader.mat.Material, mats, len(mats))
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
