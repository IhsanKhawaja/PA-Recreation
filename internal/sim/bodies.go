package sim

import (
	"math"
	"math/rand/v2"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Second body (Phase 3, T7a): a smaller moon in a circular orbit around the
// home planet (body 1). Its size and orbit are derived from the home planet's
// radius so a test config with a small planet gets a proportionally small moon.
const (
	MoonID              protocol.BodyID = 2
	MoonRadiusFactor                    = 0.5  // moon radius / home radius
	MoonOrbitFactor                     = 4.0  // orbit radius (center to center) / home radius
	MoonPeriodTicks                     = 7200 // one orbit = 6 minutes of game time
	MoonInclination                     = 0.3  // orbit plane tilt from the home equator (XZ plane), radians
	MoonWaterFraction                   = 0.2
	MoonMetalSpots                      = 10
	moonSeedSalt                        = 0x6D6F6F6E5F543761 // "moon_T7a": the moon's RNG stream, independent of the world RNG
	moonSeedSalt2                       = 0xC2B2AE3D27D4EB4F
	moonMinSubdiv                       = 2
	moonSubdivBelowHome                 = 1 // half the radius at one level less keeps the home planet's cell size
	moonMinFreq                         = 4
)

// HomeAtmosphere is the home planet's air shell (AT1): a thin blue layer.
// The moon has none (zero value). Render-only: the sim never reads it, so it
// is not part of Hash().
var HomeAtmosphere = protocol.Atmosphere{
	Height:  0.06,
	Density: 0.85,
	Color:   mathx.V3(0.35, 0.62, 1.0),
}

// moonFreq is the moon's geodesic frequency for a home frequency (T1): half,
// rounded up, so at half the radius the moon keeps the home cell size
// (45 → 23: 5292 cells). 0 stays 0 (Subdiv is used).
func moonFreq(home int) int {
	if home <= 0 {
		return 0
	}
	return max((home+1)/2, moonMinFreq)
}

// The sun (S1) sits at the system origin. It is not a Body: nothing lives on
// it or targets it, it only anchors the home planet's orbit and the client's
// lighting. With Config.Sun the home planet orbits it slowly; the moon keeps
// its orbit around the home planet, so it follows along.
const (
	HomeOrbitFactor = 24.0  // home orbit radius (sun to planet center) / home radius
	HomePeriodTicks = 36000 // one year = 30 minutes of game time
	HomeOrbitPhase  = -2.34 // angle at tick 0, radians: the sun starts where the client's old fixed light came from
)

// homeOrbit is body 1's orbit around the sun, or nil without Config.Sun.
// Parent 0 means the system origin (see updateBodies).
func homeOrbit(cfg Config) *Orbit {
	if !cfg.Sun {
		return nil
	}
	return &Orbit{
		Radius:      float64(cfg.PlanetRadius * HomeOrbitFactor),
		PeriodTicks: HomePeriodTicks,
		Phase:       HomeOrbitPhase,
	}
}

// Orbit is a circular orbit around a parent body. Position and velocity are a
// pure function of the tick (no accumulated floats, so no drift): see At.
type Orbit struct {
	Parent      protocol.BodyID // 0 = the sun at the system origin
	Radius      float64         // center to center
	PeriodTicks uint64
	Phase       float64 // angle at tick 0, radians
	Inclination float64 // tilt of the orbit plane about the X axis, radians
}

// At returns the position and velocity relative to the parent at tick.
// In the orbit plane the body is at angle θ = Phase + 2π·(tick mod period)/period;
// the plane is the XZ plane tilted by Inclination about X.
func (o Orbit) At(tick uint64) (pos, vel mathx.Vec3) {
	period := max(o.PeriodTicks, 1)
	theta := o.Phase + 2*math.Pi*float64(tick%period)/float64(period)
	omega := 2 * math.Pi / (float64(period) * TickDT) // rad/s
	c, s := mathx.Cos(theta), mathx.Sin(theta)
	ci, si := mathx.Cos(o.Inclination), mathx.Sin(o.Inclination)
	pos = mathx.V3(float64(o.Radius*c), float64(o.Radius*s*si), float64(o.Radius*s*ci))
	vel = mathx.V3(-s, float64(c*si), float64(c*ci)).Scale(float64(o.Radius * omega))
	return pos, vel
}

// newMoon generates the second body from cfg. It draws from its own RNG,
// seeded from cfg.Seed, so turning the moon on or off leaves the home planet,
// the spawns and every later world RNG draw unchanged.
func newMoon(cfg Config) *Body {
	rng := rand.New(rand.NewPCG(cfg.Seed^moonSeedSalt, cfg.Seed*moonSeedSalt2+1))
	radius := float64(cfg.PlanetRadius * MoonRadiusFactor)
	t := planet.Generate(rng, planet.Params{
		Radius:        radius,
		Subdiv:        max(cfg.Subdiv-moonSubdivBelowHome, moonMinSubdiv),
		Freq:          moonFreq(cfg.Freq),
		WaterFraction: MoonWaterFraction,
		MetalSpots:    MoonMetalSpots,
	})
	return &Body{
		ID:      MoonID,
		Radius:  radius,
		Terrain: t,
		Nav:     nav.FromPlanet(t),
		Orbit: &Orbit{
			Parent:      1,
			Radius:      float64(cfg.PlanetRadius * MoonOrbitFactor),
			PeriodTicks: MoonPeriodTicks,
			Phase:       float64(rng.Float64() * 2 * math.Pi),
			Inclination: MoonInclination,
		},
	}
}

// updateBodies moves every body for the current tick. Orbiting bodies are
// placed from their orbit formula relative to their parent (parent 0 = the
// sun at the origin); others integrate
// their velocity. Bodies are sorted by ID and a parent always has a lower ID
// than its satellites, so a parent is already updated when its moon is.
func (w *World) updateBodies(integrate bool) {
	for _, b := range w.Bodies {
		if b.Orbit == nil {
			if integrate {
				b.Pos = b.Pos.Add(b.Vel.Scale(TickDT))
			}
			continue
		}
		pos, vel := b.Orbit.At(w.tick)
		if p := w.Body(b.Orbit.Parent); p != nil {
			pos, vel = pos.Add(p.Pos), vel.Add(p.Vel)
		}
		b.Pos, b.Vel = pos, vel
	}
}
