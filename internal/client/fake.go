package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Client-only stress test (-fakeunits N): fake units are appended to every
// snapshot the client reads, so rendering and selection can be measured at
// scale before the sim spawns that many. They never reach the sim; orders
// that name them are dropped there because the IDs do not exist.

// fakeIDBase keeps fake IDs above any real ID, so snapshots stay sorted.
const fakeIDBase protocol.EntityID = 1 << 30

// fakeAirAltitude is how high fake air units fly above the surface.
const fakeAirAltitude = 30.0

// fakeDefs are catalog entries for the fake units: one per chassis.
func fakeDefs() []protocol.DefInfo {
	layers := [numChassis]protocol.Layer{
		protocol.ChassisSphere: protocol.LayerLand, protocol.ChassisBox: protocol.LayerLand,
		protocol.ChassisCone: protocol.LayerAir, protocol.ChassisFlatBox: protocol.LayerNaval,
		protocol.ChassisCylinder: protocol.LayerLand, protocol.ChassisBlock: protocol.LayerLand,
	}
	out := make([]protocol.DefInfo, numChassis)
	for c := range out {
		kind := protocol.DefUnit
		if protocol.Chassis(c) >= protocol.ChassisCylinder {
			kind = protocol.DefStructure
		}
		out[c] = protocol.DefInfo{
			ID: fakeDefID(protocol.Chassis(c)), Name: "fake", Kind: kind,
			Layer: layers[c], Chassis: protocol.Chassis(c), Radius: 7,
		}
	}
	return out
}

func fakeDefID(c protocol.Chassis) protocol.DefID {
	return protocol.DefID("fake_" + string(rune('0'+c)))
}

// fakeUnits appends n fake units for the given tick to out. They are spread
// evenly over the body (Fibonacci lattice), cycle through every chassis in
// runs of six with alternating owners 1 and 2, and mobile ones drift around
// the body's Y axis so interpolation is exercised. surface returns the ground
// radius in a direction. Pure and deterministic.
func fakeUnits(n int, tick uint64, body protocol.BodyID, surface func(dir mathx.Vec3) float64, out []protocol.UnitState) []protocol.UnitState {
	golden := math.Pi * (3 - math.Sqrt(5))
	defs := fakeDefs()
	for i := 0; i < n; i++ {
		y := 1 - 2*(float64(i)+0.5)/float64(n)
		rad := math.Sqrt(1 - y*y)
		lon := golden * float64(i)
		c := protocol.Chassis(i % numChassis)
		mobile := c < protocol.ChassisCylinder
		if mobile {
			lon += float64(tick) * 0.002 * float64(1+i%3)
		}
		dir := mathx.V3(rad*math.Cos(lon), y, rad*math.Sin(lon))
		h := surface(dir)
		if c == protocol.ChassisCone {
			h += fakeAirAltitude
		}
		var fwd mathx.Vec3 // structures have no heading
		if mobile {
			fwd = mathx.V3(-dir.Z, 0, dir.X) // d(dir)/d(lon): the drift direction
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
			ID: fakeIDBase + protocol.EntityID(i), Def: fakeDefID(c),
			Owner: protocol.PlayerID(1 + (i/numChassis)%2), Layer: defs[c].Layer,
			Body: body, Pos: dir.Scale(h), Forward: fwd,
			Health: health, MaxHealth: 100, Built: built,
		})
	}
	return out
}
