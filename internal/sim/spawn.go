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
//
// More players, and allies, get theirs from teamStarts (spawnteams.go).
const (
	spawnSamples         = 64
	spawnNearSamples     = 128                               // samples from the cluster rings (M3): fewer good pairs there, so look harder
	spawnMinAngle        = 0.8 * math.Pi                     // 144°: starts stay roughly antipodal
	spawnClusterMinAngle = 0.7 * math.Pi                     // 126° for starts next to clusters: with the 4–8 clusters of a two-player map few pairs reach 144°, and those few are often lopsided
	spawnClose           = 150.0                             // metal spots this close (on the same landmass) count double (the opening's reach)
	spawnNear            = 300.0                             // ... this close count fully
	spawnFar             = 500.0                             // ... and half from here down to spawnNear
	spawnLandW           = 2.0                               // weight of the land fraction within spawnNear (0..1)
	spawnRingIn          = planet.ClusterRadius + 20         // starts near a cluster are at least this far from its center (M3)
	spawnRingOut         = spawnClose - planet.ClusterRadius // ... and at most this far, so all its spots are within spawnClose
	spawnMaxFair         = 4                                 // a planet has the metal it was made with for up to this many players, more get some added (designed.go)
	spawnMaxDiff         = 0.75                              // more players: a group this close in score is fair
)

// startCells picks one inland land cell per player (it and all its
// neighbors walkable: no water or cliff (T2); not a metal spot): a fair pair for
// two enemies (see above), and for more, or for allies (teams, nil = none), a group with
// the enemies far apart and each team together (spawnteams.go). If there is no such group, it keeps the greedy rule: a random first start,
// then each next one the candidate farthest from those already chosen (ties to
// the lower index).
func startCells(rng *rand.Rand, pl *planet.Planet, players int, teams []uint8) []int32 {
	return startsFrom(rng, pl, openCells(pl), players, teams)
}

// startsFrom is startCells for starts that have to be among cand.
func startsFrom(rng *rand.Rand, pl *planet.Planet, cand []int32, players int, teams []uint8) []int32 {
	if len(cand) == 0 || players <= 0 {
		return nil
	}
	places := landings(pl, cand)
	if a := asPlaced(pl, places, players, teams); a != nil { // PD-5: as designed
		out, _ := a.search(rng)
		return out
	}
	if group := evenStarts(rng, pl, cand, players, teams); group != nil { // spawneven.go
		return group
	}
	switch {
	case players > 2 || haveAllies(teams, players):
		if players <= spawnMaxFair {
			places = nil // too few, and not needed
		}
		if group := teamStarts(rng, pl, cand, places, players, teams); group != nil {
			return group
		}
	case players == 2:
		if near := nearClusters(pl, cand); len(near) >= players {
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

// openCells are the cells where somebody can start, ascending.
func openCells(pl *planet.Planet) (out []int32) {
	for i := range pl.Cells {
		if groundFor(pl, int32(i)) {
			out = append(out, int32(i))
		}
	}
	return out
}

// landings are the starts that a planet's designer chose, each moved to the
// closest candidate, without those that nobody can stand near.
func landings(pl *planet.Planet, cand []int32) []int32 {
	var out []int32
	near := mathx.Cos(landingMove / pl.Radius)
	for _, c := range pl.Landings {
		best, most := int32(-1), near
		for _, q := range cand {
			if dot := pl.Cells[q].Dot(pl.Cells[c]); dot > most {
				best, most = q, dot
			}
		}
		if best >= 0 && !slices.Contains(out, best) {
			out = append(out, best)
		}
	}
	return out
}

// landingMove is how far a designed start can be from where it is used.
const landingMove = 60.0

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

// fairPair samples up to samples distinct candidates and returns the fairest two of them
// that are at least minAngle apart (smallest difference in score, then the richest poorer
// one, then the farthest apart), in random order: on one landmass, so land armies can reach
// each other (the AI only builds land units; on seed 191, without this check, the commanders
// landed on different continents and no shot was ever fired), or if there is no such pair
// and split is set, on any. ok is false if no two will do.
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
	search := func(sameLand bool) (best []int32) {
		var bDiff, bMin, bAng float64
		for i, a := range sample {
			for j := i + 1; j < n; j++ {
				b := sample[j]
				ang := pl.Cells[a].AngleTo(pl.Cells[b])
				if ang < minAngle || sameLand && comp[a] != comp[b] {
					continue
				}
				lo := min(score[i], score[j])
				diff := max(score[i], score[j]) - lo
				if best == nil || diff < bDiff ||
					diff == bDiff && (lo > bMin || lo == bMin && ang > bAng) {
					best, bDiff, bMin, bAng = []int32{a, b}, diff, lo, ang
				}
			}
		}
		return best
	}
	out := search(true)
	if out == nil && split {
		out = search(false)
	}
	if out == nil {
		return nil, false
	}
	if rng.IntN(2) == 1 { // who gets which start
		out[0], out[1] = out[1], out[0]
	}
	return out, true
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
