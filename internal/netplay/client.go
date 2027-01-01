package netplay

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// maxWaiting is how many turns may wait to be played. The host stops its clock
// long before.
const maxWaiting = 10 * maxLead

// Client is a player's end of a match, the host's own included. All methods
// can be called from any goroutine.
type Client struct {
	cfg  JoinConfig
	mu   sync.Mutex
	line *writer // to the host; nil while there is none

	lobby  Lobby
	begun  *Start
	status Status
	left   []Left // not yet taken by News
	said   []Say
	turns  [][]protocol.Command
	next   uint64 // the tick of the next turn to come in
	at     uint64 // the tick this computer has got to
	err    error  // why it is over
	ended  chan struct{}

	// For when the host leaves (handover.go, links.go).
	me, host int // members
	names    map[int]string
	out      map[int]bool // who has left the match
	view     int          // how many hosts there were before this one
	heirs    heirs
	heardAt  time.Time          // when the host last said something
	loaded   bool               // Loaded was called
	pending  []protocol.Command // orders of this player that no turn has had yet
	owing    bool               // they have to be sent again, once the turn owed is there
	owed     uint64
	past     history
	states   [][]byte // the last two msgHash
	links    map[int]*link
	tries    map[int]*try
	tryNo    int
	again    map[int]time.Time // before which nobody tries again
	beat     time.Time
	lost     *loss // set while there is no host
	leads    *Host // this computer is the host now
	moved    *Successor

	// Coming back (back.go).
	over     map[int]bool // who can't
	search   *searching   // for a host; nil while there is no need
	behind   bool         // this player has come back, and still catches up
	replay   bool         // with all of the match's turns: what it orders now came back long ago
	rewound  bool         // and hasn't begun with that
	watching bool
	beaten   uint64
	ends     uint64

	// Watching (watch.go).
	live  uint64 // the match's last turn
	open  bool   // all of them are for this watcher, because it is over
	whole uint64 // and which was the last then
}

// JoinConfig is what a Client needs to know. Name and Check are for the host.
type JoinConfig struct {
	Name, Check string

	// Reach connects two guests, so that one of them can take the host's place.
	// Without it that works only for a guest who is alone with the host.
	Reach Reach
	// Interval and Log are HostConfig's, for a guest who becomes the host.
	Interval time.Duration
	Log      func(format string, args ...any)
	// Moved is the lobby's settings after the player in slot from has moved to
	// the host's place, slot 0, which leaves theirs open.
	Moved func(settings json.RawMessage, from int) json.RawMessage

	// Key proves who this player is when they come back (back.go). nil makes one.
	Key ed25519.PrivateKey
	// With is Client.With of the match to come back to, for Rejoin.
	With [][]byte
	// Dial finds the match's host again, whoever that is by then. code is the lobby's.
	// Without it a connection that breaks is the end of the match here.
	Dial func(ctx context.Context, code string) (net.Conn, error)
	// Keep and Wait are HostConfig's. Without Keep nobody comes back.
	Keep, Wait time.Duration
	// Watch is that this player only wants to watch, also where they could play. Whoever
	// comes to a match under way watches it in any case.
	Watch bool
	// Own is the host on this computer, for its own player.
	Own *Host
}

// Join introduces a player on c, a connection to a host, and waits until they
// are in the lobby. The error is one for the player. c is closed with it.
func Join(c net.Conn, name, check string) (*Client, error) {
	return JoinWith(c, JoinConfig{Name: name, Check: check})
}

// JoinWith is Join for somebody who can take the host's place.
func JoinWith(c net.Conn, cfg JoinConfig) (*Client, error) {
	cl := newClient(cfg)
	if h := cfg.Own; h != nil {
		h.mu.Lock()
		h.key = cl.cfg.Key
		h.mu.Unlock()
	}
	c.SetDeadline(time.Now().Add(idleTimeout))
	pub, _ := cl.cfg.Key.Public().(ed25519.PublicKey)
	if _, err := c.Write(jsonMessage(msgHello, hello{Version: Version, Check: cfg.Check, Name: cfg.Name, Key: pub, Watch: cfg.Watch})); err != nil {
		c.Close()
		return nil, errors.New("the connection to the host was lost")
	}
	in := bufio.NewReader(c)
	kind, b, err := readMessage(in, maxFromHost)
	var w welcome
	switch {
	case err != nil:
	case kind == msgWelcome: // it is under way, and this player watches it
		if json.Unmarshal(b, &w) != nil || w.From != 1 || w.Start.You != 0 || len(w.Start.Settings) > maxSettings || w.Start.Check() != nil {
			err = errors.New("a match that can't be")
		}
	case kind != msgLobby && kind != msgBye:
		err = errors.New("neither in nor out")
	default:
		err = cl.take(kind, b)
	}
	if err != nil {
		c.Close()
		if bye := (byeError{}); errors.As(err, &bye) {
			if bye.Error() == oldRefusal { // only an older host says it like this
				return nil, byeError{otherVersion(Version + 1)}
			}
			return nil, err
		}
		return nil, errors.New("the host doesn't answer")
	}
	c.SetDeadline(time.Time{})
	cl.mu.Lock()
	if cl.line = newWriter(c); kind == msgWelcome {
		cl.begun = &w.Start
		cl.welcome(&w, cl.line)
		cl.rewound = false // there was nothing before
	}
	cl.mu.Unlock()
	go cl.hear(c, cl.line, in)
	go cl.watch()
	return cl, nil
}

func newClient(cfg JoinConfig) *Client {
	if cfg.Log == nil {
		cfg.Log = func(string, ...any) {}
	}
	if len(cfg.Key) != ed25519.PrivateKeySize {
		_, cfg.Key, _ = ed25519.GenerateKey(nil)
	}
	return &Client{cfg: cfg, next: 1, ended: make(chan struct{}), heardAt: time.Now(), names: map[int]string{}, out: map[int]bool{}, over: map[int]bool{},
		links: map[int]*link{}, tries: map[int]*try{}, again: map[int]time.Time{}}
}

// Key is what this player can come back with, also after a crash (Rejoin).
func (c *Client) Key() ed25519.PrivateKey { return c.cfg.Key }

// byeError is the host's word on why it is over.
type byeError struct{ why string }

func (e byeError) Error() string { return e.why }

// hear takes the host's messages until the connection ends. w is its other end.
func (c *Client) hear(conn net.Conn, w *writer, in *bufio.Reader) {
	for {
		conn.SetReadDeadline(time.Now().Add(idleTimeout))
		kind, b, err := readMessage(in, maxFromHost)
		if !c.heard(w, kind, b, err) {
			return
		}
	}
}

// errLeaving is that the host has said goodbye.
var errLeaving = errors.New("the host leaves")

// errMoved is that the host has given the match up to another one.
var errMoved = errors.New("the match is elsewhere")

// heard takes the next message from the host at w, or that there is none, and
// says whether to go on listening.
func (c *Client) heard(w *writer, kind msgKind, b []byte, err error) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return false
	}
	if c.line != w { // not the host, or not any more
		if err == nil && kind == msgTakeover && c.lost != nil { // this computer's own
			err = c.takenOver(w, c.me, b)
		}
		if err != nil {
			w.end()
		}
		return err == nil
	}
	if err != nil {
		c.lose(false)
		return false
	}
	c.heardAt = time.Now()
	switch err = c.take(kind, b); {
	case err == nil:
		return true
	case errors.Is(err, errLeaving):
		c.lose(true)
		return false
	case errors.Is(err, errMoved):
		c.strand(errNoWay)
		return false
	}
	if bye := (byeError{}); !errors.As(err, &bye) {
		err = byeError{"The host sent something that makes no sense."}
	}
	c.finish(err)
	return false
}

// finish is over and out, for the first reason given. c.mu is held.
func (c *Client) finish(err error) {
	if c.err != nil {
		return
	}
	c.err = err
	if c.line != nil {
		c.line.end()
	}
	for _, l := range c.links {
		l.w.end()
	}
	for _, t := range c.tries {
		t.stop()
	}
	close(c.ended)
}

// start is the match to make, from the host or from a guest who was told before
// the host was gone. c.mu is held.
func (c *Client) start(b []byte) error {
	var s Start
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if c.begun != nil || len(s.Settings) > maxSettings {
		return errors.New("a start that can't be")
	}
	if c.lost != nil { // it is the other's: who is this player?
		s.You = 0
		for _, p := range s.Players {
			if p.Member == c.me && !p.AI {
				s.You = p.ID
			}
		}
	}
	if err := s.Check(); err != nil {
		return err
	}
	c.begun = &s
	return nil
}

// addTurn takes the next turn, which came as b. c.mu is held.
func (c *Client) addTurn(b []byte, cmds []protocol.Command) {
	c.next++
	c.turns = append(c.turns, cmds)
	c.past.add(c.next-1, b)
	mine := 0
	for i := range cmds {
		if cmds[i].Player == c.begun.You {
			mine++
		}
	}
	c.pending = slices.Delete(c.pending, 0, min(mine, len(c.pending))) // the host keeps their order
	c.settleOrders()
}

// take acts on one message from the host. c.mu is held.
func (c *Client) take(kind msgKind, b []byte) error {
	switch kind {
	case msgLobby:
		var l Lobby
		if err := json.Unmarshal(b, &l); err != nil {
			return err
		}
		if l.You < 0 || l.You >= MaxPlayers+len(l.Watchers) || len(l.Watchers) > MaxWatchers || l.Seats < 0 || l.Seats > MaxWatchers || l.Delay < 0 || l.Delay > MaxDelay || len(l.Settings) > maxSettings {
			return errors.New("a lobby that can't be")
		}
		for i := range l.Slots {
			s := &l.Slots[i]
			if s.Kind > SlotPlayer || s.Kind == SlotPlayer && s.Member != 0 && slices.ContainsFunc(l.Slots[:i], func(o Slot) bool { return o.Member == s.Member }) {
				return errors.New("a slot that can't be")
			}
			if s.Kind == SlotPlayer {
				s.Name = CleanName(s.Name)
				c.names[s.Member] = s.Name
			}
		}
		for i := range l.Watchers {
			w := &l.Watchers[i]
			w.Name = CleanName(w.Name)
			c.names[w.Member] = w.Name
		}
		c.lobby = l
		c.me, c.watching = l.Me()
		c.host, c.view = l.Slots[0].Member, l.View
		c.tidyLinks()
	case msgStart:
		return c.start(b)
	case msgTurn:
		tick, cmds, err := readTurn(b)
		if err != nil {
			return err
		}
		if c.begun != nil && tick < c.next { // another guest gave it already, while there was no host
			return nil
		}
		if c.begun == nil || tick != c.next || len(c.turns) >= maxWaiting && !c.behind && !c.watching {
			return errors.New("a turn out of turn")
		}
		c.addTurn(b, cmds)
	case msgStatus:
		var s Status
		if err := json.Unmarshal(b, &s); err != nil || len(s.Waiting) > MaxPlayers || len(s.Away) > MaxPlayers {
			return errors.New("a status that can't be")
		}
		if s.Paused != "" {
			s.Paused = CleanName(s.Paused)
		}
		for i := range s.Waiting {
			s.Waiting[i] = CleanName(s.Waiting[i])
		}
		for i := range s.Away {
			s.Away[i].Name = CleanName(s.Away[i].Name)
		}
		c.status = s
		if apart := (s.Alone || s.Apart) && c.me == c.host; apart && c.search == nil {
			c.search = &searching{since: time.Now()}
			c.look()
		} else if !apart && c.search != nil && c.search.why == nil {
			c.search = nil
		}
	case msgPast:
		return c.tookPast(b)
	case msgLive:
		return c.tookLive(b)
	case msgLeft:
		var l Left
		if err := json.Unmarshal(b, &l); err != nil {
			return err
		}
		if l.Name, l.Why = CleanName(l.Name), cleanText(l.Why); len(c.left) < 2*MaxPlayers && (l.Player != 0 || l.Watch) {
			c.left = append(c.left, l)
		}
		if l.Back && !l.Watch && c.begun != nil && l.Player == c.begun.You {
			c.behind, c.replay = false, false
		}
		if c.begun != nil && l.Player >= 1 && int(l.Player) <= len(c.begun.Players) {
			m := c.begun.Players[l.Player-1].Member
			c.out[m] = !l.Back
			c.over[m] = !l.Back && !l.Away
			c.tidyLinks()
		}
	case msgHeirs:
		var n heirs
		if err := json.Unmarshal(b, &n); err != nil || len(n.Order) > MaxPlayers {
			return errors.New("heirs that can't be")
		}
		c.heirs = n
	case msgNote:
		return c.noted(b)
	case msgLeaving:
		return errLeaving
	case msgMoved:
		return errMoved
	case msgPeer: // from when it was a guest
	case msgSaid:
		var s Say
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s, ok := s.tidy()
		if s.Name = CleanName(s.Name); ok && len(c.said) < 100 {
			c.said = append(c.said, s)
		}
	case msgPing:
		if len(b) != 8 {
			return errors.New("a ping that can't be")
		}
		if c.line != nil { // it is, except while joining
			c.line.send(message(msgPong, b))
		}
	case msgBye:
		var why string
		if err := json.Unmarshal(b, &why); err != nil {
			return err
		}
		return byeError{cleanText(why)}
	default:
		return errors.New("a message that isn't for a player")
	}
	return nil
}

// Check reports whether s can be played.
func (s *Start) Check() error {
	if len(s.Players) < 2 || len(s.Players) > MaxPlayers {
		return errors.New("a match for nobody")
	}
	for i := range s.Players {
		p := &s.Players[i]
		if p.ID != protocol.PlayerID(i+1) {
			return errors.New("players out of order")
		}
		p.Name = CleanName(p.Name)
		if p.Slot < 0 || p.Slot >= MaxPlayers || slices.ContainsFunc(s.Players[:i], func(o Player) bool {
			return o.Slot == p.Slot || !o.AI && !p.AI && p.Member != 0 && o.Member == p.Member
		}) {
			return errors.New("two players in one place")
		}
	}
	if err := checkArmies(s.Players); err != nil {
		return err
	}
	if s.Delay < 0 || s.Delay > MaxDelay || s.Seats < 0 || s.Seats > MaxWatchers {
		return errors.New("watchers that can't be")
	}
	if len(s.Watchers) > MaxWatchers {
		return errors.New("too many watchers")
	}
	for i := range s.Watchers {
		s.Watchers[i].Name = CleanName(s.Watchers[i].Name)
	}
	if s.You == 0 && len(s.Watchers) > 0 {
		return nil
	}
	if s.You < 1 || int(s.You) > len(s.Players) || s.Players[s.You-1].AI {
		return errors.New("a match without this player")
	}
	return nil
}

// Err is why the connection is over, or nil while it isn't.
func (c *Client) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.watching && c.open && len(c.turns) > 0 { // there is more to see
		return nil
	}
	return c.err
}

// Ended is closed when the connection is over.
func (c *Client) Ended() <-chan struct{} { return c.ended }

// Close leaves. In a match the player's army is lost with it. If this computer
// has become the host, somebody else does now.
func (c *Client) Close() {
	c.mu.Lock()
	if h := c.leads; h != nil {
		c.mu.Unlock()
		h.Close()
		c.mu.Lock()
	}
	line := c.line
	if line != nil && c.err == nil {
		line.send(message(msgQuit, nil))
	}
	c.finish(errors.New("You have left the match."))
	c.mu.Unlock()
	if line == nil {
		return
	}
	select {
	case <-line.done:
	case <-time.After(time.Second):
	}
}

// send tells the host something, if there is one.
func (c *Client) send(b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.line != nil {
		c.line.send(b)
	}
}

// Lobby is the match as it is being put together.
func (c *Client) Lobby() Lobby {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lobby
}

// Ready says whether this player is ready to start.
func (c *Client) Ready(on bool) { c.send(message(msgReady, flag(on))) }

// Take asks for slot i of the lobby in place of the player's own. The host gives it if
// it is open. MaxPlayers is a watcher's.
func (c *Client) Take(i int) {
	if i > 0 && i <= MaxPlayers {
		c.send(message(msgTake, binary.AppendUvarint(nil, uint64(i))))
	}
}

// Started is the match to make, once the host has started it.
func (c *Client) Started() (Start, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.begun == nil {
		return Start{}, false
	}
	return *c.begun, true
}

// Loaded says that this computer has made the match. The clock starts when
// everybody has.
func (c *Client) Loaded() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.loaded = true; c.line != nil {
		c.line.send(message(msgLoaded, nil))
	}
}

// Send gives orders. They come back in one of the next turns, together with
// everybody else's.
func (c *Client) Send(cmds []protocol.Command) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.begun == nil || c.begun.You == 0 || c.replay {
		return
	}
	from := len(c.pending)
	for i := range cmds {
		if o, ok := tidy(cmds[i]); ok {
			c.pending = append(c.pending, o)
		}
	}
	if c.line == nil || c.owing {
		return // they go to the next host
	}
	for _, m := range orderMessages(c.pending[from:]) {
		if !c.line.send(m) {
			c.lose(false)
			return
		}
	}
}

// Waiting is how many turns are there to be played.
func (c *Client) Waiting() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rewound {
		return 0
	}
	if c.watching && c.open && c.at >= c.owed { // it has the rest at once, but goes on as before
		return min(len(c.turns), 1)
	}
	return len(c.turns)
}

// Turn is the next turn's orders, if it is there. The simulation must take
// exactly one step with them, then call Stepped.
func (c *Client) Turn() (cmds []protocol.Command, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.turns) == 0 || c.rewound {
		return nil, false
	}
	cmds, c.turns[0] = c.turns[0], nil
	c.turns = c.turns[1:]
	return cmds, true
}

// Stepped is after each step: it tells the host how far this computer is, and
// now and then what state it is in.
func (c *Client) Stepped(hash func() uint64) {
	c.mu.Lock()
	if c.rewound { // that was the world before
		c.mu.Unlock()
		return
	}
	c.at++
	at := c.at
	if at%atEvery == 0 && c.line != nil {
		c.line.send(message(msgAt, binary.AppendUvarint(nil, at)))
	}
	c.mu.Unlock()
	if at%HashEvery == 0 {
		m := message(msgHash, binary.LittleEndian.AppendUint64(binary.AppendUvarint(nil, at), hash()))
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.rewound { // since then: a host who has never seen that world
			return
		}
		if c.states = append(c.states, m); len(c.states) > 2 {
			c.states = c.states[1:]
		}
		if c.line != nil {
			c.line.send(m)
		}
	}
}

// Pause stops the match for everybody, or lets it go on. Anybody can do either.
func (c *Client) Pause(on bool) { c.send(message(msgPause, flag(on))) }

// Status is why the match stands still, if it does.
func (c *Client) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.status
	s.Waiting, s.Away = slices.Clone(s.Waiting), slices.Clone(s.Away)
	return s
}

// News is who has left since the last call.
func (c *Client) News() []Left {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.left)
	if c.watching {
		n = ripe(c.left, c.at, func(l Left) uint64 { return l.Tick })
	}
	l := slices.Clone(c.left[:n])
	c.left = c.left[n:]
	return l
}

// Say sends a line of chat, or shows the others a place.
func (c *Client) Say(s Say) {
	if s, ok := s.tidy(); ok {
		c.send(jsonMessage(msgSay, s))
	}
}

// Said is what everybody, this player too, has said since the last call.
func (c *Client) Said() []Say {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.said)
	if c.watching {
		n = ripe(c.said, c.at, func(s Say) uint64 { return s.Tick })
	}
	s := slices.Clone(c.said[:n])
	c.said = c.said[n:]
	return s
}
