package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Unit and structure models (V5). Every def is a "low-poly toy" built from a
// few primitives. Models are data: a list of parts per def ID, in the unit
// frame of a radius-1 unit (X = right, Y = up, Z = forward, origin on the
// ground), scaled by the def's radius when drawn. Adding a unit means adding
// an entry to modelParts. This file is pure (no raylib calls); unitdraw.go
// draws the parts instanced.

// colorClass says how a part is colored. Team classes follow the owner;
// the rest are fixed accents (palette in unitdraw.go).
type colorClass uint8

const (
	colTeam     colorClass = iota // the owner's team color
	colTeamDark                   // the team color, darkened
	colGrey                       // neutral metal
	colDark                       // tracks, legs, barrels
	colLight                      // superstructures, rocket bodies
	colPanel                      // solar panels (dark blue)
	colBuild                      // builder nozzles: glowing yellow, only on things that build
	colGlow                       // energy and laser emitters: glowing cyan
	numColorClasses
)

// teamClass reports whether parts of class c take the owner's color.
func (c colorClass) teamClass() bool { return c == colTeam || c == colTeamDark }

// glows reports whether parts of class c ignore most of the sun (emissive).
func (c colorClass) glows() bool { return c == colBuild || c == colGlow }

// modelPart is one primitive of a model. The mesh is scaled by size in mesh
// space, rotated by rot, then moved to at (unit frame, radius 1). Mesh
// conventions (see meshKind): sphere radius 1 centered; cube and wedge 1x1x1
// centered; cylinder and cone radius 1 with the base at y=0 and the top (or
// apex) at y=1, so at is the base center and the axis follows rot.
type modelPart struct {
	mesh  meshKind
	color colorClass
	at    mathx.Vec3
	size  mathx.Vec3
	rot   mathx.Vec3 // degrees about X (pitch, +Y toward +Z), Y (yaw, +Z toward +X), Z (roll, +Y toward -X); applied Z, then X, then Y
	group partGroup  // which animated group it moves with (A4); grpBody by default
}

// model is a def's parts with their transforms precomputed.
type model struct {
	parts  []modelPart
	local  []affine   // per part: mesh space -> unit frame
	lo, hi mathx.Vec3 // bounding box of every part, unit frame
	rig    [numGroups]groupRig
}

// rotated returns p with rotation (rx, ry, rz) in degrees.
func (p modelPart) rotated(rx, ry, rz float64) modelPart {
	p.rot = mathx.V3(rx, ry, rz)
	return p
}

// Part constructors. at is the center (box, wedge, ball) or the base center
// (cyl, cone, barrel).
func box(c colorClass, at, size mathx.Vec3) modelPart {
	return modelPart{mesh: meshCube, color: c, at: at, size: size}
}

func wedge(c colorClass, at, size mathx.Vec3) modelPart {
	return modelPart{mesh: meshWedge, color: c, at: at, size: size}
}

func ball(c colorClass, at, radii mathx.Vec3) modelPart {
	return modelPart{mesh: meshSphere, color: c, at: at, size: radii}
}

func ballR(c colorClass, at mathx.Vec3, r float64) modelPart { return ball(c, at, mathx.V3(r, r, r)) }

func cyl(c colorClass, at mathx.Vec3, r, h float64) modelPart {
	return modelPart{mesh: meshCylinder, color: c, at: at, size: mathx.V3(r, h, r)}
}

func cone(c colorClass, at mathx.Vec3, r, h float64) modelPart {
	return modelPart{mesh: meshCone, color: c, at: at, size: mathx.V3(r, h, r)}
}

// barrel is a cylinder pointing forward (+Z) from at.
func barrel(c colorClass, at mathx.Vec3, r, length float64) modelPart {
	return cyl(c, at, r, length).rotated(90, 0, 0)
}

// hull is a boat hull: a box with a pointed bow made of two wedges, from
// z = -length/2 to +length/2, bottom at y = 0.
func hull(c colorClass, width, length, bow, height float64) []modelPart {
	y := height / 2
	half := wedge(c, mathx.V3(width/4, y, length/2-bow/2), mathx.V3(height, width/2, bow))
	return []modelPart{
		box(c, mathx.V3(0, y, -bow/2), mathx.V3(width, height, length-bow)),
		half.rotated(0, 0, -90),
		mirrorX(half.rotated(0, 0, -90)),
	}
}

// shift moves parts by dx along X.
func shift(dx float64, parts []modelPart) []modelPart {
	for i := range parts {
		parts[i].at.X += dx
	}
	return parts
}

// mender is a bot that heals: a wedge with a drum of wire on its back and arms
// welders on each side.
func mender(w float64, arms int) []modelPart {
	out := cat(legs(box(colDark, v(w*0.62, 0.34, 0), v(w*0.5, 0.68, 0.3))), []modelPart{
		box(colTeam, v(0, 1.02, 0.02), v(2*w, 0.52, 0.76)),
		cyl(colGrey, v(-0.75*w, 1.12, -0.46), 0.27, 1.5*w).rotated(0, 0, -90),
		box(colLight, v(0, 0.88, 0.42), v(1.3*w, 0.1, 0.06)),
	})
	for i := range arms {
		z := 0.1 - 0.3*float64(i)
		out = append(out, in(grpArm, pair(box(colGrey, v(w*1.4, 1.2, z+0.3), v(0.08, 0.08, 0.66)))...)...)
		out = append(out, in(grpArm, pair(ballR(colBuild, v(w*1.2, 0.96, z+0.66), 0.08))...)...)
	}
	return out
}

// tripleGuns is two sets of three barrels side by side at height y, from z
// and length long; a negative length points them astern.
func tripleGuns(y, z, length float64) []modelPart {
	var out []modelPart
	for _, x := range []float64{0.08, 0.15, 0.22} {
		p := barrel(colDark, v(x, y, z), 0.022, math.Abs(length))
		if length < 0 {
			p = p.rotated(-90, 0, 0)
		}
		out = append(out, pair(p)...)
	}
	return out
}

// in tags parts with an animation group (anim.go) and returns them.
func in(g partGroup, parts ...modelPart) []modelPart {
	for i := range parts {
		parts[i].group = g
	}
	return parts
}

// legs returns a leg on the right (+X, grpLegR) and its mirror on the left (grpLegL).
func legs(p modelPart) []modelPart {
	r := p
	r.group = grpLegR
	l := mirrorX(p)
	l.group = grpLegL
	return []modelPart{r, l}
}

// v is shorthand for the table below.
func v(x, y, z float64) mathx.Vec3 { return mathx.V3(x, y, z) }

// cat concatenates part lists.
func cat(lists ...[]modelPart) []modelPart {
	var out []modelPart
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// mirrorX returns p with its position and its roll and yaw mirrored across
// X = 0, for left/right pairs. (Mirroring the mesh itself would flip its
// winding; flipping the rotation keeps it a proper rotation.)
func mirrorX(p modelPart) modelPart {
	p.at.X = -p.at.X
	p.rot.Y, p.rot.Z = -p.rot.Y, -p.rot.Z
	return p
}

// pair returns p and its mirror across X = 0.
func pair(p modelPart) []modelPart { return []modelPart{p, mirrorX(p)} }

// modelParts is the model table, keyed by def ID (internal/sim/defs). The
// visual language: team color on the main body, dark grey legs, tracks and
// guns, glowing yellow nozzles only on builders (commander, fabricators,
// factories), glowing cyan on energy and lasers.
var modelParts = applyVisualScale(map[protocol.DefID][]modelPart{
	// Commander: the biggest, chunkiest bot. Wide torso, shoulder pads, a
	// backpack, a gun on the right arm and a build nozzle on the left.
	"commander": cat(
		legs(box(colDark, v(0.33, 0.35, 0), v(0.32, 0.7, 0.45))),
		[]modelPart{
			box(colGrey, v(0, 0.78, 0), v(0.85, 0.22, 0.5)),
			box(colTeam, v(0, 1.25, 0.02), v(1.3, 0.75, 0.8)),
			box(colDark, v(0, 1.32, -0.55), v(0.95, 0.7, 0.35)),
			ballR(colGrey, v(0, 1.82, 0.05), 0.26),
			box(colGlow, v(0, 1.85, 0.28), v(0.3, 0.07, 0.06)),
			cyl(colGrey, v(0.78, 1.5, 0), 0.15, 0.85).rotated(180, 0, 0),
		},
		in(grpBarrel, barrel(colDark, v(0.78, 0.75, 0.0), 0.1, 0.75)),
		pair(ballR(colTeamDark, v(0.78, 1.55, 0), 0.28)),
		// The left arm swings while building.
		in(grpArm,
			mirrorX(cyl(colGrey, v(0.78, 1.5, 0), 0.15, 0.85).rotated(180, 0, 0)),
			ballR(colBuild, v(-0.78, 0.62, 0.05), 0.14),
		),
	),

	// Bots: legs and an upright body. The fabricator is round with two arms
	// ending in nozzles; the raider is slim with one long gun; the heavy is
	// wide and squat with twin shoulder cannons.
	"fab_bot": cat(
		legs(box(colDark, v(0.28, 0.28, 0), v(0.22, 0.56, 0.3))),
		[]modelPart{
			ball(colTeam, v(0, 0.95, 0), v(0.62, 0.48, 0.58)),
			box(colGrey, v(0, 0.95, 0.5), v(0.36, 0.16, 0.12)),
		},
		in(grpArm, pair(cyl(colGrey, v(0.42, 1.1, 0.1), 0.06, 0.85).rotated(55, 0, -25))...),
		in(grpArm, pair(ballR(colBuild, v(0.78, 1.54, 0.73), 0.12))...),
	),
	"assault_bot": cat(
		legs(box(colDark, v(0.22, 0.42, 0), v(0.18, 0.84, 0.28))),
		[]modelPart{
			box(colTeam, v(0, 1.2, 0.05), v(0.6, 0.72, 0.5)).rotated(12, 0, 0),
			ballR(colGrey, v(0, 1.7, 0.12), 0.2),
			box(colGrey, v(0.4, 1.2, 0.05), v(0.16, 0.2, 0.4)),
		},
		in(grpBarrel, barrel(colDark, v(0.4, 1.2, -0.1), 0.08, 1.15)),
	),
	"artillery_bot": cat(
		legs(box(colDark, v(0.38, 0.33, 0), v(0.34, 0.66, 0.5))),
		[]modelPart{
			box(colTeam, v(0, 1.0, 0), v(1.1, 0.68, 0.8)),
			ball(colTeamDark, v(0, 1.34, 0), v(0.36, 0.22, 0.36)),
		},
		pair(box(colGrey, v(0.7, 1.18, 0), v(0.3, 0.32, 0.55))),
		in(grpBarrel, pair(barrel(colDark, v(0.7, 1.18, 0.2), 0.12, 0.8))...),
	),

	// Foreman: the fabricator grown broad, with shoulder pads, two tanks on
	// its back and two thick loader arms reaching out in front.
	"fab_bot_adv": cat(
		legs(box(colDark, v(0.34, 0.3, 0), v(0.3, 0.6, 0.42))),
		[]modelPart{
			ball(colTeam, v(0, 1.0, 0), v(0.68, 0.52, 0.64)),
			box(colGrey, v(0, 1.06, 0.6), v(0.44, 0.24, 0.12)),
			box(colGlow, v(0, 1.06, 0.66), v(0.28, 0.1, 0.04)),
			cyl(colDark, v(0.9, 1.14, 0), 0.12, 1.8).rotated(0, 0, 90), // axle under the pads
			cyl(colLight, v(0, 1.44, 0), 0.32, 0.1),
		},
		pair(box(colTeamDark, v(0.84, 1.28, -0.03), v(0.38, 0.2, 0.46))),
		pair(cyl(colGrey, v(0.24, 0.75, -0.8), 0.17, 0.62)),
		in(grpArm, pair(cyl(colGrey, v(0.85, 1.12, 0), 0.1, 0.5).rotated(54, 0, 0))...),
		in(grpArm, pair(cyl(colGrey, v(0.85, 1.41, 0.4), 0.1, 0.44).rotated(118, 0, 0))...),
		in(grpArm, pair(ballR(colBuild, v(0.85, 1.17, 0.86), 0.14))...),
	),
	// Mauler: a barrel chest with slab shoulders and a pair of quick cannons
	// for each forearm.
	"assault_bot_adv": cat(
		legs(box(colDark, v(0.34, 0.38, 0), v(0.32, 0.76, 0.46))),
		[]modelPart{
			box(colGrey, v(0, 0.9, 0), v(0.5, 0.28, 0.42)),
			box(colTeam, v(0, 1.27, 0.03), v(0.94, 0.5, 0.8)),
			box(colDark, v(0, 1.28, -0.52), v(0.9, 0.44, 0.32)),
			cyl(colDark, v(0.84, 1.36, 0), 0.13, 1.68).rotated(0, 0, 90), // axle under the pads
			box(colTeamDark, v(0, 1.6, 0.1), v(0.32, 0.2, 0.4)),
			box(colGlow, v(0, 1.6, 0.3), v(0.26, 0.05, 0.04)),
		},
		pair(box(colTeamDark, v(0.8, 1.5, 0), v(0.5, 0.24, 0.72)).rotated(0, 0, -9)),
		pair(cyl(colGrey, v(0.84, 1.0, 0), 0.1, 0.4)),
		in(grpBarrel, pair(box(colTeam, v(0.84, 0.98, 0), v(0.38, 0.24, 0.64)))...),
		in(grpBarrel, pair(barrel(colDark, v(0.925, 0.98, 0.3), 0.065, 0.868))...),
		in(grpBarrel, pair(barrel(colDark, v(0.755, 0.98, 0.3), 0.065, 0.868))...),
	),
	// Longshot: thin legs, a narrow body, a very long rifle on one shoulder
	// and a sensor mast over the other.
	"sniper_bot": cat(
		legs(box(colDark, v(0.18, 0.46, 0), v(0.14, 0.92, 0.22))),
		[]modelPart{
			box(colGrey, v(0, 0.96, 0), v(0.42, 0.16, 0.24)),
			box(colTeam, v(0, 1.28, 0.02), v(0.32, 0.56, 0.38)).rotated(8, 0, 0),
			cyl(colGrey, v(-0.02, 1.5, 0.06), 0.06, 0.16),
			box(colTeamDark, v(-0.02, 1.68, 0.14), v(0.2, 0.15, 0.34)),
			ballR(colGlow, v(-0.02, 1.68, 0.32), 0.06),
			cyl(colGrey, v(-0.13, 1.36, -0.16), 0.035, 0.75),
			box(colTeamDark, v(-0.13, 2.08, -0.16), v(0.36, 0.1, 0.09)),
		},
		pair(box(colTeam, v(0.17, 1.3, -0.28), v(0.05, 0.34, 0.34)).rotated(-20, -24, 0)),
		in(grpBarrel,
			barrel(colDark, v(0.3, 1.38, 0.3), 0.04, 1.0),
			box(colTeamDark, v(0.3, 1.38, 0), v(0.12, 0.15, 0.8)),
			barrel(colGrey, v(0.3, 1.38, -0.85), 0.075, 0.45),
			barrel(colDark, v(0.3, 1.38, 1.16), 0.06, 0.13),
		),
	),

	// Arclight: a copper coil across its shoulders, two conductors reaching
	// forward from its ends, and the ball they charge.
	"bot_tesla": cat(
		legs(box(colDark, v(0.3, 0.34, 0), v(0.26, 0.68, 0.36))),
		[]modelPart{
			box(colTeam, v(0, 1.08, 0.04), v(0.72, 0.6, 0.64)),
			box(colTeamDark, v(0, 1.46, 0.12), v(0.28, 0.18, 0.34)),
			cyl(colGrey, v(0.62, 1.27, -0.36), 0.27, 1.24).rotated(0, 0, 90),
		},
		pair(box(colTeam, v(0.6, 1.17, 0.04), v(0.15, 0.2, 0.76))),
		pair(box(colTeam, v(0.44, 1.105, 0.66), v(0.12, 0.15, 0.7)).rotated(0, -34, 0)),
		in(grpBarrel, barrel(colDark, v(0, 1.105, 0.34), 0.07, 0.62), ballR(colGlow, v(0, 1.105, 1.03), 0.12)),
	),
	// Needler: thin legs, a small body and a pair of missiles on each
	// shoulder, half raised.
	"bot_aa": cat(
		legs(box(colDark, v(0.23, 0.4, 0), v(0.18, 0.8, 0.26))),
		[]modelPart{
			box(colTeam, v(0, 1.18, 0), v(0.5, 0.56, 0.5)),
			ballR(colGlow, v(0, 1.5, 0.14), 0.13),
			cyl(colDark, v(0.5, 1.3, -0.04), 0.08, 1.0).rotated(0, 0, 90), // axle of the launchers
		},
		pair(box(colTeamDark, v(0.24, 1.46, -0.42), v(0.04, 0.2, 0.44)).rotated(-28, -26, -24)),
		in(grpBarrel, pair(box(colTeamDark, v(0.55, 1.32, -0.04), v(0.3, 0.24, 0.56)).rotated(-42, 0, 0))...),
		in(grpBarrel, pair(barrel(colLight, v(0.62, 1.4, 0.05), 0.05, 0.64).rotated(48, 0, 0))...),
		in(grpBarrel, pair(barrel(colLight, v(0.48, 1.4, 0.05), 0.05, 0.64).rotated(48, 0, 0))...),
	),
	// Firecracker: a fat shell on two short legs, no gun.
	"bot_bomb": cat(
		legs(box(colDark, v(0.44, 0.36, 0.04), v(0.17, 0.72, 0.3))),
		[]modelPart{
			barrel(colTeam, v(0, 0.98, -0.6), 0.46, 1.0),
			barrel(colLight, v(0, 0.98, -0.12), 0.49, 0.26),
			ball(colTeamDark, v(0, 0.98, 0.4), v(0.44, 0.44, 0.34)),
			cyl(colLight, v(0, 1.4, -0.32), 0.13, 0.2),
		},
	),

	// Vehicles: tracks or wheels under a low hull. The tank has a sloped
	// front, turret and barrel; the scout is a wedge on four wheels; the
	// fabricator is short and square, with a flatbed, a cab and a thick
	// two-segment crane instead of a turret.
	"light_tank": cat(
		in(grpBase, pair(box(colDark, v(0.6, 0.2, 0), v(0.34, 0.4, 1.9)))...),
		[]modelPart{
			box(colTeam, v(0, 0.47, -0.2), v(1.0, 0.34, 1.3)),
			wedge(colTeam, v(0, 0.47, 0.7), v(1.0, 0.34, 0.5)),
		},
		in(grpTurret, box(colTeamDark, v(0, 0.82, -0.15), v(0.62, 0.36, 0.72))),
		in(grpBarrel, barrel(colGrey, v(0, 0.84, 0.2), 0.07, 1.0)),
	),
	// Skyhook (mobile AA): a low tracked hull carrying a turntable with a
	// rack of four angled missile tubes (glowing tips) and a mast with a
	// flat radar dish, so it reads as "points at the sky" from any side.
	"aa_vehicle": cat(
		in(grpBase, pair(box(colDark, v(0.6, 0.2, 0), v(0.3, 0.4, 1.7)))...),
		[]modelPart{
			box(colTeam, v(0, 0.45, 0), v(1.0, 0.3, 1.5)),
			wedge(colTeam, v(0, 0.45, 0.9), v(1.0, 0.3, 0.4)),
		},
		in(grpTurret,
			cyl(colGrey, v(0, 0.6, -0.1), 0.45, 0.14),
			box(colTeamDark, v(0, 0.8, -0.25), v(0.7, 0.26, 0.6)),
			// Radar mast and dish at the back.
			cyl(colGrey, v(0, 0.9, -0.62), 0.05, 0.6),
			cone(colTeam, v(0, 1.62, -0.62), 0.3, 0.12).rotated(180, 0, 0).rotated(-30, 0, 0),
		),
		in(grpBarrel,
			// Four tubes in two columns, pitched 60 degrees up.
			cyl(colDark, v(0.2, 0.85, -0.05), 0.1, 0.9).rotated(60, 0, 0),
			cyl(colDark, v(-0.2, 0.85, -0.05), 0.1, 0.9).rotated(60, 0, 0),
			cyl(colDark, v(0.2, 1.0, -0.2), 0.1, 0.9).rotated(60, 0, 0),
			cyl(colDark, v(-0.2, 1.0, -0.2), 0.1, 0.9).rotated(60, 0, 0),
			ballR(colGlow, v(0.2, 1.3, 0.73), 0.09),
			ballR(colGlow, v(-0.2, 1.3, 0.73), 0.09),
			ballR(colGlow, v(0.2, 1.45, 0.58), 0.09),
			ballR(colGlow, v(-0.2, 1.45, 0.58), 0.09),
		),
	),
	"fab_vehicle": cat(
		in(grpBase, pair(box(colDark, v(0.6, 0.19, 0), v(0.3, 0.38, 1.3)))...),
		[]modelPart{
			box(colTeam, v(0, 0.42, 0), v(1.1, 0.3, 1.2)),
			box(colGrey, v(0, 0.6, -0.25), v(0.95, 0.06, 0.65)),
			box(colTeamDark, v(0, 0.78, 0.38), v(0.8, 0.42, 0.4)),
		},
		// The crane slews side to side while building.
		in(grpArm,
			cyl(colDark, v(0, 0.63, -0.3), 0.22, 0.15),
			cyl(colTeam, v(0, 0.75, -0.3), 0.1, 0.75).rotated(-15, 0, 0),
			ballR(colDark, v(0, 1.47, -0.49), 0.13),
			cyl(colTeam, v(0, 1.47, -0.49), 0.09, 0.95).rotated(105, 0, 0),
			ballR(colBuild, v(0, 1.224, 0.428), 0.14),
		),
	),

	// Advanced vehicles: the same tracks, longer and heavier. The Gantry's
	// crane has two booms and a crossbeam with three nozzles; the Warhammer has
	// side armor and a wide turret with twin guns and drums; the Siegebreaker
	// is an open carrier under a fat tube at 45 degrees, with feet at the
	// corners; the Juggernaut a wide, low shell with one short glowing muzzle.
	"fab_vehicle_adv": cat(
		in(grpBase, pair(box(colDark, v(0.67, 0.2, 0), v(0.32, 0.4, 1.85)))...),
		[]modelPart{
			box(colTeam, v(0, 0.46, -0.05), v(1.35, 0.3, 1.75)),
			box(colTeamDark, v(0, 0.78, 0.64), v(1.0, 0.36, 0.5)),
		},
		in(grpArm,
			cyl(colDark, v(0, 0.6, -0.36), 0.32, 0.16),
			box(colGrey, v(0, 0.86, -0.66), v(0.6, 0.3, 0.3)),
			box(colTeam, v(0, 1.55, 0.47), v(1.15, 0.16, 0.22)),
			ballR(colBuild, v(0, 1.36, 0.66), 0.12),
		),
		in(grpArm, pair(cyl(colTeam, v(0.15, 0.78, -0.3), 0.075, 1.08).rotated(45, 0, 0))...),
		in(grpArm, pair(ballR(colBuild, v(0.42, 1.38, 0.64), 0.1))...),
	),
	"tank_adv": cat(
		in(grpBase, pair(box(colDark, v(0.69, 0.2, 0), v(0.34, 0.4, 2.0)))...),
		[]modelPart{
			box(colTeam, v(0, 0.52, -0.2), v(1.15, 0.36, 1.5)),
			wedge(colTeam, v(0, 0.52, 0.78), v(1.15, 0.36, 0.46)),
		},
		pair(box(colTeamDark, v(0.74, 0.44, -0.1), v(0.34, 0.24, 1.6))),
		in(grpTurret, box(colTeam, v(0, 0.89, -0.14), v(1.0, 0.36, 0.9))),
		in(grpTurret, pair(cyl(colGrey, v(0.46, 0.76, -0.4), 0.19, 0.34))...),
		in(grpBarrel, pair(barrel(colDark, v(0.2, 0.885, 0.28), 0.085, 0.96))...),
	),
	"mortar_tank": cat(
		in(grpBase, pair(box(colDark, v(0.57, 0.19, 0), v(0.28, 0.38, 1.7)))...),
		[]modelPart{
			box(colTeam, v(0, 0.44, 0), v(1.2, 0.18, 1.75)),
			wedge(colTeam, v(0, 0.61, 0.66), v(1.0, 0.18, 0.44)),
		},
		pair(cyl(colGrey, v(0.92, 0.1, 0.74), 0.07, 0.46)),
		pair(cyl(colGrey, v(0.92, 0.1, -0.74), 0.07, 0.46)),
		pair(box(colDark, v(0.78, 0.44, 0.7), v(0.32, 0.08, 0.1))),
		pair(box(colDark, v(0.78, 0.44, -0.7), v(0.32, 0.08, 0.1))),
		in(grpTurret, cyl(colGrey, v(0, 0.53, -0.16), 0.52, 0.1)),
		in(grpTurret, pair(box(colTeamDark, v(0.29, 0.82, -0.16), v(0.12, 0.42, 0.6)))...),
		in(grpBarrel,
			cyl(colDark, v(0, 0.63, -0.39), 0.2, 1.2).rotated(45, 0, 0),
			cyl(colGrey, v(0, 1.37, 0.35), 0.24, 0.2).rotated(45, 0, 0),
		),
	),
	"flame_tank": cat(
		in(grpBase, pair(box(colDark, v(0.75, 0.135, 0), v(0.38, 0.27, 1.8)))...),
		[]modelPart{
			box(colTeam, v(0, 0.4, -0.15), v(1.9, 0.26, 1.5)),
			wedge(colTeam, v(0, 0.4, 0.78), v(1.9, 0.26, 0.4)),
			box(colGrey, v(0, 0.22, 0.99), v(1.2, 0.2, 0.16)),
			cyl(colGrey, v(-0.5, 0.58, -0.62), 0.12, 1.0).rotated(0, 0, -90),
		},
		in(grpTurret, cyl(colTeamDark, v(0, 0.53, 0), 0.54, 0.26)),
		in(grpBarrel,
			barrel(colDark, v(0, 0.69, 0.3), 0.19, 0.5),
			barrel(colGrey, v(0, 0.69, 0.76), 0.25, 0.22),
			ball(colGlow, v(0, 0.69, 0.98), v(0.17, 0.17, 0.05)),
		),
	),
	// Ripper: an open buggy, four big wheels around a narrow hull, twin guns on
	// a post at the back.
	"attack_vehicle": cat(
		in(grpBase, pair(cyl(colDark, v(0.58, 0.3, 0.61), 0.3, 0.25).rotated(0, 0, -90))...),
		in(grpBase, pair(cyl(colDark, v(0.58, 0.3, -0.62), 0.3, 0.25).rotated(0, 0, -90))...),
		[]modelPart{
			box(colGrey, v(0, 0.33, 0), v(1.1, 0.08, 1.1)),
			box(colTeam, v(0, 0.44, -0.25), v(0.56, 0.28, 1.35)),
			wedge(colTeam, v(0, 0.44, 0.72), v(0.5, 0.28, 0.62)),
		},
		pair(box(colTeam, v(0.71, 0.64, 0.61), v(0.28, 0.05, 0.52))),
		pair(box(colTeam, v(0.71, 0.64, -0.62), v(0.28, 0.05, 0.52))),
		in(grpTurret,
			cyl(colGrey, v(0, 0.58, -0.28), 0.12, 0.3),
			box(colTeamDark, v(0, 0.98, -0.28), v(0.68, 0.3, 0.24)),
		),
		in(grpBarrel, pair(barrel(colDark, v(0.105, 0.98, -0.16), 0.055, 0.9))...),
	),
	// Kiln: a slab of a prow, a wide flat nozzle glowing at the end, and two
	// fuel tanks lying at the back.
	"tank_armor": cat(
		in(grpBase, pair(box(colDark, v(0.66, 0.2, -0.05), v(0.32, 0.4, 1.6)))...),
		[]modelPart{
			box(colTeam, v(0, 0.46, -0.12), v(1.3, 0.28, 1.5)),
			box(colTeamDark, v(0, 0.36, 0.84), v(1.8, 0.5, 0.18)).rotated(-20, 0, 0),
		},
		pair(barrel(colLight, v(0.285, 0.665, -0.95), 0.18, 0.54)),
		in(grpTurret, box(colTeamDark, v(0, 0.78, 0.12), v(0.8, 0.36, 0.66))),
		in(grpBarrel,
			barrel(colDark, v(0, 0.8, 0.4), 0.13, 0.3),
			box(colGrey, v(0, 0.8, 0.82), v(0.88, 0.24, 0.34)),
			box(colGlow, v(0, 0.8, 0.99), v(0.72, 0.12, 0.04)),
		),
	),
	// Skimmer: a dart on three wheels under a mast with a turning scanner.
	"land_scout": cat(
		in(grpBase, pair(cyl(colDark, v(0.63, 0.25, 0.42), 0.25, 0.18).rotated(0, 0, -90))...),
		in(grpBase, cyl(colDark, v(-0.14, 0.33, -0.74), 0.33, 0.28).rotated(0, 0, -90)),
		[]modelPart{
			box(colTeam, v(0, 0.43, -0.15), v(0.5, 0.34, 0.6)),
			wedge(colTeam, v(0, 0.43, 0.6), v(0.5, 0.34, 0.9)),
			box(colGrey, v(0, 0.33, 0.36), v(1.3, 0.07, 0.24)),
			box(colTeamDark, v(0, 0.69, -0.74), v(0.32, 0.06, 0.7)),
			cyl(colGrey, v(0, 0.6, -0.14), 0.06, 0.66),
			cyl(colDark, v(0, 1.24, -0.14), 0.14, 0.26),
			ballR(colGlow, v(0, 1.52, -0.14), 0.07),
		},
		pair(box(colTeam, v(0.72, 0.53, 0.42), v(0.22, 0.05, 0.5))),
		in(grpRotor, box(colTeamDark, v(0, 1.38, -0.14), v(1.0, 0.3, 0.08))),
	),

	// Air: the fighter is a cone fuselage with swept wings and a tail fin; the
	// bomber a fat fuselage with straight wings and two engines; the
	// fabricator a quad-rotor drone.
	"fighter": cat(
		[]modelPart{
			cone(colTeam, v(0, 0.6, -0.9), 0.24, 2.0).rotated(90, 0, 0),
			cyl(colDark, v(0, 0.6, -1.15), 0.17, 0.3).rotated(90, 0, 0),
			wedge(colTeam, v(0, 0.86, -0.85), v(0.05, 0.42, 0.5)),
		},
		pair(wedge(colTeamDark, v(0.62, 0.6, -0.4), v(0.05, 0.8, 0.9)).rotated(0, 0, -90)),
	),
	"bomber": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.6, -0.9), 0.36, 1.6).rotated(90, 0, 0),
			ball(colTeamDark, v(0, 0.6, 0.7), v(0.36, 0.32, 0.4)),
			box(colGrey, v(0, 0.66, -0.05), v(2.2, 0.08, 0.5)),
			box(colTeam, v(0, 0.92, -0.8), v(0.06, 0.4, 0.3)),
			box(colGrey, v(0, 0.7, -0.85), v(0.8, 0.05, 0.25)),
		},
		pair(cyl(colDark, v(0.6, 0.5, -0.4), 0.12, 0.6).rotated(90, 0, 0)),
	),
	"fab_air": cat(
		[]modelPart{
			ball(colTeam, v(0, 0.6, 0), v(0.42, 0.3, 0.42)),
			box(colDark, v(0, 0.66, 0), v(1.7, 0.07, 0.1)).rotated(0, 45, 0),
			box(colDark, v(0, 0.66, 0), v(1.7, 0.07, 0.1)).rotated(0, -45, 0),
			ballR(colBuild, v(0, 0.32, 0), 0.13),
		},
		pair(cyl(colGrey, v(0.6, 0.7, 0.6), 0.32, 0.04)),
		pair(cyl(colGrey, v(0.6, 0.7, -0.6), 0.32, 0.04)),
		// Rotor blades, spinning about their own centers (anim.go).
		in(grpRotor, pair(box(colDark, v(0.6, 0.755, 0.6), v(0.7, 0.02, 0.08)))...),
		in(grpRotor, pair(box(colDark, v(0.6, 0.755, -0.6), v(0.7, 0.02, 0.08)).rotated(0, 90, 0))...),
	),

	// The scout plane: wings swept forward, a glowing eye and a sensor disc.
	"air_scout": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.6, -0.55), 0.17, 1.15).rotated(90, 0, 0),
			ballR(colGlow, v(0, 0.6, 0.64), 0.15),
			cyl(colDark, v(0, 0.6, -0.8), 0.13, 0.28).rotated(90, 0, 0),
			cyl(colDark, v(0, 0.72, -0.13), 0.05, 0.14),
			cyl(colLight, v(0, 0.84, -0.13), 0.32, 0.09),
		},
		pair(box(colTeam, v(0.52, 0.61, 0.0), v(0.92, 0.06, 0.34)).rotated(0, -28, 0)),
		pair(cyl(colGrey, v(0.94, 0.61, 0.0), 0.05, 0.5).rotated(90, 0, 0)),
		pair(box(colTeamDark, v(0.24, 0.82, -0.68), v(0.05, 0.42, 0.28)).rotated(0, 0, -38)),
	),

	// Advanced aircraft: the Skywright has a longer body with tanks, a glowing
	// lifter between the rotors on each side and two arms past its nose; the
	// Vulture two big fans with claws hooked forward around its guns; the
	// Falcon a nacelle and a long gun on both sides of its nose; the Stormcrow
	// a slab with six engines and two tail booms.
	"fab_air_adv": cat(
		[]modelPart{
			ball(colTeam, v(0, 0.62, -0.02), v(0.32, 0.24, 0.66)),
			box(colDark, v(0, 0.68, 0.6), v(1.2, 0.07, 0.1)),
			box(colDark, v(0, 0.68, -0.4), v(1.2, 0.07, 0.1)),
			box(colGrey, v(0, 0.62, -0.02), v(1.0, 0.09, 0.2)),
		},
		pair(cyl(colGrey, v(0.13, 0.86, -0.5), 0.11, 0.6).rotated(90, 0, 0)),
		pair(cyl(colTeamDark, v(0.57, 0.53, -0.02), 0.21, 0.16)),
		pair(cyl(colGlow, v(0.57, 0.6, -0.02), 0.14, 0.1)),
		pair(cyl(colTeam, v(0.73, 0.66, 0.6), 0.35, 0.06)),
		pair(cyl(colTeam, v(0.73, 0.66, -0.64), 0.35, 0.06)),
		in(grpRotor, pair(box(colDark, v(0.73, 0.74, 0.6), v(0.64, 0.02, 0.1)))...),
		in(grpRotor, pair(box(colDark, v(0.73, 0.74, -0.64), v(0.64, 0.02, 0.1)).rotated(0, 90, 0))...),
		in(grpArm, pair(cyl(colGrey, v(0.2, 0.42, 0.3), 0.06, 0.52).rotated(94, 0, 0))...),
		in(grpArm, pair(cyl(colGrey, v(0.2, 0.4, 0.8), 0.055, 0.34).rotated(146, 0, 0))...),
		in(grpArm, pair(ballR(colBuild, v(0.2, 0.08, 1.02), 0.09))...),
	),
	"gunship": cat(
		[]modelPart{
			ball(colTeam, v(0, 0.64, 0.05), v(0.28, 0.25, 0.5)),
			wedge(colTeamDark, v(0, 0.52, 0.6), v(0.28, 0.18, 0.36)),
			cyl(colDark, v(0, 0.68, -0.9), 0.08, 0.6).rotated(90, 0, 0),
			box(colTeam, v(0, 0.7, -0.92), v(0.8, 0.04, 0.24)),
			box(colGlow, v(0, 0.87, -0.06), v(0.05, 0.05, 0.4)),
		},
		pair(cyl(colGrey, v(0.6, 0.57, -0.08), 0.36, 0.1)),
		pair(box(colTeam, v(0.6, 0.62, 0.35), v(0.8, 0.1, 0.18))),
		pair(box(colTeamDark, v(0.99, 0.62, 0.0), v(0.14, 0.13, 0.5))),
		pair(box(colTeam, v(0.98, 0.62, 0.52), v(0.13, 0.1, 0.62)).rotated(0, -8, 0)),
		pair(cyl(colDark, v(0.2, 0.72, -0.56), 0.075, 0.4).rotated(90, 0, 0)),
		in(grpRotor, pair(box(colDark, v(0.6, 0.69, -0.08), v(0.64, 0.02, 0.1)))...),
		in(grpBarrel, pair(barrel(colDark, v(0.43, 0.5, 0.2), 0.065, 0.85))...),
	),
	"fighter_adv": cat(
		[]modelPart{
			cone(colTeam, v(0, 0.6, -0.7), 0.24, 1.8).rotated(90, 0, 0),
			box(colTeamDark, v(0, 0.76, -0.2), v(0.14, 0.12, 0.8)),
			cyl(colDark, v(0, 0.62, -0.95), 0.1, 0.3).rotated(90, 0, 0),
		},
		pair(box(colGrey, v(0.32, 0.6, -0.2), v(0.23, 0.23, 1.1))),
		pair(cyl(colDark, v(0.32, 0.6, -0.98), 0.12, 0.3).rotated(90, 0, 0)),
		pair(wedge(colTeam, v(0.75, 0.58, -0.32), v(0.06, 0.64, 1.08)).rotated(0, 0, -90)),
		pair(wedge(colTeam, v(0.42, 0.88, -0.7), v(0.05, 0.46, 0.6)).rotated(0, 0, -16)),
		in(grpBarrel, pair(barrel(colDark, v(0.355, 0.635, 0.3), 0.05, 0.7))...),
		in(grpBarrel, pair(barrel(colGlow, v(0.355, 0.635, 0.5), 0.06, 0.08))...),
	),
	"bomber_adv": cat(
		[]modelPart{
			box(colTeam, v(0, 0.64, 0), v(0.4, 0.42, 1.1)),
			ball(colTeamDark, v(0, 0.6, 0.55), v(0.2, 0.2, 0.42)),
			box(colGrey, v(0, 0.64, 0), v(2.1, 0.09, 0.56)),
			box(colGrey, v(0, 0.86, -0.05), v(0.2, 0.06, 0.8)),
			box(colTeam, v(0, 0.74, -0.93), v(1.1, 0.05, 0.24)),
		},
		pair(box(colTeam, v(0.29, 0.64, 0), v(0.24, 0.26, 0.96))),
		pair(box(colTeam, v(0.56, 0.65, -0.02), v(0.34, 0.12, 0.74))),
		pair(cyl(colDark, v(0.525, 0.585, -0.5), 0.095, 1.0).rotated(90, 0, 0)),
		pair(cyl(colDark, v(0.745, 0.59, -0.48), 0.085, 0.85).rotated(90, 0, 0)),
		pair(cyl(colDark, v(0.945, 0.6, -0.44), 0.075, 0.68).rotated(90, 0, 0)),
		pair(box(colDark, v(0.31, 0.7, -0.74), v(0.08, 0.08, 0.56))),
		pair(box(colTeam, v(0.33, 0.9, -0.95), v(0.05, 0.36, 0.26)).rotated(0, 0, -8)),
	),

	// Naval: pointed hulls. The frigate has a bridge, mast and one turret;
	// the destroyer is longer with a funnel and turrets fore and aft; the
	// fabricator is short and wide with a crane.
	"frigate": cat(
		hull(colTeam, 0.8, 2.2, 0.6, 0.3),
		[]modelPart{
			box(colLight, v(0, 0.45, -0.25), v(0.5, 0.3, 0.6)),
			cyl(colDark, v(0, 0.6, -0.35), 0.04, 0.55),
		},
		in(grpTurret, cyl(colGrey, v(0, 0.3, 0.45), 0.17, 0.14)),
		in(grpBarrel, barrel(colDark, v(0, 0.38, 0.5), 0.04, 0.5)),
	),
	"destroyer": cat(
		hull(colTeam, 0.75, 2.3, 0.6, 0.32),
		[]modelPart{
			box(colLight, v(0, 0.5, -0.1), v(0.5, 0.36, 0.7)),
			box(colLight, v(0, 0.78, -0.2), v(0.32, 0.2, 0.32)),
			cyl(colDark, v(0, 0.6, -0.6), 0.1, 0.4),
		},
		// Turrets fore and aft; the aft one rests facing backward.
		in(grpTurret, cyl(colGrey, v(0, 0.32, 0.55), 0.17, 0.14)),
		in(grpBarrel, pair(barrel(colDark, v(0.05, 0.4, 0.6), 0.03, 0.5))...),
		in(grpTurret2, cyl(colGrey, v(0, 0.32, -0.8), 0.17, 0.14)),
		in(grpBarrel2, pair(cyl(colDark, v(0.05, 0.4, -0.85), 0.03, 0.4).rotated(-90, 0, 0))...),
	),
	"fab_ship": cat(
		hull(colTeam, 1.0, 1.8, 0.25, 0.3),
		[]modelPart{
			box(colGrey, v(0, 0.32, 0.05), v(0.85, 0.04, 1.1)),
			box(colLight, v(0, 0.48, -0.6), v(0.6, 0.32, 0.4)),
		},
		in(grpArm,
			cyl(colDark, v(0, 0.3, 0.2), 0.16, 0.25),
			cyl(colTeam, v(0, 0.5, 0.2), 0.08, 0.85).rotated(50, 0, 0),
			ballR(colBuild, v(0, 1.05, 0.85), 0.14),
		),
	),

	// The patrol boat: a narrow hull between two floats, with a twin gun.
	"sea_scout": cat(
		hull(colTeam, 0.42, 2.1, 0.8, 0.29),
		[]modelPart{
			box(colTeamDark, v(0, 0.2, -0.44), v(1.2, 0.08, 0.56)),
			box(colLight, v(0, 0.39, -0.14), v(0.3, 0.2, 0.52)),
			box(colTeam, v(0, 0.51, -0.2), v(0.26, 0.05, 0.44)),
			cyl(colDark, v(0, 0.3, -0.62), 0.03, 0.36),
			box(colGrey, v(0, 0.68, -0.62), v(0.3, 0.05, 0.06)),
		},
		pair(box(colTeam, v(0.62, 0.11, -0.45), v(0.16, 0.22, 1.05))),
		pair(cone(colTeam, v(0.62, 0.11, 0.07), 0.1, 0.32).rotated(90, 0, 0)),
		pair(cyl(colGlow, v(0.13, 0.2, -1.09), 0.06, 0.06).rotated(90, 0, 0)),
		in(grpTurret, cyl(colGrey, v(0, 0.29, 0.46), 0.14, 0.14)),
		in(grpBarrel, pair(barrel(colDark, v(0.045, 0.38, 0.52), 0.026, 0.41))...),
	),

	// Advanced ships. The Dockmaster has two hulls, a wheelhouse across the
	// stern and a gantry over the gap; the Tempest two great missiles on one
	// launcher, a pyramid with a turning radar and a dish astern; the
	// Dreadnought a tower between two turntables, each with two triple turrets.
	"fab_ship_adv": cat(
		shift(0.43, hull(colTeam, 0.34, 2.05, 0.4, 0.28)),
		shift(-0.43, hull(colTeam, 0.34, 2.05, 0.4, 0.28)),
		[]modelPart{
			box(colGrey, v(0, 0.2, -0.56), v(0.6, 0.2, 0.84)),
			box(colLight, v(0, 0.38, -0.66), v(0.8, 0.2, 0.46)),
			box(colTeamDark, v(0, 0.56, -0.64), v(0.7, 0.18, 0.36)),
		},
		in(grpArm, pair(box(colGrey, v(0.43, 0.6, 0.22), v(0.14, 0.64, 0.3)))...),
		in(grpArm,
			box(colTeam, v(0, 0.96, 0.22), v(1.04, 0.13, 0.26)),
			box(colTeamDark, v(0, 1.06, 0.34), v(0.2, 0.1, 1.05)),
			ballR(colBuild, v(0, 0.84, 0.86), 0.13),
		),
		in(grpArm, pair(ballR(colBuild, v(0.2, 0.76, 0.2), 0.08))...),
	),
	"missile_ship": cat(
		hull(colTeam, 0.76, 2.3, 0.7, 0.28),
		[]modelPart{
			box(colLight, v(0, 0.35, -0.45), v(0.6, 0.14, 0.6)),
			box(colTeamDark, v(0, 0.61, -0.36), v(0.34, 0.38, 0.34)),
			cyl(colGrey, v(0, 0.28, -0.93), 0.05, 0.16),
			cyl(colGrey, v(0, 0.4, -0.92), 0.21, 0.05).rotated(-38, 0, 0),
		},
		in(grpRotor, box(colTeam, v(0, 0.92, -0.36), v(0.62, 0.22, 0.08))),
		in(grpTurret, cyl(colGrey, v(0, 0.28, 0.42), 0.2, 0.24)),
		in(grpBarrel, pair(cyl(colLight, v(0.155, 0.437, 0.06), 0.08, 0.82).rotated(64, 0, 0))...),
		in(grpBarrel, pair(cone(colTeam, v(0.155, 0.796, 0.797), 0.08, 0.18).rotated(64, 0, 0))...),
	),
	"battleship": cat(
		hull(colTeam, 0.78, 2.4, 0.8, 0.29),
		[]modelPart{
			box(colLight, v(0, 0.35, -0.1), v(0.62, 0.14, 0.58)),
			box(colTeamDark, v(0, 0.49, -0.03), v(0.44, 0.14, 0.34)),
			box(colLight, v(0, 0.7, 0), v(0.26, 0.3, 0.2)),
			box(colTeam, v(0, 0.89, 0.02), v(0.36, 0.1, 0.24)),
			cyl(colDark, v(0, 0.42, -0.29), 0.1, 0.36),
		},
		// Two triple turrets on each turntable; the aft one rests facing backward.
		in(grpTurret, cyl(colGrey, v(0, 0.29, 0.54), 0.27, 0.08)),
		in(grpTurret, pair(box(colTeam, v(0.146, 0.44, 0.53), v(0.2, 0.14, 0.36)))...),
		in(grpBarrel, tripleGuns(0.477, 0.68, 0.56)...),
		in(grpTurret2, cyl(colGrey, v(0, 0.29, -0.73), 0.27, 0.05)),
		in(grpTurret2, pair(box(colTeam, v(0.146, 0.41, -0.72), v(0.2, 0.14, 0.36)))...),
		in(grpBarrel2, tripleGuns(0.447, -0.87, -0.41)...),
	),

	// Economy and defense.
	"metal_extractor": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.15),
			cyl(colTeam, v(0, 0.15, 0), 0.75, 0.3),
			cyl(colGrey, v(0, 0.45, 0), 0.28, 1.0),
			cone(colTeamDark, v(0, 1.45, 0), 0.42, 0.35),
		},
		// The crossbars turn slowly while the extractor works.
		in(grpRotor,
			box(colGrey, v(0, 0.7, 0), v(1.1, 0.12, 0.12)),
			box(colGrey, v(0, 0.7, 0), v(0.12, 0.12, 1.1)),
		),
	),
	"energy_plant": cat(
		[]modelPart{
			box(colDark, v(0, 0.1, 0), v(1.5, 0.2, 1.5)),
			cyl(colTeam, v(0, 0.2, 0), 0.38, 1.25),
			ballR(colGlow, v(0, 1.5, 0), 0.3),
		},
		pair(box(colPanel, v(0.78, 0.75, 0), v(0.06, 0.85, 0.85)).rotated(0, 0, -15)),
		[]modelPart{
			box(colPanel, v(0, 0.75, 0.78), v(0.85, 0.85, 0.06)).rotated(15, 0, 0),
			box(colPanel, v(0, 0.75, -0.78), v(0.85, 0.85, 0.06)).rotated(-15, 0, 0),
		},
	),
	// Advanced Extractor: a taller drilling tower on four buttresses, with a
	// bucket wheel and a second head turning above it.
	"metal_extractor_adv": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.15),
			cyl(colGrey, v(0, 0.15, 0), 0.42, 0.9),
			cyl(colTeam, v(0, 1.02, 0), 0.58, 0.18),
			cyl(colGrey, v(0, 1.2, 0), 0.2, 0.62),
			cyl(colTeam, v(0, 1.78, 0), 0.4, 0.16),
			cone(colTeamDark, v(0, 1.94, 0), 0.36, 0.3),
		},
		pair(box(colTeam, v(0.5, 0.55, 0.5), v(0.26, 0.96, 0.4)).rotated(-14, 45, 0)),
		pair(box(colTeam, v(0.5, 0.55, -0.5), v(0.26, 0.96, 0.4)).rotated(-14, 135, 0)),
		in(grpRotor,
			cyl(colGrey, v(0, 1.29, 0), 0.62, 0.07),
			box(colLight, v(0, 1.33, 0), v(1.6, 0.16, 0.18)),
			box(colLight, v(0, 1.33, 0), v(0.18, 0.16, 1.6)),
			box(colGrey, v(0, 1.64, 0), v(1.0, 0.13, 0.13)).rotated(0, 45, 0),
			box(colGrey, v(0, 1.64, 0), v(0.13, 0.13, 1.0)).rotated(0, 45, 0),
		),
	),
	// Advanced Energy Plant: a huge core between four claws, over low panels.
	"energy_plant_adv": cat(
		[]modelPart{
			box(colDark, v(0, 0.1, 0), v(1.84, 0.2, 1.84)),
			cyl(colTeam, v(0, 0.2, 0), 0.46, 0.75),
			ballR(colGlow, v(0, 1.28, 0), 0.42),
			cyl(colGrey, v(0, 1.22, 0), 0.56, 0.12),
			box(colPanel, v(0, 0.53, 0.85), v(0.78, 0.05, 0.62)).rotated(-42, 0, 0),
			box(colPanel, v(0, 0.53, -0.85), v(0.78, 0.05, 0.62)).rotated(42, 0, 0),
		},
		pair(box(colPanel, v(0.85, 0.53, 0), v(0.62, 0.05, 0.78)).rotated(0, 0, 42)),
		pair(box(colTeam, v(0.58, 0.74, 0.58), v(0.22, 1.1, 0.28)).rotated(-10, 45, 0)),
		pair(box(colTeam, v(0.58, 0.74, -0.58), v(0.22, 1.1, 0.28)).rotated(-10, 135, 0)),
		pair(box(colTeamDark, v(0.41, 1.52, 0.41), v(0.18, 0.66, 0.18)).rotated(-28, 45, 0)),
		pair(box(colTeamDark, v(0.41, 1.52, -0.41), v(0.18, 0.66, 0.18)).rotated(-28, 135, 0)),
	),
	"metal_storage": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.15),
			cyl(colGrey, v(0, 0.15, 0), 0.85, 0.9),
			cyl(colTeam, v(0, 0.3, 0), 0.9, 0.18),
			cyl(colTeam, v(0, 0.75, 0), 0.9, 0.18),
			cyl(colTeamDark, v(0, 1.05, 0), 0.7, 0.12),
		},
	),
	"energy_storage": cat(
		[]modelPart{
			box(colDark, v(0, 0.1, 0), v(1.3, 0.2, 1.3)),
			cyl(colTeam, v(0, 0.2, 0), 0.45, 0.2),
			cyl(colGlow, v(0, 0.4, 0), 0.32, 1.3),
			ballR(colGlow, v(0, 1.7, 0), 0.32),
			cyl(colTeam, v(0, 1.55, 0), 0.45, 0.1),
		},
	),
	"laser_tower": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.9, 0.28),
			cyl(colGrey, v(0, 0.28, 0), 0.42, 0.55),
		},
		in(grpTurret,
			box(colTeam, v(0, 1.03, 0), v(0.8, 0.48, 0.9)),
			box(colTeamDark, v(0, 1.33, -0.15), v(0.4, 0.12, 0.4)),
		),
		in(grpBarrel, barrel(colDark, v(0, 1.05, 0.4), 0.09, 0.85)),
	),
	// Advanced Laser Tower: a taller, two-step base, capacitors on the
	// turret's shoulders and a bundle of four barrels.
	"laser_tower_adv": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.98, 0.3),
			cyl(colTeamDark, v(0, 0.3, 0), 0.7, 0.36),
			cyl(colGrey, v(0, 0.66, 0), 0.46, 0.42),
		},
		in(grpTurret,
			box(colTeam, v(0, 1.32, 0), v(0.86, 0.48, 0.96)),
			box(colTeamDark, v(0, 1.2, 0), v(1.44, 0.2, 0.62)),
		),
		in(grpTurret, pair(cyl(colGlow, v(0.575, 1.3, 0.1), 0.1, 0.28))...),
		in(grpTurret, pair(cyl(colGlow, v(0.575, 1.3, -0.2), 0.1, 0.28))...),
		in(grpBarrel, pair(barrel(colDark, v(0.07, 1.4, 0.36), 0.055, 0.94))...),
		in(grpBarrel, pair(barrel(colDark, v(0.07, 1.26, 0.36), 0.055, 0.94))...),
		in(grpBarrel, barrel(colGrey, v(0, 1.33, 1.02), 0.17, 0.1)),
	),
	// AA Turret: a squat, wide-based bunker (two stacked discs) with a team
	// colored turret ring and two long barrels pitched 65 degrees skyward on
	// either side of a glowing sensor; clearly different from the laser
	// tower's flat cannon.
	"aa_turret": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.2),
			cyl(colGrey, v(0, 0.2, 0), 0.75, 0.3),
			cyl(colTeam, v(0, 0.5, 0), 0.55, 0.2),
		},
		in(grpTurret,
			box(colTeamDark, v(0, 0.85, 0), v(0.9, 0.34, 0.6)),
			ballR(colGlow, v(0, 1.08, 0.1), 0.14),
		),
		in(grpBarrel,
			cyl(colDark, v(0.3, 0.9, 0), 0.09, 1.15).rotated(65, 0, 0),
			cyl(colDark, v(-0.3, 0.9, 0), 0.09, 1.15).rotated(65, 0, 0),
			cyl(colGrey, v(0.3, 1.386, 1.042), 0.12, 0.2).rotated(65, 0, 0),
			cyl(colGrey, v(-0.3, 1.386, 1.042), 0.12, 0.2).rotated(65, 0, 0),
		),
	),

	// Flak Cannon: the AA Turret a story taller, with magazines on the corners,
	// two stacked pairs of fat barrels and a big dish.
	"flak_cannon": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.22),
			cyl(colGrey, v(0, 0.22, 0), 0.8, 0.22),
			cyl(colTeam, v(0, 0.44, 0), 0.64, 0.34),
		},
		pair(box(colTeamDark, v(0.56, 0.3, 0.56), v(0.4, 0.38, 0.36)).rotated(0, 45, 0)),
		pair(box(colTeamDark, v(0.56, 0.3, -0.56), v(0.4, 0.38, 0.36)).rotated(0, 135, 0)),
		in(grpTurret,
			box(colTeamDark, v(0, 0.98, -0.06), v(0.4, 0.44, 0.8)),
			ballR(colGlow, v(0, 1.18, 0.22), 0.14),
			cone(colGrey, v(0, 1.64, -0.2), 0.3, 0.16).rotated(-132, 0, 0),
			cyl(colGrey, v(0, 1.15, -0.3), 0.05, 0.42),
		),
		in(grpTurret, pair(box(colTeam, v(0.62, 1.02, -0.04), v(0.16, 0.5, 0.64)))...),
		in(grpTurret, cyl(colDark, v(0.57, 1.1, 0), 0.08, 1.14).rotated(0, 0, 90)), // axle
		in(grpBarrel, pair(box(colTeam, v(0.375, 1.12, 0.04), v(0.24, 0.34, 0.5)).rotated(-30, 0, 0))...),
		in(grpBarrel, pair(cyl(colDark, v(0.375, 1.18, -0.05), 0.065, 1.156).rotated(60, 0, 0))...),
		in(grpBarrel, pair(cyl(colDark, v(0.375, 1.02, 0.05), 0.065, 1.156).rotated(60, 0, 0))...),
		in(grpBarrel, pair(box(colGrey, v(0.375, 1.47, 0.63), v(0.17, 0.35, 0.12)).rotated(-30, 0, 0))...),
	),

	// Radar: a wide scanner turning on a mast over a hexagonal bunker.
	"radar": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.18),
			cyl(colTeam, v(0, 0.18, 0), 0.6, 0.35),
			cyl(colGrey, v(0, 0.53, 0), 0.12, 0.95),
			ballR(colGlow, v(0, 1.48, 0), 0.16),
			cyl(colGrey, v(0, 1.45, 0), 0.2, 0.1),
		},
		in(grpRotor, box(colTeamDark, v(0, 1.79, 0), v(1.5, 0.5, 0.12))),
	),
	// Advanced Radar: two scanners back to back on a braced tower, a dome on
	// top and glowing coils around its foot.
	"radar_adv": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.05, 0.2),
			cyl(colGrey, v(0, 0.2, 0), 0.76, 0.14),
			cyl(colTeam, v(0, 0.34, 0), 0.48, 0.34),
			cyl(colGrey, v(0, 0.68, 0), 0.27, 0.5),
			cyl(colGlow, v(0, 0.86, 0), 0.3, 0.07),
			cyl(colDark, v(0, 1.18, 0), 0.4, 0.14),
		},
		pair(box(colTeam, v(0.52, 0.5, 0), v(0.62, 0.5, 0.18))),
		[]modelPart{box(colTeam, v(0, 0.5, 0.52), v(0.18, 0.5, 0.62)), box(colTeam, v(0, 0.5, -0.52), v(0.18, 0.5, 0.62))},
		pair(cyl(colGlow, v(0.47, 0.34, 0.47), 0.11, 0.36)),
		pair(cyl(colGlow, v(0.47, 0.34, -0.47), 0.11, 0.36)),
		// Everything on the axis: rotor parts spin about their own centers.
		in(grpRotor,
			box(colDark, v(0, 1.42, 0), v(0.4, 0.24, 0.4)),
			box(colTeamDark, v(0, 1.82, 0), v(1.76, 0.72, 0.4)),
			box(colGrey, v(0, 1.82, 0), v(1.52, 0.5, 0.46)),
			box(colGlow, v(0, 1.72, 0), v(0.36, 0.08, 1.4)),
		),
		[]modelPart{ballR(colLight, v(0, 2.2, 0), 0.18)},
	),
	// Artillery Turret: one thick gun raised at 40 degrees over a ring of armor.
	"artillery_turret": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.25),
			cyl(colTeamDark, v(0, 0.25, 0), 0.7, 0.12),
		},
		in(grpTurret,
			box(colTeam, v(0, 0.62, -0.08), v(0.85, 0.5, 0.95)),
			box(colGrey, v(0, 0.92, -0.2), v(0.5, 0.2, 0.6)),
		),
		in(grpBarrel,
			cyl(colDark, v(0, 0.75, 0.05), 0.13, 1.25).rotated(50, 0, 0),
			cyl(colGrey, v(0, 1.45, 0.89), 0.17, 0.18).rotated(50, 0, 0),
		),
	),

	// Siege Cannon: a stepped barrel as long as its emplacement is wide.
	"siege_cannon": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.05, 0.2),
			cyl(colGrey, v(0, 0.2, 0), 0.76, 0.14),
		},
		pair(box(colTeam, v(0.9, 0.22, 0), v(0.36, 0.44, 0.28))),
		pair(box(colTeam, v(0.45, 0.22, 0.78), v(0.28, 0.44, 0.36)).rotated(0, 30, 0)),
		pair(box(colTeam, v(0.45, 0.22, -0.78), v(0.28, 0.44, 0.36)).rotated(0, -30, 0)),
		in(grpTurret, box(colTeamDark, v(0, 0.44, 0), v(1.0, 0.2, 1.0))),
		in(grpTurret, pair(box(colTeam, v(0.35, 0.74, -0.08), v(0.15, 0.5, 0.56)))...),
		in(grpBarrel,
			cyl(colTeam, v(0, 0.532, -0.497), 0.22, 0.6).rotated(48, 0, 0),
			cyl(colDark, v(0, 0.907, -0.081), 0.155, 0.5).rotated(48, 0, 0),
			cyl(colDark, v(0, 1.2, 0.246), 0.105, 0.8).rotated(48, 0, 0),
			cyl(colGrey, v(0, 1.67, 0.766), 0.14, 0.18).rotated(48, 0, 0),
			cyl(colGlow, v(0, 1.05, 0.08), 0.17, 0.05).rotated(48, 0, 0),
			cyl(colGlow, v(0, 1.12, 0.154), 0.17, 0.05).rotated(48, 0, 0),
		),
	),

	// Skylance: a slim round tower with a tall fork pointing 70 degrees up,
	// a glowing coil between its prongs.
	"anti_orbital_turret": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.98, 0.12),
			cyl(colGrey, v(0, 0.12, 0), 0.66, 0.14),
			cyl(colDark, v(0, 0.26, 0), 0.32, 0.48),
			box(colTeam, v(0, 0.3, 0.58), v(0.22, 0.4, 0.56)),
		},
		pair(box(colTeam, v(0.502, 0.3, -0.29), v(0.22, 0.4, 0.56)).rotated(0, 120, 0)),
		in(grpTurret, cyl(colGrey, v(0, 0.74, 0), 0.44, 0.08)),
		in(grpTurret, pair(box(colTeam, v(0.4, 1.0, 0), v(0.12, 0.42, 0.42)))...),
		in(grpBarrel,
			cyl(colDark, v(0, 0.88, -0.066), 0.16, 0.36).rotated(20, 0, 0),
			cyl(colGlow, v(0, 1.18, 0.044), 0.1, 0.5).rotated(20, 0, 0),
		),
		in(grpBarrel, pair(box(colTeam, v(0.21, 1.36, 0.109), v(0.1, 0.5, 0.2)).rotated(20, 0, 0))...),
		in(grpBarrel, pair(box(colGrey, v(0.18, 1.755, 0.253), v(0.07, 0.36, 0.13)).rotated(20, 0, 0))...),
	),

	// Ballista: one big missile on a rail, 45 degrees up, over an armored
	// square base; two more stand ready behind it under a yellow hoist.
	"missile_tower": cat(
		[]modelPart{
			box(colDark, v(0, 0.08, 0), v(2.02, 0.2, 2.02)),
			box(colGrey, v(0, 0.28, 0), v(1.7, 0.24, 1.7)),
		},
		pair(box(colTeam, v(0.74, 0.3, 0.74), v(0.42, 0.36, 0.42))),
		pair(box(colTeam, v(0.74, 0.3, -0.74), v(0.42, 0.36, 0.42))),
		in(grpTurret,
			cyl(colDark, v(0, 0.4, 0), 0.68, 0.1),
			box(colTeamDark, v(0, 0.56, 0), v(1.1, 0.14, 1.0)),
			box(colTeam, v(0, 0.74, -0.7), v(1.2, 0.5, 0.42)),
			box(colLight, v(0, 1.2, -0.84), v(0.12, 0.5, 0.1)),
			box(colLight, v(0, 1.48, -0.8), v(1.0, 0.08, 0.12)),
		),
		in(grpTurret, pair(box(colTeam, v(0.44, 0.88, 0), v(0.16, 0.56, 0.6)))...),
		in(grpTurret, pair(cyl(colLight, v(0.36, 0.98, -0.7), 0.14, 0.12))...),
		in(grpTurret, pair(cone(colTeam, v(0.36, 1.1, -0.7), 0.14, 0.26))...),
		in(grpBarrel,
			cyl(colLight, v(0, 0.957, -0.431), 0.15, 0.9).rotated(45, 0, 0),
			cyl(colTeam, v(0, 1.204, -0.184), 0.158, 0.18).rotated(45, 0, 0),
			cone(colTeam, v(0, 1.593, 0.205), 0.15, 0.4).rotated(45, 0, 0),
			box(colTeamDark, v(0, 1.05, -0.338), v(0.04, 0.24, 0.5)).rotated(45, 0, 0),
		),
		in(grpBarrel, pair(box(colDark, v(0.13, 1.1, 0.04), v(0.09, 1.0, 0.12)).rotated(45, 0, 0))...),
		in(grpBarrel, pair(box(colTeamDark, v(0.2, 1.05, -0.338), v(0.1, 0.24, 0.04)).rotated(45, 0, 0))...),
	),

	// Doomsday Silo: an open shaft in a ring of buttresses, its six blast doors
	// standing open around it, and a gantry behind.
	"nuke_launcher": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.05, 0.2),
			cyl(colGrey, v(0, 0.2, 0), 0.8, 0.1),
			cyl(colDark, v(0, 0.3, 0), 0.36, 0.05),
			box(colGrey, v(0, 0.95, -0.93), v(0.2, 1.5, 0.18)),
			box(colLight, v(0, 1.64, -0.72), v(0.12, 0.1, 0.62)),
			ballR(colBuild, v(0, 1.58, -0.42), 0.06),
		},
		// The shaft's wall, open at the top.
		around(6, 0, func(yaw, s, c float64) modelPart {
			return box(colGrey, v(0.43*s, 0.62, 0.43*c), v(0.54, 0.66, 0.1)).rotated(0, yaw, 0)
		}),
		around(6, 0, func(yaw, s, c float64) modelPart {
			return box(colTeam, v(0.65*s, 1.0, 0.65*c), v(0.42, 0.07, 0.38)).rotated(-34, yaw, 0)
		}),
		around(6, 30, func(yaw, s, c float64) modelPart {
			return box(colTeam, v(0.78*s, 0.32, 0.78*c), v(0.2, 0.5, 0.56)).rotated(0, yaw, 0)
		}),
	),
	// Aegis Battery: three open tubes aslant in a block, a radar dome behind.
	"anti_nuke_launcher": cat(
		[]modelPart{
			box(colDark, v(0, 0.14, 0), v(2.0, 0.28, 2.0)),
			box(colTeam, v(0, 0.52, 0.32), v(1.7, 0.48, 0.8)),
			cyl(colTeamDark, v(0, 0.28, -0.56), 0.4, 0.34),
			ballR(colLight, v(0, 0.84, -0.56), 0.37),
			cyl(colGrey, v(0, 0.55, 0.42), 0.22, 0.42).rotated(40, 0, 0),
			cyl(colDark, v(0, 0.866, 0.685), 0.17, 0.02).rotated(40, 0, 0),
			ballR(colBuild, v(0, 0.36, 0.86), 0.07),
		},
		pair(cyl(colGrey, v(0.53, 0.55, 0.42), 0.22, 0.42).rotated(40, 0, 0)),
		pair(cyl(colDark, v(0.53, 0.866, 0.685), 0.17, 0.02).rotated(40, 0, 0)),
		pair(cyl(colGlow, v(0.72, 0.28, -0.6), 0.12, 0.34)),
	),
	// Their missiles stand on their engines and fly toward +Y.
	"nuke_missile": cat(
		[]modelPart{
			cone(colDark, v(0, 0, 0), 0.4, 0.6),
			cyl(colLight, v(0, 0.28, 0), 0.56, 2.2),
			cyl(colTeam, v(0, 1.0, 0), 0.58, 0.45),
			cyl(colDark, v(0, 2.36, 0), 0.58, 0.12),
			cone(colTeam, v(0, 2.48, 0), 0.56, 1.12),
			box(colTeamDark, v(0, 0.45, 0), v(1.5, 0.6, 0.07)),
			box(colTeamDark, v(0, 0.45, 0), v(0.07, 0.6, 1.5)),
		},
	),
	"nuke_missile_ip": cat( // slimmer, on four boosters
		[]modelPart{
			cone(colDark, v(0, 0, 0), 0.32, 0.6),
			cyl(colLight, v(0, 0.28, 0), 0.42, 2.4),
			cyl(colTeam, v(0, 1.9, 0), 0.44, 0.35),
			cyl(colGlow, v(0, 2.6, 0), 0.44, 0.08),
			cone(colTeamDark, v(0, 2.68, 0), 0.42, 1.07),
		},
		pair(cyl(colGrey, v(0.59, 0, 0), 0.16, 1.6)),
		pair(cone(colTeam, v(0.59, 1.6, 0), 0.16, 0.42)),
		[]modelPart{
			cyl(colGrey, v(0, 0, 0.59), 0.16, 1.6), cone(colTeam, v(0, 1.6, 0.59), 0.16, 0.42),
			cyl(colGrey, v(0, 0, -0.59), 0.16, 1.6), cone(colTeam, v(0, 1.6, -0.59), 0.16, 0.42),
		},
	),
	"interceptor": {
		cone(colDark, v(0, 0, 0), 0.24, 0.5),
		cyl(colLight, v(0, 0.25, 0), 0.3, 2.2),
		cyl(colTeam, v(0, 0.95, 0), 0.32, 0.4),
		cyl(colGlow, v(0, 2.38, 0), 0.32, 0.07),
		cone(colTeam, v(0, 2.45, 0), 0.3, 0.95),
		box(colTeamDark, v(0, 0.45, 0), v(1.24, 0.55, 0.06)),
		box(colTeamDark, v(0, 0.45, 0), v(0.06, 0.55, 1.24)),
	},
	// Teleporter: a broken ring of heavy blocks over a low lane, on two banks
	// of machinery. The opening is as wide as the detailed model's.
	"teleporter": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.04, 0.03),
			box(colGrey, v(0, 0.03, 0), v(1.06, 0.06, 2.3)),
			box(colGlow, v(0, 0.055, 0), v(1.0, 0.03, 0.06)),
		},
		pair(box(colDark, v(0.78, 0.09, 0), v(0.44, 0.18, 1.3))),
		pair(box(colTeam, v(0.98, 0.36, 0), v(0.24, 0.5, 0.42))),
		pair(gateBlock(colTeamDark, 118, 0.42, 0.42)),
		pair(gateBlock(colTeam, 92, 0.42, 0.36)),
		pair(gateBlock(colTeam, 63, 0.4, 0.3)),
		pair(gateBlock(colGrey, 37, 0.36, 0.22)),
		pair(ballR(colGlow, v(0.29, 1.53, 0), 0.06)),
	),

	// Factories: each has its own footprint and silhouette. Bot: a tall arch
	// with two arms. Vehicle: wide, low garage open at the front with three
	// arms on the roof. Air: a round landing pad, control tower and ramp.
	// Naval: a U-shaped dock open at the front with a gantry crane.
	"bot_factory": cat(
		[]modelPart{
			box(colDark, v(0, 0.08, 0), v(1.7, 0.16, 1.7)),
			box(colTeam, v(0, 1.55, 0), v(1.64, 0.24, 0.62)),
			box(colGrey, v(0.6, 0.31, -0.65), v(0.3, 0.3, 0.3)),
		},
		pair(box(colTeam, v(0.68, 0.8, 0), v(0.28, 1.3, 0.55))),
		in(grpArm, pair(cyl(colGrey, v(0.45, 1.43, 0.1), 0.06, 0.6).rotated(0, 0, 150))...),
		in(grpArm, pair(ballR(colBuild, v(0.15, 0.91, 0.1), 0.09))...),
	),
	// Advanced Bot Factory: two long halls under two lintels, with a crane of
	// four arms running between them.
	"bot_factory_adv": cat(
		[]modelPart{
			box(colDark, v(0, 0.08, 0), v(1.96, 0.16, 1.96)),
			box(colTeam, v(0, 1.66, 0.38), v(1.64, 0.32, 0.38)),
			box(colTeam, v(0, 1.64, -0.55), v(1.64, 0.28, 0.4)),
			box(colTeamDark, v(0, 1.88, -0.55), v(0.56, 0.2, 0.32)),
			box(colGrey, v(0, 0.6, -0.76), v(1.0, 0.9, 0.24)),
		},
		pair(box(colTeam, v(0.76, 0.85, -0.1), v(0.38, 1.4, 1.3))),
		pair(cyl(colDark, v(0.76, 1.55, -0.2), 0.08, 0.42)),
		pair(cyl(colDark, v(0.76, 1.55, -0.55), 0.08, 0.42)),
		in(grpArm, box(colGrey, v(0, 1.33, 0.1), v(1.06, 0.1, 0.26))),
		in(grpArm, pair(cyl(colGrey, v(0.4, 1.3, 0.2), 0.055, 0.66).rotated(-14, 0, 156))...),
		in(grpArm, pair(cyl(colGrey, v(0.4, 1.3, 0), 0.055, 0.66).rotated(14, 0, 156))...),
		in(grpArm, pair(ballR(colBuild, v(0.13, 0.7, 0.36), 0.08))...),
		in(grpArm, pair(ballR(colBuild, v(0.13, 0.7, -0.16), 0.08))...),
	),
	"vehicle_factory": cat(
		[]modelPart{
			box(colDark, v(0, 0.08, 0), v(2.0, 0.16, 1.7)),
			box(colTeam, v(0, 0.5, -0.7), v(1.4, 0.68, 0.2)),
			box(colTeamDark, v(0, 0.92, -0.1), v(2.0, 0.16, 1.4)),
		},
		pair(box(colTeam, v(0.85, 0.5, -0.1), v(0.3, 0.68, 1.4))),
		in(grpArm,
			cyl(colGrey, v(0, 1.0, 0.2), 0.05, 0.55).rotated(45, 0, 0),
			ballR(colBuild, v(0, 1.39, 0.59), 0.09),
		),
		in(grpArm, pair(cyl(colGrey, v(0.55, 1.0, 0.2), 0.05, 0.55).rotated(45, 0, 0))...),
		in(grpArm, pair(ballR(colBuild, v(0.55, 1.39, 0.59), 0.09))...),
	),
	// Advanced Vehicle Factory: the same open bay, before a tall hall with
	// stacks, under a bridge crane that slides along the side walls.
	"vehicle_factory_adv": cat(
		[]modelPart{
			box(colDark, v(0, 0.08, 0), v(2.1, 0.16, 1.9)),
			box(colTeam, v(0, 0.65, -0.85), v(1.4, 1.0, 0.18)),
			box(colTeamDark, v(0, 1.12, -0.62), v(2.0, 0.14, 0.64)),
		},
		pair(box(colTeam, v(0.85, 0.62, -0.62), v(0.34, 0.94, 0.62))),
		pair(box(colTeam, v(0.85, 0.42, 0.3), v(0.34, 0.54, 1.24))),
		pair(cyl(colGrey, v(0.55, 1.15, -0.78), 0.11, 0.36)),
		in(grpArm, box(colGrey, v(0, 1.12, 0.2), v(1.9, 0.14, 0.26))),
		in(grpArm, pair(box(colTeamDark, v(0.84, 0.88, 0.2), v(0.16, 0.36, 0.3)))...),
		in(grpArm, pair(cyl(colDark, v(0.16, 0.86, 0.2), 0.045, 0.2))...),
		in(grpArm, pair(cyl(colDark, v(0.5, 0.86, 0.2), 0.045, 0.2))...),
		in(grpArm, pair(ballR(colBuild, v(0.16, 0.84, 0.2), 0.07))...),
		in(grpArm, pair(ballR(colBuild, v(0.5, 0.84, 0.2), 0.07))...),
	),
	"air_factory": {
		cyl(colDark, v(0, 0, 0), 1.0, 0.14),
		cyl(colTeam, v(0, 0.14, 0), 0.55, 0.04),
		cyl(colGrey, v(0.72, 0.14, -0.62), 0.14, 1.3),
		box(colTeamDark, v(0.72, 1.5, -0.62), v(0.42, 0.24, 0.42)),
		box(colGlow, v(0.72, 1.5, -0.62), v(0.44, 0.08, 0.44)),
		wedge(colTeam, v(-0.2, 0.34, 0.3), v(0.5, 0.4, 0.9)).rotated(0, 180, 0),
		ballR(colBuild, v(-0.62, 0.3, -0.55), 0.09),
	},
	// Advanced Air Factory: a wide hangar with a second pad on its roof and a
	// control tower, behind a pad ringed by four arms on carriages.
	"air_factory_adv": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.04, 0.16),
			cyl(colGrey, v(0, 0.16, 0.13), 0.58, 0.03),
			cyl(colTeam, v(0, 0.19, 0.13), 0.34, 0.03),
			box(colTeam, v(0, 0.7, -0.8), v(1.96, 0.2, 0.46)),
			box(colGrey, v(0, 0.36, -0.94), v(1.8, 0.5, 0.14)),
			box(colGrey, v(0, 0.36, -0.8), v(0.14, 0.5, 0.36)),
			cyl(colDark, v(-0.52, 0.8, -0.8), 0.28, 0.1),
			cyl(colTeam, v(-0.52, 0.9, -0.8), 0.17, 0.03),
			cyl(colGrey, v(0.7, 0.8, -0.8), 0.12, 0.62),
			box(colTeamDark, v(0.7, 1.52, -0.8), v(0.48, 0.26, 0.48)),
			box(colGlow, v(0.7, 1.52, -0.8), v(0.5, 0.08, 0.5)),
			box(colTeamDark, v(0.7, 1.71, -0.8), v(0.26, 0.12, 0.26)),
		},
		pair(box(colTeam, v(0.9, 0.36, -0.8), v(0.16, 0.5, 0.42))),
		railArms(62), railArms(118),
	),
	"naval_factory": cat(
		[]modelPart{
			box(colDark, v(0, 0.26, -0.78), v(1.8, 0.52, 0.36)),
			box(colTeam, v(-0.72, 0.85, -0.75), v(0.32, 0.7, 0.32)),
		},
		pair(box(colTeamDark, v(0.72, 0.16, 0.1), v(0.36, 0.32, 1.7))),
		// The gantry crane runs back and forth along the dock while producing.
		in(grpArm,
			box(colTeam, v(0, 1.2, 0.2), v(1.6, 0.14, 0.18)),
			ballR(colBuild, v(0, 1.05, 0.2), 0.09),
		),
		in(grpArm, pair(cyl(colGrey, v(0.72, 0.32, 0.2), 0.06, 0.85))...),
	),

	// Advanced Naval Factory: the same dock, its head inside a tall hall with
	// stacks, under a double gantry with four nozzles.
	"naval_factory_adv": cat(
		[]modelPart{
			box(colDark, v(0, 0.13, -0.88), v(2.1, 0.26, 0.36)),
			box(colTeam, v(0, 0.64, -0.98), v(1.4, 0.8, 0.14)),
			box(colTeamDark, v(0, 1.12, -0.72), v(2.0, 0.2, 0.62)),
			box(colLight, v(-0.78, 1.4, -0.7), v(0.28, 0.4, 0.3)),
		},
		pair(box(colDark, v(0.82, 0.12, 0.16), v(0.46, 0.24, 1.76))),
		pair(box(colTeam, v(0.83, 0.62, -0.72), v(0.36, 0.8, 0.64))),
		pair(box(colTeamDark, v(0.83, 0.38, 0.92), v(0.34, 0.28, 0.24))),
		pair(cyl(colGrey, v(0.36, 1.2, -0.84), 0.09, 0.42)),
		in(grpArm, box(colTeam, v(0, 1.2, 0.06), v(1.9, 0.14, 0.12)), box(colTeam, v(0, 1.2, 0.42), v(1.9, 0.14, 0.12))),
		in(grpArm, pair(box(colGrey, v(0.82, 0.68, 0.04), v(0.13, 0.9, 0.16)))...),
		in(grpArm, pair(box(colGrey, v(0.82, 0.68, 0.44), v(0.13, 0.9, 0.16)))...),
		in(grpArm, pair(cyl(colDark, v(0.17, 0.9, 0.24), 0.05, 0.3))...),
		in(grpArm, pair(cyl(colDark, v(0.46, 0.9, 0.24), 0.05, 0.3))...),
		in(grpArm, pair(ballR(colBuild, v(0.17, 0.86, 0.24), 0.075))...),
		in(grpArm, pair(ballR(colBuild, v(0.46, 0.86, 0.24), 0.075))...),
	),

	// Orbital: a rocket on a pad; a satellite fighter with solar wings; the
	// laser satellite with long panels and a downward emitter; a lander
	// capsule on three legs.
	"orbital_launcher": {
		cyl(colDark, v(0, 0, 0), 1.0, 0.2),
		cyl(colTeam, v(0, 0.2, 0), 0.55, 0.25),
		cyl(colLight, v(0, 0.45, 0), 0.2, 1.1),
		cone(colTeam, v(0, 1.55, 0), 0.2, 0.4),
		box(colGrey, v(0.48, 0.95, 0), v(0.14, 1.5, 0.14)),
		box(colGrey, v(0.34, 1.3, 0), v(0.3, 0.06, 0.08)),
		ballR(colBuild, v(-0.6, 0.3, 0.5), 0.09),
	},
	"orbital_fighter": cat(
		[]modelPart{
			ball(colTeam, v(0, 0.45, 0), v(0.42, 0.28, 0.6)),
			box(colGrey, v(0, 0.45, -0.05), v(1.0, 0.05, 0.08)),
			cone(colTeamDark, v(0, 0.45, 0.45), 0.16, 0.45).rotated(90, 0, 0),
			cyl(colGlow, v(0, 0.45, -0.75), 0.13, 0.2).rotated(90, 0, 0),
		},
		pair(box(colPanel, v(0.85, 0.45, -0.05), v(0.8, 0.04, 0.5))),
	),
	"orbital_laser": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.45, 0), 0.5, 0.55),
			box(colGrey, v(0, 0.72, 0), v(1.3, 0.06, 0.08)),
			cone(colGlow, v(0, 0.45, 0), 0.28, 0.42).rotated(180, 0, 0),
			ball(colGrey, v(0, 1.05, 0), v(0.3, 0.12, 0.3)),
		},
		pair(box(colPanel, v(1.2, 0.72, 0), v(1.2, 0.04, 0.6))),
	),
	"orbital_lander": {
		cone(colTeam, v(0, 0.42, 0), 0.55, 0.85),
		cyl(colDark, v(0, 0.2, 0), 0.28, 0.22),
		box(colLight, v(0, 0.72, 0.3), v(0.22, 0.2, 0.08)).rotated(-30, 0, 0),
		cyl(colGrey, v(0.35, 0.42, 0), 0.04, 0.5).rotated(0, 0, -143),
		cyl(colGrey, v(-0.175, 0.42, -0.303), 0.04, 0.5).rotated(0, 120, -143),
		cyl(colGrey, v(-0.175, 0.42, 0.303), 0.04, 0.5).rotated(0, 240, -143),
	},

	// The other satellites: a probe's lens, a drum over a dish, three dishes, a
	// core with four wings, a cab with arms, a ring of docks, a gun platform,
	// two long rails, and a warship.
	"orbital_probe": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.45, -0.5), 0.26, 0.7).rotated(90, 0, 0),
			cyl(colDark, v(0, 0.45, 0.2), 0.23, 0.28).rotated(90, 0, 0),
			ballR(colGlow, v(0, 0.45, 0.44), 0.15),
		},
		pair(box(colPanel, v(0.69, 0.45, -0.2), v(0.58, 0.04, 0.34))),
	),
	"orbital_radar": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.45, 0), 0.36, 0.4),
			cone(colGrey, v(0, 0.12, 0), 0.6, 0.34),
			cyl(colGrey, v(0, 0.85, 0), 0.04, 0.2),
			ball(colGrey, v(0, 1.08, 0.05), v(0.28, 0.26, 0.08)),
		},
		pair(box(colPanel, v(1.0, 0.67, 0), v(1.0, 0.04, 0.44))),
	),
	"orbital_radar_adv": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.37, 0), 0.28, 0.7),
			cone(colGrey, v(0, 1.05, 0), 0.12, 0.6),
			cone(colGrey, v(0, 0.14, 0), 0.48, 0.28),
			ball(colGrey, v(0, 0.85, 0.72), v(0.44, 0.42, 0.1)),
			box(colPanel, v(0, 0.65, -0.86), v(0.36, 0.04, 0.8)),
		},
		pair(ball(colGrey, v(0.62, 0.85, -0.36), v(0.44, 0.42, 0.1)).rotated(0, 120, 0)),
		pair(box(colPanel, v(0.74, 0.65, 0.43), v(0.36, 0.04, 0.8)).rotated(0, 60, 0)),
	),
	"solar_array": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.45, -0.7), 0.16, 1.4).rotated(90, 0, 0),
			box(colLight, v(0, 0.63, 0), v(0.24, 0.12, 0.34)),
			ballR(colGlow, v(0, 0.71, 0), 0.06),
		},
		pair(box(colPanel, v(0.95, 0.45, 0.4), v(1.34, 0.04, 0.62))),
		pair(box(colPanel, v(0.95, 0.45, -0.4), v(1.34, 0.04, 0.62))),
	),
	"fab_orbital": cat(
		[]modelPart{
			box(colTeam, v(0, 0.55, 0), v(0.74, 0.4, 0.86)),
			box(colLight, v(0, 0.68, 0.36), v(0.32, 0.16, 0.2)),
		},
		pair(cyl(colGrey, v(0.44, 0.53, -0.4), 0.12, 0.52).rotated(90, 0, 0)),
		pair(box(colGrey, v(0.3, 0.52, 0.7), v(0.08, 0.08, 0.6))),
		pair(ballR(colBuild, v(0.2, 0.3, 1.0), 0.08)),
		pair(box(colPanel, v(0.96, 0.63, -0.12), v(0.68, 0.04, 0.42))),
	),
	"orbital_factory": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.18, 0), 0.25, 0.44),
			box(colGrey, v(0, 0.34, 0.86), v(1.0, 0.24, 0.24)),
			box(colGrey, v(0, 0.34, -0.86), v(1.0, 0.24, 0.24)),
			box(colDark, v(0, 0.34, 0), v(1.6, 0.08, 0.1)),
			box(colDark, v(0, 0.34, 0), v(0.1, 0.08, 1.6)),
			ballR(colBuild, v(0, 0.72, 0.42), 0.06),
		},
		pair(box(colGrey, v(0.74, 0.34, 0.44), v(0.24, 0.24, 1.0)).rotated(0, -30, 0)),
		pair(box(colGrey, v(0.74, 0.34, -0.44), v(0.24, 0.24, 1.0)).rotated(0, 30, 0)),
		pair(box(colPanel, v(1.32, 0.34, 0), v(0.54, 0.04, 0.34))),
		pair(box(colTeam, v(0.4, 0.5, 0.7), v(0.3, 0.07, 0.2)).rotated(0, 30, 0)),
	),
	"orbital_platform": cat(
		[]modelPart{
			cyl(colGrey, v(0, 0.24, 0), 0.8, 0.26),
			cyl(colGlow, v(0, 0.1, 0), 0.2, 0.14),
		},
		in(grpTurret, box(colTeam, v(0, 0.68, -0.04), v(0.62, 0.26, 0.62))),
		in(grpBarrel, pair(barrel(colDark, v(0.34, 0.7, 0.1), 0.05, 0.68))...),
		pair(box(colPanel, v(1.16, 0.36, 0), v(0.56, 0.04, 0.4))),
	),
	"land_mine": {
		cyl(colDark, v(0, 0, 0), 0.9, 0.2),
		cyl(colTeam, v(0, 0.2, 0), 0.5, 0.16),
		ballR(colGlow, v(0, 0.4, 0), 0.12),
	},
	"unit_lobber": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.98, 0.18),
			cyl(colGrey, v(0, 0.18, 0), 0.66, 0.2),
		},
		in(grpTurret, box(colTeamDark, v(0, 0.46, -0.08), v(0.9, 0.14, 0.9))),
		in(grpTurret, pair(box(colTeam, v(0.36, 0.7, -0.1), v(0.12, 0.44, 0.6)))...),
		in(grpBarrel, pair(box(colDark, v(0.15, 1.05, 0.17), v(0.08, 0.13, 1.5)).rotated(-38, 0, 0))...),
		in(grpBarrel, ballR(colTeam, v(0, 0.86, -0.2), 0.1)),
	),
	// Unit Cannon: a howitzer on a round emplacement, its barrel 54.5 degrees up.
	"unit_cannon": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 1.0, 0.15),
			cyl(colGrey, v(0, 0.15, 0), 0.68, 0.22),
			cyl(colGrey, v(0, 0.15, 0.8), 0.28, 0.02),
		},
		pair(box(colBuild, v(0.46, 0.28, 0.76), v(0.1, 0.28, 0.1))),
		pair(box(colTeam, v(0.72, 0.24, 0.42), v(0.36, 0.44, 0.3)).rotated(0, -30, 0)),
		pair(box(colTeam, v(0.72, 0.24, -0.42), v(0.36, 0.44, 0.3)).rotated(0, 30, 0)),
		[]modelPart{box(colTeam, v(0, 0.24, -0.83), v(0.3, 0.44, 0.36))},
		in(grpTurret, box(colTeamDark, v(0, 0.47, 0), v(1.1, 0.18, 0.96))),
		in(grpTurret, pair(box(colTeam, v(0.46, 0.82, -0.04), v(0.16, 0.6, 0.6)))...),
		in(grpBarrel,
			cyl(colDark, v(0, 0.553, -0.29), 0.33, 0.62).rotated(35.5, 0, 0),
			cyl(colTeam, v(0, 0.96, 0), 0.31, 0.44).rotated(35.5, 0, 0),
			cyl(colDark, v(0, 1.318, 0.256), 0.25, 0.92).rotated(35.5, 0, 0),
			cyl(colGrey, v(0, 2.059, 0.784), 0.32, 0.27).rotated(35.5, 0, 0),
			cyl(colGlow, v(0, 1.49, 0.378), 0.265, 0.05).rotated(35.5, 0, 0),
		),
	),

	// Stork: a spine between four fans, with clamps.
	"air_transport": cat(
		[]modelPart{
			box(colTeam, v(0, 0.67, 0.05), v(0.34, 0.24, 1.4)),
			box(colDark, v(0, 0.75, -0.8), v(0.1, 0.09, 0.4)),
			box(colTeamDark, v(0, 0.92, -0.9), v(0.04, 0.32, 0.24)),
			box(colDark, v(0, 0.65, 0.36), v(1.3, 0.07, 0.12)),
			box(colDark, v(0, 0.65, -0.42), v(1.3, 0.07, 0.12)),
		},
		pair(cyl(colTeam, v(0.72, 0.63, 0.36), 0.29, 0.1)),
		pair(cyl(colTeam, v(0.72, 0.63, -0.42), 0.29, 0.1)),
		pair(box(colGrey, v(0.3, 0.32, 0.2), v(0.07, 0.3, 0.07))),
		pair(box(colGrey, v(0.3, 0.32, -0.26), v(0.07, 0.3, 0.07))),
		in(grpRotor, pair(box(colDark, v(0.72, 0.75, 0.36), v(0.5, 0.02, 0.08)))...),
		in(grpRotor, pair(box(colDark, v(0.72, 0.75, -0.42), v(0.5, 0.02, 0.08)))...),
	),
	"solar_drone": cat(
		[]modelPart{
			cone(colTeam, v(0, 0.6, -0.4), 0.13, 1.1).rotated(90, 0, 0),
			box(colDark, v(0, 0.63, -0.6), v(0.07, 0.06, 0.5)),
		},
		pair(box(colGrey, v(0.56, 0.64, 0), v(0.9, 0.03, 0.42)).rotated(0, 0, 4)),
		pair(box(colDark, v(0.54, 0.67, 0), v(0.78, 0.02, 0.3)).rotated(0, 0, 4)),
		pair(box(colTeam, v(1.06, 0.68, 0), v(0.05, 0.08, 0.42))),
		in(grpBarrel, barrel(colDark, v(0, 0.5, 0.3), 0.03, 0.26)),
	),
	"strafer": cat(
		[]modelPart{
			cone(colTeam, v(0, 0.61, -0.5), 0.2, 1.5).rotated(90, 0, 0),
			cyl(colDark, v(0, 0.64, -0.95), 0.16, 0.5).rotated(90, 0, 0),
		},
		pair(box(colTeam, v(0.5, 0.58, -0.02), v(0.8, 0.05, 0.4)).rotated(0, -38, 0)),
		pair(wedge(colTeamDark, v(0.2, 0.86, -0.72), v(0.04, 0.34, 0.4))),
		pair(box(colDark, v(0.3, 0.5, 0.08), v(0.13, 0.12, 0.44))),
		in(grpBarrel, pair(barrel(colDark, v(0.3, 0.5, 0.27), 0.05, 0.42))...),
	),
	"bomber_missile": cat(
		[]modelPart{
			box(colTeam, v(0, 0.65, -0.15), v(0.9, 0.15, 0.9)),
			wedge(colTeam, v(0, 0.65, 0.5), v(0.8, 0.14, 0.5)),
			box(colTeamDark, v(0, 0.76, -0.1), v(0.42, 0.08, 0.7)),
		},
		pair(wedge(colTeam, v(0.72, 0.62, -0.32), v(0.05, 0.7, 0.6)).rotated(0, 0, -90)),
		pair(cyl(colDark, v(0.2, 0.65, -0.8), 0.09, 0.4).rotated(90, 0, 0)),
		in(grpBarrel, cyl(colGrey, v(0, 0.5, -0.34), 0.066, 0.82).rotated(90, 0, 0)),
	),
	"support_platform": cat(
		[]modelPart{
			cyl(colGrey, v(0, 0.52, 0), 0.46, 0.18),
			cyl(colTeam, v(0, 0.7, 0), 0.32, 0.13),
			cyl(colBuild, v(0, 0.57, 0), 0.47, 0.05),
			cyl(colTeam, v(0, 0.62, -0.78), 0.24, 0.08),
		},
		pair(cyl(colTeam, v(0.675, 0.62, 0.39), 0.24, 0.08)),
		in(grpRotor, box(colDark, v(0, 0.72, -0.78), v(0.42, 0.02, 0.07))),
		in(grpRotor, pair(box(colDark, v(0.675, 0.72, 0.39), v(0.42, 0.02, 0.07)))...),
		in(grpArm, pair(box(colDark, v(0.24, 0.34, 0.2), v(0.05, 0.3, 0.05)))...),
		in(grpArm, pair(ballR(colBuild, v(0.2, 0.18, 0.24), 0.05))...),
	),
	"fab_barge": cat(
		hull(colTeam, 1.1, 1.68, 0.22, 0.3),
		[]modelPart{
			box(colLight, v(0, 0.36, -0.55), v(0.5, 0.26, 0.42)),
			cyl(colGrey, v(-0.21, 0.39, -0.06), 0.17, 0.42).rotated(0, 0, -90),
		},
		in(grpArm, pair(cyl(colTeamDark, v(0.42, 0.24, 0.12), 0.05, 0.4))...),
		in(grpArm, pair(cyl(colTeamDark, v(0.42, 0.24, -0.3), 0.05, 0.4))...),
		in(grpArm, pair(ballR(colBuild, v(0.42, 0.7, 0.3), 0.08))...),
	),
	"bot_missile": cat(
		legs(box(colDark, v(0.3, 0.36, 0), v(0.24, 0.72, 0.36))),
		[]modelPart{
			box(colTeam, v(0, 0.98, -0.02), v(0.7, 0.4, 0.66)),
			box(colGlow, v(0, 1.05, 0.33), v(0.34, 0.06, 0.03)),
		},
		in(grpBarrel, pair(cyl(colGrey, v(0.2, 1.24, -0.5), 0.085, 1.0).rotated(66, 0, 0))...),
	),

	// Rampart: a slab along Z with plates. Sentry Gun: a post with one gun.
	"wall": {
		box(colGrey, v(0, 0.55, 0), v(0.5, 1.1, 2.08)),
		box(colDark, v(0, 0.15, 0), v(0.86, 0.3, 2.12)),
		box(colTeamDark, v(0, 1.12, 0), v(0.4, 0.1, 2.1)),
		box(colTeam, v(0.27, 0.64, 0), v(0.08, 0.6, 1.8)),
		box(colTeam, v(-0.27, 0.64, 0), v(0.08, 0.6, 1.8)),
	},
	"laser_tower_light": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.8, 0.22),
			cyl(colGrey, v(0, 0.22, 0), 0.22, 0.78),
		},
		in(grpTurret, box(colTeam, v(0, 1.17, -0.04), v(0.56, 0.3, 0.76))),
		in(grpBarrel, barrel(colDark, v(0, 1.17, 0.3), 0.07, 0.82)),
	),
	"radar_jammer": cat(
		[]modelPart{
			cyl(colDark, v(0, 0, 0), 0.95, 0.24),
			cyl(colTeam, v(0, 0.24, 0), 0.6, 0.55),
			cyl(colGlow, v(0, 1.1, 0), 0.22, 0.5),
		},
		in(grpRotor, box(colDark, v(0, 1.3, 0), v(1.2, 0.9, 0.08)), box(colDark, v(0, 1.3, 0), v(1.2, 0.9, 0.08)).rotated(0, 90, 0)),
	),
	"tank_jammer": cat(
		in(grpBase, pair(box(colDark, v(0.6, 0.2, 0), v(0.3, 0.4, 1.7)))...),
		[]modelPart{
			box(colTeam, v(0, 0.45, 0), v(1.0, 0.3, 1.5)),
			wedge(colTeam, v(0, 0.45, 0.9), v(1.0, 0.3, 0.4)),
			cyl(colGlow, v(0, 0.75, -0.16), 0.14, 0.5),
		},
		in(grpRotor, box(colDark, v(0, 1.0, -0.16), v(0.8, 0.6, 0.06)), box(colDark, v(0, 1.0, -0.16), v(0.8, 0.6, 0.06)).rotated(0, 90, 0)),
	),
	"drone_carrier": cat(
		hull(colTeam, 0.62, 2.2, 0.6, 0.24),
		[]modelPart{
			box(colGrey, v(0, 0.29, -0.05), v(0.84, 0.08, 2.1)),
			box(colDark, v(0, 0.34, 0.1), v(0.6, 0.02, 1.7)),
			box(colLight, v(0.31, 0.44, -0.16), v(0.14, 0.24, 0.5)),
			cyl(colDark, v(0.31, 0.56, -0.1), 0.02, 0.3),
			box(colGlow, v(0, 0.36, 0.62), v(0.04, 0.02, 0.7)),
		},
	),
	"drone": cat(
		[]modelPart{
			cone(colTeam, v(0, 0.5, -0.65), 0.2, 1.6).rotated(90, 0, 0),
			box(colGlow, v(0, 0.51, -0.68), v(0.2, 0.1, 0.05)),
			cyl(colDark, v(0, 0.34, -0.42), 0.07, 0.7).rotated(90, 0, 0),
		},
		pair(box(colTeamDark, v(0.55, 0.5, -0.26), v(0.7, 0.05, 0.4)).rotated(0, 30, 0)),
	),
	"attack_sub": {
		ball(colTeam, v(0, 0.14, 0), v(0.24, 0.14, 1.12)),
		wedge(colTeamDark, v(0, 0.36, 0.06), v(0.14, 0.3, 0.5)),
		box(colDark, v(0, 0.24, -0.95), v(0.04, 0.3, 0.2)),
		box(colDark, v(0, 0.08, -0.95), v(0.7, 0.03, 0.18)),
		box(colGlow, v(0, 0.42, 0.3), v(0.05, 0.03, 0.03)),
	},
	"nuclear_sub": {
		ball(colTeam, v(0, 0.16, 0), v(0.29, 0.16, 1.14)),
		wedge(colTeamDark, v(0, 0.38, 0.44), v(0.16, 0.26, 0.46)),
		box(colGrey, v(0, 0.24, -0.27), v(0.34, 0.08, 0.76)),
		box(colDark, v(0, 0.24, -1.0), v(0.04, 0.3, 0.2)),
		box(colDark, v(0, 0.08, -1.0), v(0.7, 0.03, 0.18)),
		box(colGlow, v(0, 0.42, 0.68), v(0.05, 0.03, 0.03)),
	},
	"torpedo_launcher": cat(
		[]modelPart{
			cyl(colGrey, v(0, 0, 0), 0.96, 0.24),
			cyl(colDark, v(0, 0.24, 0), 0.5, 0.1),
		},
		in(grpTurret, box(colTeam, v(0, 0.46, -0.12), v(0.7, 0.26, 0.7))),
		in(grpBarrel, cyl(colDark, v(0, 0.46, 0.1), 0.05, 0.76).rotated(90, 0, 0)),
		in(grpBarrel, pair(cyl(colDark, v(0.11, 0.46, 0.1), 0.05, 0.76).rotated(90, 0, 0))...),
	),
	"torpedo_launcher_adv": cat(
		[]modelPart{
			cyl(colGrey, v(0, 0, 0), 0.96, 0.24),
			cyl(colDark, v(0, 0.24, 0), 0.5, 0.1),
		},
		in(grpTurret, box(colTeam, v(0, 0.46, -0.12), v(0.8, 0.26, 0.7)), box(colGrey, v(0, 1.0, -0.3), v(0.5, 0.16, 0.06)), cyl(colDark, v(0, 0.58, -0.3), 0.05, 0.4)),
		in(grpBarrel, pair(cyl(colDark, v(0.12, 0.46, 0.1), 0.05, 0.76).rotated(90, 0, 0))...),
		in(grpBarrel, pair(cyl(colDark, v(0.28, 0.46, 0.1), 0.05, 0.76).rotated(90, 0, 0))...),
	),
	"tank_hover": cat(
		[]modelPart{
			box(colDark, v(0, 0.17, 0), v(1.2, 0.28, 1.7)),
			box(colTeam, v(0, 0.4, 0), v(1.1, 0.18, 1.5)),
			wedge(colTeam, v(0, 0.36, 0.86), v(0.9, 0.16, 0.24)),
		},
		pair(cyl(colGrey, v(0.33, 0.46, -0.5), 0.22, 0.08)),
		in(grpTurret, box(colTeamDark, v(0, 0.6, 0.16), v(0.46, 0.24, 0.5))),
		in(grpBarrel, barrel(colDark, v(0, 0.63, 0.36), 0.06, 0.82)),
	),
	"hover_ship": cat(
		[]modelPart{
			box(colDark, v(0, 0.14, -0.08), v(0.86, 0.24, 1.8)),
			box(colTeam, v(0, 0.31, -0.08), v(0.78, 0.16, 1.7)),
			wedge(colTeam, v(0, 0.31, 0.9), v(0.6, 0.16, 0.3)),
			box(colLight, v(0, 0.52, -0.04), v(0.42, 0.28, 0.4)),
			box(colGrey, v(0, 0.72, -0.06), v(0.26, 0.14, 0.22)),
		},
		in(grpTurret, box(colTeamDark, v(0, 0.46, 0.44), v(0.28, 0.14, 0.32))),
		in(grpBarrel, pair(barrel(colDark, v(0.055, 0.48, 0.58), 0.03, 0.46))...),
		in(grpTurret2, box(colTeamDark, v(0, 0.45, -0.6), v(0.24, 0.12, 0.28))),
		in(grpBarrel2, pair(cyl(colDark, v(0.045, 0.46, -0.72), 0.026, 0.34).rotated(-90, 0, 0))...),
	),
	"tank_anti_nuke": cat(
		[]modelPart{
			box(colDark, v(0, 0.17, 0), v(1.4, 0.28, 1.76)),
			box(colTeam, v(0, 0.41, 0), v(1.28, 0.2, 1.6)),
			box(colTeamDark, v(0, 0.58, 0.54), v(0.5, 0.18, 0.3)),
			cyl(colGrey, v(0, 0.62, -0.52), 0.2, 1.05).rotated(42, 0, 0),
		},
		pair(box(colDark, v(0.29, 0.66, -0.16), v(0.1, 0.36, 0.6))),
		in(grpRotor, box(colLight, v(-0.5, 0.86, 0.16), v(0.36, 0.15, 0.05))),
	),
	"bot_nanoswarm": cat(
		[]modelPart{
			box(colTeam, v(0, 0.62, 0.62), v(0.22, 0.08, 0.36)),
			box(colTeam, v(0.22, 0.86, 0.02), v(0.22, 0.08, 0.36)),
			box(colTeam, v(-0.26, 0.05, 0), v(0.22, 0.1, 0.36)),
			box(colGlow, v(0, 0.62, 0.81), v(0.08, 0.04, 0.03)),
			box(colGlow, v(0.22, 0.86, 0.21), v(0.08, 0.04, 0.03)),
		},
		pair(box(colTeam, v(0.5, 0.47, 0.33), v(0.22, 0.08, 0.36))),
		pair(box(colTeam, v(0.69, 0.69, -0.24), v(0.22, 0.08, 0.36))),
		pair(box(colTeam, v(0.27, 0.48, -0.6), v(0.22, 0.08, 0.36))),
	),
	"tank_flak": cat(
		in(grpBase, pair(box(colDark, v(0.6, 0.2, 0), v(0.3, 0.4, 1.7)))...),
		[]modelPart{
			box(colTeam, v(0, 0.45, 0), v(1.0, 0.3, 1.5)),
			wedge(colTeam, v(0, 0.45, 0.9), v(1.0, 0.3, 0.4)),
		},
		in(grpTurret,
			box(colTeamDark, v(0, 0.79, -0.2), v(0.8, 0.28, 0.76)),
			box(colGrey, v(0.5, 0.79, -0.2), v(0.18, 0.24, 0.44)),
			box(colGrey, v(-0.5, 0.79, -0.2), v(0.18, 0.24, 0.44)),
		),
		in(grpBarrel, pair(barrel(colDark, v(0.1, 0.92, 0), 0.05, 0.7).rotated(38, 0, 0))...),
		in(grpBarrel, pair(barrel(colDark, v(0.24, 0.92, 0), 0.05, 0.7).rotated(38, 0, 0))...),
	),
	"tank_nuke": cat(
		in(grpBase, pair(box(colDark, v(0.68, 0.22, 0), v(0.36, 0.44, 1.8)))...),
		[]modelPart{
			box(colTeam, v(0, 0.48, 0), v(1.1, 0.3, 1.7)),
			cyl(colGrey, v(0, 0.86, -0.8), 0.4, 1.3).rotated(90, 0, 0),
			ball(colGrey, v(0, 0.86, 0.5), v(0.4, 0.4, 0.36)),
			ballR(colGlow, v(0, 0.86, 0.84), 0.08),
		},
		pair(box(colDark, v(0.44, 0.72, 0.2), v(0.1, 0.36, 0.14))),
	),
	"bot_burner": cat(
		legs(box(colDark, v(0.26, 0.37, 0.86), v(0.16, 0.74, 0.26))),
		in(grpLegRB, box(colDark, v(0.26, 0.37, -0.86), v(0.16, 0.74, 0.26))),
		in(grpLegLB, box(colDark, v(-0.26, 0.37, -0.86), v(0.16, 0.74, 0.26))),
		[]modelPart{
			box(colDark, v(0, 1.0, 0.86), v(0.62, 0.4, 0.34)),
			box(colDark, v(0, 1.0, -0.86), v(0.62, 0.4, 0.34)),
			box(colDark, v(0, 1.41, 0.95), v(0.26, 0.2, 0.34)),
			box(colDark, v(0, 1.41, -0.85), v(0.26, 0.2, 0.34)),
			box(colGlow, v(0, 1.4, 1.13), v(0.24, 0.04, 0.03)),
			box(colGlow, v(0, 1.4, -0.67), v(0.24, 0.04, 0.03)),
			cyl(colDark, v(0, 0.88, -0.5), 0.42, 1.0).rotated(90, 0, 0),
			cyl(colGlow, v(0, 0.88, -0.23), 0.435, 0.05).rotated(90, 0, 0),
			cyl(colGlow, v(0, 0.88, 0.18), 0.435, 0.05).rotated(90, 0, 0),
			box(colTeam, v(0, 1.3, 0), v(0.5, 0.06, 0.34)),
		},
		pair(box(colGrey, v(0.43, 1.27, 0.06), v(0.11, 0.11, 2.42))),
		pair(box(colTeam, v(0.58, 1.15, 0.86), v(0.24, 0.16, 0.44))),
		pair(box(colTeam, v(0.58, 1.15, -0.86), v(0.24, 0.16, 0.44))),
	),
	"support_commander": cat(
		legs(box(colDark, v(0.34, 0.37, 0), v(0.3, 0.74, 0.42))),
		[]modelPart{
			box(colTeam, v(0, 1.12, 0), v(0.84, 0.56, 0.6)),
			box(colGrey, v(0, 1.18, -0.42), v(0.54, 0.5, 0.24)),
			box(colTeamDark, v(0, 1.52, 0.06), v(0.28, 0.2, 0.3)),
			box(colGlow, v(0, 1.53, 0.22), v(0.2, 0.05, 0.03)),
		},
		pair(box(colTeam, v(0.62, 1.34, 0), v(0.32, 0.24, 0.44))),
		in(grpBarrel, box(colTeamDark, v(0.71, 0.93, 0.05), v(0.26, 0.22, 0.56)), barrel(colDark, v(0.71, 0.93, 0.3), 0.08, 0.72)),
		in(grpArm, box(colGrey, v(-0.72, 0.94, 0.2), v(0.2, 0.2, 0.44)), ballR(colBuild, v(-0.72, 0.94, 0.62), 0.11)),
	),
	"gas_rig": cat(
		[]modelPart{
			cyl(colTeam, v(0, 0.34, 0), 0.3, 0.52),
			cyl(colGrey, v(0, 0.86, 0), 0.14, 0.3),
			cyl(colDark, v(0, -1.2, 0), 0.08, 1.56),
			box(colDark, v(0, 0.56, 0), v(1.1, 0.08, 0.08)).rotated(0, 45, 0),
			box(colDark, v(0, 0.56, 0), v(1.1, 0.08, 0.08)).rotated(0, -45, 0),
			box(colPanel, v(0, 0.62, 0.95), v(0.36, 0.04, 0.7)),
			box(colPanel, v(0, 0.62, -0.95), v(0.36, 0.04, 0.7)),
		},
		pair(cyl(colLight, v(0.52, 0.34, 0.52), 0.2, 0.5)),
		pair(cyl(colLight, v(0.52, 0.34, -0.52), 0.2, 0.5)),
		pair(box(colPanel, v(0.95, 0.62, 0), v(0.7, 0.04, 0.36))),
	),
	"fab_bot_combat":     mender(0.36, 1),
	"fab_bot_combat_adv": mender(0.42, 2),
	"orbital_railgun": cat(
		[]modelPart{
			box(colTeam, v(0, 0.45, -0.26), v(0.6, 0.34, 0.9)),
			ballR(colGrey, v(0, 0.26, -0.36), 0.14),
		},
		in(grpBarrel, pair(box(colDark, v(0.08, 0.45, 0.86), v(0.06, 0.14, 1.5)))...),
		in(grpBarrel, box(colGlow, v(0, 0.45, 0.8), v(0.05, 0.04, 1.36))),
		pair(box(colPanel, v(0.88, 0.45, -0.3), v(0.84, 0.04, 0.5))),
	),
	"orbital_battleship": cat(
		[]modelPart{
			box(colTeam, v(0, 0.43, -0.2), v(0.84, 0.28, 1.5)),
			box(colTeam, v(0, 0.43, 0.82), v(0.42, 0.26, 0.6)),
			box(colGrey, v(0, 0.62, -0.1), v(0.5, 0.14, 1.3)),
			box(colTeamDark, v(0, 0.78, -0.42), v(0.28, 0.2, 0.34)),
			cyl(colGlow, v(0, 0.06, 0.06), 0.16, 0.14),
		},
		in(grpTurret, box(colGrey, v(0, 0.68, 0.5), v(0.18, 0.12, 0.2))),
		in(grpTurret, barrel(colDark, v(0, 0.68, 0.58), 0.03, 0.28)),
		pair(box(colGrey, v(0.31, 0.68, -0.02), v(0.18, 0.12, 0.2))),
		pair(barrel(colDark, v(0.31, 0.68, 0.06), 0.03, 0.28)),
		pair(box(colDark, v(0.36, 0.42, -0.9), v(0.22, 0.22, 0.34))),
		pair(box(colPanel, v(0.7, 0.55, -0.34), v(0.6, 0.04, 0.42)).rotated(0, 0, 16)),
	),

	// Orbital Transport: a spine on two frames that stand around an open bay,
	// with an engine pod at each corner.
	"orbital_transport": cat(
		[]modelPart{
			box(colTeam, v(0, 1.16, -0.05), v(0.5, 0.3, 1.2)),
			wedge(colTeam, v(0, 1.13, 0.72), v(0.44, 0.24, 0.36)),
			box(colGlow, v(0, 1.29, 0.5), v(0.28, 0.06, 0.12)),
			box(colDark, v(0, 1.16, -0.72), v(0.36, 0.22, 0.16)),
			cyl(colGrey, v(0, 1.3, -0.12), 0.04, 0.14),
			cone(colGrey, v(0, 1.5, -0.12), 0.18, 0.1).rotated(180, 0, 0),
		},
		pair(cyl(colGlow, v(0.1, 1.16, -0.98), 0.08, 0.18).rotated(90, 0, 0)),
		pair(cyl(colLight, v(0.37, 1.3, -0.36), 0.1, 0.7).rotated(90, 0, 0)),
		transportCorner(-0.46), transportCorner(0.46),
	),

	// Titans, and the frames they are built in, which are the same thing
	// standing on the ground.
	"titan_bot": titanBot, "titan_bot_frame": titanBot,
	"titan_vehicle": titanVehicle, "titan_vehicle_frame": titanVehicle,
	"titan_air": titanAir, "titan_air_frame": titanAir, "titan_orbital": titanOrbital, "titan_orbital_frame": titanOrbital,
	"titan_structure": worldbreaker, "planet_engine": planetEngine,
})

// worldbreaker is a drill tower: six pylons leaning in to a crown, and under it
// the bomb over its shaft, with a ring turning around it.
var worldbreaker = cat(
	[]modelPart{
		cyl(colDark, v(0, 0, 0), 1.08, 0.15),
		cyl(colTeamDark, v(0, 0.15, 0), 0.92, 0.12),
		cyl(colGrey, v(0, 0.27, 0), 0.52, 0.14),
		cyl(colGlow, v(0, 0.41, 0), 0.34, 0.015),
		cyl(colTeamDark, v(0, 1.68, 0), 0.5, 0.24),
		cyl(colGrey, v(0, 1.92, 0), 0.24, 0.12),
		cyl(colDark, v(0, 2.04, 0), 0.03, 0.3),
		ballR(colGlow, v(0, 2.35, 0), 0.04),
	},
	around(6, 30, func(yaw, s, c float64) modelPart {
		return box(colTeam, v(0.83*s, 0.7, 0.83*c), v(0.2, 1.1, 0.22)).rotated(-7, yaw, 0)
	}),
	around(6, 30, func(yaw, s, c float64) modelPart {
		return box(colTeam, v(0.59*s, 1.48, 0.59*c), v(0.16, 0.74, 0.17)).rotated(-28, yaw, 0)
	}),
	around(6, 30, func(yaw, s, c float64) modelPart {
		return box(colGrey, v(0.77*s, 1.12, 0.77*c), v(0.24, 0.18, 0.26)).rotated(-14, yaw, 0)
	}),
	around(3, 0, func(yaw, s, c float64) modelPart { return cyl(colGlow, v(0.68*s, 0.27, 0.68*c), 0.1, 0.4) }),
	in(grpArm,
		cone(colDark, v(0, 0.95, 0), 0.18, 0.44).rotated(180, 0, 0),
		cyl(colTeam, v(0, 0.95, 0), 0.19, 0.42),
		cone(colGrey, v(0, 1.37, 0), 0.18, 0.4),
		cyl(colGlow, v(0, 0.94, 0), 0.196, 0.03),
	),
	in(grpRotor,
		cyl(colGrey, v(0, 0.91, 0), 0.5, 0.06),
		box(colGlow, v(0, 0.94, 0), v(0.76, 0.05, 0.76)),
	),
)

// planetEngine is a rocket engine that stands on its head: a great bell open to the
// sky in a ring on four buttresses, with pumps and tanks between them.
var planetEngine = cat(
	[]modelPart{
		cyl(colDark, v(0, 0, 0), 1.09, 0.13),
		cyl(colGrey, v(0, 0.13, 0), 0.62, 0.12),
		cyl(colGrey, v(0, 0.25, 0), 0.33, 0.42),
		cone(colGrey, v(0, 2.02, 0), 0.7, 2.0).rotated(180, 0, 0),
		cyl(colTeam, v(0, 1.64, 0), 0.665, 0.17),
		cyl(colTeamDark, v(0, 1.07, 0), 0.77, 0.23),
		cyl(colLight, v(0, 2.02, 0), 0.73, 0.1),
		cyl(colDark, v(0, 2.115, 0), 0.66, 0.015),
	},
	around(4, 45, func(yaw, s, c float64) modelPart {
		return box(colTeam, v(0.85*s, 0.62, 0.85*c), v(0.24, 1.0, 0.26)).rotated(-9, yaw, 0)
	}),
	around(4, 45, func(yaw, s, c float64) modelPart {
		return box(colDark, v(0.9*s, 0.14, 0.9*c), v(0.4, 0.28, 0.44)).rotated(0, yaw, 0)
	}),
	around(4, 45, func(yaw, s, c float64) modelPart {
		return box(colGrey, v(0.78*s, 1.2, 0.78*c), v(0.3, 0.36, 0.26)).rotated(0, yaw, 0)
	}),
	around(4, 45, func(yaw, s, c float64) modelPart {
		return box(colTeamDark, v(0.87*s, 1.52, 0.87*c), v(0.13, 0.4, 0.13)).rotated(4, yaw, 0)
	}),
	around(4, 45, func(yaw, s, c float64) modelPart { return ballR(colGlow, v(0.88*s, 1.76, 0.88*c), 0.04) }),
	pair(cyl(colLight, v(0.76, 0.13, 0.2), 0.1, 0.6)),
	pair(cyl(colTeam, v(0.78, 0.13, 0), 0.12, 0.72)),
	pair(cyl(colLight, v(0.76, 0.13, -0.2), 0.1, 0.6)),
	[]modelPart{
		cyl(colTeamDark, v(-0.2, 0.38, 0.72), 0.16, 0.4).rotated(0, 0, -90),
		cyl(colTeamDark, v(-0.2, 0.38, -0.72), 0.16, 0.4).rotated(0, 0, -90),
	},
)

// transportCorner is one of the transport's two frames, at z: its shoulders,
// legs, clamps and engine pods.
func transportCorner(z float64) []modelPart {
	return cat(
		pair(box(colTeamDark, v(0.6, 1.12, z), v(0.86, 0.18, 0.22))),
		pair(box(colGrey, v(0.86, 0.68, z), v(0.12, 0.8, 0.2))),
		pair(box(colDark, v(0.83, 0.25, z), v(0.14, 0.2, 0.26))),
		pair(cyl(colTeam, v(1.1, 1.1, z-0.2), 0.14, 0.45).rotated(90, 0, 0)),
		pair(cyl(colGlow, v(1.1, 1.1, z-0.32), 0.1, 0.12).rotated(90, 0, 0)),
	)
}

// gateBlock is a block of the teleporter's ring, deg degrees from the top.
func gateBlock(c colorClass, deg, long, deep float64) modelPart {
	s, k := math.Sincos(deg * math.Pi / 180)
	return box(c, v(0.93*s, lookgen.GateY+0.93*k, 0), v(long, 0.22, deep)).rotated(0, 0, -deg)
}

// titanBot is the Colossus: a low hull with a small cabin, slung between six
// legs with their knees above its deck. It has no gun.
var titanBot = cat(
	spiderLeg(grpLegR, 0.48, 0.52, 40),
	spiderLeg(grpLegRM, 0.48, -0.02, 90),
	spiderLeg(grpLegRB, 0.48, -0.56, 140),
	spiderLeg(grpLegL, -0.48, 0.52, -40),
	spiderLeg(grpLegLM, -0.48, -0.02, -90),
	spiderLeg(grpLegLB, -0.48, -0.56, -140),
	[]modelPart{
		box(colDark, v(0, 0.74, -0.12), v(0.62, 0.2, 1.4)),
		box(colTeam, v(0, 0.98, -0.13), v(0.8, 0.3, 1.3)),
		wedge(colTeam, v(0, 0.98, 0.72), v(0.8, 0.3, 0.4)),
		box(colTeamDark, v(0, 1.2, -0.2), v(0.54, 0.18, 0.96)),
		wedge(colTeamDark, v(0, 1.2, 0.42), v(0.54, 0.18, 0.28)),
		box(colTeam, v(0, 1.34, 0.1), v(0.34, 0.12, 0.46)),
		box(colGlow, v(0, 1.33, 0.34), v(0.3, 0.05, 0.04)),
		box(colGrey, v(0, 0.7, 0.72), v(0.3, 0.26, 0.24)),
	},
	pair(box(colGlow, v(0.1, 1.33, -0.42), v(0.12, 0.1, 0.4))),
)

// spiderLeg is a leg of the Colossus from its hip at (x, z), deg degrees to the
// right of forward, as group g: three parts.
func spiderLeg(g partGroup, x, z, deg float64) []modelPart {
	s, c := math.Sincos(deg * math.Pi / 180)
	at := func(out, y float64) mathx.Vec3 { return v(x+out*s, y, z+out*c) }
	return in(g,
		box(colGrey, at(0.2, 1.12), v(0.2, 0.24, 0.52)).rotated(-34, deg, 0),
		box(colTeam, at(0.5, 0.72), v(0.26, 1.2, 0.26)).rotated(-11, deg, 0),
		box(colDark, at(0.6, 0.07), v(0.38, 0.14, 0.38)).rotated(0, deg, 0),
	)
}

// titanVehicle is the Behemoth: a hull with a bow on four track units, one
// turret as broad as itself, four guns abreast.
var titanVehicle = cat(
	in(grpBase, pair(box(colDark, v(0.81, 0.21, 0.6), v(0.32, 0.42, 0.9)))...),
	in(grpBase, pair(box(colDark, v(0.81, 0.21, -0.6), v(0.32, 0.42, 0.9)))...),
	[]modelPart{
		box(colTeamDark, v(0, 0.45, -0.25), v(1.1, 0.5, 1.6)),
		wedge(colTeamDark, v(0, 0.45, 0.83), v(1.1, 0.5, 0.56)),
		box(colGrey, v(0, 0.74, 0.62), v(0.4, 0.14, 0.24)),
	},
	pair(box(colTeam, v(0.8, 0.53, 0.58), v(0.42, 0.22, 0.86))),
	pair(box(colTeam, v(0.8, 0.53, -0.58), v(0.42, 0.22, 0.86))),
	// The turret's middle is its pivot: the detailed model turns about it too.
	in(grpTurret,
		box(colTeam, v(0, 0.95, -1.0/6), v(1.24, 0.32, 1.1)),
		box(colGrey, v(0, 1.2, -0.38), v(0.42, 0.2, 0.42)),
		box(colTeam, v(0, 1.38, -0.38), v(0.4, 0.16, 0.4)),
		box(colGlow, v(0, 1.38, -0.17), v(0.3, 0.05, 0.03)),
		cyl(colDark, v(0.4, 1.49, -0.38), 0.035, 0.8).rotated(0, 0, 90),
	),
	in(grpBarrel, pair(barrel(colDark, v(1.0/6, 1, 0.3), 0.07, 0.99))...),
	in(grpBarrel, pair(barrel(colDark, v(0.42, 1, 0.3), 0.07, 0.99))...),
	in(grpBarrel, pair(barrel(colGlow, v(1.0/6, 1, 0.68), 0.085, 0.1))...),
	in(grpBarrel, pair(barrel(colGlow, v(0.42, 1, 0.68), 0.085, 0.1))...),
)

// titanAir is the Thunderhead: a ring around one great fan, a ball of light
// in the middle, a long engine on both sides and an emitter underneath.
var titanAir = cat(
	around(8, 0, func(yaw, s, c float64) modelPart {
		return box(colTeam, v(0.72*s, 0.61, 0.72*c), v(0.64, 0.3, 0.26)).rotated(0, yaw, 0)
	}),
	around(6, 30, func(yaw, s, c float64) modelPart {
		return box(colTeamDark, v(0.72*s, 0.98, 0.72*c), v(0.09, 0.56, 0.12)).rotated(-24, yaw, 0)
	}),
	around(4, 45, func(yaw, s, c float64) modelPart {
		return box(colDark, v(0.6*s, 0.24, 0.6*c), v(0.1, 0.48, 0.14)).rotated(0, yaw, 0)
	}),
	[]modelPart{
		box(colTeam, v(0, 0.64, 0.86), v(0.6, 0.34, 0.5)),
		box(colGlow, v(0, 0.88, 0.76), v(0.34, 0.12, 0.3)),
		box(colTeamDark, v(0, 0.66, -0.8), v(0.72, 0.4, 0.36)),
		cyl(colDark, v(0, 0.42, 0), 0.2, 0.34),
		ballR(colGlow, v(0, 0.9, 0), 0.18),
		cone(colGrey, v(0, 0.45, 0), 0.26, 0.4).rotated(180, 0, 0),
		ballR(colGlow, v(0, 0.15, 0), 0.08),
	},
	pair(box(colTeam, v(0.91, 0.64, 0), v(0.28, 0.32, 1.12))),
	pair(cyl(colDark, v(0.91, 0.62, -0.72), 0.11, 0.2).rotated(90, 0, 0)),
	pair(cyl(colDark, v(0.185, 0.61, -1.12), 0.14, 0.2).rotated(90, 0, 0)),
	in(grpRotor, box(colDark, v(0, 0.64, 0), v(1.14, 0.03, 0.2)), box(colDark, v(0, 0.62, 0), v(1.14, 0.03, 0.2)).rotated(0, 90, 0)),
)

// around is n parts in a ring about the middle, the first yaw0 degrees to the
// right of straight ahead; f gets each one's yaw and its sine and cosine.
func around(n int, yaw0 float64, f func(yaw, s, c float64) modelPart) []modelPart {
	var out []modelPart
	for i := range n {
		yaw := yaw0 + 360*float64(i)/float64(n)
		s, c := math.Sincos(yaw * math.Pi / 180)
		out = append(out, f(yaw, s, c))
	}
	return out
}

// railArms is a pair of the advanced air factory's arms: carriages on the
// pad's rail, yaw degrees to either side of straight ahead, reaching over the
// middle.
func railArms(yaw float64) []modelPart {
	s, c := math.Sincos(yaw * math.Pi / 180)
	at := func(r, y float64) mathx.Vec3 { return v(r*s, y, 0.13+r*c) }
	return in(grpArm, cat(
		pair(box(colTeamDark, at(0.757, 0.23), v(0.22, 0.14, 0.16)).rotated(0, yaw, 0)),
		pair(cyl(colGrey, at(0.757, 0.28), 0.045, 0.34).rotated(-38, yaw, 0)),
		pair(cyl(colGrey, at(0.55, 0.55), 0.04, 0.25).rotated(-122, yaw, 0)),
		pair(ballR(colBuild, at(0.34, 0.42), 0.055)),
	)...)
}

// visualScale draws a model bigger (or smaller) than its def radius implies,
// without touching the sim radius (V7: the raider was hard to see; the sniper
// is thin and carries a rifle longer than it is tall).
var visualScale = map[protocol.DefID]float64{"assault_bot": 1.5, "sniper_bot": 1.2}

// applyVisualScale scales every part's position and size by visualScale.
func applyVisualScale(t map[protocol.DefID][]modelPart) map[protocol.DefID][]modelPart {
	for id, k := range visualScale {
		for i := range t[id] {
			p := &t[id][i]
			p.at, p.size = p.at.Scale(k), p.size.Scale(k)
		}
	}
	return t
}

// chassisFallback is the model drawn for a def with no entry in modelParts
// (the -fakeunits stress-test defs, or a def added without a model): a real
// model of the same chassis, so the shape class still reads.
var chassisFallback = [...]protocol.DefID{
	protocol.ChassisSphere:   "artillery_bot",
	protocol.ChassisBox:      "light_tank",
	protocol.ChassisCone:     "fighter",
	protocol.ChassisFlatBox:  "frigate",
	protocol.ChassisCylinder: "laser_tower",
	protocol.ChassisBlock:    "bot_factory",
	protocol.ChassisOrbital:  "orbital_fighter",
}

// models is modelParts compiled (built once at startup).
var models = compileModels(modelParts)

func compileModels(table map[protocol.DefID][]modelPart) map[protocol.DefID]*model {
	out := make(map[protocol.DefID]*model, len(table))
	for id, parts := range table {
		out[id] = compileModel(parts)
		compileRig(out[id], modelRigs[id])
	}
	return out
}

func compileModel(parts []modelPart) *model {
	m := &model{parts: parts, local: make([]affine, len(parts))}
	m.lo = mathx.V3(math.Inf(1), math.Inf(1), math.Inf(1))
	m.hi = m.lo.Scale(-1)
	for i, p := range parts {
		m.local[i] = partTransform(p)
		lo, hi := partBounds(p.mesh, m.local[i])
		m.lo = mathx.V3(math.Min(m.lo.X, lo.X), math.Min(m.lo.Y, lo.Y), math.Min(m.lo.Z, lo.Z))
		m.hi = mathx.V3(math.Max(m.hi.X, hi.X), math.Max(m.hi.Y, hi.Y), math.Max(m.hi.Z, hi.Z))
	}
	return m
}

// modelOf returns the model for a def: its own, else its chassis fallback.
func modelOf(id protocol.DefID, c protocol.Chassis) *model {
	if m, ok := models[id]; ok {
		return m
	}
	if int(c) >= len(chassisFallback) {
		c = protocol.ChassisSphere
	}
	return models[chassisFallback[c]]
}

// partTransform is a part's mesh space -> unit frame transform:
// translate(at) * Ry * Rx * Rz * scale(size).
func partTransform(p modelPart) affine {
	rad := math.Pi / 180
	rx, ry, rz := p.rot.X*rad, p.rot.Y*rad, p.rot.Z*rad
	rotX := affine{X: mathx.V3(1, 0, 0), Y: mathx.V3(0, math.Cos(rx), math.Sin(rx)), Z: mathx.V3(0, -math.Sin(rx), math.Cos(rx))}
	rotY := affine{X: mathx.V3(math.Cos(ry), 0, -math.Sin(ry)), Y: mathx.V3(0, 1, 0), Z: mathx.V3(math.Sin(ry), 0, math.Cos(ry))}
	rotZ := affine{X: mathx.V3(math.Cos(rz), math.Sin(rz), 0), Y: mathx.V3(-math.Sin(rz), math.Cos(rz), 0), Z: mathx.V3(0, 0, 1)}
	scale := scaleAffine(p.size.X, p.size.Y, p.size.Z, mathx.Vec3{})
	move := affine{X: mathx.V3(1, 0, 0), Y: mathx.V3(0, 1, 0), Z: mathx.V3(0, 0, 1), T: p.at}
	return move.then(rotY.then(rotX.then(rotZ.then(scale))))
}

// partBounds is the exact axis-aligned bounding box of mesh m under a.
func partBounds(m meshKind, a affine) (lo, hi mathx.Vec3) {
	lo = mathx.V3(math.Inf(1), math.Inf(1), math.Inf(1))
	hi = lo.Scale(-1)
	grow := func(p, ext mathx.Vec3) {
		lo = mathx.V3(math.Min(lo.X, p.X-ext.X), math.Min(lo.Y, p.Y-ext.Y), math.Min(lo.Z, p.Z-ext.Z))
		hi = mathx.V3(math.Max(hi.X, p.X+ext.X), math.Max(hi.Y, p.Y+ext.Y), math.Max(hi.Z, p.Z+ext.Z))
	}
	// Half-extent along each world axis of the image of a unit circle in the
	// mesh XZ plane (rim) or of the unit sphere.
	ext := func(cols ...mathx.Vec3) mathx.Vec3 {
		var sx, sy, sz float64
		for _, c := range cols {
			sx += c.X * c.X
			sy += c.Y * c.Y
			sz += c.Z * c.Z
		}
		return mathx.V3(math.Sqrt(sx), math.Sqrt(sy), math.Sqrt(sz))
	}
	switch m {
	case meshSphere:
		grow(a.T, ext(a.X, a.Y, a.Z))
	case meshCylinder:
		rim := ext(a.X, a.Z)
		grow(a.apply(mathx.Vec3{}), rim)
		grow(a.apply(mathx.V3(0, 1, 0)), rim)
	case meshCone:
		grow(a.apply(mathx.Vec3{}), ext(a.X, a.Z))
		grow(a.apply(mathx.V3(0, 1, 0)), mathx.Vec3{})
	case meshWedge:
		pos, _ := wedgeTriangles()
		for _, c := range pos {
			grow(a.apply(c), mathx.Vec3{})
		}
	default: // cube
		for _, c := range cubeCorners {
			grow(a.apply(c), mathx.Vec3{})
		}
	}
	return lo, hi
}

var cubeCorners = []mathx.Vec3{
	{X: -0.5, Y: -0.5, Z: -0.5}, {X: 0.5, Y: -0.5, Z: -0.5}, {X: -0.5, Y: 0.5, Z: -0.5}, {X: 0.5, Y: 0.5, Z: -0.5},
	{X: -0.5, Y: -0.5, Z: 0.5}, {X: 0.5, Y: -0.5, Z: 0.5}, {X: -0.5, Y: 0.5, Z: 0.5}, {X: 0.5, Y: 0.5, Z: 0.5},
}

// wedgeTriangles is the wedge mesh: a 1x1x1 ramp centered on the origin,
// full bottom (y = -0.5) and back (z = -0.5) faces, sloping down to a sharp
// front edge at the bottom (y = -0.5, z = +0.5). Flat-shaded, counter-
// clockwise from outside: 8 triangles as 24 (position, normal) vertices.
func wedgeTriangles() (pos, nrm []mathx.Vec3) {
	const h = 0.5
	// Cross-section corners in (y, z): back-bottom, front-bottom, back-top.
	bb, fb, bt := [2]float64{-h, -h}, [2]float64{-h, h}, [2]float64{h, -h}
	p := func(x float64, yz [2]float64) mathx.Vec3 { return mathx.V3(x, yz[0], yz[1]) }
	// face adds a convex polygon, winding it so its normal points along out.
	face := func(out mathx.Vec3, pts ...mathx.Vec3) {
		n := pts[1].Sub(pts[0]).Cross(pts[2].Sub(pts[0]))
		if n.Dot(out) < 0 {
			for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
				pts[i], pts[j] = pts[j], pts[i]
			}
		}
		on := out.Norm()
		for i := 1; i+1 < len(pts); i++ {
			pos = append(pos, pts[0], pts[i], pts[i+1])
			nrm = append(nrm, on, on, on)
		}
	}
	face(mathx.V3(0, -1, 0), p(-h, bb), p(h, bb), p(h, fb), p(-h, fb))
	face(mathx.V3(0, 0, -1), p(-h, bb), p(h, bb), p(h, bt), p(-h, bt))
	face(mathx.V3(0, 1, 1), p(-h, fb), p(h, fb), p(h, bt), p(-h, bt))
	face(mathx.V3(-1, 0, 0), p(-h, bb), p(-h, fb), p(-h, bt))
	face(mathx.V3(1, 0, 0), p(h, bb), p(h, fb), p(h, bt))
	return pos, nrm
}

// titanOrbital is the Corona: a drum in a ring of eight blocks, with six solar
// petals and a lens in the belly.
var titanOrbital = func() []modelPart {
	parts := []modelPart{
		cyl(colTeam, v(0, 0.3, 0), 0.34, 0.36),
		cyl(colDark, v(0, 0.16, 0), 0.24, 0.16),
		ball(colGlow, v(0, 0.16, 0), v(0.18, 0.08, 0.18)),
		cyl(colGrey, v(0, 0.66, 0), 0.2, 0.12),
	}
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		parts = append(parts, box(colTeam, v(0.72*math.Sin(a), 0.45, 0.72*math.Cos(a)), v(0.62, 0.2, 0.2)).rotated(0, a*180/math.Pi, 0))
		if i%2 == 0 {
			parts = append(parts, box(colDark, v(0.48*math.Sin(a), 0.45, 0.48*math.Cos(a)), v(0.12, 0.1, 0.4)).rotated(0, a*180/math.Pi, 0))
		} else {
			parts = append(parts, box(colDark, v(1.1*math.Sin(a), 0.47, 1.1*math.Cos(a)), v(0.36, 0.03, 0.56)).rotated(0, a*180/math.Pi, 0))
		}
	}
	return parts
}()
