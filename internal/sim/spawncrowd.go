package sim

import (
	"cmp"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Starts for more than spawnMaxFair players. They follow spawn.go's rule: next
// to a metal cluster each, on one landmass, as fair as spawnMaxDiff and as far
// apart as that allows. Looking at every group of eight out of 256 places
// would take forever, so the search here takes the first good group it meets
// (crowdSearch) and gives up on a dead end early.
//
// Two things are new for them. Where a designer has made some places to start,
// but not enough, those are taken and the others are picked to go with them.
// And allies start next to each other.
const (
	crowdSamples = 256 // places looked at; a crowdSet has that many bits
	crowdTries   = 400 // steps of the search from one place, before it goes on with the next
)

// crowdDiffs are the score gaps to try, fairest first. All of a row are tried at
// every angle, from the widest, before it is the turn of the next row.
var crowdDiffs = [][]float64{{0.25, 0.5, spawnMaxDiff}, {1}, {1.5}, {2}, {3}, {4}, {6}, {9}, {math.Inf(1)}}

// crowdSet is some of the sampled places.
type crowdSet [crowdSamples / 64]uint64

func (s *crowdSet) add(i int)      { s[i/64] |= 1 << (i % 64) }
func (s *crowdSet) remove(i int)   { s[i/64] &^= 1 << (i % 64) }
func (s *crowdSet) has(i int) bool { return s[i/64]&(1<<(i%64)) != 0 }

func (s *crowdSet) and(o *crowdSet) (both crowdSet) {
	for i := range s {
		both[i] = s[i] & o[i]
	}
	return both
}

func (s *crowdSet) count() (n int) {
	for _, w := range s {
		n += bits.OnesCount64(w)
	}
	return n
}

// crowdStarts picks starts for players from cand, with those in places among
// them. The caller shuffles them. nil if there is no such group.
func crowdStarts(rng *rand.Rand, pl *planet.Planet, cand, places []int32, players int) []int32 {
	comp := landComponents(pl)
	if len(places) > 0 { // the others have to be able to walk there
		cand = slices.DeleteFunc(slices.Clone(cand), func(c int32) bool { return comp[c] != comp[places[0]] })
	}
	near := nearClusters(pl, cand)
	for _, from := range [][]int32{
		withMetal(pl, comp, near, planet.ClusterSizeFor(len(pl.Cells))),
		withMetal(pl, comp, near, checkNear), // where a designer has spread it thin
		cand,
	} {
		if group := crowdGroup(rng, pl, comp, from, places, players); group != nil {
			return group
		}
	}
	return nil
}

// withMetal is those of cand with least metal spots within spawnClose.
func withMetal(pl *planet.Planet, comp, cand []int32, least int) (out []int32) {
	near := mathx.Cos(spawnClose / pl.Radius)
	for _, c := range cand {
		n := 0
		for _, m := range pl.MetalSpots {
			if comp[m] == comp[c] && pl.Cells[m].Dot(pl.Cells[c]) >= near {
				n++
			}
		}
		if n >= least {
			out = append(out, c)
		}
	}
	return out
}

func crowdGroup(rng *rand.Rand, pl *planet.Planet, comp, cand, places []int32, players int) []int32 {
	pool := slices.Clone(cand)
	n := min(crowdSamples, len(pool))
	for i := range n { // partial Fisher–Yates, as in fairGroup
		j := i + rng.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	c := crowd{sample: pool[:n], need: players - len(places), score: make([]float64, n), fits: make([]crowdSet, n)}
	if n < c.need {
		return nil
	}
	c.lo, c.hi = math.Inf(1), math.Inf(-1)
	for _, p := range places {
		s := startScore(pl, comp, p)
		c.lo, c.hi = min(c.lo, s), max(c.hi, s)
	}
	score := make(map[int32]float64, n)
	for _, p := range c.sample {
		score[p] = startScore(pl, comp, p)
	}
	slices.SortFunc(c.sample, func(a, b int32) int { return cmp.Or(cmp.Compare(score[a], score[b]), cmp.Compare(a, b)) })
	for i, p := range c.sample {
		c.score[i] = score[p]
	}
	apart := make([]float64, n*n)
	for i, a := range c.sample {
		for j, b := range c.sample[:i] {
			ang := -1.0
			if comp[a] == comp[b] {
				ang = pl.Cells[a].AngleTo(pl.Cells[b])
			}
			apart[i*n+j], apart[j*n+i] = ang, ang
		}
	}
	free := make([]float64, n) // to the closest of places
	for i, a := range c.sample {
		free[i] = math.Pi
		for _, p := range places {
			free[i] = min(free[i], pl.Cells[a].AngleTo(pl.Cells[p]))
		}
	}
	angles := clusterAngles(pl, players)
	for _, diffs := range crowdDiffs {
		for _, least := range angles {
			clear(c.fits)
			c.all = crowdSet{}
			for i := range n {
				if free[i] < least {
					continue
				}
				c.all.add(i)
				for j := range n {
					if i != j && apart[i*n+j] >= least {
						c.fits[i].add(j)
					}
				}
			}
			for _, d := range diffs {
				if got := c.search(d); got != nil {
					out := slices.Clone(places)
					for _, i := range got {
						out = append(out, c.sample[i])
					}
					return out
				}
			}
		}
	}
	return nil
}

// crowd is one search for a group of starts.
type crowd struct {
	sample []int32
	score  []float64 // ascending
	need   int       // how many to pick
	lo, hi float64   // the scores of the starts that are taken already
	all    crowdSet  // the samples that go with those
	fits   []crowdSet
	tries  int
}

// search returns need samples that go with each other, and whose scores are
// within diff of each other, or no farther apart than those that are taken. It
// begins with the richest places.
func (c *crowd) search(diff float64) []int {
	diff = max(diff, c.hi-c.lo)
	for first := len(c.score) - 1; first >= 0; first-- { // the poorest of the group
		if !c.all.has(first) || c.score[first] < c.hi-diff {
			continue
		}
		most := min(c.score[first], c.lo) + diff
		var in crowdSet
		for i := first + 1; i < len(c.score) && c.score[i] <= most; i++ {
			in.add(i)
		}
		if c.score[first] > most {
			continue
		}
		in = in.and(&c.all)
		c.tries = crowdTries
		if got := c.extend([]int{first}, in.and(&c.fits[first])); got != nil {
			return got
		}
	}
	return nil
}

// extend adds to group from open, the places that go with all of it. It takes
// the one that leaves the most open first, which keeps the group tight and so
// finds one quickly if there are any.
func (c *crowd) extend(group []int, open crowdSet) []int {
	left := c.need - len(group)
	if left == 0 {
		return group
	}
	for open.count() >= left && c.tries > 0 {
		c.tries--
		best, most, rest := -1, left-2, crowdSet{}
		for i := range c.sample {
			if !open.has(i) {
				continue
			}
			with := open.and(&c.fits[i])
			if n := with.count(); n > most {
				best, most, rest = i, n, with
			}
		}
		if best < 0 {
			return nil
		}
		if got := c.extend(append(group, best), rest); got != nil {
			return got
		}
		open.remove(best)
	}
	return nil
}

// alliesTogether changes who starts where so that the players of a team are
// close to each other: it swaps the two whose swap helps most until none does.
func alliesTogether(pl *planet.Planet, starts []int32, teams []uint8) {
	if len(teams) < len(starts) {
		return
	}
	far := func(who []int32) (sum float64) {
		for i, a := range who {
			for j, b := range who[:i] {
				if teams[i] != 0 && teams[i] == teams[j] {
					sum += pl.Cells[a].AngleTo(pl.Cells[b])
				}
			}
		}
		return sum
	}
	const enough = 1e-6 // radians: less is no gain
	for now := far(starts); ; {
		least, a, b := now-enough, -1, -1
		for i := range starts {
			for j := range i {
				starts[i], starts[j] = starts[j], starts[i]
				if d := far(starts); d < least {
					least, a, b = d, i, j
				}
				starts[i], starts[j] = starts[j], starts[i]
			}
		}
		if a < 0 {
			return
		}
		starts[a], starts[b] = starts[b], starts[a]
		now = least
	}
}
