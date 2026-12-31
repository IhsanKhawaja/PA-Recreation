package client

import (
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// The list in the lobby and what the host has agree, also for one who takes the host's place.
func TestWatchChoices(t *testing.T) {
	for i, c := range watchChoices {
		if got := watchChoice(&netplay.Lobby{Seats: c.seats, Delay: watchTicks(c.minutes)}); got != i {
			t.Errorf("%s is read as %s", c.name, watchChoices[got].name)
		}
	}
	if c := watchChoices[watchUsual]; watchTicks(c.minutes) != netplay.WatchDelay || c.seats != netplay.MaxWatchers {
		t.Errorf("a lobby opens with %+v", c)
	}
	if got := watchChoice(&netplay.Lobby{Seats: 0, Delay: 77}); watchChoices[got].seats != 0 {
		t.Error("nobody may watch, and the lobby says otherwise")
	}
}

func TestWatchLine(t *testing.T) {
	for live, want := range map[int]string{0: "The match shows in 3:00.", 1: "The match shows in 3:00.", 3580: "The match shows in 0:01.", 3600: "", 9000: ""} {
		if got := watchLine(netplay.Watched{Delay: 3600, Live: live}); got != want {
			t.Errorf("at %d: %q, want %q", live, got, want)
		}
	}
	if s := watchLine(netplay.Watched{}); s != "" {
		t.Errorf("without a delay: %q", s)
	}
}

// Somebody comes to watch a match against the computer that has long begun, with nothing but
// where it is: from the Multiplayer screen into the match, without the lobby.
func TestSpectateFromTheMenu(t *testing.T) {
	host, guest := &App{settings: DefaultSettings()}, &App{settings: DefaultSettings()}
	for _, a := range []*App{host, guest} {
		a.cfg.OnlineCheck = func() string { return "same" }
		a.menu.setup = defaultSetup()
	}
	host.settings.Online.Name, guest.settings.Online.Name = "Ann", "Cem"
	host.settings.Online.MeetingPoint = "none"
	if err := host.hostMatch(); err != nil {
		t.Skip("the game's port is taken here:", err)
	}
	defer host.leaveOnline()
	if l := host.net.host.Lobby(); l.Seats != netplay.MaxWatchers || l.Delay != netplay.WatchDelay {
		t.Errorf("a new lobby has %d places to watch, %d turns behind", l.Seats, l.Delay)
	}
	host.net.host.SetSlot(1, netplay.SlotAI)
	wait := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); !f(); time.Sleep(2 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("waited in vain for", what)
			}
		}
	}
	if err := host.net.host.Start(); err != nil {
		t.Fatal(err)
	}
	wait("the host's match", func() bool { _, on, _ := host.net.poll(); return on })
	host.net.net.Loaded()

	guest.menu.online = newOnlineUI()
	u := &guest.menu.online
	u.layout(1280, 800)
	if act := u.update(clickAt(u.watch.R), false); act != maSpectate {
		t.Fatalf("the button does %v", act)
	}
	guest.joinMatch("127.0.0.1", true)
	defer guest.leaveOnline()
	begin, on := netplay.Start{}, false
	wait("the match", func() bool {
		var err error
		if begin, on, err = guest.net.poll(); err != nil {
			t.Fatal(err)
		}
		return on
	})
	if begin.You != 0 || begin.Delay != netplay.WatchDelay || len(begin.Players) != 2 {
		t.Errorf("it is %+v", begin)
	}
	guest.net.began = true
	guest.net.net.Loaded()
	wait("the countdown", func() bool { return strings.HasPrefix(guest.net.waitingFor(), "The match shows in 2:5") })
	host.net.began = true
	wait("the news", func() bool { host.net.matchFrame(0.01, false); return len(host.net.news) > 0 })
	if n := host.net.news[0].text; n != "Cem is watching." || host.net.left != "" {
		t.Errorf("the host reads %q, and that %q has left", n, host.net.left)
	}
	if guest.net.net.Waiting() != 0 {
		t.Error("the guest has turns already")
	}
}
