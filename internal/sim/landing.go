package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// The landing phase (G12): with Config.Landing, the game begins with every
// player choosing where its commander lands. Each one gets a zone of its own
// around the metal cluster next to its start (spawn.go), and CmdLand names a
// spot in it. The game starts once everybody has chosen, or after LandingTime;
// whoever has not chosen by then lands on the start spawn.go picked.
//
// Until then nothing else happens: no economy, no orders, and the commanders,
// which exist from New on, are in no snapshot. Zones come from the seed and
// choices are commands, so the phase is as deterministic as the rest.
const (
	// LandingTime is how many ticks the players have to choose.
	LandingTime = 30 * TickRate

	// landingRadius is a zone's radius: it holds the metal cluster, the ring
	// around it that starts are picked from, and a little more. Smaller where
	// two zones would touch.
	landingRadius = spawnRingOut + 20
)

// landing is the landing phase's state.
type landing struct {
	on    bool
	left  int // ticks until it ends by itself
	zones []landingZone
}

type landingZone struct {
	player protocol.PlayerID
	center mathx.Vec3 // unit direction
	radius float64    // world units over the ground
	cells  []int32    // where a commander may land, ascending; never written after New
	spot   mathx.Vec3 // unit direction it will land at
	chosen bool
}

// initLanding opens the phase, with a zone around each of starts.
func (w *World) initLanding(starts []int32) {
	pl := w.Bodies[0].Terrain
	comp := landComponents(pl)
	l := &w.landing
	l.on, l.left = true, LandingTime
	for i, s := range starts {
		z := landingZone{player: w.Players[i].ID, center: pl.Cells[s], spot: pl.Cells[s], radius: landingRadius}
		if mc, ok := clusterAt(pl, comp, s); ok {
			z.center = pl.Cells[mc.Center]
		}
		l.zones = append(l.zones, z)
	}
	for i := range l.zones {
		z := &l.zones[i]
		for j := range l.zones {
			if j != i {
				apart := float64(z.center.AngleTo(l.zones[j].center) * pl.Radius)
				z.radius = math.Min(z.radius, float64(apart*0.5))
			}
		}
	}
	for i := range l.zones {
		z := &l.zones[i]
		near := mathx.Cos(z.radius / pl.Radius)
		for c, d := range pl.Cells {
			if d.Dot(z.center) >= near && comp[c] == comp[starts[i]] && groundFor(pl, int32(c)) {
				z.cells = append(z.cells, int32(c))
			}
		}
		if _, ok := slices.BinarySearch(z.cells, starts[i]); !ok { // zones pushed together: the start stays open
			z.cells = append(z.cells, starts[i])
			slices.Sort(z.cells)
		}
	}
}

// clusterAt is the metal cluster that start belongs to: the closest one on its
// landmass, if start is in its ring.
func clusterAt(pl *planet.Planet, comp []int32, start int32) (planet.MetalCluster, bool) {
	best, bestD := -1, mathx.Cos(spawnRingOut/pl.Radius)
	for i, mc := range pl.MetalClusters {
		if d := pl.Cells[mc.Center].Dot(pl.Cells[start]); d >= bestD && comp[mc.Center] == comp[start] {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return planet.MetalCluster{}, false
	}
	return pl.MetalClusters[best], true
}

// groundFor reports whether a commander can come down on cell c: open ground,
// not next to water or a cliff, and not on a metal spot. The same goes for
// the starts spawn.go picks.
func groundFor(pl *planet.Planet, c int32) bool {
	if !pl.Walkable(c) || slices.Contains(pl.MetalSpots, c) {
		return false
	}
	for _, n := range pl.Neighbors[c] {
		if !pl.Walkable(n) {
			return false
		}
	}
	return true
}

// stepLanding is Step while the phase lasts. Choices can be changed until the
// last player has made theirs.
func (w *World) stepLanding(cmds []protocol.Command) {
	l := &w.landing
	pl := w.Bodies[0].Terrain
	for _, c := range cmds {
		if c.Kind == protocol.CmdSurrender {
			w.surrender(c.Player) // gameover.go
		}
		if c.Kind != protocol.CmdLand || c.Body != w.Bodies[0].ID || c.Pos.Norm() == (mathx.Vec3{}) {
			continue
		}
		for i := range l.zones {
			z := &l.zones[i]
			if z.player != c.Player {
				continue
			}
			if _, ok := slices.BinarySearch(z.cells, pl.CellAt(c.Pos.Norm())); ok {
				z.spot, z.chosen = c.Pos.Norm(), true
			}
		}
	}
	l.left--
	if l.left <= 0 || !slices.ContainsFunc(l.zones, func(z landingZone) bool { return !z.chosen }) {
		w.land()
	}
	w.tick++
	w.updateBodies(true)
	w.maybeUpdateVision()
}

// land puts every commander down where its player chose and starts the game.
func (w *World) land() {
	b := w.Bodies[0]
	for i, z := range w.landing.zones {
		u := w.Unit(w.Players[i].Commander)
		r, cell := surfaceRadius(b, u.Layer, z.spot, -1, u.Alt)
		u.Pos, u.Cell, u.Forward = z.spot.Scale(r), cell, defaultForward(z.spot)
		w.starts[i] = u.Pos
	}
	w.landing = landing{}
	for _, bv := range w.vis { // nobody has seen the places the commanders waited at
		for _, seen := range bv.seen {
			clear(seen)
		}
	}
	w.updateVision()
}

// landingState is the phase as viewer sees it: its own zone and spot. Where the
// others land it has to find out (viewer 0 sees them all).
func (w *World) landingState(viewer protocol.PlayerID) protocol.LandingState {
	l := &w.landing
	if !l.on {
		return protocol.LandingState{}
	}
	pl := w.Bodies[0].Terrain
	s := protocol.LandingState{On: true, TicksLeft: l.left}
	for _, z := range l.zones {
		if viewer != 0 && viewer != z.player {
			continue
		}
		s.Zones = append(s.Zones, protocol.LandingZone{Player: z.player, Body: w.Bodies[0].ID, Center: z.center.Scale(pl.HeightAt(z.center)),
			Radius: z.radius, Cells: z.cells, Spot: z.spot.Scale(pl.HeightAt(z.spot)), Chosen: z.chosen})
	}
	return s
}

// hashLanding feeds the phase to World.Hash. Zones follow from the seed.
func (w *World) hashLanding(u64 func(uint64), vec func(mathx.Vec3)) {
	if !w.landing.on {
		return // nothing at all, so games without the phase keep their hashes
	}
	u64(uint64(w.landing.left))
	for _, z := range w.landing.zones {
		vec(z.spot)
		if z.chosen {
			u64(1)
		} else {
			u64(0)
		}
	}
}
