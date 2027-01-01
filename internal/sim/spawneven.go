package sim

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Starts on a planet of equal parts (planet/symmetry.go). If the players can share the parts
// evenly, or there are more parts than players, they start at each other's images: the same
// ground and the same metal around everybody, to the last cell. Of all such groups it is the
// one with the enemies farthest apart and each team together, as on any other planet
// (spawnteams.go). Where the parts can't be shared, the usual rule goes for the best it finds.
const (
	evenSamples = 48   // places looked at
	evenRichW   = 0.01 // worth of a metal spot near the starts, against a radian
)

// evenStarts picks a start for each of players from cand, or nil if the parts can't be shared
// or nothing good is at the same place in all of them.
func evenStarts(rng *rand.Rand, pl *planet.Planet, cand []int32, players int, teams []uint8) []int32 {
	parts := pl.Parts()
	if parts < 2 || players < 2 || players > parts && players%parts != 0 {
		return nil
	}
	comp := landComponents(pl)
	near := nearClusters(pl, cand)
	for _, from := range [][]int32{withMetal(pl, comp, near, planet.ClusterSizeFor(len(pl.Cells))), withMetal(pl, comp, near, checkNear), near} {
		if got := evenFrom(rng, pl, comp, from, players, teams); got != nil {
			return got
		}
	}
	return nil
}

func evenFrom(rng *rand.Rand, pl *planet.Planet, comp, from []int32, players int, teams []uint8) []int32 {
	parts, least := pl.Parts(), 2*spawnClose/pl.Radius
	tooClose := mathx.Cos(least)
	open := func(c int32) bool { // all on one landmass, and with room between them
		img := pl.Images(c)
		for _, q := range img[1:] {
			if comp[q] != comp[c] || pl.Cells[q].Dot(pl.Cells[c]) > tooClose {
				return false
			}
		}
		return len(img) == parts
	}
	var bases []int32
	for _, i := range rng.Perm(len(from)) {
		if c := from[i]; open(c) {
			if bases = append(bases, c); len(bases) == evenSamples {
				break
			}
		}
	}
	// gap is the smallest angle between c and a place, in any part.
	gap := func(c int32, places []int32) float64 {
		most := -1.0
		for _, q := range places {
			most = max(most, pl.Cells[q].Dot(pl.Cells[c]))
		}
		return mathx.Acos(mathx.Clamp(most, -1, 1))
	}
	var best []int32
	worth := math.Inf(-1)
	try := func(places []int32) {
		a := asPlaced(pl, places, players, teams)
		if a == nil {
			return
		}
		a.least = least
		got, v := a.search(rng)
		if got == nil {
			return
		}
		v += float64(evenRichW * startScore(pl, comp, places[0]))
		if v > worth {
			best, worth = got, v
		}
	}
	for _, c := range bases {
		first := pl.Images(c)
		if players <= parts {
			try(first)
			continue
		}
		// Several in each part: the next ones as far from the others as can be, or, for a
		// team, as close.
		for _, together := range []bool{false, true} {
			if together && !haveAllies(teams, players) {
				break
			}
			places := slices.Clone(first)
			for len(places) < players {
				next, far := int32(-1), 0.0
				for _, q := range bases {
					d := gap(q, places)
					if d < least || comp[q] != comp[c] {
						continue
					}
					if next < 0 || together && d < far || !together && d > far {
						next, far = q, d
					}
				}
				if next < 0 {
					break
				}
				places = append(places, pl.Images(next)...)
			}
			if len(places) == players {
				try(places)
			}
		}
	}
	return best
}
