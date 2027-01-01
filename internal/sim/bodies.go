package sim

import (
	"math"
	"math/rand/v2"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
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
	Back        bool    // it goes around the other way
	still       bool    // it stands where it is at tick 0 (crossing.go)
	Node        float64 // and then turned this far about the Y axis, radians: only for bodies that came out of their first orbit (ram.go)
}

// At returns the position and velocity relative to the parent at tick.
// In the orbit plane the body is at angle θ = Phase + 2π·(tick mod period)/period;
// the plane is the XZ plane tilted by Inclination about X. With Back it is Phase minus that.
func (o Orbit) At(tick uint64) (pos, vel mathx.Vec3) {
	if o.still {
		pos, _ = o.atAngle(o.Phase)
		return pos, mathx.Vec3{}
	}
	period := max(o.PeriodTicks, 1)
	return o.atAngle(o.Phase + o.way(2*math.Pi*float64(tick%period)/float64(period)))
}

// at is At for a time between two ticks.
func (o Orbit) at(tick float64) (pos, vel mathx.Vec3) {
	period := float64(max(o.PeriodTicks, 1))
	return o.atAngle(o.Phase + o.way(float64(2*math.Pi*math.Mod(tick, period))/period))
}

// way is v, or against it if o goes around the other way.
func (o Orbit) way(v float64) float64 {
	if o.Back {
		return -v
	}
	return v
}

func (o Orbit) atAngle(theta float64) (pos, vel mathx.Vec3) {
	period := max(o.PeriodTicks, 1)
	omega := o.way(2 * math.Pi / (float64(period) * TickDT)) // rad/s
	c, s := mathx.Cos(theta), mathx.Sin(theta)
	ci, si := mathx.Cos(o.Inclination), mathx.Sin(o.Inclination)
	pos = mathx.V3(float64(o.Radius*c), float64(o.Radius*s*si), float64(o.Radius*s*ci))
	vel = mathx.V3(-s, float64(c*si), float64(c*ci)).Scale(float64(o.Radius * omega))
	if o.Node != 0 {
		cn, sn := mathx.Cos(o.Node), mathx.Sin(o.Node)
		turn := func(v mathx.Vec3) mathx.Vec3 {
			return mathx.V3(float64(v.X*cn)+float64(v.Z*sn), v.Y, float64(v.Z*cn)-float64(v.X*sn))
		}
		pos, vel = turn(pos), turn(vel)
	}
	return pos, vel
}

// satellite is the plan for a body in orbit around the home planet (MP-1).
// Sizes and distances are in home radii.
type satellite struct {
	radius, orbit float64
	period        uint64  // ticks
	inclination   float64 // radians
	water         float64
	spots         int
	salt          uint64 // its RNG stream, independent of the world RNG
}

// satellites are the bodies a world can have besides the home planet, by ID:
// the moon is body 2. The farther ones are worth the longer flight: a small
// dry world with as much metal as the moon on half the ground, and a large
// one with the most.
var satellites = [...]satellite{
	{MoonRadiusFactor, MoonOrbitFactor, MoonPeriodTicks, MoonInclination, MoonWaterFraction, MoonMetalSpots, moonSeedSalt},
	{0.35, 8, 14400, -0.25, 0, 10, 0x736D616C6C5F4D50},
	{0.6, 12, 24000, 0.12, 0.3, 16, 0x6C617267655F4D50},
}

// UsualBodies is the most bodies a world of the usual ones has (Config.Bodies),
// MaxBodies the most that a designed one can have, asteroids included.
const (
	UsualBodies = 1 + len(satellites)
	MaxBodies   = 1 + planetspec.MaxMoons + planetspec.MaxAsteroids
)

// bodies is how many bodies cfg asks for, the home planet included.
func (cfg Config) bodies() int { return cfg.planets() + cfg.Belt.Fit().Count }

// planets is how many of them there are from the start, all but the asteroids.
func (cfg Config) planets() int {
	if m := cfg.moons(); len(m) > 0 {
		return 1 + len(m)
	}
	n := cfg.Bodies
	if n == 0 && cfg.Moon {
		n = 2
	}
	return min(max(n, 1), UsualBodies)
}

// satFreq is a satellite's geodesic frequency for a home frequency (T1): its
// share of the radius, rounded up, so it keeps the home cell size (45 → 23 for
// the moon: 5292 cells). 0 stays 0 (Subdiv is used).
func satFreq(home int, radius float64) int {
	if home <= 0 {
		return 0
	}
	return max(int(math.Ceil(float64(float64(home)*radius))), moonMinFreq)
}

// newSatellite generates body id (2 and up) from cfg. It draws from its own
// RNG, seeded from cfg.Seed, so the number of bodies leaves the home planet,
// the other bodies, the spawns and every later world RNG draw unchanged.
func newSatellite(cfg Config, id protocol.BodyID) *Body {
	if i := int(id) - cfg.planets() - 1; i >= 0 {
		return newAsteroid(cfg, i)
	}
	if m := cfg.moons(); len(m) > 0 {
		return designedMoon(m[id-2], cfg, id) // designed.go
	}
	s := satellites[id-2]
	rng := rand.New(rand.NewPCG(cfg.Seed^s.salt, cfg.Seed*moonSeedSalt2+1))
	radius := float64(cfg.PlanetRadius * s.radius)
	t := planet.Generate(rng, planet.Params{
		Radius:        radius,
		Subdiv:        max(cfg.Subdiv-moonSubdivBelowHome, moonMinSubdiv),
		Freq:          satFreq(cfg.Freq, s.radius),
		WaterFraction: s.water,
		MetalSpots:    s.spots,
		Cliffs:        cfg.Cliffs,
	})
	return &Body{
		ID:      id,
		Radius:  radius,
		Terrain: t,
		Nav:     nav.FromPlanet(t),
		Look:    protocol.TerrainLook{Kind: protocol.KindMoon},
		Orbit: &Orbit{
			Parent:      1,
			Radius:      float64(cfg.PlanetRadius * s.orbit),
			PeriodTicks: s.period,
			Phase:       float64(rng.Float64() * 2 * math.Pi),
			Inclination: s.inclination,
		},
	}
}

// updateBodies moves every body for the current tick. Orbiting bodies are
// placed from their orbit formula relative to their parent (parent 0 = the
// sun at the origin); others integrate their velocity. A designed planet can
// circle one with a higher ID, so parents are placed first, whatever theirs.
func (w *World) updateBodies(integrate bool) {
	places := w.placeBodies(nil, w.tick, integrate)
	for i, b := range w.Bodies {
		b.Pos, b.Vel = places[i].pos, places[i].vel
	}
}

// bodyPlace is where a body is, and how fast it moves.
type bodyPlace struct{ pos, vel mathx.Vec3 }

// placeBodies appends where every body is at a tick to dst. One without an orbit is where
// it is now, or a tick further on.
func (w *World) placeBodies(dst []bodyPlace, tick uint64, integrate bool) []bodyPlace {
	var done [MaxBodies + 1]bool // by place in w.Bodies
	from := len(dst)
	for _, b := range w.Bodies {
		dst = append(dst, bodyPlace{b.Pos, b.Vel})
	}
	at := dst[from:]
	var place func(i int)
	place = func(i int) {
		if done[i] {
			return
		}
		done[i] = true // before the parent's turn, so that a ring of them would end too
		b := w.Bodies[i]
		if b.Orbit == nil && b.ram == nil {
			if integrate {
				at[i].pos = b.Pos.Add(b.Vel.Scale(TickDT))
			}
			return
		}
		pos, vel := b.Pos, b.Vel
		if b.Orbit != nil {
			pos, vel = b.Orbit.At(tick)
			if b.loose {
				pos, vel = b.around(tick)
			}
			for j, p := range w.Bodies {
				if p.ID == b.Orbit.Parent {
					place(j)
					pos, vel = pos.Add(at[j].pos), vel.Add(at[j].vel)
					break
				}
			}
		}
		if b.ram != nil { // ram.go
			j := w.bodyIndex(b.ram.to)
			place(j)
			pos = b.ram.At(pos, at[j].pos, b.ram.Done(float64(tick)))
			vel = pos.Sub(w.posAt(i, tick-1)).Scale(TickRate)
			if tick <= b.ram.Start {
				vel = b.Vel
			}
		}
		at[i] = bodyPlace{pos, vel}
	}
	for i := range w.Bodies {
		place(i)
	}
	return dst
}
