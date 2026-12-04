package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Chassis shapes and instance transforms. This file is pure (no raylib calls);
// unitdraw.go turns the results into raylib meshes and matrices.

// affine is a 3x4 transform: p' = X*p.x + Y*p.y + Z*p.z + T.
type affine struct{ X, Y, Z, T mathx.Vec3 }

func (a affine) apply(p mathx.Vec3) mathx.Vec3 {
	return a.X.Scale(p.X).Add(a.Y.Scale(p.Y)).Add(a.Z.Scale(p.Z)).Add(a.T)
}

func (a affine) applyDir(d mathx.Vec3) mathx.Vec3 {
	return a.X.Scale(d.X).Add(a.Y.Scale(d.Y)).Add(a.Z.Scale(d.Z))
}

// then returns the transform that applies b first, then a.
func (a affine) then(b affine) affine {
	return affine{X: a.applyDir(b.X), Y: a.applyDir(b.Y), Z: a.applyDir(b.Z), T: a.apply(b.T)}
}

// meshKind is a primitive mesh that chassis shapes and model parts are built
// from. All are generated at unit size, with raylib's conventions noted below
// (the wedge is built in code).
type meshKind uint8

const (
	meshSphere   meshKind = iota // radius 1, centered on the origin
	meshCube                     // 1x1x1, centered on the origin
	meshCone                     // base radius 1 at y=0, apex at y=1
	meshCylinder                 // radius 1, from y=0 to y=1
	meshWedge                    // 1x1x1 ramp centered on the origin, high at the back (-Z), sharp edge at the bottom front (models.go)
	numMeshKinds
)

// chassisShape says how to draw a chassis for a unit of radius 1 in the unit
// frame: X = right, Y = up (surface normal), Z = forward, origin on the ground.
type chassisShape struct {
	mesh   meshKind
	local  affine  // mesh space -> unit frame (radius 1)
	height float64 // top of the shape above the ground, in radii
}

func scaleAffine(x, y, z float64, t mathx.Vec3) affine {
	return affine{X: mathx.V3(x, 0, 0), Y: mathx.V3(0, y, 0), Z: mathx.V3(0, 0, z), T: t}
}

// chassisShapes is indexed by protocol.Chassis.
var chassisShapes = [...]chassisShape{
	protocol.ChassisSphere: {mesh: meshSphere, local: scaleAffine(1, 1, 1, mathx.V3(0, 1, 0)), height: 2},
	protocol.ChassisBox:    {mesh: meshCube, local: scaleAffine(1.5, 1, 2, mathx.V3(0, 0.5, 0)), height: 1},
	// Air: a cone lying along forward, nose first (mesh +Y -> unit +Z).
	protocol.ChassisCone: {mesh: meshCone, local: affine{
		X: mathx.V3(0.8, 0, 0), Y: mathx.V3(0, 0, 2.2), Z: mathx.V3(0, -0.8, 0), T: mathx.V3(0, 0.8, -1.1),
	}, height: 1.6},
	protocol.ChassisFlatBox:  {mesh: meshCube, local: scaleAffine(1.3, 0.5, 2.4, mathx.V3(0, 0.25, 0)), height: 0.5},
	protocol.ChassisCylinder: {mesh: meshCylinder, local: scaleAffine(1, 1.2, 1, mathx.Vec3{}), height: 1.2},
	protocol.ChassisBlock:    {mesh: meshCube, local: scaleAffine(2, 1.2, 2, mathx.V3(0, 0.6, 0)), height: 1.2},
	// Orbital: a wide flattened sphere (a saucer), so it reads differently
	// from every surface and air shape. The sim already puts it at orbit height.
	protocol.ChassisOrbital: {mesh: meshSphere, local: scaleAffine(1.7, 0.45, 1.7, mathx.V3(0, 0.45, 0)), height: 0.9},
}

func shapeOf(c protocol.Chassis) chassisShape {
	if int(c) < len(chassisShapes) {
		return chassisShapes[c]
	}
	return chassisShapes[protocol.ChassisSphere]
}

// unitFrame returns an orthonormal right/up/forward frame at a surface point.
// up is the surface normal; forward is projected onto the tangent plane and
// falls back to any tangent when it is zero or parallel to up.
func unitFrame(up, forward mathx.Vec3) (right, upN, fwd mathx.Vec3) {
	upN = up.Norm()
	fwd = forward.ProjectOnPlane(upN)
	if fwd.LenSq() < 1e-12 {
		fwd = upN.AnyPerp()
	}
	fwd = fwd.Norm()
	right = upN.Cross(fwd)
	return right, upN, fwd
}

// instanceTransform maps mesh space to world space for one unit standing at
// ground (world space), oriented by up/forward, of radius r and build scale s.
func instanceTransform(shape chassisShape, ground, up, forward mathx.Vec3, r, s float64) affine {
	return modelFrame(ground, up, forward, r, s).then(shape.local)
}

// modelFrame maps the unit frame of a radius-1 unit (X right, Y up, Z
// forward, origin on the ground; the space models and chassis shapes are
// defined in) to world space for a unit standing at ground, oriented by
// up/forward, of radius r and build scale s.
func modelFrame(ground, up, forward mathx.Vec3, r, s float64) affine {
	right, upN, fwd := unitFrame(up, forward)
	k := r * s
	return affine{X: right.Scale(k), Y: upN.Scale(k), Z: fwd.Scale(k), T: ground}
}

// buildScale is how big a unit under construction is drawn: it grows from 30%
// to full size with build progress.
func buildScale(built float64) float64 {
	return 0.3 + 0.7*mathx.Clamp(built, 0, 1)
}

// numChassis is the number of chassis shapes (protocol.Chassis values).
const numChassis = len(chassisShapes)
