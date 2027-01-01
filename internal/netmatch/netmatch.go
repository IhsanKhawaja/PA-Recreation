// Package netmatch plays a match over the network (netplay) with the real
// simulation: the world every computer makes, the computer players in it, and
// the turns that come from the host.
package netmatch

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The network and the simulation have the same limit.
var _ [netplay.MaxPlayers]struct{} = [sim.MaxPlayers]struct{}{}

// Game is a match under way on this computer. It is a client.Sim, but each
// Step plays the host's next turn, which has to be there (Ready).
type Game struct {
	World   *sim.World
	You     protocol.PlayerID // the player of the world whose army this one plays, 0 for a watcher
	Terrain []protocol.TerrainData

	people []netplay.Player
	shares bool   // some of them share an army
	left   uint64 // of an army that several share: who has left, a bit for each of people (shared.go)

	play ai.Sim // World, or World with the computer players
	net  *netplay.Client
	seen [2]uint64 // what the host was told last: who is beaten, and who would leave a winner behind

	last   []protocol.Command // the turn played by the last Step
	played bool
}

// New makes the match that begin describes, on the world of cfg, and tells the
// host that this computer is ready for it. Every computer has to pass the
// same cfg, which speaks of begin's armies (netplay.Armies); its Players come from begin. stage, if not nil, may put more into
// the world before it starts and take the world's place in it (netbench).
func New(net *netplay.Client, begin netplay.Start, cfg sim.Config, stage func(*sim.World) ai.Sim) *Game {
	g := Again(begin.Players, cfg, stage)
	g.You, g.net = netplay.ArmyOf(begin.Players, begin.You), net
	if _, _, behind := net.Behind(); !behind { // whoever comes back is there once they have caught up
		net.Loaded()
	}
	return g
}

// Again is the same match without the network, for playing its turns once more
// (PlayTurn).
func Again(players []netplay.Player, cfg sim.Config, stage func(*sim.World) ai.Sim) *Game {
	armies := netplay.Armies(players)
	cfg.Players, cfg.Commanders = len(armies), commanders(players)
	g := &Game{World: sim.New(cfg), people: players, shares: commanders(players) != nil}
	for _, b := range g.World.Bodies {
		if td, ok := g.World.Terrain(b.ID); ok {
			g.Terrain = append(g.Terrain, td)
		}
	}
	g.play = g.World
	if stage != nil {
		g.play = stage(g.World)
	}
	var ais []*ai.Player
	for i, p := range armies {
		if id := protocol.PlayerID(i + 1); p.AI {
			ais = append(ais, ai.New(id, g.Terrain[0]).At(cfg.Levels).Playing(cfg.Styles, cfg.FirstAttacks).Landing(cfg.Land).Without(cfg.LockedFor(id))) // the home planet
		}
	}
	if len(ais) > 0 {
		g.play = ai.NewDriver(g.play, ais...)
	}
	return g
}

// PlayTurn plays one turn, as it came.
func (g *Game) PlayTurn(turn []protocol.Command) { g.play.Step(g.orders(turn)) }

// Hash is the state of the world.
func (g *Game) Hash() uint64 { return g.World.Hash() }

// Ready is how many turns are there to be played.
func (g *Game) Ready() int { return g.net.Waiting() }

// Send gives this player's orders to the host.
func (g *Game) Send(cmds []protocol.Command) { g.net.Send(cmds) }

// Step sends cmds and plays the next turn, if it is there. The orders in it
// are everybody's, cmds with one of the next.
func (g *Game) Step(cmds []protocol.Command) {
	g.net.Send(cmds)
	turn, ok := g.net.Turn()
	if g.last, g.played = turn, ok; !ok {
		return
	}
	g.PlayTurn(turn)
	g.net.Stepped(g.World.Hash)
	g.tellBeaten()
}

// tellBeaten tells the host whose commanders are gone: nobody has to wait for them
// when their connections break. And who would decide the match by leaving it: those who
// watch it see it to its end then.
func (g *Game) tellBeaten() {
	out := uint64(0)
	for i := range g.World.Players {
		if p := &g.World.Players[i]; !p.Alive {
			out |= g.bits(p.ID)
		}
	}
	over, _, _ := g.World.GameOver()
	if over {
		out |= 1
	}
	ends := uint64(0)
	for i := range g.World.Players {
		if p := &g.World.Players[i]; p.Alive && oneSide(g.World.Players, p.ID) {
			ends |= g.alone(p.ID)
		}
	}
	if now := [2]uint64{out, ends}; now != g.seen {
		g.seen = now
		g.net.Beaten(out, over, ends)
	}
}

// oneSide reports whether at most one player or team is left without the player without.
func oneSide(ps []sim.Player, without protocol.PlayerID) bool {
	var first *sim.Player
	for i := range ps {
		switch p := &ps[i]; {
		case !p.Alive || p.ID == without:
		case first == nil:
			first = p
		case p.Team == 0 || p.Team != first.Team:
			return false
		}
	}
	return true
}

// LastTurn is what the last Step played, if it played one.
func (g *Game) LastTurn() ([]protocol.Command, bool) { return g.last, g.played }

// Snapshot is the whole world, SnapshotFor what one player sees of it.
func (g *Game) Snapshot() protocol.Snapshot { return g.World.Snapshot() }

// SnapshotFor makes Game an ai.ViewSource.
func (g *Game) SnapshotFor(p protocol.PlayerID) protocol.Snapshot { return g.World.SnapshotFor(p) }

// Check is the same for two copies of the game that play the same match from
// the same orders: it comes from what units and buildings are, and from a
// short battle of one of each on this computer. Whatever it misses, the
// hashes compared during a match find.
var Check = sync.OnceValue(func() string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%+v", defs.Catalog())
	cfg := sim.DefaultConfig()
	cfg.Freq, cfg.PlanetRadius, cfg.Moon, cfg.Sun, cfg.Cliffs = 24, 300, true, true, true
	w := sim.New(cfg)
	rng := rand.New(rand.NewPCG(1, 2))
	at := w.StartPositions()[0].Norm()
	for i := range defs.All {
		for _, p := range w.Players {
			side := mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5)
			w.SpawnUnit(&defs.All[i], p.ID, 1, at.Add(side.Scale(0.7)))
		}
	}
	ground := func(w *sim.World) { // it isn't in the world's hash
		for _, b := range w.Bodies {
			for _, r := range b.Terrain.Heights {
				fmt.Fprintf(h, "%x", math.Float64bits(r))
			}
			fmt.Fprint(h, b.Terrain.MetalSpots)
		}
	}
	ground(w)
	ground(designed())
	for range 200 {
		w.Step(nil)
	}
	fmt.Fprintf(h, "%016x", w.Hash())
	return fmt.Sprintf("%d-%016x", netplay.Version, h.Sum64())
})

// designed is a small world with a planet of every kind that has ground: how
// the designer's knobs and kinds shape it is in Check too.
func designed() *sim.World {
	cfg := sim.DefaultConfig()
	cfg.Freq, cfg.Cliffs = 24, true
	sys := planetspec.Default().Typical(planetspec.Volcano).System()
	for i, k := range []planetspec.Kind{planetspec.Ocean, planetspec.Metal, planetspec.Ice, planetspec.Lush, planetspec.Desert} {
		sys.Add(sys.NewMoon(uint64(i)).Typical(k))
	}
	for t := planetspec.Hill; t <= planetspec.Landing; t++ { // one of everything that can be placed
		at := mathx.V3(mathx.Cos(float64(t)), 0.2, mathx.Sin(float64(t))).Norm()
		sys.Home.Stamps = sys.Home.Stamps.With(planetspec.Stamp{Tool: t, Style: planetspec.Ramps2, At: at, Size: 60, Level: 0.4, Turn: 1})
	}
	cfg.Planet, cfg.Moons = &sys.Home, sys.All()
	return sim.New(cfg)
}
