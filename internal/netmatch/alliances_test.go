package netmatch

import (
	"net"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Two people become allies and stop being it, on two computers that stay alike.
func TestAllianceAcrossTheNetwork(t *testing.T) {
	h := netplay.NewHost(netplay.HostConfig{Check: "x", Interval: 1})
	defer h.Close()
	h.SetSlot(2, netplay.SlotAI)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go h.Serve(l)
	ann, err := netplay.Join(h.Local(), "Ann", "x")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	bo, err := netplay.Join(conn, "Bo", "x")
	if err != nil {
		t.Fatal(err)
	}
	bo.Ready(true)
	for i := 0; h.Start() != nil; i++ {
		if i > 1000 {
			t.Fatal("no start")
		}
		time.Sleep(time.Millisecond)
	}
	var games [2]*Game
	for i, c := range []*netplay.Client{ann, bo} {
		begin, ok := c.Started()
		for !ok {
			time.Sleep(time.Millisecond)
			begin, ok = c.Started()
		}
		cfg := sim.DefaultConfig()
		cfg.Freq, cfg.Alliances = 24, true
		games[i] = New(c, begin, cfg, nil)
	}
	play := func(until uint64) {
		t.Helper()
		end := time.Now().Add(time.Minute)
		for games[0].World.Tick() < until || games[1].World.Tick() < until {
			for _, g := range games {
				if g.World.Tick() < until && g.Ready() > 0 {
					g.Step(nil)
				}
			}
			if time.Now().After(end) {
				t.Fatalf("stuck at ticks %d and %d", games[0].World.Tick(), games[1].World.Tick())
			}
		}
		if a, b := games[0].World.Hash(), games[1].World.Hash(); a != b {
			t.Fatalf("tick %d: %x and %x", until, a, b)
		}
	}
	allies := func() uint64 { return games[1].SnapshotFor(2).Players[1].Allies }
	games[0].Send([]protocol.Command{{Player: 1, Kind: protocol.CmdAlly, Target: 2, Count: 1}})
	play(200)
	if s := games[1].SnapshotFor(2).Players[1]; s.Asked != 1<<1 || s.Allies != 0 {
		t.Fatalf("Bo hears of the offer: %+v", s)
	}
	games[1].Send([]protocol.Command{{Player: 2, Kind: protocol.CmdAlly, Target: 1, Count: 1}})
	play(400)
	if allies() != 1<<1 {
		t.Fatal("no alliance")
	}
	games[0].Send([]protocol.Command{{Player: 1, Kind: protocol.CmdAlly, Target: 2}})
	play(600)
	if allies() != 0 {
		t.Error("Ann has ended it, and it goes on")
	}
}
