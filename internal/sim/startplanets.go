package sim

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Starts on several planets, as in Titans: whoever makes a solar system marks the planets
// that players can start on (planetspec.Spec.Start), and in the landing phase each player
// has a zone of its own on every one of them that has room (landing.go). On the first
// planet everybody always has one, so there is a place for all whatever they choose.
//
// A marked planet with less room than there are players (Spec.Room, and what its ground
// turns out to have) goes to those who have the fewest other places so far, one team after
// the other. On each planet a team's places are next to each other and the enemies' far
// away, as on the first (spawnteams.go). Its metal is
// filled up when it is made, so that a start there has as many spots around it as one on
// the first planet. Nothing here touches the world's own random numbers: the first planet
// and the starts on it are the same whatever else is marked.
const (
	startSalt = 0x7374617274735F32 // "starts_2"

	startClusters = 3 // metal clusters for each player who can start on a planet: one to begin with and two to go to
)

// place is where a player can start.
type place struct {
	body int // index in World.Bodies
	cell int32
}

// roomOn is how many of players can start on m, at most.
func roomOn(m *planetspec.Moon, players int) int {
	if !m.Start {
		return 0
	}
	return min(m.Room(), players)
}

// startSize is how many metal spots there are around a start on the first planet of cfg.
func startSize(cfg Config) int {
	r := cfg.PlanetRadius
	if cfg.Planet != nil {
		r = cfg.Planet.Radius
	}
	if r > 800 { // planet.ClusterSize
		return 4
	}
	f := math.Ceil(float64(float64(DefaultFreq*r) / usualRadius))
	return planet.ClusterSizeFor(int(float64(10*f)*f) + 2)
}

// fillStarts adds the metal to t, made from m, that players who start there need.
func fillStarts(t *planet.Planet, m *planetspec.Moon, cfg Config) {
	n := roomOn(m, cfg.Players)
	if n == 0 {
		return
	}
	size, have, rich := startSize(cfg), len(t.MetalClusters), 0
	for _, c := range t.MetalClusters {
		if len(c.Spots) >= size {
			rich++
		}
	}
	t.FillMetal(rand.New(rand.NewPCG(m.Seed^startSalt, m.Seed)), have+max(n-rich, startClusters*n-have), size, m.Stamps.All())
}

// placesFor finds where each player can start, on body 1 (starts) and on the marked ones.
// The first of each player's is on body 1.
func (w *World) placesFor(starts []int32) [][]place {
	out := make([][]place, len(starts))
	for i, c := range starts {
		out[i] = []place{{0, c}}
	}
	moons := w.cfg.moons()
	for i := range moons {
		n := roomOn(&moons[i], len(starts))
		if n == 0 {
			continue
		}
		b := w.Bodies[i+1]
		rng := rand.New(rand.NewPCG(w.cfg.Seed^startSalt, uint64(b.ID)))
		who := rng.Perm(len(starts)) // those who are to start here first, then those with the fewest places, each team together
		team, turn := make([]uint8, len(starts)), rng.Perm(256)
		wants := func(i int) int {
			if i < len(w.cfg.StartOn) && w.cfg.StartOn[i] == b.ID {
				return 0
			}
			return 1
		}
		slices.SortStableFunc(who, func(a, b int) int {
			return cmp.Or(cmp.Compare(wants(a), wants(b)), cmp.Compare(len(out[a]), len(out[b])),
				cmp.Compare(turn[w.Players[a].Team], turn[w.Players[b].Team]))
		})
		for k, p := range who {
			team[k] = w.Players[p].Team
		}
		for k, c := range startsOn(rng, b.Terrain, n, startSize(w.cfg), team) {
			out[who[k]] = append(out[who[k]], place{i + 1, c})
		}
	}
	return out
}

// startsOn picks starts for as many of n players as the ground of pl has good ones for, those
// of the first of teams: each with as many metal spots around it as metal says, as far from
// each other as on the first planet at least, and all on one landmass.
func startsOn(rng *rand.Rand, pl *planet.Planet, n, metal int, teams []uint8) []int32 {
	comp := landComponents(pl)
	near := nearClusters(pl, openCells(pl))
	var cand []int32
	for least := metal; least >= min(metal, checkNear) && len(cand) == 0; least-- {
		cand = mostlyOn(comp, withMetal(pl, comp, near, least))
	}
	if len(cand) == 0 {
		return nil
	}
	if placed := landings(pl, cand); len(placed) > 0 { // PD-5: as designed, and no more than that
		out, _ := asPlaced(pl, placed, min(n, len(placed)), teams).search(rng)
		return out
	}
	apart := mathx.Cos(2 * spawnClose / pl.Radius)
	for ; n > 1; n-- {
		cells := startsFrom(rng, pl, cand, n, teams[:n])
		good := len(cells) == n
		for i, a := range cells {
			good = good && !slices.ContainsFunc(cells[:i], func(b int32) bool { return pl.Cells[a].Dot(pl.Cells[b]) > apart })
		}
		if good {
			return cells
		}
	}
	best, most := int32(-1), 0.0
	for _, c := range cand {
		if s := startScore(pl, comp, c); best < 0 || s > most {
			best, most = c, s
		}
	}
	return []int32{best}
}

// mostlyOn is those of cells that are on the landmass that has the most of them.
func mostlyOn(comp, cells []int32) []int32 {
	n := map[int32]int{}
	best := int32(-1)
	for _, c := range cells {
		if n[comp[c]]++; best < 0 || n[comp[c]] > n[best] {
			best = comp[c]
		}
	}
	return slices.DeleteFunc(cells, func(c int32) bool { return comp[c] != best })
}

// metalNear is how many metal spots a player who starts on cell c has close by.
func metalNear(pl *planet.Planet, comp []int32, c int32) int {
	near, n := mathx.Cos(spawnClose/pl.Radius), 0
	for _, m := range pl.MetalSpots {
		if comp[m] == comp[c] && pl.Cells[m].Dot(pl.Cells[c]) >= near {
			n++
		}
	}
	return n
}

// startPlace is the one of places that Config.StartOn asks for, for player i, or the first.
func (w *World) startPlace(i int, places []place) place {
	if i < len(w.cfg.StartOn) {
		for _, p := range places {
			if w.Bodies[p.body].ID == w.cfg.StartOn[i] {
				return p
			}
		}
	}
	return places[0]
}

// StartBodies returns the body each player started on (index = player ID - 1), to go with
// StartPositions.
func (w *World) StartBodies() []protocol.BodyID { return slices.Clone(w.startBodies) }
