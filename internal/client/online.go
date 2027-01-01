package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// Matches with other people (NET-3): getting into one and out again, and the
// clock while it runs. onlinemenu.go has the screens before it, onlinehud.go
// what is shown during it. Pure: no raylib calls.

// OnlineSim is the Sim of a match over the network: a Step plays the next of the
// host's turns, and one has to be there.
type OnlineSim interface {
	Sim
	Ready() int                           // turns waiting
	Send(orders []protocol.Command)       // they come back in one of the next turns
	LastTurn() ([]protocol.Command, bool) // what the last Step played, if it did
}

// OnlineGame makes an OnlineSim (cmd/game does).
type OnlineGame func(c *netplay.Client, begin netplay.Start, st GameSetup) (OnlineSim, []protocol.TerrainData)

// localPlayer is the player this client controls: 1, except in a match that
// somebody else hosts.
var localPlayer protocol.PlayerID = 1

// playerNames are the names of a match with other people, by player.
var playerNames map[protocol.PlayerID]string

// playerName is what to call a player.
func playerName(id protocol.PlayerID) string {
	if n := playerNames[id]; n != "" {
		return n
	}
	return fmt.Sprintf("Player %d", id)
}

// matchSettings is what the host decides and everybody has to have the same:
// the setup screen's left column.
type matchSettings struct {
	Seed    uint64
	Size    int
	Planets int
	Belt    int `json:",omitempty"` // how many asteroids a new system has: an index into beltChoices
	Metal   int
	New     bool            `json:",omitempty"` // Planets of a new system, which is System
	Teams   [MaxSlots]uint8 // by slot (teams.go)
	Cards   int             `json:",omitempty"` // how many teams the lobby shows
	Shared  uint64          `json:",omitempty"` // those of them that have one army together (shared.go)
	Levels  [MaxSlots]uint8 // the same (levels.go)
	Styles  [MaxSlots]uint8 // the same (styles.go)
	Rates   [MaxSlots]int8  // the same (levels.go)
	Quiet   int             // when the computers may first attack (styles.go)
	Rules   int             `json:",omitempty"` // the match's rules (rules.go)
	Limit   int             `json:",omitempty"` // what nobody can build (defs/limits.go)
	System  json.RawMessage `json:",omitempty"` // planetspec's own format
	Land    uint8           `json:",omitempty"` // where the computers land (starts.go); System says on what planets anybody can
	War     *war.Plan       `json:",omitempty"` // the match of the war it is, never in one with others
	Battle  *galaxy.Battle  `json:",omitempty"` // the same for a battle of the galactic war
}

// encodeMatch is st for the other players.
func encodeMatch(st GameSetup) (json.RawMessage, error) {
	st = st.parsed()
	m := matchSettings{Seed: st.Seed, Size: st.Size, Planets: st.Planets, Belt: st.Belt, Metal: st.Metal, New: st.New && !st.Designed, Teams: st.Teams, Cards: st.TeamCount, Shared: st.Shared, Levels: st.Levels, Styles: st.Styles, Rates: st.Rates, Quiet: st.Attack, Rules: st.Rules, Limit: st.Limit, Land: st.Land, War: st.War, Battle: st.Battle}
	if s := st.System(); s != nil {
		b, err := s.Encode()
		if err != nil {
			return nil, err
		}
		m.System = b
	}
	return json.Marshal(m)
}

// decodeMatch is the setup that a host sent. It comes from somebody else's
// computer, so it has to be one that this game's own screen could have made.
func decodeMatch(b json.RawMessage) (GameSetup, error) {
	var m matchSettings
	if err := json.Unmarshal(b, &m); err != nil {
		return GameSetup{}, err
	}
	if m.Size < 0 || m.Size >= len(SizeNames) || m.Planets < 1 || m.Planets > MaxPlanets || m.Belt < 0 || m.Belt >= len(beltChoices) || m.Metal < 0 || m.Metal >= len(StartMetals()) ||
		slices.Max(m.Teams[:]) > maxTeams || m.Cards < 0 || m.Cards > maxTeams || m.Shared&1 != 0 || m.Shared>>(maxTeams+1) != 0 || m.New && len(m.System) == 0 || int(slices.Max(m.Levels[:])) >= len(aiLevels) ||
		int(slices.Max(m.Styles[:])) >= len(aiStyles) || slices.Min(m.Rates[:]) < lowRate || slices.Max(m.Rates[:]) > highRate || m.Quiet < 0 || m.Quiet >= len(attackChoices) || m.Rules < 0 || m.Rules >= len(matchRules) || m.Limit < 0 || m.Limit >= len(defs.Limits) || int(m.Land) >= len(landChoices) {
		return GameSetup{}, errors.New("a match that can't be")
	}
	if m.War != nil {
		if err := m.War.Check(); err != nil {
			return GameSetup{}, err
		}
		return warSetup(*m.War), nil
	}
	if m.Battle != nil {
		if err := m.Battle.Check(); err != nil {
			return GameSetup{}, err
		}
		return battleSetup(*m.Battle), nil
	}
	st := GameSetup{Seed: m.Seed, Size: m.Size, Planets: m.Planets, Belt: m.Belt, Metal: m.Metal, New: m.New, Teams: m.Teams, TeamCount: m.Cards, Shared: m.Shared, Levels: m.Levels, Styles: m.Styles, Rates: m.Rates, Attack: m.Quiet, Rules: m.Rules, Limit: m.Limit, Land: m.Land, seedText: fmt.Sprint(m.Seed)}
	if len(m.System) > 0 {
		s, err := planetspec.Decode(m.System)
		if err != nil {
			return GameSetup{}, err
		}
		if m.New {
			st.Made = &s
		} else {
			st.Design, st.Designed = &s, true
		}
	}
	return st, nil
}

// hostedMatch is decodeMatch for one with other people, which the war has none of.
func hostedMatch(b json.RawMessage) (GameSetup, error) {
	st, err := decodeMatch(b)
	if err == nil && st.ofWar() {
		return GameSetup{}, errors.New("a match that can't be")
	}
	return st, err
}

// withPlayers is st with n slots filled.
func (st GameSetup) withPlayers(n int) GameSetup {
	st.Slots = [MaxSlots]SlotKind{SlotYou}
	for i := 1; i < min(n, MaxSlots); i++ {
		st.Slots[i] = SlotAI
	}
	return st
}

// session is a match with other people, from the first try to join it on.
type session struct {
	// Joining: the result comes in when there is one.
	where   string // what the player typed
	joining chan joined
	cancel  context.CancelFunc

	host   *netplay.Host     // the host's
	listen *connect.Listener // the host's: who has lost the connection finds the match again there
	net    *netplay.Client
	way    connect.Way // how a guest got here

	setup GameSetup // what the host has chosen
	raw   string    // that, as it was sent
	began bool
	late  bool // it had when this player came, who watches it

	frames   int     // of the match, for recordings
	over     int     // of them since its end
	stalled  float64 // seconds the game has waited for a turn
	clock    turnClock
	news     []newsLine
	chat     chatLine
	toldKeys bool                // the line about pings has been shown
	left     string              // who left a match that was still on, last
	gone     []protocol.PlayerID // everybody who has left it
	broke    string              // why the match can't go on

	find   *finder   // for coming back (rejoin.go)
	replay *replayed // the match is played from its start again, to come back
	back   bool      // this run of the game comes back into a match that another one was in
	kept   time.Time // when the ticket was written

	note     string     // the lobby's: that somebody has the host's place now
	noted    float64    // seconds that it still shows
	demoCode string     // shown for a picture (demolobby.go)
	mine     *GameSetup // the host's: who the setup screen had, for afterwards
}

type joined struct {
	net *netplay.Client
	way connect.Way
	err error

	gone bool // there is no way back into that match
}

// newsLine is something that happened to a player, or that one said, shown for
// a while.
type newsLine struct {
	text string
	left float64  // seconds
	col  rl.Color // zero = white
}

// leaving are sessions that still say goodbye.
var leaving sync.WaitGroup

// finishOnline lets them, before the game exits.
func finishOnline() {
	done := make(chan struct{})
	go func() { leaving.Wait(); connect.Finish(2 * time.Second); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}

func (a *App) onlineOptions() connect.Options {
	p := a.settings.Online.MeetingPoint
	if a.cfg.MeetingPoint != "" {
		p = a.cfg.MeetingPoint
	}
	o := connect.Options{Port: connect.Port, Log: func(f string, v ...any) { fmt.Printf("online: "+f+"\n", v...) }}
	o.Meet(p)
	if onlineTest != nil {
		onlineTest(&o)
	}
	return o
}

// onlineTest changes how tests connect, nil otherwise.
var onlineTest func(*connect.Options)

// hostMatch opens a match that others can join: with a place for one of them against
// the host, until the host changes that.
func (a *App) hostMatch() (err error) {
	mine := a.menu.setup
	st := &a.menu.setup
	st.Slots, st.Teams, st.TeamCount = [MaxSlots]SlotKind{SlotYou, SlotAI}, [MaxSlots]uint8{1, 2}, 2
	st.Shared = 0
	st.Levels, st.Styles, st.Rates = [MaxSlots]uint8{}, [MaxSlots]uint8{}, [MaxSlots]int8{}
	defer func() {
		if err != nil {
			*st = mine
		}
	}()
	raw, err := encodeMatch(a.menu.setup.chosen())
	if err != nil {
		return err
	}
	f := &finder{o: a.onlineOptions()}
	l, err := connect.Listen(f.o)
	if err != nil {
		return err
	}
	f.own(l)
	cfg := a.joinConfig(f, a.settings.Online.Name)
	h := netplay.NewHost(netplay.HostConfig{Check: cfg.Check, Settings: raw, Interval: cfg.Interval, Log: cfg.Log, Keep: cfg.Keep, Wait: cfg.Wait, Watchers: netplay.MaxWatchers, Delay: netplay.WatchDelay})
	cfg.Own = h
	for i := 2; i < MaxSlots; i++ {
		h.SetSlot(i, netplay.SlotClosed)
	}
	go h.Serve(l)
	c, err := netplay.JoinWith(h.Local(), cfg)
	if err != nil {
		h.Close()
		return err
	}
	a.net = &session{host: h, listen: l, find: f, net: c, raw: string(raw), setup: a.menu.setup, mine: &mine}
	return nil
}

// joinMatch starts to join the match at where, one that has begun as a spectator. onlineFrame takes the result.
func (a *App) joinMatch(where string) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &finder{o: a.onlineOptions(), where: strings.TrimSpace(where)}
	s := &session{where: f.where, joining: make(chan joined, 1), cancel: cancel, find: f}
	cfg := a.joinConfig(f, a.settings.Online.Name)
	go func() {
		c, err := connect.Dial(ctx, f.o, where)
		if err != nil {
			s.joining <- joined{err: err}
			return
		}
		n, err := netplay.JoinWith(c, cfg)
		s.joining <- joined{net: n, way: c.Way, err: err}
	}()
	a.net = s
}

// movedToHost is the match for when the guest in slot from has the host's place,
// which is slot 0: they stay in their team, and the place they had is open.
func movedToHost(raw json.RawMessage, from int) json.RawMessage {
	st, err := hostedMatch(raw)
	if err != nil {
		return raw
	}
	st.Teams[0], st.Teams[from] = st.Teams[from], st.Teams[0]
	st.Levels[0], st.Levels[from] = st.Levels[from], st.Levels[0]
	st.Styles[0], st.Styles[from] = st.Styles[from], st.Styles[0]
	st.Rates[0], st.Rates[from] = st.Rates[from], st.Rates[0]
	if m, err := encodeMatch(st); err == nil {
		return m
	}
	return raw
}

// takeHost makes this player the host when the one there was is gone and this
// computer has taken its place (netplay's handover.go). In the lobby they get
// the host's buttons, and others can join them with the same code.
func (a *App) takeHost() {
	s := a.net
	if s == nil || s.net == nil || s.host != nil || s.net.Host() == nil {
		return
	}
	s.host = s.net.Host()
	if s.began { // for those who have lost the connection; the lobby's code is known to all
		s.serve(a.onlineOptions(), s.net.Lobby().Code)
		return
	}
	l := s.host.Lobby()
	st, err := hostedMatch(l.Settings)
	if err != nil {
		return // it was good before; the lobby stays as it is
	}
	s.serve(a.onlineOptions(), l.Code)
	mine := a.menu.setup
	st.Slots, st.TeamCount = [MaxSlots]SlotKind{SlotYou, SlotAI}, max(st.TeamCount, 2)
	s.mine, s.raw, s.setup, a.menu.setup = &mine, string(l.Settings), st, st
	a.menu.pop() // the guest's lobby
	a.menu.online.lobby.look.delay.Sel = watchChoice(&l)
	a.openLobby()
}

// lobbyNews keeps the lobby's line about who has the host's place up to date.
func (s *session) lobbyNews(frame float64) {
	if n, ok := s.net.Successor(); ok {
		if s.note = n.Name + " is the host now."; n.You {
			s.note = "The host has left. You are the host now."
		} else {
			s.way = connect.Direct // the only one between guests
		}
		s.noted = 12
	}
	if s.noted -= frame; s.noted <= 0 {
		s.note = ""
	}
}

// drop leaves the match, if there is one, and says goodbye in the background.
func (s *session) drop() {
	if s == nil {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	if s.replay != nil {
		s.replay.stop.Store(true)
	}
	if s.net == nil && s.joining != nil {
		go func() {
			if j := <-s.joining; j.net != nil {
				j.net.Close()
			}
		}()
		return
	}
	leaving.Add(1)
	go func() {
		defer leaving.Done()
		if s.listen != nil {
			s.listen.Close()
		}
		if s.host != nil {
			s.host.Close()
		}
		if s.net != nil {
			s.net.Close()
		}
	}()
}

// leaveOnline is back to playing alone.
func (a *App) leaveOnline() {
	if a.net != nil && a.net.began && !a.net.lost() { // whoever leaves gives up their place, if anybody hears it
		a.forgetMatch()
	}
	if a.net != nil && a.net.mine != nil { // the rules stay as they were set, the players are its own
		st, m := &a.menu.setup, a.net.mine
		st.Slots, st.Teams, st.TeamCount, st.Levels, st.Styles, st.Rates = m.Slots, m.Teams, m.TeamCount, m.Levels, m.Styles, m.Rates
		st.Shared = 0
	}
	a.net.drop()
	a.net = nil
}

// poll takes what came from the network since the last frame. In the
// lobby it returns true once the match begins; an error ends the session.
func (s *session) poll() (begin netplay.Start, started bool, err error) {
	if s.net == nil {
		select {
		case j := <-s.joining:
			if j.err != nil {
				s.back = s.back && !j.gone
				return begin, false, j.err
			}
			s.net, s.way = j.net, j.way
		default:
			return begin, false, nil
		}
	}
	if begin, started = s.net.Started(); started && !s.began {
		if s.setup, err = hostedMatch(begin.Settings); err != nil {
			return begin, false, errors.New("The host's match can't be played here.")
		}
		return begin, true, nil
	}
	if err := s.net.Err(); err != nil {
		return begin, false, err
	}
	if l := s.net.Lobby(); s.host == nil && !s.began && string(l.Settings) != s.raw {
		st, err := hostedMatch(l.Settings)
		if err != nil {
			return begin, false, errors.New("The host's match can't be played here.")
		}
		s.raw, s.setup = string(l.Settings), st
	}
	return begin, false, nil
}

// players is how many a match started now would have.
func players(l netplay.Lobby) int {
	n := 0
	for _, s := range l.Slots {
		if s.Kind == netplay.SlotAI || s.Kind == netplay.SlotPlayer {
			n++
		}
	}
	return n
}

// homeAddress is this computer's address in its own network, or "".
func homeAddress() string {
	as, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			return n.IP.String()
		}
	}
	return ""
}

// ---------------------------------------------------------------- the clock

// turnClock decides how fast the game plays the turns it has. They come in
// every 50 ms, but not evenly. When one is late the game waits, and from then
// on has that much more in hand; when it has had turns to spare for a while it
// plays a little faster, because each of them is 50 ms that an order takes longer.
type turnClock struct {
	low, n int // the fewest left over after a step, of n steps
	spare  int // that, of the last look
}

const (
	clockLook = 40 // steps
	clockMany = 6  // more turns than that: this computer has fallen behind
)

// stepped is told how many turns are left after a step.
func (c *turnClock) stepped(left int) {
	if c.n == 0 || left < c.low {
		c.low = left
	}
	if c.n++; c.n >= clockLook {
		c.spare, c.n = c.low, 0
	}
}

// speed is how much faster than normal to play with waiting turns there.
func (c *turnClock) speed(waiting int) float64 {
	switch {
	case waiting > clockMany:
		return min(1+0.2*float64(waiting-clockMany), 5)
	case c.spare >= 2:
		return 1.05
	}
	return 1
}

// late is how long the game waits for a turn before it shows.
const late = 0.25

// waitingFor is the line about why the match stands still, or "".
func (s *session) waitingFor() string {
	if w, ok := s.net.Search(); ok && !w.Alone {
		return searchLine(w)
	}
	if n, ok := s.percent(); ok {
		return fmt.Sprintf("Catching up: %d%%", n)
	}
	if t, ok := s.net.Trouble(); ok {
		return troubleLine(t)
	}
	w, watches := s.net.Watched()
	switch st := s.net.Status(); {
	case st.Paused != "":
		return pausedBy(st.Paused) + " paused the match"
	case len(st.Waiting) > 0:
		return "Waiting for " + listed(st.Waiting)
	case watches && watchLine(w) != "":
		return watchLine(w)
	case s.stalled > 1.5 && !slices.ContainsFunc(st.Away, func(w netplay.Away) bool { return w.Wait > 0 }): // awayLines says more
		return "Waiting for the host"
	}
	return ""
}

// troubleLine is what a guest reads while the host isn't there.
func troubleLine(t netplay.Trouble) string {
	in := int(math.Ceil(t.In.Seconds()))
	switch {
	case t.Gone:
		return t.Host + " left. Moving the match to a new host"
	case t.Next == "" || in == 0:
		return "Waiting for " + t.Host
	}
	return fmt.Sprintf("Waiting for %s  %d s", t.Host, in)
}

// pausedBy is name and has, or you have.
func pausedBy(name string) string {
	if i := int(localPerson) - 1; i >= 0 && i < len(people) && name == people[i].Name {
		return "You have"
	}
	return name + " has"
}

// listed is names in a sentence.
func listed(names []string) string {
	if n := len(names); n > 7 { // too long to read
		return fmt.Sprintf("%s and %d others", strings.Join(names[:3], ", "), n-3)
	} else if n > 1 {
		return strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
	return strings.Join(names, "")
}

// newsTime is how long a line of news stays.
const newsTime = 8

// matchFrame is what a match over the network needs each frame: who has left,
// and whether it can go on. over: somebody has won already.
func (s *session) matchFrame(frame float64, over bool) {
	keep := s.news[:0]
	for _, n := range s.news {
		if n.left -= frame; n.left > 0 {
			keep = append(keep, n)
		}
	}
	s.news = keep
	for _, l := range s.net.News() {
		if !over && !l.Away && !l.Back && !l.Watch {
			s.gone = append(s.gone, l.Player)
			if army := peopleOf(netplay.ArmyOf(people, l.Player)); !slices.ContainsFunc(army, func(p netplay.Player) bool { return !slices.Contains(s.gone, p.ID) }) {
				s.left = armyName(army) // nobody plays it any more
			}
		}
		s.tell(newsLine{text: leftLine(l), left: newsTime})
	}
	if n, ok := s.net.Successor(); ok && !over {
		text := n.Name + " is the host now."
		if n.You {
			text = "You are the host now."
		}
		s.tell(newsLine{text: text, left: newsTime})
	}
	if err := s.net.Err(); err != nil && s.broke == "" {
		s.broke = err.Error()
	}
}

// onlineSim is the running match's Sim if it is one over the network.
func (a *App) onlineSim() (OnlineSim, bool) {
	if a.net == nil || !a.net.began {
		return nil, false
	}
	o, ok := a.sim.(OnlineSim)
	return o, ok
}

// turnThere reports whether the next step can be played. With exact timing
// (recordings) it waits for the turn.
func (a *App) turnThere() bool {
	o, ok := a.onlineSim()
	if ok && a.net.replay != nil {
		return false // the turns are for that one
	}
	if !ok || a.step.busy || o.Ready() > 0 {
		return true
	}
	for a.exactTiming() && a.net.net.Err() == nil {
		time.Sleep(time.Millisecond)
		if o.Ready() > 0 {
			return true
		}
	}
	return false
}

// addressRune is what can be in a join code or an address.
func addressRune(r rune) bool { return r > ' ' && r < 127 }

// prettyWhere is a code with its dash, or the address as it is.
func prettyWhere(s string) string {
	if c := meet.Normalize(s); c != "" {
		return meet.Pretty(c)
	}
	return s
}
