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
// MN-3: 3 and 4 players get a fair group by the same rule (fairGroup). Before
// that, each start after the first was simply the farthest cell from the
// others, so one player could start on a full cluster and another with no
// metal in reach. A pair is the group of two, and its result is unchanged.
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
	spawnMaxFair         = 4                                 // up to this many players get the fairest group there is, more a fair one (spawncrowd.go)
	spawnGroupSamples    = 256                               // samples for 3 or 4 players: a fair group is rarer than a fair pair
	spawnMaxDiff         = 0.75                              // 3 or 4 players: a group this close in score is fair, so the starts needn't move closer together
	spawnSpread          = 0.7                               // 3 or 4 players: first minimum angle, as a fraction of the best possible spacing (0.7, like two players next to clusters)
	spawnNarrow          = 0.9                               // ... and each next try is this fraction of the last
)

// startCells picks one inland land cell per player (it and all its
// neighbors walkable: no water or cliff (T2); not a metal spot). For 2 to
// spawnMaxFair players it picks a fair group (see above). For other counts, or
// if there is no such group, it keeps the greedy rule: a random first start,
// then each next one the candidate farthest from those already chosen (ties to
// the lower index). With more players, those of a team (teams, nil = none)
// start close together.
func startCells(rng *rand.Rand, pl *planet.Planet, players int, teams []uint8) []int32 {
	return startsFrom(rng, pl, openCells(pl), players, teams)
}

// startsFrom is startCells for starts that have to be among cand.
func startsFrom(rng *rand.Rand, pl *planet.Planet, cand []int32, players int, teams []uint8) []int32 {
	if len(cand) == 0 || players <= 0 {
		return nil
	}
	places := landings(pl, cand)
	if len(places) >= players || players > spawnMaxFair { // PD-5: as designed; who gets which is still a draw
		if len(places) < players {
			places = crowdStarts(rng, pl, cand, places, players)
		}
		rng.Shuffle(len(places), func(i, j int) { places[i], places[j] = places[j], places[i] })
		if len(places) >= players {
			places = places[:players]
			if players > spawnMaxFair {
				alliesTogether(pl, places, teams)
			}
			return places
		}
	}
	if players >= 2 && players <= spawnMaxFair {
		nearSamples, samples := spawnNearSamples, spawnSamples
		if players > 2 {
			nearSamples, samples = spawnGroupSamples, spawnGroupSamples
		}
		if near := nearClusters(pl, cand); len(near) >= players {
			if group, ok := fairGroup(rng, pl, near, players, nearSamples, clusterAngles(pl, players), false); ok {
				return group
			}
		}
		if group, ok := fairGroup(rng, pl, cand, players, samples, openAngles(pl, players), true); ok {
			return group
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

// clusterAngles returns the minimum angles between starts to try, widest
// first, for starts next to metal clusters. Two players have the one angle
// they always had. For more, the best possible spacing is smaller (120° for 3,
// 109° for 4) and there are few clusters to stand next to, so the search
// starts at spawnSpread of it and narrows in steps of spawnNarrow. It stops
// where the areas within spawnClose of two starts would overlap.
func clusterAngles(pl *planet.Planet, players int) []float64 {
	if players == 2 {
		return []float64{spawnClusterMinAngle}
	}
	var out []float64
	floor := 2 * spawnClose / pl.Radius
	for a := float64(spawnSpread * idealAngle(players)); a > floor; a = float64(a * spawnNarrow) {
		out = append(out, a)
	}
	return append(out, floor)
}

// openAngles is clusterAngles for starts anywhere inland (the fallback).
func openAngles(pl *planet.Planet, players int) []float64 {
	if players == 2 {
		return []float64{spawnMinAngle}
	}
	return clusterAngles(pl, players)
}

// idealAngle is the largest angle that players points on a sphere can all
// keep from each other: a triangle around the equator for 3, a regular
// tetrahedron for 4, an octahedron for 5 and 6, and what is known for 7 and 8.
func idealAngle(players int) float64 {
	switch players {
	case 3:
		return 2 * math.Pi / 3
	case 4:
		return mathx.Acos(-1.0 / 3)
	case 5, 6:
		return math.Pi / 2
	case 7:
		return 1.35908
	}
	return 1.30653
}

// fairGroup samples up to samples distinct candidates and returns the fairest
// group of players starts, preferring groups on the same landmass (and only
// those unless split), in random order. It tries the minimum angles in order
// and takes the first whose fairest group scores within spawnMaxDiff, or else
// the fairest group of the last one. ok is false if no sampled group
// qualifies.
func fairGroup(rng *rand.Rand, pl *planet.Planet, cand []int32, players, samples int, angles []float64, split bool) ([]int32, bool) {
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
	var best []int
	for pass := 0; pass < 2 && best == nil && (pass == 0 || split); pass++ {
		for _, minAngle := range angles {
			g, diff := groupSearch(pl, comp, sample, score, players, minAngle, pass == 0)
			if g == nil {
				continue
			}
			best = g // a narrower angle only adds groups, so this is at least as fair as the last
			if diff <= spawnMaxDiff {
				break
			}
		}
	}
	if best == nil {
		return nil, false
	}
	out := make([]int32, players)
	for i, k := range best {
		out[i] = sample[k]
	}
	for i := players - 1; i > 0; i-- { // who gets which start
		j := i - rng.IntN(i+1)
		out[i], out[j] = out[j], out[i]
	}
	return out, true
}

// groupSearch returns the indexes in sample of the fairest group of players
// starts, all at least minAngle apart (smallest gap between the best and the
// worst score, then the richest worst start, then the closest two farthest
// apart), and its score gap; nil if there is none. With sameLand, all starts
// must be on the same landmass, so land armies can reach each other (the AI
// only builds land units; on seed 191, without this check, the commanders
// landed on different continents and no shot was ever fired).
func groupSearch(pl *planet.Planet, comp, sample []int32, score []float64, players int, minAngle float64, sameLand bool) ([]int, float64) {
	n := len(sample)
	angle := make([]float64, n*n) // for i < j; -1 = the two can't be in one group
	for i := range sample {
		for j := i + 1; j < n; j++ {
			ang := pl.Cells[sample[i]].AngleTo(pl.Cells[sample[j]])
			if ang < minAngle || sameLand && comp[sample[i]] != comp[sample[j]] {
				ang = -1
			}
			angle[i*n+j] = ang
		}
	}
	var best []int
	var bDiff, bMin, bAng float64
	group := make([]int, 0, players)
	var extend func(from int, lo, hi, closest float64)
	extend = func(from int, lo, hi, closest float64) {
		if len(group) == players {
			diff := hi - lo
			if best == nil || diff < bDiff ||
				diff == bDiff && (lo > bMin || lo == bMin && closest > bAng) {
				best, bDiff, bMin, bAng = append(best[:0], group...), diff, lo, closest
			}
			return
		}
	next:
		for k := from; k < n; k++ {
			lo, hi, closest := min(lo, score[k]), max(hi, score[k]), closest
			if best != nil && hi-lo > bDiff {
				continue // already worse than the best group
			}
			for _, g := range group {
				ang := angle[g*n+k]
				if ang < 0 {
					continue next
				}
				closest = min(closest, ang)
			}
			group = append(group, k)
			extend(k+1, lo, hi, closest)
			group = group[:len(group)-1]
		}
	}
	extend(0, math.Inf(1), math.Inf(-1), math.Inf(1))
	return best, bDiff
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
