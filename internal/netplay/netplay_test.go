package netplay

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// toy stands in for the simulation: its state is everything it was told.
type toy struct {
	tick, hash uint64
	seen       []protocol.Command
}

func (s *toy) step(cmds []protocol.Command) {
	s.tick++
	h := fnv.New64a()
	b := binary.LittleEndian.AppendUint64(nil, s.hash)
	h.Write(appendTurn(b, s.tick, cmds))
	s.hash = h.Sum64()
	s.seen = append(s.seen, cmds...)
}

const testCheck = "same game"

// room is a host with a TCP listener.
type room struct {
	*Host
	addr string
	me   *Client
}

func openRoom(t *testing.T, interval time.Duration) *room {
	t.Helper()
	h := NewHost(HostConfig{Check: testCheck, Settings: json.RawMessage(`{"seed":7}`), Interval: interval, Log: t.Logf})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go h.Serve(l)
	me, err := Join(h.Local(), "Host", testCheck)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { me.Close(); h.Close() })
	return &room{h, l.Addr().String(), me}
}

func (r *room) dial(t *testing.T) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", r.addr)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (r *room) join(t *testing.T, name string) *Client {
	t.Helper()
	c, err := Join(r.dial(t), name, testCheck)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 2000 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("never: %s", what)
}

// play runs a client's match for ticks steps, giving orders now and then.
func play(c *Client, ticks uint64, orders func(tick uint64) []protocol.Command, spoil func(*toy)) *toy {
	s := &toy{}
	c.Loaded()
	for s.tick < ticks {
		cmds, ok := c.Turn()
		if !ok {
			if c.Err() != nil {
				return s
			}
			time.Sleep(200 * time.Microsecond)
			continue
		}
		s.step(cmds)
		if spoil != nil {
			spoil(s)
		}
		c.Stepped(func() uint64 { return s.hash })
		if orders != nil {
			c.Send(orders(s.tick))
		}
	}
	return s
}

func start(t *testing.T, r *room, cs ...*Client) {
	t.Helper()
	for _, c := range cs {
		c.Ready(true)
	}
	eventually(t, "everybody ready", func() bool {
		n := 0
		for _, s := range r.me.Lobby().Slots {
			if s.Ready {
				n++
			}
		}
		return n == len(cs)+1
	})
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	for _, c := range append([]*Client{r.me}, cs...) {
		eventually(t, "start", func() bool { _, ok := c.Started(); return ok })
	}
}

func TestLobby(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	if err := r.Start(); err == nil {
		t.Fatal("a match with one player started")
	}
	a, b := r.join(t, "Ann"), r.join(t, "Ann")
	eventually(t, "both seen by the host", func() bool {
		l := r.me.Lobby()
		return l.You == 0 && l.Slots[0].Name == "Host" && l.Slots[1].Name == "Ann" && l.Slots[2].Name == "Ann 2" && l.Slots[3].Kind == SlotOpen
	})
	if a.Lobby().You != 1 || b.Lobby().You != 2 || string(b.Lobby().Settings) != `{"seed":7}` {
		t.Fatalf("Ann sees %+v, Ann 2 sees %+v", a.Lobby(), b.Lobby())
	}
	if err := r.Start(); err == nil || !strings.Contains(err.Error(), "Ann isn't ready") {
		t.Fatalf("started before anybody was ready: %v", err)
	}
	a.Ready(true)
	eventually(t, "Ann ready", func() bool { return r.me.Lobby().Slots[1].Ready })
	r.SetSettings(json.RawMessage(`{"seed":8}`))
	eventually(t, "new settings, and Ann asked again", func() bool {
		l := a.Lobby()
		return string(l.Settings) == `{"seed":8}` && !l.Slots[1].Ready
	})

	r.SetSlot(2, SlotAI) // sends Ann 2 away
	eventually(t, "Ann 2 is told", func() bool { return b.Err() != nil })
	if !strings.Contains(b.Err().Error(), "closed your place") {
		t.Fatalf("Ann 2 was told %q", b.Err())
	}
	a.Take(3) // a place that is open, then ones that aren't
	eventually(t, "Ann moved", func() bool {
		l := a.Lobby()
		return l.You == 3 && l.Slots[1].Kind == SlotOpen && l.Slots[3].Name == "Ann"
	})
	for _, i := range []int{0, 2, MaxPlayers} {
		a.Take(i)
	}
	a.Take(1)
	eventually(t, "Ann moved back", func() bool { return a.Lobby().You == 1 })
	if l := r.Lobby(); l.Slots[0].Name != "Host" || l.Slots[1].Name != "Ann" || l.Slots[2].Kind != SlotAI || l.Slots[3].Kind != SlotOpen {
		t.Fatalf("after Ann looked around: %+v", l)
	}
	for i := 3; i < MaxPlayers; i++ {
		r.SetSlot(i, SlotClosed)
	}
	if _, err := Join(r.dial(t), "Late", testCheck); err == nil || err.Error() != "The match is full." {
		t.Fatalf("a full match let somebody in: %v", err)
	}
	if _, err := Join(r.dial(t), "Old", "another game"); err == nil || !strings.Contains(err.Error(), "different version") {
		t.Fatalf("another version got: %v", err)
	}
	if n := r.OtherVersion(); n != "Old" {
		t.Errorf("the host is told that %q has another version", n)
	}
	a.Close()
	eventually(t, "Ann's place is open again", func() bool { return r.me.Lobby().Slots[1].Kind == SlotOpen })
	c := r.join(t, "Cem")
	start(t, r, c)
	s, _ := c.Started()
	if len(s.Players) != 3 || s.You != 2 || s.Players[1].Name != "Cem" || !s.Players[2].AI || s.Players[2].ID != 3 {
		t.Fatalf("started with %+v", s)
	}
	if _, err := Join(r.dial(t), "Later", testCheck); err == nil || !strings.Contains(err.Error(), "already started") {
		t.Fatalf("joined a match under way: %v", err)
	}
}

// Everybody plays the same turns, whoever gives orders and however fast.
func TestInStep(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a, b := r.join(t, "Ann"), r.join(t, "Bo")
	start(t, r, a, b)
	const ticks = 1500
	var wg sync.WaitGroup
	out := make([]*toy, 3)
	for i, c := range []*Client{r.me, a, b} {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(i), 9))
			out[i] = play(c, ticks, func(tick uint64) (cmds []protocol.Command) {
				for range rng.IntN(3) {
					c := anyCommand(rng)
					c.Player = protocol.PlayerID(1 + rng.IntN(4)) // a lie the host doesn't believe
					if c.Kind == protocol.CmdMove {
						c.Pos = mathx.V3(1, 2, 3)
					}
					c.Count = i + 1 // who really sent it
					cmds = append(cmds, c)
				}
				if tick > ticks-300 { // so that all of them arrive
					return nil
				}
				return cmds
			}, nil)
		})
	}
	wg.Wait()
	if out[0].hash != out[1].hash || out[0].hash != out[2].hash || out[0].tick != ticks {
		t.Fatalf("out of step: %+v %+v %+v", out[0].hash, out[1].hash, out[2].hash)
	}
	from := [4]int{}
	for _, c := range out[0].seen {
		if int(c.Player) != c.Count {
			t.Fatalf("player %d's order reached the game as player %d's", c.Count, c.Player)
		}
		from[c.Player]++
	}
	if from[1] < 500 || from[2] < 500 || from[3] < 500 {
		t.Fatalf("orders got lost: %v", from)
	}
}

// Whoever leaves gives up, and the others hear of it.
func TestLeaving(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a, b := r.join(t, "Ann"), r.join(t, "Bo")
	start(t, r, a, b)
	var wg sync.WaitGroup
	wg.Go(func() { play(a, 100, nil, nil); a.Close() })
	var mine, bos *toy
	wg.Go(func() { mine = play(r.me, 600, nil, nil) })
	wg.Go(func() { bos = play(b, 600, nil, nil) })
	wg.Wait()
	if mine.hash != bos.hash {
		t.Fatal("out of step after somebody left")
	}
	if len(mine.seen) != 1 || mine.seen[0].Kind != protocol.CmdSurrender || mine.seen[0].Player != 2 {
		t.Fatalf("the game was told %+v, want player 2 to give up", mine.seen)
	}
	if n := b.News(); len(n) != 1 || n[0].Name != "Ann" || n[0].Player != 2 || n[0].Why != "left" {
		t.Fatalf("Bo heard %+v", n)
	}
	r.Close()
	if at := mine.tick; play(b, 100, nil, nil).tick != 100 || at != 600 {
		t.Fatal("the match doesn't go on without the host")
	}
	if n := b.News(); b.Err() != nil || len(n) != 1 || n[0].Name != "Host" || n[0].Why != "left" {
		t.Fatalf("Bo heard %+v, %v", n, b.Err())
	}
}

// The match goes on without a computer whose game is no longer the same.
func TestOutOfStep(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a, b := r.join(t, "Ann"), r.join(t, "Bo")
	start(t, r, a, b)
	var wg sync.WaitGroup
	wg.Go(func() {
		play(a, 5000, nil, func(s *toy) {
			if s.tick == 250 {
				s.hash ^= 1
			}
		})
	})
	var mine, bos *toy
	wg.Go(func() { mine = play(r.me, 1000, nil, nil) })
	wg.Go(func() { bos = play(b, 1000, nil, nil) })
	wg.Wait()
	if a.Err() == nil || !strings.Contains(a.Err().Error(), "out of step with the host's at tick 300") {
		t.Fatalf("Ann was told %v", a.Err())
	}
	if b.Err() != nil || mine.hash != bos.hash {
		t.Fatalf("Bo is out too: %v", b.Err())
	}
}

// The clock waits for the slowest computer instead of leaving it behind.
func TestSlowComputer(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a := r.join(t, "Ann")
	start(t, r, a)
	var wg sync.WaitGroup
	wg.Go(func() { play(r.me, 400, nil, nil) })
	most := 0
	wg.Go(func() {
		play(a, 400, func(uint64) []protocol.Command {
			most = max(most, a.Waiting())
			time.Sleep(3 * time.Millisecond)
			return nil
		}, nil)
	})
	wg.Wait()
	if a.Err() != nil || most > maxLead {
		t.Fatalf("up to %d turns waited (%v)", most, a.Err())
	}
}

func TestPause(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a := r.join(t, "Ann")
	start(t, r, a)
	go play(r.me, 1<<40, nil, nil)
	go play(a, 1<<40, nil, nil)
	eventually(t, "running", func() bool { return r.Tick() > 20 })
	a.Pause(true)
	eventually(t, "paused", func() bool { return r.me.Status().Paused == "Ann" })
	at := r.Tick()
	time.Sleep(50 * time.Millisecond)
	if r.Tick() != at {
		t.Fatal("the clock runs on while paused")
	}
	r.me.Pause(false)
	eventually(t, "running again", func() bool { return r.Tick() > at+20 && a.Status().Paused == "" })
	a.Pause(true)
	eventually(t, "paused again", func() bool { return r.me.Status().Paused == "Ann" })
	a.Close() // takes the pause along
	at = r.Tick()
	eventually(t, "running without Ann", func() bool { return r.Tick() > at+20 })
}

// Nothing a stranger sends hurts the host or the players.
// What somebody says goes to everybody, with who it was from the host; nobody
// can say too much, too often or as somebody else.
func TestSay(t *testing.T) {
	r := openRoom(t, 5*time.Millisecond)
	bo := r.join(t, "Bo")
	bo.Say(Say{Text: "too early"})
	start(t, r, bo)
	bo.Say(Say{Player: 1, Name: "Host", Text: " Hello\nthere\x00 \u202e" + strings.Repeat("x", 300)})
	bo.Say(Say{Text: "  "})
	bo.Say(Say{Allies: true, Body: 2, Pos: mathx.Vec3{X: 500}, Text: "x"})
	bo.Say(Say{Body: 2}) // nowhere
	for range 20 {
		bo.Say(Say{Text: "spam"})
	}
	bo.Say(Say{Text: "after"})
	for _, c := range []*Client{r.me, bo} {
		var got []Say
		eventually(t, "what was said", func() bool { got = append(got, c.Said()...); return len(got) >= sayMost })
		time.Sleep(20 * time.Millisecond)
		if got = append(got, c.Said()...); len(got) != sayMost {
			t.Fatalf("%d lines came through, want %d", len(got), sayMost)
		}
		if g := got[0]; g.Player != 2 || g.Name != "Bo" || !strings.HasPrefix(g.Text, "Hellothere xxx") || len(g.Text) != MaxText {
			t.Errorf("the first line came as %+v", g)
		}
		if want := (Say{Player: 2, Name: "Bo", Allies: true, Body: 2, Pos: mathx.Vec3{X: 500}}); got[1] != want {
			t.Errorf("the place came as %+v, want %+v", got[1], want)
		}
	}
}

func TestHostileGuests(t *testing.T) {
	r := openRoom(t, time.Millisecond)
	a := r.join(t, "Ann")
	hi := jsonMessage(msgHello, hello{Version: Version, Check: testCheck, Name: "Eve"})
	var idle []net.Conn
	send := func(parts ...[]byte) {
		c := r.dial(t)
		for _, p := range parts {
			c.Write(p)
		}
		idle = append(idle, c)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	noise := make([]byte, 5000)
	for i := range noise {
		noise[i] = byte(rng.Uint32())
	}
	send(noise)
	send([]byte{0xff, 0xff, 0xff, 0xff, byte(msgHello)})
	send(message(msgHello, make([]byte, maxHello+1)))
	send(message(msgOrders, nil))
	send(message(msgHello, []byte("null")))
	send(jsonMessage(msgHello, hello{Version: Version + 1, Check: testCheck, Name: "Eve"}))
	for _, bad := range [][]byte{
		message(msgOrders, noise), message(msgLobby, nil), message(99, nil), message(msgReady, []byte{7}), message(msgReady, nil),
		message(msgHash, []byte{1}), message(msgAt, []byte{200, 1}), message(msgPong, []byte{1, 2}), {0, 0, 0, 0, 1}, {0xff, 0, 0, 0, 1},
	} {
		c := r.dial(t)
		c.Write(hi)
		c.Write(bad)
		eventually(t, "Eve is out", func() bool { return r.me.Lobby().Slots[2].Kind == SlotOpen })
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		buf := make([]byte, 4096)
		for {
			if _, err := c.Read(buf); err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					t.Fatalf("still connected after %v", bad[:min(len(bad), 12)])
				}
				break
			}
		}
	}
	for _, c := range idle {
		c.Close()
	}
	start(t, r, a)
	var wg sync.WaitGroup
	for _, c := range []*Client{r.me, a} {
		wg.Go(func() { play(c, 300, nil, nil) })
	}
	wg.Wait()
	if a.Err() != nil {
		t.Fatal(a.Err())
	}
}

// Somebody who floods the host with orders is out, and the others play on.
func TestFlood(t *testing.T) {
	r := openRoom(t, 5*time.Millisecond)
	a, b := r.join(t, "Ann"), r.join(t, "Bo")
	start(t, r, a, b)
	go play(r.me, 1<<40, nil, nil)
	go play(a, 1<<40, nil, nil)
	go func() {
		b.Loaded()
		c := protocol.Command{Kind: protocol.CmdMove}
		for i := range 5000 {
			c.Units = append(c.Units, protocol.EntityID(i+1))
		}
		for b.Err() == nil {
			b.Send([]protocol.Command{c, c, c, c})
			b.Turn()
			b.Stepped(func() uint64 { return 0 })
		}
	}()
	eventually(t, "Bo is out", func() bool { n := a.News(); return len(n) == 1 && n[0].Name == "Bo" })
	at := r.Tick()
	eventually(t, "the match goes on", func() bool { return r.Tick() > at+50 })
}

func TestHostileHost(t *testing.T) {
	lobby := jsonMessage(msgLobby, Lobby{You: 1})
	begin := jsonMessage(msgStart, Start{Players: []Player{{ID: 1}, {ID: 2, Slot: 1}}, You: 2})
	for i, bad := range [][][]byte{
		{message(msgPing, make([]byte, 8))},
		{message(msgTurn, nil)},
		{jsonMessage(msgLobby, Lobby{You: MaxPlayers + 1})},
		{lobby, jsonMessage(msgLobby, Lobby{You: -1})},
		{lobby, message(msgPing, []byte{1})},
		{lobby, message(msgTurn, appendTurn(nil, 1, nil))},
		{lobby, begin, message(msgTurn, appendTurn(nil, 2, nil))},
		{lobby, begin, begin},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1}, {ID: 2, Slot: 99}}, You: 2})},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1}, {ID: 2, Slot: -1}}, You: 2})},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1, Member: 3}, {ID: 2, Slot: 1, Member: 3}}, You: 2})},
		{lobby, begin, message(msgTurn, appendTurn(nil, 1, []protocol.Command{{Player: MaxPlayers + 1, Kind: protocol.CmdStop}}))},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1}, {ID: 3, Slot: 1}}, You: 1})},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1}, {ID: 2, Slot: 1, AI: true}}, You: 2})},
		{lobby, jsonMessage(msgStart, Start{Players: []Player{{ID: 1}}, You: 1})},
		{lobby, message(msgStart, []byte("[]"))},
		{lobby, {0x7f, 0, 0, 0, 1}},
		{lobby, message(77, nil)},
	} {
		a, b := net.Pipe()
		go func() {
			readMessage(a, maxHello)
			for _, m := range bad {
				a.Write(m)
			}
		}()
		c, err := Join(b, "Ann", testCheck)
		if err != nil {
			a.Close()
			continue
		}
		select {
		case <-c.Ended():
		case <-time.After(3 * time.Second):
			t.Errorf("%d: still there", i)
		}
		a.Close()
	}
}

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{"": "Player", "  Ann \t Lee ": "Ann Lee", "\x00\x1b[31m": "[31m", "日本": "Player", "Zoë": "Zoë",
		strings.Repeat("x", 50): strings.Repeat("x", MaxName)} {
		if got := CleanName(in); got != want {
			t.Errorf("CleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

func ExampleHost() {
	h := NewHost(HostConfig{Check: "v1"})
	defer h.Close()
	me, err := Join(h.Local(), "Ihsan", "v1")
	fmt.Println(me.Lobby().Slots[0].Name, err)
	// Output: Ihsan <nil>
}

// Older copies show the host's words, so those say who has to update. An older
// host only says that the versions differ, and the guest knows the rest.
func TestWhoHasToUpdate(t *testing.T) {
	if s := otherVersion(Version - 1); !strings.Contains(s, "Your game is older") {
		t.Errorf("an older guest is told %q", s)
	}
	if s := otherVersion(Version + 1); !strings.Contains(s, "The host's game is older") {
		t.Errorf("a newer guest is told %q", s)
	}
	mine, theirs := net.Pipe()
	go func() {
		readMessage(bufio.NewReader(theirs), maxHello)
		theirs.Write(jsonMessage(msgBye, oldRefusal))
	}()
	if _, err := Join(mine, "New", testCheck); err == nil || err.Error() != otherVersion(Version+1) {
		t.Errorf("at an older host: %v", err)
	}
}
