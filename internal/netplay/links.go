package netplay

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"time"
)

// The guests' connections with each other. Nothing of the match goes over
// them until the host is gone (handover.go). Two guests make theirs as soon as
// both are in the lobby, and pass the notes that this takes through the host.

// Reach connects this guest with another one. Both sides call it, one of them
// with lead. send gives the other a note, and recv has the other's.
type Reach func(ctx context.Context, lead bool, send func(note []byte), recv <-chan []byte) (net.Conn, error)

// note is what one guest tells another through the host.
type note struct {
	Member int // the receiver's, and from the host on the sender's
	Try    int // which of their tries it is about
	Body   []byte
}

const (
	maxNotes = 300              // in a minute from one guest
	reachFor = 40 * time.Second // the longest that a try takes
)

// link is a connection with another guest.
type link struct {
	member int
	conn   net.Conn
	w      *writer
	heard  time.Time
	told   peerState
	knows  bool   // told is something
	sent   uint64 // the last turn that it got from here
	start  bool   // and whether the start
	idle   bool   // it should have taken the host's place, and didn't
	peer   *peer  // set once this computer is the host, and it a guest
	host   *Host  // and that host
}

// try is a connection being made.
type try struct {
	id   int
	in   chan []byte
	stop context.CancelFunc
}

// watch looks after the connections until the match is over here.
func (c *Client) watch() {
	t := time.NewTicker(pace.beat / 4)
	defer t.Stop()
	for {
		select {
		case <-c.ended:
			return
		case <-t.C:
		}
		now := time.Now()
		c.mu.Lock()
		if c.quiet(now) {
			c.lose(false)
		}
		if c.lost != nil {
			c.settle(now)
		}
		if s := c.search; s != nil && s.why != nil && now.Sub(s.since) > c.cfg.Keep {
			c.finish(s.why)
		}
		if now.Sub(c.beat) >= pace.beat {
			c.tellPeers(now)
		}
		if c.line != nil && c.me != c.host && c.cfg.Reach != nil && !c.watching && !c.behind {
			c.reachOut(now)
		}
		c.mu.Unlock()
	}
}

// tellPeers tells the other guests how it stands.
func (c *Client) tellPeers(now time.Time) {
	c.beat = now
	if len(c.links) == 0 {
		return
	}
	s := peerState{View: c.view, Have: c.next - 1, At: c.at, Begun: c.begun != nil, Heirs: c.heirs, Quiet: now.Sub(c.heardAt)}
	if c.lost != nil {
		s.Lost, s.Bye, s.Follow = true, c.lost.bye, c.lost.follow
	}
	b := jsonMessage(msgPeer, s)
	for _, l := range c.links {
		l.w.send(b)
	}
}

// meshMost is how many guests connect with all the others. Any more connect only with the
// first so many, one of whom takes the host's place: 31 guests would need 465 connections
// with each other, and have 212 this way.
const meshMost = 8

// needs reports whether this guest needs a connection with member m.
func (c *Client) needs(m int) bool {
	before := 0 // the guests who came before both
	for _, g := range c.guests() {
		if g < min(m, c.me) {
			before++
		}
	}
	return before < meshMost
}

// reachOut starts the connections that are missing. Of two guests the one who
// came first leads.
func (c *Client) reachOut(now time.Time) {
	for _, m := range c.guests() {
		if m <= c.me || !c.needs(m) || c.links[m] != nil || c.tries[m] != nil || now.Before(c.again[m]) {
			continue
		}
		c.tryNo++
		c.try(m, c.tryNo, true)
	}
}

// try makes the connection with member m.
func (c *Client) try(m, id int, lead bool) *try {
	ctx, stop := context.WithTimeout(context.Background(), reachFor)
	t := &try{id: id, in: make(chan []byte, 4), stop: stop}
	c.tries[m] = t
	line := c.line
	go func() {
		defer stop()
		conn, err := c.cfg.Reach(ctx, lead, func(b []byte) { line.send(jsonMessage(msgNote, note{Member: m, Try: id, Body: b})) }, t.in)
		now := time.Now()
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.tries[m] == t {
			delete(c.tries, m)
			c.again[m] = now.Add(pace.again)
		} else if err == nil {
			err = errors.New("too late")
		}
		if err == nil && (c.err != nil || c.lost != nil || c.leads != nil || !slices.Contains(c.guests(), m)) {
			err = errors.New("nobody needs it any more")
		}
		if err != nil {
			c.cfg.Log("netplay: no connection with %s: %v", c.names[m], err)
			if conn != nil {
				conn.Close()
			}
			return
		}
		c.cfg.Log("netplay: connected with %s", c.names[m])
		if old := c.links[m]; old != nil {
			old.w.end()
		}
		l := &link{member: m, conn: conn, w: newWriter(conn), heard: now}
		c.links[m] = l
		go c.talk(l, bufio.NewReader(conn))
		c.tellPeers(now)
		c.tellLinks()
	}()
	return t
}

// noted is a note from another guest.
func (c *Client) noted(b []byte) error {
	var n note
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	if c.cfg.Reach == nil || c.watching || c.behind || c.line == nil || c.me == c.host || n.Member == c.me || !slices.Contains(c.guests(), n.Member) {
		return nil
	}
	t := c.tries[n.Member]
	if n.Member < c.me && (t == nil || t.id != n.Try) { // the other one leads
		if t != nil {
			t.stop()
		}
		t = c.try(n.Member, n.Try, false)
	}
	if t != nil && t.id == n.Try {
		select {
		case t.in <- n.Body:
		default:
		}
	}
	return nil
}

// tellLinks tells the host whom this guest is connected with.
func (c *Client) tellLinks() {
	if c.line == nil {
		return
	}
	l := []int{}
	for m := range c.links {
		l = append(l, m)
	}
	slices.Sort(l)
	c.line.send(jsonMessage(msgLinks, l))
}

// unlink is that l is over.
func (c *Client) unlink(l *link) {
	l.w.end()
	if c.links[l.member] == l {
		delete(c.links, l.member)
		c.tellLinks()
		if c.lost != nil {
			c.settle(time.Now())
		}
	}
}

// tidyLinks hangs up on those who aren't in the match any more.
func (c *Client) tidyLinks() {
	if c.lost != nil || len(c.links)+len(c.tries) == 0 {
		return
	}
	in := c.guests()
	for m, l := range c.links {
		if !slices.Contains(in, m) {
			delete(c.links, m)
			l.w.end()
		}
	}
	for m, t := range c.tries {
		if !slices.Contains(in, m) {
			delete(c.tries, m)
			t.stop()
		}
	}
}

// talk takes what comes over l: from another guest at first, later perhaps
// from the host, or from a guest of the host that this computer has become.
func (c *Client) talk(l *link, in *bufio.Reader) {
	for {
		l.conn.SetReadDeadline(time.Now().Add(idleTimeout))
		kind, b, err := readMessage(in, maxFromHost)
		c.mu.Lock()
		if p, h := l.peer, l.host; p != nil {
			c.mu.Unlock()
			if len(b) > maxToHost {
				err = errors.New("too long a message")
			}
			if !h.heard(p, kind, b, err) {
				return
			}
			continue
		}
		if c.line == l.w {
			c.mu.Unlock()
			if !c.heard(l.w, kind, b, err) {
				return
			}
			continue
		}
		if err == nil {
			l.heard = time.Now()
			err = c.fromPeer(l, kind, b)
		}
		if err != nil {
			c.unlink(l)
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
	}
}

// fromPeer acts on what another guest says.
func (c *Client) fromPeer(l *link, kind msgKind, b []byte) error {
	switch kind {
	case msgPeer:
		var s peerState
		if err := json.Unmarshal(b, &s); err != nil || len(s.Heirs.Order) > MaxPlayers {
			return errors.New("a word that can't be")
		}
		l.told, l.knows = s, true
		if s.View == c.view && s.Heirs.Serial > c.heirs.Serial {
			c.heirs = s.Heirs
		}
	case msgTurn:
		if tick, cmds, err := readTurn(b); err != nil {
			return err
		} else if len(c.turns) >= maxWaiting {
			return errors.New("too many turns")
		} else if c.lost != nil && c.begun != nil && tick == c.next {
			c.addTurn(b, cmds)
		}
	case msgStart:
		if c.lost == nil || c.begun != nil {
			return nil
		}
		if err := c.start(b); err != nil {
			return err
		}
	case msgTakeover:
		if c.lost == nil || !slices.Contains(c.lost.followed, l.member) {
			return errors.New("nobody asked for that")
		}
		return c.takenOver(l.w, l.member, b)
	default:
		return errors.New("a message that isn't for another guest")
	}
	if c.lost != nil {
		c.settle(time.Now())
	}
	return nil
}
