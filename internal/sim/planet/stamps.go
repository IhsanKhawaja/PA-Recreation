package planet

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a designer placed by hand (PD-5), put on the finished landscape: the sea
// level, the cliffs and the metal of the rest of the planet stay where they are.
// Hills, craters and the like come first, in the order they were made, then the
// platforms on top of them. Water follows from the new heights. Cliffs do too, but
// only where the ground changed: a step that is too steep is impassable, one that
// was levelled no longer is.

const (
	stampPeak    = 0.45 // height of a hill against its radius, at Level 1: armies can just cross it
	stampStep    = 0.35 // the same for a plateau
	stampMostRel = 0.16 // the ground stays within this of the radius, as a fraction of it
	plateLow     = 4.0  // how far a platform stands above the ground under it at least, world units
	plateHigh    = 44.0 // and at most
	rampLongest  = 170.0
	steepest     = 0.7 // a steeper step can't be walked
	plateFoot    = 8.0 // nobody walks this close to the wall of a platform
	plateWall    = 8.0 // a lower one is a step that everybody takes
	depositGap   = 14.0
	depositMost  = 160 // metal spots a body can have
)

// frame is the tangent plane at a stamp: a point d on the ball lies x and z from
// it, in world units, turned with the stamp. Distances from the middle are true.
type frame struct {
	at, ex, ez mathx.Vec3
	radius     float64
	near       float64 // cosine of how far the stamp reaches
}

// newFrame faces turn clockwise from north.
func newFrame(s planetspec.Stamp, radius, reach float64) frame {
	north := mathx.V3(0, 1, 0).ProjectOnPlane(s.At)
	if north.Len() < 1e-6 {
		north = s.At.AnyPerp()
	}
	north = north.Norm()
	east := north.Cross(s.At)
	c, n := mathx.Cos(s.Turn), mathx.Sin(s.Turn)
	return frame{at: s.At, radius: radius, near: mathx.Cos(min(reach/radius, math.Pi)),
		ez: north.Scale(c).Add(east.Scale(n)), ex: east.Scale(c).Sub(north.Scale(n))}
}

// place is where d is on the plane, and false if it is out of reach.
func (f *frame) place(d mathx.Vec3) (x, z float64, ok bool) {
	dot := d.Dot(f.at)
	if dot < f.near {
		return 0, 0, false
	}
	far := float64(mathx.Acos(mathx.Clamp(dot, -1, 1)) * f.radius)
	t := d.Sub(f.at.Scale(dot))
	l := t.Len()
	if l < 1e-12 {
		return 0, 0, true
	}
	return float64(float64(t.Dot(f.ex)/l) * far), float64(float64(t.Dot(f.ez)/l) * far), true
}

// smooth runs from 0 at a to 1 at b.
func smooth(a, b, v float64) float64 {
	t := mathx.Clamp((v-a)/(b-a), 0, 1)
	return float64(float64(t*t) * (3 - float64(2*t)))
}

// addStamps puts stamps on pl, which is finished but for its Locator.
func addStamps(pl *Planet, stamps []planetspec.Stamp) {
	if len(stamps) == 0 {
		return
	}
	if pl.Cliff == nil {
		pl.Cliff = make([]bool, len(pl.Cells))
	}
	was := slices.Clone(pl.Heights)
	for _, s := range stamps {
		pl.shapeGround(s)
	}
	least, most := float64(pl.Radius*(1-stampMostRel)), float64(pl.Radius*(1+stampMostRel))
	for i, h := range pl.Heights {
		if h != was[i] {
			pl.Heights[i] = mathx.Clamp(h, least, most)
		}
	}
	foot := make([]bool, len(pl.Cells))
	if slices.ContainsFunc(stamps, func(s planetspec.Stamp) bool { return s.Tool == planetspec.Platform }) {
		pl.Ground = slices.Clone(pl.Heights)
		pl.Plates = nil
		for _, s := range stamps {
			if s.Tool == planetspec.Platform {
				pl.addPlate(s)
			}
		}
		for i := range pl.Plates {
			pl.plateFeet(&pl.Plates[i], foot)
		}
	}
	pl.reshaped(was, foot)
	pl.stampMetal(stamps)
	for _, s := range stamps {
		switch s.Tool {
		case planetspec.Trees:
			pl.Growth = append(pl.Growth, protocol.Growth{At: s.At, Size: s.Size, Amount: 0.5 + s.Level/2, Kind: s.Style})
		case planetspec.Rocks:
			pl.Growth = append(pl.Growth, protocol.Growth{At: s.At, Size: s.Size, Amount: 0.5 + s.Level/2, Rocks: true})
		case planetspec.Clear:
			pl.Growth = append(pl.Growth, protocol.Growth{At: s.At, Size: s.Size, Amount: -1})
		case planetspec.Landing:
			if c := pl.nearestCell(s.At); !slices.Contains(pl.Landings, c) {
				pl.Landings = append(pl.Landings, c)
			}
		}
	}
}

// nearestCell is CellAt before there is a Locator.
func (pl *Planet) nearestCell(d mathx.Vec3) int32 {
	best, most := int32(0), math.Inf(-1)
	for i, c := range pl.Cells {
		if dot := c.Dot(d); dot > most {
			best, most = int32(i), dot
		}
	}
	return best
}

// shapeGround changes the heights as s says, if it does that.
func (pl *Planet) shapeGround(s planetspec.Stamp) {
	r := min(s.Size, float64(pl.Radius*0.9))
	switch s.Tool {
	case planetspec.Crater:
		pl.bowl(s.At, float64(r/1.5), float64(float64(r/1.5)*float64(0.3*math.Abs(s.Level))))
		return
	case planetspec.Hill, planetspec.Plateau, planetspec.Flatten:
	default:
		return
	}
	level := pl.Heights[pl.nearestCell(s.At)]
	f := newFrame(s, pl.Radius, r)
	for i, c := range pl.Cells {
		x, z, ok := f.place(c)
		if !ok {
			continue
		}
		far := math.Sqrt(float64(x*x)+float64(z*z)) / r
		switch s.Tool {
		case planetspec.Hill:
			k := max(0, 1-float64(far*far))
			pl.Heights[i] += float64(float64(s.Level*stampPeak) * float64(r*float64(k*k)))
		case planetspec.Plateau:
			pl.Heights[i] += float64(float64(s.Level*stampStep) * float64(min(r, 120)*(1-smooth(0.82, 1, far))))
		case planetspec.Flatten:
			k := float64(math.Abs(s.Level) * (1 - smooth(0.65, 1, far)))
			pl.Heights[i] += float64((level - pl.Heights[i]) * k)
		}
	}
}

// Plate is a platform that stands on a planet: its top is flat, all at the
// same distance from the middle of the planet.
type Plate = protocol.Platform

// addPlate stands a platform on pl. One that overlaps another at the lowest
// Level is flush with it, so that they make one floor.
func (pl *Planet) addPlate(s planetspec.Stamp) {
	size := min(s.Size, float64(pl.Radius*0.5))
	p := Plate{At: s.At, Turn: s.Turn, Size: size, Round: s.Style&planetspec.PlateRound != 0, Half: mathx.Clamp(float64(size*0.5), 26, 55)}
	f := newFrame(s, pl.Radius, float64(size*math.Sqrt2)+rampLongest+plateFoot)
	type spot struct {
		c    int32
		x, z float64
	}
	var spots []spot
	base, plate := pl.SeaLevel, false // the highest thing under it
	for i, c := range pl.Cells {
		if x, z, ok := f.place(c); ok {
			spots = append(spots, spot{int32(i), x, z})
			if p.Over(x, z) <= 0 && pl.Heights[i] > base {
				base, plate = pl.Heights[i], pl.Heights[i] > pl.Ground[i]
			}
		}
	}
	rise := float64(plateHigh * float64((s.Level+1)/2))
	if !plate {
		rise = max(rise, plateLow)
	}
	p.Top = min(base+rise, float64(pl.Radius*(1+stampMostRel)))
	// A ramp ends where it meets the ground, or the sea.
	for k := range planetspec.Ramps(s.Style) {
		side := k // two ramps are opposite each other
		if planetspec.Ramps(s.Style) == 2 {
			side = 2 * k
		}
		long := min(float64((p.Top-pl.SeaLevel)/protocol.RampGrade), rampLongest)
		var far []spot
		for _, q := range spots {
			if out, side2 := protocol.RampPlace(side, q.x, q.z); math.Abs(side2) <= p.Half && out > size {
				far = append(far, spot{q.c, out - size, 0})
			}
		}
		slices.SortStableFunc(far, func(a, b spot) int { return cmpFloat(a.x, b.x) })
		// It has to stay above the ground all the way to its end.
		end := long
		for i := len(far) - 1; i >= 0; i-- {
			if far[i].x > long {
				continue
			}
			if top := p.Top - float64(far[i].x*protocol.RampGrade); top > pl.Ground[far[i].c] {
				break
			}
			end = far[i].x
		}
		p.Ramps[side] = end
	}
	for _, q := range spots {
		if p.Over(q.x, q.z) <= 0 {
			pl.Heights[q.c] = max(pl.Heights[q.c], p.Top)
		} else if h, on := p.Ramp(q.x, q.z); on {
			pl.Heights[q.c] = max(pl.Heights[q.c], h)
		}
	}
	pl.Plates = append(pl.Plates, p)
}

// plateFeet marks the cells beside the walls of p and its ramps: whoever stood
// there would stand half in the wall.
func (pl *Planet) plateFeet(p *Plate, foot []bool) {
	f := newFrame(planetspec.Stamp{At: p.At, Turn: p.Turn}, pl.Radius, float64(p.Size*math.Sqrt2)+rampLongest+plateFoot)
	for i, c := range pl.Cells {
		x, z, ok := f.place(c)
		if !ok {
			continue
		}
		over := p.Over(x, z)
		if over <= 0 {
			continue
		}
		if _, on := p.Ramp(x, z); on {
			continue
		}
		if over < plateFoot && p.Top-pl.Heights[i] > plateWall {
			foot[i] = true
		}
		for side, long := range p.Ramps {
			out, across := protocol.RampPlace(side, x, z)
			if long > 0 && out > p.Size && out-p.Size < long && math.Abs(across) < p.Half+plateFoot && p.Top-float64((out-p.Size)*protocol.RampGrade)-pl.Heights[i] > plateWall {
				foot[i] = true
			}
		}
	}
}

// reshaped works out the water and the cliffs where the heights are no longer
// those in was, and closes the cells in foot.
func (pl *Planet) reshaped(was []float64, foot []bool) {
	moved := make([]bool, len(was))
	for i, h := range pl.Heights {
		if h != was[i] {
			moved[i] = true
			pl.Water[i] = h < pl.SeaLevel
		}
	}
	old := slices.Clone(pl.Cliff)
	half := float64(float64(0.5*cliffStep) * pl.Radius) // as in addCliffs
	for i := range moved {
		c := int32(i)
		if pl.Water[c] {
			pl.Cliff[c] = false
			continue
		}
		steep, near, still := false, moved[c], false
		for _, nb := range pl.Neighbors[c] {
			if pl.Water[nb] {
				near = near || moved[nb]
				continue // nobody walks there anyway
			}
			drop, far := pl.Heights[c]-pl.Heights[nb], float64(pl.Cells[c].Dist(pl.Cells[nb])*pl.Radius)
			still = still || drop > half
			if !moved[c] && !moved[nb] {
				continue
			}
			near = true
			if drop > float64(steepest*far) && (old[c] || drop > was[c]-was[nb]+1) {
				steep = true
			}
		}
		if near { // a cliff that nobody touched is one as long as it stands over something
			pl.Cliff[c] = steep || old[c] && !moved[c] && still
		}
		if foot[c] {
			pl.Cliff[c] = true
		}
	}
}

// stampMetal takes metal spots away and adds others, and groups them again.
func (pl *Planet) stampMetal(stamps []planetspec.Stamp) {
	frames := make([]frame, len(pl.Plates))
	for i := range pl.Plates {
		p := &pl.Plates[i]
		frames[i] = newFrame(planetspec.Stamp{At: p.At, Turn: p.Turn}, pl.Radius, float64(p.Size*math.Sqrt2)+rampLongest)
	}
	gone := func(c int32) bool { // where nobody can stand, and on ramps
		for i := range frames {
			if x, z, ok := frames[i].place(pl.Cells[c]); ok && pl.Plates[i].Over(x, z) > 0 {
				if h, on := pl.Plates[i].Ramp(x, z); on && h >= pl.Ground[c] {
					return true
				}
			}
		}
		return !pl.Walkable(c)
	}
	keep := make(map[int32]bool, len(pl.MetalSpots))
	var spots []int32
	for _, c := range pl.MetalSpots {
		if !gone(c) {
			keep[c], spots = true, append(spots, c)
		}
	}
	var added []int32
	for _, s := range stamps {
		switch s.Tool {
		case planetspec.NoMetal:
			near := mathx.Cos(min(s.Size/pl.Radius, math.Pi))
			out := func(c int32) bool { return pl.Cells[c].Dot(s.At) >= near }
			spots, added = slices.DeleteFunc(spots, out), slices.DeleteFunc(added, out)
		case planetspec.Deposit:
			c := pl.nearestCell(s.At)
			if gone(c) || len(spots)+len(added) >= depositMost {
				continue
			}
			gap := mathx.Cos(depositGap / pl.Radius)
			close := func(o int32) bool { return pl.Cells[o].Dot(pl.Cells[c]) > gap }
			if !slices.ContainsFunc(spots, close) && !slices.ContainsFunc(added, close) {
				added = append(added, c)
			}
		}
	}
	if len(added) == 0 && len(spots) == len(pl.MetalSpots) {
		return
	}
	clear(keep)
	for _, c := range spots {
		keep[c] = true
	}
	// The groups there were keep what is left of them.
	type group struct {
		center int32
		cells  []int32
	}
	var groups []group
	for _, mc := range pl.MetalClusters {
		g := group{center: mc.Center}
		for _, c := range pl.SpotCells(mc) {
			if keep[c] {
				g.cells = append(g.cells, c)
			}
		}
		if len(g.cells) == 0 {
			continue
		}
		if gone(g.center) {
			g.center = g.cells[0]
		}
		groups = append(groups, g)
	}
	reach := mathx.Cos(ClusterRadius / pl.Radius)
	for _, c := range added { // the closest group that reaches it, or one of its own
		best, most := -1, reach
		for i, g := range groups {
			if dot := pl.Cells[g.center].Dot(pl.Cells[c]); dot >= most {
				best, most = i, dot
			}
		}
		if best < 0 {
			groups = append(groups, group{c, []int32{c}})
			continue
		}
		groups[best].cells = append(groups[best].cells, c)
	}
	all := append(spots, added...)
	slices.Sort(all)
	pl.MetalSpots, pl.MetalClusters = all, nil
	for _, g := range groups {
		mc := MetalCluster{Center: g.center}
		for _, c := range g.cells {
			i, _ := slices.BinarySearch(all, c)
			mc.Spots = append(mc.Spots, int32(i))
		}
		slices.Sort(mc.Spots)
		pl.MetalClusters = append(pl.MetalClusters, mc)
	}
	slices.SortFunc(pl.MetalClusters, func(a, b MetalCluster) int { return int(a.Center) - int(b.Center) })
}
