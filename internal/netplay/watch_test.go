package netplay

import (
	"context"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// lateParty is a match with a delay: n of whom the last watch only look on.
func lateParty(t *testing.T, n, watch, delay int) *party {
	t.Helper()
	p := &party{t: t, keep: 60 * time.Second, wait: 40 * time.Second, delay: delay, seats: MaxWatchers}
	p.gather(n, watch)
	p.serve()
	p.start()
	return p
}

func (me *pc) has() uint64 {
	me.c.mu.Lock()
	defer me.c.mu.Unlock()
	return me.c.next - 1
}

// neverEarly looks all the time whether a watcher has a turn too soon, until stop is called.
func neverEarly(t *testing.T, tick func() uint64, delay int, who ...*pc) (stop func()) {
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			for _, me := range who {
				has := me.has()
				if now := tick(); has > 0 && has+uint64(delay) > now {
					t.Errorf("%s has turn %d while the match is at %d", me.name, has, now)
					return
				}
			}
			select {
			case <-quit:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	return func() { close(quit); <-done }
}

// lookOn is somebody new who only watches.
func (p *party) lookOn(name string) (*pc, error) {
	n := &pc{name: name, done: make(chan struct{}), watches: true}
	cfg := p.config(n)
	conn, err := cfg.Dial(context.Background(), "CODE")
	if err != nil {
		return nil, err
	}
	c, err := JoinWith(conn, cfg)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	n.c = c
	p.pcs = append(p.pcs, n)
	p.mu.Unlock()
	go n.play(99)
	return n, nil
}

// Watchers are so far behind the match that they can't help anybody, and hear what is said and
// who left with the turn it belongs to.
func TestWatchersAreBehind(t *testing.T) {
	t.Parallel()
	const delay = 1500
	p := lateParty(t, 5, 2, delay)
	host, ann, bo, cem, dora := p.pcs[0], p.pcs[1], p.pcs[2], p.pcs[3], p.pcs[4]
	stop := neverEarly(t, host.host.Tick, delay, cem, dora)
	eventually(t, "Cem knows how far behind that is", func() bool { w, ok := cem.c.Watched(); return ok && w.Delay == delay })
	if _, ok := ann.c.Watched(); ok {
		t.Error("Ann watches")
	}
	p.run(100, host, ann, bo)
	said := host.host.Tick()
	host.c.Say(Say{Text: "attack"})
	bo.c.send(message(msgQuit, nil))
	eventually(t, "the match is well past that", func() bool { return host.host.Tick() > said+100 })
	if cem.has() != 0 || len(cem.c.Said())+len(cem.c.News()) != 0 {
		t.Errorf("Cem knows something at tick %d", host.host.Tick())
	}
	eventually(t, "Cem hears it", func() bool { return len(cem.c.Said()) == 1 })
	if at := uint64(cem.tick()); at < said {
		t.Errorf("Cem hears it at tick %d, it was said at %d", at, said)
	}
	eventually(t, "and that Bo left", func() bool { return len(cem.c.News()) == 1 })
	if w, _ := cem.c.Watched(); w.Live < cem.tick() {
		t.Errorf("Cem at tick %d thinks that the match is at %d", cem.tick(), w.Live)
	}

	// A pause doesn't bring them nearer.
	ann.c.Pause(true)
	eventually(t, "the pause", func() bool { return cem.c.Status().Paused == "Ann" })
	time.Sleep(200 * time.Millisecond)
	ann.c.Pause(false)
	// Nor does a broken connection.
	cut(cem)
	dora.off.Store(true)
	p.run(300, host, ann)
	dora.off.Store(false)
	p.back(cem)
	p.back(dora)
	p.run(100, cem, dora)
	stop()
	p.same(host, ann, cem, dora)
}

// The next host holds the turns back as well.
func TestNextHostKeepsTheDelay(t *testing.T) {
	t.Parallel()
	const delay = 400
	p := lateParty(t, 5, 2, delay)
	host, ann, bo, cem, dora := p.pcs[0], p.pcs[1], p.pcs[2], p.pcs[3], p.pcs[4]
	p.run(delay+200, host, ann, bo)
	p.crash(host)
	last := host.host.Tick() // those who play may not have all of that, and go on from what they have
	eventually(t, "a new host", func() bool { return ann.c.Host() != nil && away(ann, "Host") != nil })
	stop := neverEarly(t, func() uint64 { return max(last, ann.c.Host().Tick()) }, delay, cem, dora)
	ann.c.Pause(false)
	p.back(cem)
	p.back(dora)
	p.run(300, ann, bo, cem, dora)
	stop()
	p.same(ann, bo, cem, dora)
	if s, _ := cem.c.Started(); s.Delay != delay {
		t.Errorf("the delay is %d", s.Delay)
	}
	eve, err := p.lookOn("Eve") // three can
	if err != nil {
		t.Fatal(err)
	}
	p.back(eve)
	p.same(ann, bo, eve)
}

// Somebody comes to watch a match that has long begun, and sees it from its start.
func TestWatchAMatchUnderWay(t *testing.T) {
	t.Parallel()
	const delay = 300
	p := lateParty(t, 4, 1, delay)
	host, ann, cem := p.pcs[0], p.pcs[1], p.pcs[3]
	p.run(700, host, ann)
	eve, err := p.lookOn("Ann") // a name that is taken
	if err != nil {
		t.Fatal(err)
	}
	stop := neverEarly(t, host.host.Tick, delay, cem, eve)
	eventually(t, "Eve sees it", func() bool { return eve.tick() > 500 })
	p.back(eve)
	stop()
	s, ok := eve.c.Started()
	if !ok || s.You != 0 || len(s.Players) != 3 || len(s.Watchers) != 2 || s.Watchers[1].Name != "Ann 2" {
		t.Errorf("Eve starts %+v", s)
	}
	eventually(t, "Ann hears that somebody watches", func() bool {
		return slices.ContainsFunc(ann.c.News(), func(l Left) bool { return l.Name == "Ann 2" && l.Watch })
	})
	third, err := p.lookOn("Fay")
	if err != nil {
		t.Fatal(err)
	}
	for range MaxWatchers - 3 {
		if _, err := p.lookOn("Hal"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.lookOn("Gus"); err == nil || !strings.Contains(err.Error(), "places are taken") {
		t.Errorf("one too many is told %v", err)
	}
	conn, err := net.Dial("tcp", p.addr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Join(conn, "Gus", testCheck); err == nil || err.Error() != "The match has already started. Nobody else can watch this match. All places are taken." {
		t.Errorf("a player who is late is told %v", err)
	}
	third.c.Close()
	eventually(t, "Gus has the place", func() bool { _, err = p.lookOn("Gus"); return err == nil })
	cut(eve) // the way back is the same as for the others
	p.back(eve)
	p.same(host, ann, cem, eve)
}

// A watcher who may come back makes room for one who is there.
func TestNewWatcherGoesFirst(t *testing.T) {
	t.Parallel()
	p := lateParty(t, 2+MaxWatchers, MaxWatchers, 0)
	host, cem := p.pcs[0], p.pcs[2]
	p.run(50, p.pcs...)
	cem.off.Store(true)
	eventually(t, "Cem is away", func() bool {
		host.host.mu.Lock()
		defer host.host.mu.Unlock()
		return len(host.host.away) == 1
	})
	eve, err := p.lookOn("Eve")
	if err != nil {
		t.Fatal(err)
	}
	p.back(eve)
	cem.off.Store(false)
	if s := p.out(cem); !strings.Contains(s, "places are taken") {
		t.Errorf("Cem is told %q", s)
	}
}

// Once somebody has won the watchers get the rest, also when the players leave at once,
// but they don't see it any faster.
func TestWatchersSeeTheEnd(t *testing.T) {
	t.Parallel()
	const delay = 600
	p := lateParty(t, 4, 1, delay)
	host, ann, bo, cem := p.pcs[0], p.pcs[1], p.pcs[2], p.pcs[3]
	p.run(delay+100, host, ann, bo)
	host.c.Beaten(1<<2|1<<3, true, 0)
	eventually(t, "Cem has all", func() bool { cem.c.mu.Lock(); defer cem.c.mu.Unlock(); return cem.c.hasAll() })
	end := host.host.Tick()
	if n := cem.c.Waiting(); n > 1 {
		t.Errorf("Cem has %d turns to play now", n)
	}
	host.close()
	ann.close()
	bo.close()
	<-cem.done
	if n := uint64(cem.tick()); n+5 < end {
		t.Errorf("Cem saw %d turns of %d", n, end)
	}
	if err := cem.c.Err(); err == nil || err.Error() != "The match is over." {
		t.Errorf("Cem is told %v", err)
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if n := min(len(host.hash), len(cem.hash)); host.hash[n-1] != cem.hash[n-1] {
		t.Error("Cem saw another match")
	}
}

// The last person who plays gives up: that is the end for the watchers too, and they see it.
func TestWatchersSeeWhoGivesUp(t *testing.T) {
	t.Parallel()
	for name, ends := range map[string]bool{"alone": false, "the last of a side": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			const delay = 400
			n := 3
			if !ends {
				n = 2
			}
			p := &party{t: t, keep: 60 * time.Second, wait: 40 * time.Second, delay: delay}
			if n == 2 {
				p.ais = 1
			}
			p.gather(n, 1)
			p.serve()
			p.start()
			host, cem := p.pcs[0], p.pcs[n-1]
			p.run(200, host)
			if cem.has() != 0 {
				t.Error("Cem has turns already")
			}
			if ends {
				host.c.Beaten(0, false, 1<<1|1<<2)
				time.Sleep(20 * time.Millisecond)
			}
			host.close()
			<-cem.done
			cem.mu.Lock()
			defer cem.mu.Unlock()
			if n := len(cem.seen); n == 0 || cem.seen[n-1].Kind != protocol.CmdSurrender || cem.seen[n-1].Player != 1 {
				t.Errorf("Cem saw %d turns, and nobody give up", len(cem.hash))
			}
			if len(cem.hash) < 200+afterword {
				t.Errorf("Cem saw %d turns", len(cem.hash))
			}
		})
	}
}

// The host says who may watch, and how.
func TestWhoMayWatch(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	watch := func(name string) (*Client, error) {
		c, err := JoinWith(r.dial(t), JoinConfig{Name: name, Check: testCheck, Watch: true})
		if err == nil {
			t.Cleanup(c.Close)
		}
		return c, err
	}
	if _, err := watch("Cem"); err == nil || err.Error() != "The host lets nobody watch this match." {
		t.Errorf("Cem is told %v", err)
	}
	r.SetWatching(99, -5)
	if l := r.me.Lobby(); l.Seats != MaxWatchers && l.Delay != 0 {
		eventually(t, "the seats", func() bool { l := r.me.Lobby(); return l.Seats == MaxWatchers && l.Delay == 0 })
	}
	cem, err := watch("Cem")
	if err != nil {
		t.Fatal(err)
	}
	l := cem.Lobby()
	if _, w := l.Me(); !w {
		t.Error("Cem has a player's place") // which is open
	}
	r.SetWatching(1, 100)
	eventually(t, "Cem knows the delay", func() bool { l := cem.Lobby(); return l.Seats == 1 && l.Delay == 100 })
	if _, err := watch("Dora"); err == nil || !strings.Contains(err.Error(), "places are taken") {
		t.Errorf("Dora is told %v", err)
	}
	r.SetWatching(0, 100)
	eventually(t, "Cem is sent away", func() bool { return cem.Err() != nil })
	a := r.join(t, "Ann")
	start(t, r, a)
	r.SetWatching(3, 0) // too late: everybody knows how it is
	if _, err := Join(r.dial(t), "Eve", testCheck); err == nil || err.Error() != "The match has already started. The host lets nobody watch this match." {
		t.Errorf("Eve is told %v", err)
	}
}
