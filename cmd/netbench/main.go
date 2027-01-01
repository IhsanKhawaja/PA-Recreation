// Command netbench plays a whole match over the network without a window, to
// check that computers stay in step: one copy hosts, others join it, and in
// every copy a computer player gives the orders a person would, through the
// network. All copies print the same hashes.
//
//	go run ./cmd/netbench -host 127.0.0.1:7777 -guests 1
//	go run ./cmd/netbench -join 127.0.0.1:7777
//
// With -point they meet as the game does, by a join code from a meeting point
// (cmd/meetpoint):
//
//	go run ./cmd/netbench -point http://127.0.0.1:8080 -guests 1
//	go run ./cmd/netbench -point http://127.0.0.1:8080 -join ABC-DEF
//
// With -point public they use the public relays, or with -point wss://... those.
// -relays only tries which public relays work, and -check prints what two copies
// compare before a match: copies that print the same can play together.
//
// -lag, -jitter and -slow make this copy's connection or computer worse,
// -leave makes it go away in the middle and -quit say goodbye first, and -horde
// plays the battles the speed is tested with. When the host goes, one of the
// others takes its place.
//
// -cut breaks this copy's connection at a tick without leaving, so that it has to come
// back, -off keeps it from finding the match for a while, and -key keeps what another run
// needs to come back after -leave: the same command with -rejoin. -watch watches. With a
// meeting point the copy that has become the host can be found by the same code.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netmatch"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

var (
	hostAt    = flag.String("host", "", "make a match and wait for the others at this address")
	joinAt    = flag.String("join", "", "join the match at this address, or with -point the one with this code")
	point     = flag.String("point", "", "meet by a join code: from the meeting point at this address, with \"public\" from the public relays, or from relays at wss://...")
	tryRelays = flag.Bool("relays", false, "only try the public relays")
	showCheck = flag.Bool("check", false, "only print what copies of the game compare before a match")
	stun      = flag.String("stun", "", "with -point: STUN servers, separated by commas (default: public ones)")
	only      = flag.String("only", "", `with -point: connect only this way, "direct" or "relayed"`)
	name      = flag.String("name", "", "this player's name")
	guests    = flag.Int("guests", 1, "with -host: how many others to wait for")
	computer  = flag.Int("ai", 0, "with -host: how many computer players besides")
	seed      = flag.Uint64("seed", 1, "with -host: the match's seed")
	bodies    = flag.Int("bodies", 2, "with -host: planets and moons")
	planets   = flag.Int("planets", 0, "with -host: play in a new solar system with this many planets and moons, 1 to 16, made from the seed")
	starts    = flag.Bool("starts", false, "with -planets: the players can start on every planet that has room, and choose one with -landing")
	share     = flag.String("share", "", "with -host: who plays one army together, a digit each in the order of the slots, 0 = their own: 1100, or 2x16")
	teams     = flag.String("teams", "", "with -host: everybody's team, a digit each in the order of the slots, 0 = none: 1122 is two against two, and so is 2x2")
	landing   = flag.Bool("landing", true, "with -host: begin with the landing phase")
	hordes    = flag.String("horde", "", `with -host: a battle of "tiny", "large" or "titans"`)
	interval  = flag.Duration("interval", netplay.DefaultInterval, "how long a tick takes where this copy hosts; less plays faster than the game does")

	ticks     = flag.Uint64("ticks", 60000, "leave after this many ticks, if the match isn't over")
	leave     = flag.Uint64("leave", 0, "cut the connection at this tick, without a goodbye")
	quit      = flag.Uint64("quit", 0, "leave the match at this tick, as a player does")
	lag       = flag.Duration("lag", 0, "what this copy sends and hears takes this much longer, each way")
	jitter    = flag.Duration("jitter", 0, "and up to this much more, different every time")
	slow      = flag.Duration("slow", 0, "every tick takes this much longer here")
	cut       = flag.Uint64("cut", 0, "break the connection at this tick, and come back")
	off       = flag.Duration("off", 0, "with -cut: not before this much time has passed")
	keyFile   = flag.String("key", "", "keep this player's key in this file")
	rejoin    = flag.Bool("rejoin", false, "with -join and -key: come back into the match that another run was in")
	watch     = flag.Bool("watch", false, "with -join: only watch, also a match under way")
	delay     = flag.Int("delay", 0, "with -host: how many ticks behind the match watchers are")
	watchers  = flag.Int("watchers", 0, "with -host: how many watchers to wait for")
	keep      = flag.Duration("keep", netplay.KeepPlace, "how long the place of a player is kept whose connection broke, 0 = not at all")
	wait      = flag.Duration("wait", 0, "with -keep: how long the match waits for them")
	corrupt   = flag.Uint64("corrupt", 0, "at this tick, change this copy's game, to see that it is found out")
	every     = flag.Uint64("print", 1000, "print the hash every so many ticks")
	brainless = flag.Bool("idle", false, "give no orders")
)

// settings is what the host decides for everybody.
type settings struct {
	Seed    uint64
	Bodies  int
	Landing bool
	Planets int    `json:",omitempty"`
	Players int    `json:",omitempty"` // for the size of them
	Teams   string `json:",omitempty"`
	Starts  bool   `json:",omitempty"` // on every planet that has room
	Horde   string
}

func (s settings) config() (sim.Config, func(*sim.World) ai.Sim, error) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Bodies, cfg.Moon, cfg.Sun, cfg.Cliffs, cfg.Landing = s.Seed, s.Bodies, true, true, true, s.Landing
	if s.Planets > 0 {
		sys := planetspec.Generate(s.Seed, s.Planets, 1, s.Players)
		for n := 2; s.Starts && n <= sys.Bodies(); n++ {
			sys.SetStart(n, true)
		}
		cfg.Planet, cfg.Moons = &sys.Home, sys.All()
	}
	var err error
	if cfg.Teams, err = sim.ParseTeams(s.Teams); err != nil {
		return cfg, nil, err
	}
	if s.Horde == "" {
		return cfg, nil, nil
	}
	k, err := horde.Find(s.Horde)
	if err != nil {
		return cfg, nil, err
	}
	cfg.Landing = false
	k.Adjust(&cfg)
	return cfg, func(w *sim.World) ai.Sim {
		b, err := horde.Stage(w, k, 0)
		if err != nil {
			fail(err)
		}
		return b
	}, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "netbench:", err)
	os.Exit(1)
}

func main() {
	flag.Parse()
	if *tryRelays {
		relays()
		return
	}
	if *showCheck {
		fmt.Println(netmatch.Check())
		return
	}
	if *joinAt == "" && *hostAt == "" && *point == "" || *joinAt != "" && *hostAt != "" {
		fail(errors.New("say either -host or -join"))
	}
	var c *netplay.Client
	var h *netplay.Host
	var err error
	if *joinAt == "" {
		h, c, err = host()
	} else {
		c, err = join()
	}
	if err != nil {
		fail(err)
	}
	if err := play(c); err != nil {
		fmt.Println("ended:", err)
	}
	if h == nil || h.Folded() {
		h = c.Host()
	}
	if h != nil {
		h.Close()
	}
	c.Close()
	connect.Finish(2 * time.Second)
}

func host() (*netplay.Host, *netplay.Client, error) {
	s := settings{Seed: *seed, Bodies: *bodies, Landing: *landing, Horde: *hordes, Planets: *planets, Players: 1 + *guests + *computer, Teams: *teams, Starts: *starts}
	if cfg, _, err := s.config(); err != nil {
		return nil, nil, err
	} else if n := len(cfg.Teams); n > 0 && n != s.Players {
		return nil, nil, errors.New("-teams: a team for every player")
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, nil, err
	}
	cfg := config(online())
	h := netplay.NewHost(netplay.HostConfig{Check: cfg.Check, Settings: raw, Interval: *interval, Log: cfg.Log, Keep: *keep, Wait: *wait, Watchers: netplay.MaxWatchers, Delay: *delay})
	cfg.Own = h
	for i := 1; i < netplay.MaxPlayers; i++ {
		switch {
		case i <= *guests:
		case i <= *guests+*computer:
			h.SetSlot(i, netplay.SlotAI)
		default:
			h.SetSlot(i, netplay.SlotClosed)
		}
	}
	var l net.Listener
	if *point != "" {
		m, err := connect.Listen(online())
		if err != nil {
			return nil, nil, err
		}
		mine.add(m)
		for code := ""; code == ""; time.Sleep(20 * time.Millisecond) {
			if code, _ = m.Code(); code != "" {
				fmt.Println("join code", meet.Pretty(code))
				h.SetCode(code)
			}
		}
		l = m
	} else if l, err = net.Listen("tcp", *hostAt); err != nil {
		return nil, nil, err
	} else {
		fmt.Println("waiting at", l.Addr())
	}
	go h.Serve(l)
	if *guests < 0 || *guests >= netplay.MaxPlayers {
		return nil, nil, fmt.Errorf("-guests: 0 to %d", netplay.MaxPlayers-1)
	}
	cfg.Name = or(*name, "Host")
	c, err := netplay.JoinWith(h.Local(), cfg)
	if err != nil {
		return nil, nil, err
	}
	one, err := sim.ParseTeams(*share)
	if err != nil {
		return nil, nil, err
	}
	for here := false; !here || h.StartShared(one) != nil; {
		time.Sleep(20 * time.Millisecond)
		l := c.Lobby()
		here = len(l.Watchers) == *watchers
		for _, s := range l.Slots[1 : 1+*guests] {
			here = here && s.Kind == netplay.SlotPlayer
		}
	}
	return h, c, nil
}

func online() connect.Options {
	o := connect.Options{Only: connect.Way(*only), Loopback: *joinAt != "" && *point == "" || strings.HasPrefix(*point, "ws://127."), Log: func(f string, a ...any) { fmt.Printf(f+"\n", a...) }}
	if *point == "" {
		o.Point, o.Relays, o.STUN = "", nil, []string{} // everybody is in this computer's network
	} else if *point == "public" {
		o.Meet("")
	} else {
		o.Meet(*point)
	}
	if *stun != "" {
		o.STUN = strings.Split(*stun, ",")
	}
	return o
}

// own are the certificates of the hosts that this copy has been.
type own struct {
	sync.Mutex
	prints []string
}

var mine own

func (o *own) add(l *connect.Listener) {
	o.Lock()
	defer o.Unlock()
	o.prints = append(o.prints, l.Print())
}

// away is until when -off keeps this copy from finding anybody.
var away atomic.Int64

// config is this player, who can come back.
func config(o connect.Options) netplay.JoinConfig {
	reach := connect.Reach(o)
	c := netplay.JoinConfig{Name: or(*name, "Guest"), Check: netmatch.Check(), Interval: *interval, Keep: *keep, Wait: *wait, Watch: *watch,
		Log: func(f string, a ...any) { fmt.Printf(f+"\n", a...) },
		Reach: func(ctx context.Context, lead bool, send func([]byte), recv <-chan []byte) (net.Conn, error) {
			c, err := reach(ctx, lead, send, recv)
			if err == nil && (*lag > 0 || *jitter > 0) {
				c = worse(c, *lag, *jitter)
			}
			return c, err
		},
		Dial: func(ctx context.Context, code string) (net.Conn, error) {
			if time.Now().UnixNano() < away.Load() {
				return nil, errors.New("this copy is off")
			}
			o := online()
			mine.Lock()
			o.Not = slices.Clone(mine.prints)
			mine.Unlock()
			var conn net.Conn
			if *point != "" {
				c, err := connect.Dial(ctx, o, or(code, *joinAt))
				if err != nil {
					return nil, err
				}
				conn = c
			} else if *joinAt == "" {
				return nil, errors.New("this is the host")
			} else if c, err := net.Dial("tcp", *joinAt); err != nil {
				return nil, err
			} else {
				conn = c
			}
			if *lag > 0 || *jitter > 0 {
				conn = worse(conn, *lag, *jitter)
			}
			return conn, nil
		}}
	if *keyFile != "" {
		if b, err := os.ReadFile(*keyFile); err == nil && len(b) == ed25519.SeedSize {
			c.Key = ed25519.NewKeyFromSeed(b)
			if b, err := os.ReadFile(*keyFile + ".with"); err == nil {
				json.Unmarshal(b, &c.With)
			}
		} else {
			_, c.Key, _ = ed25519.GenerateKey(nil)
			if err := os.WriteFile(*keyFile, c.Key.Seed(), 0o600); err != nil {
				fail(err)
			}
		}
	}
	return c
}

// comeBack is join for -rejoin.
func comeBack() (*netplay.Client, error) {
	cfg := config(online())
	for try := 0; ; try++ {
		conn, err := cfg.Dial(context.Background(), "")
		if err == nil {
			var c *netplay.Client
			var final bool
			if c, final, err = netplay.Rejoin(conn, cfg); err == nil || final {
				return c, err
			}
		}
		if try >= 20 {
			return nil, err
		}
		fmt.Println("not back yet:", err)
		time.Sleep(500 * time.Millisecond)
	}
}

func join() (*netplay.Client, error) {
	if *rejoin {
		return comeBack()
	}
	var conn net.Conn
	var err error
	if *point != "" {
		began := time.Now()
		var c *connect.Conn
		if c, err = connect.Dial(context.Background(), online(), *joinAt); err == nil {
			fmt.Printf("connected, %s, after %v\n", c.Way, time.Since(began).Round(time.Millisecond))
			conn = c
		}
	}
	for range 100 { // the host may still be starting
		if *point != "" {
			break
		}
		if conn, err = net.Dial("tcp", *joinAt); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return nil, err
	}
	if *lag > 0 || *jitter > 0 {
		conn = worse(conn, *lag, *jitter)
	}
	first = conn
	c, err := netplay.JoinWith(conn, config(online()))
	if err != nil {
		return nil, err
	}
	c.Ready(true)
	return c, nil
}

func or(s, other string) string {
	if s == "" {
		return other
	}
	return s
}

// first is the connection to the first host, for -cut.
var first net.Conn

// play is the match on this computer.
func play(c *netplay.Client) error {
	var begin netplay.Start
	for ok := false; !ok; {
		if begin, ok = c.Started(); !ok {
			if err := c.Err(); err != nil {
				return err
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if *keyFile != "" { // for -rejoin
		b, _ := json.Marshal(c.With())
		if err := os.WriteFile(*keyFile+".with", b, 0o600); err != nil {
			return err
		}
	}
	var s settings
	if err := json.Unmarshal(begin.Settings, &s); err != nil {
		return err
	}
	cfg, stage, err := s.config()
	if err != nil {
		return err
	}
	g := netmatch.New(c, begin, cfg, stage)
	fmt.Printf("player %d of %d\n", g.You, len(begin.Players))
	me := ai.New(max(g.You, 1), g.Terrain[0])
	landed := false // and me knows where everybody has
	rng := rand.New(rand.NewPCG(uint64(g.You), 3))
	w := g.World
	c.Loaded() // whoever comes back
	var served *netplay.Host
	behind, since := false, time.Now()
	said := false
	last := time.Now()
	from, busy, given := time.Now(), time.Duration(0), 0
	flying := cfg.Landing
	for w.Tick() < *ticks {
		if flying && !w.Snapshot().Landing.On {
			flying = false
			fmt.Printf("tick %d: everybody has landed, on planets %v\n", w.Tick(), w.StartBodies())
		}
		for _, l := range c.News() {
			fmt.Printf("tick %d: %s %s\n", w.Tick(), l.Name, l.Why)
		}
		if n, ok := c.Successor(); ok {
			fmt.Printf("tick %d: %s is the host now, after %v\n", w.Tick(), n.Name, time.Since(last).Round(time.Millisecond))
		}
		if h := c.Host(); h != nil && h != served && *point != "" { // others can find it by the same code
			served = h
			o := online()
			o.Code = c.Lobby().Code
			if l, err := connect.Listen(o); err != nil {
				fmt.Println("nobody can find this copy:", err)
			} else {
				mine.add(l)
				go h.Serve(l)
			}
		}
		if c.Rewound() {
			fmt.Printf("tick %d: from the start again\n", w.Tick())
			c.Rewind()
			g = netmatch.New(c, begin, cfg, stage)
			w = g.World
			c.Loaded()
		}
		if _, of, b := c.Behind(); b != behind {
			if behind = b; b {
				since = time.Now()
				fmt.Printf("tick %d: back, and behind\n", w.Tick())
			} else {
				fmt.Printf("tick %d: caught up with %d after %v\n", w.Tick(), of, time.Since(since).Round(time.Millisecond))
			}
		}
		if w.Tick() == *cut && *cut > 0 && first != nil {
			away.Store(time.Now().Add(*off).UnixNano())
			first.Close()
			first = nil
		}
		if g.Ready() == 0 {
			if err := c.Err(); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
			continue
		}
		t := time.Now()
		last = t
		var cmds []protocol.Command
		if w.Tick()%ai.ThinkEvery == uint64(g.You) && !*brainless && !behind && g.You != 0 {
			cmds = orders(me, &landed, g, rng, s.Horde != "")
			given += len(cmds)
		}
		if w.Tick() == *corrupt && *corrupt > 0 {
			w.Units[0].Health /= 2
		}
		g.Step(cmds)
		busy += time.Since(t)
		if *slow > 0 {
			time.Sleep(*slow)
		}
		if w.Tick()%*every == 0 {
			fmt.Printf("tick %6d  units %4d  state %016x\n", w.Tick(), len(w.Units), w.Hash())
		}
		if w.Tick() == *leave {
			os.Exit(0)
		}
		if w.Tick() == *quit {
			return nil
		}
		if over, winner, at := w.GameOver(); over && !said {
			said = true
			fmt.Printf("over at tick %d, player %d wins  state %016x\n", at, winner, w.Hash())
			*ticks = at + 200 // the others get there too
		}
	}
	fmt.Fprintf(os.Stderr, "%d ticks in %v, %.2f ms each, %d orders given\n", w.Tick(), time.Since(from).Round(time.Millisecond),
		busy.Seconds()*1000/float64(w.Tick()), given)
	time.Sleep(300 * time.Millisecond) // for the last hash to get through
	return nil
}

// orders is what this copy's player does now.
func orders(me *ai.Player, landed *bool, g *netmatch.Game, rng *rand.Rand, horde bool) []protocol.Command {
	snap := g.SnapshotFor(g.You)
	if snap.Landing.On {
		return me.Land(snap.Landing)
	}
	if !horde {
		if !*landed {
			*landed = true
			me.Landed(g.World.StartPositions(), g.World.StartBodies(), g.Terrain)
		}
		return me.Think(snap)
	}
	// The whole army at once, as a player with everything selected would.
	c := protocol.Command{Kind: protocol.CmdAttackMove, Body: 1}
	var there protocol.UnitState
	for _, u := range snap.Units {
		switch {
		case u.Owner == g.You:
			c.Units = append(c.Units, u.ID)
		case there.ID == 0 || rng.IntN(50) == 0:
			there = u
		}
	}
	if there.ID == 0 || rng.IntN(4) != 0 {
		return nil
	}
	c.Pos = there.Pos
	return []protocol.Command{c}
}
