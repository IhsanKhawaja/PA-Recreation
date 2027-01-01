package netplay

import (
	"bufio"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

const (
	// DefaultInterval is how long a turn takes: one tick of the simulation.
	DefaultInterval = 50 * time.Millisecond

	// turnWeight is how many orders (weight) of one player fit in a turn. What
	// is over goes with the next ones.
	turnWeight = 10_000
	// maxBacklog is how many may wait. Nobody can give so many by playing.
	maxBacklog = 200_000

	// The clock slows down once the slowest computer is easyLead ticks behind
	// it, and stands still at maxLead, so nobody is left behind. The way there
	// and back takes a few of these ticks on any connection.
	easyLead = 25
	maxLead  = 60

	waitingShown = time.Second      // how long the clock stands still before everybody is told why
	stuckTimeout = 60 * time.Second // and before the one who holds it up is out
	loadTimeout  = 3 * time.Minute  // the same while the match is being made

	// HashEvery is how many ticks lie between two comparisons of the state.
	HashEvery = 100
	keptHash  = 64 // comparisons that may wait for the host's own hash

	atEvery = 5 // a computer reports where it is every so many ticks

	maxGreeting = 16 // connections that haven't said hello yet
)

// HostConfig is what a Host needs to know.
type HostConfig struct {
	// Check is the same for two copies of the game that play the same match
	// from the same orders. A player whose Check differs can't join.
	Check    string
	Settings json.RawMessage // of the match; the application's own
	Interval time.Duration   // of a turn; 0 = DefaultInterval

	// Keep is how long the place of a player is kept whose connection broke, and
	// Wait how long the match waits for them (KeepPlace, WaitFor). Without Keep their army is lost at once.
	Keep, Wait time.Duration
	Watchers   int // how many may watch, up to MaxWatchers
	Delay      int // and how many turns behind the match they are (watch.go)
	Log        func(format string, args ...any)
}

type phase uint8

const (
	inLobby phase = iota
	inMatch
	isOver // closed
)

// Host is a match on the computer of the player who made it: first the lobby,
// then the clock. The host's own player connects to it like the others (Local).
// All methods can be called from any goroutine.
type Host struct {
	cfg  HostConfig
	mu   sync.Mutex
	done chan struct{} // closed by Close

	phase    phase
	settings json.RawMessage
	slots    [MaxPlayers]slot
	greeting []net.Conn // who hasn't said yet who they are, the oldest first
	listen   []net.Listener

	tick    uint64 // of the last turn sent
	started time.Time
	held    time.Time          // since when the clock stands still; zero = it runs
	paused  string             // who paused
	told    Status             // what the players know
	gone    []protocol.Command // surrenders of those who left
	hashes  map[uint64]uint64  // the host's own state, by tick
	beat    time.Time          // the last ping
	other   string             // who last tried to join with another version
	code    string             // SetCode
	view    int                // how many hosts there were before this one

	members int   // numbers given out
	next    heirs // who takes the host's place, as the guests know it

	// Coming back (back.go).
	start   *Start
	past    history
	watch   []*peer
	away    []*absent
	over    map[int]bool          // the members who can't come back
	spent   map[int]time.Duration // that the match has waited for whom
	looked  time.Time             // when it was last seen who is absent
	looking time.Time             // when this computer's player last found no other host
	beaten  uint16                // players whose armies are gone
	ends    uint16                // and with whom the match would be decided
	later   []lateNews            // for the watchers
	key     ed25519.PrivateKey    // this computer's player's
	folded  bool
	vain    bool // it is one only because its player found none (Client.standIn), and nobody has come

	cut   []cutting // guests whose connection broke lately
	alone bool      // all of them at once: it is this computer that has lost the others
}

// cutting is a guest whose connection broke.
type cutting struct {
	name string
	at   time.Time
}

// otherVersion is what somebody with another version of the game is told. The
// host words it, so that older copies say who has to update as well.
func otherVersion(theirs int) string {
	switch {
	case theirs < Version:
		return "Your game is older than the host's. Get the newest version to play together."
	case theirs > Version:
		return "The host's game is older than yours. They need the newest version to play together."
	}
	return "The host has a different version of the game. You both need the newest one."
}

// oldRefusal is what hosts up to version 24 told everybody with another version.
const oldRefusal = "The host has a different version of the game."

// OtherVersion is the name of who last tried to join with another version of
// the game, or "". It is for the host to tell them.
func (h *Host) OtherVersion() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.other
}

// slot is a place in the match. who is set for a SlotPlayer.
type slot struct {
	kind SlotKind
	who  *peer
}

// peer is somebody's connection.
type peer struct {
	w      *writer
	name   string
	local  bool
	ready  bool
	ping   int
	player protocol.PlayerID

	loaded  bool
	at      uint64    // the tick it has got to
	moved   time.Time // when that last grew
	orders  []protocol.Command
	backlog int
	hashes  map[uint64]uint64 // waiting for the host's own
	said    []time.Time       // when it last said something

	key      []byte
	watching bool
	behind   bool   // it has come back, and hasn't caught up
	live     bool   // while behind: it gets the new turns
	sent     uint64 // the last turn it got from feed, or as a watcher
	fed      bool   // feed is at it

	member int
	links  []int // the members it has a connection of its own with
	notes  int   // that it sent through the host in the last minute
	since  time.Time
	gone   chan struct{} // closed once nothing more comes from it
}

func newPeer(w *writer, name string) *peer {
	return &peer{w: w, name: name, hashes: map[uint64]uint64{}, gone: make(chan struct{})}
}

// NewHost opens a lobby. Nobody can join before Serve.
func NewHost(cfg HostConfig) *Host {
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultInterval
	}
	if cfg.Log == nil {
		cfg.Log = func(string, ...any) {}
	}
	h := &Host{cfg: cfg, settings: cfg.Settings, done: make(chan struct{}), hashes: map[uint64]uint64{}, over: map[int]bool{}, spent: map[int]time.Duration{}}
	h.slots[0].kind = SlotClosed // kept for Local
	go h.clock()
	return h
}

// Serve lets players in through l until the host or l closes.
func (h *Host) Serve(l net.Listener) error {
	h.mu.Lock()
	if h.phase == isOver {
		h.mu.Unlock()
		l.Close()
		return net.ErrClosed
	}
	h.listen = append(h.listen, l)
	h.mu.Unlock()
	for {
		c, err := l.Accept()
		if err != nil {
			select {
			case <-h.done:
				return net.ErrClosed
			default:
			}
			if ne := net.Error(nil); errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		go h.greet(c, false)
	}
}

// Local is the connection for the host's own player, for Join.
func (h *Host) Local() net.Conn {
	a, b := within()
	go h.greet(a, true)
	return b
}

// within is a connection between two parts of this game, which nothing can break. So it has
// no deadlines: after a while asleep both ends would find that they have heard nothing for too long.
func within() (a, b net.Conn) {
	a, b = net.Pipe()
	return patient{a}, patient{b}
}

type patient struct{ net.Conn }

func (patient) SetDeadline(time.Time) error      { return nil }
func (patient) SetReadDeadline(time.Time) error  { return nil }
func (patient) SetWriteDeadline(time.Time) error { return nil }

// greet hears a newcomer out and gives them a slot, or says why not.
func (h *Host) greet(c net.Conn, local bool) {
	h.mu.Lock()
	wait := idleTimeout
	if h.phase != inLobby { // only somebody who comes back has any business here
		wait = min(wait, proofTime)
	}
	if h.greeting = append(h.greeting, c); len(h.greeting) > maxGreeting { // those who mean it are quick
		h.greeting[0].Close()
		h.greeting = slices.Delete(h.greeting, 0, 1)
	}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		h.greeting = slices.DeleteFunc(h.greeting, func(o net.Conn) bool { return o == c })
		h.mu.Unlock()
	}()
	c.SetDeadline(time.Now().Add(wait))
	in := bufio.NewReader(c)
	kind, b, err := readMessage(in, maxHello)
	var who hello
	if err != nil || kind != msgHello || json.Unmarshal(b, &who) != nil {
		c.Close()
		return
	}
	p := newPeer(newWriter(c), CleanName(who.Name))
	if who.Back != nil && !local {
		why, later := "It isn't clear who you are.", false
		if who.Version != Version || who.Check != h.cfg.Check {
			why = otherVersion(who.Version)
		} else if h.asks(p, c, in, who) {
			why, later = h.comeBack(p, who)
		}
		c.SetDeadline(time.Time{})
		if why == "" {
			go h.hear(p, c, in)
			return
		}
		kind := msgBye
		if later {
			kind = msgNotNow
		}
		p.w.send(jsonMessage(kind, why))
		p.w.end()
		return
	}
	c.SetDeadline(time.Time{})
	p.local, p.key = local, who.Key
	if why := h.enter(p, who); why != "" {
		p.w.send(jsonMessage(msgBye, why))
		p.w.end()
		return
	}
	go h.hear(p, c, in)
}

// enter gives p a slot, or says why it can't have one.
func (h *Host) enter(p *peer, who hello) (refused string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case who.Version != Version || who.Check != h.cfg.Check:
		if !p.local {
			h.other = p.name
		}
		return otherVersion(who.Version)
	case h.phase == inMatch && !p.local: // too late to play
		if why := h.seat(p); why != "" {
			return "The match has already started. " + why
		}
		h.welcome(p, 1)
		return ""
	case h.phase == inMatch:
		return "The match has already started."
	case h.phase == isOver:
		return "The match is over."
	}
	at := -1
	if p.local {
		if h.slots[0].who != nil {
			return "The host is already here."
		}
		p.ready, at = true, 0
	} else if !who.Watch {
		at = slices.IndexFunc(h.slots[:], func(s slot) bool { return s.kind == SlotOpen })
	} else if h.cfg.Watchers <= 0 {
		return "The host lets nobody watch this match."
	}
	if at < 0 && len(h.watch) >= min(h.cfg.Watchers, MaxWatchers) {
		if who.Watch {
			return "Nobody else can watch this match. All places are taken."
		}
		return "The match is full."
	}
	if !p.local {
		h.other = ""
	}
	h.uniqueName(p)
	h.members++
	p.member = h.members
	if p.watching = at < 0; p.watching {
		h.watch = append(h.watch, p)
	} else {
		h.slots[at] = slot{kind: SlotPlayer, who: p}
	}
	h.tellLobby()
	h.inherit()
	return ""
}

// uniqueName puts a number behind p's name if somebody has it already.
func (h *Host) uniqueName(p *peer) {
	for n, base := 2, p.name; h.named(p.name); n++ {
		end := fmt.Sprintf(" %d", n)
		r := []rune(base)
		p.name = string(r[:min(len(r), MaxName-len(end))]) + end
	}
}

func (h *Host) named(name string) bool {
	return slices.ContainsFunc(h.here(), func(p *peer) bool { return p.name == name }) ||
		h.start != nil && slices.ContainsFunc(h.start.Players, func(p Player) bool { return !p.AI && p.Name == name })
}

// here is everybody who is connected.
func (h *Host) here() (out []*peer) {
	for _, s := range h.slots {
		if s.who != nil {
			out = append(out, s.who)
		}
	}
	return append(out, h.watch...)
}

// hear takes p's messages until the connection ends.
func (h *Host) hear(p *peer, c net.Conn, in *bufio.Reader) {
	for {
		c.SetReadDeadline(time.Now().Add(idleTimeout))
		kind, b, err := readMessage(in, maxToHost)
		if !h.heard(p, kind, b, err) {
			return
		}
	}
}

// heard takes the next message from p, or that there is none, and says
// whether to go on listening.
func (h *Host) heard(p *peer, kind msgKind, b []byte, err error) bool {
	why := whyCut
	if err == nil {
		if kind == msgQuit {
			err, why = errors.New("goodbye"), "left"
		} else if err = h.take(p, kind, b); err != nil {
			why = "was removed: the connection sent something wrong"
			h.cfg.Log("netplay: %s: %v", p.name, err)
		}
	}
	if err == nil {
		return true
	}
	close(p.gone)
	h.mu.Lock()
	h.drop(p, why)
	h.mu.Unlock()
	return false
}

// whyCut is why somebody is gone who didn't say goodbye.
const whyCut = "lost the connection"

// take acts on one message of p's.
func (h *Host) take(p *peer, kind msgKind, b []byte) error {
	if kind == msgOrders { // the one that takes time to read
		cmds, err := readOrders(b)
		if err != nil {
			return err
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.phase != inMatch || p.watching {
			return nil
		}
		for i := range cmds {
			p.backlog += weight(&cmds[i])
		}
		if p.backlog > maxBacklog {
			return errors.New("too many orders")
		}
		p.orders = append(p.orders, cmds...)
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r := reader{b: b}
	switch kind {
	case msgReady:
		on := r.uint(1) == 1
		if err := r.done(); err != nil {
			return err
		}
		if h.phase == inLobby && !p.local && p.ready != on {
			p.ready = on
			h.tellLobby()
		}
	case msgTake:
		to := int(r.uint(MaxPlayers))
		if err := r.done(); err != nil {
			return err
		}
		from := slices.IndexFunc(h.slots[:], func(s slot) bool { return s.who == p })
		switch {
		case h.phase != inLobby || from == 0:
		case to == MaxPlayers && from > 0 && len(h.watch) < min(h.cfg.Watchers, MaxWatchers):
			h.slots[from] = slot{kind: SlotOpen}
			p.watching, p.ready, p.links = true, false, nil
			h.watch = append(h.watch, p)
			h.tellLobby()
			h.inherit()
		case to < MaxPlayers && h.slots[to].kind == SlotOpen: // somebody else may have been faster
			if from < 0 {
				h.unseat(p)
				p.watching = false
			} else {
				h.slots[from] = slot{kind: SlotOpen}
			}
			h.slots[to] = slot{kind: SlotPlayer, who: p}
			h.tellLobby()
			h.inherit()
		}
	case msgLoaded:
		p.loaded, p.moved = true, time.Now()
	case msgAt:
		at := r.uint(h.tick)
		if err := r.done(); err != nil {
			return err
		}
		if at > p.at {
			p.at, p.moved = at, time.Now()
		}
	case msgHash:
		tick := r.uint(h.tick)
		hash := r.u64()
		if err := r.done(); err != nil {
			return err
		}
		h.compare(p, tick, hash)
	case msgPause:
		on := r.uint(1) == 1
		if err := r.done(); err != nil {
			return err
		}
		switch {
		case h.phase != inMatch || p.watching:
		case !on:
			h.paused = ""
			for _, a := range h.away { // nor does it wait for anybody
				a.free = true
			}
		case h.paused == "":
			h.paused = p.name
		}
	case msgSay:
		var s Say
		if len(b) > maxHello {
			return errors.New("too much to say")
		}
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		now := time.Now()
		p.said = slices.DeleteFunc(p.said, func(t time.Time) bool { return now.Sub(t) > sayIn })
		s, ok := s.tidy()
		if !ok || h.phase != inMatch || len(p.said) >= sayMost {
			return nil
		}
		p.said = append(p.said, now)
		if s.Player, s.Name, s.Watch = p.player, p.name, p.watching; p.watching {
			s.Allies, s.Body = false, 0
			if s.Text != "" {
				h.tellWatchers(jsonMessage(msgSaid, s))
			}
			return nil
		}
		m := jsonMessage(msgSaid, s)
		if h.tellPlayers(m); !s.Allies {
			s.Tick = h.tick
			h.tellLate(msgSaid, s)
		}
	case msgNote:
		var n note
		if len(b) > maxNote {
			return errors.New("too long a note")
		}
		if err := json.Unmarshal(b, &n); err != nil {
			return err
		}
		now := time.Now()
		if now.Sub(p.since) > time.Minute {
			p.since, p.notes = now, 0
		}
		if p.notes++; p.notes > maxNotes {
			return nil
		}
		to := h.member(n.Member)
		if n.Member = p.member; to != nil && to != p && !to.local {
			h.tellOne(to, jsonMessage(msgNote, n))
		}
	case msgLinks:
		var l []int
		if err := json.Unmarshal(b, &l); err != nil || len(l) > MaxPlayers {
			return errors.New("links that can't be")
		}
		p.links = l
		h.inherit()
	case msgLooked:
		if p.local {
			h.looking = time.Now()
		}
	case msgBeaten:
		who, ends := r.uint(1<<(MaxPlayers+1)-1), r.uint(1<<(MaxPlayers+1)-1)
		if err := r.done(); err != nil {
			return err
		}
		if p.local {
			h.beaten, h.ends = uint16(who), uint16(ends)
			if h.phase == inMatch && h.decided() {
				h.tellWatchers(h.live(true))
				h.show()
			}
		}
	case msgPeer, msgTurn, msgStart: // from before it knew that this is the host now
	case msgPong:
		sent := time.Duration(r.u64())
		if err := r.done(); err != nil {
			return err
		}
		if d := time.Since(epoch) - sent; d >= 0 && d < idleTimeout {
			p.ping = int(d.Milliseconds())
		}
	default:
		return fmt.Errorf("message %d is not for the host", kind)
	}
	return nil
}

// epoch is what pings count from.
var epoch = time.Now()

// compare checks p's state against the host's own. The host's counts: the
// match goes on without a computer that disagrees with it.
func (h *Host) compare(p *peer, tick, hash uint64) {
	if tick%HashEvery != 0 || h.phase != inMatch {
		return
	}
	if p.local {
		h.hashes[tick] = hash
		delete(h.hashes, tick-keptHash*HashEvery-uint64(h.cfg.Delay)/HashEvery*HashEvery) // watchers come to it later
		for _, q := range h.here() {
			if q != p {
				if got, ok := q.hashes[tick]; ok {
					delete(q.hashes, tick)
					h.judge(q, tick, got, hash)
				}
			}
		}
		return
	}
	if own, ok := h.hashes[tick]; ok {
		h.judge(p, tick, hash, own)
	} else if len(p.hashes) < keptHash && tick+keptHash*HashEvery > h.tick {
		p.hashes[tick] = hash
	}
}

func (h *Host) judge(p *peer, tick, got, own uint64) {
	if got == own {
		return
	}
	h.cfg.Log("netplay: out of step at tick %d: %s has %016x, the host %016x", tick, p.name, got, own)
	h.kick(p, fmt.Sprintf("Your game went out of step with the host's at tick %d.", tick), "went out of step")
}

// kick sends p away: why is for p, said for the others.
func (h *Host) kick(p *peer, why, said string) {
	p.w.send(jsonMessage(msgBye, why))
	h.drop(p, said)
}

// drop forgets p. In a match its army goes with it.
func (h *Host) drop(p *peer, why string) {
	i := slices.IndexFunc(h.slots[:], func(s slot) bool { return s.who == p })
	if !h.unseat(p) {
		return // already gone
	}
	p.w.end()
	keep := h.phase == inMatch && why == whyCut && h.cfg.Keep > 0 && !p.local && h.beaten&1 == 0
	switch {
	case p.behind: // the place was kept already
		if a := h.absent(p.member); a != nil {
			if a.peer = nil; why != whyCut {
				h.givesUp(a, why)
			}
		}
		return
	case p.watching:
		if keep {
			h.leaves(p)
		} else {
			h.over[p.member] = true
		}
		h.tellLobby()
		return
	case keep:
		if h.paused == p.name {
			h.paused = ""
		}
		h.leaves(p)
		h.tellLeft(Left{Player: p.player, Name: p.name, Why: why, Away: true})
		h.inherit()
		return
	}
	h.over[p.member] = true
	switch h.phase {
	case inLobby:
		if h.slots[i].kind == SlotPlayer {
			h.slots[i].kind = SlotOpen
		}
		h.tellLobby()
		h.inherit()
	case inMatch:
		h.gone = append(h.gone, protocol.Command{Player: p.player, Kind: protocol.CmdSurrender})
		if h.paused == p.name {
			h.paused = ""
		}
		h.tellLeft(Left{Player: p.player, Name: p.name, Why: why})
		h.inherit()
		if why == whyCut {
			h.lookAlone(p.name)
		}
	}
}

// lookAlone ends the match here when the last of several guests is gone and
// their connections broke at about the same time: then it is this computer
// that has lost them, and they go on without it.
func (h *Host) lookAlone(name string) {
	now := time.Now()
	h.cut = append(slices.DeleteFunc(h.cut, func(c cutting) bool { return now.Sub(c.at) > idleTimeout }), cutting{name, now})
	if len(h.cut) < 2 || slices.ContainsFunc(h.slots[:], func(s slot) bool { return s.who != nil && !s.who.local }) {
		return
	}
	h.alone = true
	h.tell(jsonMessage(msgBye, "The connection to the other players was lost. They may play on without you."))
}

func (h *Host) member(m int) *peer {
	for _, p := range h.here() {
		if p.member == m {
			return p
		}
	}
	return nil
}

// tell sends b to everybody.
func (h *Host) tell(b []byte) {
	h.tellPlayers(b)
	h.tellWatchers(b)
}

// tellLeft tells everybody who has left or is back, the watchers when they get there.
func (h *Host) tellLeft(l Left) {
	h.tellPlayers(jsonMessage(msgLeft, l))
	l.Tick = h.tick
	h.tellLate(msgLeft, l)
}

func (h *Host) tellPlayers(b []byte) {
	for _, s := range h.slots {
		if s.who != nil {
			h.tellOne(s.who, b)
		}
	}
}

func (h *Host) tellWatchers(b []byte) {
	for _, p := range slices.Clone(h.watch) {
		h.tellOne(p, b)
	}
}

func (h *Host) tellOne(p *peer, b []byte) {
	if !p.w.send(b) {
		h.drop(p, whyCut)
	}
}

// lobby is what the player in slot you sees.
func (h *Host) lobby(you int) Lobby {
	l := Lobby{Settings: h.settings, You: you, Code: h.code, View: h.view, Seats: min(h.cfg.Watchers, MaxWatchers), Delay: h.cfg.Delay}
	for _, p := range h.watch {
		l.Watchers = append(l.Watchers, Watcher{Name: p.name, Ping: p.ping, Member: p.member})
	}
	for i, s := range h.slots {
		l.Slots[i] = Slot{Kind: s.kind}
		if s.who != nil {
			l.Slots[i] = Slot{Kind: SlotPlayer, Name: s.who.name, Ready: s.who.ready, Ping: s.who.ping, Member: s.who.member}
		}
	}
	return l
}

// Lobby is what the host's own player sees, as it is this moment.
func (h *Host) Lobby() Lobby {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lobby(0)
}

func (h *Host) tellLobby() {
	if h.phase != inLobby {
		return
	}
	for i, s := range h.slots {
		if s.who != nil {
			h.tellOne(s.who, jsonMessage(msgLobby, h.lobby(i)))
		}
	}
	for i, p := range slices.Clone(h.watch) {
		h.tellOne(p, jsonMessage(msgLobby, h.lobby(MaxPlayers+i)))
	}
}

// ---------------------------------------------------------------- the lobby, for the host alone

// SetSlot opens or closes slot i, or gives it to the computer. Somebody who is
// there is sent away.
func (h *Host) SetSlot(i int, k SlotKind) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.phase != inLobby || i < 1 || i >= MaxPlayers || k > SlotAI {
		return
	}
	p := h.slots[i].who
	if h.slots[i].kind == k {
		return
	}
	h.slots[i].kind = k
	if p != nil {
		h.kick(p, "The host has closed your place in the match.", "")
	}
	h.tellLobby()
}

// SendAway sends a watcher away.
func (h *Host) SendAway(member int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if p := h.member(member); h.phase == inLobby && p != nil && p.watching {
		h.kick(p, "The host has closed your place in the match.", "")
	}
}

// SetSettings changes the match. Everybody has to say again that they are
// ready, because it isn't the match they said it for.
func (h *Host) SetSettings(s json.RawMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.phase != inLobby || len(s) > maxSettings {
		return
	}
	h.settings = slices.Clone(s)
	for _, sl := range h.slots {
		if sl.who != nil && !sl.who.local {
			sl.who.ready = false
		}
	}
	h.tellLobby()
}

// Start begins the match, or says why it can't.
func (h *Host) Start() error { return h.StartShared(nil) }

// StartShared is Start for a match in which the people in slots with the same number in share,
// which isn't 0, play one army together (shared.go).
func (h *Host) StartShared(share []uint8) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.phase != inLobby {
		return errors.New("the match has already started")
	}
	s := Start{Settings: h.settings, Seats: min(h.cfg.Watchers, MaxWatchers), Delay: h.cfg.Delay}
	for i, sl := range h.slots {
		id := protocol.PlayerID(len(s.Players) + 1)
		switch {
		case sl.kind == SlotAI:
			s.Players = append(s.Players, Player{ID: id, Name: "AI", AI: true, Slot: i})
		case sl.who != nil && !sl.who.ready:
			return fmt.Errorf("%s isn't ready", sl.who.name)
		case sl.who != nil:
			s.Players = append(s.Players, Player{ID: id, Name: sl.who.name, Slot: i, Member: sl.who.member, Key: sl.who.key})
			sl.who.player = id
		}
	}
	if h.slots[0].who == nil {
		return errors.New("the host isn't there")
	}
	if armies(s.Players, share); len(Armies(s.Players)) < 2 {
		return errors.New("a match needs two players")
	}
	for _, p := range h.watch {
		s.Watchers = append(s.Watchers, Watcher{Name: p.name, Member: p.member, Key: p.key})
	}
	h.phase, h.started, h.start = inMatch, time.Now(), &s
	for _, p := range h.here() {
		s := s
		s.You = p.player
		h.tellOne(p, jsonMessage(msgStart, s))
	}
	return nil
}

// Tick is the last turn that was sent.
func (h *Host) Tick() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.tick
}

// Close leaves. The others go on without this computer (handover.go).
func (h *Host) Close() {
	h.mu.Lock()
	if h.phase == isOver {
		h.mu.Unlock()
		return
	}
	if h.phase == inMatch {
		h.lastTurns()
	}
	h.phase = isOver
	var guests []*peer
	for _, p := range h.here() {
		switch {
		case p.local:
			p.w.send(jsonMessage(msgBye, "You have left the match."))
			p.w.end()
		default: // they hang up once they know
			p.w.send(message(msgLeaving, nil))
			guests = append(guests, p)
		}
	}
	for _, l := range h.listen {
		l.Close()
	}
	close(h.done)
	h.mu.Unlock()
	until := time.After(goodbye)
	for _, p := range guests {
		select {
		case <-p.gone:
		case <-until:
			until = time.After(0)
		}
		p.w.end()
	}
}

// goodbye is how long a host that leaves waits for the others to know.
const goodbye = time.Second

// ---------------------------------------------------------------- the clock

func (h *Host) clock() {
	next := time.Now().Add(h.cfg.Interval)
	t := time.NewTimer(h.cfg.Interval)
	defer t.Stop()
	for {
		select {
		case <-h.done:
			return
		case <-t.C:
		}
		now := time.Now()
		h.mu.Lock()
		if now.Sub(h.beat) >= beatEvery {
			h.beat = now
			h.tell(message(msgPing, binary.LittleEndian.AppendUint64(nil, uint64(now.Sub(epoch)))))
			h.tellLobby() // the pings
			if h.phase == inMatch {
				h.tellWatchers(h.live(h.decided()))
			}
		}
		wait := h.cfg.Interval
		if h.phase == inMatch && !h.alone {
			wait = h.advance(now)
		}
		h.mu.Unlock()
		if next = next.Add(wait); next.Before(now) { // a computer that slept doesn't race to make up for it
			next = now
		}
		t.Reset(time.Until(next))
	}
}

// advance sends the next turn, unless somebody holds it up, and says when to
// come back.
func (h *Host) advance(now time.Time) time.Duration {
	lead := uint64(0)
	var slow []*peer
	for _, s := range h.slots {
		p := s.who
		if p == nil || p.behind {
			continue
		}
		behind := h.tick - p.at
		lead = max(lead, behind)
		if !p.loaded || behind >= maxLead {
			slow = append(slow, p)
		}
	}
	waits := h.waits(now)
	if h.paused == "" && len(slow) == 0 && !waits {
		h.held = time.Time{}
		h.say(Status{Away: h.absentees(now), Apart: h.apart()})
		h.turn()
		if lead > easyLead { // up to maxLead, where it would stop
			return h.cfg.Interval * time.Duration(lead) / easyLead
		}
		return h.cfg.Interval
	}
	if h.held.IsZero() {
		h.held = now
	}
	st := Status{Paused: h.paused, Away: h.absentees(now), Alone: waits && h.lonely(), Apart: h.apart()}
	for _, p := range slow {
		limit, since := stuckTimeout, p.moved
		if !p.loaded {
			limit, since = loadTimeout, h.started
		}
		if now.Sub(since) > limit && now.Sub(h.held) > limit && !p.local {
			h.kick(p, "Your computer didn't keep up with the match.", "couldn't keep up")
			continue
		}
		if now.Sub(h.held) >= waitingShown {
			st.Waiting = append(st.Waiting, p.name)
		}
	}
	h.say(st)
	return h.cfg.Interval
}

// say tells everybody why the clock stands still, if that is news.
func (h *Host) say(s Status) {
	if s.Paused == h.told.Paused && slices.Equal(s.Waiting, h.told.Waiting) && slices.Equal(s.Away, h.told.Away) && s.Alone == h.told.Alone && s.Apart == h.told.Apart {
		return
	}
	h.told = s
	h.tell(jsonMessage(msgStatus, s))
}

// turn closes the turn and sends it out: the orders by player, each player's
// in the order they came.
func (h *Host) turn() {
	h.tick++
	cmds := h.gone
	h.gone = nil
	for _, s := range h.slots {
		p := s.who
		if p == nil || len(p.orders) == 0 {
			continue
		}
		n, room := 0, turnWeight
		for ; n < len(p.orders); n++ {
			w := weight(&p.orders[n])
			if n > 0 && w > room {
				break
			}
			room -= w
			p.backlog -= w
			p.orders[n].Player = p.player // whoever it claims to be from
		}
		cmds = append(cmds, p.orders[:n]...)
		p.orders = p.orders[n:]
	}
	b := message(msgTurn, appendTurn(nil, h.tick, cmds))
	h.past.add(h.tick, b[5:])
	for _, s := range h.slots {
		if p := s.who; p != nil && (!p.behind || p.live) {
			h.tellOne(p, b)
		}
	}
	h.show()
}
