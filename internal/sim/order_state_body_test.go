package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Target orders (attack, assist, follow, engage) carry a body in the
// snapshot: the target's when the viewer sees it, else the ordering unit's,
// matching the unit's own position that G7 shows instead.
func TestOrderStateTargetBody(t *testing.T) {
	kinds := []OrderKind{OrderAttack, OrderAssist, OrderFollow, OrderEngage}
	cfg := DefaultConfig()
	cfg.Moon = true
	w := New(cfg)
	allLand(w)
	home := commander(w, 0).Pos.Norm()
	u := spawn(t, w, defs.BotRaider, 1, nearDir(w, home, 20))
	seen := spawn(t, w, defs.VehicleTank, 2, nearDir(w, home, 40))
	// On the moon (body 2), so its body differs from u's.
	moon := protocol.BodyID(2)
	hidden := w.SpawnUnit(defs.Get(defs.VehicleTank), 2, moon, mathx.V3(0, 1, 0))
	gone := w.SpawnUnit(defs.Get(defs.VehicleTank), 2, moon, mathx.V3(1, 0, 0))
	if hidden == nil || gone == nil || hidden.Body != moon {
		t.Fatal("setup: spawn on the moon failed")
	}
	goneSpot := gone.Pos
	w.Units = slices.DeleteFunc(w.Units, func(x *Unit) bool { return x.ID == gone.ID })
	w.updateVision()
	if s := w.SnapshotFor(1); !hasUnit(s, seen.ID) || hasUnit(s, hidden.ID) {
		t.Fatal("setup: one enemy must be visible, the other hidden")
	}

	cases := []struct {
		name   string
		target *Unit
		viewer protocol.PlayerID
		body   protocol.BodyID
		pos    mathx.Vec3
	}{
		{"visible", seen, 1, seen.Body, seen.Pos},
		{"unfiltered", hidden, 0, moon, hidden.Pos},
		{"hidden", hidden, 1, u.Body, u.Pos},           // G7 fallback: u's own body and position
		{"gone", gone, 1, u.Body, u.Pos},               // G7 fallback
		{"gone unfiltered", gone, 0, u.Body, goneSpot}, // stale chase spot, on u's body
	}
	for _, c := range cases {
		for _, k := range kinds {
			// Issued orders leave Body 0 on target orders; Pos holds a
			// stale target spot.
			u.Orders = []Order{{Kind: k, Pos: goneSpot, Target: c.target.ID}}
			q := snapUnit(t, w.SnapshotFor(c.viewer), u.ID).OrderQueue
			if len(q) != 1 {
				t.Fatalf("%s %v: want 1 order, got %+v", c.name, k, q)
			}
			if q[0].Body != c.body {
				t.Errorf("%s %v: Body = %d, want %d", c.name, k, q[0].Body, c.body)
			}
			if q[0].Pos != c.pos {
				t.Errorf("%s %v: Pos = %v, want %v", c.name, k, q[0].Pos, c.pos)
			}
		}
	}

	// Through the real command path too.
	u.Orders = nil
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{u.ID}, Target: seen.ID}})
	q := snapUnit(t, w.SnapshotFor(1), u.ID).OrderQueue
	if len(q) == 0 || q[len(q)-1].Kind != protocol.OrderAttack || q[len(q)-1].Body != seen.Body {
		t.Errorf("CmdAttack: order queue %+v, want an attack order on body %d", q, seen.Body)
	}
}
