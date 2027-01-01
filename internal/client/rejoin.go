package client

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Coming back to a match with other people whose connection broke (netplay's
// back.go has the rules). While the game runs it looks for the match by itself.
// After a crash the main menu offers the way back, from a file with what that takes.

// ---------------------------------------------------------------- finding the match

// finder looks for the match's host wherever they may be now.
type finder struct {
	o     connect.Options
	where string // what this player typed to join, "" for whoever made the match

	mu   sync.Mutex
	mine []string // this computer's own certificates in this match
	n    int
}

// own notes that l is this computer's.
func (f *finder) own(l *connect.Listener) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mine = append(f.mine, l.Print())
}

// places are where the host may be: at the match's code, whoever has it now, and
// at the address that this player joined by.
func (f *finder) places(code string) (out []string) {
	if f.where != "" && meet.Normalize(f.where) == "" {
		out = append(out, f.where)
	}
	if code == "" {
		code = meet.Normalize(f.where)
	}
	if code != "" && f.o.Codes() {
		out = append(out, code)
	}
	return out
}

// dial is netplay's JoinConfig.Dial. It tries one place after the other, one each time.
func (f *finder) dial(ctx context.Context, code string) (net.Conn, error) {
	at := f.places(code)
	if len(at) == 0 {
		return nil, errors.New("this match has no join code")
	}
	f.mu.Lock()
	o := f.o
	o.Not = slices.Clone(f.mine)
	where := at[f.n%len(at)]
	f.n++
	f.mu.Unlock()
	c, err := connect.Dial(ctx, o, where)
	if err != nil {
		return nil, err // not c, which would be something
	}
	return c, nil
}

// joinConfig is this player for netplay.
func (a *App) joinConfig(f *finder, name string) netplay.JoinConfig {
	return netplay.JoinConfig{Name: name, Check: a.cfg.OnlineCheck(), Reach: connect.Reach(f.o), Interval: a.cfg.OnlineInterval, Log: f.o.Log, Moved: movedToHost,
		Dial: f.dial, Keep: netplay.KeepPlace, Wait: netplay.WaitFor}
}

// serve lets others find the host on this computer, with the match's code.
func (s *session) serve(o connect.Options, code string) {
	o.Code = code
	l, err := connect.Listen(o)
	if err != nil {
		fmt.Println("online: nobody can find this match:", err)
		return
	}
	s.listen = l
	if s.find != nil {
		s.find.own(l)
	}
	go s.host.Serve(l)
}

// hostFrame keeps up with where the match's host is: here or not.
func (a *App) hostFrame() {
	s := a.net
	if s == nil || s.net == nil {
		return
	}
	if s.host != nil && s.host.Folded() { // the match has another one, which this player is back at
		if s.listen != nil {
			s.listen.Close()
		}
		s.host, s.listen = nil, nil
	}
	a.takeHost()
}

// ---------------------------------------------------------------- catching up

// hurryFrom is how many turns have to wait for the game to play them as fast as
// it can. In a match under way the host never lets anybody fall so far behind.
const hurryFrom = 70

// hurry plays most of the turns that wait, for as long as a frame may take.
func (a *App) hurry(o OnlineSim) {
	a.step.drop()
	for end := time.Now().Add(30 * time.Millisecond); o.Ready() > 3 && time.Now().Before(end); {
		a.sim.Step(nil)
	}
}

// replayed is a match being played again from its start on another core, up to
// where the others are.
type replayed struct {
	sim     Sim
	terrain []protocol.TerrainData
	begin   netplay.Start
	stop    atomic.Bool
	done    chan error
}

var errAgain = errors.New("once more from the start")

// replay starts to play all turns of begin's match.
func (a *App) replayOnline(begin netplay.Start) {
	s := a.net
	if s.replay != nil {
		s.replay.stop.Store(true)
	}
	s.net.Rewind()
	o, td := a.cfg.OnlineGame(s.net, begin, s.setup)
	r := &replayed{sim: a.notedOnline(o, s.setup, begin.Players), terrain: td, begin: begin, done: make(chan error, 1)}
	s.replay = r
	c := s.net
	go func() {
		for !r.stop.Load() {
			if o.Ready() > 0 {
				r.sim.Step(nil)
				continue
			}
			if err := c.Err(); err != nil {
				r.done <- err
				return
			}
			if c.Rewound() {
				r.done <- errAgain
				return
			}
			if at, of, behind := c.Behind(); !behind || at >= of { // or nobody has played yet
				r.done <- nil
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
}

// replayFrame shows the match once it is played up. It reports whether it still is.
func (a *App) replayFrame() bool {
	s := a.net
	if s == nil || s.replay == nil {
		return false
	}
	r := s.replay
	select {
	case err := <-r.done:
		s.replay = nil
		switch {
		case errors.Is(err, errAgain):
			a.replayOnline(r.begin)
			return true
		case err != nil && a.menuOn():
			a.forgetMatch()
			a.leaveOnline()
			a.menu.notice = said(err)
			return true
		case err != nil: // the match that was on the screen stays, with the reason
			return false
		}
		drawLoading("Loading...")
		a.showOnline(r.sim, r.terrain, r.begin)
		s.net.Loaded() // now the others needn't wait any longer
		return false
	default:
		return true
	}
}

// percent is how far this player has caught up, for the line about it.
func (s *session) percent() (int, bool) {
	at, of, behind := s.net.Behind()
	if !behind || of == 0 {
		return 0, false
	}
	return int(100 * min(at, of) / of), true
}

// ---------------------------------------------------------------- what everybody reads

// awayLines are about players whose connections broke while the match waits for
// them, and whether somebody can say to play on without them.
func awayLines(st netplay.Status, watches bool) (lines []string, playOn bool) {
	for _, w := range st.Away {
		if w.Wait == 0 {
			continue
		}
		line := "Waiting for " + w.Name + "  " + minutes(w.Wait)
		if st.Alone && w.Wait <= 1 {
			line = "Waiting for " + w.Name // for as long as the place is kept
		}
		if w.Back {
			line = fmt.Sprintf("%s is catching up: %d%%", w.Name, w.Done)
		}
		lines = append(lines, line)
	}
	if len(lines) > 3 {
		lines = append(lines[:2], fmt.Sprintf("And %d others", len(lines)-2))
	}
	return lines, len(lines) > 0 && !watches
}

func minutes(seconds int) string { return fmt.Sprintf("%d:%02d", seconds/60, seconds%60) }

// searchLine is what somebody reads whose connection broke.
func searchLine(s netplay.Search) string {
	return "Connection lost. Reconnecting  " + minutes(int(s.Left.Seconds()))
}

// awayNote is what the list of players says about p, "" if they are there.
func (s *session) awayNote(p protocol.PlayerID) string {
	who := func(w netplay.Away) string { // of several
		if len(peopleOf(p)) > 1 {
			return w.Name + " "
		}
		return ""
	}
	for _, w := range s.net.Status().Away {
		switch {
		case netplay.ArmyOf(people, w.Player) != p:
		case w.Back:
			return who(w) + fmt.Sprintf("back, %d%%", w.Done)
		default:
			return who(w) + "away " + minutes(w.Keep)
		}
	}
	return ""
}

// leftLine is the news about somebody who has gone, or come back.
func leftLine(l netplay.Left) string {
	why := l.Name + " " + strings.TrimSuffix(l.Why, ".") + "."
	if l.Away {
		why += fmt.Sprintf(" They have %d minutes to come back.", int(netplay.KeepPlace.Minutes()))
	}
	return why
}

// ---------------------------------------------------------------- after a crash

// ticket is what the way back into a match takes for another run of the game.
type ticket struct {
	Where string `json:",omitempty"` // finder.where
	Code  string `json:",omitempty"`
	Key   []byte // the seed of the player's key
	Name  string
	Check string
	With  []string  // who else was in it
	Keys  [][]byte  // and how to know them: netplay's JoinConfig.With
	Watch bool      `json:",omitempty"` // they only watched
	Seen  time.Time // when the match was last on
}

// at reports whether the match can be the one at where, as typed.
func (t *ticket) at(where string) bool {
	code := meet.Normalize(where)
	return code != "" && (code == meet.Normalize(t.Code) || code == meet.Normalize(t.Where)) || code == "" && strings.TrimSpace(where) == t.Where
}

// in reports whether t's player is one of those who play in begin.
func (t *ticket) in(begin netplay.Start) bool {
	if t == nil {
		return false
	}
	pub := ed25519.NewKeyFromSeed(t.Key).Public().(ed25519.PublicKey)
	return slices.ContainsFunc(begin.Players, func(p netplay.Player) bool { return !p.AI && pub.Equal(ed25519.PublicKey(p.Key)) })
}

// lost reports whether this player looks for a match whose host hasn't heard from them: it
// keeps their place, also when they leave meanwhile.
func (s *session) lost() bool {
	if s.net == nil || s.net.Err() != nil {
		return false
	}
	w, looks := s.net.Search()
	return looks && !w.Alone
}

// ticketEvery is how often a match under way says that it still is.
const ticketEvery = 30 * time.Second

// ticketFile is where it is: beside the settings.
func (a *App) ticketFile() string {
	if a.cfg.SettingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.cfg.SettingsPath), "online-match.json")
}

// keepTicket writes it now and then while the match is on.
func (a *App) keepTicket() {
	s, path := a.net, a.ticketFile()
	if path == "" || s == nil || !s.began || s.find == nil || s.net == nil {
		return
	}
	if a.curr.GameOver || s.broke != "" {
		if !s.kept.IsZero() {
			s.kept = time.Time{}
			a.forgetMatch()
		}
		return
	}
	if time.Since(s.kept) < ticketEvery {
		return
	}
	begin, ok := s.net.Started()
	if !ok {
		return
	}
	s.kept = time.Now()
	t := ticket{Where: s.find.where, Code: s.net.Lobby().Code, Key: s.net.Key().Seed(), Name: a.settings.Online.Name, Check: a.cfg.OnlineCheck(), Seen: s.kept, Keys: s.net.With(), Watch: begin.You == 0}
	if s.listen != nil {
		if code, _ := s.listen.Code(); code != "" {
			t.Code = code
		}
	}
	for _, p := range begin.Players {
		if !p.AI && p.ID != begin.You {
			t.With = append(t.With, p.Name)
		}
	}
	if len(t.With) == 0 {
		return // there is nobody to come back to
	}
	b, err := json.Marshal(t)
	if err == nil {
		err = writeWhole(path, b)
	}
	if err != nil {
		fmt.Println("online: no way back after a crash:", err)
	}
}

// writeWhole writes a file that only this user can read, whole or not at all.
func writeWhole(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { // nothing has been saved yet on this computer
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "new-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// forgetMatch is that there is no way back any more.
func (a *App) forgetMatch() {
	a.menu.back = nil
	if p := a.ticketFile(); p != "" {
		os.Remove(p)
	}
}

// lostMatch is the match that this player may still get back into, or nil.
func (a *App) lostMatch() *ticket {
	path := a.ticketFile()
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var t ticket
	if json.Unmarshal(b, &t) != nil || len(t.Key) != ed25519.SeedSize || len(t.With) == 0 || len(t.With) > netplay.MaxPlayers || len(t.Keys) == 0 || len(t.Keys) > netplay.MaxPlayers || time.Since(t.Seen) > netplay.KeepPlace+ticketEvery || a.otherCheck(t.Check) {
		a.forgetMatch()
		return nil
	}
	return &t
}

func (a *App) otherCheck(check string) bool {
	return a.cfg.OnlineCheck == nil || check != a.cfg.OnlineCheck()
}

// rejoinTries is how often a new run of the game looks for the match before it says that it isn't there.
const rejoinTries = 3

// rejoinMatch goes back into t's match. onlineFrame takes the result.
func (a *App) rejoinMatch(t *ticket) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &finder{o: a.onlineOptions(), where: t.Where}
	s := &session{where: "your match", joining: make(chan joined, 1), cancel: cancel, find: f, back: true}
	cfg := a.joinConfig(f, t.Name)
	cfg.Key, cfg.With, cfg.Watch = ed25519.NewKeyFromSeed(t.Key), t.Keys, t.Watch
	go func() {
		var last error
		for range rejoinTries * max(1, len(f.places(t.Code))) {
			conn, err := f.dial(ctx, t.Code)
			if err == nil {
				var c *netplay.Client
				var final bool
				if c, final, err = netplay.Rejoin(conn, cfg); err == nil {
					way := connect.Direct
					if k, ok := conn.(*connect.Conn); ok {
						way = k.Way
					}
					s.joining <- joined{net: c, way: way}
					return
				} else if final {
					s.joining <- joined{err: err, gone: true}
					return
				}
			}
			if last = err; ctx.Err() != nil {
				break
			}
			select {
			case <-time.After(2 * time.Second):
			case <-ctx.Done():
			}
		}
		s.joining <- joined{err: last}
	}()
	a.net = s
}

// drawLostMatch draws the main menu's card about a match that this player can go
// back into, in the place of the tutorial's, and returns what was pressed.
func (a *App) drawLostMatch() menuAction {
	t := a.menu.back
	if t == nil {
		return maNone
	}
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	card, yes, no := offerRects(sw, sh, 1)
	drawMenuPanel(card)
	x, size := int32(card.X+30*k), max(int32(24*k), 14)
	faceText(faceWide, "Your match is still on", x, int32(card.Y+30*k), max(int32(28*k), 16), lightCol)
	left := max(0, int((netplay.KeepPlace - time.Since(t.Seen)).Minutes()))
	s := fmt.Sprintf("%d min left, with %s", left+1, listed(t.With))
	faceText(faceBody, fitFace(faceBody, s, size, int32(card.W-60*k)), x, int32(card.Y+76*k), size, lightText)
	act := maNone
	for i, b := range []wRect{yes, no} {
		hot := wHot(b)
		uiButton(b.screen(), [2]string{"Rejoin", "Leave it"}[i], max(int32(24*k), 15), keyState{hot: hot, focus: i == 0})
		if hot && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			act = [2]menuAction{maRejoin, maLetGo}[i]
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) && a.menu.focus.Cur < 0 {
		act = maRejoin
	}
	return act
}
