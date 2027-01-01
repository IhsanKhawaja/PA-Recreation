package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How an asteroid comes: until its time it is one of the belt's rocks and nothing of it shows.
// In the last seconds it drifts out of the belt to its place, slower and slower, and lies there
// when the match says that it has come.

const (
	arriveSeconds = 14.0
	arriveFrom    = 2400.0 // how far from its place it is when it starts to show
)

// DemoComes lets every asteroid of a match come after this many seconds (-demo-comes).
var DemoComes float64

// comesIn is how many seconds are left until b comes, 0 or less if it is there.
func (a *App) comesIn(b *protocol.BodyState, alpha float64) float64 {
	at := b.Comes
	if DemoComes > 0 && b.Parent == 0 && b.Radius <= beltLargest {
		at = uint64(DemoComes * 20)
	}
	if at == 0 {
		return 0
	}
	return (float64(at) - float64(a.curr.Tick) - alpha) / 20
}

// inBelt reports whether nothing is to be seen yet of body id.
func (a *App) inBelt(id protocol.BodyID, alpha float64) bool {
	b, ok := findBody(a.curr, id)
	return ok && a.comesIn(&b, alpha) > arriveSeconds
}

// drift is how far b, whose place is at, still is from there.
func (a *App) drift(b *protocol.BodyState, at mathx.Vec3, alpha float64) mathx.Vec3 {
	left := min(a.comesIn(b, alpha)/arriveSeconds, 1)
	if left <= 0 {
		return mathx.Vec3{}
	}
	out := at.Sub(sunPosition(a.curr)).Norm()
	up := mathx.V3(0, 1, 0)
	dir := out.Scale(0.5).Add(up.Scale(0.3)).Add(up.Cross(out).Scale(0.8)) // from behind and a little above
	return dir.Norm().Scale(arriveFrom * left * left)
}
