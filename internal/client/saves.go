package client

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Saved matches. A match is its setup and every order people gave, with the
// tick it went into: the simulation and the computer players are
// deterministic, so playing them again gives the same match. That is what
// makes one go on (playagain.go), and what makes one to watch.
//
// A file is a line of JSON about the match, then the orders, packed. Every
// match is kept by itself when it is over or left; the newest keepOwn of these
// stay. The ones the player saves stay until they are deleted.

const (
	matchExt  = ".orbitfall-match"
	ownPrefix = "auto-" // of the ones the game keeps by itself
	keepOwn   = 10
	keepFrom  = 60 * 20 // ticks a match lasts before it is kept
	sumEvery  = 60 * 20 // ticks between two checks of the state
)

// savedTurn is one tick's orders.
type savedTurn struct {
	Tick   uint64
	Orders []protocol.Command
}

// savedMatch is what a file says about its match.
type savedMatch struct {
	At      time.Time // when it began
	Saved   time.Time
	Check   string          // Config.OnlineCheck of the game that made it
	Match   json.RawMessage // encodeMatch
	Slots   [MaxSlots]SlotKind
	Players []netplay.Player `json:",omitempty"` // of a match with other people
	You     protocol.PlayerID
	Ticks   uint64
	Hash    uint64 // the state after them
	Over    bool
	Won     bool

	file string
	own  bool // kept by the game itself
	old  bool // from another version of the game: it can't go on
}

// recording notes a match while it runs. Ticks may run on another core
// (stepper), so it has a lock.
type recording struct {
	mu    sync.Mutex
	about savedMatch
	turns []savedTurn
	sums  []uint64 // the state every sumEvery ticks
	kept  bool     // on disk as it stands
}

// recorded is a Sim whose match is noted.
type recorded struct {
	Sim
	rec *recording
}

type hasher interface{ Hash() uint64 }

// stateOf is s's state in one number, or 0 when it doesn't tell.
func stateOf(s Sim) uint64 {
	if h, ok := s.(hasher); ok {
		return h.Hash()
	}
	return 0
}

func (s recorded) Step(orders []protocol.Command) {
	orders = netplay.Tidy(orders) // so that readMatch can ask for that
	s.rec.turn(orders)
	s.Sim.Step(orders)
	s.rec.after(s.Sim)
}

func (s recorded) Hash() uint64 { return stateOf(s.Sim) }

// recordedOnline is the same for a match with other people, whose orders come
// with the host's turns.
type recordedOnline struct {
	OnlineSim
	rec *recording
}

func (s recordedOnline) Step(orders []protocol.Command) {
	s.OnlineSim.Step(orders)
	if turn, ok := s.LastTurn(); ok {
		s.rec.turn(turn)
		s.rec.after(s.OnlineSim)
	}
}

func (s recordedOnline) Hash() uint64 { return stateOf(s.OnlineSim) }

func (r *recording) turn(orders []protocol.Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(orders) > 0 {
		t := savedTurn{Tick: r.about.Ticks, Orders: slices.Clone(orders)}
		for i := range t.Orders { // the rest of a command is plain values
			t.Orders[i].Units = slices.Clone(t.Orders[i].Units)
		}
		r.turns = append(r.turns, t)
	}
	r.about.Ticks++
	r.kept = false
}

func (r *recording) after(s Sim) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.about.Ticks%sumEvery == 0 {
		r.sums = append(r.sums, stateOf(s))
	}
}

// newRecording starts to note a match. players is nil for one against the computer.
func (a *App) newRecording(st GameSetup, players []netplay.Player) *recording {
	raw, err := encodeMatch(st)
	if err != nil || a.cfg.OnlineCheck == nil {
		return nil // it can be played, only not kept
	}
	return &recording{about: savedMatch{At: time.Now(), Check: a.cfg.OnlineCheck(), Match: raw, Slots: st.Slots, Players: players, You: localPerson}}
}

// write puts the match in w.
func (r *recording) write(w io.Writer) error {
	head, err := json.Marshal(r.about)
	if err != nil {
		return err
	}
	if _, err := w.Write(append(head, '\n')); err != nil {
		return err
	}
	z := gzip.NewWriter(w)
	if err := json.NewEncoder(z).Encode(struct {
		Turns []savedTurn
		Sums  []uint64
	}{r.turns, r.sums}); err != nil {
		return err
	}
	return z.Close()
}

// maxHead and maxOrders are the most a file may hold, unpacked: nobody's
// match has more, and whatever else is in the folder can't fill the memory.
const (
	maxHead   = 64 << 10
	maxOrders = 256 << 20
)

var errNoMatch = errors.New("this is no match that can be played")

// readHead reads what a file says about its match.
func readHead(r *bufio.Reader) (savedMatch, error) {
	var m savedMatch
	line, err := io.ReadAll(io.LimitReader(lineOf{r}, maxHead))
	if err != nil || json.Unmarshal(line, &m) != nil {
		return m, errNoMatch
	}
	if _, err := decodeMatch(m.Match); err != nil || m.Ticks == 0 || m.Ticks > 1<<31 {
		return m, errNoMatch
	}
	if s := (netplay.Start{Players: m.Players, You: m.You}); len(m.Players) > 0 && s.Check() != nil {
		return m, errNoMatch
	}
	if len(m.Players) == 0 {
		st := GameSetup{Slots: m.Slots}
		if m.You != 1 || st.Players() < 2 {
			return m, errNoMatch
		}
		for i, k := range m.Slots {
			if k != SlotEmpty && !slices.Contains(slotChoices(i), k) || k == SlotEmpty && i < 2 {
				return m, errNoMatch
			}
		}
	}
	return m, nil
}

// lineOf reads to the end of the line.
type lineOf struct{ r *bufio.Reader }

func (l lineOf) Read(b []byte) (int, error) {
	for i := range b {
		c, err := l.r.ReadByte()
		if err != nil {
			return i, err
		}
		if c == '\n' {
			return i, io.EOF
		}
		b[i] = c
	}
	return len(b), nil
}

// readMatch reads a whole file.
func readMatch(path string) (*recording, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	in := bufio.NewReader(f)
	r := &recording{kept: true}
	if r.about, err = readHead(in); err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(in)
	if err != nil {
		return nil, errNoMatch
	}
	var body struct {
		Turns []savedTurn
		Sums  []uint64
	}
	if err := json.NewDecoder(io.LimitReader(z, maxOrders)).Decode(&body); err != nil {
		return nil, errNoMatch
	}
	if _, err := io.Copy(io.Discard, io.LimitReader(z, 1<<10)); err != nil { // the checksum is at the end
		return nil, errNoMatch
	}
	r.turns, r.sums = body.Turns, body.Sums
	last := uint64(0)
	for i, t := range r.turns {
		if t.Tick >= r.about.Ticks || i > 0 && t.Tick <= last {
			return nil, errNoMatch
		}
		last = t.Tick
		if tidied := netplay.Tidy(t.Orders); !sameOrders(tidied, t.Orders) {
			return nil, errNoMatch
		}
	}
	r.about.name(path)
	return r, nil
}

// sameOrders reports whether a and b are the same, and from players there can be.
func sameOrders(a, b []protocol.Command) bool {
	return slices.EqualFunc(a, b, func(x, y protocol.Command) bool {
		if !slices.Equal(x.Units, y.Units) || x.Player < 1 || x.Player > MaxSlots {
			return false
		}
		x.Units, y.Units = nil, nil
		return reflect.DeepEqual(x, y)
	})
}

func (m *savedMatch) name(path string) {
	m.file, m.own = path, strings.HasPrefix(filepath.Base(path), ownPrefix)
}

// matchesDir is where they are: beside the settings.
func (a *App) matchesDir() string {
	if a.cfg.SettingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.cfg.SettingsPath), "matches")
}

// savedMatches lists the matches in dir, newest first. Files that aren't any
// are left out.
func savedMatches(dir string) []savedMatch {
	var out []savedMatch
	files, _ := filepath.Glob(filepath.Join(dir, "*"+matchExt))
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		m, err := readHead(bufio.NewReader(f))
		f.Close()
		if err == nil {
			m.name(p)
			out = append(out, m)
		}
	}
	slices.SortFunc(out, func(x, y savedMatch) int { return y.Saved.Compare(x.Saved) })
	return out
}

// save writes the match to dir, whole or not at all. own is for the game's own
// copy, of which there is one of each match.
func (r *recording) save(dir string, own bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	r.about.Saved = time.Now()
	name := ownPrefix + r.about.At.Format("20060102-150405") + matchExt
	if !own { // each has its file, also two in one second
		name = r.about.Saved.Format("20060102-150405.000") + matchExt
	}
	f, err := os.CreateTemp(dir, "new-*")
	if err != nil {
		return err
	}
	err = r.write(f)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(dir, name))
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	if own {
		r.kept = true
		n := 0
		for _, m := range savedMatches(dir) {
			if m.own {
				if n++; n > keepOwn {
					os.Remove(m.file)
				}
			}
		}
	}
	return nil
}

// settle notes how the match stands now. The last tick has to be done.
func (a *App) settleRecording() {
	a.step.settle()
	s := a.sim.Snapshot()
	r := a.rec
	r.mu.Lock()
	defer r.mu.Unlock()
	r.about.Hash = stateOf(a.sim)
	r.about.Over = s.GameOver
	b, _ := gameOverFor(s, netplay.ArmyOf(r.about.Players, r.about.You))
	r.about.Won = b.title == "VICTORY"
}

// saveMatch is Save Game in the pause menu.
func (a *App) saveMatch() error {
	a.settleRecording()
	err := a.rec.save(a.matchesDir(), false)
	if err != nil {
		fmt.Println("match not saved:", err)
	}
	return err
}

// keepEvery is how often, in ticks, a match under way is kept too, so that a crash or an
// empty battery costs a few minutes and not the match.
const keepEvery = 2 * 60 * 20

// keepAlong does that, in the background. It is called after each tick, with none under way.
func (a *App) keepAlong() {
	r := a.rec
	if r == nil || a.matchesDir() == "" || a.cfg.ScreenshotPath != "" || a.cfg.RecordDir != "" || a.curr.GameOver {
		return
	}
	if t := r.about.Ticks; t < keepFrom || t%keepEvery != 0 {
		return
	}
	if a.keeping != nil {
		select {
		case <-a.keeping:
		default:
			return // still at the last one
		}
	}
	a.settleRecording()
	c, dir, done := r.copy(), a.matchesDir(), make(chan struct{})
	a.keeping = done
	go func() {
		defer close(done)
		if err := c.save(dir, true); err != nil {
			fmt.Println("match not kept:", err)
		}
	}()
}

// copy is the recording as it stands. Its turns are never changed, only added to.
func (r *recording) copy() *recording {
	r.mu.Lock()
	defer r.mu.Unlock()
	return &recording{about: r.about, turns: slices.Clone(r.turns), sums: slices.Clone(r.sums)}
}

// keepMatch keeps the match that ends here, if it was one. It is called before
// another takes its place, and when the game closes.
func (a *App) keepMatch() {
	if a.rec == nil || a.matchesDir() == "" || a.cfg.ScreenshotPath != "" || a.cfg.RecordDir != "" {
		return
	}
	if a.keeping != nil {
		<-a.keeping // or its older file could take the place of this one
	}
	a.step.settle()
	if a.rec.about.Ticks < keepFrom || a.rec.kept {
		return
	}
	a.settleRecording()
	if err := a.rec.save(a.matchesDir(), true); err != nil {
		fmt.Println("match not kept:", err)
	}
}
