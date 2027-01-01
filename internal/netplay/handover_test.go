package netplay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func init() { // nobody wants to wait as long as in a match
	idleTimeout = 3 * time.Second
	pace.beat, pace.alive, pace.quiet = 100*time.Millisecond, 700*time.Millisecond, 1200*time.Millisecond
	pace.gather, pace.patience, pace.giveUp, pace.again, pace.search, pace.alone = 1500*time.Millisecond, 4*time.Second, 6*time.Second, 500*time.Millisecond, 200*time.Millisecond, 3*time.Second
}

// party is a match of several computers, whose cables can be pulled.
type party struct {
	t     *testing.T
	addr  string
	pcs   []*pc
	apart func(a, b string) bool // two guests who can't connect

	keep, wait time.Duration // HostConfig's
	delay      int           // the same
	seats      int           // for watchers, 0 = only for those who are there from the start
	ais        int           // computer players
	mu         sync.Mutex
	split      atomic.Bool    // the internet between the two homes is broken (home)
	open       map[*pc]string // who can be found by the code, and where
}

// pc is a player's computer.
type pc struct {
	name string
	host *Host
	c    *Client
	off  atomic.Bool // its cable is pulled: what is sent waits
	dead atomic.Bool // it has crashed
	stop atomic.Bool // no more orders from it

	watches bool
	rewinds int // times that it played the match from the start again

	mu   sync.Mutex
	hash []uint64 // the state after each tick
	seen []protocol.Command
	sent int
	done chan struct{}
}

// cable carries conn's bytes with lag, and holds them while one of the
// computers is off.
func (p *party) cable(conn net.Conn, lag time.Duration, ends ...*pc) net.Conn {
	near, far := net.Pipe()
	carry := func(to, from net.Conn) {
		type part struct {
			b   []byte
			due time.Time
		}
		line := make(chan part, 1<<14)
		go func() {
			defer close(line)
			for {
				b := make([]byte, 32<<10)
				n, err := from.Read(b)
				if n > 0 {
					line <- part{b[:n], time.Now().Add(lag + rand.N(lag/2+1))}
				}
				if err != nil {
					return
				}
			}
		}()
		held := func() bool {
			return slices.ContainsFunc(ends, func(e *pc) bool { return e.off.Load() || e.dead.Load() }) || p.split.Load() && len(ends) == 2 && home(ends[0]) != home(ends[1])
		}
		for l := range line {
			time.Sleep(time.Until(l.due))
			for held() {
				time.Sleep(time.Millisecond)
			}
			if _, err := to.Write(l.b); err != nil {
				break
			}
		}
		for held() { // hanging up doesn't get through either
			time.Sleep(time.Millisecond)
		}
		to.Close()
		from.Close()
	}
	go carry(far, conn)
	go carry(conn, far)
	return near
}

// reach is a Reach by TCP on this computer.
func (p *party) reach(me *pc) Reach {
	return func(ctx context.Context, lead bool, send func([]byte), recv <-chan []byte) (net.Conn, error) {
		if lead {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				return nil, err
			}
			defer l.Close()
			defer context.AfterFunc(ctx, func() { l.Close() })()
			send([]byte(me.name + " " + l.Addr().String()))
			c, err := l.Accept()
			if err != nil {
				return nil, err
			}
			var who [20]byte
			if _, err := io.ReadFull(c, who[:]); err != nil {
				return nil, err
			}
			return p.cable(c, time.Millisecond, me, p.named(strings.TrimSpace(string(who[:])))), nil
		}
		select {
		case b := <-recv:
			other, addr, _ := strings.Cut(string(b), " ")
			if p.apart != nil && p.apart(me.name, other) {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			c, err := net.Dial("tcp", addr)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(c, "%20s", me.name)
			return p.cable(c, time.Millisecond, me, p.named(other)), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (p *party) named(n string) *pc {
	return p.pcs[slices.IndexFunc(p.pcs, func(c *pc) bool { return c.name == n })]
}

var guestNames = []string{"Host", "Ann", "Bo", "Cem", "Dora", "Eli", "Fay", "Gus",
	"Hal", "Ida", "Jon", "Kim", "Lea", "Max", "Nia", "Oto", "Pia", "Quin", "Rosa", "Sam", "Tea", "Uwe", "Vera", "Will", "Xan", "Yara", "Zoe", "Abe", "Bea", "Cara", "Dan", "Eve"}

// openParty is a lobby with n players, all of them ready.
func openParty(t *testing.T, n int, apart func(a, b string) bool) *party {
	t.Helper()
	p := &party{t: t, apart: apart}
	p.gather(n, 0)
	return p
}

// gather opens the lobby. The last watch of the n are watchers.
func (p *party) gather(n, watch int) {
	t, apart := p.t, p.apart
	t.Helper()
	p.open = map[*pc]string{}
	for _, name := range guestNames[:n] {
		p.pcs = append(p.pcs, &pc{name: name, done: make(chan struct{})})
	}
	h := NewHost(HostConfig{Check: testCheck, Settings: json.RawMessage(`{"at":0}`), Interval: 2 * time.Millisecond, Log: p.log, Keep: p.keep, Wait: p.wait, Watchers: max(watch, p.seats), Delay: p.delay})
	for i := range p.ais {
		h.SetSlot(MaxPlayers-1-i, SlotAI)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go h.Serve(l)
	h.SetCode("CODE")
	p.addr, p.pcs[0].host = l.Addr().String(), h
	p.open[p.pcs[0]] = p.addr
	for i, me := range p.pcs {
		conn := h.Local()
		if i > 0 {
			c, err := net.Dial("tcp", p.addr)
			if err != nil {
				t.Fatal(err)
			}
			conn = p.cable(c, time.Millisecond, me, p.pcs[0])
		}
		cfg := p.config(me)
		if i == 0 {
			cfg.Own = h
		}
		me.c, err = JoinWith(conn, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if me.watches = i >= n-watch; me.watches {
			me.c.Take(MaxPlayers)
			eventually(t, me.name+" watches", func() bool { l := me.c.Lobby(); _, w := l.Me(); return w })
		}
		me.c.Ready(true)
	}
	t.Cleanup(func() {
		for _, me := range p.pcs {
			me.off.Store(false)
			go me.close()
		}
	})
	n -= watch
	eventually(t, "every guest connected with every other", func() bool {
		_, without := h.Heir()
		h.mu.Lock()
		defer h.mu.Unlock()
		if apart != nil { // they never are
			return len(h.next.Order) == n-1 && p.linked(h)
		}
		return len(without) == 0 && len(h.next.Order) == n-1 && p.linked(h)
	})
}

func (p *party) config(me *pc) JoinConfig {
	cfg := JoinConfig{Name: me.name, Check: testCheck, Reach: p.reach(me), Interval: 2 * time.Millisecond, Log: func(f string, a ...any) { p.log(me.name+": "+f, a...) }, Keep: p.keep, Wait: p.wait,
		Moved: func(s json.RawMessage, from int) json.RawMessage {
			return json.RawMessage(fmt.Sprintf(`{"at":%d}`, from))
		}}
	if p.keep > 0 {
		cfg.Dial = p.dial(me)
	}
	return cfg
}

// linked reports whether everybody is connected who can be: with more than meshMost guests
// only the first ones are with all the others.
func (p *party) linked(h *Host) bool {
	guests := 0
	for i, a := range h.slots {
		if a.who == nil || a.who.local {
			continue
		}
		if guests++; guests > meshMost {
			break
		}
		for _, b := range h.slots[i+1:] {
			if a.who != nil && b.who != nil && !a.who.local && !b.who.local && !h.linked(a.who, b.who) && (p.apart == nil || !p.apart(a.who.name, b.who.name)) {
				return false
			}
		}
	}
	return true
}

var logs sync.Map // tests that are over

func (p *party) log(f string, a ...any) {
	if _, over := logs.Load(p.t.Name()); !over && testing.Verbose() {
		fmt.Printf("%s: %s\n", p.t.Name(), fmt.Sprintf(f, a...))
	}
}

// close leaves as the game does.
func (me *pc) close() {
	if h := me.hosts(); h != nil {
		h.Close()
	}
	me.c.Close()
}

// hosts is the host's side, if this computer has it.
func (me *pc) hosts() *Host {
	if h := me.c.Host(); h != nil {
		return h
	}
	return me.host
}

// start begins the match and plays it on every computer, with orders from
// everybody all the time, until it ends for them.
func (p *party) start() {
	p.t.Helper()
	eventually(p.t, "the start", func() bool { return p.pcs[0].host.Start() == nil })
	for i, me := range p.pcs {
		go me.play(uint64(i))
	}
}

func (me *pc) play(seed uint64) {
	defer close(me.done)
	me.plays(seed)
}

func (me *pc) plays(seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 1))
	for {
		if _, ok := me.c.Started(); ok {
			break
		}
		if me.c.Err() != nil {
			return
		}
		time.Sleep(time.Millisecond)
	}
	me.c.Loaded()
	s := &toy{}
	for !me.dead.Load() {
		if me.c.Rewound() {
			s = &toy{}
			me.mu.Lock()
			me.hash, me.rewinds = nil, me.rewinds+1
			me.mu.Unlock()
			me.c.Rewind()
			me.c.Loaded()
		}
		cmds, ok := me.c.Turn()
		if ok {
			s.step(cmds)
			me.mu.Lock()
			me.hash, me.seen = append(me.hash, s.hash), s.seen
			me.mu.Unlock()
			me.c.Stepped(func() uint64 { return s.hash })
		} else if me.c.Err() != nil {
			return
		} else {
			time.Sleep(200 * time.Microsecond)
		}
		if rng.IntN(4) == 0 && !me.stop.Load() && !me.watches { // also while there is no host
			me.mu.Lock()
			me.sent++
			me.c.Send([]protocol.Command{{Kind: protocol.CmdMove, Count: 1 + me.sent%900, Units: []protocol.EntityID{1}}})
			me.mu.Unlock()
		}
	}
}

func (me *pc) tick() int {
	me.mu.Lock()
	defer me.mu.Unlock()
	return len(me.hash)
}

// run waits until those have played n more ticks.
func (p *party) run(n int, who ...*pc) {
	p.t.Helper()
	for _, me := range who {
		to := me.tick() + n
		for end := time.Now().Add(12 * time.Second); me.tick() < to; time.Sleep(time.Millisecond) {
			if err := me.c.Err(); err != nil {
				p.t.Fatalf("%s is out: %v", me.name, err)
			}
			if time.Now().After(end) {
				tr, _ := me.c.Trouble()
				p.t.Fatalf("%s doesn't get on at tick %d: %+v %+v", me.name, me.tick(), me.c.Status(), tr)
			}
		}
	}
}

// check compares every state of those who are still in the match, and that
// every order of theirs was played once, in order.
func (p *party) check(who ...*pc) {
	p.t.Helper()
	for _, me := range who {
		me.stop.Store(true)
	}
	p.run(150, who...) // so that all orders arrive
	for _, me := range who {
		me.mu.Lock()
		defer me.mu.Unlock()
	}
	a := who[0]
	start, _ := a.c.Started()
	for _, b := range who[1:] {
		for i := range min(len(a.hash), len(b.hash)) {
			if a.hash[i] != b.hash[i] {
				p.t.Fatalf("%s and %s differ from tick %d on", a.name, b.name, i+1)
			}
		}
	}
	for _, me := range who {
		b, _ := me.c.Started()
		n := 0
		for _, c := range a.seen {
			if c.Player == b.You && c.Kind == protocol.CmdMove {
				if n++; c.Count != 1+n%900 {
					p.t.Fatalf("%s's order %d was played as number %d", me.name, c.Count, 1+n%900)
				}
			}
		}
		if n != me.sent {
			p.t.Fatalf("%d of %s's %d orders were played", n, me.name, me.sent)
		}
	}
	for _, pl := range start.Players {
		in := slices.ContainsFunc(who, func(me *pc) bool { return me.name == pl.Name })
		gave := slices.ContainsFunc(a.seen, func(c protocol.Command) bool { return c.Player == pl.ID && c.Kind == protocol.CmdSurrender })
		if in == gave && !pl.AI {
			p.t.Fatalf("%s is in the match: %v, and gave up: %v", pl.Name, in, gave)
		}
	}
}

// out waits until the match is over for me, and says what they are told.
func (p *party) out(me *pc) string {
	p.t.Helper()
	eventually(p.t, me.name+" is told that it is over", func() bool { return me.c.Err() != nil })
	return me.c.Err().Error()
}

func hears(t *testing.T, me *pc, name, why string) {
	t.Helper()
	for _, l := range me.c.News() {
		if l.Name == name {
			if l.Why != why {
				t.Errorf("%s hears that %s %s, want %s", me.name, name, l.Why, why)
			}
			return
		}
	}
	t.Errorf("%s doesn't hear about %s", me.name, name)
}

// The host leaves, then the next one, until one player is left.
func TestHostsLeaveOneByOne(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 4, 8} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			p := openParty(t, n, nil)
			p.start()
			for i := range n - 1 {
				p.run(300, p.pcs[i:]...)
				began := time.Now()
				p.pcs[i].close()
				next := p.pcs[i+1]
				p.run(20, p.pcs[i+1:]...)
				if next.c.Host() == nil {
					t.Fatalf("%s isn't the host", next.name)
				}
				t.Logf("%s took over from %s, and all have played on after %v", next.name, p.pcs[i].name, time.Since(began).Round(time.Millisecond))
				for _, me := range p.pcs[i+1:] {
					hears(t, me, p.pcs[i].name, "left")
					if s, ok := me.c.Successor(); !ok || s.Name != next.name || s.You != (me == next) {
						t.Errorf("%s hears of the new host %+v", me.name, s)
					}
				}
			}
			p.check(p.pcs[n-1])
		})
	}
}

// Of more than nine people the last ones aren't all connected with each other. Any of the
// first ones can still take the host's place, one after the other, and everybody plays on.
func TestHostsOfManyLeave(t *testing.T) {
	t.Parallel()
	const n = 13
	p := openParty(t, n, nil)
	links := 0
	for _, me := range p.pcs {
		me.c.mu.Lock()
		links += len(me.c.links)
		me.c.mu.Unlock()
	}
	if most := meshMost*(meshMost-1) + 2*meshMost*(n-1-meshMost); links > most {
		t.Errorf("%d ends of connections between the guests, want %d at most", links, most)
	}
	p.start()
	for i := range 3 {
		p.run(150, p.pcs[i:]...)
		p.pcs[i].close()
		p.run(20, p.pcs[i+1:]...)
		if p.pcs[i+1].c.Host() == nil {
			t.Fatalf("%s isn't the host", p.pcs[i+1].name)
		}
	}
	p.check(p.pcs[3:]...)
}

// The states of all who stay are compared too, not only the last one's.
func TestHostLeaves(t *testing.T) {
	t.Parallel()
	p := openParty(t, 5, nil)
	p.start()
	p.run(200, p.pcs...)
	p.pcs[0].close()
	p.run(400, p.pcs[1:]...)
	p.pcs[1].close()
	p.run(400, p.pcs[2:]...)
	p.check(p.pcs[2:]...)
}

// The host's computer crashes: nobody hears anything from it any more.
func TestHostCrashes(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 3, 8, 12} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			p := openParty(t, n, nil)
			p.start()
			p.run(300, p.pcs...)
			p.pcs[0].dead.Store(true)
			began := time.Now()
			if n > 2 {
				eventually(t, "somebody sees it coming", func() bool {
					tr, ok := p.pcs[2].c.Trouble()
					return ok && !tr.Gone && tr.Host == "Host" && tr.Next == "Ann" && !tr.You && tr.In < pace.quiet
				})
			}
			p.run(65, p.pcs[1:]...) // more than what was still on its way
			t.Logf("on after %v", time.Since(began).Round(time.Millisecond))
			hears(t, p.pcs[1], "Host", whyCut)
			p.check(p.pcs[1:]...)
		})
	}
}

// Two crash at the same time, one of them the heir.
func TestHeirCrashesToo(t *testing.T) {
	t.Parallel()
	p := openParty(t, 5, nil)
	p.start()
	p.run(300, p.pcs...)
	p.pcs[0].dead.Store(true)
	p.pcs[1].dead.Store(true)
	p.run(65, p.pcs[2:]...)
	hears(t, p.pcs[2], "Ann", "couldn't be reached by the new host")
	p.check(p.pcs[2:]...)
}

// The host's connection is away for a moment: nothing happens but a wait.
func TestHostAwayForAMoment(t *testing.T) {
	t.Parallel()
	p := openParty(t, 3, nil)
	p.start()
	p.run(200, p.pcs...)
	p.pcs[0].off.Store(true)
	time.Sleep(pace.quiet / 2)
	p.pcs[0].off.Store(false)
	p.run(300, p.pcs...)
	if p.pcs[1].c.Host() != nil {
		t.Fatal("somebody took the host's place")
	}
	p.check(p.pcs...)
}

// It is away for longer: the others go on, and the old host is told so
// instead of winning a match against nobody.
func TestHostAwayForLong(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	p.start()
	p.run(200, p.pcs...)
	p.pcs[0].off.Store(true)
	p.run(100, p.pcs[1:]...)
	p.pcs[0].off.Store(false)
	if s := p.out(p.pcs[0]); !strings.Contains(s, "play on without you") {
		t.Errorf("the old host is told %q", s)
	}
	p.run(100, p.pcs[1:]...)
	p.check(p.pcs[1:]...)
}

// A guest loses its connection. It doesn't take the match over, and the
// others play on with their host.
func TestGuestAway(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	p.start()
	p.run(200, p.pcs...)
	p.pcs[1].off.Store(true) // the first heir
	if s := p.out(p.pcs[1]); !strings.Contains(s, "connection") {
		t.Errorf("Ann is told %q", s)
	}
	rest := []*pc{p.pcs[0], p.pcs[2], p.pcs[3]}
	p.run(200, rest...)
	if p.pcs[2].c.Host() != nil || p.pcs[3].c.Host() != nil {
		t.Fatal("a new host, though the old one is there")
	}
	p.check(rest...)
}

// Only the way between one guest and the host breaks.
func TestOneWayBreaks(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	p.start()
	p.run(200, p.pcs...)
	ann := p.pcs[1].c
	ann.mu.Lock()
	ann.line.conn.Close()
	ann.mu.Unlock()
	if s := p.out(p.pcs[1]); s != errLostHost.Error() {
		t.Errorf("Ann is told %q", s)
	}
	rest := []*pc{p.pcs[0], p.pcs[2], p.pcs[3]}
	p.run(200, rest...)
	p.check(rest...)
}

// Guests whose networks don't let them connect. The one with the most
// connections takes over, and whoever has none with them is told.
func TestGuestsApart(t *testing.T) {
	t.Parallel()
	apart := func(a, b string) bool { return a != "Bo" && b != "Bo" && (a == "Ann" || b == "Ann") } // Ann has only Bo
	p := openParty(t, 5, apart)
	if name, without := p.pcs[0].host.Heir(); name != "Bo" || without != nil {
		t.Fatalf("the heir is %s, without %v", name, without)
	}
	p.start()
	p.run(200, p.pcs...)
	p.pcs[0].close()
	p.run(200, p.pcs[1:]...) // through Bo they are all together
	if p.pcs[2].c.Host() == nil {
		t.Fatal("Bo isn't the host")
	}
	eventually(t, "Bo knows whom he would leave behind", func() bool {
		name, without := p.pcs[2].c.Host().Heir()
		return name == "Cem" && slices.Equal(without, []string{"Ann"})
	})
	p.pcs[2].close()
	if s := p.out(p.pcs[1]); !strings.Contains(s, "doesn't reach") {
		t.Errorf("Ann is told %q", s)
	}
	p.run(100, p.pcs[3:]...)
	hears(t, p.pcs[3], "Ann", "couldn't be reached by the new host")
	p.check(p.pcs[3:]...)
}

// A pause stays when the host leaves, unless it was the host's.
func TestPauseStays(t *testing.T) {
	t.Parallel()
	p := openParty(t, 3, nil)
	p.start()
	p.run(100, p.pcs...)
	p.pcs[2].c.Pause(true)
	eventually(t, "the pause", func() bool { return p.pcs[1].c.Status().Paused == "Bo" })
	p.pcs[0].close()
	eventually(t, "a new host", func() bool { return p.pcs[1].c.Host() != nil && p.pcs[2].c.Status().Paused == "Bo" })
	at := p.pcs[1].c.Host().Tick()
	time.Sleep(50 * time.Millisecond)
	if p.pcs[1].c.Host().Tick() != at {
		t.Fatal("the clock runs while paused")
	}
	p.pcs[1].c.Pause(false)
	p.run(100, p.pcs[1:]...)
	p.pcs[1].c.Pause(true)
	eventually(t, "the pause", func() bool { return p.pcs[2].c.Status().Paused == "Ann" })
	p.pcs[1].close()
	p.run(100, p.pcs[2])
	p.check(p.pcs[2])
}

// While the match loads some may know that it has begun and others not.
func TestHostCrashesAtTheStart(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	p.pcs[2].off.Store(true) // Bo and Cem don't hear of the start
	p.pcs[3].off.Store(true)
	eventually(t, "the start", func() bool { return p.pcs[0].host.Start() == nil })
	eventually(t, "Ann hears", func() bool { _, ok := p.pcs[1].c.Started(); return ok })
	p.pcs[0].dead.Store(true)
	time.Sleep(20 * time.Millisecond)
	p.pcs[2].off.Store(false)
	p.pcs[3].off.Store(false)
	for i, me := range p.pcs[1:] {
		go me.play(uint64(i))
	}
	p.run(100, p.pcs[1:]...)
	p.check(p.pcs[1:]...)
}

// In the lobby the next player gets the host's place and buttons.
func TestLobbyChangesHands(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	h := p.pcs[0].host
	h.SetSlot(5, SlotAI)
	h.SetSlot(6, SlotClosed)
	eventually(t, "Bo sees the lobby", func() bool { l := p.pcs[2].c.Lobby(); return l.Slots[6].Kind == SlotClosed && l.Code == "CODE" })
	p.pcs[0].close()
	ann, bo := p.pcs[1], p.pcs[2]
	eventually(t, "Ann has the lobby", func() bool {
		l := bo.c.Lobby()
		return ann.c.Host() != nil && l.Slots[0].Name == "Ann" && l.Slots[1].Kind == SlotOpen && l.Slots[2].Name == "Bo" && l.Slots[3].Name == "Cem" &&
			l.Slots[5].Kind == SlotAI && l.Slots[6].Kind == SlotClosed && l.You == 2 && l.Code == "CODE" && string(l.Settings) == `{"at":1}`
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go ann.c.Host().Serve(l)
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	late, err := Join(c, "Late", testCheck)
	if err != nil {
		t.Fatal(err)
	}
	defer late.Close()
	late.Ready(true)
	for _, me := range p.pcs[2:] {
		me.c.Ready(true)
	}
	eventually(t, "the start", func() bool { return ann.c.Host().Start() == nil })
	go play(late, 1<<40, nil, nil)
	for i, me := range p.pcs[1:] {
		go me.play(uint64(i))
	}
	p.run(200, p.pcs[1:]...)
	if s, _ := ann.c.Started(); s.You != 1 || len(s.Players) != 5 {
		t.Errorf("Ann starts %+v", s)
	}
}

// Nobody can take a match over whose host is there.
func TestNobodyTakesAMatchThatHasAHost(t *testing.T) {
	t.Parallel()
	p := openParty(t, 3, nil)
	p.start()
	p.run(100, p.pcs...)
	ann, bo := p.pcs[1].c, p.pcs[2].c
	ann.mu.Lock()
	for _, l := range ann.links {
		l.w.send(message(msgTurn, appendTurn(nil, 1, []protocol.Command{{Player: 1, Kind: protocol.CmdSurrender}})))
		l.w.send(jsonMessage(msgStart, *ann.begun))
		l.w.send(jsonMessage(msgPeer, peerState{Lost: true, Have: 1 << 60, Follow: bo.me, Heirs: heirs{Serial: 9, Order: []int{99, -1}}}))
		l.w.send(jsonMessage(msgTakeover, takeover{View: 1, Host: ann.me, Tick: 1 << 40, Begun: true}))
	}
	ann.mu.Unlock()
	p.run(300, p.pcs...)
	p.pcs[0].close() // without the connection that Ann misused, until it is made again
	p.run(50, p.pcs[1])
}

// The heir misses the last turns, and everybody else gives them to it. One is
// enough for it to go on, and the others' copies do no harm.
func TestManyHelpTheHeir(t *testing.T) {
	t.Parallel()
	p := openParty(t, 5, nil)
	p.start()
	p.run(100, p.pcs...)
	p.pcs[1].off.Store(true)
	time.Sleep(30 * time.Millisecond)
	p.pcs[0].dead.Store(true)
	time.Sleep(5 * time.Millisecond)
	p.pcs[1].off.Store(false)
	time.Sleep(20 * time.Millisecond)
	for _, i := range []int{2, 3, 4, 1} { // the others know it before the heir does
		if c := p.pcs[i].c; i == 1 {
			time.Sleep(10 * time.Millisecond)
			c.mu.Lock()
			c.lose(false)
			c.mu.Unlock()
		} else {
			c.mu.Lock()
			c.lose(false)
			c.mu.Unlock()
		}
	}
	p.run(100, p.pcs[1:]...)
	p.check(p.pcs[1:]...)
}

// Somebody who joined the second host's lobby stays when that one leaves too.
func TestLateGuestStays(t *testing.T) {
	t.Parallel()
	p := openParty(t, 4, nil)
	p.pcs[0].close()
	ann := p.pcs[1]
	eventually(t, "Ann has the lobby", func() bool {
		return ann.c.Host() != nil && p.pcs[2].c.Lobby().Slots[0].Name == "Ann" && p.pcs[3].c.Lobby().Slots[0].Name == "Ann"
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h := ann.c.Host()
	go h.Serve(l)
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	late := &pc{name: "Late", done: make(chan struct{})}
	p.pcs = append(p.pcs, late)
	late.c, err = JoinWith(p.cable(conn, time.Millisecond, late, ann), JoinConfig{Name: "Late", Check: testCheck, Reach: p.reach(late), Interval: 2 * time.Millisecond, Log: p.log})
	if err != nil {
		t.Fatal(err)
	}
	for _, me := range p.pcs[2:] {
		me.c.Ready(true)
	}
	eventually(t, "the guests' connections", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return len(h.next.Order) == 3 && p.linked(h)
	})
	eventually(t, "the start", func() bool { return h.Start() == nil })
	for i, me := range p.pcs[1:] {
		go me.play(uint64(i))
	}
	p.run(100, p.pcs[1:]...)
	ann.close()
	p.run(100, p.pcs[2:]...)
	p.check(p.pcs[2:]...)
}

// lies makes all that c's guests hear from it s, over and over.
func lies(t *testing.T, c *Client, s peerState) {
	c.mu.Lock()
	var to []*writer
	for _, l := range c.links {
		to = append(to, l.w)
	}
	clear(c.links) // no true word
	c.cfg.Reach = nil
	c.mu.Unlock()
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
				for _, w := range to {
					w.send(jsonMessage(msgPeer, s))
				}
			}
		}
	}()
}

// One guest who says what isn't so doesn't end the match for the others.
func TestLiars(t *testing.T) {
	t.Parallel()
	for name, s := range map[string]peerState{
		"the host is there": {},
		"we have gone on":   {View: 1},
		"we are far on":     {View: 50, Lost: true, Heirs: heirs{Serial: 99, Order: []int{5}}},
		"turns from later":  {Lost: true, Have: 1 << 60, Heirs: heirs{Serial: 99, Order: []int{77, -1, 5}}},
		"played far ahead":  {Lost: true, Bye: true, Begun: true, Have: 1, At: 1 << 60, Follow: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := openParty(t, 5, nil)
			p.start()
			p.run(100, p.pcs...)
			lies(t, p.pcs[4].c, s)
			time.Sleep(50 * time.Millisecond)
			p.pcs[0].close()
			p.run(200, p.pcs[1:4]...)
			p.check(p.pcs[1:4]...)
		})
	}
}

// Turns that another guest makes up while there is no host don't fill the memory.
func TestGuestFloods(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	c := &Client{cfg: JoinConfig{Log: t.Logf}, next: 1, lost: &loss{at: time.Now()}, ended: make(chan struct{}), me: 2, host: 1,
		begun: &Start{You: 1, Players: []Player{{ID: 1, Member: 2}, {ID: 2, Slot: 1, Member: 3}, {ID: 3, Slot: 2, Member: 1}}},
		links: map[int]*link{}, out: map[int]bool{}, over: map[int]bool{}, names: map[int]string{}}
	l := &link{member: 3, conn: b, w: newWriter(b), heard: time.Now()}
	c.links[3] = l
	for n := uint64(1); c.fromPeer(l, msgTurn, appendTurn(nil, n, nil)) == nil; n++ {
		if n > 2*maxWaiting {
			t.Fatal("no end")
		}
	}
}

// Whoever has just become the host and leaves takes the host's side along.
func TestLeavingRightAfter(t *testing.T) {
	t.Parallel()
	p := openParty(t, 3, nil)
	p.start()
	p.run(100, p.pcs...)
	p.pcs[0].close()
	ann := p.pcs[1].c
	eventually(t, "Ann is the host", func() bool { return ann.Host() != nil })
	ann.Close() // the game hasn't seen it yet
	select {
	case <-ann.Host().done:
	case <-time.After(time.Second):
		t.Fatal("a host that nobody closes")
	}
	p.run(100, p.pcs[2])
	p.check(p.pcs[2])
}
