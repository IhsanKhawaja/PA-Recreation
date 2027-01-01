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
			MinClusters:   minClusters(min(cfg.people(), spawnMaxFair)),
			Cliffs:        cfg.Cliffs,
		})
		if cfg.people() > spawnMaxFair {
			pl.FillMetal(rand.New(rand.NewPCG(cfg.Seed^fillSalt, cfg.Seed)), minClusters(cfg.people()), fillSize(pl), nil)
		}
		return pl, cfg.Seed
	}
	s := cfg.Planet.Fit() // a caller that skipped CheckHome still gets a planet
	rng := groundRNG(&s, true)
	pl := planet.Generate(rng, groundOf(&s, cfg.Cliffs)) // with metal as designed, for up to spawnMaxFair players
	if cfg.people() > spawnMaxFair && len(pl.Landings) < cfg.Players {
		pl.FillMetal(rng, minClusters(cfg.people()), fillSize(pl), s.Stamps.All())
	}
	return pl, s.Seed
}

// groundOf is what the ground of s is like, with cells as large as everywhere.
func groundOf(s *planetspec.Spec, cliffs bool) planet.Params {
	p := planet.Params{
		Radius:        s.Radius,
		Freq:          max(int(math.Ceil(float64(float64(DefaultFreq*s.Radius)/usualRadius))), moonMinFreq),
		WaterFraction: s.Water,
		MetalSpots:    s.Metal,
		Relief:        s.Relief,
		Cliffs:        cliffs,
		Kind:          s.Kind,
		Shape:         shapeOf(s.Knobs),
		Stamps:        s.Stamps.All(),
		Parts:         s.Parts,
		Depth:         s.Knobs.Depth,
	}
	if s.Kind.Gas() {
		p.Freq = gasFreq
	}
	return p
}

// pictureFreq is how fine the cells of a Picture are at most.
const pictureFreq = 32

// Picture is s as it looks from far away, and where on its orbit a match finds it, in degrees.
// It is body 1 of its system if home. Making it takes a few hundredths of a second.
func Picture(s planetspec.Spec, home bool) (protocol.TerrainData, float64) {
	b := &Body{ID: 2}
	if home {
		s, b.ID = s.Fit(), 1
	} else {
		s = s.FitMoon()
	}
	p := groundOf(&s, true)
	p.Freq = min(p.Freq, pictureFreq)
	rng := groundRNG(&s, home)
	b.Radius, b.Terrain, b.Look = s.Radius, planet.Generate(rng, p), lookOf(&s)
	phase := float64(HomeOrbitPhase)
	if !home {
		phase = float64(float64(rng.Float64()*2) * math.Pi) // as in designedMoon
	}
	if s.Angle != 0 {
		phase = float64(s.Angle * (math.Pi / 180))
	}
	if s.Kind.HasAir() {
		b.Atmosphere = airOf(s.Kind, s.Knobs.Heat, s.Seed, b.ID)
	}
	deg := float64(phase * (180 / math.Pi))
	return terrainData(b), deg - float64(360*math.Floor(deg/360))
}

// groundRNG is what the ground of s is made from: home planets and moons with the same seed are
// not alike, and one that became the other keeps the ground it had.
func groundRNG(s *planetspec.Spec, home bool) *rand.Rand {
	if home != s.Moved {
		return rand.New(rand.NewPCG(s.Seed, s.Seed^0x9E3779B97F4A7C15))
	}
	return rand.New(rand.NewPCG(s.Seed^moonSeedSalt, s.Seed*moonSeedSalt2+1))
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
	return max(size, pl.ClusterSize())
}

func shapeOf(k planetspec.Knobs) planet.Shape {
	return planet.Shape{Rough: k.Rough, Scale: k.Scale, Plateaus: k.Plateaus, Ravines: k.Ravines, Craters: k.Craters, Clumps: k.Clumps}
}

func lookOf(s *planetspec.Spec) protocol.TerrainLook {
	return protocol.TerrainLook{Kind: s.Kind, Heat: s.Knobs.Heat, Wet: s.Knobs.Wet, Trees: s.Knobs.Trees}
}

// moons are the designed satellites (PD-3), as many as a world can have.
func (cfg Config) moons() []planetspec.Moon {
	return cfg.Moons[:min(len(cfg.Moons), planetspec.MaxMoons)]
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
func designedMoon(m planetspec.Moon, cfg Config, id protocol.BodyID) *Body {
	m = m.FitMoon()
	rng := groundRNG(&m, false)
	t := planet.Generate(rng, groundOf(&m, cfg.Cliffs))
	fillStarts(t, &m, cfg) // startplanets.go
	b := &Body{
		ID:      id,
		Name:    m.Called,
		Radius:  m.Radius,
		Terrain: t,
		Nav:     nav.FromPlanet(t),
		Look:    lookOf(&m),
		Orbit:   designedOrbit(&m, 1, float64(float64(rng.Float64()*2)*math.Pi)),
		Engines: m.Engines,
	}
	if m.Kind.HasAir() {
		b.Atmosphere = airOf(m.Kind, m.Knobs.Heat, m.Seed, id)
	}
	return b
}

// designedOrbit is where s says it circles, which is usual if it doesn't say.
func designedOrbit(s *planetspec.Spec, usual protocol.BodyID, phase float64) *Orbit {
	o := &Orbit{Parent: usual, Radius: s.Orbit, Phase: phase, Inclination: float64(s.Tilt * (math.Pi / 180)), Back: s.Back}
	if s.Angle != 0 {
		o.Phase = float64(s.Angle * (math.Pi / 180))
	}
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
	b := newSatellite(cfg, id)
	td := terrainData(b)
	if m := cfg.moons(); int(id)-2 < len(m) {
		if n := roomOn(&m[id-2], cfg.Players); n > 0 { // as in placesFor, if all of them want to
			teams := checkTeams(cfg.Teams, cfg.Players)
			if teams == nil {
				teams = make([]uint8, cfg.Players)
			}
			td.Starts = startsOn(rand.New(rand.NewPCG(cfg.Seed^startSalt, uint64(id))), b.Terrain, n, startSize(cfg), teams)
		}
	}
	return td, true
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
	b.Engines = s.Engines
	b.Name, b.Look, b.Atmosphere = s.Called, lookOf(&s), airOf(s.Kind, s.Knobs.Heat, airSeed, 1)
	if s.Around > 0 && s.Around > cfg.planets() { // nothing is there: the sun
		s.Around = 0
	}
	if s.Around > 0 || cfg.Sun && s.Orbit != 0 {
		b.Orbit = designedOrbit(&s, 0, HomeOrbitPhase)
	} else if b.Orbit != nil { // the usual orbit
		if b.Orbit.Back = s.Back; s.Angle != 0 {
			b.Orbit.Phase = float64(s.Angle * (math.Pi / 180))
		}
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
	td := terrainData(b)
	td.Starts = startCells(rng, b.Terrain, cfg.Players, checkTeams(cfg.Teams, cfg.Players))
	return td, checkHome(cfg, b.Terrain, td.Starts)
}

// CheckHome says why a match on w's home planet wouldn't work, in words for
// the player, or nil. It is for designed planets, before the first Step. The
// answer is for this seed and this number of players: near the most water a
// planet can have, one seed can find starts where another doesn't.
func (w *World) CheckHome() error {
	return checkHome(w.cfg, w.Bodies[0].Terrain, w.firstCells)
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
