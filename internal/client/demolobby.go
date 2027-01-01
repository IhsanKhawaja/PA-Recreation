package client

import (
	"net"
	"strings"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// demoLobby opens a lobby for a screenshot (Config.DemoMenu): "lobby" the host's, with
// three others who joined, two who watch, three computers and a place that is open; "lobby-new" as it is
// when it opens; "lobby-guest" the first one as one of the others sees it; "lobby-shared" two teams with
// one army each. The others are in it for real, over this computer's own network. "lobby-many" is a full
// one: fifteen people, fifteen computers and two open places on four teams. With "-rules" behind it
// bounties and sudden death are on, and with "-belt" the system has an asteroid belt.
func (a *App) demoLobby(demo string) {
	demo, ruled := strings.CutSuffix(demo, "-rules")
	demo, belt := strings.CutSuffix(demo, "-belt")
	if demo != "lobby" && demo != "lobby-new" && demo != "lobby-guest" && demo != "lobby-shared" && demo != "lobby-many" {
		return
	}
	st := &a.menu.setup
	if st.Teams, st.TeamCount = [MaxSlots]uint8{1, 2}, 2; ruled {
		st.Rules = len(matchRules) - 1
	}
	n := 2 // slots in use
	if demo != "lobby-new" {
		n = 8
		st.Planets, st.seedText = 7, "12"
		st.Teams, st.TeamCount = [MaxSlots]uint8{1, 2, 1, 2, 1, 2, 3, 3}, 3
		st.Levels, st.Styles = [MaxSlots]uint8{4: 2, 5: 0, 6: 1}, [MaxSlots]uint8{4: 1, 5: 3, 6: 2}
		st.Rates = [MaxSlots]int8{1: 5, 4: -3}
	}
	if belt {
		s := beltDemo()
		st.Design, st.Designed = &s, true
	}
	names, ais := []string{"Marta", "Jonas", "Kim"}, 3 // who joins, and how many computers there are
	if demo == "lobby-many" {
		n, st.Planets = MaxSlots, 12
		names = append(names, "Anna", "Pedro", "Yuki", "Sven", "Aisha", "Tom", "Ines", "Raj", "Olga", "Ben", "Chloe")
		ais = n - len(names) - 3
		st.TeamCount = 4
		for i := range n {
			st.Teams[i], st.Levels[i], st.Styles[i], st.Rates[i] = uint8(1+i%4), uint8(i*3%len(aiLevels)), uint8(i*5%len(aiStyles)), 0
		}
	}
	for i := range n {
		st.Slots[i] = SlotAI
	}
	raw, err := encodeMatch(*st)
	if err != nil {
		return
	}
	h := netplay.NewHost(netplay.HostConfig{Check: demo, Settings: raw, Watchers: netplay.MaxWatchers, Delay: netplay.WatchDelay})
	for i := n; i < MaxSlots; i++ {
		h.SetSlot(i, netplay.SlotClosed)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	go h.Serve(l)
	me, err := netplay.Join(h.Local(), "Ihsan", demo)
	if err != nil {
		return
	}
	a.menu.online = newOnlineUI()
	a.net = &session{host: h, net: me, raw: string(raw), setup: *st, demoCode: "K7M2QX"}
	if demo != "lobby-new" {
		var guest *netplay.Client
		var all []*netplay.Client
		for i, name := range names {
			c, err := net.Dial("tcp", l.Addr().String())
			if err != nil {
				return
			}
			g, err := netplay.Join(c, name, demo)
			if err != nil {
				return
			}
			g.Ready(i%8 != 1)
			all = append(all, g)
			if i == 1 {
				guest = g
			}
		}
		for _, name := range []string{"Lena", "Tomas"} {
			if c, err := net.Dial("tcp", l.Addr().String()); err == nil {
				netplay.JoinWith(c, netplay.JoinConfig{Name: name, Check: demo, Watch: true})
			}
		}
		for i := len(names) + 1; i <= len(names)+ais; i++ {
			h.SetSlot(i, netplay.SlotAI)
		}
		if demo == "lobby-shared" {
			a.demoShared(h)
			for _, g := range all {
				g.Ready(true)
			}
			time.Sleep(300 * time.Millisecond)
		}
		time.Sleep(1500 * time.Millisecond) // for the lobby to get there, and the first ping
		if demo == "lobby-guest" {
			a.net = &session{net: guest, raw: string(raw), setup: *st}
		}
	}
	a.menu.push(mmOnline)
	a.openLobby()
}

// demoShared makes the lobby on the screen one of two against two, each team with one army.
func (a *App) demoShared(h *netplay.Host) {
	st := &a.menu.setup
	for i := 4; i < MaxSlots; i++ {
		h.SetSlot(i, netplay.SlotClosed)
	}
	st.Teams, st.TeamCount = [MaxSlots]uint8{1, 1, 2, 2}, 2
	st.Rates, st.Shared = [MaxSlots]int8{}, 1<<1|1<<2
	if raw, err := encodeMatch(*st); err == nil {
		h.SetSettings(raw)
		a.net.raw, a.net.setup = string(raw), *st
	}
}
