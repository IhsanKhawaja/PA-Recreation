package client

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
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
		if got.Seed != 77 || got.Size != 2 || got.Planets != 3 || got.Metal != 1 || got.seedText != "77" || got.Designed != st.Designed || got.TeamCount != 2 {
			t.Errorf("%+v", got)
		}
		if want := *st.System(); *got.System() != want || st.Designed && want != s {
			t.Error("another system than", want.Home.Name)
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
	bad := []string{``, `7`, `null`, `{}`, `{"Seed":1,"Size":3,"Planets":2}`, `{"Size":-1,"Planets":2}`, `{"Planets":0}`, `{"Planets":17}`, `{"Planets":2,"New":true}`, `{"Planets":2,"Cards":33}`,
		`{"Planets":2,"Metal":3}`, `{"Planets":2,"Metal":-1}`, `{"Planets":2,"Teams":[1,33,0,0]}`, `{"Planets":2,"Levels":[0,5,0,0]}`, `{"Planets":2,"Styles":[0,12,0,0]}`, `{"Planets":2,"Quiet":4}`, `{"Planets":2,"Quiet":-1}`, `{"Planets":2,"Rates":[0,41,0,0]}`, `{"Planets":2,"Rates":[-11,0,0,0]}`, `{"Planets":2,"System":{}}`, `{"Planets":2,"System":[1]}`,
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

func TestLobbyHint(t *testing.T) {
	l := netplay.Lobby{}
	l.Slots[0] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "A", Ready: true}
	l.Slots[1] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "B"}
	l.Slots[2] = netplay.Slot{Kind: netplay.SlotAI}
	if h := lobbyHint(l, true); !strings.Contains(h, "B") {
		t.Error(h)
	}
	l.Slots[1].Ready = true
	if h := lobbyHint(l, true); h != "" { // the others are open
		t.Error(h)
	}
	if n := players(l); n != 3 {
		t.Error(n, "players")
	}
}

// The lobby has the setup screen's cards, with places for others to join.
func TestLobbyCards(t *testing.T) {
	ui, u, st := newOnlineUI(), newSetupUI(), defaultSetup()
	lu := &ui.lobby
	u.lobby = lu
	k := &lu.now.Slots
	for i := range k {
		k[i].Kind = netplay.SlotClosed
	}
	k[0], k[1] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "Ann"}, netplay.Slot{Kind: netplay.SlotOpen}
	click := func(r wRect) menuAction {
		t.Helper()
		act := u.update(&st, u.layout(&st, 1280, 800).seed, clickAt(r))
		for _, c := range lu.set { // as the host does
			k[c.slot] = netplay.Slot{Kind: c.kind}
		}
		lu.set = lu.set[:0]
		u.layout(&st, 1280, 800)
		return act
	}
	c := &u.teams
	click(wRect{})
	click(c.ai[2].R)
	click(c.person[1].R)
	click(c.add.R)
	const o, a, x = netplay.SlotOpen, netplay.SlotAI, netplay.SlotClosed
	kinds := func() (out [7]netplay.SlotKind) {
		for i := range out {
			out[i] = k[i+1].Kind
		}
		if slices.ContainsFunc(k[8:], func(s netplay.Slot) bool { return s.Kind != x }) {
			t.Errorf("one of the later slots isn't closed: %v", k)
		}
		return out
	}
	if kinds() != [7]netplay.SlotKind{o, a, o, o, x, x, x} || st.Teams != [MaxSlots]uint8{1, 2, 2, 1, 3} {
		t.Fatalf("slots %v, teams %v", kinds(), st.Teams)
	}
	k[1] = netplay.Slot{Kind: netplay.SlotPlayer, Name: "Bo"}
	click(c.remove[1].R) // Bo has to go, and nobody else moves up
	click(c.move[2].R)
	if kinds() != [7]netplay.SlotKind{x, a, o, o, x, x, x} || st.Teams != [MaxSlots]uint8{1, 0, 3, 1, 3} {
		t.Fatalf("without Bo: slots %v, teams %v", kinds(), st.Teams)
	}
	click(c.drop[3].R)
	if kinds() != [7]netplay.SlotKind{x, x, o, x, x, x, x} || st.Teams != [MaxSlots]uint8{1, 0, 0, 1} || st.TeamCount != 2 {
		t.Fatalf("without team 3: slots %v, teams %v of %d", kinds(), st.Teams, st.TeamCount)
	}
	for range MaxSlots {
		click(c.ai[2].R)
	}
	if c.seats.count() != MaxSlots || c.seatID(&st, 3) != 0 || c.seatID(&st, 4) != 4 {
		t.Errorf("full: %v", c.seats)
	}
	if act := click(u.start.R); act != maStart {
		t.Error(act)
	}

	// A guest can only take a place, and say that they are ready.
	lu.now.You = 1
	if act := lu.updateGuest(clickAt(lu.take[3].R), clickAt(lu.take[3].R)); act != maNone || lu.taken != 3 {
		t.Errorf("a guest took %d, action %v", lu.taken, act)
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
	if k := guest.net.net.Lobby().Slots; k[1].Name != "Bo" || k[2].Kind != netplay.SlotClosed {
		t.Errorf("a new lobby is %+v", k)
	}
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
	if n := host.net.news; len(n) != 1 || n[0].text != "Bo (allies): ally" || len(host.ping.tiles) != 1 {
		t.Error(n, host.ping.tiles)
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

// The host of a lobby leaves, and one of the two guests has its place. Then that
// one starts the match and leaves it too, and the last one plays on.
func TestHostHandsOver(t *testing.T) {
	onlineTest = func(o *connect.Options) { o.STUN, o.Loopback = []string{"stun:127.0.0.1:9"}, true } // no test goes out to the internet
	defer func() { onlineTest = nil }()
	var as []*App
	for _, name := range []string{"Ann", "Bo", "Cem"} {
		a := &App{settings: DefaultSettings()}
		a.cfg.OnlineCheck = func() string { return "same" }
		a.menu.setup = defaultSetup()
		a.settings.Online.Name, a.settings.Online.MeetingPoint = name, "none"
		as = append(as, a)
		defer a.leaveOnline()
	}
	ann, bo, cem := as[0], as[1], as[2]
	if err := ann.hostMatch(); err != nil {
		t.Skip("the game's port is taken here:", err)
	}
	ann.menu.setup.Teams, ann.menu.setup.Planets = [MaxSlots]uint8{1, 2, 3}, 4
	ann.net.sendMatch(ann.menu.setup)
	ann.net.host.SetSlot(2, netplay.SlotOpen)
	wait := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); !f(); time.Sleep(2 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("waited in vain for", what)
			}
			for _, a := range as {
				if a.net == nil || a.net.began {
					continue
				}
				if a.net.net != nil {
					if _, started := a.net.net.Started(); started { // the test begins it
						continue
					}
				}
				if a.onlineFrame(); a.net == nil {
					t.Fatal(a.settings.Online.Name, a.menu.notice)
				}
			}
		}
	}
	for _, a := range as[1:] {
		a.menu.push(mmOnline)
		a.joinMatch("127.0.0.1")
		wait("a guest", func() bool { return a.net.net != nil && a.menu.top() == mmLobby })
	}
	wait("the guests' connection", func() bool { name, without := ann.net.host.Heir(); return name == "Bo" && without == nil })
	if line := hostLeaves(ann.net.host.Heir()); line != leaveCosts {
		t.Error(line)
	}
	mine := bo.menu.setup
	ann.leaveOnline()
	wait("Bo's lobby", func() bool {
		return bo.net.host != nil && cem.net.net.Lobby().Slots[0].Name == "Bo" && cem.net.note != ""
	})
	if st := bo.menu.setup; st.Teams != [MaxSlots]uint8{2, 1, 3} || st.Planets != 4 || bo.menu.top() != mmLobby || len(bo.menu.stack) != 2 {
		t.Errorf("Bo's lobby has %+v, screens %v", st, bo.menu.stack)
	}
	if bo.net.note != "The host has left. You are the host now." || cem.net.note != "Bo is the host now." {
		t.Errorf("Bo reads %q, Cem %q", bo.net.note, cem.net.note)
	}
	if bo.net.listen == nil {
		t.Error("nobody can join Bo")
	}
	bo.menu.setup.Metal = 2
	wait("Bo's change", func() bool { return cem.net.setup.Metal == 2 })
	cem.net.net.Ready(true)
	wait("the start", func() bool { return bo.net.host.Start() == nil })
	var sims []*fakeOnline
	for _, a := range as[1:] {
		wait("the match", func() bool { _, on := a.net.net.Started(); return on })
		a.net.poll()
		a.net.began = true
		a.net.net.Loaded()
		sims = append(sims, &fakeOnline{Client: a.net.net})
	}
	run := func(n int, sims ...*fakeOnline) {
		wait("turns", func() bool {
			done := true
			for _, s := range sims {
				if s.Ready() > 0 && s.n < n {
					s.Step(nil)
				}
				done = done && s.n >= n
			}
			return done
		})
	}
	run(20, sims...)
	bo.leaveOnline()
	if bo.menu.setup.Slots != mine.Slots || bo.menu.setup.Teams != mine.Teams {
		t.Error("Bo's own setup is gone")
	}
	run(60, sims[1])
	cem.takeHost()
	cem.net.matchFrame(0.01, false)
	var said []string
	for _, n := range cem.net.news {
		said = append(said, n.text)
	}
	if s := strings.Join(said, " "); s != "Bo left. You are the host now." || cem.net.host == nil || cem.net.listen == nil {
		t.Errorf("Cem reads %q", s)
	}
}

func TestTroubleLine(t *testing.T) {
	for want, tr := range map[string]netplay.Trouble{
		"Waiting for Ann  7 s":                     {Host: "Ann", Next: "Bo", In: 6200 * time.Millisecond},
		"Waiting for Ann":                          {Host: "Ann", In: 6200 * time.Millisecond},
		"Ann left. Moving the match to a new host": {Host: "Ann", Gone: true},
	} {
		if got := troubleLine(tr); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	if s := hostLeaves("Bo", []string{"Cem", "Dora"}); !strings.Contains(s, "Cem and Dora can't go on") {
		t.Error(s)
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

// Whoever takes the host's place keeps their team and what they make.
func TestMovedToHostKeepsTheirOwn(t *testing.T) {
	st := defaultSetup()
	st.Teams, st.Rates = [MaxSlots]uint8{1, 2, 3}, [MaxSlots]int8{5, 0, -3}
	raw, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeMatch(movedToHost(raw, 2))
	if err != nil || got.Teams[0] != 3 || got.Teams[2] != 1 || got.Rates[0] != -3 || got.Rates[2] != 5 {
		t.Errorf("teams %v, rates %v, %v", got.Teams, got.Rates, err)
	}
}
