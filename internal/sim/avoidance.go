package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Separation tuning (Lane A, #3).
const (
	// SeparationStiffness is the fraction of an overlap corrected per tick.
	// Below 1 so a unit squeezed by several neighbors does not overshoot.
	SeparationStiffness = 0.5

	// SeparationSlack is the overlap, as a fraction of the combined radii,
	// that is tolerated without pushing. It stops settled crowds jittering.
	SeparationSlack = 0.02

	// TouchMargin: units count as touching (for crowded arrival) when their
	// gap is under this fraction of their combined radii.
	TouchMargin = 0.1

	// GroupArriveFactor scales the crowded-arrival radius:
	// Radius · GroupArriveFactor · √(group size).
	GroupArriveFactor = 1.3

	// StallTicks / StallProgress: a unit that gets no closer to its current
	// target than StallProgress for StallTicks ticks is pressed against a
	// crowd. Near an intermediate waypoint it moves on to the next segment;
	// inside the group arrival radius of the final target it counts as
	// arrived. Without this the first units never reach the exact point, so
	// nobody settles, and groups jam at shared waypoints.
	StallTicks    = TickRate / 2
	StallProgress = 0.5

	// SlideStiffness is the fraction of an overlap with a structure or a
	// settled unit that a moving unit pressing into it converts into a
	// sideways slide around it (slideDir), per tick.
	SlideStiffness = 1.0

	// PassStiffness is the same for two units that meet head-on: how much of the overlap
	// each turns into a step to its right.
	PassStiffness = 0.6

	// headOn: two units meet head-on if the cosine between one's heading and the
	// other's turned round is over this.
	headOn = 0.3

	// SolidOverlap is the fraction of its own radius by which a land or
	// naval unit may overlap a structure (T18). Within it, structures are
	// soft (separation pushes the unit out, as before T18); deeper, they are
	// hard: no step ends further in. 1 = the unit's center may not enter the
	// structure's footprint, so any gap between two structures (or a
	// structure and the coast) stays passable. The AI's bases are full of
	// narrow gaps: a fully hard footprint (0) left 82 of 200 sweep games
	// with units wedged in them, 0.5 (with path avoidance) 6 of 100.
	SolidOverlap = 1.0
)

// A grid key packs a cell of the separation grid into one sortable integer:
// body (16 bits) | layer (8) | x (13) | y (13) | z (13). Units only interact
// with units on the same body and layer, in the same or an adjacent 3D cell.
// z is lowest, so the cells (x, y, z−1..z+1) are one contiguous key range.
const (
	gridBits = 13
	gridMax  = 1<<(gridBits-1) - 2 // clamp so z±1 never wraps
)

func gridKey(body protocol.BodyID, layer protocol.Layer, x, y, z int32) uint64 {
	c := func(v int32) uint64 { return uint64(min(max(v, -gridMax), gridMax) + 1<<(gridBits-1)) }
	return uint64(body)<<(8+3*gridBits) | uint64(layer)<<(3*gridBits) | c(x)<<(2*gridBits) | c(y)<<gridBits | c(z)
}

type sepEntry struct {
	key        uint64
	u          *Unit
	cx, cy, cz int32 // grid cell

	room float64 // what flies: how far others keep from it (flock.go)

	// For separate only.
	pos, up mathx.Vec3 // u.Pos, and that normalized
	r       float64    // u's radius
	id      protocol.EntityID
	leader  protocol.EntityID // whom it follows, 0 = nobody
	moving  bool              // u.moving()
	mobile  bool              // it can move at all
	gate    bool              // an open teleporter, which some walk into
}

// separation is reusable scratch for the separation pass.
type separation struct {
	entries []sepEntry // sorted by (key, unit ID)
	found   []sepEntry // scratch: in unit order
	sort    sorter
	touch   touchGrid    // who is close to whom on the ground (touch.go)
	push    []mathx.Vec3 // per entry: accumulated push this tick
	crowded []bool       // per entry: touching a unit that is not moving

	// The solid index (T18): structures on bodies with terrain, keyed by
	// their direction scaled to the body radius, sorted by (key, ID). Rebuilt
	// at the start of every movement phase.
	solids    []sepEntry
	solidCell float64 // cell size; 0 = no structures

	// The structures the nav meshes know (IDs folded in unit order, and the count), the newest
	// of them, and scratch for telling them.
	solidSig   uint64
	solidCount int
	solidLast  protocol.EntityID
	blocks     []nav.Block
}

// updateStreets tells each body's nav mesh where its structures are (T18), so that paths go
// around them and through the gaps between them that are wide enough. Whoever is on a
// path that one of the new ones stands on looks for another.
func (w *World) updateStreets() {
	s := &w.sep
	for _, b := range w.Bodies {
		if b == nil || b.Nav == nil || b.Terrain == nil {
			continue
		}
		s.blocks = s.blocks[:0]
		for _, e := range s.solids {
			if e.u.Body == b.ID {
				s.blocks = append(s.blocks, nav.Block{ID: uint32(e.u.ID), At: e.u.Pos.Norm(), R: e.u.Def.Radius})
			}
		}
		b.Nav.SetBlocks(b.Radius, s.blocks)
	}
	last := s.solidLast
	for _, e := range s.solids {
		o := e.u
		if o.ID <= last {
			continue
		}
		s.solidLast = max(s.solidLast, o.ID)
		for _, u := range w.Units {
			if u.Body == o.Body && u.move.planned && u.steers() && nav.Paths(moves(u.Def)) && u.crosses(o, w.Body(u.Body)) {
				u.move.planned = false
			}
		}
	}
}

// crosses reports whether what is left of u's path leads through structure o.
func (u *Unit) crosses(o *Unit, b *Body) bool {
	at, near := o.Pos.Norm(), (o.Def.Radius+float64(0.5*u.Def.Radius))/b.Radius
	from := u.Pos.Norm()
	for i := u.move.next; i < len(u.move.path); i++ {
		to := u.move.path[i]
		if pursuit(at, from, to, 0).AngleTo(at) < near {
			return true
		}
		from = to
	}
	return false
}

// indexSolids rebuilds the solid index. The cell size is the largest
// structure radius plus the largest mobile radius, so every structure a unit
// can touch is in the 27 cells around it (the index uses points on the body's
// base sphere, whose chord distance never exceeds the surface distance).
func (w *World) indexSolids() {
	s := &w.sep
	s.solids = s.solids[:0]
	maxS, maxU := 0.0, 0.0
	for _, u := range w.Units {
		if b := w.Body(u.Body); b == nil || b.Terrain == nil || u.Def.Hidden || u.climbing() {
			continue
		}
		if u.Def.Speed > 0 {
			maxU = math.Max(maxU, u.Def.Radius)
			continue
		}
		if !solidLayer(u.Layer) {
			continue
		}
		maxS = math.Max(maxS, u.Def.Radius)
		s.solids = append(s.solids, sepEntry{u: u})
	}
	// The structure set changes rarely: only then tell the path planner.
	sig := uint64(14695981039346656037)
	for _, e := range s.solids {
		sig = (sig ^ uint64(e.u.ID)) * 1099511628211
	}
	if sig != s.solidSig || len(s.solids) != s.solidCount {
		s.solidSig, s.solidCount = sig, len(s.solids)
		w.updateStreets()
	}
	s.solidCell = 0
	if len(s.solids) == 0 {
		return
	}
	s.solidCell = maxS + maxU + 1
	for i := range s.solids {
		e := &s.solids[i]
		p := e.u.Pos.Norm().Scale(w.Body(e.u.Body).Radius)
		e.cx, e.cy, e.cz = s.solidCellOf(p)
		e.key = gridKey(e.u.Body, e.u.Layer, e.cx, e.cy, e.cz)
	}
	slices.SortStableFunc(s.solids, func(a, b sepEntry) int { return cmp.Compare(a.key, b.key) })
}

func (s *separation) solidCellOf(p mathx.Vec3) (x, y, z int32) {
	return int32(math.Floor(p.X / s.solidCell)), int32(math.Floor(p.Y / s.solidCell)), int32(math.Floor(p.Z / s.solidCell))
}

// solidLayer reports whether units and structures on layer collide as solids:
// land and naval. Air and orbital ignore structures.
func solidLayer(l protocol.Layer) bool {
	return l == protocol.LayerLand || l == protocol.LayerNaval
}

// solidsNear returns the structures on u's body and layer that a unit at
// direction dir might touch, in index order, appended to buf. Several units may
// ask at the same time.
func (w *World) solidsNear(buf []*Unit, u *Unit, b *Body, dir mathx.Vec3) []*Unit {
	s := &w.sep
	if s.solidCell == 0 || !solidLayer(u.Layer) {
		return buf
	}
	cx, cy, cz := s.solidCellOf(dir.Scale(b.Radius))
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			lo := gridKey(u.Body, u.Layer, cx+dx, cy+dy, cz-1)
			hi := gridKey(u.Body, u.Layer, cx+dx, cy+dy, cz+1)
			j, _ := slices.BinarySearchFunc(s.solids, lo, func(e sepEntry, k uint64) int { return cmp.Compare(e.key, k) })
			for ; j < len(s.solids) && s.solids[j].key <= hi; j++ {
				buf = append(buf, s.solids[j].u)
			}
		}
	}
	return buf
}

// solidDist is the center distance inside which unit u may not move deeper
// toward structure o: o's radius plus the part of u's radius that may not
// overlap it (see SolidOverlap).
func solidDist(u, o *Unit) float64 {
	return o.Def.Radius + float64(u.Def.Radius*(1-SolidOverlap))
}

// solidHit returns the first structure (index order) that a step of u from
// direction cur to next would end deeper inside than it starts, within
// solidDist; nil if the step is clear. Depth is measured by center angle
// (surface distance), so a step tangent to a footprint never counts as going
// deeper: units slide along structures and can always walk out of one they
// were spawned or built on, but never further in (T18).
func (w *World) solidHit(u *Unit, b *Body, cur, next mathx.Vec3) *Unit {
	var buf [16]*Unit
	for _, o := range w.solidsNear(buf[:0], u, b, next) {
		od := o.Pos.Norm()
		dn := next.Dot(od)
		if dn <= mathx.Cos(solidDist(u, o)/b.Radius) {
			continue // outside the solid core
		}
		if dn <= cur.Dot(od)+1e-12 {
			continue // not deeper than before (walking out, or sliding along)
		}
		if u.entering(o) {
			continue // an open teleporter
		}
		return o
	}
	return nil
}

// inFootprint reports whether direction dir is inside u's contact footprint
// with structure o (center distance under the sum of their radii).
func inFootprint(u, o *Unit, b *Body, dir mathx.Vec3) bool {
	return dir.Dot(o.Pos.Norm()) > mathx.Cos((u.Def.Radius+o.Def.Radius)/b.Radius)
}

// separate pushes overlapping units apart, once per tick after steering.
//
// The neighbor search is a uniform 3D grid whose cell size is the largest
// interaction distance (twice the largest radius, or room where things fly), so each unit only
// feels those in the 27 cells around it, never all. Entries are sorted by (cell, ID): no
// maps, fully deterministic. On the ground a titan's or a factory's cell holds a hundred bots,
// so there the ones that touch are found in finer grids (touch.go).
//
// All pushes are computed from the same positions (read phase) and applied
// afterwards (write phase), so the result does not depend on processing order.
// Structures never move; two mobile units share an overlap equally. Pushes are
// capped at the unit's own speed per tick and never move a unit onto
// impassable terrain.
func (w *World) separate() {
	s := &w.sep
	s.found, s.sort.list = s.found[:0], s.sort.list[:0]
	maxR := 0.0
	var most [protocol.LayerOrbital + 1]float64 // the largest room on each layer that is flown on
	for _, u := range w.Units {
		if b := w.Body(u.Body); b == nil || b.Terrain == nil || u.Def.Hidden {
			continue
		}
		maxR = math.Max(maxR, u.Def.Radius)
		e := sepEntry{u: u, pos: u.Pos, up: u.Pos.Norm(), r: u.Def.Radius, id: u.ID, moving: u.moving(), mobile: u.Def.Speed > 0, gate: u.gate.open}
		if len(u.Orders) > 0 && u.follows(u.Orders[0].Target) {
			e.leader = u.Orders[0].Target
		}
		if flies(u.Layer) {
			e.room = u.roomNow()
			most[u.Layer] = math.Max(most[u.Layer], math.Max(e.room, float64(u.Def.Radius*(1+TouchMargin))))
		}
		s.found = append(s.found, e)
	}
	if len(s.found) < 2 || maxR <= 0 {
		return
	}
	for i := range s.found {
		e := &s.found[i]
		u := e.u
		cell := float64(2 * maxR)
		if flies(u.Layer) {
			cell = float64(2 * most[u.Layer])
		}
		e.cx = int32(math.Floor(u.Pos.X / cell))
		e.cy = int32(math.Floor(u.Pos.Y / cell))
		e.cz = int32(math.Floor(u.Pos.Z / cell))
		e.key = gridKey(u.Body, u.Layer, e.cx, e.cy, e.cz)
		s.sort.list = append(s.sort.list, keyed{e.key, int32(i)})
	}
	// Units are already in ID order, so a stable sort by key gives (key, ID).
	s.entries = s.entries[:0]
	for _, k := range s.sort.sorted() {
		s.entries = append(s.entries, s.found[k.i])
	}

	s.push = slices.Grow(s.push[:0], len(s.entries))[:len(s.entries)]
	s.crowded = slices.Grow(s.crowded[:0], len(s.entries))[:len(s.entries)]
	clear(s.push)
	clear(s.crowded)

	// Read phase: entry i only writes push[i] and crowded[i].
	s.pushGround()
	inChunks(len(s.entries), func(i int) {
		if flies(s.entries[i].u.Layer) {
			s.pushOn(i)
		}
	})

	// Write phase: each writes only itself, and the structures it reads don't move.
	inChunks(len(s.entries), func(i int) { w.pushed(s.entries[i].u, s.push[i], s.crowded[i]) })
}

// inChunks calls f(0) to f(n-1) like parallel, for calls too short to be handed out
// one by one.
func inChunks(n int, f func(i int)) {
	const chunk = 64
	parallel((n+chunk-1)/chunk, func(k int) {
		for i := k * chunk; i < min((k+1)*chunk, n); i++ {
			f(i)
		}
	})
}

// pushed moves u by push p, what the units around it did to it this tick.
func (w *World) pushed(u *Unit, p mathx.Vec3, crowded bool) {
	u.move.crowded = crowded
	if u.Def.Speed <= 0 || p.LenSq() < 1e-18 {
		return
	}
	if maxPush := float64(u.Def.Speed * TickDT); p.Len() > maxPush {
		p = p.Scale(maxPush / p.Len())
	}
	b := w.Body(u.Body)
	cur := u.Pos.Norm()
	dir := u.Pos.Add(p).Norm()
	if o := w.solidHit(u, b, cur, dir); o != nil {
		// Pushed (by other units) into a structure: keep only the part
		// of the push that doesn't go toward it. Structures are solid.
		in := o.Pos.Norm().ProjectOnPlane(cur).Norm()
		if k := p.Dot(in); k > 0 {
			p = p.Sub(in.Scale(k))
		}
		dir = u.Pos.Add(p).Norm()
		if w.solidHit(u, b, cur, dir) != nil {
			return
		}
	}
	if w.passableStep(u, b, dir) {
		w.place(u, b, dir, u.Forward)
	}
}

// pushOn is the read phase for entry i, something that flies: the push from everything
// it touches or keeps room from.
func (s *separation) pushOn(i int) {
	e := &s.entries[i]
	if !e.mobile {
		return // structures are not pushed
	}
	// 9 columns of 3 cells each: one binary search per column.
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			lo := gridKey(e.u.Body, e.u.Layer, e.cx+dx, e.cy+dy, e.cz-1)
			hi := gridKey(e.u.Body, e.u.Layer, e.cx+dx, e.cy+dy, e.cz+1)
			j, _ := slices.BinarySearchFunc(s.entries, lo, func(e sepEntry, k uint64) int { return cmp.Compare(e.key, k) })
			for ; j < len(s.entries) && s.entries[j].key <= hi; j++ {
				if j != i {
					s.interact(i, j)
				}
			}
		}
	}
}

// interact accumulates the push on entry i from entry j.
func (s *separation) interact(i, j int) {
	ea, eb := &s.entries[i], &s.entries[j]
	a, b := ea.u, eb.u
	up := ea.up
	delta := ea.pos.Sub(eb.pos).ProjectOnPlane(up) // tangent offset from b to a
	d := delta.Len()
	sum := ea.r + eb.r
	if flies(a.Layer) {
		s.drift(i, j, up, delta.Scale(1/math.Max(d, 1e-9)), d)
	}
	if d >= sum*(1+TouchMargin) || eb.gate && a.entering(b) {
		return
	}
	if !eb.moving && eb.mobile { // a structure in the way is no crowd to wait in
		s.crowded[i] = true
	}
	overlap := sum - d
	if overlap <= SeparationSlack*sum {
		return
	}
	var dir mathx.Vec3
	if d > 1e-9 {
		dir = delta.Scale(1 / d)
	} else {
		dir = coincidentDir(up, ea.id, eb.id)
	}
	// The heavier one is harder to push: a titan wades through the bots around it.
	share := float64(eb.r*eb.r) / (float64(ea.r*ea.r) + float64(eb.r*eb.r))
	yield := ea.leader == eb.id // G5: followers make way for the unit they follow
	switch {
	case !yield && eb.leader == ea.id:
		return // b makes way for a; a is not pushed
	case !eb.mobile || yield:
		share = 1 // b is a structure (or a's leader): a takes the whole correction
	}
	s.push[i] = s.push[i].Add(dir.Scale(float64(overlap * share * SeparationStiffness)))
	// Slide around structures (and the leader) always, and around settled
	// units unless close to the final target (there, crowded arrival decides
	// where it stops).
	if ea.moving && (!eb.mobile || yield || !eb.moving && !a.nearGoal()) {
		s.push[i] = s.push[i].Add(slideDir(up, a.Forward, dir).Scale(float64(overlap * SlideStiffness)))
	} else if !flies(a.Layer) && ea.moving && eb.moving && a.Forward.Dot(dir) < 0 && a.Forward.Dot(b.Forward) < -headOn {
		// Two that meet pass each other on the right, so that two crowds that meet in a
		// narrow place walk past each other in lanes.
		s.push[i] = s.push[i].Add(a.Forward.Cross(up).Norm().Scale(float64(overlap * share * PassStiffness)))
	}
}

// nearGoal reports whether a moving unit is on its final leg and within twice
// its crowded-arrival radius of the target (or hasn't steered yet).
func (u *Unit) nearGoal() bool {
	m := &u.move
	if m.next < len(m.path)-1 || u.takeoff.tick > 0 || u.passing() {
		return false
	}
	return m.best <= 2*groupArriveDist(u, u.Orders[0].Group)
}

// slideDir is the tangent direction along which a moving unit heading fwd
// slides around an obstacle it presses against (out = unit direction from the
// obstacle to the unit). Without a slide, steering into a structure or a
// settled unit and being pushed straight back cancel out, and the unit stalls
// there forever (found in the Phase 2 playtest: commanders walking into their
// own factory, waves pressing into units parked at the factory exit). The
// slide follows the side the heading already leans to; head-on, it goes left
// of the heading (deterministic). Zero when the unit is moving away.
func slideDir(up, fwd, out mathx.Vec3) mathx.Vec3 {
	if fwd.Dot(out) >= 0 {
		return mathx.Vec3{}
	}
	t := fwd.ProjectOnPlane(out).ProjectOnPlane(up)
	if t.Len() < 0.2 {
		t = up.Cross(fwd) // head-on: fwd rotated +90° about up
	}
	return t.Norm()
}

// coincidentDir separates two units at exactly the same spot: a direction
// derived from the pair's lower ID, positive for the lower-ID unit and
// negative for the other, so they move apart deterministically.
func coincidentDir(up mathx.Vec3, self, other protocol.EntityID) mathx.Vec3 {
	lo := min(self, other)
	angle := float64(float64(lo) * 2.399963229728653) // golden angle, spreads pairs around
	f := defaultForward(up)
	l := up.Cross(f)
	dir := f.Scale(mathx.Cos(angle)).Add(l.Scale(mathx.Sin(angle)))
	if self != lo {
		dir = dir.Neg()
	}
	return dir
}

// moving reports whether u is executing a move order (so it is not a settled
// obstacle for crowded arrival).
func (u *Unit) moving() bool {
	if u.takeoff.tick > 0 || u.passing() {
		return true
	}
	if u.Def.Speed <= 0 || len(u.Orders) == 0 {
		return false
	}
	k := u.Orders[0].Kind
	return k == OrderMove || k == OrderEngage || k == OrderTeleport || k == OrderLoad || k == OrderUnload || k == OrderAttackMove && !u.holds()
}

// groupArriveDist is how close to the final target a unit of a group must be
// to stop once it touches a settled unit. It grows with √group, roughly the
// radius of a disc packed with the group.
func groupArriveDist(u *Unit, group int) float64 {
	return math.Max(arriveDist(u.Def), float64(u.Def.Radius*GroupArriveFactor*math.Sqrt(float64(max(group, 1)))))
}
