package client

import (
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
	shapeDiamond                   // naval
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
	glyphGearBot
	glyphGearVehicle
	glyphGearAir
	glyphGearNaval
	glyphM
	glyphBolt
	glyphBarrel
	glyphBattery
	glyphCrosshair
	glyphStar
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
	defs.MetalStorage:    {shapePlate, glyphBarrel},
	defs.EnergyStorage:   {shapePlate, glyphBattery},
	defs.BotFactory:      {shapeHexagon, glyphGearBot},
	defs.VehicleFactory:  {shapeHexagon, glyphGearVehicle},
	defs.AirFactory:      {shapeHexagon, glyphGearAir},
	defs.NavalFactory:    {shapeHexagon, glyphGearNaval},
	defs.OrbitalLauncher: {shapeHexagon, glyphUpChevron},

	defs.BotFabricator: {shapeCircle, glyphPlus},
	defs.BotRaider:     {shapeCircle, glyphArrow},
	defs.BotHeavy:      {shapeCircle, glyphDoubleBar},

	defs.VehicleFabricator: {shapeSquare, glyphPlus},
	defs.VehicleScout:      {shapeSquare, glyphArrow},
	defs.VehicleTank:       {shapeSquare, glyphBar},

	defs.AirFabricator: {shapeTriangle, glyphPlus},
	defs.AirFighter:    {shapeTriangle, glyphUpChevron},
	defs.AirBomber:     {shapeTriangle, glyphDotArc},

	defs.NavalFabricator: {shapeDiamond, glyphPlus},
	defs.NavalFrigate:    {shapeDiamond, glyphArrow},
	defs.NavalDestroyer:  {shapeDiamond, glyphDotArc},

	defs.OrbitalFighter: {shapeRing, glyphUpChevron},
	defs.OrbitalLaser:   {shapeRing, glyphCrosshair},
	defs.OrbitalLander:  {shapeRing, glyphDot},
}

// iconSpecFor is d's icon; defs without an entry (client-only fakes) get
// their class shape and a plain dot.
func iconSpecFor(d protocol.DefInfo) iconSpec {
	if s, ok := iconSpecs[d.ID]; ok {
		return s
	}
	switch {
	case d.Kind == protocol.DefStructure:
		return iconSpec{shapeHexagon, glyphDot}
	case d.Layer == protocol.LayerAir:
		return iconSpec{shapeTriangle, glyphDot}
	case d.Layer == protocol.LayerNaval:
		return iconSpec{shapeDiamond, glyphDot}
	case d.Layer == protocol.LayerOrbital:
		return iconSpec{shapeRing, glyphDot}
	case d.Chassis == protocol.ChassisSphere:
		return iconSpec{shapeCircle, glyphDot}
	}
	return iconSpec{shapeSquare, glyphDot}
}

// Zoom thresholds, in body radii of camera distance. Icon view starts a
// little before CAM1's system view (planetEnterZoom) and ends lower than it
// starts, so hovering at the edge does not flicker.
const (
	iconEnterZoom = 4.5
	iconExitZoom  = 3.9
)

// iconExitFrac (AT1): icon view starts when the camera's altitude above
// the surface reaches the body's air-layer altitude, and ends below this
// fraction of it, so hovering at the edge does not flicker.
const iconExitFrac = 0.9

// nextIconMode applies the thresholds with hysteresis. dist and radius are
// the planet camera's distance (from the body center) and the focused body's
// radius; airAlt is the body's air altitude (TerrainData.AirAltitude). With
// airAlt 0 the old zoom thresholds apply.
func nextIconMode(on bool, dist, radius, airAlt float64) bool {
	if radius <= 0 {
		return false
	}
	if airAlt > 0 {
		alt := dist - radius
		if on {
			return alt >= float64(iconExitFrac*airAlt)
		}
		return alt >= airAlt
	}
	if on {
		return dist > iconExitZoom*radius
	}
	return dist >= iconEnterZoom*radius
}

// iconSizeScale shrinks every icon: they were 26/32/34 px, now 33% of that.
// If ~9 px reads too small, this is the one line to change.
const iconSizeScale = 0.33

// iconAlphaScale makes icons slightly see-through.
const iconAlphaScale = 0.9

// iconAlpha applies iconAlphaScale to an alpha value.
func iconAlpha(a uint8) uint8 { return uint8(float64(a) * iconAlphaScale) }

// Base icon sizes on screen, in pixels before iconSizeScale: constant at every zoom.
const (
	iconUnitPx      = 26.0
	iconStructurePx = 32.0
	iconCommanderPx = 34.0
)

// iconScreenPx is the side of d's icon on screen.
func iconScreenPx(d protocol.DefInfo) float64 {
	switch {
	case d.ID == defs.Commander:
		return iconCommanderPx * iconSizeScale
	case d.Kind == protocol.DefStructure:
		return iconStructurePx * iconSizeScale
	}
	return iconUnitPx * iconSizeScale
}
