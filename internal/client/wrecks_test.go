package client

import (
	"testing"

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
