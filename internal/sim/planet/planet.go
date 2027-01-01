// Package planet generates a body's terrain: an icosphere whose vertices are
// cells, each with a height from seeded noise, a sea level, and metal spots.
// It is pure, deterministic Go (no raylib, no wall clock, no global rand).
package planet

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Params controls terrain generation.
type Params struct {
	Radius        float64 // base radius
	Subdiv        int     // icosphere level (used when Freq is 0)
	Freq          int     // geodesic frequency: 10·Freq²+2 cells; 0 = use Subdiv (T1)
	WaterFraction float64 // fraction of cells below sea level, 0..1
	MetalSpots    int     // desired number of metal spots (on land), in clusters (M3)
	ClusterSize   int     // metal spots per cluster; 0 = from the cell count (ClusterSizeFor)
	MinClusters   int     // at least this many clusters: MetalSpots grows if it doesn't fill them (MN-4)
	Relief        float64 // max height deviation as a fraction of Radius; 0 = default
	Cliffs        bool    // add plateaus, ravines and cliffs (T2, cliffs.go)

	// PD-4: the zero value changes nothing.
	Kind  protocol.PlanetKind
	Shape Shape

	Stamps []planetspec.Stamp // PD-5: placed by hand (stamps.go)

	Parts int     // how many equal parts it has (symmetry.go); 0 = none
	Depth float64 // planetspec.Knobs has what it means
}

// Shape is how a landscape differs from the usual one (planetspec.Knobs has
// what the numbers mean).
type Shape struct {
	Rough, Scale, Plateaus, Ravines, Craters, Clumps float64
}

// Planet is a generated terrain. Index i means cell i in every per-cell slice.
type Planet struct {
	Radius     float64
	SeaLevel   float64      // absolute radius of the water surface
	Cells      []mathx.Vec3 // unit direction per cell
	Heights    []float64    // absolute ground radius per cell
	Water      []bool       // Heights[i] < SeaLevel
	Cliff      []bool       // cliff rim cell (T2, cliffs.go): impassable for land units; never water
	Triangles  []int32
	Neighbors  [][]int32
	MetalSpots []int32 // land cell indices, ascending

	// MetalClusters groups MetalSpots (M3): every spot is in exactly one
	// cluster. Sorted by Center; deterministic from the seed.
	MetalClusters []MetalCluster

	Kind protocol.PlanetKind // what fills Water depends on it (PD-4)

	// PD-5 (stamps.go).
	Ground   []float64         // Heights without the platforms; nil = there are none
	Plates   []Plate           // platforms
	Growth   []protocol.Growth // for the client
	Landings []int32           // where players start, if there are enough of them

	parts *parts // symmetry.go; nil = none

	loc *geo.Locator // spatial queries; built once in Generate
}

const defaultRelief = 0.06

// Generate builds a planet. All randomness comes from rng, so the same
// rng state and params give an identical planet.
func Generate(rng *rand.Rand, p Params) *Planet {
	if p.Relief == 0 {
		p.Relief = defaultRelief
	}
	var ico *Icosphere
	if p.Freq > 0 {
		ico = NewGeodesic(p.Freq)
	} else {
		ico = NewIcosphere(p.Subdiv)
	}
	pl := &Planet{
		Radius:    p.Radius,
		Cells:     ico.Verts,
		Triangles: ico.Triangles,
		Neighbors: ico.Neighbors,
		Heights:   make([]float64, len(ico.Verts)),
		Water:     make([]bool, len(ico.Verts)),
		Kind:      p.Kind,
	}
	if p.Kind.Gas() {
		return pl.gas()
	}

	pl.parts = newParts(p.Parts, ico)

	// Two noise fields: low-frequency continents plus higher-frequency detail,
	// with a random offset so different seeds sample different regions.
	cont, detail := NewNoise(rng), NewNoise(rng)
	off := mathx.V3(float64(rng.Float64()*100), float64(rng.Float64()*100), float64(rng.Float64()*100))
	// The smooth relief leaves room for one terrace step up (T2), so heights
	// stay within ±Relief.
	base := p.Relief
	if p.Cliffs {
		base = max(p.Relief-cliffStep, float64(p.Relief*0.5))
	}
	raw := make([]float64, len(pl.Cells))
	k, fine := p.Shape.scale(), float64(0.25*(1+p.Shape.Rough))
	rawAt := func(d mathx.Vec3) float64 {
		if p.Kind == protocol.KindMetal {
			d = deck(d, p.Radius)
		}
		q := d.Add(off)
		c := cont.FBM(float64(float64(q.X*1.2)*k), float64(float64(q.Y*1.2)*k), float64(float64(q.Z*1.2)*k), 4, 2.0, 0.5)
		f := detail.FBM(float64(float64(q.X*4)*k), float64(float64(q.Y*4)*k), float64(float64(q.Z*4)*k), 4, 2.1, 0.5)
		return float64(c*(1-fine)) + float64(f*fine)
	}
	for i, d := range pl.Cells {
		if pl.parts == nil || pl.parts.first[i] == int32(i) {
			raw[i] = pl.parts.field(d, rawAt)
		}
	}
	pl.parts.even(raw)
	lo, hi := slices.Min(raw), slices.Max(raw)
	span := hi - lo
	if span == 0 {
		span = 1
	}
	for i, v := range raw {
		t := float64((v-lo)/span*2) - 1 // -1..1
		pl.Heights[i] = float64(p.Radius * (1 + float64(t*base)))
	}
	if p.Shape.Craters > 0 {
		addCraters(pl, featureSeed(cont, detail, off)^craterSalt, p.Shape.Craters)
	}

	// Sea level at the WaterFraction percentile, so every seed has land and water.
	sorted := slices.Clone(pl.Heights)
	slices.Sort(sorted)
	sea := int(math.Round(float64(mathx.Clamp(p.WaterFraction, 0, 1) * float64(len(sorted)))))
	switch {
	case sea <= 0:
		pl.SeaLevel = sorted[0] - 1
	case sea >= len(sorted):
		pl.SeaLevel = sorted[len(sorted)-1] + 1
	default:
		pl.SeaLevel = (sorted[sea-1] + sorted[sea]) / 2
	}
	for i, h := range pl.Heights {
		pl.Water[i] = h < pl.SeaLevel
	}

	if p.Depth != 0 {
		pl.shapeDepth(p.Depth)
	}

	if p.Cliffs {
		addCliffs(pl, featureSeed(cont, detail, off), p.Shape)
	}

	size := p.ClusterSize
	if size <= 0 {
		size = pl.ClusterSize()
		if p.Shape.Clumps != 0 { // from every spot by itself to twice as many together
			size = max(1, int(math.Round(float64(float64(size)*(1+p.Shape.Clumps)))))
		}
	}
	spots := p.MetalSpots
	if spots > 0 {
		spots = max(spots, size*p.MinClusters)
	}
	if pl.parts != nil {
		pl.MetalSpots, pl.MetalClusters = placeEven(rng, pl, spots, size)
	} else {
		pl.MetalSpots, pl.MetalClusters = placeMetal(rng, pl, spots, size)
	}
	addStamps(pl, p.Stamps)
	pl.loc = geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	return pl
}

// MetalCluster is a group of nearby metal spots (M3). G12 offers each player a
// spawn zone around one.
type MetalCluster struct {
	Center int32   // land cell in the cluster's middle; not a spot unless the cluster is a fallback single
	Spots  []int32 // indices into Planet.MetalSpots, ascending
}

// Metal cluster shape, in world units (the same on every body size). PA-like:
// a clump reads as one expansion target that a fabricator covers without
// walking, and two extractors (radius 6) never overlap.
const (
	ClusterRadius  = 45.0 // every spot is within this of its cluster's center
	clusterSpotGap = 20.0 // minimum distance between two spots of a cluster
	clusterInner   = 10.0 // spots are at least this far from the center, so the center cell stays free
)

// ClusterSizeFor returns the default metal spots per cluster for a planet with
// the given cell count (M3). Bigger planets get fewer, richer clusters: by
// geodesic frequency f (cells = 10·f²+2), f < 40 → 2, f < 56 → 3 (Small, 45),
// f < 72 → 4 (Medium, 64), else 6 (Large, 80). With 24 spots that is 8, 6 and
// 4 clusters.
func ClusterSizeFor(cells int) int {
	f := math.Sqrt(float64(cells-2) / 10)
	switch {
	case f < 40:
		return 2
	case f < 56:
		return 3
	case f < 72:
		return 4
	default:
		return 6
	}
}

// mostRadius is how large planets were before matches had more than eight players.
const mostRadius = 800

// ClusterSize is the default metal spots per cluster on pl: ClusterSizeFor, but for the
// planets that only many players get. Those have four, as the next smaller ones: what a
// player needs is clusters, and with six in each of a hundred nobody would be short of metal.
func (pl *Planet) ClusterSize() int {
	if pl.Radius > mostRadius {
		return 4
	}
	return ClusterSizeFor(len(pl.Cells))
}

// placeMetal places n metal spots on land in clusters of about size spots
// (round(n/size) clusters, the remainder spread one per cluster). Cluster
// centers are spread apart by great-circle distance; if that spacing can't fit
// every cluster it shrinks down to the no-overlap minimum. Spots that still
// don't fit become single-spot clusters anywhere on land.
//
// It takes exactly two draws from rng and runs on its own stream after that,
// so tuning the layout never shifts later draws from the caller's RNG.
func placeMetal(rng *rand.Rand, pl *Planet, n, size int) ([]int32, []MetalCluster) {
	if n <= 0 {
		return nil, nil
	}
	sub := rand.New(rand.NewPCG(rng.Uint64(), rng.Uint64()))
	size = min(max(size, 1), n)
	k := max(1, int(math.Round(float64(n)/float64(size))))
	sizes := make([]int, k)
	for i := range sizes {
		sizes[i] = n / k
		if i < n%k {
			sizes[i]++
		}
	}

	var land []int32
	for i := range pl.Water {
		if pl.Walkable(int32(i)) {
			land = append(land, int32(i))
		}
	}
	if len(land) == 0 {
		return nil, nil
	}
	sub.Shuffle(len(land), func(i, j int) { land[i], land[j] = land[j], land[i] })

	landFrac := float64(len(land)) / float64(len(pl.Cells))
	// Angular spacing if k centers evenly covered the land area.
	minAngle := float64(math.Sqrt(4*math.Pi*landFrac/float64(k)) * 0.6)
	// Closer than this, two clusters' disks could hold spots under clusterSpotGap apart.
	floor := (2*ClusterRadius + clusterSpotGap) / pl.Radius
	// Anchor pair: the first two clusters sit as far apart as the largest
	// landmass allows, so two players can always start near metal and far
	// from each other (spawn.go). The rest spread out around them.
	var centers []int32
	var groups [][]int32 // spot cells per center
	comp := pl.LandComponents()
	big := largestComponent(comp)
	for _, c := range land {
		if comp[c] != big {
			continue
		}
		if g := clusterAt(sub, pl, c, sizes[0]); g != nil {
			centers, groups = append(centers, c), append(groups, g)
			break
		}
	}
	if len(centers) == 1 && k > 1 {
		a := pl.Cells[centers[0]]
		var same []int32
		for _, c := range land {
			if comp[c] == big {
				same = append(same, c)
			}
		}
		slices.Sort(same)
		slices.SortStableFunc(same, func(x, y int32) int { return cmpFloat(pl.Cells[x].Dot(a), pl.Cells[y].Dot(a)) })
		for _, c := range same {
			if pl.Cells[c].AngleTo(a) < floor {
				break
			}
			if g := clusterAt(sub, pl, c, sizes[1]); g != nil {
				centers, groups = append(centers, c), append(groups, g)
				break
			}
		}
	}
	anchors := len(centers)
	for {
		minAngle = max(minAngle, floor)
		minDot := mathx.Cos(minAngle)
		centers, groups = centers[:anchors], groups[:anchors]
		for _, c := range land {
			if len(centers) == k {
				break
			}
			ok := true
			for _, q := range centers {
				if pl.Cells[c].Dot(pl.Cells[q]) > minDot {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			if spots := clusterAt(sub, pl, c, sizes[len(centers)]); spots != nil {
				centers = append(centers, c)
				groups = append(groups, spots)
			}
		}
		if len(centers) == k || minAngle <= floor {
			break
		}
		minAngle = float64(minAngle * 0.8)
	}

	var cells []int32
	for _, g := range groups {
		cells = append(cells, g...)
	}
	// Fallback (tiny or broken-up land): leftover spots as singles, kept
	// clusterSpotGap from every other spot and outside the other clusters.
	cosGap, cosR := mathx.Cos(clusterSpotGap/pl.Radius), mathx.Cos(ClusterRadius/pl.Radius)
	for _, c := range land {
		if len(cells) >= n {
			break
		}
		ok := true
		for _, q := range cells {
			ok = ok && pl.Cells[c].Dot(pl.Cells[q]) <= cosGap
		}
		for _, q := range centers {
			ok = ok && pl.Cells[c].Dot(pl.Cells[q]) <= cosR
		}
		if ok {
			cells = append(cells, c)
			centers = append(centers, c)
			groups = append(groups, []int32{c})
		}
	}

	return grouped(centers, groups)
}

// clusterAt picks want spot cells around center: land cells connected to it
// over walkable land, between clusterInner and ClusterRadius from it, at least
// clusterSpotGap apart. It tries a random order first (varied shapes) and
// nearest-first second (tightest packing). nil if want spots don't fit.
func clusterAt(rng *rand.Rand, pl *Planet, center int32, want int) []int32 {
	dir := pl.Cells[center]
	cosR := mathx.Cos(ClusterRadius / pl.Radius)
	cosIn := mathx.Cos(clusterInner / pl.Radius)
	cosGap := mathx.Cos(clusterSpotGap / pl.Radius)
	// Land flood fill from the center, bounded by the cluster disk.
	seen := []int32{center}
	var cand []int32
	for i := 0; i < len(seen); i++ {
		c := seen[i]
		if pl.Cells[c].Dot(dir) <= cosIn {
			cand = append(cand, c)
		}
		for _, nb := range pl.Neighbors[c] {
			if pl.Walkable(nb) && pl.Cells[nb].Dot(dir) >= cosR && !slices.Contains(seen, nb) {
				seen = append(seen, nb)
			}
		}
	}
	pick := func(order []int32) []int32 {
		var out []int32
		for _, c := range order {
			ok := true
			for _, q := range out {
				if pl.Cells[c].Dot(pl.Cells[q]) > cosGap {
					ok = false
					break
				}
			}
			if ok {
				out = append(out, c)
				if len(out) == want {
					return out
				}
			}
		}
		return nil
	}
	slices.Sort(cand)
	random := slices.Clone(cand)
	rng.Shuffle(len(random), func(i, j int) { random[i], random[j] = random[j], random[i] })
	if out := pick(random); out != nil {
		return out
	}
	slices.SortStableFunc(cand, func(a, b int32) int { // nearest first; ties keep index order
		return cmpFloat(pl.Cells[b].Dot(dir), pl.Cells[a].Dot(dir))
	})
	return pick(cand)
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// LandComponents labels each walkable land cell (Walkable: land, not a
// cliff) with its connected region, labels in order of the lowest cell index;
// water and cliff cells get -1. Ramps (T2) join every region of a landmass, so
// this matches the landmasses except for the cliff cells themselves, and it
// matches nav's land layer exactly.
func (pl *Planet) LandComponents() []int32 {
	return pl.components(pl.Walkable)
}

// components labels the connected regions of cells where in holds; other cells get -1.
func (pl *Planet) components(in func(int32) bool) []int32 {
	comp := make([]int32, len(pl.Cells))
	for i := range comp {
		comp[i] = -1
	}
	var next int32
	var stack []int32
	for i := range pl.Cells {
		if !in(int32(i)) || comp[i] >= 0 {
			continue
		}
		comp[i] = next
		stack = append(stack[:0], int32(i))
		for len(stack) > 0 {
			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, nb := range pl.Neighbors[c] {
				if in(nb) && comp[nb] < 0 {
					comp[nb] = next
					stack = append(stack, nb)
				}
			}
		}
		next++
	}
	return comp
}

// largestComponent returns the label with the most cells (ties to the lower label), or -1.
func largestComponent(comp []int32) int32 {
	var size []int
	for _, c := range comp {
		if c >= 0 {
			for int(c) >= len(size) {
				size = append(size, 0)
			}
			size[c]++
		}
	}
	best := int32(-1)
	for i, n := range size {
		if best < 0 || n > size[best] {
			best = int32(i)
		}
	}
	return best
}

// SpotCells returns the cell indices of the cluster's metal spots.
func (pl *Planet) SpotCells(c MetalCluster) []int32 {
	out := make([]int32, len(c.Spots))
	for i, s := range c.Spots {
		out[i] = pl.MetalSpots[s]
	}
	return out
}

// MinMetalSpacing returns the smallest angle in radians between any two metal spots.
func (pl *Planet) MinMetalSpacing() float64 {
	best := math.Pi
	for i, a := range pl.MetalSpots {
		for _, b := range pl.MetalSpots[i+1:] {
			best = min(best, pl.Cells[a].AngleTo(pl.Cells[b]))
		}
	}
	return best
}

// WaterCount returns the number of water cells.
func (pl *Planet) WaterCount() int {
	n := 0
	for _, w := range pl.Water {
		if w {
			n++
		}
	}
	return n
}

// Locator returns the planet's spatial index (shared with the client via geo).
func (pl *Planet) Locator() *geo.Locator { return pl.loc }

// CellAt returns the cell nearest to the planet-local direction or position dir.
func (pl *Planet) CellAt(dir mathx.Vec3) int32 { return pl.loc.Nearest(dir) }

// CellAtFrom is CellAt with a hint (e.g. the unit's previous cell): O(1) for small moves.
func (pl *Planet) CellAtFrom(dir mathx.Vec3, hint int32) int32 { return pl.loc.NearestFrom(dir, hint) }

// HeightAt returns the ground radius at dir, interpolated across the containing
// triangle, so units snapped to it move smoothly. Under water this is the seabed.
func (pl *Planet) HeightAt(dir mathx.Vec3) float64 { return pl.loc.Interpolate(dir, pl.Heights) }

// HeightAtFrom is HeightAt with a nearest-cell hint.
func (pl *Planet) HeightAtFrom(dir mathx.Vec3, hint int32) float64 {
	return pl.loc.InterpolateFrom(dir, pl.Heights, hint)
}

// WaterAt reports whether the cell at dir is water. Passability is per cell,
// so this agrees with the nav graph.
func (pl *Planet) WaterAt(dir mathx.Vec3) bool { return pl.Water[pl.loc.Nearest(dir)] }
