package lookgen

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

// The rocket on an Orbital Launcher, in the launcher's own frame and measure: a core with four
// strap-on boosters, and a shroud in two halves round what it carries.

const (
	rocketFoot = 0.34  // the ends of its nozzles are this high over the ground
	boosterOut = 0.27  // the middle of each booster, from the core's
	RocketTop  = 1.375 // where the payload stands
	ShroudWide = 0.262 // the room for it: its radius
	ShroudTall = 0.66  // and height
	rocketTip  = 2.2
)

// Rocket's pieces.
const (
	RocketCore = iota
	RocketBooster
	RocketShroud // the half on the side of +X
	PodShield    // of a commander's drop pod (pod.go)
	PodPetal
	NumRocket
)

// BoosterAt is where booster i of 4 hangs on the core, and RocketMid where a falling piece
// turns about, in the piece's own frame.
func BoosterAt(i int) mathx.Vec3 {
	return rotY(90 * float64(i)).dir(V(0, rocketFoot, boosterOut))
}

// RocketMid is the middle of piece i, about which it tumbles.
func RocketMid(i int) mathx.Vec3 {
	switch i {
	case RocketCore:
		return V(0, 0.8, 0)
	case RocketBooster:
		return V(0, 0.28, 0)
	case PodShield:
		return V(0, 0.2, 0)
	case PodPetal:
		return V(0.95, 1.3, 0)
	}
	return V(0.17, 1.74, 0)
}

// ShroudHinge is where a half of the shroud opens.
func ShroudHinge() mathx.Vec3 { return V(0.2, RocketTop-0.06, 0) }

// RocketPart is one of the rocket's pieces. A booster's origin is where BoosterAt says; the
// others are in the launcher's frame.
func RocketPart(i, lod int) *Model {
	b := newBuilder(lod, 0.0095)
	b.maxLen = 0.16
	b.wear = 0.018
	b.group = Body
	switch i {
	case RocketCore:
		b.rocketCore()
	case RocketBooster:
		b.booster()
	case PodShield:
		b.podShield()
	case PodPetal:
		b.quarter = true
		b.podPetal()
	default:
		b.half = true
		b.fairing()
	}
	return b.finish(aoRays(lod), 0.45)
}

func (b *builder) rocketCore() {
	b.at(0, rocketFoot, 0, func() {
		b.mat = hullGrey
		b.lathe(30, [2]float64{0.17, 0}, [2]float64{0.2, 0.05}, [2]float64{0.2, 0.66}, [2]float64{0.17, 0.72}, [2]float64{0.17, 0.92}, [2]float64{0.205, 0.99})
		b.mat = dark // the deck under the payload
		b.lathe(30, [2]float64{0.205, 0.99}, [2]float64{0.205, 1.015}, [2]float64{0, 1.015})
		if !b.some() {
			return
		}
		b.mat = black
		b.band(30, 0.2, 0.18, 0.07, 0.003)
		b.mat = paint
		b.band(30, 0.2, 0.5, 0.1, 0.004)
		b.mat = glow
		b.band(30, 0.17, 0.83, 0.02, 0.004)
		b.mat = gunmetal
		b.at(0, 1.015, 0, func() {
			b.lathe(20, [2]float64{0.1, 0}, [2]float64{0.075, 0.02}, [2]float64{0, 0.02})
		})
		b.with(rotX(180), func() { b.engine(0.13, 0.13, engineHot) })
	})
}

// booster is a strap-on, its fin away from the core, along +Z.
func (b *builder) booster() {
	b.mat = hullGrey
	b.lathe(18, [2]float64{0, 0}, [2]float64{0.055, 0}, [2]float64{0.07, 0.03}, [2]float64{0.07, 0.46}, [2]float64{0.035, 0.58}, [2]float64{0, 0.61})
	if b.some() {
		b.mat = hazard
		b.band(18, 0.07, 0.36, 0.03, 0.002)
		b.mat = paintDark
		b.slab(-0.008, 0.008, [2]float64{0.06, 0.0}, [2]float64{0.17, -0.02}, [2]float64{0.16, 0.06}, [2]float64{0.06, 0.2})
		b.with(rotX(180), func() { b.engine(0.05, 0.05, engineHot) })
	}
}

// fairing is the hammerhead round the payload. It is open inside, for the halves.
func (b *builder) fairing() {
	b.at(0, rocketFoot, 0, func() {
		b.mat = paint
		b.lathe(32, [2]float64{0.21, 0.955}, [2]float64{0.285, 1.05}, [2]float64{0.285, 1.42}, [2]float64{0.25, 1.58}, [2]float64{0.17, 1.73}, [2]float64{0.075, 1.83}, [2]float64{0, rocketTip - rocketFoot})
		b.mat = dark
		b.lathe(32, [2]float64{0, rocketTip - rocketFoot - 0.02}, [2]float64{0.07, 1.815}, [2]float64{0.16, 1.72}, [2]float64{0.238, 1.575}, [2]float64{0.272, 1.415}, [2]float64{0.272, 1.055}, [2]float64{0.21, 0.955})
		if !b.some() {
			return
		}
		b.mat = hullGrey
		b.band(32, 0.285, 1.1, 0.05, 0.004)
		b.mat = hazard
		b.band(32, 0.285, 1.17, 0.018, 0.004)
		b.mat = glow
		b.band(32, 0.285, 1.36, 0.014, 0.004)
		b.mat = dark // the seam between the halves
		for _, z := range []float64{-1, 1} {
			b.box(0, 1.235, 0.287*z, 0.02, 0.36, 0.008)
		}
	})
}
