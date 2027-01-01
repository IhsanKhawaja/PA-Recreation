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
// around the metal cluster next to its start (spawn.go), and one on each other planet
// where it can start (startplanets.go). CmdLand names a
// spot in one of them. Once everybody has chosen, or after LandingTime, the choice is over;
// whoever has not chosen by then lands on the start spawn.go picked, on an ally's planet or the first.
// Then there is a short countdown, and the commanders drop, as in Titans. The game starts for
// all of them when they touch the ground. Allies see each other's zones and choices.
//
// Until then nothing else happens: no economy, no orders, and the commanders,
// which exist from New on, are in no snapshot. Zones come from the seed and
// choices are commands, so the phase is as deterministic as the rest.
const (
	// LandingTime is how many ticks the players have to choose, LandingTimeMany where
	// there are several planets to look at (as long as in Titans).
	LandingTime     = 30 * TickRate
	LandingTimeMany = 120 * TickRate

	// LandingCountdown is how many ticks there are between the choice and the drop: time to
	// see where the team lands. LandingDrop is how many the commanders fall.
	LandingCountdown = protocol.CountdownTicks
	LandingDrop      = protocol.DropTicks

	// landingRadius is a zone's radius: it holds the metal cluster, the ring
	// around it that starts are picked from, and a little more. Smaller where
	// two zones would touch.
	landingRadius = spawnRingOut + 20
)

// landing is the landing phase's state.
type landing struct {
	on    bool
	stage protocol.LandingStage
	left  int           // ticks until the stage ends by itself
	zones []landingZone // by player, the one on the first planet first
}

type landingZone struct {
	player protocol.PlayerID
	seat   int        // of a shared army's commanders (shared.go)
	body   int        // index in World.Bodies
	center mathx.Vec3 // unit direction
	radius float64    // world units over the ground
	cells  []int32    // where a commander may land, ascending; never written after New
	spot   mathx.Vec3 // unit direction it will land at
	chosen bool       // at most one of a player's
}

// initLanding opens the phase, with a zone around each of every player's places.
func (w *World) initLanding(places [][]place) {
	l := &w.landing
	l.on, l.left = true, LandingTime
	comps := make([][]int32, len(w.Bodies))
	for i, ps := range places {
		if len(ps) > 1 {
			l.left = LandingTimeMany
		}
		for _, p := range ps {
			pl := w.Bodies[p.body].Terrain
			if comps[p.body] == nil {
				comps[p.body] = landComponents(pl)
			}
			z := landingZone{player: w.Players[i].ID, body: p.body, center: pl.Cells[p.cell], spot: pl.Cells[p.cell], radius: landingRadius}
			if mc, ok := clusterAt(pl, comps[p.body], p.cell); ok {
				z.center = pl.Cells[mc.Center]
			}
			for z.seat = range w.cfg.commanders(i) { // all of an army's are the same but for the spot
				l.zones = append(l.zones, z)
			}
		}
	}
	for i := range l.zones {
		z := &l.zones[i]
		for j := range l.zones {
			if l.zones[j].player != z.player && l.zones[j].body == z.body {
				apart := float64(z.center.AngleTo(l.zones[j].center) * w.Bodies[z.body].Radius)
				z.radius = math.Min(z.radius, float64(apart*0.5))
			}
		}
	}
	for i := range l.zones {
		z := &l.zones[i]
		pl, comp := w.Bodies[z.body].Terrain, comps[z.body]
		start := pl.CellAt(z.spot)
		near := mathx.Cos(z.radius / pl.Radius)
		for c, d := range pl.Cells {
			if d.Dot(z.center) >= near && comp[c] == comp[start] && groundFor(pl, int32(c)) {
				z.cells = append(z.cells, int32(c))
			}
		}
		if _, ok := slices.BinarySearch(z.cells, start); !ok { // zones pushed together: the start stays open
			z.cells = append(z.cells, start)
			slices.Sort(z.cells)
		}
	}
	for i := 0; i < len(l.zones); { // an army's commanders are offered spots beside each other
		n := w.cfg.commanders(int(l.zones[i].player) - 1)
		if n > 1 {
			b := w.Bodies[l.zones[i].body]
			for k, c := range spotsAround(b.Terrain, comps[l.zones[i].body], b.Terrain.CellAt(l.zones[i].spot), l.zones[i].cells, n) {
				l.zones[i+k].spot = b.Terrain.Cells[c]
			}
		}
		i += n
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
// last player has made theirs. Giving up works all the time.
func (w *World) stepLanding(cmds []protocol.Command) {
	l := &w.landing
	for _, c := range cmds {
		if c.Kind == protocol.CmdSurrender {
			w.surrender(c.Player) // gameover.go
		}
		if c.Kind != protocol.CmdLand || l.stage != protocol.LandingChoice || c.Pos.Norm() == (mathx.Vec3{}) {
			continue
		}
		for i := range l.zones {
			z := &l.zones[i]
			if b := w.Bodies[z.body]; z.player != c.Player || b.ID != c.Body || protocol.EntityID(z.seat) != c.Target {
				continue
			} else if _, ok := slices.BinarySearch(z.cells, b.Terrain.CellAt(c.Pos.Norm())); ok {
				for j := range l.zones {
					l.zones[j].chosen = l.zones[j].chosen && (l.zones[j].player != z.player || l.zones[j].seat != z.seat)
				}
				z.spot, z.chosen = c.Pos.Norm(), true
			}
		}
	}
	l.left--
	switch l.stage {
	case protocol.LandingChoice:
		if l.left <= 0 || w.allChose() {
			for i := range w.Players {
				for seat := range w.cfg.commanders(i) {
					w.lateZone(w.Players[i].ID, seat).chosen = true
				}
			}
			l.stage, l.left = protocol.LandingCountdown, LandingCountdown
		}
	case protocol.LandingCountdown:
		if l.left <= 0 {
			l.stage, l.left = protocol.LandingDrop, LandingDrop
		}
	default:
		if l.left <= 0 {
			w.land()
		}
	}
	if w.landing.on {
		w.holdCrossings() // crossing.go
	}
	w.tick++
	w.updateBodies(true)
	w.maybeUpdateVision()
}

// land puts every commander down where its player chose and starts the game.
func (w *World) land() {
	for i := range w.Players {
		for seat := range w.cfg.commanders(i) {
			z := w.landing.zoneOf(w.Players[i].ID, seat)
			w.settle(i, seat, z.body, z.spot)
		}
	}
	w.landing = landing{}
	w.waitForLanding()         // ram.go
	w.startCrossings()         // crossing.go
	for _, bv := range w.vis { // nobody has seen the places the commanders waited at
		for _, seen := range bv.seen {
			clear(seen)
		}
	}
	w.updateVision()
}

// allChose reports whether everybody has chosen.
func (w *World) allChose() bool {
	for i := range w.Players {
		for seat := range w.cfg.commanders(i) {
			if !w.landing.zoneOf(w.Players[i].ID, seat).chosen {
				return false
			}
		}
	}
	return true
}

// zoneOf is where player's commander in seat lands as things are: what it has chosen, or on the first planet.
func (l *landing) zoneOf(player protocol.PlayerID, seat int) *landingZone {
	first := -1
	for i := range l.zones {
		if z := &l.zones[i]; z.player != player || z.seat != seat {
			continue
		} else if z.chosen {
			return z
		} else if first < 0 {
			first = i
		}
	}
	return &l.zones[first]
}

// lateZone is where that commander lands when the choice is over: as chosen, or else on the planet
// that somebody else in the army or an ally has chosen, or on the first.
func (w *World) lateZone(player protocol.PlayerID, seat int) *landingZone {
	l := &w.landing
	z := l.zoneOf(player, seat)
	if z.chosen {
		return z
	}
	for i := range l.zones {
		if q := &l.zones[i]; q.player == player && q.seat == seat && slices.ContainsFunc(l.zones, func(o landingZone) bool {
			return o.chosen && o.body == q.body && w.allied(o.player, player)
		}) {
			return q
		}
	}
	return z
}

// settle puts the commander in seat of player i (index) down at spot, a unit direction, on
// w.Bodies[body]: that is where the player starts.
func (w *World) settle(i, seat, body int, spot mathx.Vec3) {
	b, u := w.Bodies[body], w.Unit(w.Players[i].king(seat))
	r, cell := surfaceRadius(b, u.Layer, spot, -1, u.Alt)
	u.Body, u.Pos, u.Cell, u.Forward = b.ID, spot.Scale(r), cell, defaultForward(spot)
	if seat == 0 {
		w.starts[i], w.startBodies[i] = u.Pos, b.ID
	}
}

// settleAll puts all the commanders of player i down around p.
func (w *World) settleAll(i int, p place) {
	pl := w.Bodies[p.body].Terrain
	for seat, c := range spotsAround(pl, landComponents(pl), p.cell, nil, w.cfg.commanders(i)) {
		w.settle(i, seat, p.body, pl.Cells[c])
	}
}

// landingState is the phase as viewer sees it: its own zones and spots and those of its
// allies. Where the enemies land it has to find out (viewer 0 sees them all).
func (w *World) landingState(viewer protocol.PlayerID) protocol.LandingState {
	l := &w.landing
	if !l.on {
		return protocol.LandingState{}
	}
	s := protocol.LandingState{On: true, Stage: l.stage, TicksLeft: l.left}
	for _, z := range l.zones {
		if viewer != 0 && !w.allied(viewer, z.player) {
			continue
		}
		pl := w.Bodies[z.body].Terrain
		s.Zones = append(s.Zones, protocol.LandingZone{Player: z.player, Body: w.Bodies[z.body].ID, Center: z.center.Scale(pl.HeightAt(z.center)),
			Radius: z.radius, Cells: z.cells, Spot: z.spot.Scale(pl.HeightAt(z.spot)), Chosen: z.chosen, Seat: z.seat})
	}
	return s
}

// hashLanding feeds the phase to World.Hash. Zones follow from the seed.
func (w *World) hashLanding(u64 func(uint64), vec func(mathx.Vec3)) {
	if !w.landing.on {
		return // nothing at all, so games without the phase keep their hashes
	}
	u64(uint64(w.landing.left))
	u64(uint64(w.landing.stage))
	for _, z := range w.landing.zones {
		vec(z.spot)
		if z.chosen {
			u64(1)
		} else {
			u64(0)
		}
	}
}
