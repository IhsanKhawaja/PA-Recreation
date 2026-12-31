package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Room in the air and in orbit. Wings and solar panels reach beyond the radius a unit is hit in,
// so everything that flies keeps more room than that (defs.Def.Room): a group that is sent
// somewhere together gets a place for each around that point, instead of all pushing for the
// point itself, and those that wait or fly side by side drift apart until they have it. Nobody
// hurries for it: only units whose hulls touch are pushed (avoidance.go). In a fight they close up.

const (
	// driftStiffness is the share of the room missing between two units that they drift
	// apart each tick.
	driftStiffness = 0.08
	// driftSlack is how much may be missing, as a share of what both want, before they do.
	driftSlack = 0.04
	// fightRoom is what a unit with a target keeps, in radii: as near as wings allow.
	fightRoom = 1.25

	// flockGap is the distance between two places next to each other, in rooms.
	flockGap = 2.04
	// flockWide is how much wider than a full disc a flock can be and still keep its shape
	// when it is sent on.
	flockWide = 1.6
	// flockReach is the farthest place from the middle of a flock, in radians.
	flockReach = 1.2
)

func flies(l protocol.Layer) bool { return l == protocol.LayerAir || l == protocol.LayerOrbital }

// roomNow is how far from its middle u wants nobody else's room to be.
func (u *Unit) roomNow() float64 {
	switch {
	case !flies(u.Layer) || u.Def.Speed <= 0:
		return u.Def.Radius
	case u.combat.target != 0:
		return math.Min(u.Def.Room(), float64(fightRoom*u.Def.Radius))
	case len(u.Orders) == 0 || u.moving():
		return u.Def.Room()
	}
	return u.Def.Radius // at work
}

// drift has entry i make room for entry j, both of which fly: up is up for it, dir the way from
// j and d the distance. One that waits doesn't stir for one that passes.
func (s *separation) drift(i, j int, up, dir mathx.Vec3, d float64) {
	a, b := s.entries[i].u, s.entries[j].u
	still := b.Def.Speed <= 0
	if want := s.entries[i].room + s.entries[j].room; d < float64(want*(1-driftSlack)) && a.moving() == b.moving() && !a.foe(b) {
		share := 0.5
		if still {
			share = 1
		}
		if d < 1e-9 {
			dir = coincidentDir(up, a.ID, b.ID)
		}
		s.push[i] = s.push[i].Add(dir.Scale(float64((want - d) * share * driftStiffness)))
	}
}

// flyer is one unit of a flock, on a plane with the flock's way along x.
type flyer struct {
	u    *Unit
	x, y float64 // where it is
	room float64
}

// place is one place in a flock.
type flockPlace struct{ x, y, room float64 }

// flocks gives the units that fly among those that one gesture sends off (cmds[i] and those after it)
// places around where it sends them (Unit.slot): the ones they have now, if that is a flock
// already, or new ones side by side, the largest in the middle.
func (w *World) flocks(cmds []protocol.Command, i int) {
	n := i + 1
	same := true
	for ; n < len(cmds) && gesture(&cmds[n-1], &cmds[n]); n++ {
		same = same && cmds[n].Pos == cmds[i].Pos
	}
	b := w.Body(cmds[i].Body)
	goal := cmds[i].Pos.Norm()
	for _, layer := range [...]protocol.Layer{protocol.LayerAir, protocol.LayerOrbital} {
		s := w.flock[:0]
		for j := i; j < n; j++ {
			for _, id := range cmds[j].Units {
				u := w.Unit(id)
				if u == nil || u.Owner != cmds[j].Player || u.Def.Layer != layer || u.Def.Speed <= 0 {
					continue
				}
				if u.slot = (mathx.Vec3{}); same && b != nil && b.Terrain != nil && goal != (mathx.Vec3{}) && w.flockStart(u, cmds[j]) != (mathx.Vec3{}) {
					s = append(s, flyer{u: u, room: u.Def.Room()})
				}
			}
		}
		w.flock = s
		slices.SortFunc(s, func(a, b flyer) int { return cmp.Compare(a.u.ID, b.u.ID) })
		s = slices.CompactFunc(s, func(a, b flyer) bool { return a.u == b.u })
		if len(s) > 1 {
			w.sendFlock(s, b, goal, cmds[i])
		}
	}
}

// flockStart is the direction that u will set out from on order c, zero if that isn't on
// the same body.
func (w *World) flockStart(u *Unit, c protocol.Command) mathx.Vec3 {
	if u.transit.to != 0 { // orderAhead
		if u.transit.to != c.Body {
			return mathx.Vec3{}
		}
		at := u.transit.dest
		if n := len(u.transit.then); c.Append && n > 0 && u.transit.then[n-1].Body == c.Body {
			at = u.transit.then[n-1].Pos
		}
		return at.Norm()
	}
	body, pos := u.Body, u.Pos
	if c.Append {
		body, pos = w.endOf(u)
	}
	if body != c.Body {
		return mathx.Vec3{}
	}
	return pos.Norm()
}

func (w *World) sendFlock(s []flyer, b *Body, goal mathx.Vec3, c protocol.Command) {
	mid := mathx.Vec3{}
	for _, f := range s {
		mid = mid.Add(w.flockStart(f.u, c))
	}
	if mid = mid.Norm(); mid == (mathx.Vec3{}) {
		mid = goal
	}
	r := OrbitRadius(b) // of the sphere they fly on
	if d := s[0].u.Def; d.Layer == protocol.LayerAir {
		r = b.Radius + cruiseAltitude(d, b)
	}
	ahead := goal.ProjectOnPlane(mid).Norm()
	if ahead == (mathx.Vec3{}) || goal.AngleTo(mid) < 1e-3 {
		ahead = defaultForward(mid)
	}
	left := mid.Cross(ahead)
	area, wide := 0.0, 0.0
	for i := range s {
		f := &s[i]
		at := w.flockStart(f.u, c)
		out := at.ProjectOnPlane(mid).Norm()
		k := float64(at.AngleTo(mid) * r)
		f.x, f.y = float64(k*out.Dot(ahead)), float64(k*out.Dot(left))
		area += float64(f.room * f.room)
		wide = math.Max(wide, k)
	}
	if wide > float64(flockWide*math.Sqrt(area))+float64(flockGap*s[0].room) || !roomy(s) {
		form(s)
	}
	// The same plane at the goal, with their way there along x again.
	_, there := advance(mid, ahead, mid.AngleTo(goal))
	if there = there.ProjectOnPlane(goal).Norm(); there == (mathx.Vec3{}) {
		there = defaultForward(goal)
	}
	left = goal.Cross(there)
	x, y := 0.0, 0.0
	for _, f := range s {
		x, y = x+f.x, y+f.y
	}
	x, y, wide = x/float64(len(s)), y/float64(len(s)), 0
	for i := range s {
		s[i].x, s[i].y = s[i].x-x, s[i].y-y
		wide = math.Max(wide, math.Sqrt(float64(s[i].x*s[i].x)+float64(s[i].y*s[i].y)))
	}
	k := math.Min(1/r, flockReach/math.Max(wide, 1))
	for _, f := range s {
		d := math.Sqrt(float64(f.x*f.x) + float64(f.y*f.y))
		dir := goal
		if d > 1e-6 {
			dir, _ = advance(goal, there.Scale(f.x/d).Add(left.Scale(f.y/d)), float64(d*k))
		}
		f.u.slot = dir.Scale(b.Radius)
	}
}

// roomy reports whether nobody in s is much closer to another than both like.
func roomy(s []flyer) bool {
	by := slices.Clone(s)
	slices.SortStableFunc(by, func(a, b flyer) int { return cmp.Compare(a.x, b.x) })
	most := 0.0
	for _, f := range by {
		most = math.Max(most, f.room)
	}
	for i, f := range by {
		for _, g := range by[i+1:] {
			dx, dy, want := g.x-f.x, g.y-f.y, float64(0.9*(f.room+g.room))
			if dx > 2*most {
				break
			}
			if float64(dx*dx)+float64(dy*dy) < float64(want*want) {
				return false
			}
		}
	}
	return true
}

// form gives everybody in s a place in a full disc: rows a little apart, the largest units
// in the middle and the smaller ones around them. Who goes where follows from where they are, so
// that few have to cross.
func form(s []flyer) {
	slices.SortStableFunc(s, func(a, b flyer) int { return cmp.Compare(b.room, a.room) })
	var all []flockPlace
	area := 0.0
	for i := 0; i < len(s); {
		n := i + 1
		for n < len(s) && s[n].room == s[i].room {
			n++
		}
		area += float64(float64(n-i) * s[i].room * s[i].room)
		from := len(all)
		for reach := float64(1.2*math.Sqrt(float64(1.2*area))) + float64(2*s[i].room); len(all)-from < n-i; reach = float64(1.25 * reach) {
			all = rows(all[:from], s[i].room, reach, n-i)
		}
		settleFlock(s[i:n], all[from:])
		i = n
	}
}

// rows appends up to n places for units with this room to taken, the closest to the middle that
// keep clear of those that are taken, no farther out than reach.
func rows(taken []flockPlace, room, reach float64, n int) []flockPlace {
	const rowGap = 0.8660254037844386 // between rows whose places are staggered
	step := float64(flockGap * room)
	var free []flockPlace
	k := int(reach / step)
	for row := -2 * k; row <= 2*k; row++ {
		x, shift := float64(float64(row)*step*rowGap), 0.0
		if row&1 != 0 {
			shift = 0.5
		}
		for col := -k - 1; col <= k; col++ {
			p := flockPlace{x, float64((float64(col) + shift) * step), room}
			if float64(p.x*p.x)+float64(p.y*p.y) <= float64(reach*reach) {
				free = append(free, p)
			}
		}
	}
	slices.SortStableFunc(free, func(a, b flockPlace) int {
		return cmp.Or(cmp.Compare(math.Round(float64(a.x*a.x)+float64(a.y*a.y)), math.Round(float64(b.x*b.x)+float64(b.y*b.y))),
			cmp.Compare(math.Abs(a.x), math.Abs(b.x))) // side by side first
	})
	others := taken
	for _, p := range free {
		if n == 0 {
			break
		}
		if !slices.ContainsFunc(others, func(o flockPlace) bool {
			dx, dy, want := p.x-o.x, p.y-o.y, p.room+o.room
			return float64(dx*dx)+float64(dy*dy) < float64(want*want)
		}) {
			taken, n = append(taken, p), n-1
		}
	}
	return taken
}

// settleFlock gives the units in s the places at, as many: the front half of the ones the
// front half of the others, then the left half of those, and so on.
func settleFlock(s []flyer, at []flockPlace) {
	if len(s) == 1 {
		s[0].x, s[0].y = at[0].x, at[0].y
		return
	}
	lo, hi := at[0], at[0]
	for _, p := range at {
		lo.x, lo.y, hi.x, hi.y = math.Min(lo.x, p.x), math.Min(lo.y, p.y), math.Max(hi.x, p.x), math.Max(hi.y, p.y)
	}
	along := hi.x-lo.x > hi.y-lo.y
	key := func(x, y float64) float64 {
		if along {
			return x
		}
		return y
	}
	slices.SortStableFunc(s, func(a, b flyer) int {
		return cmp.Or(cmp.Compare(key(a.x, a.y), key(b.x, b.y)), cmp.Compare(a.u.ID, b.u.ID))
	})
	slices.SortStableFunc(at, func(a, b flockPlace) int {
		return cmp.Or(cmp.Compare(key(a.x, a.y), key(b.x, b.y)), cmp.Compare(key(a.y, a.x), key(b.y, b.x)))
	})
	half := len(s) / 2
	settleFlock(s[:half], at[:half])
	settleFlock(s[half:], at[half:])
}
