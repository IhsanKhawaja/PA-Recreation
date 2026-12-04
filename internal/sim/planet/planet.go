// Package planet generates a body's terrain: an icosphere whose vertices are
// cells, each with a height from seeded noise, a sea level, and metal spots.
// It is pure, deterministic Go (no raylib, no wall clock, no global rand).
package planet

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Params controls terrain generation.
type Params struct {
	Radius        float64 // base radius
	Subdiv        int     // icosphere level (used when Freq is 0)
	Freq          int     // geodesic frequency: 10·Freq²+2 cells; 0 = use Subdiv (T1)
	WaterFraction float64 // fraction of cells below sea level, 0..1
	MetalSpots    int     // desired number of metal spots (on land)
	Relief        float64 // max height deviation as a fraction of Radius; 0 = default
}

// Planet is a generated terrain. Index i means cell i in every per-cell slice.
type Planet struct {
	Radius     float64
	SeaLevel   float64      // absolute radius of the water surface
	Cells      []mathx.Vec3 // unit direction per cell
	Heights    []float64    // absolute ground radius per cell
	Water      []bool       // Heights[i] < SeaLevel
	Triangles  []int32
	Neighbors  [][]int32
	MetalSpots []int32 // land cell indices, ascending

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
	}

	// Two noise fields: low-frequency continents plus higher-frequency detail,
	// with a random offset so different seeds sample different regions.
	cont, detail := NewNoise(rng), NewNoise(rng)
	off := mathx.V3(float64(rng.Float64()*100), float64(rng.Float64()*100), float64(rng.Float64()*100))
	raw := make([]float64, len(pl.Cells))
	for i, d := range pl.Cells {
		q := d.Add(off)
		c := cont.FBM(float64(q.X*1.2), float64(q.Y*1.2), float64(q.Z*1.2), 4, 2.0, 0.5)
		f := detail.FBM(float64(q.X*4), float64(q.Y*4), float64(q.Z*4), 4, 2.1, 0.5)
		raw[i] = float64(c*0.75) + float64(f*0.25)
	}
	lo, hi := slices.Min(raw), slices.Max(raw)
	span := hi - lo
	if span == 0 {
		span = 1
	}
	for i, v := range raw {
		t := float64((v-lo)/span*2) - 1 // -1..1
		pl.Heights[i] = float64(p.Radius * (1 + float64(t*p.Relief)))
	}

	// Sea level at the WaterFraction percentile, so every seed has land and water.
	sorted := slices.Clone(pl.Heights)
	slices.Sort(sorted)
	k := int(math.Round(float64(mathx.Clamp(p.WaterFraction, 0, 1) * float64(len(sorted)))))
	switch {
	case k <= 0:
		pl.SeaLevel = sorted[0] - 1
	case k >= len(sorted):
		pl.SeaLevel = sorted[len(sorted)-1] + 1
	default:
		pl.SeaLevel = (sorted[k-1] + sorted[k]) / 2
	}
	for i, h := range pl.Heights {
		pl.Water[i] = h < pl.SeaLevel
	}

	pl.MetalSpots = placeMetal(rng, pl, p.MetalSpots)
	pl.loc = geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	return pl
}

// placeMetal picks up to n land cells spread apart by great-circle distance.
// If the spacing is too strict to fit n spots, it shrinks the spacing and retries.
func placeMetal(rng *rand.Rand, pl *Planet, n int) []int32 {
	if n <= 0 {
		return nil
	}
	var land []int32
	for i, w := range pl.Water {
		if !w {
			land = append(land, int32(i))
		}
	}
	rng.Shuffle(len(land), func(i, j int) { land[i], land[j] = land[j], land[i] })

	landFrac := float64(len(land)) / float64(len(pl.Cells))
	// Angular spacing if n spots evenly covered the land area.
	minAngle := float64(math.Sqrt(4*math.Pi*landFrac/float64(n)) * 0.6)
	for ; minAngle > 1e-4; minAngle = float64(minAngle * 0.8) {
		minDot := mathx.Cos(minAngle)
		var picked []int32
		for _, c := range land {
			ok := true
			for _, q := range picked {
				if pl.Cells[c].Dot(pl.Cells[q]) > minDot {
					ok = false
					break
				}
			}
			if ok {
				picked = append(picked, c)
				if len(picked) == n {
					break
				}
			}
		}
		if len(picked) == n || minAngle*0.8 <= 1e-4 {
			slices.Sort(picked)
			return picked
		}
	}
	return nil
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
