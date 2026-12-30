package client

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Formation lines (G15): hold the right button and draw a line; on release
// the selected units spread out evenly along it, each with a move order of its
// own. Everything here is pure (no raylib calls); formationdraw.go follows the
// mouse and paints the line.
//
// An army too big for one row along the line stands in several, one behind
// the other on the side it comes from. Every layer (land, sea, air, orbit) gets the
// whole line for itself, so aircraft fly over the ground units' line instead
// of leaving holes in it.

const (
	formationDragPx  = 14.0 // a right-press that moves less than this is still a click
	formationStep    = 2.0  // world units between the points kept of the drawn line
	formationMaxPts  = 512  // past this many, every second one is dropped
	formationRoom    = 1.5  // a unit's share of a row, in unit widths
	formationSample  = 1.5  // world units between the spots a row is tested at
	formationEmpty   = 60.0 // world units without standing room behind the line before rows go in front of it
	formationMaxSwap = 12   // rounds of swapping spots to keep paths from crossing
)

// formationDrag is a line being drawn.
type formationDrag struct {
	on    bool // the right button went down on the world and is still held
	shown bool // it has moved far enough to be a line, not a click
	body  protocol.BodyID
	step  float64      // spacing of pts
	pts   []mathx.Vec3 // planet-local points on the ground; the last one follows the cursor
}

// add takes the cursor's place on the ground into the line.
func (d *formationDrag) add(p mathx.Vec3) {
	if d.step == 0 {
		d.step = formationStep
	}
	n := len(d.pts)
	if n == 0 {
		d.pts = append(d.pts, p, p)
		return
	}
	d.pts[n-1] = p
	if d.pts[n-2].Dist(p) >= d.step { // far enough for a point of its own
		d.pts = append(d.pts, p)
	}
	if len(d.pts) <= formationMaxPts {
		return
	}
	last := d.pts[len(d.pts)-1]
	kept := d.pts[:0]
	for i := 0; i < len(d.pts); i += 2 {
		kept = append(kept, d.pts[i])
	}
	if kept[len(kept)-1] != last {
		kept = append(kept, last)
	}
	d.pts, d.step = kept, 2*d.step
}

// formationUnit is one unit that will take a place in the line.
type formationUnit struct {
	id     protocol.EntityID
	layer  protocol.Layer
	radius float64
	from   mathx.Vec3 // where it sets out from, planet-local
}

// formationUnits are the selected mobile units on body. With queued (shift)
// they set out from the end of the orders they already have.
func formationUnits(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID, queued bool) []formationUnit {
	var out []formationUnit
	forSelected(sel, units, func(u *protocol.UnitState) {
		info := catalog[u.Def]
		if u.Body != body || body == 0 || info.Kind != protocol.DefUnit {
			return
		}
		f := formationUnit{id: u.ID, layer: u.Layer, radius: info.Radius, from: u.Pos}
		if n := len(u.OrderQueue); queued && n > 0 && u.OrderQueue[n-1].Body == body && u.OrderQueue[n-1].Pos != (mathx.Vec3{}) {
			f.from = u.OrderQueue[n-1].Pos
		}
		if info.Hovers {
			f.layer = layerHover
		}
		out = append(out, f)
	})
	for i := range out { // beside tanks and bots they stand with them, on land
		if out[i].layer == layerHover && slices.ContainsFunc(out, func(o formationUnit) bool { return o.layer == protocol.LayerLand }) {
			out[i].layer = protocol.LayerLand
		}
	}
	return out
}

// layerHover stands for units that hover by themselves: they line up on land and
// water alike.
const layerHover = protocol.LayerNone

// formationGround says where on a body the units of a layer can stand.
type formationGround struct {
	td  *protocol.TerrainData
	loc *geo.Locator
}

// stands reports whether a unit of layer can stand at dir; hint is the cell
// of the last question, for a quick answer.
func (g formationGround) stands(layer protocol.Layer, dir mathx.Vec3, hint *int32) bool {
	if g.td == nil || layer == protocol.LayerAir || layer == protocol.LayerOrbital {
		return true
	}
	c := g.loc.NearestFrom(dir, *hint)
	*hint = c
	if layer == protocol.LayerNaval {
		return g.td.Water[c] && g.td.Look.Kind.Sails()
	}
	return (layer == layerHover || !g.td.Water[c]) && (g.td.Cliff == nil || !g.td.Cliff[c])
}

// formationSpots is where each of units goes: spots[i] is unit i's place,
// planet-local at radius r. nil when there is no line. With assign off the
// places are right but not yet whose is whose, which is all a preview needs.
func formationSpots(line []mathx.Vec3, r float64, units []formationUnit, ground formationGround, assign bool) []mathx.Vec3 {
	return new(linePlan).spots(line, r, units, ground, assign)
}

// linePlan is where a line last sent everyone. For a big army that takes
// milliseconds to find, and while the line is being held it rarely changes.
type linePlan struct {
	body   protocol.BodyID // the line's; another one's ground has other places
	layers [protocol.LayerOrbital + 1]layerPlan
}

// layerPlan is the places of one layer, and all that they depend on.
type layerPlan struct {
	line      []mathx.Vec3
	n         int
	gap, side float64
	places    []mathx.Vec3
}

// spots is formationSpots, without looking for places that are known already.
func (plan *linePlan) spots(line []mathx.Vec3, r float64, units []formationUnit, ground formationGround, assign bool) []mathx.Vec3 {
	if len(line) == 0 || len(units) == 0 {
		return nil
	}
	spots := make([]mathx.Vec3, len(units))
	for layer := layerHover; layer <= protocol.LayerOrbital; layer++ {
		var idx []int
		for i := range units {
			if units[i].layer == layer {
				idx = append(idx, i)
			}
		}
		if len(idx) == 0 {
			continue
		}
		from := make([]mathx.Vec3, len(idx))
		var mid mathx.Vec3
		var sum, widest float64
		for k, i := range idx {
			from[k] = units[i].from.Norm().Scale(r)
			mid = mid.Add(from[k])
			sum += units[i].radius
			widest = math.Max(widest, units[i].radius)
		}
		// Room for two average units side by side, or for the widest one
		// beside an average one.
		mean := sum / float64(len(idx))
		gap := math.Max(math.Max(2*mean, mean+widest)*formationRoom, 1)
		places := plan.layers[layer].find(line, r, len(idx), gap, mid, func(dir mathx.Vec3, hint *int32) bool { return ground.stands(layer, dir, hint) })
		if !assign {
			for k, i := range idx {
				spots[i] = places[k]
			}
			continue
		}
		for k, p := range formationAssign(from, places, line) {
			spots[idx[k]] = places[p]
		}
	}
	return spots
}

// find spreads n places evenly along line, gap apart or more. If
// they don't fit in one row, more rows stand behind it, on the side where the
// units come from (from), and on the other side once there is no room left.
// Stretches where ok says nobody can stand (water, cliffs) are left out. A
// line too short for a reasonable row is made longer at both ends, so that a
// big army stands in a block and not in a column.
func (p *layerPlan) find(line []mathx.Vec3, r float64, n int, gap float64, from mathx.Vec3, ok standsFunc) []mathx.Vec3 {
	if n == 1 { // a single unit goes where the cursor was let go
		return []mathx.Vec3{line[len(line)-1].Norm().Scale(r)}
	}
	line = widenLine(line, r, math.Ceil(math.Sqrt(float64(n)/2))*gap, from)
	side := 1.0
	a, b := line[0], line[len(line)-1]
	if m := a.Add(b); from.Sub(m.Scale(0.5)).Dot(m.Cross(b.Sub(a))) < 0 {
		side = -1
	}
	if p.n == n && p.gap == gap && p.side == side && slices.Equal(p.line, line) {
		return p.places
	}
	*p = layerPlan{append(p.line[:0], line...), n, gap, side, placesAlong(line, r, n, gap, side, ok)}
	return p.places
}

// standsFunc reports whether one can stand at dir; hint is as in
// formationGround.stands. Several goroutines may ask at once.
type standsFunc func(dir mathx.Vec3, hint *int32) bool

// placesAlong is find for a line that is long enough, with the rows behind it
// on side first.
func placesAlong(line []mathx.Vec3, r float64, n int, gap, side float64, ok standsFunc) []mathx.Vec3 {
	rows, room := formationRows(line, r, n, gap, side, ok)
	if len(rows) == 0 { // nowhere to stand: they get as close as they can
		rows, room = formationRows(line, r, n, gap, side, func(mathx.Vec3, *int32) bool { return true })
	}
	take := make([]int, len(rows))
	total := 0
	for k := range rows {
		take[k] = room[k]
		total += room[k]
	}
	// One fewer or more in each row, from the back, until the number is right.
	for k := len(rows) - 1; total != n; k = (k + len(rows) - 1) % len(rows) {
		if total > n && take[k] > 0 {
			take[k]--
			total--
		} else if total < n {
			take[k]++
			total++
		}
	}
	out := make([]mathx.Vec3, 0, n)
	for k, row := range rows {
		out = row.spread(out, take[k])
	}
	return out
}

// formationRows are the rows it takes to hold n units, the drawn line first,
// and how many each has room for. They may hold fewer than n on a small
// planet. Rows are to the left of the line (side 1) or to its right (-1).
func formationRows(line []mathx.Vec3, r float64, n int, gap, side float64, ok standsFunc) (rows []formationRow, room []int) {
	// A few points of the line, to keep rows off it: inside a bend, a row
	// farther out than the bend is wide would come back to the line.
	near := make([]mathx.Vec3, 0, 130)
	for i := 0; i < len(line); i += 1 + len(line)/128 {
		near = append(near, line[i].Norm())
	}
	near = append(near, line[len(line)-1].Norm())
	// at is the row d away from the line, on its own hint.
	at := func(d float64) formationRow {
		hint := int32(0)
		if d == 0 {
			return sampleRow(line, r, gap, func(dir mathx.Vec3) bool { return ok(dir, &hint) })
		}
		far := mathx.Cos(math.Max(math.Abs(d)-0.3*gap, 0) / r)
		return sampleRow(offsetLine(line, r, d), r, gap, func(dir mathx.Vec3) bool {
			for _, p := range near {
				if p.Dot(dir) > far {
					return false
				}
			}
			return ok(dir, &hint)
		})
	}
	have := 0
	add := func(s formationRow) bool {
		if s.length == 0 {
			return false
		}
		k := int(s.length/gap + 1e-9)
		if !s.closed {
			k++
		}
		rows, room = append(rows, s), append(room, k)
		have += k
		return true
	}
	add(at(0))
	var next [formationAhead]formationRow
	for _, side := range []float64{side, -side} {
		empty, ready := 0, 0
		for k := 1; have < n; k++ {
			if d := float64(k) * gap; d > r || float64(empty)*gap > formationEmpty {
				break
			}
			if ready == 0 { // as many as it will take if they are like the last one, side by side
				ready = 1
				if len(room) > 0 {
					ready = min((n-have-1)/room[len(room)-1]+1, len(next), runtime.GOMAXPROCS(0))
				}
				var wg sync.WaitGroup
				for i := range ready {
					row := &next[ready-1-i] // taken from the back
					if i == ready-1 {
						*row = at(side * (float64(k+i) * gap))
						break
					}
					wg.Go(func() { *row = at(side * (float64(k+i) * gap)) })
				}
				wg.Wait()
			}
			ready--
			if !add(next[ready]) {
				empty++
			} else {
				empty = 0
			}
		}
	}
	return rows, room
}

// formationAhead is how many rows are looked for at once.
const formationAhead = 8

// lineLength is the length of line over the ground.
func lineLength(line []mathx.Vec3, r float64) float64 {
	l := 0.0
	for i := 1; i < len(line); i++ {
		l += line[i-1].AngleTo(line[i]) * r
	}
	return l
}

// widenLine is line made at least width long, by the same at both ends. A line
// without a direction is laid across the way from from.
func widenLine(line []mathx.Vec3, r, width float64, from mathx.Vec3) []mathx.Vec3 {
	miss := (width - lineLength(line, r)) / 2
	if miss <= 0 {
		return line
	}
	a, b := line[0].Norm(), line[len(line)-1].Norm()
	along := b.Sub(a).ProjectOnPlane(a)
	if along.Len()*r < 0.01 {
		along = a.Cross(from.Norm().Sub(a))
	}
	if along.Norm() == (mathx.Vec3{}) {
		along = a.AnyPerp()
	}
	step := func(p, dir mathx.Vec3) mathx.Vec3 {
		dir = dir.ProjectOnPlane(p).Norm()
		return p.Scale(math.Cos(miss / r)).Add(dir.Scale(math.Sin(miss / r))).Scale(r)
	}
	out := append(make([]mathx.Vec3, 0, len(line)+2), step(a, along.Neg()))
	out = append(out, line...)
	return append(out, step(b, along))
}

// offsetLine is line moved by d world units to its left (seen from above,
// along the line), or to its right when d is negative.
func offsetLine(line []mathx.Vec3, r, d float64) []mathx.Vec3 {
	const reach = 3 // points to each side that a point's direction is taken from
	out := make([]mathx.Vec3, 0, len(line))
	c, s := math.Cos(d/r), math.Sin(d/r)
	var left mathx.Vec3
	for i, p := range line {
		up := p.Norm()
		along := line[min(i+reach, len(line)-1)].Sub(line[max(i-reach, 0)])
		if l := up.Cross(along).Norm(); l != (mathx.Vec3{}) {
			left = l
		} else if left == (mathx.Vec3{}) {
			left = up.AnyPerp().Norm()
		}
		out = append(out, up.Scale(c).Add(left.Scale(s)).Scale(r))
	}
	return out
}

// formationRow is a row cut into short pieces, keeping those that can be
// stood on.
type formationRow struct {
	r      float64
	pts    []mathx.Vec3 // unit directions, every piece's start and end
	at     []float64    // at[i] is how much standing room lies before pts[i]
	length float64      // of standing room in all, in world units
	closed bool         // its ends meet, so the last place must not be on the first
}

// sampleRow cuts line into pieces and measures where ok says one can stand.
func sampleRow(line []mathx.Vec3, r, gap float64, ok func(dir mathx.Vec3) bool) formationRow {
	row := formationRow{r: r}
	was, first := false, false
	add := func(d mathx.Vec3) {
		can := ok(d)
		if n := len(row.pts); n == 0 {
			first = can
		} else if can && was {
			row.length += row.pts[n-1].AngleTo(d) * r
		}
		row.pts, row.at, was = append(row.pts, d), append(row.at, row.length), can
	}
	for i, p := range line {
		d := p.Norm()
		if i > 0 {
			prev := line[i-1].Norm()
			n := int(math.Ceil(prev.AngleTo(d) * r / formationSample))
			for k := 1; k < n; k++ {
				add(prev.Slerp(d, float64(k)/float64(n)))
			}
		}
		add(d)
	}
	row.closed = first && was && row.length > 3*gap && row.pts[0].AngleTo(row.pts[len(row.pts)-1])*r < gap
	return row
}

// spread appends n places to dst, evenly over the row's standing room, from
// its start to its end; a single one goes in the middle.
func (row formationRow) spread(dst []mathx.Vec3, n int) []mathx.Vec3 {
	i := 1
	for k := range n {
		want := row.length / 2
		switch {
		case row.closed:
			want = row.length * float64(k) / float64(n)
		case n > 1:
			want = math.Min(row.length*float64(k)/float64(n-1), row.length)
		}
		for i < len(row.at)-1 && (row.at[i] < want || row.at[i] == row.at[i-1]) {
			i++ // on to the piece that holds it, past those without standing room
		}
		t := 0.0
		if piece := row.at[i] - row.at[i-1]; piece > 0 {
			t = mathx.Clamp((want-row.at[i-1])/piece, 0, 1)
		}
		dst = append(dst, row.pts[i-1].Slerp(row.pts[i], t).Norm().Scale(row.r))
	}
	return dst
}

// formationAssign gives every unit a place of its own: out[i] is the index in
// places of the unit that sets out from from[i]. It starts with both in the same
// order along the line and then swaps places between two units wherever that
// makes the sum of their squared ways shorter. With squares, long ways count
// more: whoever stands in front goes to the front row and nobody has to push
// through a row that is already standing.
func formationAssign(from, places, line []mathx.Vec3) []int {
	n := len(from)
	along := line[len(line)-1].Sub(line[0])
	order := func(pts []mathx.Vec3) []int {
		idx := make([]int, len(pts))
		for i := range idx {
			idx[i] = i
		}
		slices.SortStableFunc(idx, func(a, b int) int { return cmp.Compare(pts[a].Dot(along), pts[b].Dot(along)) })
		return idx
	}
	out := make([]int, n)
	us, ps := order(from), order(places)
	for k, u := range us {
		out[u] = ps[k]
	}
	for range formationMaxSwap {
		swapped := false
		for i := range n {
			for j := i + 1; j < n; j++ {
				// |a-p|²+|b-q|² > |a-q|²+|b-p|², multiplied out.
				if from[i].Sub(from[j]).Dot(places[out[i]].Sub(places[out[j]])) < -1e-6 {
					out[i], out[j] = out[j], out[i]
					swapped = true
				}
			}
		}
		if !swapped {
			break
		}
	}
	return out
}

// formationCommands gives every unit its own move (or attack-move) order to
// its spot.
func formationCommands(player protocol.PlayerID, units []formationUnit, spots []mathx.Vec3, body protocol.BodyID, attack, appendIt bool) []protocol.Command {
	var out []protocol.Command
	for i := range spots {
		if cmd, ok := moveCommand(player, selection{units[i].id}, body, spots[i], attack, appendIt); ok {
			out = append(out, cmd)
		}
	}
	return out
}
