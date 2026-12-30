package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The way the view is turned stays the same while it moves over a planet. On a
// ball that doesn't come by itself: pulled up, right, down and left again without
// ever turning it, the view ends up turned by as much of the ball as it went
// around, a few degrees at a time. So the camera remembers a place and how the
// view was turned there. Wherever it goes around that place, it is turned as if it
// had come from there straight away, so the way it took makes no difference.
//
// This knows nothing of north and has no poles: the camera goes over them as over
// any other place. What is far from the place doesn't work out, so the place comes
// along at the end of a leash.

// headLeash is how far from the camera that place may be, radians.
const headLeash = math.Pi / 4

// heading is what the view is turned by.
type heading struct {
	at, up  mathx.Vec3 // the place, a unit vector, and what was up on the screen there; zero = none yet
	dir, on rl.Vector3 // the camera's Dir and Up as this left them: turned by anything else, it begins anew
}

// carry takes v, a direction along the ground at a, to b, straight and without turning it.
func carry(v, a, b mathx.Vec3) mathx.Vec3 {
	axis := a.Cross(b)
	if axis.Len() < 1e-9 {
		return v
	}
	k, ang := axis.Norm(), a.AngleTo(b)
	sin, cos := math.Sincos(ang)
	return v.Scale(cos).Add(k.Cross(v).Scale(sin)).Add(k.Scale(k.Dot(v) * (1 - cos)))
}

// begin is before the camera moves.
func (h *heading) begin(c *OrbitCamera) {
	if h.at == (mathx.Vec3{}) || h.dir != c.Dir || h.on != c.Up {
		h.at, h.up = mvec(c.Dir).Norm(), mvec(c.Up).Norm()
	}
}

// off is how far the view has to turn about its middle to be as it should.
func (h *heading) off(c *OrbitCamera) float64 {
	d := mvec(c.Dir).Norm()
	is, want := mvec(c.Up), carry(h.up, h.at, d)
	return math.Atan2(is.Cross(want).Dot(d), is.Dot(want))
}

// end is after it has moved. free = it was meant to turn, too.
func (h *heading) end(c *OrbitCamera, free bool) {
	if free {
		*h = heading{}
		return
	}
	d := mvec(c.Dir).Norm()
	if far := h.at.AngleTo(d); far > headLeash {
		to := h.at.Slerp(d, (far-headLeash)/far).Norm()
		h.up, h.at = carry(h.up, h.at, to), to
	}
	h.dir, h.on = c.Dir, c.Up
}

// steady moves the camera and keeps the view turned as it was. Over nothing, as in
// the solar-system view, it only moves.
func (c *OrbitCamera) steady(move func()) {
	if c.Radius <= 0 {
		move()
		return
	}
	c.head.begin(c)
	move()
	c.Rotate(c.Dir, c.head.off(c))
	c.head.end(c, false)
}
