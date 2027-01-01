package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netmatch"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Matches with other people (NET-3).

var (
	meetingPoint   = flag.String("meeting-point", "", `how join codes work: "none", a meeting point's address like http://127.0.0.1:8080, or relays like wss://relay.example.com (default: the settings', or public relays)`)
	onlineInterval = flag.Duration("online-interval", 0, "how long a tick takes in a match hosted here, for recordings (default: the game's speed)")
	onlineAuto     = flag.Bool("online-autoplay", false, "in a match with other people the computer gives this player's orders, for tests and recordings")
	onlineTicks    = flag.String("online-record", "", "with -record: save a match with other people only in these ticks, like 0-400,6000-6400")
	onlineDemo     = flag.String("online-demo", "", `for tests and recordings: "Ann host 2" makes a match as Ann and starts it when 2 others are ready, or with "quit" at the end leaves the lobby then, or with "allies 4" has them on Ann's team against 4 computers; "Bo join 127.0.0.1" joins one as Bo`)
	onlineLeave    = flag.Uint64("online-leave", 0, "with -online-demo: leave the match at this tick")
	onlineFilm     = flag.Uint64("online-film", 0, "with -record: from this tick on the camera follows the fighting")
)

// onlineConfig is the world of a match over the network. It comes from st and
// nothing else: a flag on one player's computer would make another world there.
func onlineConfig(st client.GameSetup) sim.Config {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Freq = st.Seed, setupFreqs[st.Size]
	cfg.Moon, cfg.Bodies = st.Planets >= 2, st.Planets
	cfg.Sun, cfg.Cliffs, cfg.Landing = true, true, true
	useSystem(&cfg, st.System())
	cfg.StartMetal = client.StartMetals()[st.Metal].Amount
	cfg.Bounty, cfg.SuddenDeath, cfg.Sandbox = st.RuleValues()
	cfg.Alliances = st.Alliances()
	cfg.Land = st.Land
	return cfg
}

// withSlots gives each player the team and the income of their slot, and a computer player
// its level and style. People who share an army are one player.
func withSlots(cfg sim.Config, st client.GameSetup, people []netplay.Player) sim.Config {
	players := netplay.Armies(people) // of those who share one, the first: netplay/shared.go
	cfg.Teams, cfg.Income = make([]uint8, len(players)), make([]float64, len(players))
	cfg.Styles, cfg.FirstAttacks, cfg.Levels = make([]uint8, len(players)), make([]uint64, len(players)), make([]uint8, len(players))
	for i, p := range players {
		cfg.Income[i] = 1
		if p.Slot >= 0 && p.Slot < len(st.Teams) {
			cfg.Teams[i], cfg.Income[i] = st.Teams[p.Slot], st.IncomeOf(p.Slot)
			if p.AI {
				cfg.Levels[i] = st.LevelOf(p.Slot)
				cfg.Styles[i], cfg.FirstAttacks[i] = st.StyleOf(p.Slot), st.FirstAttackOf(p.Slot)
			}
		}
	}
	cfg.Teams = client.Together(cfg.Teams)
	cfg.Without(len(players), defs.Barred(st.Limit))
	return cfg
}

// again plays a match with other people once more, from its turns.
type again struct{ *netmatch.Game }

func (g again) Step(turn []protocol.Command) { g.PlayTurn(turn) }

// matchAgain is Config.Replay: the match of st as it began, without fog of war.
func matchAgain(st client.GameSetup, players []netplay.Player, useAI, sun bool) (client.Sim, []protocol.TerrainData) {
	if len(players) > 0 {
		g := netmatch.Again(players, withSlots(onlineConfig(st), st, players), nil)
		return again{g}, g.Terrain
	}
	if s, td, ok := ofWar(st, false); ok {
		return s, td
	}
	w, g, td := newMatch(setupConfig(st, sun), useAI)
	if st.Spectate() {
		g = bothAI(w, td)
	}
	return g, td
}

// autoplay is the computer giving this player's orders. They go to the host
// like a person's.
type autoplay struct {
	me      *ai.Player
	terrain []protocol.TerrainData
	landed  bool
	said    bool
	helps   bool // somebody else gives the orders of the army that they share: it only lands
}

func (p *autoplay) orders(s protocol.Snapshot, w *sim.World) []protocol.Command {
	if !s.Landing.On {
		if !p.landed { // known once everybody has
			p.landed = true
			p.me.Landed(w.StartPositions(), w.StartBodies(), p.terrain)
		}
		if p.helps {
			return nil
		}
		return p.me.Think(s)
	}
	if s.Tick <= 4*sim.TickRate {
		return nil
	}
	return p.me.Land(s.Landing)
}

func (g onlineGame) Step(cmds []protocol.Command) {
	w := g.match.World
	if p := g.auto; p != nil {
		if w.Tick()%ai.ThinkEvery == uint64(g.you)%ai.ThinkEvery {
			g.match.Send(p.orders(g.match.SnapshotFor(g.you), w))
		}
		if over, winner, at := w.GameOver(); over && !p.said {
			p.said = true
			fmt.Printf("online: over at tick %d, player %d wins, state %016x\n", at, winner, w.Hash())
		}
	}
	g.match.Step(cmds)
}

// onlineGame is a match over the network as the client plays it.
type onlineGame struct {
	fogView
	match *netmatch.Game
	auto  *autoplay // nil = the player plays
}

func (g onlineGame) Ready() int                           { return g.match.Ready() }
func (g onlineGame) LastTurn() ([]protocol.Command, bool) { return g.match.LastTurn() }
func (g onlineGame) Send(o []protocol.Command)            { g.match.Send(o) }

func setupOnline(cfg *client.Config) {
	cfg.MeetingPoint, cfg.OnlineInterval = *meetingPoint, *onlineInterval
	cfg.OnlineDemo, cfg.OnlineLeave = *onlineDemo, *onlineLeave
	cfg.OnlineCheck, cfg.FilmFrom = netmatch.Check, *onlineFilm
	for _, r := range strings.FieldsFunc(*onlineTicks, func(r rune) bool { return r == ',' }) {
		var a, b uint64
		if _, err := fmt.Sscanf(r, "%d-%d", &a, &b); err != nil {
			fmt.Fprintf(os.Stderr, "-online-record %s: %v\n", r, err)
			os.Exit(2)
		}
		cfg.RecordTicks = append(cfg.RecordTicks, [2]uint64{a, b})
	}
	cfg.OnlineGame = func(c *netplay.Client, begin netplay.Start, st client.GameSetup) (client.OnlineSim, []protocol.TerrainData) {
		m := netmatch.New(c, begin, withSlots(onlineConfig(st), st, begin.Players), nil)
		g := onlineGame{fogView{m, m, m.You, new(bool), m.World.CatalogFor(m.You)}, m, nil}
		if *onlineAuto && m.You != 0 {
			g.auto = &autoplay{me: ai.New(m.You, m.Terrain[0]), terrain: m.Terrain, helps: netplay.SeatOf(begin.Players, begin.You) > 0}
		}
		return g, m.Terrain
	}
}
