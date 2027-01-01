package netplay

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// dial finds any of the hosts that are open, as a join code does.
func (p *party) dial(me *pc) func(ctx context.Context, code string) (net.Conn, error) {
	return func(ctx context.Context, code string) (net.Conn, error) {
		if code != "CODE" {
			return nil, fmt.Errorf("the code is %q", code)
		}
		if me.off.Load() {
			return nil, errors.New("no internet")
		}
		type one struct {
			to   *pc
			addr string
		}
		var all []one
		p.mu.Lock()
		for to, addr := range p.open {
			if to != me && !to.off.Load() && !to.dead.Load() && !(p.split.Load() && home(me) != home(to)) {
				all = append(all, one{to, addr})
			}
		}
		p.mu.Unlock()
		if len(all) == 0 {
			return nil, errors.New("nobody answers")
		}
		at := all[rand.IntN(len(all))]
		c, err := net.Dial("tcp", at.addr)
		if err != nil {
			return nil, err
		}
		return p.cable(c, time.Millisecond, me, at.to), nil
	}
}

// serve does what the game does: whoever has become the host can be found by the code.
func (p *party) serve() {
	stop := make(chan struct{})
	p.t.Cleanup(func() { close(stop) })
	go func() {
		served := map[*Host]net.Listener{}
		for {
			select {
			case <-stop:
				for _, l := range served {
					l.Close()
				}
				return
			case <-time.After(5 * time.Millisecond):
			}
			p.mu.Lock()
			for _, me := range p.pcs {
				if me.c == nil { // it is only starting
					continue
				}
				if me.host != nil && me.host.Folded() {
					me.host = nil
					delete(p.open, me)
				}
				h := me.c.Host()
				if h != nil && served[h] == nil && !me.dead.Load() {
					l, err := net.Listen("tcp", "127.0.0.1:0")
					if err != nil {
						panic(err)
					}
					served[h], p.open[me] = l, l.Addr().String()
					go h.Serve(l)
				}
				if h == nil && me.host == nil || me.dead.Load() {
					delete(p.open, me)
				}
			}
			p.mu.Unlock()
		}
	}()
}

// partyThatWaits is a match in which places are kept.
func partyThatWaits(t *testing.T, n, watch int, keep, wait time.Duration) *party {
	t.Helper()
	p := &party{t: t, keep: keep, wait: wait}
	p.gather(n, watch)
	p.serve()
	p.start()
	p.run(200, p.pcs...)
	return p
}

// same is check for those who have come back: the same states everywhere, and
// nobody has given up.
func (p *party) same(who ...*pc) {
	p.t.Helper()
	p.run(150, who...)
	for _, me := range who {
		me.mu.Lock()
		defer me.mu.Unlock()
	}
	a := who[0]
	for _, b := range who[1:] {
		for i := range min(len(a.hash), len(b.hash)) {
			if a.hash[i] != b.hash[i] {
				p.t.Fatalf("%s and %s differ from tick %d on", a.name, b.name, i+1)
			}
		}
	}
	start, _ := a.c.Started()
	for _, c := range a.seen {
		if c.Kind == protocol.CmdSurrender && slices.ContainsFunc(who, func(me *pc) bool { return me.name == start.Players[c.Player-1].Name }) {
			p.t.Errorf("%s has given up", start.Players[c.Player-1].Name)
		}
	}
}

func (p *party) back(me *pc) {
	p.t.Helper()
	eventually(p.t, me.name+" is back", func() bool {
		if err := me.c.Err(); err != nil {
			p.t.Fatalf("%s is out: %v", me.name, err)
		}
		_, _, behind := me.c.Behind()
		_, looks := me.c.Search()
		return !behind && !looks
	})
}

func away(me *pc, name string) *Away {
	for _, a := range me.c.Status().Away {
		if a.Name == name {
			return &a
		}
	}
	return nil
}

// cut breaks me's connection with the host without anything else.
func cut(me *pc) {
	me.c.mu.Lock()
	defer me.c.mu.Unlock()
	me.c.line.conn.Close()
}

// crash is the game of me dying, and again a new run of it that comes back with the key.
func (p *party) crash(me *pc) { me.dead.Store(true) }

func (p *party) again(me *pc) *pc {
	p.t.Helper()
	start, _ := me.c.Started()
	key := me.c.Key()
	n := &pc{name: me.name, done: make(chan struct{}), watches: me.watches}
	p.mu.Lock()
	p.pcs[slices.Index(p.pcs, me)] = n
	delete(p.open, me)
	p.mu.Unlock()
	cfg := p.config(n)
	cfg.Key, cfg.With = key, me.c.With()
	eventually(p.t, n.name+" rejoins", func() bool {
		conn, err := cfg.Dial(context.Background(), "CODE")
		if err != nil {
			return false
		}
		c, final, err := Rejoin(conn, cfg)
		if final {
			p.t.Fatalf("%s may not come back: %v", n.name, err)
		}
		if err != nil {
			return false
		}
		p.mu.Lock()
		n.c = c
		p.mu.Unlock()
		return true
	})
	if s, ok := n.c.Started(); !ok || s.You != start.You || string(s.Settings) != string(start.Settings) {
		p.t.Errorf("%s comes back as player %d, was %d", n.name, s.You, start.You)
	}
	go n.play(99)
	return n
}

// The connection breaks for a moment. The match waits, and the guest needs only
// the turns that are missing; none of their orders is lost or given twice.
func TestGuestComesBack(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			p := partyThatWaits(t, n, 0, 20*time.Second, 10*time.Second)
			ann := p.pcs[1]
			for range 3 {
				cut(ann)
				p.back(ann)
				p.run(200, p.pcs...)
			}
			if ann.rewinds != 0 && n > 2 {
				t.Errorf("Ann had to play the match again %d times", ann.rewinds)
			}
			hears(t, p.pcs[0], "Ann", whyCut)
			p.check(p.pcs...)
		})
	}
}

// Nothing is heard from the guest for longer than the host's patience. The
// others see who is missing, and that the match stands still.
func TestGuestIsAwayForLong(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 4, 0, 60*time.Second, 40*time.Second)
	host, ann, bo := p.pcs[0], p.pcs[1], p.pcs[2]
	ann.off.Store(true)
	eventually(t, "Bo reads that Ann is away", func() bool { a := away(bo, "Ann"); return a != nil && a.Wait > 0 && a.Keep > 0 && !a.Back })
	at := host.host.Tick()
	time.Sleep(200 * time.Millisecond)
	if now := host.host.Tick(); now != at {
		t.Errorf("the match goes on from tick %d to %d without waiting", at, now)
	}
	eventually(t, "Ann looks for the host", func() bool { s, ok := ann.c.Search(); return ok && !s.Alone && s.Left > 0 })
	ann.off.Store(false)
	p.back(ann)
	p.check(p.pcs...)
	if away(bo, "Ann") != nil || ann.rewinds > 0 {
		t.Errorf("Bo still reads that Ann is away, or she played %d times", ann.rewinds)
	}
}

// Somebody says not to wait. Whoever was away catches up while the others play.
func TestPlayOnWithoutWaiting(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 4, 0, 60*time.Second, 40*time.Second)
	ann, bo := p.pcs[1], p.pcs[2]
	ann.off.Store(true)
	eventually(t, "Ann is away", func() bool { return away(bo, "Ann") != nil })
	bo.c.Pause(false)
	p.run(800, p.pcs[0], bo, p.pcs[3])
	if a := away(bo, "Ann"); a == nil || a.Wait != 0 {
		t.Errorf("Ann's place is %+v", a)
	}
	ann.off.Store(false)
	p.back(ann)
	p.check(p.pcs...)
}

// The match waits only so long, over all the times that somebody is away.
func TestWaitingEnds(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 3, 0, 60*time.Second, 1500*time.Millisecond)
	ann := p.pcs[1]
	rest := []*pc{p.pcs[0], p.pcs[2]}
	cut(ann)
	ann.off.Store(true)
	p.run(300, rest...)
	ann.off.Store(false)
	p.back(ann)
	p.run(100, p.pcs...)
	ann.off.Store(true)
	cut(ann)
	began := time.Now()
	at := p.pcs[0].host.Tick()
	eventually(t, "Ann is away again", func() bool { return away(p.pcs[2], "Ann") != nil })
	p.run(200, rest...)
	t.Logf("on from tick %d after %v", at, time.Since(began).Round(time.Millisecond))
	if a := away(p.pcs[2], "Ann"); a == nil || a.Wait != 0 {
		t.Errorf("the match waits for Ann again: %+v", a)
	}
}

// After Keep the place is gone, and so is the army. Nobody gets it back then.
func TestPlaceIsKeptOnlySoLong(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 4, 0, 5*time.Second, 200*time.Millisecond)
	ann := p.pcs[1]
	ann.off.Store(true)
	rest := []*pc{p.pcs[0], p.pcs[2], p.pcs[3]}
	eventually(t, "Ann's army goes", func() bool {
		return slices.ContainsFunc(p.pcs[2].c.News(), func(l Left) bool { return l.Name == "Ann" && l.Why == "didn't come back" })
	})
	ann.off.Store(false)
	if s := p.out(ann); !strings.Contains(s, "gone") && !strings.Contains(s, "lost") {
		t.Errorf("Ann is told %q", s)
	}
	p.run(100, rest...)
	p.check(rest...)
	conn, err := p.dial(ann)(context.Background(), "CODE")
	if err != nil {
		t.Fatal(err)
	}
	cfg := p.config(ann)
	cfg.Key, cfg.With = ann.c.Key(), ann.c.With()
	if _, final, err := Rejoin(conn, cfg); !final || err == nil || err.Error() != "Your place in the match is gone." {
		t.Errorf("Ann tries again: %v, %v", final, err)
	}
}

// The game crashes and is started again: it plays the match from its start and
// is in step with the others.
func TestGuestComesBackAfterACrash(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 5} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			p := partyThatWaits(t, n, 0, 60*time.Second, 40*time.Second)
			p.run(1500, p.pcs...)
			p.crash(p.pcs[1])
			p.again(p.pcs[1]) // before the host has noticed
			p.back(p.pcs[1])
			p.same(p.pcs...)
		})
	}
}

// The host's game crashes with several guests. One of them goes on as the host, and the
// old one comes back as a guest. Then the new one goes too.
func TestHostComesBackAfterACrash(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			p := partyThatWaits(t, n, 0, 60*time.Second, 40*time.Second)
			p.crash(p.pcs[0])
			ann := p.pcs[1]
			eventually(t, "Ann is the host and waits", func() bool { return ann.c.Host() != nil && away(ann, "Host") != nil })
			host := p.again(p.pcs[0])
			p.back(host)
			p.same(p.pcs...)
			if host.c.Host() != nil || ann.c.Host() == nil {
				t.Error("the host has changed again")
			}
			eventually(t, "the host's place in line", func() bool { name, _ := ann.c.Host().Heir(); return name != "" })
			p.crash(ann)
			eventually(t, "another host", func() bool {
				return slices.ContainsFunc(p.pcs, func(me *pc) bool { return me != ann && me.c.Host() != nil })
			})
			p.back(p.again(ann))
			p.same(p.pcs...)
		})
	}
}

// The host's connection is gone for a while. The guests go on with another host,
// and the old one finds them by itself.
func TestHostIsAwayForLong(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 4, 0, 60*time.Second, 40*time.Second)
	old := p.pcs[0]
	old.off.Store(true)
	ann := p.pcs[1]
	eventually(t, "Ann is the host", func() bool { return ann.c.Host() != nil && away(ann, "Host") != nil })
	ann.c.Pause(false)
	p.run(300, p.pcs[1:]...)
	eventually(t, "the old host looks for the others", func() bool { s, ok := old.c.Search(); return ok && s.Alone })
	old.off.Store(false)
	p.back(old)
	eventually(t, "the old host's side is over", func() bool { return ann.c.Host() != nil && old.c.Host() == nil })
	p.same(p.pcs...)
}

// Of two players each thinks that the other is gone. They end up in one match again.
func TestTwoHostsBecomeOne(t *testing.T) {
	t.Parallel()
	for i := range 2 {
		t.Run(guestNames[i], func(t *testing.T) {
			t.Parallel()
			p := partyThatWaits(t, 2, 0, 60*time.Second, 40*time.Second)
			host, ann := p.pcs[0], p.pcs[1]
			p.pcs[i].off.Store(true)
			eventually(t, "both are alone", func() bool {
				a, x := host.c.Search()
				b, y := ann.c.Search()
				return x && y && a.Alone && b.Alone
			})
			p.pcs[i].off.Store(false)
			p.back(host)
			p.back(ann)
			p.same(p.pcs...)
			p.mu.Lock()
			hosts := 0
			for _, me := range p.pcs {
				if me.hosts() != nil {
					hosts++
				}
			}
			p.mu.Unlock()
			if hosts != 1 {
				t.Errorf("%d hosts", hosts)
			}
		})
	}
}

// Guests who can't connect with the new host directly come back by the code.
func TestApartAndBack(t *testing.T) {
	t.Parallel()
	p := &party{t: t, keep: 60 * time.Second, wait: 40 * time.Second,
		apart: func(a, b string) bool { return a == "Ann" || b == "Ann" }}
	p.gather(4, 0)
	p.serve()
	p.start()
	p.run(200, p.pcs...)
	p.pcs[0].close()
	ann := p.pcs[1]
	eventually(t, "Ann looks", func() bool { _, ok := ann.c.Search(); return ok })
	p.back(ann)
	p.same(p.pcs[1:]...)
}

// A computer whose history isn't the match's plays it again from the start.
func TestAnotherHistory(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 3, 0, 60*time.Second, 40*time.Second)
	ann := p.pcs[1]
	ann.c.mu.Lock()
	ann.c.past.turns[50] = appendTurn(nil, 51, []protocol.Command{{Player: 1, Kind: protocol.CmdStop}})
	for i := range ann.c.past.sums {
		ann.c.past.sums[i][0]++
	}
	ann.c.line.conn.Close()
	ann.c.mu.Unlock()
	p.back(ann)
	p.same(p.pcs...)
	if ann.rewinds != 1 {
		t.Errorf("Ann played the match again %d times", ann.rewinds)
	}
}

// Those who watch see the same match, can't do anything in it, nobody waits for
// them, and they find their way back too.
func TestWatchers(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 5, 2, 60*time.Second, 40*time.Second)
	host, ann, dora, cem := p.pcs[0], p.pcs[1], p.pcs[4], p.pcs[3]
	s, _ := cem.c.Started()
	if s.You != 0 || len(s.Players) != 3 || len(s.Watchers) != 2 || s.Watchers[0].Name != "Cem" {
		t.Fatalf("Cem starts %+v", s)
	}
	cem.c.mu.Lock()
	for _, m := range orderMessages([]protocol.Command{{Kind: protocol.CmdSurrender}}) {
		cem.c.line.send(m)
	}
	cem.c.line.send(message(msgPause, flag(true)))
	cem.c.line.send(message(msgBeaten, []byte{0xff, 1, 0xff, 1}))
	cem.c.mu.Unlock()
	cem.c.Say(Say{Text: "look at that"})
	host.c.Say(Say{Text: "hello"})
	host.c.Say(Say{Text: "secret", Allies: true})
	p.run(200, p.pcs...)
	var all []string
	eventually(t, "Dora hears both", func() bool {
		for _, s := range dora.c.Said() {
			all = append(all, s.Text)
			if s.Watch != (s.Name == "Cem") {
				t.Errorf("%+v", s)
			}
		}
		if slices.Contains(all, "secret") {
			t.Error("Dora hears what is for allies")
		}
		return len(all) == 2
	})
	for _, s := range ann.c.Said() {
		if s.Name == "Cem" {
			t.Error("Ann hears a watcher")
		}
	}

	dora.off.Store(true) // the match doesn't wait
	p.run(1500, host, ann, p.pcs[2], cem)
	dora.off.Store(false)
	p.back(dora)
	p.same(p.pcs...)

	p.crash(host) // nor do they need the host
	eventually(t, "a new host", func() bool { return ann.c.Host() != nil && away(ann, "Host") != nil })
	ann.c.Pause(false)
	p.back(cem)
	p.back(dora)
	p.same(ann, p.pcs[2], cem, dora)
	for _, me := range []*pc{cem, dora} {
		if me.c.Host() != nil {
			t.Errorf("%s has the host's place", me.name)
		}
	}
}

// A watcher who is slow, or stuck, holds nobody up.
func TestSlowWatcher(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	r.Host.mu.Lock()
	r.Host.cfg.Watchers = 1
	r.Host.mu.Unlock()
	a, w := r.join(t, "Ann"), r.join(t, "Cem")
	w.Take(MaxPlayers)
	eventually(t, "Cem watches", func() bool { return len(r.me.Lobby().Watchers) == 1 })
	if _, err := Join(r.dial(t), "Late", testCheck); err != nil {
		t.Fatal(err) // Cem's place is open again
	}
	r.SetSlot(2, SlotClosed)
	start(t, r, a)
	eventually(t, "Cem's start", func() bool { _, ok := w.Started(); return ok })
	go play(a, 1<<40, nil, nil)
	if play(r.me, 2000, nil, nil).tick != 2000 {
		t.Fatal("the match stands still")
	}
	if n := play(w, 2000, nil, nil).tick; n != 2000 { // all at once
		t.Fatalf("Cem got to tick %d: %v", n, w.Err())
	}
}

// Nobody is waited for whose army is gone, or once the match is decided.
func TestNobodyWaitsForTheBeaten(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 3, 0, 60*time.Second, 40*time.Second)
	host, ann := p.pcs[0], p.pcs[1]
	host.c.Beaten(1<<2, false, 0)
	ann.c.Beaten(1<<1|1<<3, false, 0) // not hers to say
	time.Sleep(20 * time.Millisecond)
	ann.off.Store(true)
	p.run(1000, host, p.pcs[2])
	ann.off.Store(false)
	p.back(ann)
	host.c.Beaten(0, true, 0)
	p.run(20, p.pcs...)
	bo := p.pcs[2]
	bo.off.Store(true)
	cut(bo)
	eventually(t, "the host notices", func() bool {
		host.host.mu.Lock()
		defer host.host.mu.Unlock()
		return host.host.over[bo.c.me]
	})
	bo.off.Store(false)
	eventually(t, "Bo is out", func() bool { return bo.c.Err() != nil })
	if s := p.pcs[2].c.Err().Error(); s != "Your place in the match is gone." {
		t.Errorf("Bo is told %q", s)
	}
}

// Somebody who has the join code but isn't one of the players gets nothing.
func TestStrangersDontComeBack(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 3, 0, 60*time.Second, 40*time.Second)
	ann := p.pcs[1]
	begun, _ := p.pcs[2].c.Started()
	hers := begun.Players[1].Key
	ann.off.Store(true)
	eventually(t, "Ann is away", func() bool { return away(p.pcs[0], "Ann") != nil })
	try := func(what string, c func(conn net.Conn) (string, bool)) {
		conn, err := net.Dial("tcp", p.addr)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if why, final := c(conn); why == "" || !final {
			t.Errorf("%s: %q, %v", what, why, final)
		}
	}
	try("a newcomer", func(conn net.Conn) (string, bool) {
		_, err := Join(conn, "Eve", testCheck)
		return fmt.Sprint(err), strings.Contains(fmt.Sprint(err), "already started")
	})
	try("with a key of their own", func(conn net.Conn) (string, bool) {
		_, final, err := Rejoin(conn, JoinConfig{Name: "Ann", Check: testCheck, Key: ed25519.NewKeyFromSeed(make([]byte, 32)), With: p.pcs[2].c.With()})
		return fmt.Sprint(err), final
	})
	// Bo knows Ann's public key, but can't sign with it.
	_, own, _ := ed25519.GenerateKey(nil)
	try("as Ann", func(conn net.Conn) (string, bool) {
		conn.Write(jsonMessage(msgHello, hello{Version: Version, Check: testCheck, Name: "Ann", Key: hers, Back: &comeback{Nonce: make([]byte, nonceSize)}}))
		kind, b, err := readMessage(conn, maxHello)
		var q question
		if err != nil || kind != msgAsk || json.Unmarshal(b, &q) != nil {
			return fmt.Sprint(err), false
		}
		conn.Write(message(msgProof, ed25519.Sign(own, proves(false, make([]byte, nonceSize), q.Nonce, nil))))
		kind, b, err = readMessage(conn, maxHello)
		var why string
		json.Unmarshal(b, &why)
		return why, err == nil && kind == msgBye
	})
	try("with a proof from another time", func(conn net.Conn) (string, bool) {
		conn.Write(jsonMessage(msgHello, hello{Version: Version, Check: testCheck, Name: "Ann", Key: hers, Back: &comeback{Nonce: make([]byte, nonceSize)}}))
		readMessage(conn, maxHello)
		ann.c.mu.Lock()
		old := ed25519.Sign(ann.c.cfg.Key, proves(false, make([]byte, nonceSize), make([]byte, nonceSize), nil))
		ann.c.mu.Unlock()
		conn.Write(message(msgProof, old))
		kind, b, err := readMessage(conn, maxHello)
		var why string
		json.Unmarshal(b, &why)
		return why, err == nil && kind == msgBye
	})
	if a := away(p.pcs[0], "Ann"); a == nil || a.Back {
		t.Errorf("Ann's place: %+v", a)
	}
	ann.off.Store(false)
	p.back(ann)
	p.check(p.pcs...)
}

func TestHistory(t *testing.T) {
	var h history
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range uint64(9000) {
		b := appendTurn(nil, i+1, nil)
		if rng.IntN(20) == 0 {
			b = append(b, make([]byte, rng.IntN(3000))...)
		}
		h.add(i+1, b)
	}
	var got history
	for tick := uint64(1); tick <= 9000; {
		m, next := h.pack(tick, 9000)
		if next == tick || len(m) > maxFromHost {
			t.Fatalf("stuck at %d with %d bytes", tick, len(m))
		}
		if err := unpack(m[5:], func(b []byte) error { got.add(uint64(len(got.turns)+1), b); return nil }); err != nil {
			t.Fatal(err)
		}
		tick = next
	}
	if !bytes.Equal(h.sum(9000), got.sum(9000)) || !bytes.Equal(h.sum(77), got.sum(77)) || bytes.Equal(h.sum(77), h.sum(78)) {
		t.Error("the turns came out different")
	}
	for h.first == 1 {
		h.add(uint64(len(h.turns)+1), make([]byte, 1<<20))
	}
	if n := uint64(len(h.turns)); n != keptTurns || h.at(h.first) == nil || h.at(h.first-1) != nil || h.at(h.first+n) != nil || h.whole(5) {
		t.Errorf("%d turns from %d on are left", n, h.first)
	}
	var long history // much more than anybody plays: there are still enough for watchers, who are behind
	for i := uint64(1); long.first <= 1; i++ {
		long.add(i, make([]byte, 5<<10))
	}
	if n := len(long.turns); n < MaxDelay*3/4 || long.size != n*5<<10 || long.size > maxPast/2 {
		t.Errorf("%d turns of %d bytes are left", n, long.size)
	}
	// Whoever misses only what is left still gets it.
	last := h.first + keptTurns - 1
	if h.after(last-5, h.sum(last-5), last) != last-4 || h.after(last, h.sum(last), last) != last+1 || h.after(5, h.sum(5), last) != 0 || h.after(last-5, h.sum(5), last) != 0 || got.after(5, h.sum(6), 9000) != 1 {
		t.Error("not from where they have it")
	}
	for _, bad := range [][]byte{nil, {1, 2, 3}, m0(200, 1)} {
		if err := unpack(bad, func([]byte) error { return nil }); err == nil {
			t.Errorf("%v was read", bad)
		}
	}
}

// m0 is a pack that says it has n bytes and doesn't.
func m0(n ...byte) []byte {
	h := history{first: 1, turns: [][]byte{n}}
	m, _ := h.pack(1, 1)
	return m[5 : len(m)-3]
}

// The last other player leaves while this one still catches up: it goes on alone.
func TestLastOneLeavesMeanwhile(t *testing.T) {
	t.Parallel()
	p := partyThatWaits(t, 2, 0, 60*time.Second, 40*time.Second)
	p.run(1000, p.pcs...)
	ann := p.pcs[1]
	p.crash(ann)
	n := &pc{name: ann.name, done: make(chan struct{})}
	cfg := p.config(n)
	cfg.Key, cfg.With = ann.c.Key(), ann.c.With()
	conn, err := net.Dial("tcp", p.addr)
	if err != nil {
		t.Fatal(err)
	}
	if n.c, _, err = Rejoin(conn, cfg); err != nil {
		t.Fatal(err)
	}
	defer n.c.Close()
	eventually(t, "all turns", func() bool { return n.c.Waiting() >= 1000 })
	p.pcs[0].close()
	time.Sleep(20 * time.Millisecond)
	go n.play(3)
	p.run(2000, n)
	if _, _, behind := n.c.Behind(); behind || n.c.Host() == nil {
		t.Errorf("behind: %v, the host: %v", behind, n.c.Host() != nil)
	}
}

// A new host who knows another match can come while the state of this one is being worked
// out, which takes longest in a large world. It never hears of that state.
func TestStateOfTheWorldBefore(t *testing.T) {
	line := &writer{out: make(chan []byte, 8)}
	c := &Client{at: HashEvery - 1}
	c.Stepped(func() uint64 {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.line, c.at, c.states, c.rewound = line, 0, nil, true // as welcome does
		return 1
	})
	if len(line.out) > 0 || len(c.states) > 0 {
		t.Errorf("%d messages go to the new host, %d are kept", len(line.out), len(c.states))
	}
}
