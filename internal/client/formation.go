package client

import (
	"cmp"
	"math"
	"slices"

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
		out = append(out, f)
	})
	return out
}

// formationGround says where on a body the units of a layer can stand.
type formationGround struct {
	td  *protocol.TerrainData
	loc *geo.Locator
}

// stands reports whether a unit of layer can stand at dir; hint is the cell
// of the last question, for a quick answer.
func (g formationGround) stands(layer protocol.Layer, dir mathx.Vec3, hint *int32) bool {
	if g.td == nil || layer != protocol.LayerLand && layer != protocol.LayerNaval {
		return true
	}
	c := g.loc.NearestFrom(dir, *hint)
	*hint = c
	if layer == protocol.LayerNaval {
		return g.td.Water[c]
	}
	return !g.td.Water[c] && (g.td.Cliff == nil || !g.td.Cliff[c])
}

// formationSpots is where each of units goes: spots[i] is unit i's place,
// planet-local at radius r. nil when there is no line. With assign off the
// places are right but not yet whose is whose, which is all a preview needs.
func formationSpots(line []mathx.Vec3, r float64, units []formationUnit, ground formationGround, assign bool) []mathx.Vec3 {
	if len(line) == 0 || len(units) == 0 {
		return nil
	}
	spots := make([]mathx.Vec3, len(units))
	for layer := protocol.LayerLand; layer <= protocol.LayerOrbital; layer++ {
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
		hint := int32(0)
		places := formationPlaces(line, r, len(idx), gap, mid, func(dir mathx.Vec3) bool { return ground.stands(layer, dir, &hint) })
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

// formationPlaces spreads n places evenly along line, gap apart or more. If
// they don't fit in one row, more rows of the same number stand behind it, on the
// side where the units come from (from). Stretches where ok says nobody can
// stand (water, cliffs) are left out.
func formationPlaces(line []mathx.Vec3, r float64, n int, gap float64, from mathx.Vec3, ok func(dir mathx.Vec3) bool) []mathx.Vec3 {
	if n == 1 { // a single unit goes where the cursor was let go
		return []mathx.Vec3{line[len(line)-1].Norm().Scale(r)}
	}
	first := sampleRow(line, r, ok)
	perRow := min(int(first.length/gap)+1, n)
	rows := (n + perRow - 1) / perRow
	side := 1.0
	a, b := line[0], line[len(line)-1]
	if m := a.Add(b); from.Sub(m.Scale(0.5)).Dot(m.Cross(b.Sub(a))) < 0 {
		side = -1
	}
	out := make([]mathx.Vec3, 0, n)
	for k := range rows {
		row := first
		if k > 0 {
			row = sampleRow(offsetLine(line, r, side*float64(k)*gap), r, ok)
		}
		// The first rows take one more where n doesn't divide evenly.
		m := n / rows
		if k < n%rows {
			m++
		}
		out = row.spread(out, m)
	}
	return out
}

// offsetLine is line moved by d world units to its left (seen from above,
// along the line), or to its right when d is negative.
func offsetLine(line []mathx.Vec3, r, d float64) []mathx.Vec3 {
	const reach = 3 // points to each side that a point's direction is taken from
	out := make([]mathx.Vec3, 0, len(line))
	var left mathx.Vec3
	for i, p := range line {
		up := p.Norm()
		along := line[min(i+reach, len(line)-1)].Sub(line[max(i-reach, 0)])
		if l := up.Cross(along).Norm(); l != (mathx.Vec3{}) {
			left = l
		} else if left == (mathx.Vec3{}) { // a line of one point, or one that starts by turning back
			left = up.AnyPerp().Norm()
		}
		q := up.Scale(r).Add(left.Scale(d))
		// On the inside of a tight bend the points bunch up and run backward: leave those out.
		if n := len(out); n > 0 && q.Sub(out[n-1]).Dot(along) <= 0 && i < len(line)-1 {
			continue
		}
		out = append(out, q)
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
}

// sampleRow cuts line into pieces. If nobody can stand anywhere on it, all of it
// counts: the units then get as close as they can.
func sampleRow(line []mathx.Vec3, r float64, ok func(dir mathx.Vec3) bool) formationRow {
	row := formationRow{r: r}
	stand := []bool{}
	add := func(d mathx.Vec3) {
		row.pts = append(row.pts, d)
		stand = append(stand, ok(d))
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
	measure := func(all bool) {
		row.at, row.length = row.at[:0], 0
		for i := range row.pts {
			if i > 0 && (all || stand[i] && stand[i-1]) {
				row.length += row.pts[i-1].AngleTo(row.pts[i]) * r
			}
			row.at = append(row.at, row.length)
		}
	}
	measure(false)
	if row.length == 0 {
		measure(true)
	}
	return row
}

// spread appends n places to dst, evenly over the row's standing room, from
// its start to its end; a single one goes in the middle.
func (row formationRow) spread(dst []mathx.Vec3, n int) []mathx.Vec3 {
	i := 1
	for k := range n {
		want := row.length / 2
		if n > 1 {
			want = row.length * float64(k) / float64(n-1)
		}
		for i < len(row.at)-1 && (row.at[i] < want || row.at[i] == row.at[i-1]) {
			i++ // on to the piece that holds it, past those without standing room
		}
		if len(row.pts) == 1 {
			dst = append(dst, row.pts[0].Scale(row.r))
			continue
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
