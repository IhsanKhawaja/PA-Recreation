// Package lessons makes the matches the tutorial is played in: the usual
// simulation on the usual kind of planet, with something already standing on it
// and a script in place of the opponent.
//
// What the player is told, and when a step is done, is the client's
// (internal/client/tutorial*.go). A Game is as deterministic as a World: the
// script looks at nothing but the world and its tick.
package lessons

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// The lessons, by the names the settings file keeps.
const (
	Camera  = "camera"
	Base    = "base"
	Factory = "factory"
	Army    = "army"
	Moon    = "moon"
	Match   = "match"
)

// All is every lesson in the order they are played.
var All = []string{Camera, Base, Factory, Army, Moon, Match}

const (
	pupil protocol.PlayerID = 1
	enemy protocol.PlayerID = 2
)

// Spot is a place on the map that a step talks about.
type Spot struct {
	Body   protocol.BodyID
	Pos    mathx.Vec3 // planet-local, on the ground
	Radius float64
}

// The spots, by name.
const (
	SpotField   = "field"   // Army: where to march first
	SpotOutpost = "outpost" // Army: what to attack
	SpotEnemy   = "enemy"   // Match: the enemy commander's base
)

// Game is a lesson's match.
type Game struct {
	*sim.World
	Spots map[string]Spot

	script func() []protocol.Command // the opponent's orders for the tick to come
	home   mathx.Vec3                // unit direction of the player's start
	r, f   mathx.Vec3                // and from there: right, and toward the enemy's base
	base   mathx.Vec3                // unit direction of that
}

// Config is the training planet. All lessons share it, so going on to the next
// one needs no loading. This seed starts the player beside four metal spots on
// open ground, by day for a quarter of an hour, with another cluster 410 away.
func Config() sim.Config {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Freq = 304, 64
	cfg.WaterFraction, cfg.MetalSpots = 0.3, 40
	cfg.Moon, cfg.Sun = true, true
	return cfg
}

// New is a lesson's match at its beginning.
func New(id string) (*Game, error) {
	cfg := Config()
	cfg.Landing = id == Base
	g := &Game{World: sim.New(cfg), Spots: map[string]Spot{}}
	starts := g.StartPositions()
	g.home = starts[0].Norm()
	g.base = g.clusterNear(410)
	g.f = g.base.ProjectOnPlane(g.home).Norm()
	g.r = g.f.Cross(g.home)
	switch id {
	case Camera:
	case Base:
		g.script = g.landEnemy
	case Factory:
		g.economy(3, 3)
	case Army:
		g.stageArmy()
	case Moon:
		g.economy(4, 4)
		g.put(defs.OrbitalLauncher, pupil, g.near(defs.OrbitalLauncher, 0, 48))
	case Match:
		g.stageMatch()
	default:
		return nil, fmt.Errorf("no lesson %q", id)
	}
	return g, nil
}

// Step is World.Step with the script's orders added.
func (g *Game) Step(cmds []protocol.Command) {
	if g.script != nil {
		cmds = append(slices.Clone(cmds), g.script()...)
	}
	g.World.Step(cmds)
}

// Terrains is the ground of every body, as the client takes it.
func (g *Game) Terrains() []protocol.TerrainData {
	var out []protocol.TerrainData
	for _, b := range g.Bodies {
		if td, ok := g.Terrain(b.ID); ok {
			out = append(out, td)
		}
	}
	return out
}

func (g *Game) ground() *planet.Planet { return g.Bodies[0].Terrain }

// at is the direction of a place x to the right of the player's start and z
// toward the enemy, in world units.
func (g *Game) at(x, z float64) mathx.Vec3 {
	return g.home.Scale(g.ground().Radius).Add(g.r.Scale(x)).Add(g.f.Scale(z)).Norm()
}

func (g *Game) apart(a, b mathx.Vec3) float64 {
	return float64(a.Norm().AngleTo(b.Norm()) * g.ground().Radius)
}

// clusterNear is the metal cluster on the player's landmass whose distance from
// the start is closest to d.
func (g *Game) clusterNear(d float64) mathx.Vec3 {
	pl := g.ground()
	comp := pl.LandComponents()
	best, off := g.home, math.Inf(1)
	for _, c := range pl.MetalClusters {
		if comp[c.Center] != comp[pl.CellAt(g.home)] {
			continue
		}
		if o := math.Abs(g.apart(pl.Cells[c.Center], g.home) - d); o < off {
			best, off = pl.Cells[c.Center], o
		}
	}
	return best
}

func (g *Game) put(def protocol.DefID, owner protocol.PlayerID, dir mathx.Vec3) *sim.Unit {
	u := g.SpawnUnit(defs.Get(def), owner, 1, dir)
	if look := g.f.ProjectOnPlane(dir); look.LenSq() > 1e-9 {
		u.Forward = look.Norm()
		if owner == enemy {
			u.Forward = u.Forward.Scale(-1)
		}
	}
	return u
}

// free reports whether a structure of def fits at dir and leaves the metal spots
// alone.
func (g *Game) free(def protocol.DefID, dir mathx.Vec3) bool {
	pl, r := g.ground(), defs.Get(def).Radius
	c := pl.CellAt(dir)
	if !pl.Walkable(c) || slices.ContainsFunc(pl.Neighbors[c], func(n int32) bool { return !pl.Walkable(n) }) {
		return false
	}
	for _, m := range pl.MetalSpots {
		if g.apart(pl.Cells[m], dir) < r+16 {
			return false
		}
	}
	for _, u := range g.Units {
		if u.Body == 1 && g.apart(u.Pos, dir) < r+u.Def.Radius+8 {
			return false
		}
	}
	return true
}

// near is the free place for def closest to (x, z).
func (g *Game) near(def protocol.DefID, x, z float64) mathx.Vec3 { return g.nearDir(def, g.at(x, z)) }

func (g *Game) nearDir(def protocol.DefID, dir mathx.Vec3) mathx.Vec3 {
	best, off := dir, math.Inf(1)
	for _, c := range g.ground().Cells {
		if d := g.apart(c, dir); d < off && d < 150 && g.free(def, c) {
			best, off = c, d
		}
	}
	return best
}

// extractors puts n of them on the metal spots closest to dir.
func (g *Game) extractors(n int, owner protocol.PlayerID, dir mathx.Vec3) {
	pl := g.ground()
	spots := slices.Clone(pl.MetalSpots)
	slices.SortStableFunc(spots, func(a, b int32) int {
		switch x, y := g.apart(pl.Cells[a], dir), g.apart(pl.Cells[b], dir); {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	})
	for _, s := range spots[:min(n, len(spots))] {
		g.put(defs.MetalExtractor, owner, pl.Cells[s])
	}
}

// economy gives the player a base that is under way.
func (g *Game) economy(extractors, plants int) {
	g.extractors(extractors, pupil, g.home)
	for i := range plants {
		g.put(defs.EnergyPlant, pupil, g.near(defs.EnergyPlant, float64(i)*26-float64(plants-1)*13, -58))
	}
}

func (g *Game) spot(name string, dir mathx.Vec3, r float64) {
	g.Spots[name] = Spot{Body: 1, Pos: dir.Scale(g.ground().HeightAt(dir)), Radius: r}
}

// landEnemy lands the opponent at once, so that the match waits for nobody but
// the player.
func (g *Game) landEnemy() []protocol.Command {
	for _, z := range g.Snapshot().Landing.Zones {
		if z.Player == enemy && !z.Chosen {
			return []protocol.Command{{Player: enemy, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot}}
		}
	}
	return nil
}

// fighters are owner's armed units that can move, but for the commander.
func (g *Game) fighters(owner protocol.PlayerID) []*sim.Unit {
	var out []*sim.Unit
	for _, u := range g.Units {
		if u.Owner == owner && u.Def.Speed > 0 && u.Def.Weapon.Range > 0 && u.Def.ID != defs.Commander && u.Health > 0 {
			out = append(out, u)
		}
	}
	return out
}

func ids(us []*sim.Unit) []protocol.EntityID {
	out := make([]protocol.EntityID, len(us))
	for i, u := range us {
		out[i] = u.ID
	}
	return out
}

const (
	outpostGuards = 6
	reserveLeast  = 5                  // Army: below this many fighters more arrive
	reserveEvery  = 8 * sim.TickRate   // and no more often than this
	reserveSize   = 5                  // Scrappers at a time
	raidFirst     = 210 * sim.TickRate // Match: the first raid leaves the enemy's base
	raidEvery     = 100 * sim.TickRate
	raidSize      = 3
	guardsKept    = 5
	// enemyHealth is what the enemy commander has left of its 12,500, so that a
	// first army can win.
	enemyHealth = 5000
)

// stageArmy is an army beside the commander and an outpost to take.
func (g *Game) stageArmy() {
	g.economy(3, 2)
	for i := range 10 {
		g.put(defs.BotRaider, pupil, g.at(float64(i%5)*13-26, 34+float64(i/5)*13))
	}
	for i := range 4 {
		g.put(defs.BotHeavy, pupil, g.at(float64(i)*15-22, 20))
	}
	g.spot(SpotField, g.at(0, 120), 24)
	out := g.nearDir(defs.EnergyPlant, g.at(0, 235))
	g.spot(SpotOutpost, out, 48)
	g.put(defs.EnergyPlant, enemy, out)
	for i := range outpostGuards {
		s, c := math.Sincos(float64(i) * 2 * math.Pi / outpostGuards)
		p := out.Scale(g.ground().Radius).Add(g.r.Scale(24 * c)).Add(g.f.Scale(24 * s)).Norm()
		g.put(defs.BotRaider, enemy, p)
	}
	g.script = g.reserves
}

// reserves sends the player more Scrappers when few are left, so that the
// outpost can always be taken.
func (g *Game) reserves() []protocol.Command {
	c := g.Unit(g.Player(pupil).Commander)
	if c == nil || c.Body != 1 || g.Tick()%reserveEvery != 0 || len(g.fighters(pupil)) >= reserveLeast {
		return nil
	}
	if over, _, _ := g.GameOver(); over {
		return nil
	}
	up := c.Pos.Norm()
	side := up.Cross(g.f).Norm()
	for i := range reserveSize {
		p := up.Scale(g.ground().Radius).Add(side.Scale(float64(i)*12 - 24)).Add(side.Cross(up).Scale(-22)).Norm()
		if g.ground().Walkable(g.ground().CellAt(p)) {
			g.put(defs.BotRaider, pupil, p)
		}
	}
	return nil
}

// stageMatch moves the enemy commander to the nearest cluster and gives it a
// small base.
func (g *Game) stageMatch() {
	c := g.Unit(g.Player(enemy).Commander)
	at := g.SpawnUnit(defs.Get(defs.EnergyPlant), enemy, 1, g.base) // where it stands on the ground there
	c.Pos, c.Cell, c.Health = at.Pos, at.Cell, enemyHealth
	c.Forward = g.home.ProjectOnPlane(c.Pos.Norm()).Norm()
	at.Health = 0
	g.Units = slices.DeleteFunc(g.Units, func(u *sim.Unit) bool { return u == at })
	g.extractors(2, enemy, g.base)
	side := func(x, z float64) mathx.Vec3 {
		return g.base.Scale(g.ground().Radius).Add(g.r.Scale(x)).Add(g.f.Scale(z)).Norm()
	}
	g.put(defs.BotFactory, enemy, g.nearDir(defs.BotFactory, side(44, 30)))
	g.put(defs.EnergyPlant, enemy, g.nearDir(defs.EnergyPlant, side(-40, 36)))
	for i := range guardsKept - 1 {
		g.put(defs.BotRaider, enemy, side(float64(i)*16-24, -36))
	}
	g.spot(SpotEnemy, g.base, 70)
	g.script = g.opponent
}

// opponent keeps a few guards and sends a small raid now and then.
func (g *Game) opponent() []protocol.Command {
	if over, _, _ := g.GameOver(); over || g.Tick()%sim.TickRate != 0 {
		return nil
	}
	var cmds []protocol.Command
	guards := slices.DeleteFunc(g.fighters(enemy), func(u *sim.Unit) bool { return g.apart(u.Pos, g.base) > 150 })
	for _, f := range g.Units {
		if f.Owner == enemy && f.Def.ID == defs.BotFactory && f.Built >= 1 && len(f.Queue) == 0 && len(guards) < guardsKept+raidSize {
			cmds = append(cmds, protocol.Command{Player: enemy, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotRaider, Count: 1, Append: true})
		}
	}
	if t := g.Tick(); t >= raidFirst && (t-raidFirst)%raidEvery == 0 && len(guards) > raidSize {
		if c := g.Unit(g.Player(pupil).Commander); c != nil && c.Body == 1 {
			cmds = append(cmds, protocol.Command{Player: enemy, Kind: protocol.CmdAttackMove, Units: ids(guards[:raidSize]), Body: 1, Pos: c.Pos})
		}
	}
	return cmds
}
