package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// plainSim can't filter by viewer.
type plainSim struct{}

func (plainSim) Step([]protocol.Command)     {}
func (plainSim) Snapshot() protocol.Snapshot { return protocol.Snapshot{} }

// Driver.SnapshotFor fails closed: it never hands out an unfiltered view
// labelled as one player's (G7).
func TestDriverSnapshotForFailsClosed(t *testing.T) {
	d := NewDriver(plainSim{})
	if d.CanFilter() {
		t.Fatal("plainSim reported as filterable")
	}
	defer func() {
		if recover() == nil {
			t.Error("SnapshotFor on a sim that can't filter returned instead of panicking")
		}
	}()
	d.SnapshotFor(1)
}
