package netplay

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Version is the language two copies of the game speak. Both need the same.
const Version = 50

// MaxPlayers is how many can play in a match, sim.MaxPlayers. Sets of them are bits of a
// uint64, with bit 0 for something else.
const MaxPlayers = 32

// MaxName is the longest player name, in characters.
const MaxName = 20

// A message is its length (4 bytes, big endian), its kind and its content:
// JSON for what is rare, bytes for what goes out twenty times a second.
type msgKind byte

const (
	// To the host.
	msgHello  msgKind = iota + 1 // hello: the first message
	msgReady                     // 1 or 0
	msgLoaded                    // the match is made, the clock can start
	msgOrders                    // orders of this player
	msgAt                        // the tick this computer has got to
	msgHash                      // a tick and the hash of the state after it
	msgPause                     // 1 or 0
	msgPong                      // msgPing's content back
	msgSay                       // Say

	// From the host.
	msgLobby  // Lobby
	msgStart  // Start
	msgTurn   // a tick and everybody's orders for it
	msgStatus // Status
	msgLeft   // Left
	msgPing   // eight bytes to send back
	msgBye    // why the connection ends
	msgSaid   // Say, from somebody in the match

	// Newer ones come last: a game of another version still has to read msgHello and msgBye.
	msgTake     // to the host: the open slot that this player would rather have
	msgQuit     // to the host: this player leaves, it isn't the connection
	msgNote     // note: from one guest to another, through the host
	msgLinks    // to the host: the members that this guest has a connection of its own with
	msgHeirs    // heirs: from the host, who takes its place
	msgLeaving  // from the host: it leaves, the others go on without it
	msgPeer     // peerState: between guests
	msgTakeover // takeover: from the guest who is the host now

	// Coming back (back.go).
	msgAsk     // question: from the host
	msgProof   // to the host: the signature
	msgWelcome // welcome: from the host, the player has their place again
	msgNotNow  // from the host: why the connection ends, though it may work later
	msgPast    // from the host: many turns, as they were
	msgLooked  // to the host on this computer: there is no other one
	msgMoved   // from the host: the match goes on with another one
	msgBeaten  // to the same: the players whose armies are gone, a bit for each, and those with whom the match would be decided

	msgLive // from the host to a watcher (watch.go): the match's last turn, and 1 once they get all of them
)

const (
	maxToHost   = 256 << 10 // bytes in a message to the host
	maxFromHost = 2 << 20
	maxHello    = 1 << 10 // from somebody who isn't in yet
	maxSettings = 32 << 10
	ordersChunk = 64 << 10 // orders are sent in messages of about this size
	maxNote     = 16 << 10

	writeTimeout = 10 * time.Second
	beatEvery    = time.Second // how often each side is heard from at least
)

// idleTimeout is how long nothing may be heard before the connection is lost.
// Only tests change it.
var idleTimeout = 15 * time.Second

// hello is how a player introduces themselves.
type hello struct {
	Version int
	Check   string // the same for two games that play alike (HostConfig.Check)
	Name    string

	Key  []byte    `json:",omitempty"` // to know this player by when they come back
	Back *comeback `json:",omitempty"` // they do

	Watch bool `json:",omitempty"` // they only want to watch, also where they could play
}

// SlotKind is who a slot of the lobby is for.
type SlotKind uint8

// Slot kinds.
const (
	SlotOpen SlotKind = iota // somebody can join here
	SlotClosed
	SlotAI
	SlotPlayer
)

// Slot is one of the places in a match.
type Slot struct {
	Kind  SlotKind
	Name  string // of a SlotPlayer
	Ready bool
	Ping  int // milliseconds to the host and back

	// Member is a SlotPlayer's number. It stays theirs when they change places.
	Member int `json:",omitempty"`
}

// Lobby is a match before it starts.
type Lobby struct {
	Settings json.RawMessage // the application's
	Slots    [MaxPlayers]Slot
	You      int    // the receiver's slot; slot 0 is the host's. From MaxPlayers on: a watcher
	Code     string `json:",omitempty"` // what others can join by (Host.SetCode)
	View     int    `json:",omitempty"` // how many hosts it had before this one

	Watchers []Watcher `json:",omitempty"`
	Seats    int       `json:",omitempty"` // for watchers, taken or not
	Delay    int       `json:",omitempty"` // turns that these are behind the match
}

// Me is the receiver's member number, and whether they only watch.
func (l *Lobby) Me() (member int, watching bool) {
	if i := l.You - MaxPlayers; i >= 0 {
		return l.Watchers[i].Member, true
	}
	return l.Slots[l.You].Member, false
}

// Watcher is somebody who sees the match and has no part in it.
type Watcher struct {
	Name   string
	Ping   int `json:",omitempty"`
	Member int
	Key    []byte `json:",omitempty"` // Player.Key, once the match has begun
}

// MaxWatchers is how many can watch a match: as many as Titans' servers usually let.
const MaxWatchers = 5

// Player is one player of a match that starts.
type Player struct {
	ID   protocol.PlayerID
	Name string
	AI   bool
	Slot int // of the lobby

	// Army is the player of the match whose army they play, in which several share one
	// (shared.go); 0 = nobody does, and it is ID.
	Army protocol.PlayerID `json:",omitempty"`

	Member int    `json:",omitempty"` // Slot.Member
	Key    []byte `json:",omitempty"` // the public one that they come back with (back.go)
}

// Start is what every computer makes the match from. IDs run from 1 without
// gaps, in the order of the slots.
type Start struct {
	Settings json.RawMessage
	Players  []Player
	You      protocol.PlayerID // 0 for a watcher
	Watchers []Watcher         `json:",omitempty"`
	Seats    int               `json:",omitempty"` // Lobby's
	Delay    int               `json:",omitempty"` // the same
}

// Status is why the clock stands still, if it does.
type Status struct {
	Paused  string   // the name of who paused the match
	Waiting []string // whose computers the others wait for
	Away    []Away   `json:",omitempty"` // whose connections broke
	Alone   bool     `json:",omitempty"` // all the others', and the match waits
	Apart   bool     `json:",omitempty"` // those may have a match of their own by now
}

// Left says that somebody is gone from a match under way, or there again.
type Left struct {
	Player protocol.PlayerID
	Name   string
	Why    string
	Away   bool `json:",omitempty"` // their place is kept
	Back   bool `json:",omitempty"` // they are there again
	Watch  bool `json:",omitempty"` // they aren't gone, they have come to watch

	Tick uint64 `json:",omitempty"` // for watchers: the turn it belongs to
}

// MaxText is the longest line of chat, in characters.
const MaxText = 100

// Say is a line of chat, or a place shown to others (Body set). The host fills
// in who said it and passes it to everybody; a game shows the ones to Allies
// only to them.
type Say struct {
	Player protocol.PlayerID `json:",omitempty"`
	Name   string            `json:",omitempty"`
	Allies bool              `json:",omitempty"`
	Watch  bool              `json:",omitempty"` // it is from a watcher, and only other watchers hear it
	Text   string            `json:",omitempty"`
	Body   protocol.BodyID   `json:",omitempty"`
	Pos    mathx.Vec3        `json:",omitzero"`  // planet-local
	Tick   uint64            `json:",omitempty"` // for watchers: the turn it belongs to
}

// tidy is s as it may be shown, and whether anything is left of it.
func (s Say) tidy() (Say, bool) {
	s.Text = strings.TrimSpace(cleanText(s.Text))
	if r := []rune(s.Text); len(r) > MaxText {
		s.Text = strings.TrimSpace(string(r[:MaxText]))
	}
	if s.Body != 0 {
		s.Text = ""
		if l := s.Pos.Len(); s.Body < 0 || !(l > 1 && l < 1e6) {
			return Say{}, false
		}
		return s, true
	}
	s.Pos = mathx.Vec3{}
	return s, s.Text != ""
}

// sayMost and sayIn are how many of these somebody can send in how much time.
const (
	sayMost = 6
	sayIn   = 5 * time.Second
)

// jsonMessage is a whole message with v as its content.
func jsonMessage(k msgKind, v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // plain structs always marshal
	}
	return message(k, b)
}

// message is a whole message: length, kind, content.
func message(k msgKind, content []byte) []byte {
	b := make([]byte, 5, 5+len(content))
	binary.BigEndian.PutUint32(b, uint32(len(content)+1))
	b[4] = byte(k)
	return append(b, content...)
}

func flag(on bool) []byte {
	if on {
		return []byte{1}
	}
	return []byte{0}
}

// readMessage reads the next message of at most most bytes.
func readMessage(r io.Reader, most int) (msgKind, []byte, error) {
	var head [5]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(head[:4])
	if n < 1 || n > uint32(most) {
		return 0, nil, fmt.Errorf("netplay: a message of %d bytes, at most %d are allowed", n, most)
	}
	b := make([]byte, n-1)
	_, err := io.ReadFull(r, b)
	return msgKind(head[4]), b, err
}

// CleanName is a name that fits and can be shown: Latin letters, digits and
// signs, as the game's font has them. Nothing left gives "Player".
func CleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r > 'ÿ' || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > MaxName {
		s = strings.TrimSpace(string(r[:MaxName]))
	}
	if s == "" {
		return "Player"
	}
	return s
}

// cleanText is text from another computer, short enough to show.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r > 'ÿ' || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200])
	}
	return s
}

// appendTurn writes a turn's content: the tick, then each order with who gave it.
func appendTurn(b []byte, tick uint64, cmds []protocol.Command) []byte {
	b = binary.AppendUvarint(b, tick)
	b = binary.AppendUvarint(b, uint64(len(cmds)))
	for i := range cmds {
		b = append(b, byte(cmds[i].Player))
		b = appendCommand(b, &cmds[i])
	}
	return b
}

func readTurn(b []byte) (tick uint64, cmds []protocol.Command, err error) {
	r := reader{b: b}
	tick = r.uint(1 << 62)
	n := int(r.uint(uint64(MaxPlayers * (turnWeight + 1))))
	for i := 0; i < n && r.err == nil; i++ {
		p := r.byte()
		c := r.command()
		if p < 1 || p > MaxPlayers {
			r.fail(errors.New("netplay: an order from nobody"))
		}
		c.Player = protocol.PlayerID(p)
		cmds = append(cmds, c)
	}
	return tick, cmds, r.done()
}

// orderMessages packs cmds into as many messages as they need.
func orderMessages(cmds []protocol.Command) [][]byte {
	var out [][]byte
	var body []byte
	n := 0
	flush := func() {
		if n > 0 {
			out = append(out, message(msgOrders, append(binary.AppendUvarint(nil, uint64(n)), body...)))
			body, n = nil, 0
		}
	}
	for i := range cmds {
		c, ok := tidy(cmds[i])
		if !ok {
			continue
		}
		body = appendCommand(body, &c)
		if n++; len(body) > ordersChunk {
			flush()
		}
	}
	flush()
	return out
}

func readOrders(b []byte) ([]protocol.Command, error) {
	r := reader{b: b}
	n := int(r.uint(uint64(len(b))))
	var cmds []protocol.Command
	for i := 0; i < n && r.err == nil; i++ {
		cmds = append(cmds, r.command())
	}
	return cmds, r.done()
}

// writer sends messages from its own goroutine, so that a slow connection
// never makes the game wait.
type writer struct {
	conn net.Conn
	out  chan []byte
	once sync.Once
	quit chan struct{} // closed to send what is queued and end
	done chan struct{} // closed once it has
}

// end sends what is queued and hangs up.
func (w *writer) end() { w.once.Do(func() { close(w.quit) }) }

const outbox = 1024 // messages

func newWriter(conn net.Conn) *writer {
	w := &writer{conn: conn, out: make(chan []byte, outbox), quit: make(chan struct{}), done: make(chan struct{})}
	go w.run()
	return w
}

// send queues a message. It reports false if the other side has stopped
// taking any.
func (w *writer) send(b []byte) bool {
	select {
	case w.out <- b:
		return true
	default:
		return false
	}
}

func (w *writer) run() {
	defer close(w.done)
	defer w.conn.Close() // also ends the reader
	var batch net.Buffers
	for {
		quit := false
		select {
		case b := <-w.out:
			batch = append(batch[:0:0], b)
		case <-w.quit:
			quit = true
		}
		for more := true; more; { // whatever else waits goes along
			select {
			case b := <-w.out:
				batch = append(batch, b)
			default:
				more = false
			}
		}
		if len(batch) > 0 {
			w.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := w.conn.Write(slices.Concat(batch...)); err != nil { // one write: one packet, and one record when encrypted
				return
			}
			batch = nil
		}
		if quit {
			return
		}
	}
}
