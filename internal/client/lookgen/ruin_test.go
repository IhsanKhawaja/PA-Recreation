package lookgen

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// covers is how many squares of a grid m hides, seen from straight above
// (axis 1) or from the side.
func covers(m *Model, axis int) map[[2]int]bool {
	const step = 0.03
	out := map[[2]int]bool{}
	flat := func(p mathx.Vec3) (float64, float64) {
		switch axis {
		case 0:
			return p.Z / step, p.Y / step
		case 1:
			return p.X / step, p.Z / step
		}
		return p.X / step, p.Y / step
	}
	for g := range Belt + 1 {
		b := &m.Groups[g]
		for i := 0; i < len(b.I); i += 3 {
			ax, ay := flat(b.V[b.I[i]].P)
			bx, by := flat(b.V[b.I[i+1]].P)
			cx, cy := flat(b.V[b.I[i+2]].P)
			area := (bx-ax)*(cy-ay) - (cx-ax)*(by-ay)
			if math.Abs(area) < 1e-9 {
				continue
			}
			for x := int(math.Floor(min(ax, bx, cx))); x <= int(max(ax, bx, cx)); x++ {
				for y := int(math.Floor(min(ay, by, cy))); y <= int(max(ay, by, cy)); y++ {
					px, py := float64(x)+0.5, float64(y)+0.5
					u := ((bx-ax)*(py-ay) - (px-ax)*(by-ay)) / area
					v := ((px-ax)*(cy-ay) - (cx-ax)*(py-ay)) / area
					if u >= 0 && v >= 0 && u+v <= 1 {
						out[[2]int{x, y}] = true
					}
				}
			}
		}
	}
	return out
}

// TestRuin: far fewer triangles, and hardly a hole in the outline.
func TestRuin(t *testing.T) {
	all, few := 0, 0
	for name, make := range All {
		one := make(LOD2)
		m, r := one.Spread(Fallen), Ruin(one)
		for g := range Belt + 1 {
			all += m.Groups[g].Tris()

		}
		few += r.Groups[Body].Tris()
		for axis := range 3 {
			whole, left, gone := covers(m, axis), covers(r, axis), 0
			for k := range whole {
				if !left[k] {
					gone++
				}
			}
			if gone*100 > 20*len(whole) {
				t.Errorf("%s, along axis %d: %d of %d squares gone", name, axis, gone, len(whole))
			}
		}
		if again := Ruin(m); !slices.Equal(again.Groups[Body].V, r.Groups[Body].V) {
			t.Errorf("%s: another shape each time", name)
		}
	}
	if few > all*3/5 {
		t.Errorf("%d triangles of %d", few, all)
	}
}
