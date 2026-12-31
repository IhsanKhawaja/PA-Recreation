package client

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestAwayLines(t *testing.T) {
	bo := netplay.Away{Name: "Bo", Player: 2, Wait: 125, Keep: 500}
	for _, c := range []struct {
		st     netplay.Status
		want   string
		playOn bool
	}{
		{netplay.Status{}, "", false},
		{netplay.Status{Away: []netplay.Away{bo}}, "Waiting for Bo  2:05", true},
		{netplay.Status{Away: []netplay.Away{{Name: "Bo", Keep: 300}}}, "", false}, // it goes on without him
		{netplay.Status{Away: []netplay.Away{{Name: "Bo", Wait: 100, Back: true, Done: 40}}}, "Bo is catching up: 40%", true},
		{netplay.Status{Alone: true, Away: []netplay.Away{{Name: "Bo", Wait: 1}}}, "Waiting for Bo", true},
		{netplay.Status{Away: []netplay.Away{bo, bo, bo, bo, bo}}, "Waiting for Bo  2:05 Waiting for Bo  2:05 And 3 others", true},
	} {
		lines, playOn := awayLines(c.st, false)
		if got := strings.Join(lines, " "); got != c.want || playOn != c.playOn {
			t.Errorf("%q, %v; want %q, %v", got, playOn, c.want, c.playOn)
		}
		if _, on := awayLines(c.st, true); on {
			t.Error("a watcher can play on")
		}
	}
	if s := leftLine(netplay.Left{Name: "Bo", Why: "lost the connection", Away: true}); s != "Bo lost the connection. They have 10 minutes to come back." {
		t.Error(s)
	}
	if s := leftLine(netplay.Left{Name: "Bo", Why: "is back", Back: true}); s != "Bo is back." {
		t.Error(s)
	}
	if s := searchLine(netplay.Search{Left: 9*time.Minute + 5*time.Second}); !strings.HasSuffix(s, "9:05") {
		t.Error(s)
	}
}

// Where the host may be: the address that this player joined by, and the code, which
// moves on to the next host.
func TestFinderPlaces(t *testing.T) {
	codes := connect.Options{Relays: []string{"wss://x"}}
	for _, c := range []struct {
		f    *finder
		code string
		want []string
	}{
		{&finder{o: codes, where: "192.168.1.5"}, "ABCDEFGH", []string{"192.168.1.5", "ABCDEFGH"}},
		{&finder{o: codes, where: "192.168.1.5"}, "", []string{"192.168.1.5"}},
		{&finder{o: codes, where: "abcd-efgh"}, "", []string{"ABCDEFGH"}},
		{&finder{o: codes}, "ABCDEFGH", []string{"ABCDEFGH"}}, // the first host
		{&finder{where: "192.168.1.5"}, "ABCDEFGH", []string{"192.168.1.5"}},
		{&finder{}, "", nil},
	} {
		if got := c.f.places(c.code); !slices.Equal(got, c.want) {
			t.Errorf("%q with code %q: %v, want %v", c.f.where, c.code, got, c.want)
		}
	}
}

func onlineApp(t *testing.T, name string) *App {
	a := &App{settings: DefaultSettings()}
	a.cfg.OnlineCheck = func() string { return "same" }
	a.cfg.OnlineGame = func(c *netplay.Client, begin netplay.Start, st GameSetup) (OnlineSim, []protocol.TerrainData) {
		if _, _, behind := c.Behind(); !behind {
			c.Loaded()
		}
		return &fakeOnline{Client: c}, nil
	}
	a.cfg.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
	a.menu.setup = defaultSetup()
	a.settings.Online.Name, a.settings.Online.MeetingPoint = name, "none"
	return a
}

// A guest's connection breaks and is there again by itself. Then their game crashes, and a
// new run of it finds the way back in the file that the first one kept.
func TestGuestFindsTheWayBack(t *testing.T) {
	onlineTest = func(o *connect.Options) { o.STUN, o.Loopback = []string{"stun:127.0.0.1:9"}, true }
	defer func() { onlineTest = nil }()
	ann, bo := onlineApp(t, "Ann"), onlineApp(t, "Bo")
	if err := ann.hostMatch(); err != nil {
		t.Skip("the game's port is taken here:", err)
	}
	defer ann.leaveOnline()
	bo.joinMatch("127.0.0.1")
	defer func() { bo.leaveOnline() }()
	sims := map[*App]*fakeOnline{}
	wait := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); !f(); time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("waited in vain for ", what)
			}
			for _, s := range sims {
				if s.Ready() > 0 {
					s.Step(nil)
				}
			}
		}
	}
	wait("the guest", func() bool { bo.net.poll(); return bo.net.net != nil })
	bo.net.net.Ready(true)
	wait("the start", func() bool { return ann.net.host.Start() == nil })
	for _, a := range []*App{ann, bo} {
		wait("the match", func() bool { _, on, _ := a.net.poll(); return on })
		begin, _ := a.net.net.Started()
		a.net.began = true
		o, _ := a.cfg.OnlineGame(a.net.net, begin, a.net.setup)
		sims[a] = o.(*fakeOnline)
		a.keepTicket()
	}
	wait("turns", func() bool { return sims[ann].n > 40 && sims[bo].n > 40 })
	if ann.net.listen == nil {
		t.Fatal("nobody can find the host any more")
	}

	// The game crashes: nothing is said, the file stays.
	old := bo.net.net
	delete(sims, bo)
	again := onlineApp(t, "Bo")
	again.cfg.SettingsPath = bo.cfg.SettingsPath
	tk := again.lostMatch()
	if tk == nil || !slices.Equal(tk.With, []string{"Ann"}) || tk.Where != "127.0.0.1" || tk.Name != "Bo" {
		t.Fatalf("the way back: %+v", tk)
	}
	if fi, err := os.Stat(again.ticketFile()); err != nil || fi.Mode().Perm() != 0o600 {
		t.Error("others can read the file:", fi.Mode(), err)
	}
	// They join like the first time, and by another address: that would make them a spectator.
	again.menu.online = newOnlineUI()
	again.menu.online.where = "localhost"
	again.onlineAction(maJoin)
	if again.net == nil || again.net.back {
		t.Fatal("the other address is taken for the match")
	}
	wait("their own place", func() bool { again.onlineFrame(); return again.net != nil && again.net.back })
	bo = again
	wait("the match again", func() bool {
		_, on, err := bo.net.poll()
		if err != nil {
			t.Fatal(err)
		}
		return on
	})
	begin, _ := bo.net.net.Started()
	if begin.You != 2 {
		t.Errorf("Bo is player %d now", begin.You)
	}
	bo.net.began = true
	bo.replayOnline(begin)
	wait("the whole match", func() bool {
		select {
		case err := <-bo.net.replay.done:
			if err != nil {
				t.Fatal(err)
			}
			return true
		default:
			return false
		}
	})
	r := bo.net.replay.sim.(interface{ Ready() int })
	bo.net.net.Loaded()
	n := sims[ann].n
	wait("Bo to be back", func() bool {
		if r.Ready() > 0 {
			bo.net.replay.sim.Step(nil)
		}
		_, _, behind := bo.net.net.Behind()
		return !behind && sims[ann].n > n+40
	})
	if old.Err() == nil {
		wait("the end of the first run", func() bool { _, looks := old.Search(); return looks || old.Err() != nil })
	}
	old.Close()

	bo.leaveOnline() // on purpose: there is nothing to come back to
	if again.lostMatch() != nil {
		t.Error("a match that was left is offered")
	}
}

func TestTicketGetsOld(t *testing.T) {
	a := onlineApp(t, "Bo")
	good := `{"Where":"1.2.3.4","Key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=","Name":"Bo","Check":"same","With":["Ann"],"Keys":["AAAA"],"Seen":"` + time.Now().Add(-5*time.Minute).Format(time.RFC3339) + `"}`
	for s, want := range map[string]bool{
		good: true,
		strings.Replace(good, `"same"`, `"older"`, 1):      false,
		strings.Replace(good, `["Ann"]`, `[]`, 1):          false,
		strings.Replace(good, `AAAA`, ``, 1):               false,
		strings.Replace(good, `["AAAA"]`, `[]`, 1):         false, // from an older version
		strings.Replace(good, `"Seen":"2`, `"Seen":"1`, 1): false,
		`{`: false,
	} {
		if err := os.WriteFile(a.ticketFile(), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := a.lostMatch() != nil; got != want {
			t.Errorf("%s: offered %v", s, got)
		}
		if _, err := os.Stat(a.ticketFile()); (err == nil) != want && s != `{` {
			t.Errorf("%s: the file is there: %v", s, err == nil)
		}
	}
}

// The lobby's row about who watches.
func TestWatchRow(t *testing.T) {
	ui, u, st := newOnlineUI(), newSetupUI(), defaultSetup()
	lu := &ui.lobby
	u.lobby = lu
	l := &lu.now
	l.Slots[0], l.Slots[1] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "Ann", Member: 1}, netplay.Slot{Kind: netplay.SlotPlayer, Name: "Bo", Member: 2}
	l.Watchers, l.Seats, l.Delay = []netplay.Watcher{{Name: "Cem", Member: 3}, {Name: "Dora", Member: 4}, {Name: strings.Repeat("W", netplay.MaxName), Member: 5}}, 4, 3600
	for _, size := range [][2]int32{{1280, 800}, {1920, 1080}, {1280, 720}} {
		u.layout(&st, size[0], size[1])
		w := &lu.look
		for _, host := range []bool{false, true} {
			if l.You = 1; host {
				l.You = 0
			}
			w.layout(l, host)
			for i, r := range w.names {
				if host {
					r = w.out[i].R
				}
				if end := w.r.X + w.r.W; r.X+r.W > end || !host && r.X+r.W > w.watch.R.X || w.names[i].X < w.delay.R.X+w.delay.R.W || w.names[i].W < 12 {
					t.Errorf("%v: watcher %d at %v, the row %v", size, i, r, w.r)
				}
			}
		}
		l.You = 0
		if w.update(l, clickAt(w.out[1].R), true); w.sent != 4 {
			t.Errorf("the host sends %d away", w.sent)
		}
		l.You = 1
		if w.update(l, clickAt(w.out[1].R), false); w.sent != 0 || w.wants {
			t.Error("a guest sends somebody away")
		}
		if w.update(l, clickAt(w.watch.R), false); !w.wants {
			t.Error("a guest can't watch")
		}
		l.You = netplay.MaxPlayers
		if w.update(l, clickAt(w.watch.R), false); w.wants {
			t.Error("whoever watches asks for it again")
		}
		if h := lobbyHint(*l, false); !strings.HasPrefix(h, "Waiting for") {
			t.Error(h)
		}
	}
}
