package planet

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Terrain depth (T2): plateaus, ravines and the cliffs between them.
//
// On top of the smooth noise heights, land cells get a terrace level: +1 on a
// plateau, -1 in a ravine, 0 elsewhere (a ravine through a plateau is a
// canyon at level 0). Each level is cliffStep higher than the one below.
// Where a land cell stands more than half a step above a land neighbor of a
// lower level, it is a cliff cell: the rim of the step. Cliff cells are
// impassable for land units (nav's land layer); naval, air and orbital
// ignore them. The rim band is watertight: any walk from a higher level to a
// lower one passes a cell with a lower neighbor.
//
// Ramps: cliffs get a ramp at least every rampSpacing (seeded order), so
// detours stay short. Then every walkable region still cut off is joined to the largest
// walkable region of its landmass through the fewest cliff cells (a 0-1
// breadth-first search), and those cells (plus their cliff neighbors, for
// width) become a smoothed ramp. So cliffs never seal off land that water
// doesn't.
//
// Randomness: the feature noise is seeded from a hash of the base noise
// tables (themselves from the seed), so it takes no draws from the caller's
// RNG and later draws don't shift.

const (
	plateauFrac  = 0.20  // fraction of land cells raised to a plateau (before cleanup)
	ravineFrac   = 0.06  // fraction of land cells lowered into ravines (near zero of a ridged noise)
	cliffStep    = 0.028 // terrace step as a fraction of Radius (14 units on the 500 home planet)
	plateauScale = 2.0   // plateau noise frequency on the unit sphere
	ravineScale  = 1.5   // ravine noise frequency
	maskSmooth   = 2     // majority passes that straighten ragged feature edges
	minBlobFrac  = 1e-3  // features smaller than this fraction of all cells are dropped
	rampSmooth   = 4     // relaxation passes over ramp heights
	rampSpacing  = 100.0 // world units between spaced ramps along cliffs
)

// featureSeed hashes the base noise (FNV-1a over the permutation tables and
// the offset) into a seed for the terrain features.
func featureSeed(a, b *Noise, off mathx.Vec3) uint64 {
	h := uint64(14695981039346656037)
	mix := func(x byte) { h = (h ^ uint64(x)) * 1099511628211 }
	for _, p := range a.perm[:256] {
		mix(p)
	}
	for _, p := range b.perm[:256] {
		mix(p)
	}
	for _, f := range []float64{off.X, off.Y, off.Z} {
		bits := math.Float64bits(f)
		for range 8 {
			mix(byte(bits))
			bits >>= 8
		}
	}
	return h
}

// addCliffs terraces the land heights, marks pl.Cliff and carves ramps.
// Water and the sea level are already set; land stays above sea level.
func addCliffs(pl *Planet, seed uint64, shape Shape) {
	n := len(pl.Cells)
	pl.Cliff = make([]bool, n)
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	plat, rav := NewNoise(rng), NewNoise(rng)
	off := mathx.V3(float64(rng.Float64()*100), float64(rng.Float64()*100), float64(rng.Float64()*100))

	var land []int32
	for i, w := range pl.Water {
		if !w {
			land = append(land, int32(i))
		}
	}
	if len(land) == 0 {
		return
	}
	pv := make([]float64, n)
	rv := make([]float64, n)
	ps, rs := float64(plateauScale*shape.scale()), float64(ravineScale*shape.scale())
	at := func(n *Noise, k float64) func(mathx.Vec3) float64 {
		return func(d mathx.Vec3) float64 {
			if pl.Kind == protocol.KindMetal {
				d = deck(d, pl.Radius)
			}
			q := d.Add(off)
			return n.FBM(float64(q.X*k), float64(q.Y*k), float64(q.Z*k), 2, 2.0, 0.5)
		}
	}
	platAt, ravAt := at(plat, ps), at(rav, rs)
	for _, c := range land {
		if pl.parts == nil || pl.parts.first[c] == c {
			pv[c], rv[c] = pl.parts.field(pl.Cells[c], platAt), math.Abs(pl.parts.field(pl.Cells[c], ravAt))
		}
	}
	pl.parts.even(pv)
	pl.parts.even(rv)
	pThresh := quantile(land, pv, 1-float64(plateauFrac*(1+shape.Plateaus)))
	rThresh := quantile(land, rv, float64(ravineFrac*(1+shape.Ravines)))
	plateau, ravine := make([]bool, n), make([]bool, n)
	for _, c := range land {
		plateau[c], ravine[c] = pv[c] > pThresh, rv[c] < rThresh
	}
	minBlob := max(4, int(float64(minBlobFrac*float64(n))))
	cleanMask(pl, plateau, minBlob)
	cleanMask(pl, ravine, minBlob)

	step := float64(pl.Radius * cliffStep)
	level := make([]int8, n)
	minLand := pl.SeaLevel + float64(0.05*step)
	for _, c := range land {
		if plateau[c] {
			level[c]++
		}
		if ravine[c] {
			level[c]--
		}
		pl.Heights[c] = max(pl.Heights[c]+float64(float64(level[c])*step), minLand)
	}

	half := float64(0.5 * step)
	for _, c := range land {
		for _, nb := range pl.Neighbors[c] {
			if !pl.Water[nb] && level[c] > level[nb] && pl.Heights[c]-pl.Heights[nb] > half {
				pl.Cliff[c] = true
				break
			}
		}
	}
	carveRamps(pl, rng, minLand)
}

// cleanMask straightens a feature mask over land: maskSmooth majority passes
// (a land cell is in when more than half its land neighbors are, ties keep
// it), then connected blobs under minBlob cells are dropped.
func cleanMask(pl *Planet, mask []bool, minBlob int) {
	next := make([]bool, len(mask))
	for range maskSmooth {
		for i := range mask {
			if pl.Water[i] {
				continue
			}
			in, k := 0, 0
			for _, nb := range pl.Neighbors[i] {
				if !pl.Water[nb] {
					k++
					if mask[nb] {
						in++
					}
				}
			}
			next[i] = 2*in > k || 2*in == k && mask[i]
		}
		copy(mask, next)
	}
	comp := pl.components(func(c int32) bool { return mask[c] })
	var size []int
	for _, c := range comp {
		if c >= 0 {
			for int(c) >= len(size) {
				size = append(size, 0)
			}
			size[c]++
		}
	}
	for i, c := range comp {
		if c >= 0 && size[c] < minBlob {
			mask[i] = false
		}
	}
}

// quantile returns the value below which a fraction q of v over cells lies.
func quantile(cells []int32, v []float64, q float64) float64 {
	s := make([]float64, len(cells))
	for i, c := range cells {
		s[i] = v[c]
	}
	slices.Sort(s)
	k := int(math.Round(float64(q * float64(len(s)-1))))
	return s[min(max(k, 0), len(s)-1)]
}

// carveRamps joins every walkable region to its landmass's largest one (see
// the file comment) and smooths the ramp heights.
func carveRamps(pl *Planet, rng *rand.Rand, minLand float64) {
	n := len(pl.Cells)
	// Spaced ramps: cliff cells in a seeded order, each one farther than
	// rampSpacing from every ramp so far becomes a ramp, so no cliff runs
	// unbroken for long and detours stay short.
	var ramp []int32
	for i, c := range pl.Cliff {
		if c {
			ramp = append(ramp, int32(i))
		}
	}
	rng.Shuffle(len(ramp), func(i, j int) { ramp[i], ramp[j] = ramp[j], ramp[i] })
	cosS := mathx.Cos(rampSpacing / pl.Radius)
	var spaced []int32
	for _, c := range ramp {
		far := true
		for _, r := range spaced {
			if pl.Cells[c].Dot(pl.Cells[r]) > cosS {
				far = false
				break
			}
		}
		if far {
			spaced = append(spaced, pl.Images(c)...) // none of them has been chosen, since all have the same ones around
		}
	}
	ramp = spaced
	for _, c := range ramp {
		pl.Cliff[c] = false
	}

	walk := pl.LandComponents() // walkable regions (cliffs excluded)
	mass := pl.landmasses()     // landmasses (cliffs included)
	// Largest walkable region per landmass (ties to the lower label).
	var size []int
	for _, c := range walk {
		if c >= 0 {
			for int(c) >= len(size) {
				size = append(size, 0)
			}
			size[c]++
		}
	}
	nmass := int32(0)
	for _, m := range mass {
		nmass = max(nmass, m+1)
	}
	main := make([]int32, nmass)
	for i := range main {
		main[i] = -1
	}
	for i, c := range walk {
		if c < 0 {
			continue
		}
		m := mass[i]
		if b := main[m]; b < 0 || size[c] > size[b] || size[c] == size[b] && c < b {
			main[m] = c
		}
	}
	isMain := func(c int32) bool { return walk[c] >= 0 && main[mass[c]] == walk[c] }

	// 0-1 BFS from every main region over land: entering a cliff cell costs 1.
	const unseen = math.MaxInt32
	dist := make([]int32, n)
	parent := make([]int32, n)
	var layers [][]int32
	push := func(c, d, p int32) {
		dist[c], parent[c] = d, p
		for int(d) >= len(layers) {
			layers = append(layers, nil)
		}
		layers[d] = append(layers[d], c)
	}
	for i := range dist {
		dist[i] = unseen
	}
	for i := range pl.Cells {
		if isMain(int32(i)) {
			push(int32(i), 0, -1)
		}
	}
	for d := int32(0); int(d) < len(layers); d++ {
		for k := 0; k < len(layers[d]); k++ {
			c := layers[d][k]
			if dist[c] != d {
				continue // reached cheaper later in an earlier layer
			}
			for _, nb := range pl.Neighbors[c] {
				if pl.Water[nb] {
					continue
				}
				nd := d
				if pl.Cliff[nb] {
					nd++
				}
				if nd < dist[nb] {
					push(nb, nd, c)
				}
			}
		}
	}

	// Per cut-off region: its cheapest cell (ties to the lowest index).
	best := make([]int32, len(size))
	for i := range best {
		best[i] = -1
	}
	for i, c := range walk {
		if c < 0 || isMain(int32(i)) || dist[i] == unseen {
			continue
		}
		if b := best[c]; b < 0 || dist[i] < dist[b] {
			best[c] = int32(i)
		}
	}
	for _, b := range best {
		for c := b; c >= 0; c = parent[c] {
			if pl.Cliff[c] {
				ramp = append(ramp, c)
			}
		}
	}
	ramp = pl.parts.all(ramp)
	// Widen: the cliff neighbors of each ramp cell open too.
	wide := slices.Clone(ramp)
	for _, c := range ramp {
		for _, nb := range pl.Neighbors[c] {
			if pl.Cliff[nb] {
				wide = append(wide, nb)
			}
		}
	}
	slices.Sort(wide)
	wide = slices.Compact(wide)
	for _, c := range wide {
		pl.Cliff[c] = false
	}
	// Smooth the ramp: each pass sets a ramp cell to the mean of its land
	// neighbors (Jacobi, so the order of cells doesn't matter).
	next := make([]float64, len(wide))
	for range rampSmooth {
		for i, c := range wide {
			sum, k := 0.0, 0
			for _, nb := range pl.Neighbors[c] {
				if !pl.Water[nb] {
					sum += pl.Heights[nb]
					k++
				}
			}
			next[i] = max(sum/float64(max(k, 1)), minLand)
		}
		for i, c := range wide {
			pl.Heights[c] = next[i]
		}
	}
	pl.parts.even(pl.Heights)
}

// landmasses labels each land cell (cliffs included) with its connected
// landmass, in order of the lowest cell index; water cells get -1.
func (pl *Planet) landmasses() []int32 {
	return pl.components(func(c int32) bool { return !pl.Water[c] })
}

// Walkable reports whether a land unit may stand on cell c: land, not a cliff.
func (pl *Planet) Walkable(c int32) bool {
	return !pl.Water[c] && (pl.Cliff == nil || !pl.Cliff[c])
}

// LandWalkable returns the per-cell Walkable flags (the nav land layer).
func (pl *Planet) LandWalkable() []bool {
	out := make([]bool, len(pl.Cells))
	for i := range out {
		out[i] = pl.Walkable(int32(i))
	}
	return out
}

// CliffCount returns the number of cliff cells.
func (pl *Planet) CliffCount() int {
	k := 0
	for _, c := range pl.Cliff {
		if c {
			k++
		}
	}
	return k
}
