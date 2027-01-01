package netmatch

import (
	"net"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// shareMatch is Ann and Bo with one army against a computer, on two computers.
func shareMatch(t *testing.T) (h *netplay.Host, ann, bo *Game, leave func()) {
	t.Helper()
	h = netplay.NewHost(netplay.HostConfig{Check: "x", Interval: 1})
	t.Cleanup(h.Close)
	h.SetSlot(2, netplay.SlotAI)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go h.Serve(l)
	a, err := netplay.Join(h.Local(), "Ann", "x")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	b, err := netplay.Join(conn, "Bo", "x")
	if err != nil {
		t.Fatal(err)
	}
	b.Ready(true)
	for i := 0; ; i++ {
		if err = h.StartShared([]uint8{1, 1, 2}); err == nil {
			break
		} else if i > 1000 {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	make := func(c *netplay.Client) *Game {
		begin, ok := c.Started()
		for !ok {
			time.Sleep(time.Millisecond)
			begin, ok = c.Started()
		}
		cfg := sim.DefaultConfig()
		cfg.Freq, cfg.Landing = 24, true
		return New(c, begin, cfg, nil)
	}
	return h, make(a), make(b), b.Close
}

// steps plays both until tick, each with what it is told to send once.
func steps(t *testing.T, until uint64, games []*Game, orders ...[]protocol.Command) {
	t.Helper()
	end := time.Now().Add(time.Minute)
	for i, g := range games {
		if i < len(orders) {
			g.Send(orders[i])
		}
	}
	for done := false; !done; {
		done = true
		for _, g := range games {
			if g.World.Tick() >= until {
				continue
			}
			done = false
			if g.Ready() > 0 {
				g.Step(nil)
			} else if time.Now().After(end) {
				t.Fatalf("stuck at tick %d: %v", g.World.Tick(), g.net.Err())
			}
		}
	}
}

// Two people command one army: each lands their own commander, both command everything, and when
// one leaves the other keeps it all. The army is lost with the last of them.
func TestSharedArmy(t *testing.T) {
	_, ann, bo, leave := shareMatch(t)
	both := []*Game{ann, bo}
	if ann.You != 1 || bo.You != 1 || len(ann.World.Players) != 2 {
		t.Fatalf("Ann plays %d, Bo %d, of %d", ann.You, bo.You, len(ann.World.Players))
	}
	spot := func(seat int) protocol.Command {
		for _, z := range ann.SnapshotFor(1).Landing.Zones {
			if z.Seat == seat {
				return protocol.Command{Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot}
			}
		}
		t.Fatalf("no zone for seat %d", seat)
		return protocol.Command{}
	}
	steps(t, ann.World.Tick()+40, both, []protocol.Command{spot(0)}, []protocol.Command{spot(1)})
	until := ann.World.Tick() + 30
	for ann.World.Snapshot().Landing.On {
		steps(t, until, both)
		if until += 30; until > 600 {
			t.Fatal("they never land")
		}
	}
	kings := ann.SnapshotFor(1).Players[0].Commanders
	from := ann.World.Unit(kings[0]).Pos
	to := ann.World.StartPositions()[1]
	move := func(id protocol.EntityID) []protocol.Command {
		return []protocol.Command{{Kind: protocol.CmdMove, Units: []protocol.EntityID{id}, Body: 1, Pos: to}}
	}
	steps(t, ann.World.Tick()+200, both, move(kings[1]), move(kings[0])) // each the other's
	for i, id := range kings {
		if u := ann.World.Unit(id); len(u.Orders) == 0 {
			t.Errorf("commander %d got no order", i)
		}
	}
	if d := ann.World.Unit(kings[0]).Pos.Dist(from); d < 10 {
		t.Errorf("Ann's commander went %.0f on Bo's order", d)
	}
	if a, b := ann.Hash(), bo.Hash(); ann.World.Tick() == bo.World.Tick() && a != b {
		t.Errorf("the computers don't agree: %x, %x", a, b)
	}
	if got := ann.alone(1); got != 0 {
		t.Errorf("alone %b, but both are there", got)
	}
	leave()
	steps(t, ann.World.Tick()+200, both[:1])
	if p := ann.World.Players[0]; !p.Alive || ann.World.Unit(kings[1]) == nil {
		t.Error("the army is gone with Bo")
	}
	if got := ann.alone(1); got != 1<<1 {
		t.Errorf("alone %b, want Ann", got)
	}
	ann.PlayTurn([]protocol.Command{{Player: 1, Kind: protocol.CmdSurrender}})
	if p := ann.World.Players[0]; p.Alive {
		t.Error("the army goes on with nobody")
	}
}

// Somebody who leaves before the landing lands all the same, and nobody has to wait.
func TestSharedArmyLeftWhileLanding(t *testing.T) {
	ps := []netplay.Player{{ID: 1, Name: "Ann", Army: 1}, {ID: 2, Name: "Bo", Slot: 1, Army: 1}, {ID: 3, Name: "AI", Slot: 2, AI: true, Army: 2}}
	cfg := sim.DefaultConfig()
	cfg.Freq, cfg.Landing = 24, true
	g := Again(ps, cfg, nil)
	z := g.World.Snapshot().Landing.Zones
	g.PlayTurn([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}, {Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: z[0].Spot}})
	for range 20 {
		g.PlayTurn(nil)
	}
	if s := g.World.Snapshot().Landing; s.Stage != protocol.LandingCountdown {
		t.Errorf("stage %d: they wait for Bo", s.Stage)
	}
}

// Two armies with sixteen people each, the most there can be: each has a commander, and an army
// lasts until the last of its people has left.
func TestSharedArmiesOfSixteen(t *testing.T) {
	var ps []netplay.Player
	for i := range netplay.MaxPlayers {
		ps = append(ps, netplay.Player{ID: protocol.PlayerID(i + 1), Slot: i, Army: protocol.PlayerID(1 + i/16)})
	}
	cfg := sim.DefaultConfig()
	cfg.Landing = true
	g := Again(ps, cfg, nil)
	if len(g.World.Players) != 2 {
		t.Fatalf("%d armies, want 2", len(g.World.Players))
	}
	for army, want := range map[protocol.PlayerID]uint64{1: 1<<17 - 2, 2: 1<<33 - 1<<17} {
		if got := g.bits(army); got != want {
			t.Errorf("army %d: people %b, want %b", army, got, want)
		}
	}
	gone := func(from, to int) (out []protocol.Command) {
		for i := from; i <= to; i++ {
			out = append(out, protocol.Command{Player: protocol.PlayerID(i), Kind: protocol.CmdSurrender})
		}
		return out
	}
	g.PlayTurn(gone(17, 31)) // they land all the same
	if p := g.World.Players[1]; !p.Alive || g.alone(2) != 1<<32 {
		t.Errorf("after fifteen have left: alive %v, alone %b", p.Alive, g.alone(2))
	}
	z := g.World.Snapshot().Landing.Zones
	var land []protocol.Command
	for _, id := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 32} {
		for _, z := range z {
			if z.Player == netplay.ArmyOf(ps, protocol.PlayerID(id)) && z.Seat == netplay.SeatOf(ps, protocol.PlayerID(id)) {
				land = append(land, protocol.Command{Player: protocol.PlayerID(id), Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot})
				break
			}
		}
	}
	g.PlayTurn(land)
	for range 200 {
		g.PlayTurn(nil)
	}
	s := g.World.Snapshot()
	if s.Landing.On && s.Landing.Stage != protocol.LandingDrop {
		t.Fatalf("still choosing: %+v", s.Landing.Stage)
	}
	for _, p := range s.Players {
		if len(p.Commanders) != 16 {
			t.Errorf("army %d has %d commanders", p.ID, len(p.Commanders))
		}
	}
	g.PlayTurn(gone(32, 32))
	if g.World.Players[1].Alive || !g.World.Players[0].Alive {
		t.Error("the second army has nobody left, the first one everybody")
	}
}
