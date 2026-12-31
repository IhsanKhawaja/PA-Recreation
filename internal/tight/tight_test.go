package tight

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Everybody gets where they are sent, without long ways round and without standing in each
// other's way. late is how much longer than the straight way at full speed they may take
// on average, still the share of their time that they may stand still. Before paths knew the
// streets between buildings the average was 0.2 to 0.8, and in some stages units were left behind.
func TestTight(t *testing.T) {
	for _, c := range []struct {
		name        string
		late, still float64
	}{
		{"solo", 0.25, 0.01}, {"into", 0.2, 0.01}, {"group", 0.25, 0.01}, {"exits", 0.2, 0.01}, {"builders", 0.2, 0.01},
		{"gate", 1.2, 0.03}, {"meet", 0.3, 0.03}, {"titans", 0.25, 0.02}, {"parked", 0.25, 0.01}, {"strait", 0.5, 0.05}, {"rows", 0.25, 0.01},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, err := New(c.name, 1)
			if err != nil {
				t.Fatal(err)
			}
			for n := 0; !s.Done(); n++ {
				if s.Step(nil); n > 60*60*sim.TickRate {
					t.Fatal("it never ends")
				}
			}
			late, still, took := 0.0, 0.0, 0.0
			for i, trip := range s.Trips {
				if !trip.OK {
					t.Errorf("trip %d: a %s stopped %.0f from where it was sent, after %.0f s", i, trip.Def, trip.Left, trip.Took)
				}
				late += max(0, trip.Took/max(1, trip.Direct)-1) / float64(len(s.Trips))
				still, took = still+trip.Still, took+trip.Took
			}
			if late > c.late || still > c.still*took {
				t.Errorf("%d trips: %.2f late (at most %.2f), %.3f of the time still (at most %.2f)", len(s.Trips), late, c.late, still/took, c.still)
			}
		})
	}
}
