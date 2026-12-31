package connect

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
)

// Listener is where a host's guests arrive, whichever way they come. It is a
// net.Listener. Nothing listens before there is one, nor after its Close.
type Listener struct {
	o     Options
	cert  tls.Certificate
	print string
	key   string // shows the meeting point that a code is still this game's

	ctx   context.Context
	stop  context.CancelFunc
	tcp   net.Listener
	came  chan *Conn
	slots chan struct{} // guests that are being connected

	mu     sync.Mutex
	code   string
	open   bool // the meeting point knows the code right now
	err    error
	direct map[string]context.CancelFunc // tries for a direct way, by guest
}

// Listen opens a match for guests. It returns at once: Code says when the
// meeting point has given out a code.
func Listen(o Options) (*Listener, error) {
	cert, print, err := identity()
	if err != nil {
		return nil, err
	}
	l := &Listener{o: o, cert: cert, print: print, key: newKey(), came: make(chan *Conn), slots: make(chan struct{}, maxNew), direct: map[string]context.CancelFunc{}}
	l.ctx, l.stop = context.WithCancel(context.Background())
	if o.Port != "" {
		if l.tcp, err = net.Listen("tcp", ":"+o.Port); err != nil {
			o.log("port %s: %v", o.Port, err)
			if !o.Codes() {
				l.stop()
				return nil, errors.New("Port " + o.Port + " is taken, maybe by another copy of the game.")
			}
		} else {
			go l.accept()
		}
	}
	if o.Point != "" {
		go l.meet()
	} else if len(o.Relays) > 0 {
		go l.board()
	}
	return l, nil
}

// Code is the join code, or "" until there is one, and what keeps the meeting
// point or the relays away, if something does. The code stays the same after that.
func (l *Listener) Code() (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.code, l.err
}

// Print is the certificate that this match is known by, for Options.Not.
func (l *Listener) Print() string { return l.print }

// Listening says whether guests with the host's address can come.
func (l *Listener) Listening() bool { return l.tcp != nil }

// Accept waits for the next guest.
func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.came:
		return c, nil
	case <-l.ctx.Done():
		return nil, net.ErrClosed
	}
}

// Close closes the match for new guests. Those who are in stay.
func (l *Listener) Close() error {
	l.stop()
	if l.tcp != nil {
		return l.tcp.Close()
	}
	return nil
}

// Addr is the TCP address, if there is one.
func (l *Listener) Addr() net.Addr {
	if l.tcp != nil {
		return l.tcp.Addr()
	}
	return &net.TCPAddr{}
}

// guest runs f, which connects one guest, unless too many are at it already.
func (l *Listener) guest(f func(ctx context.Context) (*Conn, error), refuse func()) {
	select {
	case l.slots <- struct{}{}:
	default:
		refuse()
		return
	}
	go func() {
		ctx, stop := context.WithTimeout(l.ctx, 2*helloTime)
		c, err := f(ctx)
		stop()
		<-l.slots
		if err != nil {
			l.o.log("guest: %v", err)
			return
		}
		l.o.log("guest: %s", c.Way)
		select {
		case l.came <- c:
		case <-l.ctx.Done():
			c.Close()
		}
	}()
}

func newKey() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (l *Listener) accept() {
	for {
		c, err := l.tcp.Accept()
		if err != nil {
			if l.ctx.Err() != nil {
				return
			}
			time.Sleep(100 * time.Millisecond) // out of something; it passes
			continue
		}
		l.guest(func(ctx context.Context) (*Conn, error) {
			ctx, stop := context.WithTimeout(ctx, helloTime/3)
			defer stop()
			return serve(ctx, c, l.cert, Address)
		}, func() { c.Close() })
	}
}

// meet stays connected to the meeting point, and comes back when that breaks.
func (l *Listener) meet() {
	wait := time.Second
	for l.ctx.Err() == nil {
		err := l.visit()
		if l.ctx.Err() != nil {
			return
		}
		l.o.log("meeting point: %v", err)
		l.mu.Lock()
		if l.open {
			wait = time.Second
		}
		l.open, l.err = false, errors.New("The meeting point doesn't answer. Trying again.")
		l.mu.Unlock()
		select {
		case <-time.After(wait):
		case <-l.ctx.Done():
		}
		wait = min(2*wait, 30*time.Second)
	}
}

func (l *Listener) visit() error {
	ctx, stop := context.WithTimeout(l.ctx, wakeTime)
	defer stop()
	p, err := meet.DialPoint(ctx, l.o.Point)
	if err != nil {
		return err
	}
	defer p.Close()
	go func() {
		for time.Sleep(stillHere); p.Send(meet.Note{T: "here"}) == nil; time.Sleep(stillHere) {
		}
	}()
	defer context.AfterFunc(l.ctx, func() { p.Close() })()
	l.mu.Lock()
	code := l.code
	l.mu.Unlock()
	if err := p.Send(meet.Note{T: "host", Key: l.key, Print: l.print, Code: code}); err != nil {
		return err
	}
	for {
		n, err := p.Receive()
		if err != nil {
			return err
		}
		switch n.T {
		case "code":
			if meet.Normalize(n.Code) == "" {
				return errors.New("no code")
			}
			l.mu.Lock()
			if n.Code != l.code {
				l.o.log("join code %s", meet.Pretty(n.Code))
			}
			l.code, l.open, l.err = n.Code, true, nil
			l.mu.Unlock()
		case "join":
			l.guest(func(ctx context.Context) (*Conn, error) {
				answer := func(mine json.RawMessage) error { return p.Send(meet.Note{T: "answer", ID: n.ID, Offer: mine}) }
				return l.reach(ctx, n.ID, n.Offer, directTime, answer)
			}, func() {})
		case "relay":
			l.mu.Lock()
			if end := l.direct[n.ID]; end != nil {
				end()
			}
			l.mu.Unlock()
			l.guest(func(ctx context.Context) (*Conn, error) { return l.fetch(ctx, n.ID, n.Key) }, func() {})
		}
	}
}

// reach looks for a direct way to a guest, for a little longer than the guest
// does. answer takes this game's offer to it.
func (l *Listener) reach(ctx context.Context, id string, theirs json.RawMessage, long time.Duration, answer func(mine json.RawMessage) error) (*Conn, error) {
	var way *path
	mine, err := noOffer, errors.New("only through the meeting point")
	if l.o.Only != Relayed {
		way, mine, err = newPath(ctx, l.o)
	}
	if err != nil {
		answer(noOffer) // it still needs to know whom to expect
		return nil, err
	}
	ctx, stop := context.WithTimeout(ctx, long+helloTime/3)
	defer stop()
	l.mu.Lock()
	l.direct[id] = stop
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.direct, id)
		l.mu.Unlock()
	}()
	if err = answer(mine); err == nil {
		var c net.Conn
		if c, err = way.connect(ctx, theirs, false); err == nil {
			var g *Conn
			if g, err = serve(ctx, c, l.cert, Direct); err == nil {
				return g, nil
			}
		}
	}
	way.Close()
	return nil, err
}

// fetch meets a guest at the meeting point, which passes the bytes on.
func (l *Listener) fetch(ctx context.Context, id, key string) (*Conn, error) {
	ctx, stop := context.WithTimeout(ctx, helloTime)
	defer stop()
	p, err := meet.DialPoint(ctx, l.o.Point)
	if err != nil {
		return nil, err
	}
	defer context.AfterFunc(ctx, func() { p.Close() })()
	if err = p.Send(meet.Note{T: "fetch", ID: id, Key: key}); err == nil {
		var n meet.Note
		if n, err = next(p, helloTime); err == nil && n.T != "go" {
			err = errGone
		}
	}
	if err != nil {
		p.Close()
		return nil, err
	}
	p.SetReadDeadline(time.Time{})
	return serve(ctx, p, l.cert, Relayed)
}
