package meet

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// A small WebSocket (RFC 6455), as much of it as the meeting point needs. It is
// a WebSocket and not a protocol of our own because every hosting service lets
// those through, with their own certificates in front.

// Conn is a WebSocket connection. It carries notes (JSON) first, and then
// serves as a net.Conn for a stream of bytes.
type Conn struct {
	net.Conn
	in     *bufio.Reader
	client bool         // clients mask what they send
	idle   atomic.Int64 // how long Read waits, in nanoseconds; 0: as SetReadDeadline says

	wmu  sync.Mutex
	rest []byte // of the message that Read is in
	once sync.Once
	gone chan struct{}
}

const (
	opMore  = 0x0
	opText  = 0x1
	opBytes = 0x2
	opClose = 0x8
	opPing  = 0x9
	opPong  = 0xA

	maxFrame = 64 << 10 // bytes in a message
	pieces   = 32 << 10 // a longer Write goes out in several
)

// Whoever is silent for so long is gone. Both sides ping several times in
// between, which also keeps the services in the middle from hanging up.
var silence, pingEvery = 60 * time.Second, 20 * time.Second // variables for the tests

func newConn(c net.Conn, in *bufio.Reader, client bool) *Conn {
	w := &Conn{Conn: c, in: in, client: client, gone: make(chan struct{})}
	w.idle.Store(int64(silence))
	go w.pings()
	return w
}

func (c *Conn) pings() {
	t := time.NewTicker(pingEvery)
	defer t.Stop()
	for {
		select {
		case <-c.gone:
			return
		case <-t.C:
			c.frame(opPing, nil)
		}
	}
}

// Close hangs up.
func (c *Conn) Close() error {
	err := net.ErrClosed
	c.once.Do(func() {
		close(c.gone)
		c.Conn.SetWriteDeadline(time.Now().Add(time.Second)) // also for a write that is stuck
		c.frame(opClose, nil)
		err = c.Conn.Close()
	})
	return err
}

func wsAccept(key string) string {
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h[:])
}

func hasToken(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, t := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(t), token) {
				return true
			}
		}
	}
	return false
}

// Upgrade makes a request a WebSocket, or answers it with an error.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, bool) {
	key := r.Header.Get("Sec-WebSocket-Key")
	raw, err := base64.StdEncoding.DecodeString(key)
	hj, ok := w.(http.Hijacker)
	if r.Method != http.MethodGet || !hasToken(r.Header, "Upgrade", "websocket") || !hasToken(r.Header, "Connection", "Upgrade") ||
		r.Header.Get("Sec-WebSocket-Version") != "13" || err != nil || len(raw) != 16 || !ok {
		http.Error(w, "this address is for the game", http.StatusBadRequest)
		return nil, false
	}
	c, rw, err := hj.Hijack()
	if err != nil {
		return nil, false
	}
	c.SetDeadline(time.Now().Add(silence))
	if _, err := fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", wsAccept(key)); err != nil {
		c.Close()
		return nil, false
	}
	c.SetDeadline(time.Time{})
	return newConn(c, rw.Reader, false), true
}

// DialPoint connects to the meeting point at address, like
// "https://meet.example.com" or "http://127.0.0.1:8080".
func DialPoint(ctx context.Context, address string) (*Conn, error) {
	return Dial(ctx, strings.TrimSuffix(address, "/")+"/v1")
}

// Dial connects to a WebSocket, like "wss://relay.example.com".
func Dial(ctx context.Context, address string) (*Conn, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	port, secure := "80", false
	switch u.Scheme {
	case "https", "wss":
		port, secure = "443", true
	case "http", "ws":
	default:
		return nil, fmt.Errorf("the address %q doesn't begin with https://", address)
	}
	if u.Port() != "" {
		port = u.Port()
	}
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(u.Hostname(), port))
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { c.SetDeadline(time.Unix(1, 0)) })
	if secure {
		t := tls.Client(c, &tls.Config{ServerName: u.Hostname(), NextProtos: []string{"http/1.1"}})
		if err := t.HandshakeContext(ctx); err != nil {
			c.Close()
			return nil, err
		}
		c = t
	}
	raw := make([]byte, 16)
	rand.Read(raw)
	key := base64.StdEncoding.EncodeToString(raw)
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUser-Agent: Orbitfall\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n",
		"/"+strings.TrimPrefix(u.EscapedPath(), "/"), u.Host, key)
	in := bufio.NewReader(c)
	_, err = io.WriteString(c, req)
	var res *http.Response
	if err == nil {
		res, err = http.ReadResponse(in, nil)
	}
	if err == nil && (res.StatusCode != http.StatusSwitchingProtocols || res.Header.Get("Sec-WebSocket-Accept") != wsAccept(key)) {
		err = fmt.Errorf("it answered %s", res.Status)
	}
	if err == nil && !stop() {
		err = ctx.Err()
	}
	if err != nil {
		stop()
		c.Close()
		return nil, err
	}
	c.SetDeadline(time.Time{})
	return newConn(c, in, true), nil
}

// frame sends one frame with all of b.
func (c *Conn) frame(op byte, b []byte) error {
	h := make([]byte, 0, 14+len(b))
	h = append(h, 0x80|op)
	mask := byte(0)
	if c.client {
		mask = 0x80
	}
	switch n := len(b); {
	case n < 126:
		h = append(h, mask|byte(n))
	case n < 1<<16:
		h = binary.BigEndian.AppendUint16(append(h, mask|126), uint16(n))
	default:
		h = binary.BigEndian.AppendUint64(append(h, mask|127), uint64(n))
	}
	if c.client {
		var k [4]byte
		rand.Read(k[:])
		h = append(h, k[:]...)
		at := len(h)
		h = append(h, b...)
		for i := range b {
			h[at+i] ^= k[i%4]
		}
	} else {
		h = append(h, b...)
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.idle.Load() > 0 && op != opClose { // each write has its own time: one deadline for good would end the pings
		c.Conn.SetWriteDeadline(time.Now().Add(silence))
	}
	_, err := c.Conn.Write(h)
	return err
}

// message reads the next message, answering pings on the way.
func (c *Conn) message() ([]byte, error) {
	var msg []byte
	begun := false
	for {
		if idle := c.idle.Load(); idle > 0 {
			c.Conn.SetReadDeadline(time.Now().Add(time.Duration(idle)))
		}
		var h [2]byte
		if _, err := io.ReadFull(c.in, h[:]); err != nil {
			return nil, err
		}
		op, fin, masked := h[0]&0xf, h[0]&0x80 != 0, h[1]&0x80 != 0
		n := uint64(h[1] & 0x7f)
		if h[0]&0x70 != 0 || masked == c.client || op >= opClose && (n > 125 || !fin) {
			return nil, errors.New("not a WebSocket frame")
		}
		var ext [8]byte
		switch n {
		case 126:
			if _, err := io.ReadFull(c.in, ext[:2]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			if _, err := io.ReadFull(c.in, ext[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(ext[:])
		}
		if n > maxFrame || uint64(len(msg))+n > maxFrame {
			return nil, errors.New("a message that is too long")
		}
		var k [4]byte
		if masked {
			if _, err := io.ReadFull(c.in, k[:]); err != nil {
				return nil, err
			}
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(c.in, b); err != nil {
			return nil, err
		}
		if masked {
			for i := range b {
				b[i] ^= k[i%4]
			}
		}
		switch op {
		case opClose:
			return nil, io.EOF
		case opPing:
			if err := c.frame(opPong, b); err != nil {
				return nil, err
			}
			continue
		case opPong:
			continue
		case opText, opBytes:
			if begun {
				return nil, errors.New("a message inside another")
			}
			begun = true
		case opMore:
			if !begun {
				return nil, errors.New("the rest of no message")
			}
		default:
			return nil, errors.New("not a WebSocket frame")
		}
		if msg = append(msg, b...); fin {
			return msg, nil
		}
	}
}

// Send sends a note.
func (c *Conn) Send(n Note) error {
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	return c.frame(opText, b)
}

// SendText sends b as one message of text.
func (c *Conn) SendText(b []byte) error { return c.frame(opText, b) }

// Text waits for the next message, whatever is in it.
func (c *Conn) Text() ([]byte, error) { return c.message() }

// Receive waits for the next note.
func (c *Conn) Receive() (Note, error) {
	var n Note
	b, err := c.message()
	if err == nil {
		err = json.Unmarshal(b, &n)
	}
	return n, err
}

// Read makes Conn a stream: messages one after another.
func (c *Conn) Read(p []byte) (int, error) {
	for len(c.rest) == 0 {
		b, err := c.message()
		if err != nil {
			return 0, err
		}
		c.rest = b
	}
	n := copy(p, c.rest)
	c.rest = c.rest[n:]
	return n, nil
}

func (c *Conn) Write(p []byte) (int, error) {
	n := 0
	for {
		part := p[n:min(len(p), n+pieces)]
		if err := c.frame(opBytes, part); err != nil {
			return n, err
		}
		if n += len(part); n == len(p) {
			return n, nil
		}
	}
}

// SetReadDeadline is the caller's from now on, instead of a minute from the
// last sign of life.
func (c *Conn) SetReadDeadline(t time.Time) error {
	c.idle.Store(0)
	return c.Conn.SetReadDeadline(t)
}

// SetDeadline sets both.
func (c *Conn) SetDeadline(t time.Time) error {
	c.idle.Store(0)
	return c.Conn.SetDeadline(t)
}

// SetWriteDeadline is the caller's from now on, too.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	c.idle.Store(0)
	return c.Conn.SetWriteDeadline(t)
}
