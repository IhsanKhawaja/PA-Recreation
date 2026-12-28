package client

import (
	"slices"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// slowSim counts its ticks and keeps every order it was given.
type slowSim struct {
	tick   uint64
	orders []protocol.EntityID
	wait   time.Duration
}

func (s *slowSim) Step(cmds []protocol.Command) {
	time.Sleep(s.wait)
	s.tick++
	for _, c := range cmds {
		s.orders = append(s.orders, c.Target)
	}
}

func (s *slowSim) Snapshot() protocol.Snapshot { return protocol.Snapshot{Tick: s.tick} }

// Whether ticks run ahead or not, they come in order, one at a time, and every
// order arrives exactly once, in order.
func TestStepperKeepsOrder(t *testing.T) {
	for _, wait := range []time.Duration{0, 3 * time.Millisecond} {
		sim := &slowSim{wait: wait}
		var s stepper
		var pending []protocol.Command
		var given []protocol.EntityID
		ahead := 0
		for i := range 60 {
			give := func() {
				given = append(given, protocol.EntityID(len(given)+1))
				pending = append(pending, protocol.Command{Target: given[len(given)-1]})
			}
			give()
			if s.ahead(sim, pending, 0.01, 0.01) {
				pending = pending[:0]
				ahead++
			}
			give() // while the tick may be under way
			r, used := s.next(sim, pending)
			if used {
				pending = pending[:0]
			}
			if r.snap.Tick != uint64(i+1) {
				t.Fatalf("tick %d, want %d", r.snap.Tick, i+1)
			}
		}
		if _, used := s.next(sim, pending); !used {
			s.next(sim, pending)
		}
		if !slices.Equal(sim.orders, given) {
			t.Errorf("wait %v: orders %v, want %v", wait, sim.orders, given)
		}
		if wait > 0 && ahead < 50 || wait == 0 && ahead > 25 {
			t.Errorf("wait %v: %d ticks ran ahead", wait, ahead)
		}
	}
}

func TestStepperDrop(t *testing.T) {
	sim := &slowSim{wait: 3 * time.Millisecond}
	var s stepper
	s.next(sim, nil)
	if !s.ahead(sim, nil, 0, 0) {
		t.Fatal("a slow tick did not run ahead")
	}
	s.drop()
	if s.busy || sim.tick != 2 {
		t.Errorf("busy %v at tick %d after drop", s.busy, sim.tick)
	}
	if s.ahead(sim, nil, 0, 0) {
		t.Error("a new game must be timed before its ticks run ahead")
	}
}
