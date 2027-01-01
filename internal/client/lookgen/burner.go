package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Drone Burner: two bots, one behind the other, with a bomb between them that hangs from two
// beams over their shoulders. All of it is flat dark plates at odd angles, like an aircraft that
// radar is not to find; the team shows on the shoulders and on the bomb's back.

var (
	stealth     = Mat{Col: [3]uint8{44, 47, 55}, Rough: 0.62}
	stealthDark = Mat{Col: [3]uint8{27, 29, 35}, Rough: 0.7}
	stealthEdge = Mat{Col: [3]uint8{74, 79, 90}, Metal: 0.2, Rough: 0.5}
	// glowBurn is the light of what it carries, and of its blast.
	glowBurn = Mat{Col: [3]uint8{24, 104, 255}, Rough: 0.4, Emit: 5}
)

// Where its parts are, in radii.
const (
	burnerAt    = 0.86 // each bot, ahead and behind
	burnerBeamX = 0.43 // the beams, to each side
	burnerBeamY = 1.27
	burnerBombY = 0.88
	burnerBombR = 0.42
)

// burnerLeg is the right leg of one of its bots, standing at z.
var burnerLeg = [3]mathx.Vec3{V(0.25, 0.74, 0), V(0.27, 0.42, 0.12), V(0.27, 0.1, -0.07)}

// Burner is two bots that carry one bomb.
func Burner(lod int) *Model {
	b := newBuilder(lod, 0.01)
	b.maxLen = 0.15
	b.wear = 0.011 // not worn much: it stays out of sight
	walk := func(z float64) *Walk {
		p := V(0, 0, z)
		return NewWalk(burnerLeg[0].Add(p), burnerLeg[1].Add(p), burnerLeg[2].Add(p), 0.27)
	}
	b.walk = walk(burnerAt)
	b.walk.Next = walk(-burnerAt)
	b.walk.Carry = [2]mathx.Vec3{V(0, burnerBeamY, burnerAt), V(0, burnerBeamY, -burnerAt)}
	b.at(0, 0, burnerAt, func() { b.burnerBot(Fore, 0, 7) })
	b.at(0, 0, -burnerAt, func() { b.burnerBot(Aft, LegL2-LegL, -3) })
	b.group = Body
	b.burnerYoke()
	b.at(0, burnerBombY, 0, b.burnerBomb)
	return b.finish(aoRays(lod), 0.5)
}

// burnerBot is one of the two: its legs are off groups after the first pair's, and it leans ahead by
// lean degrees.
func (b *builder) burnerBot(up, off Group, lean float64) {
	hip, knee, ankle := burnerLeg[0], burnerLeg[1], burnerLeg[2]
	b.legs(func(leg, shin Group) {
		foot := shin + FootR - ShinR
		b.pivot[shin+off] = b.xf.at(knee)
		b.in(leg+off, func() {
			b.mat = gunmetal
			b.cylX(14, hip.X-0.02, hip.Y, 0, 0.1, 0.24)
			b.mat = stealthDark
			b.rod(8, 0.065, hip, knee)
			b.mat = stealth // a blade down the front of the thigh, and one behind
			b.slab(hip.X-0.07, hip.X+0.13, [2]float64{0.13, hip.Y + 0.02}, [2]float64{0.25, knee.Y + 0.06}, [2]float64{0.13, knee.Y + 0.01}, [2]float64{-0.05, hip.Y - 0.12}, [2]float64{-0.06, hip.Y + 0.05})
			if b.some() {
				b.mat = stealthEdge
				b.slab(hip.X+0.125, hip.X+0.16, [2]float64{0.08, hip.Y - 0.02}, [2]float64{0.17, knee.Y + 0.08}, [2]float64{0.1, knee.Y + 0.07}, [2]float64{0, hip.Y - 0.08})
			}
		})
		b.in(shin+off, func() {
			b.mat = gunmetal
			b.cylX(12, knee.X, knee.Y, knee.Z, 0.075, 0.24)
			b.mat = stealthDark
			b.rod(8, 0.055, knee, ankle)
			b.mat = stealth // the shin, sharp in front, and the knee over it
			b.frustum(0.12, [][2]float64{{0.2, 0.0}, {0.27, 0.1}, {0.34, 0.0}, {0.31, -0.13}, {0.23, -0.13}},
				knee.Y-0.02, [][2]float64{{0.17, 0.12}, {0.27, 0.25}, {0.37, 0.12}, {0.35, 0.0}, {0.19, 0.0}})
			b.mat = stealthEdge
			b.slab(0.19, 0.35, [2]float64{0.16, knee.Y - 0.06}, [2]float64{0.25, knee.Y + 0.01}, [2]float64{0.19, knee.Y + 0.12}, [2]float64{0.13, knee.Y + 0.05})
			if b.some() {
				b.group = foot + off
			}
			b.mat = gunmetal
			b.cylX(10, ankle.X, ankle.Y, ankle.Z, 0.055, 0.2)
			b.mat = stealth
			b.slab(0.15, 0.39, [2]float64{-0.2, 0.03}, [2]float64{0.2, 0.03}, [2]float64{0.17, 0.08}, [2]float64{-0.02, 0.17}, [2]float64{-0.15, 0.15})
			b.mat = stealthDark
			b.box(0.27, 0.02, 0, 0.27, 0.04, 0.44)
		})
	})
	b.in(up, func() {
		b.with(move(V(0, hip.Y, 0)).mul(rotX(lean)).mul(move(V(0, 0.1-hip.Y, 0))), b.burnerChest)
	})
}

// burnerChest is what stands on the legs.
func (b *builder) burnerChest() {
	// Hips and waist.
	b.mat = stealthDark
	b.taper(0, 0.66, 0, 0.34, 0.16, 0.26, 1.2, 1.1, 0)
	b.mat = gunmetal
	b.at(0, 0.72, 0, func() {
		b.lathe(18, [2]float64{0.16, 0}, [2]float64{0.16, 0.07}, [2]float64{0.12, 0.09}, [2]float64{0, 0.09})
	})
	// The chest: a wedge that widens to the shoulders, its keel ahead.
	b.mat = stealth
	b.frustum(0.76, [][2]float64{{0, 0.24}, {0.17, 0.1}, {0.17, -0.12}, {0, -0.19}, {-0.17, -0.12}, {-0.17, 0.1}},
		1.02, [][2]float64{{0, 0.36}, {0.36, 0.13}, {0.33, -0.16}, {0, -0.26}, {-0.33, -0.16}, {-0.36, 0.13}})
	b.mat = paintDark // the collar
	b.frustum(1.02, [][2]float64{{0, 0.35}, {0.35, 0.125}, {0.32, -0.155}, {0, -0.25}, {-0.32, -0.155}, {-0.35, 0.125}},
		1.1, [][2]float64{{0, 0.2}, {0.25, 0.07}, {0.22, -0.11}, {0, -0.16}, {-0.22, -0.11}, {-0.25, 0.07}})
	if b.some() {
		b.both(func() {
			b.mat = glowBurn // two cuts in the chest
			b.rod(4, 0.011, V(0.07, 0.9, 0.276), V(0.2, 0.96, 0.209))
			b.mat = stealthEdge // vents beside the spine
			for i := range 3 {
				b.box(0.12, 0.83+0.06*float64(i), -0.2-0.02*float64(i), 0.14, 0.02, 0.05)
			}
		})
	}
	// The head: a faceted hood over one line of light.
	b.at(0, 0.07, 0, func() {
		b.mat = stealthDark
		b.at(0, 1.08, 0.03, func() { b.lathe(12, [2]float64{0.1, -0.07}, [2]float64{0.08, 0.07}, [2]float64{0, 0.07}) })
		b.mat = stealth
		b.frustum(1.13, [][2]float64{{0, 0.29}, {0.13, 0.16}, {0.14, -0.06}, {0, -0.15}, {-0.14, -0.06}, {-0.13, 0.16}},
			1.215, [][2]float64{{0, 0.3}, {0.145, 0.15}, {0.15, -0.08}, {0, -0.17}, {-0.15, -0.08}, {-0.145, 0.15}})
		b.mat = glowBurn
		b.frustum(1.212, [][2]float64{{0, 0.285}, {0.137, 0.143}, {0.13, 0.03}, {-0.13, 0.03}, {-0.137, 0.143}},
			1.248, [][2]float64{{0, 0.28}, {0.135, 0.14}, {0.13, 0.03}, {-0.13, 0.03}, {-0.135, 0.14}})
		b.mat = paintDark
		b.frustum(1.246, [][2]float64{{0, 0.34}, {0.155, 0.155}, {0.155, -0.08}, {0, -0.2}, {-0.155, -0.08}, {-0.155, 0.155}},
			1.345, [][2]float64{{0, 0.06}, {0.06, 0.02}, {0.06, -0.08}, {0, -0.14}, {-0.06, -0.08}, {-0.06, 0.02}})
	})
	b.both(func() {
		// Shoulders under the beams: a wide plate in the team's color, sharp to the outside.
		b.mat = gunmetal
		b.cylX(14, 0.43, 0.97, -0.02, 0.1, 0.24)
		b.mat = stealthDark
		b.box(burnerBeamX, 1.07, 0, 0.14, 0.1, 0.24)
		b.mat = paint
		b.frustum(0.98, [][2]float64{{0.5, 0.25}, {0.72, 0.04}, {0.68, -0.2}, {0.5, -0.24}},
			1.12, [][2]float64{{0.51, 0.16}, {0.6, 0.03}, {0.58, -0.13}, {0.51, -0.16}})
		b.mat = stealth
		b.frustum(0.9, [][2]float64{{0.51, 0.2}, {0.66, 0.04}, {0.63, -0.16}, {0.51, -0.19}},
			0.98, [][2]float64{{0.5, 0.25}, {0.72, 0.04}, {0.68, -0.2}, {0.5, -0.24}})
		// The arm: down, ahead, and up to the beam, which the hand holds from below.
		elbow, hand := V(0.64, 0.74, 0.08), V(burnerBeamX+0.03, 1.08, 0.34)
		b.mat = stealthDark
		b.rod(10, 0.06, V(0.54, 0.97, -0.02), elbow)
		b.rod(8, 0.05, elbow, hand)
		b.mat = gunmetal
		b.cylX(12, elbow.X, elbow.Y, elbow.Z, 0.075, 0.15)
		b.mat = stealth
		b.with(move(elbow).mul(rotZ(22)).mul(move(elbow.Neg())), func() {
			b.slab(0.57, 0.72, [2]float64{0.02, 0.68}, [2]float64{0.16, 0.7}, [2]float64{0.35, 0.99}, [2]float64{0.24, 1.02}, [2]float64{0.0, 0.78})
		})
		b.mat = stealthEdge
		b.box(burnerBeamX, 1.085, 0.34, 0.19, 0.06, 0.13)
		if b.some() {
			b.box(burnerBeamX+0.095, 1.15, 0.34, 0.035, 0.16, 0.12)
			b.box(burnerBeamX-0.095, 1.14, 0.34, 0.035, 0.12, 0.12)
		}
	})
}

// burnerYoke is the two beams over the bots' shoulders and what the bomb hangs from.
func (b *builder) burnerYoke() {
	front, back := burnerAt+0.42, -burnerAt-0.3
	b.both(func() {
		b.mat = stealthEdge
		for _, s := range [][4]float64{{back, back + 0.2, 0.03, 0.055}, {back + 0.2, front - 0.2, 0.055, 0.055}, {front - 0.2, front, 0.055, 0.03}} {
			b.sect(s[0], beamEnd(s[2]), s[1], beamEnd(s[3]))
		}
		if b.some() {
			b.mat = glowBurn
			b.box(burnerBeamX+0.056, burnerBeamY, 0, 0.012, 0.022, 0.84)
			b.mat = gunmetal
			for _, z := range []float64{-burnerAt + 0.14, -burnerAt - 0.14, burnerAt - 0.14, burnerAt + 0.14} {
				b.box(burnerBeamX, burnerBeamY, z, 0.135, 0.135, 0.04)
			}
		}
		for _, z := range []float64{-0.33, 0.33} { // claws from the beam around the bomb
			b.mat = stealthDark
			b.taper(burnerBeamX, burnerBeamY+0.02, z, 0.17, 0.17, 0.16, 0.8, 0.9, 0)
			b.mat = stealthEdge
			b.in(Body, func() {
				b.with(move(V(0, 0, z)), func() {
					b.strutBox(V(burnerBeamX+0.02, burnerBeamY-0.05, 0), V(0.5, burnerBombY, 0), 0.07, 0.1)
					b.strutBox(V(0.5, burnerBombY+0.02, 0), V(0.34, burnerBombY-0.34, 0), 0.07, 0.1)
				})
			})
		}
	})
	b.mat = paint // across, over the bomb
	for _, z := range []float64{-0.33, 0.33} {
		b.slab(-burnerBeamX, burnerBeamX, [2]float64{z - 0.07, burnerBeamY - 0.02}, [2]float64{z + 0.07, burnerBeamY - 0.02}, [2]float64{z + 0.035, burnerBeamY + 0.1}, [2]float64{z - 0.035, burnerBeamY + 0.1})
	}
}

// beamEnd is a beam's cross section, r thick.
func beamEnd(r float64) [][2]float64 {
	x, y, c := burnerBeamX, burnerBeamY, r*0.45
	return [][2]float64{{x - r, y - c}, {x - c, y - r}, {x + c, y - r}, {x + r, y - c}, {x + r, y + c}, {x + c, y + r}, {x - c, y + r}, {x - r, y + c}}
}

// strutBox is a flat bar from p to q in the plane across the model, w thick and d deep.
func (b *builder) strutBox(p, q mathx.Vec3, w, d float64) {
	mid, l := p.Lerp(q, 0.5), p.Dist(q)
	a := math.Atan2(q.X-p.X, p.Y-q.Y) * 180 / math.Pi
	b.with(move(mid).mul(rotZ(a)), func() { b.box(0, 0, 0, w, l, d) })
}

// oct is the bomb's outline: eight corners, flat on top, r to the flats.
func oct(r float64) [][2]float64 {
	c := r * math.Tan(math.Pi/8)
	return [][2]float64{{-c, -r}, {c, -r}, {r, -c}, {r, c}, {c, r}, {-c, r}, {-r, c}, {-r, -c}}
}

// burnerBomb is the bomb, around the origin: three drums of plates, and its light between them.
func (b *builder) burnerBomb() {
	r := burnerBombR
	b.mat = glowBurn // the core: it shows wherever the plates part
	b.sect(-0.44, oct(r*0.9), 0.44, oct(r*0.9))
	drum := func(z0, z1, r0, r1 float64, m Mat) {
		b.mat = m
		b.sect(z0, oct(r0), z1, oct(r1))
	}
	drum(-0.165, 0.165, r, r, stealth)
	for _, s := range []float64{-1, 1} {
		lo, hi := 0.235*s, 0.42*s
		drum(math.Min(lo, hi), math.Max(lo, hi), r*0.99, r*0.99, stealth)
		if s > 0 {
			drum(0.42, 0.53, r*0.99, r*0.62, stealth)
			drum(0.53, 0.555, r*0.5, r*0.48, glowBurn)
			drum(0.55, 0.585, r*0.4, r*0.3, stealthDark)
		} else {
			drum(-0.53, -0.42, r*0.62, r*0.99, stealth)
			drum(-0.555, -0.53, r*0.48, r*0.5, glowBurn)
			drum(-0.585, -0.55, r*0.3, r*0.4, stealthDark)
		}
	}
	// On its back: a team plate with a window to the core in the middle.
	b.mat = paint
	b.both(func() {
		b.with(rotZ(-45), func() {
			b.taper(0, r+0.008, 0, 0.3, 0.03, 0.31, 0.9, 0.9, 0)
			b.taper(0, r+0.002, 0.32, 0.26, 0.024, 0.15, 0.9, 0.9, 0)
			b.taper(0, r+0.002, -0.32, 0.26, 0.024, 0.15, 0.9, 0.9, 0)
		})
	})
	b.mat = stealthDark
	b.taper(0, r+0.02, 0, 0.32, 0.05, 0.36, 0.9, 0.9, 0)
	b.mat = glowBurn
	window := func(k float64) [][2]float64 {
		return [][2]float64{{0, 0.155 * k}, {0.125 * k, 0.08 * k}, {0.125 * k, -0.08 * k}, {0, -0.155 * k}, {-0.125 * k, -0.08 * k}, {-0.125 * k, 0.08 * k}}
	}
	b.frustum(r+0.04, window(1), r+0.058, window(0.96))
	if b.some() {
		b.mat = stealthEdge // bars over the window, and ribs on the flanks
		for _, z := range []float64{-0.05, 0.05} {
			b.box(0, r+0.064, z, 0.24, 0.018, 0.014)
		}
		b.both(func() {
			b.with(rotZ(-90), func() {
				for i := range 4 {
					b.box(0, r+0.006, -0.135+0.09*float64(i), 0.26, 0.03, 0.03)
				}
			})
			b.pipe(6, 0.014, V(0.2, r-0.02, 0.2), V(0.2, r+0.05, 0.2), V(0.2, r+0.05, -0.2), V(0.2, r-0.02, -0.2))
		})
	}
}
