package placement

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// DefaultFacing is the way the front of a structure at dir (a unit direction
// from the body center) points when nobody turned it: toward the north pole
// (+Y), or +X near the poles.
func DefaultFacing(dir mathx.Vec3) mathx.Vec3 {
	f := mathx.V3(0, 1, 0).ProjectOnPlane(dir)
	if f.Len() < 1e-6 {
		f = mathx.V3(1, 0, 0).ProjectOnPlane(dir)
	}
	return f.Norm()
}

// Facing is want as the front of a structure at dir can have it: along the
// ground and of length 1. The zero vector, a direction straight up or down and
// anything that isn't a number give DefaultFacing. The sim turns an order's
// facing into this on every computer, whatever was sent.
func Facing(dir, want mathx.Vec3) mathx.Vec3 {
	f := want.Norm().ProjectOnPlane(dir)
	if l := f.Len(); !(l > 1e-3) || math.IsInf(l, 0) {
		return DefaultFacing(dir)
	}
	return f.Norm()
}
