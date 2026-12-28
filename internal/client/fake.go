package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	simdefs "github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Client-only stress test (-fakeunits N): fake units are appended to every
// snapshot the client reads, so rendering and selection can be measured at
// scale before the sim spawns that many. They never reach the sim; orders
// that name them are dropped there because the IDs do not exist.

// fakeIDBase keeps fake IDs above any real ID, so snapshots stay sorted.
const fakeIDBase protocol.EntityID = 1 << 30

// fakeAirAltitude is how high fake air units fly above the surface.
const fakeAirAltitude = 81.0 // the sim air altitude on a 500-radius home planet (AT2: 0.405 × 0.40 R)

// fakeOrbitAltitude is how high fake orbital units fly above the surface
// (roughly the sim's orbit, 1.3 × a 500-radius planet).
const fakeOrbitAltitude = 67.5

// Fake unit drift: air units circle the body's Y axis; land and naval units
// sway back and forth in longitude by up to fakeSway radians, and hold their
// home spot on ticks where the sway would put them on the wrong terrain.
const (
	fakeAirDrift = 0.002 // radians per tick
	fakeSway     = 0.03  // radians (~15 units on a 500 radius planet)
	fakeSwayRate = 0.01  // radians of phase per tick
)

// fakeSlotTries bounds the search for a home slot on the right terrain.
const fakeSlotTries = 64

// fakeTerrain returns the visible ground radius (max(terrain, sea level))
// under a planet-local direction, and whether that spot is water.
type fakeTerrain func(dir mathx.Vec3) (ground float64, water bool)

// fakeDefs are catalog entries for the fake units: one per chassis.
func fakeDefs() []protocol.DefInfo {
	out := make([]protocol.DefInfo, numChassis)
	for c := range out {
		kind := protocol.DefUnit
		if fakeStructure(protocol.Chassis(c)) {
			kind = protocol.DefStructure
		}
		out[c] = protocol.DefInfo{
			ID: fakeDefID(protocol.Chassis(c)), Name: "fake", Kind: kind,
			Layer: fakeLayer(protocol.Chassis(c)), Chassis: protocol.Chassis(c), Radius: 7,
		}
	}
	return out
}

// fakeLayer is the movement layer of a fake unit of chassis c.
func fakeLayer(c protocol.Chassis) protocol.Layer {
	switch c {
	case protocol.ChassisCone:
		return protocol.LayerAir
	case protocol.ChassisFlatBox:
		return protocol.LayerNaval
	case protocol.ChassisOrbital:
		return protocol.LayerOrbital
	}
	return protocol.LayerLand
}

// fakeStructure reports whether fakes of chassis c are structures.
func fakeStructure(c protocol.Chassis) bool {
	return c == protocol.ChassisCylinder || c == protocol.ChassisBlock
}

// flies reports whether layer l ignores terrain (air and orbital).
func flies(l protocol.Layer) bool { return l == protocol.LayerAir || l == protocol.LayerOrbital }

func fakeDefID(c protocol.Chassis) protocol.DefID {
	return protocol.DefID("fake_" + string(rune('0'+c)))
}

// fakeIconDef is the def fake unit n of chassis c stands in for: the real
// defs of that chassis in turn (never the commander), so the 2D icons of a
// fake crowd are the real ones (I2). Falls back to the per-chassis fake def.
func fakeIconDef(c protocol.Chassis, n int) protocol.DefID {
	if fakeDetailed {
		if c == protocol.ChassisBlock {
			return simdefs.VehicleFactory
		}
		return simdefs.VehicleTank
	}
	var ids []protocol.DefID
	for i := range simdefs.All {
		if d := &simdefs.All[i]; d.Chassis == c && d.ID != simdefs.Commander {
			ids = append(ids, d.ID)
		}
	}
	if len(ids) == 0 {
		return fakeDefID(c)
	}
	return ids[n%len(ids)]
}

// fakeChassis is the chassis of fake unit i: they cycle through every chassis.
func fakeChassis(i int) protocol.Chassis {
	if fakeDetailed { // look test: tanks, and a factory for every 19
		if i%20 == 7 {
			return protocol.ChassisBlock
		}
		return protocol.ChassisBox
	}
	return protocol.Chassis(i % numChassis)
}

// fakeDetailed (Config.FakeDetailed) makes every fake unit one of the two
// models the look test remade, to measure a whole army of them.
var fakeDetailed bool

// fibonacci returns point i of an m-point Fibonacci lattice on the unit sphere.
func fibonacci(i, m int) mathx.Vec3 {
	golden := math.Pi * (3 - math.Sqrt(5))
	y := 1 - 2*(float64(i)+0.5)/float64(m)
	rad := math.Sqrt(1 - y*y)
	lon := golden * float64(i)
	return mathx.V3(rad*math.Cos(lon), y, rad*math.Sin(lon))
}

// layerFits reports whether a unit on layer l may stand on that terrain:
// naval on water, land (units and structures) on land, air and orbital anywhere.
func layerFits(l protocol.Layer, water bool) bool {
	switch l {
	case protocol.LayerAir, protocol.LayerOrbital:
		return true
	case protocol.LayerNaval:
		return water
	}
	return !water
}

// fakeSlots chooses a home direction for each of n fake units, on terrain
// its layer allows (naval on water, land on land). Homes come from a
// 2n-point Fibonacci lattice: unit i starts looking at point 2i and takes
// the first free point that fits within fakeSlotTries probes; if none does (a
// planet with almost no water, say) it keeps point 2i. Run once at startup.
// Pure and deterministic.
func fakeSlots(n int, terrain fakeTerrain) []mathx.Vec3 {
	m := 2 * n
	used := make([]bool, m)
	water := make([]int8, m) // 0 unknown, 1 land, 2 water: each point is looked up once
	isWater := func(j int) bool {
		if water[j] == 0 {
			water[j] = 1
			if _, w := terrain(fibonacci(j, m)); w {
				water[j] = 2
			}
		}
		return water[j] == 2
	}
	// The lattice runs pole to pole, so neighbors share terrain; stepping by
	// ~0.618 m jumps across latitudes instead.
	stride := max(1, int(float64(m)*0.618))
	out := make([]mathx.Vec3, n)
	for i := range out {
		layer := fakeLayer(fakeChassis(i))
		home := 2 * i
		for k := range fakeSlotTries {
			j := (2*i + k*stride) % m
			if !used[j] && (flies(layer) || layerFits(layer, isWater(j))) {
				home = j
				break
			}
		}
		used[home] = true
		out[i] = fibonacci(home, m)
	}
	return out
}

// rotateY rotates v by angle radians around the Y axis (longitude).
func rotateY(v mathx.Vec3, angle float64) mathx.Vec3 {
	c, s := math.Cos(angle), math.Sin(angle)
	return mathx.V3(v.X*c-v.Z*s, v.Y, v.X*s+v.Z*c)
}

// fakeUnits appends one fake unit per home slot (from fakeSlots) for the
// given tick to out. They cycle through every chassis in runs of six with
// alternating owners 1 and 2. Mobile ones move so interpolation is
// exercised: air circles the Y axis, land and naval sway around their home
// and stay there on ticks where the sway would leave their terrain.
// Pure and deterministic.
func fakeUnits(slots []mathx.Vec3, tick uint64, body protocol.BodyID, terrain fakeTerrain, out []protocol.UnitState) []protocol.UnitState {
	defs := fakeDefs()
	for i, home := range slots {
		c := fakeChassis(i)
		layer := defs[c].Layer
		mobile := !fakeStructure(c)
		dir := home
		var ground float64
		var fwd mathx.Vec3 // structures have no heading
		switch {
		case flies(layer):
			dir = rotateY(home, float64(tick)*fakeAirDrift*float64(1+i%3))
			ground, _ = terrain(dir)
		case mobile:
			phase := float64(tick) * fakeSwayRate * float64(1+i%3)
			moved := rotateY(home, fakeSway*math.Sin(phase))
			g, w := terrain(moved)
			if layerFits(layer, w) {
				dir, ground = moved, g
			} else {
				ground, _ = terrain(home)
			}
		default:
			ground, _ = terrain(home)
		}
		switch layer {
		case protocol.LayerAir:
			ground += fakeAirAltitude
		case protocol.LayerOrbital:
			ground += fakeOrbitAltitude
		}
		if mobile {
			fwd = mathx.V3(-dir.Z, 0, dir.X) // d(dir)/d(lon): along the drift
		}
		built := 1.0
		if i%17 == 16 {
			built = 0.5
		}
		// Half the fakes are damaged so the health bars get stress-tested too.
		health := 100.0
		if i%2 == 0 {
			health = float64(10 + (i*37)%85)
		}
		health = min(health, 100*built)
		out = append(out, protocol.UnitState{
			ID: fakeIDBase + protocol.EntityID(i), Def: fakeIconDef(c, i/numChassis),
			Owner: protocol.PlayerID(1 + (i/numChassis)%2), Layer: layer,
			Body: body, Pos: dir.Scale(ground), Forward: fwd,
			Health: health, MaxHealth: 100, Built: built,
		})
	}
	return out
}
