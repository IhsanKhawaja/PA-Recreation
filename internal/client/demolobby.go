package client

import (
	"net"
	"slices"
	"strings"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// demoLobby opens a lobby for a screenshot (Config.DemoMenu): "lobby" the host's, with
// three others who joined, two who watch, three computers and a place that is open; "lobby-new" as it is
// when it opens; "lobby-guest" the first one as one of the others sees it. The others are
// in it for real, over this computer's own network. With "-rules" behind it bounties and
// sudden death are on.
func (a *App) demoLobby(demo string) {
	demo, ruled := strings.CutSuffix(demo, "-rules")
	if demo != "lobby" && demo != "lobby-new" && demo != "lobby-guest" {
		return
	}
	st := &a.menu.setup
	if st.Teams, st.TeamCount = [MaxSlots]uint8{1, 2}, 2; ruled {
		st.Rules = slices.IndexFunc(matchRules, func(r matchRule) bool { return r.sandbox })
	}
	n := 2 // slots in use
	if demo != "lobby-new" {
		n = MaxSlots
		st.Planets, st.seedText = 7, "12"
		st.Teams, st.TeamCount = [MaxSlots]uint8{1, 2, 1, 2, 1, 2, 3, 3}, 3
		st.Levels, st.Styles = [MaxSlots]uint8{4: 2, 5: 0, 6: 1}, [MaxSlots]uint8{4: 1, 5: 3, 6: 2}
		st.Rates = [MaxSlots]int8{1: 5, 4: -3}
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
		for i, name := range []string{"Marta", "Jonas", "Kim"} {
			c, err := net.Dial("tcp", l.Addr().String())
			if err != nil {
				return
			}
			g, err := netplay.Join(c, name, demo)
			if err != nil {
				return
			}
			g.Ready(i != 1)
			if i == 1 {
				guest = g
			}
		}
		for _, name := range []string{"Lena", "Tomas"} {
			if c, err := net.Dial("tcp", l.Addr().String()); err == nil {
				netplay.JoinWith(c, netplay.JoinConfig{Name: name, Check: demo, Watch: true})
			}
		}
		for i := 4; i < 7; i++ {
			h.SetSlot(i, netplay.SlotAI)
		}
		time.Sleep(1500 * time.Millisecond) // for the lobby to get there, and the first ping
		if demo == "lobby-guest" {
			a.net = &session{net: guest, raw: string(raw), setup: *st}
		}
	}
	a.menu.push(mmOnline)
	a.openLobby()
}
