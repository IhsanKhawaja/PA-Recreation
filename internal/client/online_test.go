package client

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestMatchSettingsArriveWhole(t *testing.T) {
	st := defaultSetup()
	st.seedText, st.Size, st.Planets, st.Metal = "77", 2, 3, 1
	for _, s := range append([]planetspec.System{{}}, planetspec.Premade()...) {
		if st.Designed = s != (planetspec.System{}); st.Designed {
			st.Design = &s
		}
		b, err := encodeMatch(st)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeMatch(b)
		if err != nil {
			t.Fatal(err)
		}
		if got.Seed != 77 || got.Size != 2 || got.Planets != 3 || got.Metal != 1 || got.seedText != "77" || got.Designed != st.Designed {
			t.Errorf("%+v", got)
		}
		if st.Designed && *got.System() != s {
			t.Error("another system than", s.Home.Name)
		}
	}
}

// The largest system there can be fits the message that tells the others.
func TestLargestSystemTravels(t *testing.T) {
	s := planetspec.Default().System()
	for s.Add(s.NewMoon(999_999)) {
	}
	s = s.Settle(0)
	for n := 1; n <= s.Bodies(); n++ {
		*s.Body(n) = s.Body(n).Typical(planetspec.Volcano)
		for i := range planetspec.MaxAllStamps / s.Bodies() {
			s.Body(n).Stamps = s.Body(n).Stamps.With(planetspec.Stamp{Tool: planetspec.Hill, At: placeAt(float64(i), 0.3), Size: 99, Level: 0.77})
		}
	}
	s = s.Settle(0)
	st := defaultSetup()
	st.Design, st.Designed = &s, true
	b, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 32<<10 { // netplay's maxSettings
		t.Errorf("%d bytes", len(b))
	}
	if got, err := decodeMatch(b); err != nil || *got.System() != s {
		t.Errorf("it arrived otherwise: %v", err)
	}
}

// The settings come from somebody else's computer.
func TestMatchSettingsAreChecked(t *testing.T) {
	good, _ := planetspec.Premade()[0].Encode()
	bad := []string{``, `7`, `null`, `{}`, `{"Seed":1,"Size":3,"Planets":2}`, `{"Size":-1,"Planets":2}`, `{"Planets":0}`, `{"Planets":5}`,
		`{"Planets":2,"Metal":3}`, `{"Planets":2,"Metal":-1}`, `{"Planets":2,"Teams":[1,3,0,0]}`, `{"Planets":2,"Levels":[0,4,0,0]}`, `{"Planets":2,"Styles":[0,5,0,0]}`, `{"Planets":2,"Attack":5}`, `{"Planets":2,"Attack":-1}`, `{"Planets":2,"System":{}}`, `{"Planets":2,"System":[1]}`,
		`{"Planets":2,"System":` + strings.Replace(string(good), `"radius": 500`, `"radius": 500000`, 1) + `}`}
	for _, s := range bad[:len(bad)-1] {
		if _, err := decodeMatch(json.RawMessage(s)); err == nil {
			t.Error("took", s)
		}
	}
	rng := rand.New(rand.NewPCG(1, 1))
	whole := []byte(`{"Seed":1,"Size":1,"Planets":2,"Metal":0,"System":` + string(good) + `}`)
	for range 2000 { // whatever it takes is something the setup screen could have made
		b := append([]byte(nil), whole...)
		for range 1 + rng.IntN(3) {
			b[rng.IntN(len(b))] = "0123456789-.e\"{},"[rng.IntN(17)]
		}
		st, err := decodeMatch(b)
		if err != nil {
			continue
		}
		if st.System() == nil {
			continue
		}
		if err := st.System().Check(); err != nil {
			t.Fatalf("%s: %v", b, err)
		}
	}
}

func TestTurnClock(t *testing.T) {
	var c turnClock
	if s := c.speed(1); s != 1 {
		t.Error("in step, but at speed", s)
	}
	if s := c.speed(clockMany + 5); s < 1.5 {
		t.Error("far behind, but at speed", s)
	}
	if s := c.speed(1000); s > 5 {
		t.Error("too fast to watch:", s)
	}

	// A connection that delivers evenly, then one that is up to 120 ms late: the
	// game waits at first, then has enough in hand.
	run := func(late float64) (stalls int, spare int) {
		rng := rand.New(rand.NewPCG(1, uint64(late*1000)))
		var c turnClock
		var due []float64
		for i := range 4000 {
			d := float64(i)*0.05 + rng.Float64()*late
			if i > 0 {
				d = max(d, due[i-1]) // in order
			}
			due = append(due, d)
		}
		played, acc, held := 0, 0.0, false
		for now := 0.0; now < 190; now += 1.0 / 60 {
			there := 0
			for played+there < len(due) && due[played+there] <= now {
				there++
			}
			acc += c.speed(there) / 60
			for acc >= 0.05 {
				if there == 0 {
					acc = 0.05
					if !held && now > 20 {
						stalls++
					}
					held = true
					break
				}
				held = false
				played, there, acc = played+1, there-1, acc-0.05
				c.stepped(there)
			}
			spare = there
		}
		return stalls, spare
	}
	if n, spare := run(0.005); n > 60 || spare > 3 {
		t.Errorf("steady: waited %d times in 3 minutes, %d turns behind", n, spare)
	}
	if n, spare := run(0.12); n > 60 || spare > 6 {
		t.Errorf("uneven: waited %d times in 3 minutes, %d turns behind", n, spare)
	} else {
		t.Log("uneven: waits", n, "behind", spare)
	}
}

func TestLobbyLists(t *testing.T) {
	ui := newOnlineUI()
	u := &ui.lobby
	l := netplay.Lobby{}
	l.Slots[0] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "A", Ready: true}
	l.Slots[2] = netplay.Slot{Kind: netplay.SlotAI}
	levels := [MaxSlots]uint8{0, 0, 2}
	u.show(l, levels)
	if d := u.slots[2]; d.Options[d.Sel] != "Hard AI" {
		t.Error(d.Options, d.Sel)
	}
	for i, o := range u.slots[1].Options { // what a choice says is what it does
		ai := u.pick(1, i)
		if u.setSlot != 1 || slotState(netplay.Slot{Kind: u.setSlotK}, u.setLevel) != o || ai != (i > 1) {
			t.Errorf("%q does %v", o, u.setSlotK)
		}
	}
	u.slots[1].open()
	l.Slots[1] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "B"}
	u.show(l, levels)
	if u.slots[1].Open {
		t.Error("the list is still open over somebody who came in")
	}
	if d := u.slots[1]; d.Options[d.Sel] != "Not ready" || d.Options[1] != "Remove" {
		t.Error(d.Options)
	}
	if u.pick(1, 1); u.setSlotK != netplay.SlotClosed {
		t.Error("Remove leaves the slot at", u.setSlotK)
	}
	if h := lobbyHint(l, true); !strings.Contains(h, "B") {
		t.Error(h)
	}
	if n := players(l); n != 3 {
		t.Error(n, "players")
	}
}

// The lobby has the setup screen's widgets, but its own slots.
func TestLobbyKeepsTheSetup(t *testing.T) {
	ui := newOnlineUI()
	u := newSetupUI()
	u.lobby = &ui.lobby
	st := defaultSetup()
	was := st.Slots
	l := u.layout(1280, 800)
	ui.lobby.show(netplay.Lobby{}, st.Levels)
	click := func(r wRect) menuAction {
		return u.update(&st, l.seed, wInput{MouseX: r.X + 5, MouseY: r.Y + 5, Pressed: true, Down: true})
	}
	click(ui.lobby.slots[2].R)
	click(ui.lobby.slots[2].ItemRect(2))
	if ui.lobby.setSlot != 2 || ui.lobby.setSlotK != netplay.SlotAI {
		t.Error("picked", ui.lobby.setSlot, ui.lobby.setSlotK)
	}
	if st.Slots != was {
		t.Error("the skirmish slots changed too:", st.Slots)
	}
	for i := range u.teams {
		click(u.teams[i].R)
	}
	if st.Teams != [MaxSlots]uint8{1} {
		t.Error("teams", st.Teams, "with only the host there")
	}
	click(u.metal.R)
	click(u.metal.ItemRect(1))
	if st.Metal != 1 {
		t.Error("starting metal", st.Metal)
	}
	if act := click(u.start.R); act != maStart {
		t.Error(act)
	}
	for _, sh := range []int32{800, 900, 1080} {
		l = u.layout(1280, sh)
		if y := l.panel.Y + l.panel.H + 40; y > float32(sh) {
			t.Error("runs off a window of", sh, "pixels")
		}
	}
}

func TestOnlineScreenInput(t *testing.T) {
	u := newOnlineUI()
	u.layout(1280, 800)
	click := func(r wRect, busy bool) menuAction {
		return u.update(wInput{MouseX: r.X + 5, MouseY: r.Y + 5, Pressed: true, Down: true}, busy)
	}
	if click(u.whereR, false); u.focus.Cur != ouWhere || !u.typing() {
		t.Error("no focus on the code")
	}
	if a := click(u.join.R, false); a != maJoin || u.typing() {
		t.Error(a)
	}
	if a := click(u.create.R, false); a != maCreate {
		t.Error(a)
	}
	if a := click(u.create.R, true); a != maNone {
		t.Error("while connecting:", a)
	}
	if a := click(u.back.R, true); a != maBack {
		t.Error(a)
	}
}

// fakeOnline is a match without a simulation.
type fakeOnline struct {
	*netplay.Client
	n      int
	turn   []protocol.Command
	played bool
}

func (f *fakeOnline) LastTurn() ([]protocol.Command, bool) { return f.turn, f.played }
func (f *fakeOnline) Ready() int                           { return f.Waiting() }
func (f *fakeOnline) Step([]protocol.Command) {
	if f.turn, f.played = f.Turn(); f.played {
		f.n++
		f.Stepped(func() uint64 { return 1 })
	}
}
func (f *fakeOnline) Snapshot() protocol.Snapshot { return protocol.Snapshot{} }

// Two copies of the game, from the first click on: one makes a match, the
// other joins it by address, they play, and one leaves.
func TestSessions(t *testing.T) {
	host, guest := &App{settings: DefaultSettings()}, &App{settings: DefaultSettings()}
	for _, a := range []*App{host, guest} {
		a.cfg.OnlineCheck = func() string { return "same" }
		a.menu.setup = defaultSetup()
	}
	host.settings.Online.Name, guest.settings.Online.Name = "Ann", "Bo"
	host.settings.Online.MeetingPoint = "none" // no test goes out to the internet
	if err := host.hostMatch(); err != nil {
		t.Skip("the game's port is taken here:", err)
	}
	defer host.leaveOnline()
	guest.joinMatch("127.0.0.1")
	defer guest.leaveOnline()
	wait := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); !f(); time.Sleep(2 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("waited in vain for", what)
			}
		}
	}
	wait("the guest", func() bool {
		_, _, err := guest.net.poll()
		if err != nil {
			t.Fatal(err)
		}
		return guest.net.net != nil && guest.net.raw != ""
	})
	host.menu.setup.Metal = 2
	host.menu.setup.Teams = [MaxSlots]uint8{1, 2, 1}
	raw, _ := encodeMatch(host.menu.setup)
	host.net.host.SetSettings(raw)
	wait("the change", func() bool {
		guest.net.poll()
		return guest.net.setup.Metal == 2 && guest.net.setup.Teams == host.menu.setup.Teams
	})
	guest.net.net.Ready(true)
	wait("the start", func() bool { return host.net.host.Start() == nil })
	for _, a := range []*App{host, guest} {
		wait("the match", func() bool {
			_, on, err := a.net.poll()
			if err != nil {
				t.Fatal(err)
			}
			return on
		})
		a.net.began = true
		a.net.net.Loaded()
		a.sim = &fakeOnline{Client: a.net.net}
	}
	for _, a := range []*App{host, guest} {
		wait("turns", func() bool {
			if a.turnThere() {
				a.sim.Step(nil)
			}
			return a.sim.(*fakeOnline).n > 5
		})
	}
	if raw := string(guest.net.raw); raw != string(guest.net.net.Lobby().Settings) {
		t.Error("the guest plays another match")
	}
	// Chat: the guest writes to everybody, then to allies the host isn't one of.
	defer func() { playerTeams = [MaxSlots + 1]uint8{} }()
	host.curr = protocol.Snapshot{Tick: 40, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}, Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}}
	guest.curr = host.curr
	guest.keys, host.keys = DefaultActionMap(), DefaultActionMap()
	write := func(text string) {
		for _, k := range []int32{rl.KeyEnter, rl.KeyA} {
			if !guest.chatKey(k) {
				t.Fatal("a key went past the chat")
			}
		}
		guest.net.chat.text = text
		guest.chatKey(rl.KeyEnter)
	}
	hears := func(n int) func() bool {
		return func() bool {
			for _, s := range host.net.net.Said() {
				host.hear(s)
			}
			return len(host.net.news) >= n
		}
	}
	if guest.chatKey(rl.KeyA) {
		t.Error("the chat took a letter while it was closed")
	}
	write("hello")
	wait("the chat", hears(1))
	if n := host.net.news[0].text; n != "Bo: hello" {
		t.Error(n)
	}
	host.net.news = nil
	host.curr.Players[0].Team, host.curr.Players[1].Team = 1, 1
	learnTeams(&host.curr)
	write("ally")
	guest.net.net.Say(netplay.Say{Allies: true, Body: 1, Pos: mathx.Vec3{X: 500}})
	wait("the ally's place", func() bool { hears(9)(); return len(host.points) == 1 })
	if n := host.net.news; len(n) != 1 || n[0].text != "Bo (allies): ally" || len(host.alerts.active) != 1 {
		t.Error(n, host.alerts.active)
	}
	host.hear(netplay.Say{Player: 3, Name: "Cy", Allies: true, Text: "secret"})
	if len(host.net.news) != 1 {
		t.Error("the host heard another team")
	}
	host.net.news = nil
	guest.net.net.Pause(true)
	wait("the pause", func() bool { return strings.Contains(host.net.waitingFor(), "Bo has paused") })
	guest.net.net.Pause(false)
	guest.leaveOnline()
	wait("the news", func() bool { host.net.matchFrame(0.01, false); return len(host.net.news) > 0 })
	if n := host.net.news[0].text; n != "Bo left." {
		t.Error(n)
	}
	host.net.matchFrame(newsTime, false)
	if len(host.net.news) > 0 {
		t.Error("old news stay")
	}
}

func TestPlayerNames(t *testing.T) {
	defer func() { playerNames = nil }()
	playerNames = map[protocol.PlayerID]string{1: "Ann"}
	if playerName(1) != "Ann" || playerName(2) != "Player 2" || winner(2) != "player 2" {
		t.Error(playerName(1), playerName(2), winner(2))
	}
	if s := listed([]string{"A", "B", "C"}); s != "A, B and C" {
		t.Error(s)
	}
}
