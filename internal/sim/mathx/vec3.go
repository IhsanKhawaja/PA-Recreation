// Package mathx is the simulation's float64 vector math. It has no dependencies
// so that both the sim and the protocol (and through it, the client) can use it.
package mathx

// Vec3 is a 3D vector in float64. It is a plain value type, safe to copy and serialize.
type Vec3 struct {
	X, Y, Z float64
}
