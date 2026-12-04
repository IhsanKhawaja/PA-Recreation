package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Strategic icons (I1). Every def has a simple 2D icon: the shape says what
// class it is, the glyph inside says what it does. The pure parts (specs,
// zoom threshold, pixel sizes) are here; strategicicondraw.go draws them.

// iconShape is the outline of a strategic icon: one per class.
type iconShape uint8

const (
	shapeCircle   iconShape = iota // bots
	shapeSquare                    // vehicles
	shapeTriangle                  // air
	shapeHull                      // naval (boat hull)
	shapeRing                      // orbital
	shapeHexagon                   // structures
	shapePlate                     // storage structures
)

// iconGlyph is the white symbol inside an icon: one per role.
type iconGlyph uint8

const (
	glyphDot iconGlyph = iota
	glyphPlus
	glyphArrow
	glyphDoubleBar
	glyphBar
	glyphDotArc
	glyphUpChevron
	glyphFactoryBot
	glyphFactoryVehicle
	glyphFactoryAir
	glyphFactoryNaval
	glyphM
	glyphBolt
	glyphBarrel
	glyphBattery
	glyphCrosshair
	glyphStar
	glyphDownArrow
	glyphQuestion // fallback for defs without a table entry
)

// iconSpec is what an icon looks like.
type iconSpec struct {
	Shape iconShape
	Glyph iconGlyph
}

// iconSpecs is the icon of every def in sim/defs (a test checks none is missing).
var iconSpecs = map[protocol.DefID]iconSpec{
	defs.Commander: {shapeCircle, glyphStar},

	defs.MetalExtractor:  {shapeHexagon, glyphM},
	defs.EnergyPlant:     {shapeHexagon, glyphBolt},
	defs.DefenseTurret:   {shapeHexagon, glyphCrosshair},
	defs.AATurret:        {shapeHexagon, glyphArrow}, // the orbital launcher took the chevron (I2)
	defs.MetalStorage:    {shapePlate, glyphBarrel},
	defs.EnergyStorage:   {shapePlate, glyphBattery},
	defs.BotFactory:      {shapeHexagon, glyphFactoryBot},
	defs.VehicleFactory:  {shapeHexagon, glyphFactoryVehicle},
	defs.AirFactory:      {shapeHexagon, glyphFactoryAir},
	defs.NavalFactory:    {shapeHexagon, glyphFactoryNaval},
	defs.OrbitalLauncher: {shapeHexagon, glyphUpChevron},

	defs.BotFabricator: {shapeCircle, glyphPlus},
	defs.BotRaider:     {shapeCircle, glyphBar},
	defs.BotHeavy:      {shapeCircle, glyphDoubleBar},

	defs.VehicleFabricator: {shapeSquare, glyphPlus},
	defs.VehicleAA:         {shapeSquare, glyphUpChevron},
	defs.VehicleTank:       {shapeSquare, glyphBar},

	defs.AirFabricator: {shapeTriangle, glyphPlus},
	defs.AirFighter:    {shapeTriangle, glyphArrow},
	defs.AirBomber:     {shapeTriangle, glyphDownArrow},

	defs.NavalFabricator: {shapeHull, glyphPlus},
	defs.NavalFrigate:    {shapeHull, glyphArrow},
	defs.NavalDestroyer:  {shapeHull, glyphDotArc},

	defs.OrbitalFighter: {shapeRing, glyphUpChevron},
	defs.OrbitalLaser:   {shapeRing, glyphCrosshair},
	defs.OrbitalLander:  {shapeRing, glyphDot},
}

// iconSpecFor is d's icon; a def without an entry (a new unit nobody has
// drawn yet) gets its class shape and a "?" mark.
func iconSpecFor(d protocol.DefInfo) iconSpec {
	if s, ok := iconSpecs[d.ID]; ok {
		return s
	}
	switch {
	case d.Kind == protocol.DefStructure:
		return iconSpec{shapeHexagon, glyphQuestion}
	case d.Layer == protocol.LayerAir:
		return iconSpec{shapeTriangle, glyphQuestion}
	case d.Layer == protocol.LayerNaval:
		return iconSpec{shapeHull, glyphQuestion}
	case d.Layer == protocol.LayerOrbital:
		return iconSpec{shapeRing, glyphQuestion}
	case d.Chassis == protocol.ChassisSphere:
		return iconSpec{shapeCircle, glyphQuestion}
	}
	return iconSpec{shapeSquare, glyphQuestion}
}

// Zoom thresholds, in body radii of camera distance. Icon view starts a
// little before CAM1's system view (planetEnterZoom) and ends lower than it
// starts, so hovering at the edge does not flicker.
const (
	iconEnterZoom = 4.5
	iconExitZoom  = 3.9
)

// Icon view trigger (AT1): icons switch on where the zoom tilt (CAM5) reaches
// iconTiltDeg (90% top-down), derived from the same curve as the camera, and
// off again iconBandFrac of the tilt range's distance span closer in.
const (
	iconTiltDeg  = 9.0
	iconBandFrac = 0.03
)

// iconCurveMaxTilt is the closest-zoom tilt the icon trigger was tuned on
// (before CAM6 raised maxTilt to 85 degrees); the trigger keeps its own curve.
const iconCurveMaxTilt = 80 * math.Pi / 180

// iconTriggerReach (I3): icons appear this many times as far out from the
// closest zoom as before.
const iconTriggerReach = 2.3

// iconTriggerDist is the camera distance at which zoomTilt (base tilt,
// no offset) equals iconTiltDeg, for a camera zooming from minDist to
// farDist. 0 if the range is empty or farDist is unknown.
func iconTriggerDist(minDist, farDist float64) float64 {
	if farDist <= minDist {
		return 0
	}
	want := iconTiltDeg * math.Pi / 180
	z := math.Sqrt(math.Max(0, (want-defaultTilt)/(iconCurveMaxTilt-defaultTilt)))
	return farDist - float64(z*(farDist-minDist))
}

// iconTriggerScale (AT2) moves the icon trigger further out: the trigger
// altitude above the surface is this many times the 9-degree tilt altitude.
const iconTriggerScale = 1.35

// scaleIconTrigger returns trig moved out so its altitude above the surface
// (trig - radius) is iconTriggerScale times larger. 0 stays 0.
func scaleIconTrigger(trig, radius float64) float64 {
	if trig <= 0 {
		return 0
	}
	return radius + float64(iconTriggerScale*(trig-radius))
}

// nextIconMode applies the thresholds with hysteresis. dist and radius are
// the planet camera's distance (from the body center) and the focused body's
// radius; trigger is iconTriggerDist (0 = use the old zoom thresholds).
// band is the hysteresis in distance units.
func nextIconMode(on bool, dist, radius, trigger, band float64) bool {
	if radius <= 0 {
		return false
	}
	if trigger > 0 {
		if on {
			return dist >= trigger-band
		}
		return dist >= trigger
	}
	if on {
		return dist > iconExitZoom*radius
	}
	return dist >= iconEnterZoom*radius
}

// iconAlphaScale makes icons slightly see-through.
const iconAlphaScale = 0.9

// iconAlpha applies iconAlphaScale to an alpha value.
func iconAlpha(a uint8) uint8 { return uint8(float64(a) * iconAlphaScale) }

// Icon size (AT1): a world-object-like size that shrinks with distance to the
// camera, clamped so far icons stay readable. iconSizeNumer / distance is the
// unit icon's pixel side; structures and the commander are larger. All
// icon-size constants live here.
const (
	iconSizeNumer   = 16000.0 // unit icon px * camera distance (world units)
	iconMinPx       = 9.0
	iconMaxPx       = 28.0
	iconStructScale = 1.25
	iconCmdrScale   = 1.4
)

// iconScreenPx is the side of d's icon on screen for an object dist away
// from the camera.
func iconScreenPx(d protocol.DefInfo, dist float64) float64 {
	px := iconSizeNumer / math.Max(dist, 1)
	switch {
	case d.ID == defs.Commander:
		px *= iconCmdrScale
	case d.Kind == protocol.DefStructure:
		px *= iconStructScale
	}
	return math.Max(iconMinPx, math.Min(iconMaxPx, px))
}

// reachIconTrigger (I3) stretches trig's distance from minDist by iconTriggerReach.
func reachIconTrigger(trig, minDist float64) float64 {
	if trig <= 0 {
		return 0
	}
	return minDist + float64(iconTriggerReach*(trig-minDist))
}
