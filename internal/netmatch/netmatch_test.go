package netmatch

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

func TestCheckIsSteady(t *testing.T) {
	a := Check()
	if a == "" || a != Check() {
		t.Fatalf("%q, then %q", a, Check())
	}
}

// A match alone with the computer: the host's own copy gets its orders back
// through the turns, and only for its own units.
func TestGamePlaysTurns(t *testing.T) {
	h := netplay.NewHost(netplay.HostConfig{Check: "x", Interval: 1})
	defer h.Close()
	h.SetSlot(1, netplay.SlotAI)
	c, err := netplay.Join(h.Local(), "Me", "x")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Start(); err != nil {
		t.Fatal(err)
	}
	begin, ok := c.Started()
	for !ok {
		begin, ok = c.Started()
	}
	cfg := sim.DefaultConfig()
	cfg.Freq, cfg.Players = 24, 4 // Players comes from the match, not from here
	g := New(c, begin, cfg, nil)
	if n := len(g.World.Players); n != 2 || g.You != 1 {
		t.Fatalf("%d players, you are %d", n, g.You)
	}
	mine, theirs := g.World.Players[0].Commander, g.World.Players[1].Commander
	to := g.World.StartPositions()[1]
	sent := false
	for g.World.Tick() < 400 {
		if g.Ready() == 0 {
			if c.Err() != nil {
				t.Fatal(c.Err())
			}
			continue
		}
		var cmds []protocol.Command
		if !sent {
			sent = true
			cmds = []protocol.Command{{Player: 2, Kind: protocol.CmdMove, Units: []protocol.EntityID{mine, theirs}, Body: 1, Pos: to}}
		}
		g.Step(cmds)
	}
	if d := g.World.Unit(mine).Pos.Sub(g.World.StartPositions()[0]).Len(); d < 50 {
		t.Errorf("the own commander went %.0f, want it on its way", d)
	}
	if len(g.World.Units) < 3 {
		t.Error("the computer player builds nothing")
	}
}
