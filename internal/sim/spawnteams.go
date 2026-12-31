package sim

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Starts for three players and more, and for allies. As for two (spawn.go), each is next
// to a metal cluster, all are on one landmass and about equally good. What decides among
// those is where the enemies are: the closest two are as far apart as the planet allows,
// and the players of a team start next to each other.
//
// Before, up to four players were spread out as if nobody had a team, so an ally was often
// on the other side of the planet with an enemy in between.
//
// arrange looks for the best places by changing one player's at a time while that helps,
// from arrangeTries random beginnings. An angle is worth what it is in radians; the rest
// is weighed against that.
const (
	arrangeSamples = 256 // places looked at
	arrangeTries   = 48

	mateW     = 0.5    // the mean angle between allies: a team moves closer together unless an enemy comes half as much closer
	unfairW   = 0.05   // a difference of one in the scores of the starts (startScore: one or two metal spots): 25 units on the usual planet
	poorW     = 0.01   // ... and one more or less for the poorest of them
	tooUnfair = 30.0   // for each that the difference is more than spawnMaxDiff: worth more than any distance
	tooClose  = 1000.0 // for each radian that two starts are closer than their landing zones allow
)

// teamStarts picks a start for each of players from cand, with those in places among them,
// or nil if there is no such group.
func teamStarts(rng *rand.Rand, pl *planet.Planet, cand, places []int32, players int, teams []uint8) []int32 {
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
		var best []int32
		most := math.Inf(-1)
		for _, land := range byLand(comp, from) {
			a := newArrangement(rng, pl, comp, land, places, players, teams)
			if a == nil {
				continue
			}
			got, worth := a.search(rng)
			if got == nil {
				continue
			}
			if worth > most {
				best, most = got, worth
			}
			if a.fair(got) {
				break // the largest landmass that will do
			}
		}
		if best != nil {
			return best
		}
	}
	return nil
}

// byLand is cells by landmass, the one with the most of them first.
func byLand(comp, cells []int32) [][]int32 {
	at := map[int32]int{}
	var out [][]int32
	for _, c := range cells {
		i, ok := at[comp[c]]
		if !ok {
			i, at[comp[c]] = len(out), len(out)
			out = append(out, nil)
		}
		out[i] = append(out[i], c)
	}
	slices.SortStableFunc(out, func(a, b []int32) int { return cmp.Compare(len(b), len(a)) })
	return out
}

// withMetal is those of cand with least metal spots within spawnClose.
func withMetal(pl *planet.Planet, comp, cand []int32, least int) (out []int32) {
	for _, c := range cand {
		if metalNear(pl, comp, c) >= least {
			out = append(out, c)
		}
	}
	return out
}

// arrangement is one search for who starts where.
type arrangement struct {
	cells   []int32   // the places to choose from, those that have to be used first
	must    int       // how many those are
	score   []float64 // by place; nil: they are as good as each other (their designer says so)
	apart   []float64 // the angle between each two places
	least   float64   // no two starts are closer than that
	players int
	teams   []uint8 // nil = none
}

// newArrangement is the search among places and up to arrangeSamples of cand; nil if they are too few.
func newArrangement(rng *rand.Rand, pl *planet.Planet, comp, cand, places []int32, players int, teams []uint8) *arrangement {
	pool := slices.Clone(cand)
	n := min(arrangeSamples, len(pool))
	for i := range n { // partial Fisher–Yates, as in fairGroup
		j := i + rng.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	a := asPlaced(pl, slices.Concat(places, pool[:n]), players, teams)
	if a == nil {
		return nil
	}
	a.must, a.least = len(places), 2*spawnClose/pl.Radius
	a.score = make([]float64, len(a.cells))
	for i, c := range a.cells {
		a.score[i] = startScore(pl, comp, c)
	}
	return a
}

// asPlaced is the search among places that a designer made: any of them will do.
func asPlaced(pl *planet.Planet, places []int32, players int, teams []uint8) *arrangement {
	n := len(places)
	if n < players {
		return nil
	}
	a := &arrangement{cells: places, players: players, apart: make([]float64, n*n)}
	if len(teams) >= players {
		a.teams = teams
	}
	for i, c := range places {
		for j, d := range places[:i] {
			ang := pl.Cells[c].AngleTo(pl.Cells[d])
			a.apart[i*n+j], a.apart[j*n+i] = ang, ang
		}
	}
	return a
}

func (a *arrangement) allies(i, j int) bool {
	return a.teams != nil && a.teams[i] != 0 && a.teams[i] == a.teams[j]
}

// standing is what the worth of a group comes from. Players are added one by one.
type standing struct {
	enemy  float64 // the angle between the closest two enemies
	mates  float64 // the sum of those between allies
	close  float64 // by how much starts are too close to each other
	lo, hi float64 // the scores
}

// with is t with player p at place k as well, and those of who that are set already.
func (a *arrangement) with(t standing, who []int, p, k int) standing {
	row := a.apart[k*len(a.cells):]
	for q, l := range who {
		if q == p || l < 0 {
			continue
		}
		ang := row[l]
		if a.allies(p, q) {
			t.mates += ang
		} else {
			t.enemy = min(t.enemy, ang)
		}
		if l == k {
			t.close += math.Pi
		} else if ang < a.least {
			t.close += a.least - ang
		}
	}
	if a.score != nil {
		t.lo, t.hi = min(t.lo, a.score[k]), max(t.hi, a.score[k])
	}
	return t
}

// without is the standing of who but player p.
func (a *arrangement) without(who []int, p int) standing {
	t := standing{enemy: math.Pi, lo: math.Inf(1), hi: math.Inf(-1)}
	soFar := make([]int, len(who))
	for i := range soFar {
		soFar[i] = -1
	}
	for q, k := range who {
		if q != p {
			t = a.with(t, soFar, q, k)
			soFar[q] = k
		}
	}
	return t
}

// worth is how good the group is that t is of, with pairs of allies in it.
func (a *arrangement) worth(t standing, pairs int) float64 {
	v := t.enemy - float64(tooClose*t.close)
	if pairs > 0 {
		v -= float64(mateW * float64(t.mates/float64(pairs)))
	}
	if a.score != nil {
		v += float64(poorW * t.lo)
		v -= float64(unfairW * (t.hi - t.lo))
		if t.hi-t.lo > spawnMaxDiff {
			v -= 1 + float64(tooUnfair*(t.hi-t.lo-spawnMaxDiff))
		}
	}
	return v
}

// search returns the cell each player starts on, and what the group is worth, or nil if it
// found only groups with starts too close to each other.
func (a *arrangement) search(rng *rand.Rand) ([]int32, float64) {
	pairs := 0
	for i := range a.players {
		for j := range i {
			if a.allies(i, j) {
				pairs++
			}
		}
	}
	var best []int
	most := math.Inf(-1)
	const enough = 1e-9 // less is no gain
	for range arrangeTries {
		who := a.anyhow(rng)
		now := a.worth(a.without(who, -1), pairs)
		for better := true; better; {
			better = false
			for p, was := range who {
				if was >= a.must { // to a free place
					rest := a.without(who, p)
					for k := a.must; k < len(a.cells); k++ {
						if v := a.worth(a.with(rest, who, p, k), pairs); v > now+enough {
							who[p], now, better = k, v, true
						}
					}
				}
				for q := range p { // or in somebody else's
					who[p], who[q] = who[q], who[p]
					if v := a.worth(a.without(who, -1), pairs); v > now+enough {
						now, better = v, true
					} else {
						who[p], who[q] = who[q], who[p]
					}
				}
			}
		}
		if now > most+enough {
			best, most = who, now
		}
	}
	if a.without(best, -1).close > 0 {
		return nil, 0
	}
	out := make([]int32, a.players)
	for p, k := range best {
		out[p] = a.cells[k]
	}
	return out, most
}

// anyhow puts the players on random places, some of them on those that have to be used.
func (a *arrangement) anyhow(rng *rand.Rand) []int {
	who := slices.Repeat([]int{-1}, a.players)
	for i, p := range rng.Perm(a.players) {
		if i < a.must {
			who[p] = i
			continue
		}
		k := a.must + rng.IntN(len(a.cells)-a.must)
		for slices.Contains(who, k) {
			k = a.must + rng.IntN(len(a.cells)-a.must)
		}
		who[p] = k
	}
	return who
}

// fair reports whether the starts are about equally good.
func (a *arrangement) fair(starts []int32) bool {
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, c := range a.cells {
		if slices.Contains(starts, c) {
			lo, hi = min(lo, a.score[i]), max(hi, a.score[i])
		}
	}
	return hi-lo <= spawnMaxDiff
}

// haveAllies reports whether any two of the first players of teams are allies.
func haveAllies(teams []uint8, players int) bool {
	for i, t := range teams[:min(len(teams), players)] {
		if t != 0 && slices.Contains(teams[:i], t) {
			return true
		}
	}
	return false
}
