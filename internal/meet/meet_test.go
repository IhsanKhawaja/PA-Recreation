package meet

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	silence, pingEvery = 600*time.Millisecond, 100*time.Millisecond
	m.Run()
}

// A host may wait in the lobby for longer than anybody may be silent. (The
// deadline of its first note once ended the pings, and with them the match.)
func TestQuietHostStays(t *testing.T) {
	t.Parallel()
	_, at := point(t)
	h, code := open(t, at)
	joined := make(chan Note, 1)
	go func() {
		n, err := h.Receive()
		if err != nil {
			t.Error(err)
		}
		joined <- n
	}()
	time.Sleep(3 * silence)
	g := dial(t, at)
	say(t, g, Note{T: "join", Code: code})
	if n := <-joined; n.T != "join" {
		t.Error(n)
	}
}

func point(t *testing.T) (*Point, string) {
	p := NewPoint()
	p.Log = t.Logf
	s := httptest.NewServer(p)
	t.Cleanup(s.Close)
	return p, s.URL
}

func dial(t *testing.T, at string) *Conn {
	t.Helper()
	c, err := DialPoint(context.Background(), at)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func say(t *testing.T, c *Conn, n Note) {
	t.Helper()
	if err := c.Send(n); err != nil {
		t.Fatal(err)
	}
}

func hear(t *testing.T, c *Conn, want string) Note {
	t.Helper()
	n, err := c.Receive()
	if err != nil || n.T != want {
		t.Fatalf("want %s, got %+v, %v", want, n, err)
	}
	return n
}

var (
	key   = strings.Repeat("k", 32)
	print = strings.Repeat("a", 64)
)

func open(t *testing.T, at string) (*Conn, string) {
	t.Helper()
	h := dial(t, at)
	say(t, h, Note{T: "host", Key: key, Print: print})
	n := hear(t, h, "code")
	if Normalize(n.Code) != n.Code {
		t.Fatalf("code %q", n.Code)
	}
	return h, n.Code
}

func TestIntroducesAndPassesOn(t *testing.T) {
	_, at := point(t)
	h, code := open(t, at)
	g := dial(t, at)
	say(t, g, Note{T: "join", Code: strings.ToLower(Pretty(code)), Offer: json.RawMessage(`{"a":1}`)})
	j := hear(t, h, "join")
	if string(j.Offer) != `{"a":1}` || len(j.ID) != 32 {
		t.Fatalf("%+v", j)
	}
	say(t, h, Note{T: "answer", ID: j.ID, Offer: json.RawMessage(`{"b":2}`)})
	if n := hear(t, g, "answer"); string(n.Offer) != `{"b":2}` || n.Print != print {
		t.Fatalf("%+v", n)
	}
	say(t, g, Note{T: "relay"})
	r := hear(t, h, "relay")

	thief := dial(t, at)
	say(t, thief, Note{T: "fetch", ID: r.ID, Key: strings.Repeat("0", 32)})
	hear(t, thief, "no")

	f := dial(t, at)
	say(t, f, Note{T: "fetch", ID: r.ID, Key: r.Key})
	hear(t, f, "go")
	hear(t, g, "go")
	h.Close() // a match that runs doesn't need it
	big := bytes.Repeat([]byte("orbit"), 50000)
	go f.Write(big)
	got := make([]byte, len(big))
	if _, err := io.ReadFull(g, got); err != nil || !bytes.Equal(got, big) {
		t.Fatal("not what was sent", err)
	}
	f.Write([]byte("bye"))
	f.Close()
	if b, _ := io.ReadAll(g); string(b) != "bye" {
		t.Fatalf("%q", b)
	}
}

func TestCodeComesBackOnlyToItsHost(t *testing.T) {
	_, at := point(t)
	h, code := open(t, at)
	thief := dial(t, at)
	say(t, thief, Note{T: "host", Key: strings.Repeat("x", 32), Print: print, Code: code})
	if n := hear(t, thief, "code"); n.Code == code {
		t.Fatal("gave the code to somebody else")
	}
	again := dial(t, at)
	say(t, again, Note{T: "host", Key: key, Print: print, Code: code})
	if n := hear(t, again, "code"); n.Code != code {
		t.Fatal("another code")
	}
	if _, err := h.Receive(); err == nil {
		t.Fatal("the old connection is still there")
	}
	time.Sleep(20 * time.Millisecond) // its goodbye must not close the new one's match
	g := dial(t, at)
	say(t, g, Note{T: "join", Code: code})
	hear(t, again, "join")
}

func TestLimits(t *testing.T) {
	p, at := point(t)
	p.Limits.PerIP, p.Limits.Tries = 3, 2
	open(t, at)
	for i := range 3 {
		g := dial(t, at)
		say(t, g, Note{T: "join", Code: "AAAAAA"})
		n := hear(t, g, "no")
		if many := strings.Contains(n.Why, "Too many"); many != (i == 2) {
			t.Error(i, n.Why)
		}
		g.Close()
		time.Sleep(20 * time.Millisecond)
	}
	dial(t, at)
	dial(t, at)
	if c, err := DialPoint(context.Background(), at); err == nil {
		c.Close()
		t.Error("a fourth connection")
	}
}

// Beyond the first burst a relayed match passes at a steady rate.
func TestRate(t *testing.T) {
	p, _ := point(t)
	p.Limits.Burst, p.Limits.Rate = 10<<10, 100<<10
	a, b := net.Pipe()
	from, w := newConn(a, bufio.NewReader(a), false), newConn(b, bufio.NewReader(b), true)
	start := time.Now()
	done := make(chan int)
	go func() {
		var got countWriter
		p.flow(&got, from)
		done <- int(got)
	}()
	w.Write(make([]byte, 40<<10))
	w.Close()
	if n := <-done; n != 40<<10 {
		t.Fatal(n)
	}
	if d := time.Since(start); d < 250*time.Millisecond {
		t.Error("40 KB in", d)
	}
}

type countWriter int

func (c *countWriter) Write(b []byte) (int, error) { *c += countWriter(len(b)); return len(b), nil }

func TestVisitor(t *testing.T) {
	p := NewPoint()
	r := &http.Request{RemoteAddr: "10.0.0.7:123", Header: http.Header{"X-Forwarded-For": {"6.6.6.6, 1.2.3.4"}}}
	if a := p.visitor(r); a != "10.0.0.7" {
		t.Error("believed a header:", a)
	}
	p.Header = "X-Forwarded-For"
	if a := p.visitor(r); a != "1.2.3.4" {
		t.Error(a)
	}
	r.Header.Set("X-Forwarded-For", "2001:db8:1:2:3:4:5:6")
	if a := p.visitor(r); a != "2001:db8:1:2::/64" {
		t.Error(a)
	}
}

func TestNotForBrowsers(t *testing.T) {
	_, at := point(t)
	for path, want := range map[string]int{"/": 200, "/v1": 400, "/x": 404} {
		r, err := http.Get(at + path)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != want {
			t.Error(path, r.StatusCode)
		}
	}
}

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c := newCode()
		if seen[c] || Normalize(Pretty(c)) != c {
			t.Fatal(c)
		}
		seen[c] = true
	}
	for _, bad := range []string{"", "ABC", "ABCDE0", "ABCDEFG", "ABC-DE\u00c9", "127.0.0.1"} {
		if Normalize(bad) != "" {
			t.Error(bad)
		}
	}
	if s := CleanWhy("a\nb\x1b[31m" + strings.Repeat("é", 200)); s != "ab[31m" {
		t.Errorf("%q", s)
	}
}

// Whatever a stranger sends, reading it ends without a panic and without
// growing past the limit.
func FuzzFrames(f *testing.F) {
	f.Add([]byte{0x81, 0x85, 1, 2, 3, 4, 'h' ^ 1, 'e' ^ 2, 'l' ^ 3, 'l' ^ 4, 'o' ^ 1})
	f.Add([]byte{0x01, 0x80, 0, 0, 0, 0, 0x89, 0x80, 0, 0, 0, 0, 0x80, 0x80, 0, 0, 0, 0})
	f.Add([]byte{0x82, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, b []byte) {
		c := &Conn{Conn: nowhere{}, in: bufio.NewReader(bytes.NewReader(b)), gone: make(chan struct{})}
		for {
			m, err := c.message()
			if err != nil {
				return
			}
			if len(m) > maxFrame {
				t.Fatal(len(m))
			}
		}
	})
}

// nowhere takes everything.
type nowhere struct{ net.Conn }

func (nowhere) Write(b []byte) (int, error)     { return len(b), nil }
func (nowhere) SetReadDeadline(time.Time) error { return nil }
