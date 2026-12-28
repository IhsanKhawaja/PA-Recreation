package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Every wreck lies on the ground: part of it shows while it is full, and it
// goes down as its metal is taken. The same wreck always lies the same way.
func TestWreckFrame(t *testing.T) {
	top := func(d *defs.Def, id protocol.EntityID, left float64) (lo, hi float64) {
		info := defs.Info(d)
		m := modelOf(d.ID, d.Chassis)
		f := wreckFrame(identity, m, info, id, left)
		for i, p := range m.parts {
			l, h := partBounds(p.mesh, f.then(m.local[i]))
			if i == 0 {
				lo, hi = l.Y, h.Y
			}
			lo, hi = min(lo, l.Y), max(hi, h.Y)
		}
		return lo, hi
	}
	for i := range defs.All {
		d := &defs.All[i]
		for _, id := range []protocol.EntityID{1, 77, 1234} {
			lo, full := top(d, id, 1)
			_, half := top(d, id, 0.5)
			if full < 0.25 || lo > 0.15 {
				t.Errorf("%s wreck %d spans %.2f..%.2f radii: it should lie on the ground and show", d.ID, id, lo, full)
			}
			if half >= full {
				t.Errorf("%s wreck %d doesn't go down with its metal", d.ID, id)
			}
			if _, again := top(d, id, 1); again != full {
				t.Errorf("%s wreck %d moved", d.ID, id)
			}
		}
	}
}

func TestWreckLOD(t *testing.T) {
	for _, c := range []struct {
		px    float64
		q     Quality
		wreck bool
		want  int
	}{
		{300, QualityHigh, false, lookgen.LOD0}, {300, QualityLow, false, lookgen.LOD1},
		{50, QualityHigh, false, lookgen.LOD1}, {50, QualityHigh, true, lookgen.LOD2}, {50, QualityLow, false, lookgen.LOD2},
		{100, QualityHigh, true, lookgen.LOD1},
		{15, QualityHigh, false, lookgen.LOD2}, {15, QualityHigh, true, lodRuin}, {15, QualityLow, true, lodRuin},
	} {
		if got := unitLOD(c.px, c.q, c.wreck); got != c.want {
			t.Errorf("%v pixels, quality %v, wreck %v: level %d, want %d", c.px, c.q, c.wreck, got, c.want)
		}
	}
}
