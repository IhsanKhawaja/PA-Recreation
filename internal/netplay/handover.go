package netplay

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// When the host is gone, one of the guests takes its place and the match goes
// on. Every computer plays the whole match anyway; what goes with the host is
// the clock, the connections and the last orders on their way.
//
// The connections are made beforehand (links.go), and the host says in which
// order the guests take its place: first who has a connection with the most of
// the others. A guest that has lost the host takes nothing more from it and
// tells the others how far it got (peerState). The first in the order who is
// still there is the heir. The others send it the turns it hasn't got, so that
// nobody has played one that isn't in the match any more. When it has heard
// from all of them it starts a Host where the old one stopped, and tells them
// (takeover). Those who are missing then give up, as somebody who leaves does.
// Orders that no turn had yet are sent again.

// pace is how long everything takes. Only tests change it.
var pace = struct{ beat, alive, quiet, gather, patience, giveUp, again, search, alone time.Duration }{
	beat:     time.Second,      // between two words to the other guests
	alive:    5 * time.Second,  // one who hasn't said anything for so long isn't counted on
	quiet:    10 * time.Second, // from the host: it is gone, if all the guests say the same. Alone a guest waits for idleTimeout.
	gather:   8 * time.Second,  // the heir waits so long for the others
	patience: 20 * time.Second, // while one of them still hears the old host
	giveUp:   30 * time.Second, // without a new host
	again:    15 * time.Second, // before a connection between two guests is tried again
	search:   3 * time.Second,  // from one try to find the match's host to the next
	alone:    20 * time.Second, // before who finds none becomes one
}

// heirs is who takes the host's place, first the first, by member.
type heirs struct {
	Serial int // the newest counts
	Order  []int
}

// peerState is what guests tell each other every second.
type peerState struct {
	View   int           // how many hosts there have been before this one
	Lost   bool          // it has lost the host
	Bye    bool          // which said goodbye
	Quiet  time.Duration // since it heard from the host
	Have   uint64        // the last turn it got
	At     uint64        // and played
	Begun  bool
	Follow int // the member it takes for the heir, once it has lost the host
	Heirs  heirs
}

// takeover is the new host's first word.
type takeover struct {
	View  int
	Host  int // its member
	Tick  uint64
	Begun bool
}

// loss is what a guest knows about a host that is gone.
type loss struct {
	at       time.Time
	bye      bool // it said goodbye
	follow   int
	turned   time.Time // since when
	followed []int     // that and the ones before
	moved    time.Time // since when others go on
}

// Trouble is what is wrong with the connection to the host.
type Trouble struct {
	Host  string        // its player's name
	Quiet time.Duration // since anything came from it
	Gone  bool          // it has left, or that was too long: somebody takes its place
	Next  string        // who does, or would; "" if nobody can
	You   bool          // that is this player
	In    time.Duration // how long until they do, while the host isn't Gone
}

// Successor is who has taken the host's place.
type Successor struct {
	Name string
	You  bool
}

// Trouble reports what is wrong with the connection to the host, if something is.
func (c *Client) Trouble() (Trouble, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil || c.me == c.host || c.line == nil && c.lost == nil {
		return Trouble{}, false
	}
	now := time.Now()
	t := Trouble{Host: c.names[c.host], Quiet: now.Sub(c.heardAt), Gone: c.lost != nil}
	if !t.Gone && t.Quiet < min(2*beatEvery, pace.quiet/2) {
		return Trouble{}, false
	}
	if next := c.heir(now); next != 0 && (next == c.me || len(c.guests()) > 1) {
		t.Next, t.You = c.names[next], next == c.me
	}
	if t.In = idleTimeout; len(c.guests()) > 1 {
		t.In = pace.quiet
	}
	t.In = max(0, t.In-t.Quiet)
	return t, true
}

// Successor is news once: somebody has taken the host's place.
func (c *Client) Successor() (Successor, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.moved == nil {
		return Successor{}, false
	}
	n := *c.moved
	c.moved = nil
	return n, true
}

// Host is the host's side of the match if this computer has taken it over.
// Whoever closes the Client closes it first.
func (c *Client) Host() *Host {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.leads
}

// ---------------------------------------------------------------- a guest; c.mu is held

// guests are the members who are in the match besides the host, this one too.
func (c *Client) guests() (out []int) {
	if c.begun != nil {
		for _, p := range c.begun.Players {
			if !p.AI && p.Member != c.host && !c.out[p.Member] {
				out = append(out, p.Member)
			}
		}
		return out
	}
	for _, s := range c.lobby.Slots {
		if s.Kind == SlotPlayer && s.Member != c.host {
			out = append(out, s.Member)
		}
	}
	return out
}

// heir is the first in line who is still there, 0 for nobody.
func (c *Client) heir(now time.Time) int {
	in := c.guests()
	slices.Sort(in)
	for _, m := range append(slices.Clone(c.heirs.Order), in...) { // the host may not have said yet
		if l := c.links[m]; slices.Contains(in, m) && (m == c.me || l != nil && now.Sub(l.heard) < pace.alive && !l.idle && !(l.knows && l.told.View != c.view)) {
			return m
		}
	}
	return 0
}

// lose is that the host is gone. From here on nothing that it sent counts.
func (c *Client) lose(bye bool) {
	if c.lost != nil || c.err != nil || c.line == nil {
		return
	}
	if c.me == c.host { // it is this computer
		c.finish(errLostHost)
		return
	}
	last := bye && c.next > c.owed && len(c.guests()) == 1 // there is nobody else to look for
	if c.hasAll() {
		c.finish(errSeen)
		return
	}
	if c.behind && !last || c.watching && c.begun != nil { // it can't take over, nor wait for who does
		c.strand(errLostHost)
		return
	}
	c.cfg.Log("netplay: %s is gone at tick %d, goodbye %v, last heard %v ago", c.names[c.host], c.next-1, bye, time.Since(c.heardAt).Round(time.Millisecond))
	c.line.end()
	c.line = nil
	c.lost = &loss{at: time.Now(), bye: bye}
	for _, t := range c.tries { // the notes went through the host
		t.stop()
	}
	c.settle(time.Now())
}

// quiet reports whether the host has been silent for too long, and for the others as well.
func (c *Client) quiet(now time.Time) bool {
	if c.lost != nil || c.line == nil || now.Sub(c.heardAt) < pace.quiet {
		return false
	}
	n := 0
	for _, l := range c.links {
		if now.Sub(l.heard) >= pace.alive {
			continue
		}
		if t := l.told; !l.knows || t.View != c.view || !t.Lost && t.Quiet < pace.quiet*3/4 {
			return false
		}
		n++
	}
	return n > 0
}

var (
	errLostHost = byeError{"The connection to the host was lost."}
	errNoWay    = byeError{"The others play on with a new host, but your connection doesn't reach it."}
	errNobody   = byeError{"The host has left, and your connection doesn't reach the other players."}
)

// settle goes on with the search for a new host, as far as it gets now.
func (c *Client) settle(now time.Time) {
	s := c.lost
	if s == nil || c.err != nil || c.leads != nil {
		return
	}
	in, first := c.guests(), c.heir(now)
	if first != s.follow {
		s.follow, s.turned, s.followed = first, now, append(s.followed, first)
		defer c.tellPeers(now)
	}
	since := now.Sub(s.at)
	moved, here, hears := false, false, false
	for _, l := range c.links {
		hears = hears || l.knows && !l.told.Lost && l.told.View == c.view
		moved = moved || l.knows && l.told.View == c.view+1
		here = here || l.knows && l.told.View == c.view && now.Sub(l.heard) < pace.alive
	}
	if !moved || here { // one alone may say anything
		s.moved = time.Time{}
	} else if s.moved.IsZero() {
		s.moved = now
	}
	switch {
	case !s.moved.IsZero() && now.Sub(s.moved) > 3*pace.beat:
		c.strand(errNoWay)
		return
	case since > pace.giveUp:
		c.strand(errLostHost)
		return
	case first == 0:
		return
	case first != c.me:
		l := c.links[first]
		if c.supply(l); now.Sub(s.turned) > pace.gather+3*pace.beat && !hears {
			l.idle = true // it is there, but does nothing about it: the next one
			c.settle(now)
		}
		return
	}

	// This computer is the heir, once it knows about the others.
	have := c.next - 1
	waiting := false
	hears = false
	var group []*link
	for _, l := range c.links {
		if now.Sub(l.heard) >= pace.alive {
			continue
		}
		t := l.told
		switch {
		case l.knows && t.View != c.view:
		case !l.knows, t.Follow != c.me, t.Have > have, t.Begun && c.begun == nil:
			waiting = true
			hears = hears || l.knows && !t.Lost
		case t.Have+uint64(len(c.past.turns)) < have: // more turns ago than there are
		default:
			group = append(group, l)
			s.bye = s.bye || t.Bye
		}
	}
	if waiting && (now.Sub(s.turned) < pace.gather || hears && !s.bye && since < pace.patience) {
		return
	}
	if hears && !s.bye {
		c.strand(errLostHost)
		return
	}
	n := 1 + len(group)
	if n == 1 && moved {
		return // for a moment: the new host may be about to say so
	}
	switch {
	case len(in) == 1: // there is nobody else
	case s.bye && (n > 1 || len(c.heirs.Order) > 0 && c.heirs.Order[0] == c.me):
	case s.bye:
		c.strand(errNobody)
		return
	case n > 1 && (2*n > len(in) || 2*n == len(in) && len(c.heirs.Order) > 0 && c.heirs.Order[0] == c.me):
	default: // fewer than half: it is more likely this computer that has lost the others
		c.strand(errLostHost)
		return
	}
	c.lead(group, now)
}

// supply gives the heir what it hasn't got.
func (c *Client) supply(l *link) {
	if !l.knows || !l.told.Lost || l.told.View != c.view {
		return
	}
	if c.begun != nil && !l.told.Begun && !l.start {
		l.start = true
		l.w.send(jsonMessage(msgStart, *c.begun))
	}
	for tick := max(l.told.Have, l.sent) + 1; tick < c.next; tick++ {
		b := c.turn(tick)
		if b == nil {
			return
		}
		l.w.send(message(msgTurn, b))
		l.sent = tick
	}
}

// turn is a turn from before, as it came, or nil.
func (c *Client) turn(tick uint64) []byte { return c.past.at(tick) }

// keptTurns is how many turns a computer keeps for others who haven't got them
// even when all of them are too much (maxPast): more than the clock lets anybody fall behind.
const keptTurns = 4 * maxLead

// lead makes this computer the host of the group.
func (c *Client) lead(group []*link, now time.Time) {
	a, b := within()
	h := &Host{cfg: HostConfig{Check: c.cfg.Check, Settings: c.lobby.Settings, Interval: c.cfg.Interval, Log: c.cfg.Log,
		Keep: c.cfg.Keep, Wait: c.cfg.Wait, Watchers: c.lobby.Seats, Delay: c.lobby.Delay}, done: make(chan struct{}),
		hashes: map[uint64]uint64{}, over: maps.Clone(c.over), spent: map[int]time.Duration{}, key: c.cfg.Key, looked: now, beaten: c.beaten, ends: c.ends, settings: c.lobby.Settings, code: c.lobby.Code, members: (c.view + 1) << 10, view: c.view + 1, started: now}
	if h.cfg.Interval <= 0 {
		h.cfg.Interval = DefaultInterval
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	peers := map[int]*peer{c.me: newPeer(newWriter(a), c.names[c.me])}
	if c.cfg.Dial == nil {
		h.cfg.Keep = 0 // nobody can find this computer either
	}
	me := peers[c.me]
	me.local, me.ready, me.member, me.at, me.moved = true, true, c.me, c.at, now
	for _, l := range group {
		p := newPeer(l.w, c.names[l.member])
		p.member, p.at, p.moved = l.member, min(l.told.At, c.next-1), now
		peers[l.member], l.peer, l.host = p, p, h
	}
	t := takeover{View: c.view + 1, Host: c.me, Tick: c.next - 1, Begun: c.begun != nil}
	var left []Left
	if t.Begun {
		start := *c.begun
		h.cfg.Watchers, h.cfg.Delay = start.Seats, start.Delay
		h.phase, h.tick, h.settings, h.start, h.past = inMatch, t.Tick, c.begun.Settings, &start, c.past
		h.past.turns, h.past.sums = slices.Clone(c.past.turns), slices.Clone(c.past.sums)
		for i := range h.slots {
			h.slots[i].kind = SlotClosed
		}
		for _, p := range c.begun.Players {
			who := peers[p.Member]
			switch {
			case p.AI:
				h.slots[p.Slot].kind = SlotAI
			case who != nil:
				who.player, who.key = p.ID, p.Key
				h.slots[p.Slot] = slot{kind: SlotPlayer, who: who}
				if c.status.Paused == who.name {
					h.paused = who.name
				}
			case h.cfg.Keep > 0 && !h.over[p.Member] && !(p.Member == c.host && c.lost.bye) && h.beaten&1 == 0:
				h.away = append(h.away, &absent{member: p.Member, player: p.ID, name: p.Name, since: now})
				if !c.out[p.Member] {
					left = append(left, Left{Player: p.ID, Name: p.Name, Why: whyCut, Away: true})
				}
			default: // also those who left before: the old host may not have got to it
				h.over[p.Member] = true
				h.gone = append(h.gone, protocol.Command{Player: p.ID, Kind: protocol.CmdSurrender})
				if !c.out[p.Member] {
					why := "couldn't be reached by the new host"
					if p.Member == c.host && c.lost.bye {
						why = "left"
					} else if p.Member == c.host {
						why = whyCut
					}
					left = append(left, Left{Player: p.ID, Name: p.Name, Why: why})
				}
			}
		}
		for _, w := range c.begun.Watchers { // they have a connection with nobody else
			if h.cfg.Keep > 0 && !h.over[w.Member] {
				h.away = append(h.away, &absent{member: w.Member, name: w.Name, since: now})
			}
		}
	} else {
		at := c.lobby.You
		for i, s := range c.lobby.Slots {
			if h.slots[i].kind = s.Kind; s.Kind == SlotPlayer {
				if h.slots[i].kind = SlotOpen; peers[s.Member] != nil {
					h.slots[i] = slot{kind: SlotPlayer, who: peers[s.Member]}
				}
			}
		}
		h.slots[at], h.slots[0] = slot{kind: SlotOpen}, slot{kind: SlotPlayer, who: me} // the host's place
		if c.cfg.Moved != nil && at != 0 {
			if m := c.cfg.Moved(h.settings, at); len(m) <= maxSettings {
				h.settings = m
			}
		}
	}
	for _, p := range peers {
		from := t.Tick
		for _, l := range group {
			if l.peer != p {
				continue
			}
			if from = l.told.Have; t.Begun && !l.told.Begun {
				s := *c.begun
				s.You = p.player
				p.w.send(jsonMessage(msgStart, s))
			}
		}
		p.w.send(jsonMessage(msgTakeover, t))
		for tick := from + 1; tick <= t.Tick; tick++ {
			p.w.send(message(msgTurn, c.turn(tick)))
		}
	}
	h.tellLobby()
	h.inherit()
	for _, l := range left {
		h.tellLeft(l)
	}
	h.cfg.Log("netplay: %s is the host now, with %d others, from tick %d", me.name, len(group), t.Tick)

	c.leads = h
	c.view++ // for those who aren't in the group; the Client itself gets its takeover like the others
	c.tellPeers(now)
	c.view--
	for m, l := range c.links {
		if delete(c.links, m); l.peer == nil {
			l.w.end()
		}
	}
	go h.clock()
	go h.hear(me, a, bufio.NewReader(a))
	go c.hear(b, newWriter(b), bufio.NewReader(b))
}

// takenOver is the word of the new host at w, member from.
func (c *Client) takenOver(w *writer, from int, b []byte) error {
	var t takeover
	if err := json.Unmarshal(b, &t); err != nil {
		return err
	}
	if c.lost == nil || t.View != c.view+1 || t.Host != from || c.leads != nil && t.Host != c.me {
		return errors.New("nobody was looking for a new host")
	}
	if t.Begun != (c.begun != nil) || c.next-1 > t.Tick {
		return fmt.Errorf("the new host is at tick %d, this computer at %d", t.Tick, c.next-1)
	}
	delete(c.links, t.Host)
	c.line, c.lost, c.view, c.host, c.heardAt = w, nil, t.View, t.Host, time.Now()
	c.heirs, c.status, c.behind, c.replay = heirs{}, Status{}, false, false
	c.moved = &Successor{Name: c.names[t.Host], You: t.Host == c.me}
	if c.loaded {
		w.send(message(msgLoaded, nil))
	}
	if c.begun != nil {
		w.send(message(msgAt, binary.AppendUvarint(nil, c.at)))
		for _, s := range c.states {
			w.send(s)
		}
	}
	c.owing, c.owed = true, t.Tick
	c.settleOrders()
	c.tellLinks()
	c.tellBeaten()
	return nil
}

// settleOrders sends what no turn had, once all the old host's turns are there.
func (c *Client) settleOrders() {
	if !c.owing || c.line == nil || c.next <= c.owed {
		return
	}
	c.owing = false
	for _, m := range orderMessages(c.pending) {
		c.line.send(m)
	}
}

// ---------------------------------------------------------------- the host

// inherit tells the guests who takes the host's place, if that has changed.
func (h *Host) inherit() {
	if h.phase == isOver {
		return
	}
	n := map[int]int{}
	var order []int
	for _, s := range h.slots {
		if p := s.who; p != nil && !p.local && !p.behind {
			order = append(order, p.member)
			for _, m := range p.links {
				if h.linked(p, h.member(m)) {
					n[p.member]++
				}
			}
		}
	}
	slices.SortFunc(order, func(a, b int) int {
		if n[a] != n[b] {
			return n[b] - n[a]
		}
		return a - b
	})
	if slices.Equal(order, h.next.Order) {
		return
	}
	h.next = heirs{Serial: h.next.Serial + 1, Order: order}
	h.tell(jsonMessage(msgHeirs, h.next))
}

// linked reports whether a and b both say that they have a connection.
func (h *Host) linked(a, b *peer) bool {
	return a != nil && b != nil && slices.Contains(a.links, b.member) && slices.Contains(b.links, a.member)
}

// Heir is who takes over when the host leaves now, "" for nobody, and who
// can't go along because they have no connection with them.
func (h *Host) Heir() (name string, without []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.next.Order) == 0 {
		return "", nil
	}
	first := h.member(h.next.Order[0])
	if first == nil {
		return "", nil
	}
	for _, m := range h.next.Order[1:] {
		if p := h.member(m); p != nil && !h.linked(first, p) {
			without = append(without, p.name)
		}
	}
	return first.name, without
}

// SetCode is what others can join the lobby by. The guests know it too, for
// one who takes the host's place.
func (h *Host) SetCode(code string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if code != "" && len(code) < 100 && h.code != code {
		h.code = code
		h.tellLobby()
	}
}
