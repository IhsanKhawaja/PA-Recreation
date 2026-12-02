// Package sim is the deterministic Orbitfall game simulation.
//
// Rules (see CLAUDE.md): no raylib, no wall-clock time, no global math/rand,
// no map iteration where order matters. Identical Config + identical command
// streams must give identical results.
package sim

import (
	"math/rand/v2"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// TickRate is the fixed number of simulation ticks per second.
const TickRate = 20

// TickDT is the simulated time in seconds that one Step advances.
const TickDT = 1.0 / TickRate

// Config sets up a new World.
type Config struct {
	Seed          uint64
	PlanetRadius  float64 // base radius of the home planet
	Subdiv        int     // icosphere subdivision level
	WaterFraction float64 // fraction of cells below sea level, 0..1
	MetalSpots    int     // number of metal spots on the home planet
	Players       int     // number of players (IDs 1..Players)
}

// DefaultConfig returns the standard one-planet, two-player setup.
func DefaultConfig() Config {
	return Config{
		Seed:          1,
		PlanetRadius:  500,
		Subdiv:        5,
		WaterFraction: 0.35,
		MetalSpots:    24,
		Players:       2,
	}
}

// Body is a celestial body in system coordinates. Units live on a body and
// store planet-local positions relative to its center.
type Body struct {
	ID      protocol.BodyID
	Pos     mathx.Vec3 // system coordinates
	Vel     mathx.Vec3
	Radius  float64
	Terrain *planet.Planet // nil for bodies without terrain
}

// Player is one participant.
type Player struct {
	ID    protocol.PlayerID
	Alive bool
}

// World is the entire simulation state.
type World struct {
	cfg    Config
	tick   uint64
	pcg    *rand.PCG
	rng    *rand.Rand // seeded from Config.Seed; the only randomness in the sim
	nextID protocol.EntityID

	Bodies  []*Body // sorted by ID
	Players []Player
}

// New creates a World from cfg. Every value it creates is derived from cfg.Seed.
func New(cfg Config) *World {
	pcg := rand.NewPCG(cfg.Seed, cfg.Seed^0x9E3779B97F4A7C15)
	w := &World{
		cfg: cfg,
		pcg: pcg,
		rng: rand.New(pcg),
	}
	home := planet.Generate(w.rng, planet.Params{
		Radius:        cfg.PlanetRadius,
		Subdiv:        cfg.Subdiv,
		WaterFraction: cfg.WaterFraction,
		MetalSpots:    cfg.MetalSpots,
	})
	w.Bodies = append(w.Bodies, &Body{ID: 1, Radius: cfg.PlanetRadius, Terrain: home})
	for i := 1; i <= cfg.Players; i++ {
		w.Players = append(w.Players, Player{ID: protocol.PlayerID(i), Alive: true})
	}
	return w
}

// Config returns the configuration the world was created with.
func (w *World) Config() Config { return w.cfg }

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

// Body returns the body with the given ID, or nil.
func (w *World) Body(id protocol.BodyID) *Body {
	for _, b := range w.Bodies {
		if b.ID == id {
			return b
		}
	}
	return nil
}

// Step advances the simulation by exactly one tick (TickDT seconds),
// applying cmds first in the order given.
func (w *World) Step(cmds []protocol.Command) {
	for _, c := range cmds {
		w.apply(c)
	}
	for _, b := range w.Bodies {
		b.Pos = b.Pos.Add(b.Vel.Scale(TickDT))
	}
	w.tick++
}

// apply executes one command. Phase 0 has no units, so commands are accepted and ignored.
func (w *World) apply(c protocol.Command) {
	_ = c
}
