package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestAddPulses(t *testing.T) {
	at := mathx.Vec3{X: 300}
	a := &App{}
	a.addPulses([]protocol.Command{
		{Kind: protocol.CmdMove, Body: 1, Pos: at},
		{Kind: protocol.CmdAttack, Target: 7},
		{Kind: protocol.CmdStop},
		{Kind: protocol.CmdQueueUnit, Count: 5},
		{Kind: protocol.CmdSetRally, Body: 1}, // clears the rally point
		{Kind: protocol.CmdSetRally, Body: 1, Pos: at},
	})
	if len(a.pulses) != 3 || a.pulses[0].col != orderMoveColor || a.pulses[1].target != 7 || a.pulses[2].col != rallyColor {
		t.Fatalf("want a move, an attack and a rally ring, got %+v", a.pulses)
	}
	a.pulses = nil
	line := make([]protocol.Command, 500) // a formation line
	for i := range line {
		line[i] = protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at}
	}
	if a.addPulses(line); len(a.pulses) != 0 {
		t.Fatalf("a line of 500 pulses %d times", len(a.pulses))
	}
}

func TestPulseRingCloses(t *testing.T) {
	r0, f0 := pulseRing(pulseLife, orderMarkerRadius)
	r1, f1 := pulseRing(pulseLife/2, orderMarkerRadius)
	r2, f2 := pulseRing(0, orderMarkerRadius)
	if r0 != pulseFrom || r2 != orderMarkerRadius || !(r0 > r1 && r1 > r2) || !(f0 > f1 && f1 > f2) || f2 != 0 {
		t.Errorf("radius %.1f %.1f %.1f, fade %.2f %.2f %.2f", r0, r1, r2, f0, f1, f2)
	}
}
