package netplay

import (
	"bufio"
	"bytes"
	"compress/flate"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Coming back to a match after the connection broke, or the game crashed.
//
// The host keeps the place of a player who didn't say goodbye for
// HostConfig.Keep. Their army stands where it is meanwhile, and the match waits
// up to HostConfig.Wait for them, unless somebody says to play on. Every
// computer has all turns since the start (history), so whoever is the host by
// then can hand out what is missing. A game that still runs needs only that. One
// that was started again, or that has played turns that the match hasn't, gets
// all of them and plays the match from its beginning, as fast as it can.
//
// Who comes back shows that they are the same player with a key that their game
// made when it joined (hello.Key). Nobody else ever sees its private half, so
// nobody can take a place that isn't theirs, the other players included.
//
// A host that has lost everybody can't tell whether they are gone or it is. It
// waits as for anybody, and its own player meanwhile looks for another host
// under the match's code (search). Of two such hosts the one who has got further
// keeps the match.

// What the game uses for HostConfig and JoinConfig.
const (
	KeepPlace = 10 * time.Minute // as Titans does before the army blows up
	WaitFor   = 3 * time.Minute  // as Titans does in its ranked matches, in all for one player
)

const (
	maxPast   = 96 << 20         // bytes of turns that are kept: many hours, unless somebody floods the match
	pastChunk = 96 << 10         // of them in a msgPast
	pastTurns = 4000             // the same in turns
	searchFor = 25 * time.Second // the longest that one try to find a host takes
)

// comeback is hello.Back: how far the player got before.
type comeback struct {
	Have  uint64 // the last turn it has
	Sum   []byte // of all of them (history.sum)
	Alone bool   // it is a host that has lost everybody
	View  int
}

// welcome is the host's answer to one who comes back.
type welcome struct {
	Start  Start
	Member int
	From   uint64 // the first turn that comes now
	Tick   uint64 // the last one so far
	View   int
	Host   int
	Out    []int // the members who aren't there right now
	Gone   []int // and those who won't be
	Code   string
}

// proves is what a player signs to come back.
func proves(nonce []byte) []byte {
	return append([]byte("orbitfall: this is the same player\n"), nonce...)
}

// history is the turns since the start, as they came.
type history struct {
	turns [][]byte
	first uint64 // the tick of the first that is still there; 0 = none yet
	size  int
}

func (h *history) add(tick uint64, b []byte) {
	if h.first == 0 {
		h.first = tick
	}
	h.turns = append(h.turns, b)
	if h.size += len(b); h.size > maxPast && len(h.turns) > keptTurns {
		cut := len(h.turns) - keptTurns
		h.turns, h.first, h.size = slices.Clone(h.turns[cut:]), h.first+uint64(cut), 0
		for _, t := range h.turns {
			h.size += len(t)
		}
	}
}

// at is the turn of a tick, or nil.
func (h *history) at(tick uint64) []byte {
	if tick < h.first || h.first == 0 || tick-h.first >= uint64(len(h.turns)) {
		return nil
	}
	return h.turns[tick-h.first]
}

// whole reports whether nothing is missing up to tick.
func (h *history) whole(tick uint64) bool {
	return tick == 0 || h.first == 1 && uint64(len(h.turns)) >= tick
}

// sum tells two histories up to tick apart.
func (h *history) sum(tick uint64) []byte {
	if !h.whole(tick) {
		return nil
	}
	s := sha256.New()
	var n [4]byte
	for _, t := range h.turns[:tick] {
		binary.BigEndian.PutUint32(n[:], uint32(len(t)))
		s.Write(n[:])
		s.Write(t)
	}
	return s.Sum(nil)
}

// pack is some turns from tick on in one message, and the tick after them. Many
// turns are empty and the rest alike, so they are compressed.
func (h *history) pack(tick, last uint64) ([]byte, uint64) {
	var raw []byte
	for n := 0; tick <= last && n < pastTurns && len(raw) < pastChunk; n++ {
		t := h.at(tick)
		if t == nil {
			break
		}
		raw = append(binary.AppendUvarint(raw, uint64(len(t))), t...)
		tick++
	}
	var out bytes.Buffer
	z, _ := flate.NewWriter(&out, flate.BestSpeed)
	z.Write(raw)
	z.Close()
	return message(msgPast, out.Bytes()), tick
}

// unpack is pack's other direction.
func unpack(b []byte, each func(turn []byte) error) error {
	raw, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(b)), pastChunk+maxFromHost+1))
	if err != nil || len(raw) > pastChunk+maxFromHost {
		return errors.New("turns that can't be read")
	}
	for len(raw) > 0 {
		n, k := binary.Uvarint(raw)
		if k <= 0 || n > uint64(len(raw)-k) {
			return errShort
		}
		if err := each(slices.Clone(raw[k : k+int(n)])); err != nil {
			return err
		}
		raw = raw[k+int(n):]
	}
	return nil
}

// ---------------------------------------------------------------- the host; h.mu is held unless it says otherwise

// absent is a player whose place is kept, or a watcher.
type absent struct {
	member int
	player protocol.PlayerID // 0 for a watcher
	name   string
	since  time.Time
	spent  time.Duration // that the match has waited for them, also the times before
	free   bool          // it doesn't any more
	peer   *peer         // they are back, and catch up
}

func (h *Host) absent(member int) *absent {
	for _, a := range h.away {
		if a.member == member {
			return a
		}
	}
	return nil
}

// leaves keeps the place of p, whose connection broke.
func (h *Host) leaves(p *peer) {
	if h.absent(p.member) == nil {
		h.away = append(h.away, &absent{member: p.member, player: p.player, name: p.name, since: time.Now(), spent: h.spent[p.member]})
	}
}

// gives up on a: their army goes.
func (h *Host) givesUp(a *absent, why string) {
	h.away = slices.DeleteFunc(h.away, func(o *absent) bool { return o == a })
	h.over[a.member] = true
	if a.player == 0 {
		return
	}
	h.gone = append(h.gone, protocol.Command{Player: a.player, Kind: protocol.CmdSurrender})
	h.tell(jsonMessage(msgLeft, Left{Player: a.player, Name: a.name, Why: why}))
}

// waits looks after the absent and reports whether the match stands still for one.
func (h *Host) waits(now time.Time) bool {
	dt := min(now.Sub(h.looked), time.Second)
	h.looked = now
	wait := false
	// It may as well be this computer that is cut off. Then only its player can say to play on.
	doubts := h.lonely() && (h.view > 0 || h.missing() > 1)
	for _, a := range slices.Clone(h.away) {
		if p := a.peer; p != nil {
			if p.live && p.loaded && h.tick-p.at <= easyLead {
				h.returns(a)
				continue
			}
			if now.Sub(p.moved) > loadTimeout {
				h.kick(p, "Your computer didn't catch up with the match.", "couldn't catch up")
				continue
			}
		}
		if a.peer == nil && now.Sub(a.since) > h.cfg.Keep {
			h.givesUp(a, "didn't come back")
			continue
		}
		if a.player == 0 || a.free || h.paused != "" || h.beaten&(1<<a.player) != 0 {
			continue
		}
		if a.spent >= h.cfg.Wait && !doubts {
			a.free = true
			continue
		}
		a.spent += dt
		h.spent[a.member] = a.spent
		wait = true
	}
	return wait
}

// returns is that a has caught up and plays on.
func (h *Host) returns(a *absent) {
	h.away = slices.DeleteFunc(h.away, func(o *absent) bool { return o == a })
	a.peer.behind = false
	h.cfg.Log("netplay: %s is back at tick %d, after %v", a.name, h.tick, time.Since(a.since).Round(time.Millisecond))
	if a.player != 0 {
		h.tell(jsonMessage(msgLeft, Left{Player: a.player, Name: a.name, Why: "is back", Back: true}))
	} else {
		h.tellOne(a.peer, jsonMessage(msgLeft, Left{Name: a.name, Back: true}))
	}
	h.inherit()
}

// lonely reports whether everybody else is absent.
func (h *Host) lonely() bool {
	return h.missing() > 0 && !slices.ContainsFunc(h.slots[:], func(s slot) bool { return s.who != nil && !s.who.local && !s.who.behind })
}

// missing is how many players are absent.
func (h *Host) missing() (n int) {
	for _, a := range h.away {
		if a.player != 0 {
			n++
		}
	}
	return n
}

// absentees is what the players are told about the absent.
func (h *Host) absentees(now time.Time) (out []Away) {
	for _, a := range h.away {
		if a.player == 0 {
			continue
		}
		w := Away{Player: a.player, Name: a.name, Keep: seconds(h.cfg.Keep - now.Sub(a.since))}
		if !a.free && h.beaten&(1<<a.player) == 0 {
			w.Wait = max(1, seconds(h.cfg.Wait-a.spent))
		}
		if p := a.peer; p != nil && h.tick > 0 {
			w.Back, w.Done = true, int(100*p.at/h.tick)
		}
		out = append(out, w)
	}
	return out
}

func seconds(d time.Duration) int { return max(0, int((d+time.Second-1)/time.Second)) }

// asks finds out whether the newcomer is who they say. It runs without h.mu.
func asks(p *peer, in *bufio.Reader, key []byte) bool {
	nonce := make([]byte, 32)
	rand.Read(nonce)
	if len(key) != ed25519.PublicKeySize {
		return false
	}
	p.w.send(message(msgAsk, nonce))
	kind, b, err := readMessage(in, maxHello)
	return err == nil && kind == msgProof && ed25519.Verify(key, proves(nonce), b)
}

// comeBack gives p their place again, or says why not. later: they may ask again.
func (h *Host) comeBack(p *peer, who hello) (refused string, later bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case who.Version != Version || who.Check != h.cfg.Check:
		return otherVersion(who.Version), false
	case h.phase == isOver:
		return "The match is over here.", true
	case h.phase == inLobby || h.start == nil:
		return "That match is over.", false
	}
	member, at := 0, -1
	same := func(key []byte) bool { return len(key) > 0 && bytes.Equal(key, who.Key) }
	for _, pl := range h.start.Players {
		if !pl.AI && same(pl.Key) {
			member, at, p.player, p.name = pl.Member, pl.Slot, pl.ID, pl.Name
		}
	}
	for _, w := range h.start.Watchers {
		if same(w.Key) {
			member, p.name, p.watching = w.Member, w.Name, true
		}
	}
	old := h.member(member)
	switch {
	case member == 0:
		return "That match is over.", false // or another with the same code
	case old != nil && old.local:
		return "This is your own match.", true
	case h.over[member] || h.cfg.Keep <= 0 || old == nil && h.absent(member) == nil:
		return "Your place in the match is gone.", false
	case !h.past.whole(h.tick):
		return "The match has gone on for too long to come back to it.", false
	}
	if b := who.Back; h.lonely() {
		if b.Alone && (b.Have > h.tick || b.Have == h.tick && b.View < h.view) {
			return "The match goes on at yours.", true
		}
		if !b.Alone && h.missing() > 1 && time.Since(h.looking) > searchFor+10*time.Second && !p.watching {
			return "The host looks for the others.", true // who may all be with another one
		}
	}
	if old != nil { // the host hasn't noticed yet that this one is dead
		h.unseat(old)
		old.w.end()
		h.leaves(old)
	}
	a := h.absent(member)
	from := uint64(1)
	if b := who.Back; b.Have > 0 && b.Have <= h.tick && bytes.Equal(h.past.sum(b.Have), b.Sum) {
		from = b.Have + 1
	}
	p.key, p.member, p.behind, p.at, p.moved = who.Key, member, true, from-1, time.Now()
	if a.peer = p; p.watching {
		h.watch = append(h.watch, p)
	} else {
		h.slots[at] = slot{kind: SlotPlayer, who: p}
	}
	w := welcome{Start: *h.start, Member: member, From: from, Tick: h.tick, View: h.view, Code: h.code}
	w.Start.You = p.player
	for _, s := range h.slots {
		if s.who != nil && s.who.local {
			w.Host = s.who.member
		}
	}
	for _, pl := range h.start.Players {
		if h.over[pl.Member] {
			w.Gone = append(w.Gone, pl.Member)
		} else if !pl.AI && h.absent(pl.Member) != nil {
			w.Out = append(w.Out, pl.Member)
		}
	}
	h.cfg.Log("netplay: %s comes back at tick %d and gets the turns from %d on", p.name, h.tick, from)
	p.w.send(jsonMessage(msgWelcome, w))
	go h.feed(p, from)
	return "", false
}

// unseat takes p out of the match's places.
func (h *Host) unseat(p *peer) bool {
	for i := range h.slots {
		if h.slots[i].who == p {
			h.slots[i].who = nil
			return true
		}
	}
	n := len(h.watch)
	h.watch = slices.DeleteFunc(h.watch, func(o *peer) bool { return o == p })
	return len(h.watch) < n
}

// feed sends p the turns from tick on, until it has them all and gets the new
// ones like everybody. A few at a time, so that a slow connection has the time
// for them. It runs without h.mu.
func (h *Host) feed(p *peer, tick uint64) {
	for {
		for len(p.w.out) > 1 {
			select {
			case <-p.w.done:
				return
			case <-time.After(2 * time.Millisecond):
			}
		}
		h.mu.Lock()
		if h.phase == isOver || h.member(p.member) != p {
			h.mu.Unlock()
			return
		}
		if tick > h.tick {
			p.live = true
			h.tellOne(p, jsonMessage(msgHeirs, h.next))
			h.tellOne(p, jsonMessage(msgStatus, h.told))
			h.mu.Unlock()
			return
		}
		past, last := h.past, h.tick // turns are only added, and never changed
		h.mu.Unlock()
		m, next := past.pack(tick, last)
		if next == tick || !p.w.send(m) {
			p.w.end()
			return
		}
		tick = next
	}
}

// fold ends a host whose player has found the match with another one. Whoever is
// here looks for it too.
func (h *Host) fold() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.phase == isOver {
		return
	}
	h.phase, h.folded = isOver, true
	for _, p := range h.here() {
		p.w.end()
	}
	for _, l := range h.listen {
		l.Close()
	}
	close(h.done)
}

// Folded reports whether the match is with another host now.
func (h *Host) Folded() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.folded
}

// ---------------------------------------------------------------- a player

// Away is a player whose connection broke and whose place is kept.
type Away struct {
	Player protocol.PlayerID
	Name   string
	Wait   int  `json:",omitempty"` // seconds that the match still waits, 0 = it goes on
	Keep   int  // and that the place is kept
	Back   bool `json:",omitempty"` // they are there, and catch up
	Done   int  `json:",omitempty"` // how far that is, in percent
}

// Search is what this computer knows while it looks for a host.
type Search struct {
	Alone bool          // it is the host itself, and has lost everybody
	Left  time.Duration // until it gives up
	Tries int
}

// searching is a search for a host.
type searching struct {
	since time.Time
	why   error // what the player is told when it is in vain
	tries int
	runs  bool
}

// notNow is a host's refusal that may not be its last word.
type notNow struct{ why string }

func (e notNow) Error() string { return e.why }

var errNoHost = errors.New("the host doesn't answer")

// introduce tells a host at conn that this player comes back.
func introduce(conn net.Conn, cfg JoinConfig, back comeback) (*welcome, *bufio.Reader, error) {
	conn.SetDeadline(time.Now().Add(idleTimeout))
	pub, _ := cfg.Key.Public().(ed25519.PublicKey)
	if _, err := conn.Write(jsonMessage(msgHello, hello{Version: Version, Check: cfg.Check, Name: cfg.Name, Key: pub, Back: &back})); err != nil {
		return nil, nil, errNoHost
	}
	in := bufio.NewReader(conn)
	for {
		kind, b, err := readMessage(in, maxFromHost)
		if err != nil {
			return nil, nil, errNoHost
		}
		var why string
		switch kind {
		case msgAsk:
			if len(b) != 32 {
				return nil, nil, errNoHost
			}
			if _, err := conn.Write(message(msgProof, ed25519.Sign(cfg.Key, proves(b)))); err != nil {
				return nil, nil, errNoHost
			}
		case msgBye, msgNotNow:
			if json.Unmarshal(b, &why) != nil {
				return nil, nil, errNoHost
			}
			if kind == msgNotNow {
				return nil, nil, notNow{cleanText(why)}
			}
			return nil, nil, byeError{cleanText(why)}
		case msgWelcome:
			var w welcome
			if json.Unmarshal(b, &w) != nil || w.From != 1 && w.From != back.Have+1 || w.Tick < w.From-1 || len(w.Start.Settings) > maxSettings || w.Start.Check() != nil {
				return nil, nil, errNoHost
			}
			conn.SetDeadline(time.Time{})
			return &w, in, nil
		default:
			return nil, nil, errNoHost
		}
	}
}

// Rejoin comes back to a match at the host on conn that another run of the game
// was in: cfg.Key is the key from then. The Client's Started is the match to
// make, and its turns are all since the start. conn is closed with an error,
// which is one for the player; final says that there is no use in trying again.
func Rejoin(conn net.Conn, cfg JoinConfig) (c *Client, final bool, err error) {
	w, in, err := introduce(conn, cfg, comeback{})
	if err != nil {
		conn.Close()
		if errors.As(err, &byeError{}) {
			return nil, true, err
		}
		if errors.As(err, &notNow{}) {
			return nil, false, err
		}
		return nil, false, byeError{"The host doesn't answer."}
	}
	c = newClient(cfg)
	c.begun = &w.Start
	line := newWriter(conn)
	c.mu.Lock()
	c.welcome(w, line)
	c.rewound = false // there was nothing before
	c.mu.Unlock()
	go c.hear(conn, line, in)
	go c.watch()
	return c, false, nil
}

// strand is that this computer has lost the match, which goes on elsewhere or
// not: it looks for a host with its place, if it can. c.mu is held.
func (c *Client) strand(why error) {
	if c.cfg.Dial == nil || c.cfg.Keep <= 0 || c.begun == nil {
		c.finish(why)
		return
	}
	c.cfg.Log("netplay: this computer has lost the match at tick %d and looks for it", c.next-1)
	if c.line != nil {
		c.line.end()
		c.line = nil
	}
	c.lost, c.behind = nil, false
	c.unlinkAll()
	c.search = &searching{since: time.Now(), why: why}
	c.look()
}

func (c *Client) unlinkAll() {
	for m, l := range c.links {
		l.w.end()
		delete(c.links, m)
	}
	for m, t := range c.tries {
		t.stop()
		delete(c.tries, m)
	}
}

// look starts to look for a host, unless this computer does already. c.mu is held.
func (c *Client) look() {
	s := c.search
	if s == nil || s.runs || c.cfg.Dial == nil {
		return
	}
	s.runs = true
	ctx, stop := context.WithCancel(context.Background())
	go func() { // until the match is over here, or this isn't needed any more
		defer stop()
		t := time.NewTicker(50 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-c.ended:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				c.mu.Lock()
				on := c.search == s
				c.mu.Unlock()
				if !on {
					return
				}
			}
		}
	}()
	go func() {
		defer stop()
		for ctx.Err() == nil {
			began := time.Now()
			if c.tryBack(ctx, s) {
				return
			}
			pause := max(pace.search-time.Since(began), pace.search/4)
			select {
			case <-time.After(pause):
			case <-ctx.Done():
			}
		}
	}()
}

// tryBack looks once, and reports whether that is the end of the search.
func (c *Client) tryBack(ctx context.Context, s *searching) bool {
	c.mu.Lock()
	if c.search != s {
		c.mu.Unlock()
		return true
	}
	s.tries++
	code := c.lobby.Code
	c.mu.Unlock()
	dctx, stop := context.WithTimeout(ctx, searchFor)
	defer stop()
	conn, err := c.cfg.Dial(dctx, code)
	if err != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if ctx.Err() == nil {
			c.cfg.Log("netplay: no host yet: %v", err)
			if c.search == s && s.why == nil && c.line != nil {
				c.line.send(message(msgLooked, nil)) // this computer's own host
			}
		}
		return c.search != s
	}
	c.mu.Lock()
	if c.search != s {
		c.mu.Unlock()
		conn.Close()
		return true
	}
	// Nothing new comes in while there is no host, or only from this computer's own, which stands still.
	back := comeback{Have: c.next - 1, Sum: c.past.sum(c.next - 1), Alone: s.why == nil, View: c.view}
	c.mu.Unlock()
	defer context.AfterFunc(ctx, func() { conn.SetDeadline(time.Now()) })()
	w, in, err := introduce(conn, c.cfg, back)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.search != s || err != nil || w.From > 1 && w.From != c.next {
		conn.Close()
		if err != nil {
			c.cfg.Log("netplay: a host, but: %v", err)
		}
		if bye := (byeError{}); c.search == s && errors.As(err, &bye) {
			if c.search = nil; s.why != nil {
				c.finish(bye)
			}
			return true
		}
		return c.search != s
	}
	old, own := c.line, c.cfg.Own
	if c.leads != nil {
		own = c.leads
	}
	line := newWriter(conn)
	c.welcome(w, line)
	if old != nil {
		old.end()
	}
	if s.why == nil && own != nil {
		go own.fold()
	}
	go c.hear(conn, line, in)
	return true
}

// welcome is the word of the host at line, who gives this player their place
// again. c.mu is held.
func (c *Client) welcome(w *welcome, line *writer) {
	c.unlinkAll()
	c.line, c.lost, c.leads, c.search, c.heardAt = line, nil, nil, nil, time.Now()
	c.view, c.host, c.me = w.View, w.Host, w.Member
	c.heirs, c.status, c.behind = heirs{}, Status{}, true
	clear(c.out)
	clear(c.over)
	c.lobby.Settings, c.lobby.Code, c.lobby.View = c.begun.Settings, w.Code, w.View
	for _, p := range c.begun.Players {
		c.names[p.Member] = p.Name
	}
	for _, m := range w.Out {
		c.out[m] = m != w.Member
	}
	for _, m := range w.Gone {
		c.out[m], c.over[m] = true, true
	}
	if w.From != c.next {
		c.turns, c.past, c.pending, c.states = nil, history{}, nil, nil
		c.next, c.at, c.loaded, c.rewound = 1, 0, false, true
	}
	c.owing, c.owed, c.replay = true, w.Tick, w.From == 1 && w.Tick > 0
	if c.loaded {
		line.send(message(msgLoaded, nil))
		line.send(message(msgAt, binary.AppendUvarint(nil, c.at)))
	}
	c.settleOrders()
}

// tookPast is msgPast. c.mu is held.
func (c *Client) tookPast(b []byte) error {
	if c.begun == nil || !c.behind {
		return errors.New("turns that nobody asked for")
	}
	return unpack(b, func(t []byte) error {
		tick, cmds, err := readTurn(t)
		if err != nil {
			return err
		}
		if tick != c.next {
			return errors.New("a turn out of turn")
		}
		c.addTurn(t, cmds)
		return nil
	})
}

// Rewound reports whether the match has to be made again and played from its
// first turn: this computer has played something else than the others. Until
// Rewind there are no turns.
func (c *Client) Rewound() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rewound
}

// Rewind is that the application is ready for that.
func (c *Client) Rewind() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rewound = false
}

// Behind reports how many turns there are to play before this player is back in
// the match. ok is false while they are in it.
func (c *Client) Behind() (at, of uint64, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at, max(c.owed, c.next-1), c.behind
}

// Search reports whether this computer looks for a host.
func (c *Client) Search() (Search, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.search
	if s == nil {
		return Search{}, false
	}
	return Search{Alone: s.why == nil, Left: max(0, c.cfg.Keep-time.Since(s.since)), Tries: s.tries}, true
}

// Beaten tells the host on this computer whose armies are gone, a bit for each
// player, so that nobody waits for one of them. all: the match is decided.
func (c *Client) Beaten(who uint16, all bool) {
	if all {
		who = 1<<(MaxPlayers+1) - 1
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if who != c.beaten {
		c.beaten = who
		c.tellBeaten()
	}
}

func (c *Client) tellBeaten() {
	if c.line != nil && c.me == c.host {
		c.line.send(message(msgBeaten, binary.AppendUvarint(nil, uint64(c.beaten))))
	}
}
