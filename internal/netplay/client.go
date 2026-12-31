package netplay

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// maxWaiting is how many turns may wait to be played. The host stops its clock
// long before.
const maxWaiting = 10 * maxLead

// Client is a player's end of a match, the host's own included. All methods
// can be called from any goroutine.
type Client struct {
	w  *writer
	mu sync.Mutex

	lobby  Lobby
	begun  *Start
	status Status
	left   []Left // not yet taken by News
	said   []Say
	turns  [][]protocol.Command
	next   uint64 // the tick of the next turn to come in
	at     uint64 // the tick this computer has got to
	err    error  // why it is over
	ended  chan struct{}
	once   sync.Once
}

// Join introduces a player on c, a connection to a host, and waits until they
// are in the lobby. The error is one for the player. c is closed with it.
func Join(c net.Conn, name, check string) (*Client, error) {
	c.SetDeadline(time.Now().Add(idleTimeout))
	if _, err := c.Write(jsonMessage(msgHello, hello{Version: Version, Check: check, Name: name})); err != nil {
		c.Close()
		return nil, errors.New("the connection to the host was lost")
	}
	in := bufio.NewReader(c)
	cl := &Client{next: 1, ended: make(chan struct{})}
	kind, b, err := readMessage(in, maxFromHost)
	if err == nil && kind != msgLobby && kind != msgBye {
		err = errors.New("neither in nor out")
	}
	if err == nil {
		err = cl.take(kind, b)
	}
	if err != nil {
		c.Close()
		if bye := (byeError{}); errors.As(err, &bye) {
			if bye.Error() == oldRefusal { // only an older host says it like this
				return nil, byeError{otherVersion(Version + 1)}
			}
			return nil, err
		}
		return nil, errors.New("the host doesn't answer")
	}
	c.SetDeadline(time.Time{})
	cl.w = newWriter(c)
	go cl.hear(c, in)
	return cl, nil
}

// byeError is the host's word on why it is over.
type byeError struct{ why string }

func (e byeError) Error() string { return e.why }

func (c *Client) hear(conn net.Conn, in *bufio.Reader) {
	for {
		conn.SetReadDeadline(time.Now().Add(idleTimeout))
		kind, b, err := readMessage(in, maxFromHost)
		if err != nil {
			err = byeError{"The connection to the host was lost."}
		} else {
			err = c.take(kind, b)
		}
		if err != nil {
			if bye := (byeError{}); !errors.As(err, &bye) {
				err = byeError{"The host sent something that makes no sense."}
			}
			c.end(err)
			return
		}
	}
}

// end is over and out, for the first reason given.
func (c *Client) end(err error) {
	c.once.Do(func() {
		c.mu.Lock()
		c.err = err
		c.mu.Unlock()
		close(c.w.quit)
		close(c.ended)
	})
}

// take acts on one message from the host.
func (c *Client) take(kind msgKind, b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch kind {
	case msgLobby:
		var l Lobby
		if err := json.Unmarshal(b, &l); err != nil {
			return err
		}
		if l.You < 0 || l.You >= MaxPlayers || len(l.Settings) > maxSettings {
			return errors.New("a lobby that can't be")
		}
		for i := range l.Slots {
			s := &l.Slots[i]
			if s.Kind > SlotPlayer {
				return errors.New("a slot that can't be")
			}
			if s.Kind == SlotPlayer {
				s.Name = CleanName(s.Name)
			}
		}
		c.lobby = l
	case msgStart:
		var s Start
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if c.begun != nil || len(s.Settings) > maxSettings {
			return errors.New("a start that can't be")
		}
		if err := s.Check(); err != nil {
			return err
		}
		c.begun = &s
	case msgTurn:
		tick, cmds, err := readTurn(b)
		if err != nil {
			return err
		}
		if c.begun == nil || tick != c.next || len(c.turns) >= maxWaiting {
			return errors.New("a turn out of turn")
		}
		c.next++
		c.turns = append(c.turns, cmds)
	case msgStatus:
		var s Status
		if err := json.Unmarshal(b, &s); err != nil || len(s.Waiting) > MaxPlayers {
			return errors.New("a status that can't be")
		}
		if s.Paused != "" {
			s.Paused = CleanName(s.Paused)
		}
		for i := range s.Waiting {
			s.Waiting[i] = CleanName(s.Waiting[i])
		}
		c.status = s
	case msgLeft:
		var l Left
		if err := json.Unmarshal(b, &l); err != nil {
			return err
		}
		if l.Name, l.Why = CleanName(l.Name), cleanText(l.Why); len(c.left) < MaxPlayers {
			c.left = append(c.left, l)
		}
	case msgSaid:
		var s Say
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s, ok := s.tidy()
		if s.Name = CleanName(s.Name); ok && len(c.said) < 100 {
			c.said = append(c.said, s)
		}
	case msgPing:
		if len(b) != 8 {
			return errors.New("a ping that can't be")
		}
		c.w.send(message(msgPong, b))
	case msgBye:
		var why string
		if err := json.Unmarshal(b, &why); err != nil {
			return err
		}
		return byeError{cleanText(why)}
	default:
		return errors.New("a message that isn't for a player")
	}
	return nil
}

// Check reports whether s can be played.
func (s *Start) Check() error {
	if len(s.Players) < 2 || len(s.Players) > MaxPlayers {
		return errors.New("a match for nobody")
	}
	for i := range s.Players {
		p := &s.Players[i]
		if p.ID != protocol.PlayerID(i+1) {
			return errors.New("players out of order")
		}
		p.Name = CleanName(p.Name)
	}
	if s.You < 1 || int(s.You) > len(s.Players) || s.Players[s.You-1].AI {
		return errors.New("a match without this player")
	}
	return nil
}

// Err is why the connection is over, or nil while it isn't.
func (c *Client) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Ended is closed when the connection is over.
func (c *Client) Ended() <-chan struct{} { return c.ended }

// Close leaves. In a match the player's army is lost with it.
func (c *Client) Close() {
	c.end(errors.New("You have left the match."))
	select {
	case <-c.w.done:
	case <-time.After(time.Second):
	}
}

// Lobby is the match as it is being put together.
func (c *Client) Lobby() Lobby {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lobby
}

// Ready says whether this player is ready to start.
func (c *Client) Ready(on bool) { c.w.send(message(msgReady, flag(on))) }

// Take asks for slot i of the lobby in place of the player's own. The host gives it if
// it is open.
func (c *Client) Take(i int) {
	if i > 0 && i < MaxPlayers {
		c.w.send(message(msgTake, binary.AppendUvarint(nil, uint64(i))))
	}
}

// Started is the match to make, once the host has started it.
func (c *Client) Started() (Start, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.begun == nil {
		return Start{}, false
	}
	return *c.begun, true
}

// Loaded says that this computer has made the match. The clock starts when
// everybody has.
func (c *Client) Loaded() { c.w.send(message(msgLoaded, nil)) }

// Send gives orders. They come back in one of the next turns, together with
// everybody else's.
func (c *Client) Send(cmds []protocol.Command) {
	for _, m := range orderMessages(cmds) {
		if !c.w.send(m) {
			go c.end(byeError{"The connection to the host was lost."})
			return
		}
	}
}

// Waiting is how many turns are there to be played.
func (c *Client) Waiting() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.turns)
}

// Turn is the next turn's orders, if it is there. The simulation must take
// exactly one step with them, then call Stepped.
func (c *Client) Turn() (cmds []protocol.Command, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.turns) == 0 {
		return nil, false
	}
	cmds, c.turns[0] = c.turns[0], nil
	c.turns = c.turns[1:]
	return cmds, true
}

// Stepped is after each step: it tells the host how far this computer is, and
// now and then what state it is in.
func (c *Client) Stepped(hash func() uint64) {
	c.mu.Lock()
	c.at++
	at := c.at
	c.mu.Unlock()
	if at%atEvery == 0 {
		c.w.send(message(msgAt, binary.AppendUvarint(nil, at)))
	}
	if at%HashEvery == 0 {
		c.w.send(message(msgHash, binary.LittleEndian.AppendUint64(binary.AppendUvarint(nil, at), hash())))
	}
}

// Pause stops the match for everybody, or lets it go on. Anybody can do either.
func (c *Client) Pause(on bool) { c.w.send(message(msgPause, flag(on))) }

// Status is why the match stands still, if it does.
func (c *Client) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.status
	s.Waiting = slices.Clone(s.Waiting)
	return s
}

// News is who has left since the last call.
func (c *Client) News() []Left {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.left
	c.left = nil
	return l
}

// Say sends a line of chat, or shows the others a place.
func (c *Client) Say(s Say) {
	if s, ok := s.tidy(); ok {
		c.w.send(jsonMessage(msgSay, s))
	}
}

// Said is what everybody, this player too, has said since the last call.
func (c *Client) Said() []Say {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.said
	c.said = nil
	return s
}
