package netplay

import (
	"bufio"
	"bytes"
	"compress/flate"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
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
// nobody can take a place that isn't theirs, the other players included. The host
// shows the same way that it is one of the players, before its word counts: anybody
// who has the code can answer to it. Both sign what is true of this one connection
// only, so somebody between them can't pass a signature on.
//
// A host that has lost players can't tell whether they are gone or it is, or have a
// match of their own by now. It waits as for anybody, and its own player meanwhile
// looks for another host under the match's code (search). Of two hosts the one with
// more players keeps the match (standing). Who finds no host at all for a while
// becomes one, so that the others find somebody.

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
	proofTime = 5 * time.Second  // for who comes back to say who they are
	nonceSize = 32
)

// comeback is hello.Back: how far the player got before.
type comeback struct {
	Have  uint64    // the last turn it has
	Sum   []byte    // of all of them (history.sum)
	Nonce []byte    // for the host to sign
	Host  *standing `json:",omitempty"` // it is a host itself
}

// question is msgAsk.
type question struct {
	Nonce []byte // for the player to sign
	Key   []byte // the host's own player's
	Proof []byte // their signature
}

// standing is how much of the match a host has.
type standing struct {
	Here   int    // players
	Tick   uint64 // the last turn
	Still  bool   // it waits
	View   int
	Member int
}

// aLot is how many turns make a difference between hosts whose clocks run.
const aLot = 200

// over reports whether the match goes on at a rather than b. Both ends of a
// connection see the same numbers, but for a moment's turns.
func (a standing) over(b standing) bool {
	lead := int64(a.Tick) - int64(b.Tick)
	switch {
	case a.Here != b.Here:
		return a.Here > b.Here
	case a.Still && b.Still && lead != 0 || lead > aLot || lead < -aLot:
		return lead > 0
	case a.View != b.View:
		return a.View < b.View
	}
	return a.Member < b.Member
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

// proves is what a player signs to come back, and the host to be believed: who says it,
// both nonces, and the connection.
func proves(host bool, theirs, hosts, line []byte) []byte {
	b := []byte("orbitfall: this is the same player\n")
	if host {
		b = []byte("orbitfall: this is a host of the match\n")
	}
	for _, p := range [][]byte{theirs, hosts, line} {
		b = append(binary.AppendUvarint(b, uint64(len(p))), p...)
	}
	return b
}

// lineOf is a secret that only the two ends of c have, nil if c isn't encrypted.
func lineOf(c net.Conn) []byte {
	t, ok := c.(interface{ ConnectionState() tls.ConnectionState })
	if !ok {
		return nil
	}
	s := t.ConnectionState()
	b, err := s.ExportKeyingMaterial("EXPORTER-orbitfall-come-back", nil, 32)
	if err != nil {
		return []byte("no secret") // which is wrong at one end only when there is somebody between
	}
	return b
}

// history is the turns since the start, as they came.
type history struct {
	turns [][]byte
	first uint64 // the tick of the first that is still there; 0 = none yet
	size  int
	sums  [][sha256.Size]byte // of all turns up to each, also those that are gone
}

func (h *history) add(tick uint64, b []byte) {
	if h.first == 0 {
		h.first = tick
	}
	var last [sha256.Size]byte
	if n := len(h.sums); n > 0 {
		last = h.sums[n-1]
	}
	h.sums = append(h.sums, sha256.Sum256(append(last[:], b...)))
	h.turns = append(h.turns, b)
	if h.size += len(b); h.size > maxPast && len(h.turns) > keptTurns {
		cut := 0
		for ; h.size > maxPast/2 && len(h.turns)-cut > keptTurns; cut++ { // what is left does for watchers, who are behind
			h.size -= len(h.turns[cut])
		}
		h.turns, h.first = slices.Clone(h.turns[cut:]), h.first+uint64(cut)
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
	if tick < 1 || tick > uint64(len(h.sums)) {
		return nil
	}
	return h.sums[tick-1][:]
}

// after is from which turn on somebody needs them who has those up to have with this
// sum, 0 if they are gone.
func (h *history) after(have uint64, sum []byte, tick uint64) uint64 {
	switch {
	case have > 0 && have <= tick && bytes.Equal(h.sum(have), sum) && (have == tick || h.at(have+1) != nil):
		return have + 1
	case h.whole(tick):
		return 1
	}
	return 0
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
	h.tellLeft(Left{Player: a.player, Name: a.name, Why: why})
}

// waits looks after the absent and reports whether the match stands still for one.
func (h *Host) waits(now time.Time) bool {
	dt := min(now.Sub(h.looked), time.Second)
	h.looked = now
	if wait := time.Duration(0); h.vain && h.missing() > 0 && h.lonely() {
		for _, a := range h.away {
			wait = max(wait, now.Sub(a.since))
		}
		if wait > h.cfg.Keep { // that isn't a win
			h.alone = true
			h.tell(jsonMessage(msgBye, errLostHost.why))
			return true
		}
	}
	wait := false
	// It may as well be this computer that is cut off. Then only its player can say to play on.
	doubts := h.lonely() && (h.view > 0 || h.missing() > 1)
	for _, a := range slices.Clone(h.away) {
		if p := a.peer; p != nil {
			to := h.tick
			if p.watching {
				to = h.shown()
			}
			if p.live && p.loaded && p.at+easyLead >= to {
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
	h.vain = h.vain && a.player == 0
	a.peer.behind = false
	h.cfg.Log("netplay: %s is back at tick %d, after %v", a.name, h.tick, time.Since(a.since).Round(time.Millisecond))
	if a.player != 0 {
		h.tellLeft(Left{Player: a.player, Name: a.name, Why: "is back", Back: true})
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

// asks finds out whether the newcomer at c is who they say, and tells them who the host is.
// It runs without h.mu.
func (h *Host) asks(p *peer, c net.Conn, in *bufio.Reader, who hello) bool {
	if len(who.Key) != ed25519.PublicKeySize || len(who.Back.Nonce) != nonceSize {
		return false
	}
	h.mu.Lock()
	key := h.key
	h.mu.Unlock()
	q, line := question{Nonce: make([]byte, nonceSize)}, lineOf(c)
	rand.Read(q.Nonce)
	if len(key) == ed25519.PrivateKeySize {
		q.Key = key[ed25519.PrivateKeySize-ed25519.PublicKeySize:]
		q.Proof = ed25519.Sign(key, proves(true, who.Back.Nonce, q.Nonce, line))
	}
	p.w.send(jsonMessage(msgAsk, q))
	kind, b, err := readMessage(in, maxHello)
	return err == nil && kind == msgProof && ed25519.Verify(who.Key, proves(false, who.Back.Nonce, q.Nonce, line), b)
}

// standing is this host's. h.mu is held.
func (h *Host) standing() standing {
	s := standing{Tick: h.tick, Still: h.told.Alone, View: h.view}
	for _, sl := range h.slots {
		if p := sl.who; p != nil && !p.behind {
			if s.Here++; p.local {
				s.Member = p.member
			}
		}
	}
	return s
}

// apart reports whether there are players who may have a match of their own by now.
func (h *Host) apart() bool {
	return slices.ContainsFunc(h.away, func(a *absent) bool { return a.player != 0 && a.peer == nil })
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
	if who.Watch && h.cfg.Keep > 0 && old == nil && (member == 0 || p.watching && h.absent(member) == nil) { // the last host knew them, or their place was needed
		if why := h.seat(p); why != "" {
			return why, false
		}
		member = p.member
	}
	switch {
	case member == 0:
		return "That match is over.", false // or another with the same code
	case old != nil && old.local:
		return "This is your own match.", true
	case h.over[member] || h.cfg.Keep <= 0 || old == nil && h.absent(member) == nil:
		return "Your place in the match is gone.", false
	}
	b := who.Back
	switch {
	case b.Host != nil && b.Host.over(h.standing()):
		return "The match goes on at yours.", true
	case b.Host == nil && h.told.Alone && h.lonely() && h.missing() > 1 && time.Since(h.looking) > searchFor+10*time.Second && !p.watching:
		return "The host looks for the others.", true // who may all be with another one
	}
	from := h.past.after(b.Have, b.Sum, h.tick)
	if from == 0 {
		return "The match has gone on for too long to come back to it.", false
	}
	if old != nil { // the host hasn't noticed yet that this one is dead
		h.unseat(old)
		old.w.end()
		h.leaves(old)
	}
	if p.key, p.member = who.Key, member; !p.watching {
		h.slots[at] = slot{kind: SlotPlayer, who: p}
	}
	h.welcome(p, from)
	return "", false
}

// welcome gives p, who has the place of somebody absent, the match from turn from on.
func (h *Host) welcome(p *peer, from uint64) {
	h.absent(p.member).peer = p
	p.behind, p.sent, p.at, p.moved, p.fed = true, from-1, from-1, time.Now(), true
	w := welcome{Start: *h.start, Member: p.member, From: from, Tick: h.tick, View: h.view, Code: h.code}
	if p.watching {
		h.watch = append(h.watch, p)
		w.Tick = max(h.shown(), from-1)
	}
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
	if p.watching {
		p.w.send(h.live(h.decided()))
	}
	go h.feed(p)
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

// feed sends p the turns after p.sent, until it has them all, or all that a watcher
// may have, and gets the new ones like everybody. A few at a time, so that a slow
// connection has the time for them. It runs without h.mu.
func (h *Host) feed(p *peer) {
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
		past, from, last := h.past, p.sent+1, h.tick // turns are only added, and never changed
		if p.watching {
			last = h.shown()
		}
		if from > last {
			p.live, p.fed = true, false
			h.tellOne(p, jsonMessage(msgHeirs, h.next))
			h.tellOne(p, jsonMessage(msgStatus, h.told))
			h.mu.Unlock()
			return
		}
		h.mu.Unlock()
		m, next := past.pack(from, last)
		h.mu.Lock()
		if h.phase == isOver { // Close may have sent the rest already
			h.mu.Unlock()
			return
		}
		on := next > from && p.w.send(m)
		p.sent = next - 1
		h.mu.Unlock()
		if !on {
			p.w.end()
			return
		}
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
		if !p.local {
			p.w.send(message(msgMoved, nil))
		}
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
	why   error // what the player is told when it is in vain, nil for this computer's own host
	bye   bool  // the last host said goodbye
	tries int
	runs  bool
}

// notNow is a host's refusal that may not be its last word.
type notNow struct{ why string }

func (e notNow) Error() string { return e.why }

var (
	errNoHost   = errors.New("the host doesn't answer")
	errStranger = errors.New("somebody answers who isn't in the match")
)

// introduce tells a host at conn that this player comes back. with are the keys of the other
// players: whoever answers has to have one of them, or it isn't the host.
func introduce(conn net.Conn, cfg JoinConfig, with [][]byte, back comeback) (*welcome, *bufio.Reader, error) {
	conn.SetDeadline(time.Now().Add(idleTimeout))
	pub, _ := cfg.Key.Public().(ed25519.PublicKey)
	back.Nonce = make([]byte, nonceSize)
	rand.Read(back.Nonce)
	line, known := lineOf(conn), false
	if _, err := conn.Write(jsonMessage(msgHello, hello{Version: Version, Check: cfg.Check, Name: cfg.Name, Key: pub, Back: &back, Watch: cfg.Watch})); err != nil {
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
			var q question
			if json.Unmarshal(b, &q) != nil || len(q.Nonce) != nonceSize || len(q.Key) != ed25519.PublicKeySize || bytes.Equal(q.Key, pub) ||
				!slices.ContainsFunc(with, func(k []byte) bool { return bytes.Equal(k, q.Key) }) || !ed25519.Verify(q.Key, proves(true, back.Nonce, q.Nonce, line), q.Proof) {
				return nil, nil, errStranger
			}
			known = true
			if _, err := conn.Write(message(msgProof, ed25519.Sign(cfg.Key, proves(false, back.Nonce, q.Nonce, line)))); err != nil {
				return nil, nil, errNoHost
			}
		case msgBye, msgNotNow:
			if json.Unmarshal(b, &why) != nil {
				return nil, nil, errNoHost
			}
			if kind == msgNotNow || !known { // anybody can say no
				return nil, nil, notNow{cleanText(why)}
			}
			return nil, nil, byeError{cleanText(why)}
		case msgWelcome:
			var w welcome
			if !known || json.Unmarshal(b, &w) != nil || w.From != 1 && w.From != back.Have+1 || w.Tick < w.From-1 || len(w.Start.Settings) > maxSettings || w.Start.Check() != nil {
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
// was in: cfg.Key is the key from then, cfg.With are the others'. The Client's Started is the match to
// make, and its turns are all since the start. conn is closed with an error,
// which is one for the player; final says that there is no use in trying again.
func Rejoin(conn net.Conn, cfg JoinConfig) (c *Client, final bool, err error) {
	w, in, err := introduce(conn, cfg, cfg.With, comeback{})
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
	c.search = &searching{since: time.Now(), why: why, bye: c.lost != nil && c.lost.bye}
	c.lost, c.behind = nil, false
	c.unlinkAll()
	c.look()
}

// With is the public keys of the other players of the match, for JoinConfig.With.
func (c *Client) With() [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.with()
}

func (c *Client) with() (keys [][]byte) {
	if c.begun != nil {
		for _, p := range c.begun.Players {
			if !p.AI && p.ID != c.begun.You && len(p.Key) > 0 {
				keys = append(keys, p.Key)
			}
		}
	}
	return keys
}

// standIn makes this computer a host after it has looked for one in vain: maybe the last
// one's is off, and all the others look as well. If there is one after all, it keeps
// the match. The players do it one after the other, and only those who have everything.
// c.mu is held.
func (c *Client) standIn(s *searching) bool {
	if c.watching || c.begun == nil || c.over[c.me] || c.leads != nil || c.line != nil || !c.loaded || c.rewound || c.next <= c.owed || !c.past.whole(c.next-1) {
		return false
	}
	wait := pace.alone
	for _, p := range c.begun.Players {
		if p.Member < c.me && p.Member != c.host && !p.AI && !c.over[p.Member] {
			wait += pace.alone / 3
		}
	}
	if time.Since(s.since) < wait {
		return false
	}
	c.cfg.Log("netplay: nobody has the match")
	c.search, c.lost = nil, &loss{at: time.Now(), bye: s.bye}
	c.lead(nil, time.Now())
	c.leads.mu.Lock()
	c.leads.vain, c.leads.looking = true, time.Now()
	c.leads.mu.Unlock()
	return true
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
			if c.search == s && s.why != nil && c.standIn(s) {
				return true
			}
		}
		return c.search != s
	}
	c.mu.Lock()
	own := c.cfg.Own
	if c.leads != nil {
		own = c.leads
	}
	c.mu.Unlock()
	back := comeback{}
	if s.why == nil && own != nil {
		own.mu.Lock()
		st := own.standing()
		own.mu.Unlock()
		back.Host = &st
	}
	c.mu.Lock()
	if c.search != s {
		c.mu.Unlock()
		conn.Close()
		return true
	}
	back.Have, back.Sum = c.next-1, c.past.sum(c.next-1)
	with := c.with()
	c.mu.Unlock()
	defer context.AfterFunc(ctx, func() { conn.SetDeadline(time.Now()) })()
	cfg := c.cfg
	cfg.Watch = c.watching
	w, in, err := introduce(conn, cfg, with, back)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.search != s || err != nil || w.From > 1 && w.From != c.next { // the last: this computer's own host has played on meanwhile
		conn.Close()
		if err != nil {
			c.cfg.Log("netplay: a host, but: %v", err)
		}
		if bye := (byeError{}); c.search == s && errors.As(err, &bye) {
			if own != nil && s.why == nil {
				own.mu.Lock()
				if own.vain || own.view > 0 && own.standing().Here < 2 { // alone, while the match goes on there
					s.why = bye
				}
				own.mu.Unlock()
			}
			if c.search = nil; s.why != nil {
				c.finish(bye)
			}
			return true
		}
		if errors.Is(err, errStranger) && c.search == s && s.why != nil && c.standIn(s) {
			return true
		}
		return c.search != s
	}
	old := c.line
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
	c.watching = c.begun.You == 0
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
	if c.begun == nil || !c.behind && !c.watching {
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
	if s == nil || s.why == nil && !c.status.Alone { // the match goes on here, and it looks only to be sure
		return Search{}, false
	}
	return Search{Alone: s.why == nil, Left: max(0, c.cfg.Keep-time.Since(s.since)), Tries: s.tries}, true
}

// Beaten tells the host on this computer whose armies are gone, a bit for each
// player, so that nobody waits for one of them. all: the match is decided. ends are those
// with whom it would be, if they left now.
func (c *Client) Beaten(who uint16, all bool, ends uint16) {
	if all {
		who = 1<<(MaxPlayers+1) - 1
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if who != c.beaten || ends != c.ends {
		c.beaten, c.ends = who, ends
		c.tellBeaten()
	}
}

func (c *Client) tellBeaten() {
	if c.line != nil && c.me == c.host {
		c.line.send(message(msgBeaten, binary.AppendUvarint(binary.AppendUvarint(nil, uint64(c.beaten)), uint64(c.ends))))
	}
}
