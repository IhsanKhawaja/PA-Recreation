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
// instead. "Ann host 1 allies 4" has them on Ann's team, against two teams of two
// computers each, and with "share" in place of "allies" they have one army together. "Bo join 127.0.0.1" joins one as Bo and is ready, "Cem watch 127.0.0.1"
// watches it. "Bo rejoin -" goes back into the match that a run before this one was in.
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
		if w[1] == "rejoin" {
			a.menu.action = maRejoin
			return
		}
		if a.menu.top() != mmOnline {
			a.menu.online = newOnlineUI()
			a.menu.push(mmOnline)
		}
		if w[1] == "join" || w[1] == "watch" {
			a.joinMatch(w[2])
		} else if err := a.hostMatch(); err == nil {
			a.openLobby()
		}
	case s == nil || s.net == nil:
	case s.host == nil:
		l := s.net.Lobby()
		if _, watches := l.Me(); w[1] == "watch" && !watches {
			s.net.Take(netplay.MaxPlayers)
			return
		}
		if _, watches := l.Me(); !watches && !l.Slots[l.You].Ready {
			s.net.Ready(true)
		}
	default:
		others, _ := strconv.Atoi(w[2])
		if w[1] != "host" {
			return // it has the lobby from somebody who left: that is what one wants to see
		}
		l, n, computers := s.host.Lobby(), 0, 0
		allies := len(w) > 3 && (w[3] == "allies" || w[3] == "share")
		if allies && w[3] == "share" && !a.menu.setup.shares(1) {
			a.menu.setup.Shared = 1 << 1
		}
		if len(w) > 4 {
			computers, _ = strconv.Atoi(w[4])
		}
		for i := 1; i < MaxSlots; i++ {
			if t := &a.menu.setup.Teams[i]; allies && i <= others && *t != 1 { // the first place is open from the start
				*t = 1
				s.sendMatch(a.menu.setup)
			}
			if i <= others+computers && l.Slots[i].Kind == netplay.SlotClosed {
				st, kind := &a.menu.setup, netplay.SlotOpen
				st.Teams[i] = uint8(i + 1)
				if i > others {
					kind = netplay.SlotAI
					st.Teams[i], st.Levels[i] = uint8(2+(i-others-1)/2), uint8((i-others-1)%len(aiLevels))
				} else if allies {
					st.Teams[i] = 1
				}
				st.TeamCount = max(st.TeamCount, int(st.Teams[i]))
				s.sendMatch(*st)
				s.host.SetSlot(i, kind)
			}
			if l.Slots[i].Kind == netplay.SlotPlayer && l.Slots[i].Ready {
				n++
			}
		}
		if _, without := s.host.Heir(); n < others || len(without) > 0 {
			*next = time.Now().Add(3 * time.Second)
		} else if time.Now().After(*next) {
			if len(w) > 3 && !allies {
				a.quit = true
				return
			}
			*next = time.Now().Add(time.Second)
			a.menu.action = maStart
		}
	}
}
