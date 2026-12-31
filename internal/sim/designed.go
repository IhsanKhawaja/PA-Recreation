package sim

import (
	"errors"
	"math"
	"math/rand/v2"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Designed planets (PD-1). Config.Planet replaces what the home planet is made
// from and nothing else: the moon, the other satellites and the orbits stay
// those of the usual planet unless Config.Moons has designed ones (PD-3), and where the players start still comes from
// Config.Seed. Without it every world is what it always was.

// usualRadius is the radius DefaultFreq is meant for (DefaultConfig). A designed
// planet's cells are as large as the usual planet's, so units find their way
// equally well on every size.
const usualRadius = 500

// home is the terrain of the home planet and the seed its air comes from.
func (cfg Config) home(world *rand.Rand) (*planet.Planet, uint64) {
	if cfg.Planet == nil {
		pl := planet.Generate(world, planet.Params{
			Radius:        cfg.PlanetRadius,
			Subdiv:        cfg.Subdiv,
			Freq:          cfg.Freq,
			WaterFraction: cfg.WaterFraction,
			MetalSpots:    cfg.MetalSpots,
			MinClusters:   minClusters(min(cfg.Players, spawnMaxFair)),
			Cliffs:        cfg.Cliffs,
		})
		if cfg.Players > spawnMaxFair {
			pl.FillMetal(rand.New(rand.NewPCG(cfg.Seed^fillSalt, cfg.Seed)), minClusters(cfg.Players), fillSize(pl), nil)
		}
		return pl, cfg.Seed
	}
	s := cfg.Planet.Fit() // a caller that skipped CheckHome still gets a planet
	rng := rand.New(rand.NewPCG(s.Seed, s.Seed^0x9E3779B97F4A7C15))
	pl := planet.Generate(rng, planet.Params{
		Radius:        s.Radius,
		Freq:          int(math.Ceil(float64(float64(DefaultFreq*s.Radius) / usualRadius))),
		WaterFraction: s.Water,
		MetalSpots:    s.Metal, // as designed, for up to spawnMaxFair players
		Relief:        s.Relief,
		Cliffs:        cfg.Cliffs,
		Kind:          s.Kind,
		Shape:         shapeOf(s.Knobs),
		Stamps:        s.Stamps.All(),
	})
	if cfg.Players > spawnMaxFair && len(pl.Landings) < cfg.Players {
		pl.FillMetal(rng, minClusters(cfg.Players), fillSize(pl), s.Stamps.All())
	}
	return pl, s.Seed
}

// fillSalt is for the stream of random numbers that the metal for more than
// spawnMaxFair players comes from.
const fillSalt = 0x6D6574616C5F3538 // "metal_58"

// fillSize is how many metal spots a cluster gets that a designed planet needs
// for more players than it was made for: the usual number, or as many as there
// are at the poorest of the places where its designer lets players start.
func fillSize(pl *planet.Planet) int {
	near, size := mathx.Cos(spawnClose/pl.Radius), 0
	for _, c := range pl.Landings {
		n := 0
		for _, m := range pl.MetalSpots {
			if pl.Cells[m].Dot(pl.Cells[c]) >= near {
				n++
			}
		}
		if size == 0 || n < size {
			size = n
		}
	}
	return max(size, planet.ClusterSizeFor(len(pl.Cells)))
}

func shapeOf(k planetspec.Knobs) planet.Shape {
	return planet.Shape{Rough: k.Rough, Scale: k.Scale, Plateaus: k.Plateaus, Ravines: k.Ravines, Craters: k.Craters, Clumps: k.Clumps}
}

func lookOf(s *planetspec.Spec) protocol.TerrainLook {
	return protocol.TerrainLook{Kind: s.Kind, Heat: s.Knobs.Heat, Wet: s.Knobs.Wet, Trees: s.Knobs.Trees}
}

// moons are the designed satellites (PD-3), as many as a world can have.
func (cfg Config) moons() []planetspec.Moon {
	return cfg.Moons[:min(len(cfg.Moons), MaxBodies-1)]
}

// moonYear is how long a designed moon takes around its planet, in ticks
// for each world unit of its distance: as long as the usual moon at 2000.
// sunYear is the same around the sun, where the usual home planet has the
// usual year at the usual distance. So everything around the sun moves at one
// speed, slower than what flies between the planets.
const (
	moonYear = MoonPeriodTicks / 2000.0
	sunYear  = HomePeriodTicks / float64(planetspec.UsualSunOrbit)
)

// gasFreq is how fine a gas giant's cells are: they only carry what is seen.
const gasFreq = 32

// designedMoon is body id from m, with cells as large as everywhere. Where it
// begins on its orbit comes from its seed, as the terrain does.
func designedMoon(m planetspec.Moon, cliffs bool, id protocol.BodyID) *Body {
	m = m.FitMoon()
	rng := rand.New(rand.NewPCG(m.Seed^moonSeedSalt, m.Seed*moonSeedSalt2+1))
	p := planet.Params{
		Radius:        m.Radius,
		Freq:          max(int(math.Ceil(float64(float64(DefaultFreq*m.Radius)/usualRadius))), moonMinFreq),
		WaterFraction: m.Water,
		MetalSpots:    m.Metal,
		Relief:        m.Relief,
		Cliffs:        cliffs,
		Kind:          m.Kind,
		Shape:         shapeOf(m.Knobs),
		Stamps:        m.Stamps.All(),
	}
	if m.Kind.Gas() {
		p.Freq = gasFreq
	}
	t := planet.Generate(rng, p)
	b := &Body{
		ID:      id,
		Radius:  m.Radius,
		Terrain: t,
		Nav:     nav.FromPlanet(t),
		Look:    lookOf(&m),
		Orbit:   designedOrbit(&m, 1, float64(float64(rng.Float64()*2)*math.Pi)),
	}
	if m.Kind.HasAir() {
		b.Atmosphere = airOf(m.Kind, m.Knobs.Heat, m.Seed, id)
	}
	return b
}

// designedOrbit is where s says it circles, which is usual if it doesn't say.
func designedOrbit(s *planetspec.Spec, usual protocol.BodyID, phase float64) *Orbit {
	o := &Orbit{Parent: usual, Radius: s.Orbit, Phase: phase, Inclination: float64(s.Tilt * (math.Pi / 180))}
	switch {
	case s.Around == planetspec.AroundSun:
		o.Parent = 0
	case s.Around > 0:
		o.Parent = protocol.BodyID(s.Around)
	}
	year := moonYear
	if o.Parent == 0 {
		year = sunYear
	}
	o.PeriodTicks = uint64(math.Round(float64(s.Orbit * year)))
	return o
}

// PreviewMoon is body id (2 and up) as New(cfg) would make it.
func PreviewMoon(cfg Config, id protocol.BodyID) (protocol.TerrainData, bool) {
	if id < 2 || int(id) > cfg.bodies() {
		return protocol.TerrainData{}, false
	}
	return terrainData(newSatellite(cfg, id)), true
}

// newRNG is the world's RNG at the start of a game.
func newRNG(seed uint64) (*rand.PCG, *rand.Rand) {
	pcg := rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)
	return pcg, rand.New(pcg)
}

// newHome is body 1, without its Nav.
func newHome(cfg Config, rng *rand.Rand) *Body {
	t, airSeed := cfg.home(rng)
	b := &Body{ID: 1, Radius: t.Radius, Terrain: t, Orbit: homeOrbit(cfg), Atmosphere: homeAtmosphere(airSeed, 1)}
	if cfg.Planet == nil {
		return b
	}
	s := cfg.Planet.Fit()
	b.Look, b.Atmosphere = lookOf(&s), airOf(s.Kind, s.Knobs.Heat, airSeed, 1)
	if s.Around > 0 && s.Around > cfg.bodies() { // nothing is there: the sun
		s.Around = 0
	}
	if s.Around > 0 || cfg.Sun && s.Orbit != 0 {
		b.Orbit = designedOrbit(&s, 0, HomeOrbitPhase)
	}
	return b
}

// Preview is the home planet New(cfg) would make, without making the world,
// and what CheckHome says about it.
//
// It takes around 50 ms, up to most of a second for four players on a large
// planet, so a screen that calls it while a slider moves does so on the side.
func Preview(cfg Config) (protocol.TerrainData, error) {
	_, rng := newRNG(cfg.Seed)
	b := newHome(cfg, rng)
	if err := checkMetal(cfg, b.Terrain); err != nil { // the search for starts would be long and in vain
		return terrainData(b), err
	}
	return terrainData(b), checkHome(cfg, b.Terrain, startCells(rng, b.Terrain, cfg.Players, nil))
}

// CheckHome says why a match on w's home planet wouldn't work, in words for
// the player, or nil. It is for designed planets, before the first Step. The
// answer is for this seed and this number of players: near the most water a
// planet can have, one seed can find starts where another doesn't.
func (w *World) CheckHome() error {
	pl := w.Bodies[0].Terrain
	var starts []int32
	for _, s := range w.starts {
		if s != (mathx.Vec3{}) {
			starts = append(starts, pl.CellAt(s))
		}
	}
	return checkHome(w.cfg, pl, starts)
}

// What CheckHome asks for. A smaller planet or less metal fails these before
// it breaks anything else.
const (
	checkNear = 2 // metal spots every player needs next to the start ...
	checkLand = 4 // ... and, for each player, on the landmass they share
)

var errMetal = errors.New("there is not enough metal in reach for everyone: try more metal or less water")

// checkMetal is the part of checkHome that needs no starts: the Spec's own
// numbers, and whether a designed planet has metal for everyone at all.
func checkMetal(cfg Config, pl *planet.Planet) error {
	if cfg.Planet == nil {
		return nil
	}
	if err := cfg.Planet.Check(); err != nil {
		return err
	}
	if len(pl.MetalSpots) < checkLand*cfg.Players || len(pl.MetalClusters) < cfg.Players {
		return errMetal
	}
	return nil
}

func checkHome(cfg Config, pl *planet.Planet, starts []int32) error {
	if err := checkMetal(cfg, pl); err != nil {
		return err
	}
	if len(starts) < cfg.Players {
		return errors.New("there is not enough land for everyone to start on: try less water")
	}
	if cfg.Players < 2 {
		return nil // nobody to be fair to: the start is any open ground
	}
	comp := landComponents(pl)
	reach := 0 // spots on the landmass of the first start
	for _, m := range pl.MetalSpots {
		if comp[m] == comp[starts[0]] {
			reach++
		}
	}
	for i, s := range starts {
		if comp[s] != comp[starts[0]] {
			return errors.New("the players would start on separate islands: try less water or another seed")
		}
		for _, o := range starts[:i] {
			if float64(pl.Cells[s].AngleTo(pl.Cells[o])*pl.Radius) < 2*spawnClose {
				return errors.New("the players would start too close together: try a larger planet or less water")
			}
		}
	}
	for _, s := range starts {
		near := 0
		for _, m := range pl.MetalSpots {
			if comp[m] == comp[s] && float64(pl.Cells[m].AngleTo(pl.Cells[s])*pl.Radius) <= spawnClose {
				near++
			}
		}
		if near < checkNear || reach < checkLand*len(starts) {
			return errMetal
		}
	}
	return nil
}
