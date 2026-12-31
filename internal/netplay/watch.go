package netplay

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Watching a match.
//
// A watcher plays the match on their own computer from the turns, like everybody, and
// sees all of it. So that they can't tell a player what the other side does, the host
// holds the turns back: a watcher gets one only when the match is Delay turns further.
// No change to the watcher's copy of the game gets at what it hasn't been sent. It is
// counted in turns and not in time, or a pause would let them catch up. What is said and who has
// left comes with the turn it belongs to.
//
// Once the match is decided there is nothing left to give away, and the players are about
// to leave. Then the watchers get all the rest at once (msgLive says that it is), and
// play it at the speed they were at. The same goes for when the last person who plays leaves.
//
// Whoever has the join code can also come once the match has begun (hello.Watch). They
// get the turns since the start, as somebody who comes back does.

const (
	// WatchDelay is how far behind the match watchers are unless the host says otherwise:
	// three minutes, as in League of Legends and Age of Empires II.
	WatchDelay = 3 * 60 * 20
	// MaxDelay is the most that a host can choose.
	MaxDelay = 10 * 60 * 20

	oneByOne  = 32  // turns that go to a watcher as they are; more are packed
	afterword = 100 // empty turns for them after the last player has left: the commander blows up
)

// SetWatching says how many may watch the match, and how many turns behind it they are.
// Whoever is one too many is sent away.
func (h *Host) SetWatching(seats, delay int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	seats, delay = max(0, min(seats, MaxWatchers)), max(0, min(delay, MaxDelay))
	if h.phase != inLobby || h.cfg.Watchers == seats && h.cfg.Delay == delay {
		return
	}
	h.cfg.Watchers, h.cfg.Delay = seats, delay
	for len(h.watch) > seats {
		h.kick(h.watch[len(h.watch)-1], "The host lets nobody watch this match.", "")
	}
	h.tellLobby()
}

// ---------------------------------------------------------------- the host; h.mu is held

// decided reports whether somebody has won.
func (h *Host) decided() bool { return h.beaten&1 != 0 }

// shown is the last turn that a watcher may have.
func (h *Host) shown() uint64 {
	if h.decided() {
		return h.tick
	}
	return h.tick - min(h.tick, uint64(h.cfg.Delay))
}

// lateNews is something for the watchers that belongs to a turn.
type lateNews struct {
	tick uint64
	b    []byte
}

// tellLate tells the watchers something that has just happened once they are there.
func (h *Host) tellLate(kind msgKind, v any) {
	if len(h.watch) > 0 || len(h.away) > 0 {
		h.later = append(h.later, lateNews{h.tick, jsonMessage(kind, v)})
		h.show()
	}
}

// show gives the watchers all that is old enough.
func (h *Host) show() {
	last := h.shown()
	for _, p := range slices.Clone(h.watch) {
		switch {
		case p.fed:
		case last > p.sent+oneByOne:
			p.fed = true
			go h.feed(p)
		default:
			for p.sent < last {
				b := h.past.at(p.sent + 1)
				if b == nil {
					h.kick(p, "The match has gone on for too long to watch it.", "")
					break
				}
				p.sent++
				h.tellOne(p, message(msgTurn, b))
			}
		}
	}
	n := 0
	for ; n < len(h.later) && h.later[n].tick <= last; n++ {
		h.tellWatchers(h.later[n].b)
	}
	h.later = h.later[n:]
}

// live is msgLive: how far the match is, and whether all of it is there for watchers.
func (h *Host) live(open bool) []byte {
	return message(msgLive, append(binary.AppendUvarint(nil, h.tick), flag(open)...))
}

// seat gives p a watcher's place in a match under way, or says why not.
func (h *Host) seat(p *peer) (refused string) {
	seats := min(h.cfg.Watchers, MaxWatchers)
	switch {
	case seats == 0:
		return "The host lets nobody watch this match."
	case len(h.watch) >= seats:
		return "Nobody else can watch this match. All places are taken."
	case h.start == nil || h.past.after(0, nil, h.tick) == 0:
		return "The match has gone on for too long to watch it."
	}
	for taken := len(h.watch); ; {
		i := slices.IndexFunc(h.away, func(a *absent) bool { return a.player == 0 && a.peer == nil })
		if i < 0 || taken+h.watchersAway() < seats {
			break
		}
		h.givesUp(h.away[i], "") // whoever is here goes before who may come back
	}
	h.uniqueName(p)
	h.members++
	p.member, p.watching = h.members, true
	s := *h.start // others may be reading it
	s.Watchers = append(slices.DeleteFunc(slices.Clone(s.Watchers), func(w Watcher) bool { return h.over[w.Member] }), Watcher{Name: p.name, Member: p.member, Key: p.key})
	if len(s.Watchers) > MaxWatchers {
		s.Watchers = s.Watchers[len(s.Watchers)-MaxWatchers:]
	}
	h.start = &s
	h.leaves(p) // from where it comes back
	h.tellPlayers(jsonMessage(msgLeft, Left{Name: p.name, Why: "is watching", Watch: true}))
	return ""
}

func (h *Host) watchersAway() (n int) {
	for _, a := range h.away {
		if a.player == 0 && a.peer == nil {
			n++
		}
	}
	return n
}

// lastTurns is for the watchers when this computer's player leaves and nobody goes on: the rest of
// the match, and how it ends.
func (h *Host) lastTurns() {
	if h.start == nil || len(h.watch) == 0 {
		return
	}
	me := protocol.PlayerID(0)
	alone := true
	for _, pl := range h.start.Players {
		if p := h.slots[pl.Slot].who; p != nil && p.local {
			me = pl.ID
		} else if !pl.AI && !h.over[pl.Member] {
			alone = false
		}
	}
	if !h.decided() && !alone && h.ends&(1<<me) == 0 {
		return // they find the match with its next host
	}
	past, last := h.past, h.tick
	past.turns = slices.Clone(past.turns)
	if !h.decided() {
		cmds := []protocol.Command{{Player: me, Kind: protocol.CmdSurrender}}
		for range afterword {
			last++
			past.turns = append(past.turns, appendTurn(nil, last, cmds))
			cmds = nil
		}
	}
	for _, p := range slices.Clone(h.watch) {
		h.tellOne(p, message(msgLive, append(binary.AppendUvarint(nil, last), 1)))
		for p.sent < last {
			b, next := past.pack(p.sent+1, last)
			if next == p.sent+1 || !p.w.send(b) {
				break
			}
			p.sent = next - 1
		}
	}
	for _, n := range h.later {
		h.tellWatchers(n.b)
	}
	h.later = nil
}

// ---------------------------------------------------------------- a watcher

// Watched is how a match looks to somebody who watches it.
type Watched struct {
	Delay int // turns that they are behind it
	Live  int // the match's own last turn, as far as is known
}

// Watched reports whether this player watches a match under way, and how far behind it.
func (c *Client) Watched() (Watched, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.watching || c.begun == nil {
		return Watched{}, false
	}
	return Watched{Delay: c.begun.Delay, Live: int(c.live)}, true
}

// tookLive is msgLive. c.mu is held.
func (c *Client) tookLive(b []byte) error {
	r := reader{b: b}
	at, open := r.uint(1<<62), r.uint(1) == 1
	if err := r.done(); err != nil {
		return err
	}
	if !c.watching {
		return errors.New("that is for watchers")
	}
	if c.live = max(c.live, at); open && !c.open {
		c.open, c.whole = true, at
	}
	return nil
}

// hasAll reports whether a watcher has all of a match that is over: they need nobody any
// more. c.mu is held.
func (c *Client) hasAll() bool { return c.watching && c.open && c.next > c.whole }

var errSeen = byeError{"The match is over."}

// ripe is how many of ns, by the turns they belong to, a watcher has got to.
func ripe[T any](ns []T, at uint64, tick func(T) uint64) int {
	if i := slices.IndexFunc(ns, func(n T) bool { return tick(n) > at }); i >= 0 {
		return i
	}
	return len(ns)
}
