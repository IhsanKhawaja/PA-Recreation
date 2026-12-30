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
	glyphFactoryOrbital
	glyphM
	glyphBolt
	glyphBarrel
	glyphBattery
	glyphCrosshair
	glyphStar
	glyphDownArrow
	glyphRadar        // two arcs over a dot
	glyphMortar       // a dot at the end of an arc
	glyphFlame        // a drop of fire
	glyphGate         // two arrows passing each other
	glyphCrown        // titans
	glyphCargo        // a box under a clamp
	glyphEye          // scouts
	glyphBurst        // blows itself up
	glyphWrench       // heals
	glyphFactoryBotUp // a bot on its way up
	glyphJam          // hides from radar
	glyphTorpedo      // an arrow through a wave
	glyphRank         // two chevrons: next after the commander
	glyphQuestion     // fallback for defs without a table entry
)

// iconSpec is what an icon looks like.
type iconSpec struct {
	Shape iconShape
	Glyph iconGlyph
	Adv   bool // second tier: a double border
}

// iconSpecs is the icon of every def in sim/defs (a test checks none is missing).
var iconSpecs = map[protocol.DefID]iconSpec{
	defs.Commander: {Shape: shapeCircle, Glyph: glyphStar},

	defs.MetalExtractor:  {Shape: shapeHexagon, Glyph: glyphM},
	defs.EnergyPlant:     {Shape: shapeHexagon, Glyph: glyphBolt},
	defs.DefenseTurret:   {Shape: shapeHexagon, Glyph: glyphCrosshair},
	defs.AATurret:        {Shape: shapeHexagon, Glyph: glyphArrow}, // the orbital launcher took the chevron (I2)
	defs.Radar:           {Shape: shapeHexagon, Glyph: glyphRadar},
	defs.Artillery:       {Shape: shapeHexagon, Glyph: glyphMortar},
	defs.Teleporter:      {Shape: shapeHexagon, Glyph: glyphGate},
	defs.MetalStorage:    {Shape: shapePlate, Glyph: glyphBarrel},
	defs.EnergyStorage:   {Shape: shapePlate, Glyph: glyphBattery},
	defs.BotFactory:      {Shape: shapeHexagon, Glyph: glyphFactoryBot},
	defs.VehicleFactory:  {Shape: shapeHexagon, Glyph: glyphFactoryVehicle},
	defs.AirFactory:      {Shape: shapeHexagon, Glyph: glyphFactoryAir},
	defs.NavalFactory:    {Shape: shapeHexagon, Glyph: glyphFactoryNaval},
	defs.OrbitalLauncher: {Shape: shapeHexagon, Glyph: glyphUpChevron},

	defs.BotFabricator: {Shape: shapeCircle, Glyph: glyphPlus},
	defs.BotRaider:     {Shape: shapeCircle, Glyph: glyphBar},
	defs.BotHeavy:      {Shape: shapeCircle, Glyph: glyphDoubleBar},

	defs.VehicleFabricator: {Shape: shapeSquare, Glyph: glyphPlus},
	defs.VehicleAA:         {Shape: shapeSquare, Glyph: glyphUpChevron},
	defs.VehicleTank:       {Shape: shapeSquare, Glyph: glyphBar},

	defs.AirFabricator: {Shape: shapeTriangle, Glyph: glyphPlus},
	defs.AirFighter:    {Shape: shapeTriangle, Glyph: glyphArrow},
	defs.AirBomber:     {Shape: shapeTriangle, Glyph: glyphDownArrow},

	defs.NavalFabricator: {Shape: shapeHull, Glyph: glyphPlus},
	defs.NavalFrigate:    {Shape: shapeHull, Glyph: glyphArrow},
	defs.NavalDestroyer:  {Shape: shapeHull, Glyph: glyphDotArc},

	defs.AdvExtractor:      {shapeHexagon, glyphM, true},
	defs.AdvPlant:          {shapeHexagon, glyphBolt, true},
	defs.AdvTurret:         {shapeHexagon, glyphCrosshair, true},
	defs.AdvBotFactory:     {shapeHexagon, glyphFactoryBot, true},
	defs.AdvVehicleFactory: {shapeHexagon, glyphFactoryVehicle, true},

	defs.AdvBotFabricator: {shapeCircle, glyphPlus, true},
	defs.BotAssault:       {shapeCircle, glyphDoubleBar, true},
	defs.BotSniper:        {shapeCircle, glyphCrosshair, true},

	defs.AdvVehicleFabricator: {shapeSquare, glyphPlus, true},
	defs.VehicleAssault:       {shapeSquare, glyphDoubleBar, true},
	defs.VehicleMortar:        {shapeSquare, glyphMortar, true},
	defs.VehicleFlame:         {shapeSquare, glyphFlame, true},

	defs.AdvAATurret:     {shapeHexagon, glyphArrow, true},
	defs.AdvArtillery:    {shapeHexagon, glyphMortar, true},
	defs.AdvAirFactory:   {shapeHexagon, glyphFactoryAir, true},
	defs.AdvNavalFactory: {shapeHexagon, glyphFactoryNaval, true},

	defs.AdvAirFabricator: {shapeTriangle, glyphPlus, true},
	defs.AirGunship:       {shapeTriangle, glyphDoubleBar, true},
	defs.AdvAirFighter:    {shapeTriangle, glyphArrow, true},
	defs.AdvAirBomber:     {shapeTriangle, glyphDownArrow, true},

	defs.AdvNavalFabricator: {shapeHull, glyphPlus, true},
	defs.NavalMissile:       {shapeHull, glyphUpChevron, true},
	defs.NavalBattleship:    {shapeHull, glyphDotArc, true},

	defs.BotTesla:       {Shape: shapeCircle, Glyph: glyphBolt},
	defs.BotAA:          {Shape: shapeCircle, Glyph: glyphUpChevron},
	defs.BotBomb:        {Shape: shapeCircle, Glyph: glyphBurst},
	defs.VehicleRaider:  {Shape: shapeSquare, Glyph: glyphArrow},
	defs.VehicleInferno: {Shape: shapeSquare, Glyph: glyphFlame},
	defs.VehicleScout:   {Shape: shapeSquare, Glyph: glyphEye},
	defs.AirScout:       {Shape: shapeTriangle, Glyph: glyphEye},
	defs.NavalScout:     {Shape: shapeHull, Glyph: glyphBar},
	defs.AdvRadar:       {shapeHexagon, glyphRadar, true},

	defs.OrbitTurret:  {Shape: shapeHexagon, Glyph: glyphDotArc},
	defs.MissileTower: {shapeHexagon, glyphDoubleBar, true},

	defs.NukeLauncher: {shapeHexagon, glyphBurst, true},
	defs.AntiNuke:     {shapeHexagon, glyphUpChevron, true},
	defs.NukeMissile:  {shapeCircle, glyphBurst, true},
	defs.NukeAcross:   {shapeCircle, glyphStar, true},
	defs.Interceptor:  {shapeCircle, glyphUpChevron, true},

	// A titan's frame shows as the titan.
	defs.BotTitan:          {shapeCircle, glyphCrown, true},
	defs.BotTitanFrame:     {shapeCircle, glyphCrown, true},
	defs.VehicleTitan:      {shapeSquare, glyphCrown, true},
	defs.VehicleTitanFrame: {shapeSquare, glyphCrown, true},
	defs.AirTitan:          {shapeTriangle, glyphCrown, true},
	defs.AirTitanFrame:     {shapeTriangle, glyphCrown, true},

	defs.OrbitalTitan:      {shapeRing, glyphCrown, true},
	defs.OrbitalTitanFrame: {shapeRing, glyphCrown, true},

	defs.PlanetBreaker: {shapeHexagon, glyphCrown, true},

	defs.OrbitalFighter: {Shape: shapeRing, Glyph: glyphUpChevron},
	defs.OrbitalLaser:   {Shape: shapeRing, Glyph: glyphCrosshair},
	defs.OrbitalLander:  {Shape: shapeRing, Glyph: glyphDot},

	defs.OrbitalTransport: {Shape: shapeRing, Glyph: glyphCargo},

	defs.OrbitalProbe:    {Shape: shapeRing, Glyph: glyphEye},
	defs.RadarSat:        {Shape: shapeRing, Glyph: glyphRadar},
	defs.AdvRadarSat:     {shapeRing, glyphRadar, true},
	defs.SolarArray:      {Shape: shapeRing, Glyph: glyphBolt},
	defs.OrbitalFab:      {Shape: shapeRing, Glyph: glyphPlus},
	defs.OrbitalFactory:  {Shape: shapeHexagon, Glyph: glyphFactoryOrbital},
	defs.OrbitalPlatform: {shapeHexagon, glyphStar, true},
	defs.Wall:            {Shape: shapePlate, Glyph: glyphBar},
	defs.LightTurret:     {Shape: shapeHexagon, Glyph: glyphBar},
	defs.Jammer:          {shapeHexagon, glyphJam, true},
	defs.VehicleJammer:   {shapeSquare, glyphJam, true},
	defs.VehicleFlak:     {shapeSquare, glyphArrow, true},
	defs.VehicleNuke:     {shapeSquare, glyphBurst, true},
	defs.BotAdjutant:     {Shape: shapeCircle, Glyph: glyphRank},
	defs.NavalCarrier:    {shapeHull, glyphFactoryAir, true},
	defs.Drone:           {Shape: shapeTriangle, Glyph: glyphBar},
	defs.NavalSub:        {Shape: shapeHull, Glyph: glyphTorpedo},
	defs.NavalNukeSub:    {shapeHull, glyphDownArrow, true},
	defs.TorpedoTower:    {Shape: shapeHexagon, Glyph: glyphTorpedo},
	defs.AdvTorpedoTower: {shapeHexagon, glyphTorpedo, true},
	defs.VehicleHover:    {Shape: shapeSquare, Glyph: glyphDotArc},
	defs.NavalHover:      {shapeSquare, glyphDotArc, true},
	defs.VehicleWard:     {shapeSquare, glyphUpChevron, true},
	defs.BotSwarm:        {shapeCircle, glyphFlame, true},
	defs.Mine:            {Shape: shapeHexagon, Glyph: glyphBurst},
	defs.Lob:             {Shape: shapeHexagon, Glyph: glyphFactoryBotUp},
	defs.UnitCannon:      {shapeHexagon, glyphFactoryBotUp, true},
	defs.AirTransport:    {Shape: shapeTriangle, Glyph: glyphCargo},
	defs.AirSolar:        {Shape: shapeTriangle, Glyph: glyphBolt},
	defs.AirStrafer:      {shapeTriangle, glyphBurst, true},
	defs.AirMissile:      {shapeTriangle, glyphUpChevron, true},
	defs.AirMender:       {shapeTriangle, glyphWrench, true},
	defs.NavalMender:     {Shape: shapeHull, Glyph: glyphWrench},
	defs.BotMissile:      {shapeCircle, glyphMortar, true},
	defs.GasRig:          {shapeHexagon, glyphDownArrow, true},
	defs.BotMender:       {Shape: shapeCircle, Glyph: glyphWrench},
	defs.AdvBotMender:    {shapeCircle, glyphWrench, true},
	defs.OrbitalRailgun:  {shapeRing, glyphArrow, true},
	defs.OrbitalWarship:  {shapeRing, glyphDoubleBar, true},
}

// iconSpecFor is d's icon; a def without an entry (a new unit nobody has
// drawn yet) gets its class shape and a "?" mark.
func iconSpecFor(d protocol.DefInfo) iconSpec {
	if s, ok := iconSpecs[d.ID]; ok {
		return s
	}
	switch {
	case d.Kind == protocol.DefStructure:
		return iconSpec{Shape: shapeHexagon, Glyph: glyphQuestion}
	case d.Layer == protocol.LayerAir:
		return iconSpec{Shape: shapeTriangle, Glyph: glyphQuestion}
	case d.Layer == protocol.LayerNaval:
		return iconSpec{Shape: shapeHull, Glyph: glyphQuestion}
	case d.Layer == protocol.LayerOrbital:
		return iconSpec{Shape: shapeRing, Glyph: glyphQuestion}
	case d.Chassis == protocol.ChassisSphere:
		return iconSpec{Shape: shapeCircle, Glyph: glyphQuestion}
	}
	return iconSpec{Shape: shapeSquare, Glyph: glyphQuestion}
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

// Icon health bar (I4): a thin bar under the icon, hidden at full health.
const (
	iconBarMinH = 2.0 // bar height in px at the minimum icon size
	iconBarMaxH = 4.0
)

// iconBarVisible reports whether u's icon shows a health bar: only when it is
// below the health its build progress gives it (full health hides it).
func iconBarVisible(u protocol.UnitState) bool {
	if u.MaxHealth <= 0 {
		return false
	}
	full := u.MaxHealth
	if u.Built < 1 {
		full *= math.Max(0, u.Built)
	}
	return u.Health < full-0.5
}

// iconBarSize is the bar's width and height in whole pixels for an icon
// size px wide: as wide as the icon (9 px at the minimum), 2 px tall at the
// minimum, up to 4 px on the largest icons.
func iconBarSize(size float64) (w, h float32) {
	w = float32(math.Round(size))
	h = float32(math.Round(iconBarMinH + (size-iconMinPx)/(iconMaxPx-iconMinPx)*(iconBarMaxH-iconBarMinH)))
	return w, h
}

// iconBarFill is the filled width, in px, of a bar w px wide at health
// fraction f: at least 1 px while alive so a nearly dead unit still shows.
func iconBarFill(w float32, f float64) float32 {
	if f <= 0 {
		return 0
	}
	return float32(math.Max(1, math.Round(float64(w)*math.Min(f, 1))))
}

// reachIconTrigger (I3) stretches trig's distance from minDist by iconTriggerReach.
func reachIconTrigger(trig, minDist float64) float64 {
	if trig <= 0 {
		return 0
	}
	return minDist + float64(iconTriggerReach*(trig-minDist))
}
