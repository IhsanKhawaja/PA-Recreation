package netmatch

import (
	"math"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// recorder keeps every turn, as a recorded match would.
type recorder struct {
	*sim.World
	turns [][]protocol.Command
}

func (r *recorder) Step(cmds []protocol.Command) {
	r.turns = append(r.turns, slices.Clone(cmds))
	r.World.Step(cmds)
}

// Two players on two computers build lines of turned buildings. Both computers
// see the same buildings facing the same way, and so does a world that gets the
// recorded turns afterwards.
func TestTurnedBuildingsAcrossTheNetwork(t *testing.T) {
	h := netplay.NewHost(netplay.HostConfig{Check: "x", Interval: time.Millisecond})
	defer h.Close()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go h.Serve(l)
	h.SetSlot(1, netplay.SlotOpen)
	here, err := netplay.Join(h.Local(), "Host", "x")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	there, err := netplay.Join(conn, "Guest", "x")
	if err != nil {
		t.Fatal(err)
	}
	there.Ready(true)
	for i := 0; h.Start() != nil; i++ {
		if i > 2000 {
			t.Fatal("the match doesn't start")
		}
		time.Sleep(time.Millisecond)
	}
	cfg := sim.DefaultConfig()
	cfg.Freq, cfg.Players = 24, 2
	var games []*Game
	var tapes []*recorder
	for _, c := range []*netplay.Client{here, there} {
		begin, ok := c.Started()
		for !ok {
			time.Sleep(time.Millisecond)
			begin, ok = c.Started()
		}
		games = append(games, New(c, begin, cfg, func(w *sim.World) ai.Sim {
			tapes = append(tapes, &recorder{World: w})
			return tapes[len(tapes)-1]
		}))
	}
	// line is what a drag gives: turrets away from the commander, turned by an
	// angle nobody could type.
	line := func(g *Game, turn float64) []protocol.Command {
		me := g.World.Unit(g.World.Players[g.You-1].Commander)
		at := me.Pos.Norm()
		north := placement.DefaultFacing(at)
		way := north.Scale(math.Cos(turn)).Add(north.Cross(at).Scale(math.Sin(turn)))
		var out []protocol.Command
		for i := range 12 {
			a := (20 + float64(i)*12.5) / g.World.Bodies[0].Radius
			up := at.Scale(math.Cos(a)).Add(way.Scale(math.Sin(a)))
			out = append(out, protocol.Command{Kind: protocol.CmdBuild, Units: []protocol.EntityID{me.ID}, Body: 1, Pos: up.Scale(500),
				Def: defs.DefenseTurret, Append: i > 0, Facing: way.ProjectOnPlane(up).Norm()})
		}
		return out
	}
	const ticks = 3000
	hashes := map[uint64]uint64{}
	for done := 0; done < 2; {
		done = 0
		idle := true
		for i, g := range games {
			tick := g.World.Tick()
			if tick == ticks {
				done++
				continue
			}
			if g.Ready() == 0 {
				if err := []*netplay.Client{here, there}[i].Err(); err != nil {
					t.Fatal(err)
				}
				continue
			}
			idle = false
			var cmds []protocol.Command
			if tick == 5 {
				cmds = line(g, 0.7+2*float64(i))
			}
			g.Step(cmds)
			if tick := g.World.Tick(); tick%50 == 0 {
				if was, ok := hashes[tick]; ok && was != g.World.Hash() {
					t.Fatalf("the computers differ at tick %d", tick)
				}
				hashes[tick] = g.World.Hash()
			}
		}
		if idle {
			time.Sleep(100 * time.Microsecond)
		}
	}
	built := [3]int{}
	for _, u := range games[0].World.Units {
		if u.Def.ID != defs.DefenseTurret {
			continue
		}
		built[u.Owner]++
		if u.Forward.ApproxEq(placement.DefaultFacing(u.Pos.Norm()), 1e-3) {
			t.Errorf("turret %d of player %d stands as if nobody had turned it", u.ID, u.Owner)
		}
	}
	if built[1] < 3 || built[2] < 3 {
		t.Errorf("%d and %d turrets", built[1], built[2])
	}
	// The recording, played again.
	again := sim.New(cfg)
	for _, turn := range tapes[1].turns {
		again.Step(turn)
	}
	if again.Hash() != games[0].World.Hash() {
		t.Error("the recorded match ends in another state")
	}
}
