package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The ground out of sight is dark, and what grows and lies on it is as dark as
// the ground at its foot: white boulders on ground gone grey looked like snow on asphalt.

// fogFoot is where something stands: the three cells around it and how near each is.
type fogFoot struct {
	cell [3]int32
	w    [3]float32
}

func footOf(s *lookgen.Surface, p mathx.Vec3) fogFoot {
	c, w := s.Under(p)
	return fogFoot{c, [3]float32{float32(w[0]), float32(w[1]), float32(w[2])}}
}

// sightSteps is how many shades there are between out of sight and in sight.
const sightSteps = 15

// sight is how far f is in sight, 0..sightSteps, where seen is lookBody.seen; nil = there
// is no fog yet. The ground goes from dark to light between 0.4 and 0.6 (fogged in lookLib).
func (f *fogFoot) sight(seen []float32) int {
	if seen == nil {
		return sightSteps
	}
	v := seen[f.cell[0]]*f.w[0] + seen[f.cell[1]]*f.w[1] + seen[f.cell[2]]*f.w[2]
	return int(math.Round(mathx.Clamp((float64(v)-0.4)/0.2, 0, 1) * sightSteps))
}

// A matrix of scenery has no number to spare, so the sight sits in its first one
// together with the woods (setClime): minus the woods, 0..1, minus twice the sight.
func setSight(m *rl.Matrix, sight int) {
	m.M3 = float32(math.Mod(float64(m.M3), 2)) - 2*float32(sight)
}

func sightOf(m *rl.Matrix) int { return int(-m.M3 / 2) }

// resight brings mats, which stand on feet, up to date with seen and reports whether any changed.
func resight(mats []rl.Matrix, feet []fogFoot, seen []float32) bool {
	changed := false
	for i := range feet {
		if s := feet[i].sight(seen); s != sightOf(&mats[i]) {
			setSight(&mats[i], s)
			changed = true
		}
	}
	return changed
}
