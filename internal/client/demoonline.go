package client

import (
	"strconv"
	"strings"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// onlineDemo gets a copy of the game into a match with others by itself, for tests
// and recordings (Config.OnlineDemo): "Ann host 2" makes one as Ann and starts it
// when two others are ready, with "quit" at the end it leaves the lobby then
// instead. "Bo join 127.0.0.1" joins one as Bo and is ready.
func (a *App) onlineDemo() {
	w := strings.Fields(a.cfg.OnlineDemo)
	if len(w) < 3 {
		return
	}
	s := a.net
	if s != nil && s.began {
		if t := a.cfg.OnlineLeave; t > 0 && a.curr.Tick >= t {
			a.quit = true // which leaves
		}
		return
	}
	next := &a.demoNext
	switch {
	case s == nil && time.Now().After(*next):
		*next = time.Now().Add(time.Second)
		a.settings.Online.Name = w[0]
		if a.menu.top() != mmOnline {
			a.menu.online = newOnlineUI()
			a.menu.push(mmOnline)
		}
		if w[1] == "join" {
			a.joinMatch(w[2])
		} else if err := a.hostMatch(); err == nil {
			a.openLobby()
		}
	case s == nil || s.net == nil:
	case s.host == nil:
		if l := s.net.Lobby(); !l.Slots[l.You].Ready {
			s.net.Ready(true)
		}
	default:
		others, _ := strconv.Atoi(w[2])
		if w[1] != "host" {
			return // it has the lobby from somebody who left: that is what one wants to see
		}
		l, n := s.host.Lobby(), 0
		for i := 1; i < MaxSlots; i++ {
			if i <= others && l.Slots[i].Kind == netplay.SlotClosed {
				a.menu.setup.Teams[i] = uint8(i + 1)
				a.menu.setup.TeamCount = max(a.menu.setup.TeamCount, i+1)
				s.sendMatch(a.menu.setup)
				s.host.SetSlot(i, netplay.SlotOpen)
			}
			if l.Slots[i].Kind == netplay.SlotPlayer && l.Slots[i].Ready {
				n++
			}
		}
		if _, without := s.host.Heir(); n < others || len(without) > 0 {
			*next = time.Now().Add(3 * time.Second)
		} else if time.Now().After(*next) {
			if len(w) > 3 {
				a.quit = true
				return
			}
			*next = time.Now().Add(time.Second)
			a.menu.action = maStart
		}
	}
}
