package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Atmospheres (AT1). A body with air has an atmosphere whose top is
// Atmosphere.Height × Radius above the base radius. The height is picked per
// seed and body from a hash, not from the world RNG, so it never shifts any
// other random draw. The atmosphere sets the air layer's cruise altitude and
// the orbital layer's altitude on that body; airless bodies (the moon) keep
// the defaults from before AT1.
const (
	AtmoHeightMean   = 0.40 // atmosphere top above the surface, in body radii ...
	AtmoHeightSpread = 0.05 // ... ± this much, picked per seed
	// AirAltitudeFactor: air units cruise this fraction of the atmosphere
	// height above max(ground, sea level), just below the top of the air.
	AirAltitudeFactor = 0.405 // AT2: 45% of the old 0.9
	// OrbitAltitudeFactor: the orbital layer sits this many atmosphere
	// heights above the base radius.
	OrbitAltitudeFactor = 1.125 // AT2: 45% of the old 2.5
	// Camera reference altitudes (AT2): the pre-AT2 layer heights, so the
	// zoom-tilt curve and icon trigger do not move when units fly lower.
	CamAirAltitudeFactor   = 0.9
	CamOrbitAltitudeFactor = 2.5
	camAirMoon             = 70.0               // pre-AT2 airless air altitude
	camOrbitMoonFactor     = 1.3                // pre-AT2 airless orbit radius factor
	atmoSeedSalt           = 0x61746D6F5F415431 // "atmo_AT1"
)

// homeAtmosphere is the air shell of body id for seed: a blue layer whose
// height is AtmoHeightMean ± AtmoHeightSpread.
func homeAtmosphere(seed uint64, id protocol.BodyID) protocol.Atmosphere {
	return protocol.Atmosphere{
		Height:  atmoHeight(seed, id),
		Density: 0.85,
		Color:   mathx.V3(0.35, 0.62, 1.0),
	}
}

// airOf is the air of a planet of kind k (PD-4), as high as any: units fly
// equally high wherever there is air.
func airOf(k protocol.PlanetKind, heat float64, seed uint64, id protocol.BodyID) protocol.Atmosphere {
	if !k.HasAir() {
		return protocol.Atmosphere{}
	}
	a := homeAtmosphere(seed, id)
	switch k {
	case protocol.KindLush:
		a.Color = mathx.V3(0.36, 0.78, 0.86)
	case protocol.KindDesert:
		a.Color, a.Density = mathx.V3(0.95, 0.66, 0.40), 0.7
	case protocol.KindIce:
		a.Color, a.Density = mathx.V3(0.62, 0.82, 1.0), 0.75
	case protocol.KindVolcano:
		a.Color, a.Density = mathx.V3(0.95, 0.38, 0.20), 0.7
	case protocol.KindGas:
		a.Density = 0.6
		if a.Color = mathx.V3(0.95, 0.72, 0.48); heat < -0.4 { // a cold one is blue
			a.Color = mathx.V3(0.42, 0.72, 0.95)
		}
	}
	return a
}

// atmoHeight maps a hash of (seed, id) to AtmoHeightMean ± AtmoHeightSpread.
func atmoHeight(seed uint64, id protocol.BodyID) float64 {
	u := float64(splitmix64(seed^atmoSeedSalt^uint64(id))>>11) / (1 << 53) // [0, 1)
	return AtmoHeightMean + float64(AtmoHeightSpread*(float64(2*u)-1))
}

// splitmix64 is one step of the SplitMix64 mixer: a fixed bijection with good
// avalanche, used to derive per-seed values without touching the world RNG.
func splitmix64(x uint64) uint64 {
	x += 0x9E3779B97F4A7C15
	x = (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	x = (x ^ (x >> 27)) * 0x94D049BB133111EB
	return x ^ (x >> 31)
}

// AirAltitude is the air layer's cruise altitude on b (above max(ground,
// sea level)) for the standard air def, or 0 if b is airless.
func AirAltitude(b *Body) float64 {
	if b == nil || !b.Atmosphere.HasAir() {
		return 0
	}
	return float64(AirAltitudeFactor * float64(b.Atmosphere.Height*b.Radius))
}

// OrbitAltitude is the orbital layer's altitude above b's base radius:
// OrbitAltitudeFactor atmosphere heights, or 0 if b is airless (OrbitRadius
// then falls back to OrbitRadiusFactor).
func OrbitAltitude(b *Body) float64 {
	if b == nil || !b.Atmosphere.HasAir() {
		return 0
	}
	return float64(OrbitAltitudeFactor * float64(b.Atmosphere.Height*b.Radius))
}

// layerAirAltitude is the standard air def's cruise altitude on b: from the
// atmosphere, or defs.AirCruise (as before AT1) on an airless body.
func layerAirAltitude(b *Body) float64 { return cruiseAltitude(defs.Get(defs.AirFighter), b) }

// layerOrbitAltitude is the orbital layer's altitude above b's radius: from
// the atmosphere (OrbitAltitude), or today's OrbitRadius on an airless body.
func layerOrbitAltitude(b *Body) float64 {
	if a := OrbitAltitude(b); a > 0 {
		return a
	}
	return OrbitRadius(b) - b.Radius
}

// cruiseAltitude is how high an air unit of def d flies on b. On a body with
// air, the def's CruiseAltitude is scaled so the standard air def flies at
// AirAltitude (each def keeps its ratio to the others); on an airless body,
// or with no body, it is the def's own CruiseAltitude as before AT1.
func cruiseAltitude(d *defs.Def, b *Body) float64 {
	air := AirAltitude(b)
	if air <= 0 || d.CruiseAltitude <= 0 {
		return d.CruiseAltitude
	}
	return float64(d.CruiseAltitude*air) / defs.AirCruise
}

// camAirAltitude is the air reference altitude for the client camera: the
// pre-AT2 air layer height, independent of how low units fly now.
func camAirAltitude(b *Body) float64 {
	if b == nil || !b.Atmosphere.HasAir() {
		return camAirMoon
	}
	return float64(CamAirAltitudeFactor * float64(b.Atmosphere.Height*b.Radius))
}

// camOrbitAltitude is the orbital reference altitude for the client camera.
func camOrbitAltitude(b *Body) float64 {
	if b == nil || !b.Atmosphere.HasAir() {
		return float64(camOrbitMoonFactor*b.Radius) - b.Radius
	}
	return float64(CamOrbitAltitudeFactor * float64(b.Atmosphere.Height*b.Radius))
}
