package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Who touches whom on the ground. separate's own grid has cells as wide as the
// largest thing on the map, so next to a factory or a titan each of a thousand
// bots would look at a hundred others that it doesn't touch. Here units of about one
// size have a grid of their own, with cells as wide as two of them, and each unit
// looks into the grid of every size. What it finds goes through separation.interact
// in the order of separate's grid, so the result is the same to the last bit as
// if it had looked at everybody there.

// touchSize is the units of about one size on one body and layer.
type touchSize struct {
	body  protocol.BodyID
	layer protocol.Layer
	size  uint8   // radii up to smallest*2^size, and over half of that but for 0
	r     float64 // the largest radius
	cell  float64
	least float64 // the lowest any of them stands: all are measured at that height

	from, to int32 // its cells in touchGrid.runs
}

// touchEntry is one unit: at its direction, at the height that all are measured at.
type touchEntry struct {
	pos, up mathx.Vec3
	r       float64
	i       int32 // which of separation.entries it is
}

// touchRun is one cell with somebody in it.
type touchRun struct {
	key      uint64
	x, y, z  int32
	from, to int32 // of touchGrid.list
	size     int32 // index into touchGrid.sizes
	mobile   bool  // somebody in it can be pushed
}

type touchGrid struct {
	sizes []touchSize
	of    []int32 // per entry of separation: its size, -1 = it flies
	list  []touchEntry
	runs  []touchRun // by key
	sort  sorter
}

// touchCurve makes up for a cell's distance being measured straight and
// not along the tangent, up to 0.6 radians apart.
const touchCurve = 1.06

// smallest is the largest radius of the smallest size: bots, and most tanks. A size more
// costs everybody a look into one more grid, which only pays for much larger ones.
const smallest = 6.5

func touchKey(z *touchSize, x, y, cz int32) uint64 {
	return gridKey(z.body, z.layer|protocol.Layer(z.size<<4), x, y, cz)
}

// build puts everybody on the ground into the grids.
func (g *touchGrid) build(entries []sepEntry) {
	g.sizes, g.of, g.list, g.runs, g.sort.list = g.sizes[:0], g.of[:0], g.list[:0], g.runs[:0], g.sort.list[:0]
	for i := range entries {
		e := &entries[i]
		if flies(e.u.Layer) {
			g.of = append(g.of, -1)
			continue
		}
		size := uint8(0)
		for top := smallest; top < e.r && size < 15; top = float64(top * 2) {
			size++
		}
		k := slices.IndexFunc(g.sizes, func(z touchSize) bool { return z.size == size && z.body == e.u.Body && z.layer == e.u.Layer })
		if k < 0 {
			k = len(g.sizes)
			g.sizes = append(g.sizes, touchSize{body: e.u.Body, layer: e.u.Layer, size: size, least: math.Inf(1)})
		}
		z := &g.sizes[k]
		z.r, z.least = math.Max(z.r, e.r), math.Min(z.least, e.pos.Len())
		g.of = append(g.of, int32(k))
	}
	for i := range g.sizes { // one height for all sizes that meet
		for j := range g.sizes {
			if a, b := &g.sizes[i], &g.sizes[j]; a.body == b.body && a.layer == b.layer {
				a.least = math.Min(a.least, b.least)
			}
		}
	}
	for i := range g.sizes {
		z := &g.sizes[i]
		z.cell = math.Max(float64(2*(1+TouchMargin)*touchCurve*z.r), float64(z.least/4000)) // gridKey has room for 4,094 cells each way
	}
	for i := range entries {
		if k := g.of[i]; k >= 0 {
			z := &g.sizes[k]
			x, y, cz := z.cellOf(entries[i].up)
			g.sort.list = append(g.sort.list, keyed{touchKey(z, x, y, cz), int32(i)})
		}
	}
	for n, k := range g.sort.sorted() {
		e := &entries[k.i]
		if m := len(g.runs); m == 0 || g.runs[m-1].key != k.key {
			z := &g.sizes[g.of[k.i]]
			x, y, cz := z.cellOf(e.up)
			g.runs = append(g.runs, touchRun{key: k.key, x: x, y: y, z: cz, from: int32(n), size: g.of[k.i]})
			if z.to == 0 {
				z.from = int32(m)
			}
			z.to = int32(m + 1)
		}
		run := &g.runs[len(g.runs)-1]
		run.to = int32(n + 1)
		run.mobile = run.mobile || e.mobile
		g.list = append(g.list, touchEntry{pos: e.pos, up: e.up, r: e.r, i: k.i})
	}
}

func (z *touchSize) cellOf(up mathx.Vec3) (x, y, cz int32) {
	k := z.least / z.cell
	return int32(math.Floor(float64(up.X * k))), int32(math.Floor(float64(up.Y * k))), int32(math.Floor(float64(up.Z * k)))
}

// seek returns the first cell from from on whose key is at least key.
func (g *touchGrid) seek(from int, key uint64) int {
	lo, step := from, 1
	if lo >= len(g.runs) || g.runs[lo].key >= key {
		return lo
	}
	for lo+step < len(g.runs) && g.runs[lo+step].key < key {
		lo += step
		step *= 2
	}
	hi := min(lo+step, len(g.runs))
	for lo+1 < hi {
		if m := int(uint(lo+hi) / 2); g.runs[m].key < key {
			lo = m
		} else {
			hi = m
		}
	}
	return hi
}

// pushGround is separate's read phase for everybody on the ground and the water.
func (s *separation) pushGround() {
	g := &s.touch
	g.build(s.entries)
	const chunk = 16
	parallel((len(g.runs)+chunk-1)/chunk, func(k int) {
		var spans [64]touchSpan
		var near [32]int32
		var at [9]int32
		size := int32(-1)
		for r := k * chunk; r < min((k+1)*chunk, len(g.runs)); r++ {
			c := &g.runs[r]
			if c.size != size { // the columns around the first of them; those around the next ones are farther on
				size = c.size
				for i := range at {
					at[i] = g.sizes[size].from
				}
			}
			if c.mobile {
				s.pushCell(c, &at, spans[:0], near[:0])
			}
		}
	})
}

// fewCells: a size with this many cells or fewer is looked through instead of looked up.
const fewCells = 8

// touchSpan is a stretch of touchGrid.list.
type touchSpan struct{ from, to int32 }

// pushCell works out the pushes on everybody in cell c. at is where the search for each of the
// nine columns around it begins; spans and near are scratch.
func (s *separation) pushCell(c *touchRun, at *[9]int32, spans []touchSpan, near []int32) {
	g := &s.touch
	mine := &g.sizes[c.size]
	// Everybody in it looks at the same cells around it.
	take := func(r *touchRun) {
		if n := len(spans); n > 0 && spans[n-1].to == r.from {
			spans[n-1].to = r.to
		} else {
			spans = append(spans, touchSpan{r.from, r.to})
		}
	}
	for k := range at { // its own size: as wide as two of them, so the next cell each way is enough
		dx, dy := int32(k/3)-1, int32(k%3)-1
		last := touchKey(mine, c.x+dx, c.y+dy, c.z+1)
		j := g.seek(int(at[k]), touchKey(mine, c.x+dx, c.y+dy, c.z-1))
		for at[k] = int32(j); j < len(g.runs) && g.runs[j].key <= last; j++ {
			take(&g.runs[j])
		}
	}
	for i := range g.sizes {
		z := &g.sizes[i]
		if z == mine || z.body != mine.body || z.layer != mine.layer {
			continue
		}
		reach := float64((mine.r+z.r)*(1+TouchMargin)*touchCurve) + gridSlack
		span := func(cell int32) (lo, hi int32) {
			at := float64(float64(cell) * mine.cell)
			return int32(math.Floor((at - reach) / z.cell)), int32(math.Floor((at + mine.cell + reach) / z.cell))
		}
		x0, x1 := span(c.x)
		y0, y1 := span(c.y)
		z0, z1 := span(c.z)
		if z.to-z.from <= fewCells { // two commanders among thousands
			for j := z.from; j < z.to; j++ {
				if r := &g.runs[j]; r.x >= x0 && r.x <= x1 && r.y >= y0 && r.y <= y1 && r.z >= z0 && r.z <= z1 {
					take(r)
				}
			}
			continue
		}
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				last := touchKey(z, x, y, z1)
				for j := g.seek(int(z.from), touchKey(z, x, y, z0)); j < len(g.runs) && g.runs[j].key <= last; j++ {
					take(&g.runs[j])
				}
			}
		}
	}
	for a := c.from; a < c.to; a++ {
		me := &g.list[a]
		e := &s.entries[me.i]
		if !e.mobile {
			continue // structures are not pushed
		}
		near = near[:0]
		for _, sp := range spans {
			for b := sp.from; b < sp.to; b++ {
				o := &g.list[b]
				delta := me.pos.Sub(o.pos)
				rise := delta.Dot(me.up)
				touch := float64((me.r+o.r)*(1+TouchMargin)) + gridSlack
				if delta.LenSq()-float64(rise*rise) >= float64(touch*touch) || a == b {
					continue
				}
				if f := &s.entries[o.i]; abs32(e.cx-f.cx) <= 1 && abs32(e.cy-f.cy) <= 1 && abs32(e.cz-f.cz) <= 1 {
					near = append(near, o.i)
				}
			}
		}
		if len(near) > 1 {
			slices.Sort(near)
		}
		for _, j := range near {
			s.interact(int(me.i), int(j))
		}
	}
}

func abs32(v int32) int32 { return max(v, -v) }
