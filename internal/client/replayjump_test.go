package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// A jump forward and one back end where playing there ends, and the match goes on
// from there as it did.
func TestJumpInAReplay(t *testing.T) {
	var turns []savedTurn
	for k := range uint64(40) {
		turns = append(turns, savedTurn{Tick: k * 25, Orders: []protocol.Command{{Target: protocol.EntityID(k*k + 1)}}})
	}
	r := &recording{turns: turns}
	r.about.Ticks = 1000
	state := func(until uint64) uint64 {
		p := newReplay(&sumSim{}, r)
		for p.tick < until {
			p.Step(nil)
		}
		return stateOf(p)
	}
	p := newReplay(&sumSim{}, r)
	again := func() Sim { return &sumSim{} }
	for _, to := range []uint64{600, 200, 0, 1000, 20, 5000} {
		j := p.jump(to, again)
		if j == nil || !p.away() || p.jump(1, again) != nil {
			t.Fatal("no jump to", to)
		}
		<-j.done
		if !p.arrived() || p.away() || j.share() != 1 {
			t.Fatal("it isn't there")
		}
		if to = min(to, 1000); p.tick != to || stateOf(p) != state(to) {
			t.Errorf("at %d instead of %d, or in another state", p.tick, to)
		}
	}
	if p.jump(1000, again) != nil {
		t.Error("a jump to where it is")
	}
	p.jump(0, again)
	p.halt()
	if p.away() || p.arrived() {
		t.Error("it goes on after it was stopped")
	}
	(*replaySim)(nil).halt()
}

func TestJumpTick(t *testing.T) {
	line := wRect{100, 0, 400, 14}
	for x, want := range map[float32]uint64{50: 0, 100: 0, 300: 6000, 500: 12000, 900: 12000, 301: 6020} {
		if got := jumpTick(line, x, 12000); got != want {
			t.Errorf("at %v: %d, want %d", x, got, want)
		}
	}
}
