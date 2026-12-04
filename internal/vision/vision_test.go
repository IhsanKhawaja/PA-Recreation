package vision

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

func TestCapIsTheDiscAroundTheUnit(t *testing.T) {
	ico := planet.NewIcosphere(5)
	const radius = 500.0
	st := NewStamper(ico.Verts, ico.Neighbors, radius)
	dir := mathx.V3(0.3, 0.8, -0.5).Norm()
	start := int32(0)
	for i, c := range ico.Verts {
		if c.Dot(dir) > ico.Verts[start].Dot(dir) {
			start = int32(i)
		}
	}
	for _, r := range []float64{60, 100, 260} {
		got := slices.Clone(st.Cap(start, dir, r))
		in := make([]bool, len(ico.Verts))
		for _, c := range got {
			if in[c] {
				t.Fatalf("r %v: cell %d twice", r, c)
			}
			in[c] = true
		}
		for c, v := range ico.Verts {
			d := v.Sub(dir).Len() * radius
			if d <= r-1 && !in[c] || d > r+1e-9 && in[c] && int32(c) != start {
				t.Errorf("r %v: cell %d at chord distance %.1f: in cap %v", r, c, d, in[c])
			}
		}
		if again := st.Cap(start, dir, r); !slices.Equal(got, again) {
			t.Errorf("r %v: second call differs", r)
		}
	}
	if c := st.Cap(start, dir, 0); len(c) != 1 || c[0] != start {
		t.Errorf("radius 0: want just the start cell, got %v", c)
	}
	if c := st.Cap(-1, dir, 100); len(c) != 0 {
		t.Errorf("invalid start: want nothing, got %d cells", len(c))
	}
}
