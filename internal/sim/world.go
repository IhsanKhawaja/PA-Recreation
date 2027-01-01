// Package sim is the deterministic Orbitfall game simulation.
//
// Rules (see CLAUDE.md): no raylib, no wall-clock time, no global math/rand,
// no map iteration where order matters. Identical Config + identical command
// streams must give identical results.
package sim

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// TickRate is the fixed number of simulation ticks per second.
const TickRate = 20

// TickDT is the simulated time in seconds that one Step advances.
const TickDT = 1.0 / TickRate

// MaxPlayers is the most players a World can have: what Titans asks a server to have at
// most. Sets of players are bits of a uint64 (sides, combat.go), player 0 in them.
const MaxPlayers = planetspec.MostStarts

// Config sets up a new World.
type Config struct {
	Seed          uint64
	PlanetRadius  float64   // base radius of the home planet
	Subdiv        int       // icosphere subdivision level (used when Freq is 0)
	Freq          int       // home planet's geodesic frequency: 10·Freq²+2 cells (T1); 0 = use Subdiv. The satellites use less (satFreq).
	WaterFraction float64   // fraction of cells below sea level, 0..1
	MetalSpots    int       // number of metal spots on the home planet; with 3 or more players at least this many (minClusters)
	Players       int       // number of players (IDs 1..Players), at most MaxPlayers
	Teams         []uint8   // the players' teams in ID order, 0 = none (teams.go); nil = everybody for themselves
	Commanders    []uint8   // how many commanders each player has, in ID order: several people share an army that has more than one (shared.go); nil = 1 for all
	Tech          []Tech    // what sets the players' units apart, in ID order (tech.go); nil = nothing
	Income        []float64 // what the players' metal and energy makers make, times the usual, in ID order (0 = nothing); nil = 1 for all
	Styles        []uint8   // for whoever makes the computer players (ai.Player.Playing), the world does nothing with it: how each plays, an ai.Style, in ID order; nil = 0 for all
	FirstAttacks  []uint64  // the same: the tick before which each doesn't attack; nil = 0 for all
	Levels        []uint8   // the same: how good each is, an ai.Level; nil = 0 for all
	StartMetal    float64   // metal each player starts with (MN-2), also above the storage capacity; 0 = full storage
	Bounty        float64   // what destroying a player's commander adds to the income, as a share of the usual (rules.go); 0 = nothing
	SuddenDeath   bool      // a team is out with its first commander (rules.go)
	Sandbox       bool      // CmdSandbox works (sandbox.go)
	Alliances     bool      // CmdAlly works: players become allies, and stop being it, during the match (alliances.go). Not with Teams.

	// For starts on several planets (startplanets.go).
	Land    uint8             // for whoever makes the computer players too: on which planet they start, an ai.LandPolicy
	StartOn []protocol.BodyID // without the landing phase: the planet each player starts on, where it can, in ID order; nil = the first

	// Moon adds a second body (ID 2, see bodies.go): half the home radius,
	// its own terrain from a seed-derived RNG, in a circular orbit around
	// body 1. Off in DefaultConfig so existing tests keep their one-body
	// worlds; cmd/game and simbench turn it on.
	Moon bool

	// Bodies is how many bodies there are, the home planet included, up to
	// UsualBodies (MP-1): 1 is just the home planet, 2 adds the moon, then the
	// other satellites (bodies.go). 0 leaves it to Moon.
	Bodies int

	// Sun puts the home planet (body 1) in a slow circular orbit around the
	// sun at the system origin (S1, see bodies.go). Units are planet-local,
	// so only body positions, velocities and transit drift change. Off in
	// DefaultConfig like Moon; cmd/game and simbench turn it on.
	Sun bool

	// Cliffs adds plateaus, ravines and impassable cliff rims to every body's
	// terrain (T2, planet/cliffs.go). Off in DefaultConfig like Moon, so
	// existing tests keep their smooth worlds; cmd/game and simbench turn it on.
	Cliffs bool

	// Landing opens the game with the landing phase (G12, landing.go): every
	// player chooses where its commander comes down. Off in DefaultConfig, so
	// tests, simbench and the demos start at once; the setup screen turns it on.
	Landing bool

	// Planet replaces the home planet by a designed one (PD-1, designed.go):
	// its own seed, radius, water, relief and metal instead of those above.
	// nil = the usual planet. New takes any Spec; CheckHome says whether a
	// match on it works.
	Planet *planetspec.Spec

	// Moons replaces the usual satellites by designed ones (PD-3): with any
	// here, the world has these and the home planet, whatever Bodies and Moon
	// say. At most MaxBodies - 1.
	Moons []planetspec.Moon

	// Belt is the asteroid belt around the sun (ram.go). Its asteroids are bodies
	// like the others, with the IDs after those, and nowhere until their time has come.
	Belt planetspec.Belt
}

// SetSystem has the match played in s, or for nil on the usual planets.
func (cfg *Config) SetSystem(s *planetspec.System) {
	cfg.Planet, cfg.Moons, cfg.Belt = nil, nil, planetspec.Belt{}
	if s != nil {
		cfg.Planet, cfg.Moons, cfg.Belt = &s.Home, s.All(), s.Belt
	}
}

// DefaultFreq is the home planet's geodesic frequency (T1): 10·45²+2 = 20252
// cells, about twice the 10242 of the old icosphere level 5.
const DefaultFreq = 45

// DefaultConfig returns the standard one-planet, two-player setup.
func DefaultConfig() Config {
	return Config{
		Seed:          1,
		PlanetRadius:  500,
		Subdiv:        5,
		Freq:          DefaultFreq,
		WaterFraction: 0.35,
		MetalSpots:    24,
		Players:       2,
	}
}

// Body is a celestial body in system coordinates. Units live on a body and
// store planet-local positions relative to its center.
type Body struct {
	ID      protocol.BodyID
	Name    string     // its own, "" = it has none
	Pos     mathx.Vec3 // system coordinates
	Vel     mathx.Vec3
	Radius  float64
	Terrain *planet.Planet // nil for bodies without terrain
	Nav     *nav.Mesh      // pathfinding graph built from Terrain at load; nil without terrain
	Orbit   *Orbit         // circular orbit around a parent body; nil = Pos integrates Vel

	Ends    uint64            // the tick it breaks apart, or did (planetbreak.go); 0 = nothing is under way
	endedBy protocol.PlayerID // whose Worldbreaker did it
	broken  bool              // it has

	// Out of its orbit (ram.go).
	Engines int               // how many Planet Engines it takes to move it; 0 = nothing does
	Comes   uint64            // the tick an asteroid comes out of the belt: it isn't there before
	ram     *ram              // on its way into another one
	slip    slip              // it came to a halt not long ago
	face    mathx.Quat        // ... turned like this, and turns back
	loose   bool              // it has left its first orbit, and can run into others
	mover   protocol.PlayerID // who sent it off last
	hit     protocol.BodyID   // what it is going to run into
	hitAt   uint64            // and when
	cross   protocol.BodyID   // what it meets on its own orbit, and when (crossing.go)
	crossAt uint64

	Atmosphere protocol.Atmosphere  // render-only air shell (AT1); zero = airless
	Look       protocol.TerrainLook // its kind, and what else the client draws it by (PD-4)
}

// Player is one participant.
type Player struct {
	ID        protocol.PlayerID
	Alive     bool
	Commander protocol.EntityID   // the player's commander (its death loses the game); of a shared army's the first that is left
	kings     []protocol.EntityID // a shared army's commanders by seat, 0 = gone; nil = there is only Commander (shared.go)
	Team      uint8               // 0 = none (teams.go)
	Lost      int                 // units and structures of this player destroyed so far (stats)
	Kills     int                 // enemy units and structures this player destroyed (its hit was the lethal one; T15)

	// The match's rules (rules.go). With both off they are 0 and not hashed.
	bounty  float64           // what its bounties add to its income
	lastFoe protocol.PlayerID // the enemy who last damaged something of its
	slayer  protocol.PlayerID // who destroyed its commander, between removeDead and updateGameOver; not hashed
	fell    protocol.PlayerID // the ally whose commander took it out of the match

	pacts, offers uint64 // alliances.go: whom it is allied with and whom it has asked, a bit for each player

	full, still bool // sandbox.go: its storage stays full, its orders don't count

	tech table // its own defs, nil = the usual ones (tech.go)
	quit bool  // gave up during the landing phase (gameover.go)

	Metal  econ.Account // flow economy, updated by updateEconomy (Lane B)
	Energy econ.Account

	// Eff is this tick's efficiency per resource from econ.Step (P1, shown
	// by the U3 resource bar). It is a per-tick output, recomputed from the
	// state above every tick before anything reads it, so it is not part of
	// Hash. Before the first tick it reads as 1 (see Snapshot).
	Eff    econ.Result
	effSet bool // Eff was computed at least once

	// reclaimed is the metal per second its builders took from wrecks last
	// tick (wreck.go, R6), part of this tick's income.
	reclaimed float64
	// reclaimRoom is how much metal the storage could still take from wrecks
	// last tick: builders wait at them while it is 0 or less.
	reclaimRoom float64

	upkeep float64 // energy per second its finished units run on (R5), set with the income

	// Energy its weapons used this tick, and the average per second over the
	// last few seconds (R4, special.go). Read only by Snapshot, so not hashed.
	shotEnergy, shotRate float64

	tally tally // for the graphs after the match (history.go); not hashed
}

// World is the entire simulation state.
type World struct {
	ahead  bodyForecast // transfer.go
	cfg    Config
	tick   uint64
	pcg    *rand.PCG
	rng    *rand.Rand // seeded from Config.Seed; the only randomness in the sim
	nextID protocol.EntityID

	Bodies  []*Body // sorted by ID
	Players []Player
	Units   []*Unit // sorted by ID (IDs only grow, so appending keeps it sorted)

	Projectiles []Projectile          // shots in flight, sorted by ID (combat.go)
	nextProjID  protocol.ProjectileID // last projectile ID handed out; own ID space, never reused
	waves       []shockwave           // shockwaves under way, by ID (shockwave.go)
	nextWaveID  protocol.WaveID
	fallouts    []fallout    // radiating ground, by ID (fallout.go)
	falls       []rocketFall // spent rockets on their way down (rocketfall.go)

	Wrecks    []Wreck                               // sorted by ID (wreck.go, R6)
	wreckNews [MaxPlayers + 1]bool                  // per viewer: wreckList is out of date
	wreckList [MaxPlayers + 1][]protocol.WreckState // what snapshots show, shared by them and never written again
	reclaims  []reclaimJob                          // this tick's reclaiming, by unit ID

	gameOver     bool              // at most one player left (gameover.go); commands are ignored from then on
	winner       protocol.PlayerID // the survivor; 0 = draw (or not over)
	inDoubt      bool              // the game is over unless a shockwave gets the last commander too (gameover.go)
	gameOverTick uint64            // Tick() right after the Step that ended the game

	pathRequests uint64                    // A* searches run so far (movement.go); stats and tests only
	paths        pathScratch               // this tick's path searches (movement.go)
	solo         []soloist                 // scratch: who moves on their own (movement.go)
	oneByOne     bool                      // tests: everybody moves one after the other (movement.go)
	marchers     []marcher                 // scratch: armies on the move (march.go)
	battles      []uint64                  // scratch: the armies that fight, sorted
	flock        []flyer                   // scratch: a group that flies (flock.go)
	mustered     uint64                    // the army that the command being applied sends off
	sep          separation                // separation scratch, reused every tick (avoidance.go)
	builds       []BuildJob                // this tick's builds in progress, sorted by Builder (Lane B, economy.go)
	eyes         [MaxPlayers + 1]radarView // each player's radars, made once a tick when a weapon needs them (radar.go, spotted)
	jams         jamView                   // the working jammers this tick (radar.go)
	sweepers     sweepView                 // units that find mines (throw.go)
	thrown       []thrown                  // units that have come down this tick
	cgrid        combatGrid                // target-search scratch, rebuilt every tick (combat.go)
	deadScratch  []protocol.EntityID       // removeDead scratch (combat.go)
	vis          []bodyVision              // fog of war: per body, per team visibility grids (visibility.go, G7)
	looks        []look                    // scratch: what an update of vis has to work out
	visTick      uint64                    // tick of the last visibility update
	ghosts       [][]ghost                 // per player (index ID-1): enemy structures it has seen, sorted by ID (ghosts.go, G8)
	starts       []mathx.Vec3              // per player (index ID-1): planet-local start position (known map info) ...
	startBodies  []protocol.BodyID         // ... and the body it is on (startplanets.go)
	firstCells   []int32                   // where they can all start on body 1
	linkedGates  []*Unit                   // the linked teleporters of the player whose command is applied, while gatesKnown (teleport.go)
	gatesKnown   bool
	landing      landing                  // the landing phase (landing.go, G12)
	deleting     bool                     // removeDead is sweeping up deleted structures (unit.go)
	collapsing   bool                     // ... or what was left of a player who is out (gameover.go)
	history      []protocol.PlayerHistory // history.go
	deleted      bool                     // a CmdDeleteStructures hit something during applyCommands; always false between ticks (unit.go)
}

// minClusters is how many metal clusters the home planet needs for players
// (MN-4): three each, one to start on and two to expand to. For one or two
// players every map keeps its usual metal. Large has 4 clusters, which left four
// players no choice of start: some began with no metal in reach.
func minClusters(players int) int {
	if players <= 2 {
		return 0
	}
	return 3 * players
}

// New creates a World from cfg. Every value it creates is derived from cfg.Seed.
func New(cfg Config) *World {
	w := &World{cfg: cfg.clone()} // the caller may go on designing
	w.pcg, w.rng = newRNG(cfg.Seed)
	b := newHome(cfg, w.rng) // designed.go
	home := b.Terrain
	// The other bodies are made meanwhile, as many at a time as there are cores: each has
	// its own RNG, so that they come out the same in any order.
	others := make([]*Body, cfg.bodies()-1)
	var making sync.WaitGroup
	cores := make(chan struct{}, max(runtime.GOMAXPROCS(0), 1))
	for i := range others {
		making.Go(func() {
			cores <- struct{}{}
			others[i] = newSatellite(cfg, protocol.BodyID(i+2))
			<-cores
		})
	}
	b.Nav = nav.FromPlanet(home)
	w.Bodies = append(w.Bodies, b)
	teams := checkTeams(cfg.Teams, cfg.Players)
	if teams != nil {
		w.cfg.Alliances = false
	}
	starts := startCells(w.rng, home, cfg.Players, teams)
	w.firstCells = starts
	for i := 1; i <= cfg.Players; i++ {
		p := Player{ID: protocol.PlayerID(i), Alive: true}
		if teams != nil {
			p.Team = teams[i-1]
		}
		if i <= len(cfg.Tech) {
			p.tech = cfg.Tech[i-1].table()
		}
		w.Players = append(w.Players, p)
		if i-1 < len(starts) {
			c := w.SpawnUnit(defs.Get(defs.Commander), p.ID, 1, home.Cells[starts[i-1]])
			w.Players[i-1].Commander = c.ID
			w.starts = append(w.starts, c.Pos)
		} else {
			w.starts = append(w.starts, mathx.Vec3{}) // no start cell left: zero = unknown
		}
		w.startBodies = append(w.startBodies, 1)
	}
	w.addPartners() // shared.go
	making.Wait()
	w.Bodies = append(w.Bodies, others...)
	w.updateBodies(false)
	w.findCrossings() // crossing.go
	w.initEconomy()
	if len(starts) == cfg.Players {
		if places := w.placesFor(starts); cfg.Landing {
			w.initLanding(places)
		} else {
			for i := range places {
				if p := w.startPlace(i, places[i]); p.body > 0 {
					w.settleAll(i, p)
				}
			}
		}
	}
	w.initVision()
	return w
}

// Config returns the configuration the world was created with.
func (w *World) Config() Config { return w.cfg.clone() }

// clone is cfg with nothing in it shared.
func (cfg Config) clone() Config {
	if cfg.Planet != nil {
		p := *cfg.Planet
		cfg.Planet = &p
	}
	cfg.Moons = slices.Clone(cfg.Moons)
	cfg.Teams, cfg.Income = slices.Clone(cfg.Teams), slices.Clone(cfg.Income)
	cfg.Commanders = slices.Clone(cfg.Commanders)
	cfg.Tech, cfg.StartOn = slices.Clone(cfg.Tech), slices.Clone(cfg.StartOn)
	for i := range cfg.Tech {
		cfg.Tech[i] = cfg.Tech[i].clone()
	}
	cfg.Styles, cfg.FirstAttacks, cfg.Levels = slices.Clone(cfg.Styles), slices.Clone(cfg.FirstAttacks), slices.Clone(cfg.Levels)
	return cfg
}

// Tick returns the number of Steps taken so far.
func (w *World) Tick() uint64 { return w.tick }

// Rand returns the world's seeded RNG. Sim code must use this and nothing else.
func (w *World) Rand() *rand.Rand { return w.rng }

// NewEntityID returns a fresh entity ID. IDs start at 1, increase
// monotonically and are never reused.
func (w *World) NewEntityID() protocol.EntityID {
	w.nextID++
	return w.nextID
}

// Body returns the body with the given ID, or nil if there is none, or it has broken
// apart (planetbreak.go) or not come out of the belt yet (ram.go).
func (w *World) Body(id protocol.BodyID) *Body {
	if b := w.anyBody(id); b != nil && b.there(w.tick) {
		return b
	}
	return nil
}

// Step advances the simulation by exactly one tick (TickDT seconds).
//
// Phases run in a fixed order, each in its own file owned by one lane, so
// parallel work does not collide:
//
//	applyCommands      unit.go      commands -> unit orders (shared)
//	updateCombat       combat.go    attack orders, targeting, firing (Phase 2)
//	updateMovement     movement.go  Lane A
//	updateTeleports    teleport.go  units walking into a teleporter come out of the other one
//	updateTransit      transfer.go  units flying between bodies (Phase 3)
//	updateTransports   transport.go transports pick units up and set them down
//	updateEconomy      economy.go   Lane B
//	updateConstruction build.go     Lane B
//	updateProjectiles  combat.go    projectiles fly and hit (Phase 2)
//	  updateWaves      shockwave.go first in it: the shockwaves of big explosions run on
//	  updateFallouts   fallout.go   after the waves: radiating ground hurts who is on it
//	updateFalls        rocketfall.go spent rockets come down on whoever is there
//	updateRams         ram.go       bodies out of their orbits: who loses their engines, who runs into whom
//	updateBreakers     planetbreak.go a planet with a Worldbreaker on it breaks apart
//	updateBlasts       shockwave.go death explosions of units with Health <= 0 (R3)
//	removeDead         combat.go    units with Health <= 0 are removed (Phase 2)
//	updateGameOver     gameover.go  dead commanders eliminate their owner; last one standing wins
//	updateBodies       bodies.go    after tick++: orbits from the tick, other bodies integrate Vel
//	maybeUpdateVision  visibility.go fog of war grids, every vision.Interval ticks (G7)
//
// A unit killed during a tick still finishes that tick's later phases and
// is removed at the end, so every phase sees the same set of units.
//
// While the landing phase lasts (landing.go, G12), none of them run.
func (w *World) Step(cmds []protocol.Command) {
	if w.landing.on {
		w.stepLanding(cmds)
		return
	}
	w.forgetViews()
	w.applyCommands(cmds)
	w.forgetViews()
	w.updateCombat()
	w.updateFollow()   // follow.go: follow orders insert/drop chase moves (P1)
	w.updatePatrol()   // patrol.go: patrol orders insert attack-move legs (G14)
	w.updateReclaim()  // wreck.go: reclaim orders walk to wrecks and take metal (R6)
	w.updateRepair()   // repair.go: repair orders walk to what is damaged, and builders on patrol find work
	w.updateAltitude() // air.go: air units climb/descend toward cruise altitude (G4)
	w.updateMovement()
	w.updateTeleports() // teleport.go: units that have walked into a teleporter come out of the other
	w.updateTransit()
	w.updateTransports() // transport.go
	w.updateEconomy()
	w.noteIncome() // history.go
	w.updateConstruction()
	w.updateThrows() // throw.go
	w.updateProjectiles()
	w.updateFalls() // rocketfall.go: spent rockets come down
	w.landThrown()
	w.updateLifetimes()
	w.updateRams() // ram.go
	w.updateBreakers()
	w.updateBlasts() // shockwave.go: what dies with a bang takes others along
	w.removeDead()
	w.updateGameOver()
	w.noteHistory(false) // history.go
	w.updateShotRates()
	w.tick++
	w.updateBodies(true)  // bodies.go: orbits are placed for the new tick
	w.maybeUpdateVision() // visibility.go: fog of war grids, every vision.Interval ticks (G7)
}

// StartPositions returns each player's start position (index = player ID -
// 1), planet-local on the one of StartBodies. Starting positions
// are known map information (like spawn points shown before a match), so
// the AI may use them to find the enemy under fog of war (G7). Static after
// New, or after the landing phase, which moves them to where everyone landed.
func (w *World) StartPositions() []mathx.Vec3 { return slices.Clone(w.starts) }
