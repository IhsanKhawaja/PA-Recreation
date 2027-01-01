package planet

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A planet of equal parts (planetspec.Parts). The turns that take one part to another also
// take every cell to a cell, so "equal" is meant to the last bit: whatever is worked out for
// a cell is worked out once, for the first of the cells that are each other's images, and
// copied to the others. Without parts nothing here runs and every planet is as it was.

// parts says which cells are each other's images.
type parts struct {
	turns []planetspec.Turn
	to    [][]int32 // by turn: where each cell goes
	first []int32   // the lowest of a cell's images, itself included
}

// newParts is nil for a planet that isn't to have any.
func newParts(n int, ico *Icosphere) *parts {
	turns := planetspec.Turns(n)
	if len(turns) < 2 {
		return nil
	}
	p := &parts{turns: turns, first: make([]int32, len(ico.Verts))}
	loc := geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles)
	for i := range p.first {
		p.first[i] = int32(i)
	}
	for _, t := range turns {
		to, near := make([]int32, len(ico.Verts)), int32(0)
		for i, c := range ico.Verts {
			near = loc.NearestFrom(t.Of(c), near)
			to[i] = near
			p.first[i] = min(p.first[i], near)
		}
		p.to = append(p.to, to)
	}
	return p
}

// images are c and the cells like it in the other parts, each once.
func (p *parts) images(c int32) []int32 {
	if p == nil {
		return []int32{c}
	}
	out := make([]int32, 0, len(p.to))
	for _, to := range p.to {
		if !slices.Contains(out, to[c]) {
			out = append(out, to[c])
		}
	}
	return out
}

// all is cells with the images of each, in order and each once.
func (p *parts) all(cells []int32) []int32 {
	if p == nil {
		return cells
	}
	var out []int32
	for _, c := range cells {
		for _, to := range p.to {
			out = append(out, to[c])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// even gives the images of each cell the value of the first.
func (p *parts) even(v []float64) {
	if p == nil {
		return
	}
	for i, f := range p.first {
		v[i] = v[f]
	}
}

// field is f at cell i, whose direction is d: with parts, the mean over the images, which
// makes it the same for all of them without a seam between the parts.
func (p *parts) field(d mathx.Vec3, f func(mathx.Vec3) float64) float64 {
	if p == nil {
		return f(d)
	}
	sum := 0.0
	for _, t := range p.turns {
		sum += f(t.Of(d))
	}
	return sum / float64(len(p.turns))
}

// Parts is how many equal parts pl was made of, 1 if it wasn't.
func (pl *Planet) Parts() int {
	if pl.parts == nil {
		return 1
	}
	return len(pl.parts.turns)
}

// Images are the cells that are like c in every part, c first. Fewer than Parts where parts meet.
func (pl *Planet) Images(c int32) []int32 { return pl.parts.images(c) }

// shapeDepth moves the ground under the water away from its surface, or toward it: twice as
// deep with depth at 1, half with -1.
func (pl *Planet) shapeDepth(depth float64) {
	k := 1 + depth
	if depth < 0 {
		k = 1 / (1 - depth)
	}
	for i, h := range pl.Heights {
		if pl.Water[i] {
			pl.Heights[i] = pl.SeaLevel - float64((pl.SeaLevel-h)*k)
		}
	}
}

// placeEven is placeMetal for a planet of equal parts: every cluster has its images, so the
// number of spots is the closest to n that the parts can share.
func placeEven(rng *rand.Rand, pl *Planet, n, size int) ([]int32, []MetalCluster) {
	if n <= 0 {
		return nil, nil
	}
	sub := rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64())) // as many draws as placeMetal
	share := pl.Parts()
	size = min(max(size, 1), max(1, n/share))
	k := max(1, int(math.Round(float64(n)/float64(size*share)))) // clusters for each part
	size = max(1, int(math.Round(float64(n)/float64(k*share))))
	comp := pl.LandComponents()
	big := largestComponent(comp)
	var land []int32
	for i := range pl.Cells {
		if pl.Walkable(int32(i)) {
			land = append(land, int32(i))
		}
	}
	if len(land) == 0 {
		return nil, nil
	}
	sub.Shuffle(len(land), func(i, j int) { land[i], land[j] = land[j], land[i] })
	slices.SortStableFunc(land, func(a, b int32) int { // the largest landmass comes first
		ka, kb := 1, 1
		if comp[a] == big {
			ka = 0
		}
		if comp[b] == big {
			kb = 0
		}
		return ka - kb
	})
	landFrac := float64(len(land)) / float64(len(pl.Cells))
	apart := float64(math.Sqrt(4*math.Pi*landFrac/float64(k*share)) * 0.7)
	floor := (2*ClusterRadius + clusterSpotGap) / pl.Radius
	var centers []int32
	var groups [][]int32
	for apart = max(apart, floor); ; apart = max(float64(apart*0.8), floor) {
		near := mathx.Cos(apart)
		for _, c := range land {
			if len(centers) >= k*share {
				break
			}
			if !pl.clear(c, centers, near) {
				continue
			}
			if g := clusterAt(sub, pl, c, size); g != nil {
				centers, groups = pl.addEven(c, g, centers, groups)
			}
		}
		if len(centers) >= k*share || apart <= floor {
			break
		}
	}
	return grouped(centers, groups)
}

// clear reports whether c and its images are as many as there are parts, and farther from each
// other and from centers than near, the cosine of an angle.
func (pl *Planet) clear(c int32, centers []int32, near float64) bool {
	for _, q := range centers {
		if pl.Cells[c].Dot(pl.Cells[q]) > near {
			return false
		}
	}
	img := pl.Images(c)
	for _, q := range img[1:] {
		if pl.Cells[c].Dot(pl.Cells[q]) > near {
			return false
		}
	}
	return len(img) == pl.Parts()
}

// addEven puts the group g around c, and the same in every other part, behind groups.
func (pl *Planet) addEven(c int32, g []int32, centers []int32, groups [][]int32) ([]int32, [][]int32) {
	if pl.parts == nil {
		return append(centers, c), append(groups, g)
	}
	for _, to := range pl.parts.to {
		there := make([]int32, len(g))
		for i, s := range g {
			there[i] = to[s]
		}
		centers, groups = append(centers, to[c]), append(groups, there)
	}
	return centers, groups
}
