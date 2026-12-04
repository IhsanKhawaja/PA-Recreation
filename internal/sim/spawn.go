package sim

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Spawn selection (fairness). The old rule picked player 1's start at random
// and gave player 2 the inland cell farthest from it. A random inland cell
// is usually on a big continent, but the farthest one is often a small
// island or a coastal strip: over seeds 1–32 player 2's start averaged ~40%
// water nearby against ~23% for player 1, with fewer reachable metal spots,
// and player 1 won 20 of 31 finished AI-vs-AI games.
//
// Now every start is scored the same way, and for two players the pair is
// chosen as a whole: among spawnSamples random inland candidates, the pair at
// least spawnMinAngle apart whose scores are closest, then the richest such
// pair, then the farthest apart; pairs on the same landmass first. Which player gets which start of the pair is
// a coin flip from the world RNG.
//
// M3: metal comes in clusters, so a random start can be far from all of it.
// The search runs first over the rings around the clusters (nearClusters),
// same landmass only, with spawnNearSamples and spawnClusterMinAngle; only if
// that finds no pair does it fall back to the rule above over all inland cells.
const (
	spawnSamples         = 64
	spawnNearSamples     = 128                               // samples from the cluster rings (M3): fewer good pairs there, so look harder
	spawnMinAngle        = 0.8 * math.Pi                     // 144°: starts stay roughly antipodal
	spawnClusterMinAngle = 0.7 * math.Pi                     // 126° for starts next to clusters: with 4–8 clusters few pairs reach 144°, and those few are often lopsided
	spawnClose           = 150.0                             // metal spots this close (on the same landmass) count double (the opening's reach)
	spawnNear            = 300.0                             // ... this close count fully
	spawnFar             = 500.0                             // ... and half from here down to spawnNear
	spawnLandW           = 2.0                               // weight of the land fraction within spawnNear (0..1)
	spawnRingIn          = planet.ClusterRadius + 20         // starts near a cluster are at least this far from its center (M3)
	spawnRingOut         = spawnClose - planet.ClusterRadius // ... and at most this far, so all its spots are within spawnClose
)

// startCells picks one inland land cell per player (it and all its
// neighbors walkable: no water or cliff (T2); not a metal spot). For two players it picks a fair pair (see above). For other
// counts it keeps the greedy rule: a random first start, then each next one
// the candidate farthest from those already chosen (ties to the lower index).
func startCells(rng *rand.Rand, pl *planet.Planet, players int) []int32 {
	var cand []int32
	for i := range pl.Cells {
		if !pl.Walkable(int32(i)) || slices.Contains(pl.MetalSpots, int32(i)) {
			continue
		}
		inland := true
		for _, n := range pl.Neighbors[i] {
			if !pl.Walkable(n) { // T2: not next to water or a cliff
				inland = false
				break
			}
		}
		if inland {
			cand = append(cand, int32(i))
		}
	}
	if len(cand) == 0 || players <= 0 {
		return nil
	}
	if players == 2 {
		if near := nearClusters(pl, cand); len(near) >= 2 {
			if pair, ok := fairPair(rng, pl, near, spawnNearSamples, spawnClusterMinAngle, false); ok {
				return pair
			}
		}
		if pair, ok := fairPair(rng, pl, cand, spawnSamples, spawnMinAngle, true); ok {
			return pair
		}
	}
	chosen := []int32{cand[rng.IntN(len(cand))]}
	for len(chosen) < players {
		best, bestDist := int32(-1), -1.0
		for _, c := range cand {
			d := math.Inf(1)
			for _, q := range chosen {
				d = min(d, pl.Cells[c].AngleTo(pl.Cells[q]))
			}
			if d > bestDist {
				best, bestDist = c, d
			}
		}
		chosen = append(chosen, best)
	}
	return chosen
}

// nearClusters returns the candidates in the ring spawnRingIn..spawnRingOut
// from a metal cluster's center, on the cluster's landmass (M3): just outside
// the clump, so the whole cluster is within spawnClose (the commander builds
// its first extractors without a long walk) and it doesn't stand on the spots. Ascending, like cand.
func nearClusters(pl *planet.Planet, cand []int32) []int32 {
	if len(pl.MetalClusters) == 0 {
		return nil
	}
	comp := landComponents(pl)
	cosIn, cosOut := mathx.Cos(spawnRingIn/pl.Radius), mathx.Cos(spawnRingOut/pl.Radius)
	var out []int32
	for _, c := range cand {
		for _, mc := range pl.MetalClusters {
			d := pl.Cells[c].Dot(pl.Cells[mc.Center])
			if comp[c] == comp[mc.Center] && d <= cosIn && d >= cosOut {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// fairPair samples up to samples distinct candidates and returns the fairest
// pair at least minAngle apart, preferring pairs on the same landmass (and
// only those unless split), in random order. ok is false if no sampled pair
// qualifies.
func fairPair(rng *rand.Rand, pl *planet.Planet, cand []int32, samples int, minAngle float64, split bool) ([]int32, bool) {
	n := min(samples, len(cand))
	pool := slices.Clone(cand)
	for i := 0; i < n; i++ { // partial Fisher–Yates: pool[:n] is the sample
		j := i + rng.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	sample := pool[:n]
	slices.Sort(sample) // scoring order doesn't depend on draw order
	comp := landComponents(pl)
	score := make([]float64, n)
	for i, c := range sample {
		score[i] = startScore(pl, comp, c)
	}
	bi, bj := -1, -1
	for pass := 0; pass < 2 && bi < 0 && (pass == 0 || split); pass++ {
		bi, bj = pairSearch(pl, comp, sample, score, minAngle, pass == 0)
	}
	if bi < 0 {
		return nil, false
	}
	a, b := sample[bi], sample[bj]
	if rng.IntN(2) == 1 {
		a, b = b, a
	}
	return []int32{a, b}, true
}

// pairSearch returns the indexes in sample of the fairest pair at least
// minAngle apart (closest scores, then richest, then farthest apart),
// or -1, -1. With sameLand, both starts must be on the same landmass, so land
// armies can reach each other (the AI only builds land units; on seed 191,
// without this check, the commanders landed on different continents and no
// shot was ever fired).
func pairSearch(pl *planet.Planet, comp, sample []int32, score []float64, minAngle float64, sameLand bool) (int, int) {
	bi, bj := -1, -1
	var bDiff, bMin, bAng float64
	for i := range sample {
		for j := i + 1; j < len(sample); j++ {
			if sameLand && comp[sample[i]] != comp[sample[j]] {
				continue
			}
			ang := pl.Cells[sample[i]].AngleTo(pl.Cells[sample[j]])
			if ang < minAngle {
				continue
			}
			diff := math.Abs(score[i] - score[j])
			lo := min(score[i], score[j])
			better := bi < 0 || diff < bDiff ||
				diff == bDiff && (lo > bMin || lo == bMin && ang > bAng)
			if better {
				bi, bj, bDiff, bMin, bAng = i, j, diff, lo, ang
			}
		}
	}
	return bi, bj
}

// startScore rates a start cell: metal spots on the same landmass (double
// weight within spawnClose, full within spawnNear, half out to spawnFar) plus spawnLandW times the
// land fraction within spawnNear.
func startScore(pl *planet.Planet, comp []int32, c int32) float64 {
	dir := pl.Cells[c]
	s := 0.0
	for _, m := range pl.MetalSpots {
		if comp[m] != comp[c] {
			continue
		}
		switch d := float64(pl.Cells[m].AngleTo(dir) * pl.Radius); {
		case d <= spawnClose:
			s += 2
		case d <= spawnNear:
			s++
		case d <= spawnFar:
			s += 0.5
		}
	}
	cosNear := mathx.Cos(spawnNear / pl.Radius)
	n, land := 0, 0
	for i, d := range pl.Cells {
		if d.Dot(dir) >= cosNear {
			n++
			if !pl.Water[i] {
				land++
			}
		}
	}
	return s + spawnLandW*float64(land)/float64(max(n, 1))
}

// landComponents labels each land cell with its landmass (see planet.LandComponents).
func landComponents(pl *planet.Planet) []int32 { return pl.LandComponents() }
