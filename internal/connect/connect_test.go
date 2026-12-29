package connect

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/pion/stun/v4"
)

// stunServer answers like a public STUN server would.
func stunServer(t *testing.T) string {
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	go func() {
		b := make([]byte, 1500)
		for {
			n, from, err := c.ReadFrom(b)
			if err != nil {
				return
			}
			m := &stun.Message{Raw: append([]byte(nil), b[:n]...)}
			if m.Decode() != nil {
				continue
			}
			a := from.(*net.UDPAddr)
			r, err := stun.Build(m, stun.BindingSuccess, &stun.XORMappedAddress{IP: a.IP, Port: a.Port}, stun.Fingerprint)
			if err == nil {
				c.WriteTo(r.Raw, from)
			}
		}
	}()
	return "stun:" + c.LocalAddr().String()
}

func setup(t *testing.T) Options {
	s := httptest.NewServer(meet.NewPoint())
	t.Cleanup(s.Close)
	return Options{Point: s.URL, STUN: []string{stunServer(t)}, Loopback: true, Log: t.Logf}
}

func listen(t *testing.T, o Options) *Listener {
	t.Helper()
	l, err := Listen(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

func code(t *testing.T, l *Listener) string {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if c, err := l.Code(); c != "" && err == nil {
			return c
		}
	}
	t.Fatal("no code")
	return ""
}

// talk checks that both ends hear each other, a lot at once included, and that
// the last words arrive after a Close.
func talk(t *testing.T, a, b net.Conn) {
	t.Helper()
	big := bytes.Repeat([]byte("0123456789abcdef"), 20000) // 320 KB
	for _, c := range [][2]net.Conn{{a, b}, {b, a}} {
		go c[0].Write(big)
		got := make([]byte, len(big))
		c[1].SetReadDeadline(time.Now().Add(20 * time.Second))
		if _, err := io.ReadFull(c[1], got); err != nil || !bytes.Equal(got, big) {
			t.Fatal("not what was sent", err)
		}
	}
	a.Write([]byte("bye"))
	a.Close()
	got, err := io.ReadAll(b)
	if string(got) != "bye" {
		t.Fatalf("last words: %q, %v", got, err)
	}
	b.Close()
}

func TestWays(t *testing.T) {
	for _, way := range []Way{Direct, Relayed} {
		t.Run(string(way), func(t *testing.T) {
			t.Parallel()
			o := setup(t)
			o.Only = way
			l := listen(t, o)
			start := time.Now()
			g, err := Dial(context.Background(), o, strings.ToLower(meet.Pretty(code(t, l))))
			if err != nil {
				t.Fatal(err)
			}
			t.Log("took", time.Since(start), g.LocalAddr(), g.RemoteAddr())
			h, err := l.Accept()
			if err != nil {
				t.Fatal(err)
			}
			if g.Way != way || h.(*Conn).Way != way {
				t.Error("went", g.Way, h.(*Conn).Way)
			}
			l.Close() // those who are in stay
			talk(t, h, g)
		})
	}
	Finish(3 * time.Second)
}

func TestNoDirectWayFallsBack(t *testing.T) {
	t.Parallel()
	o := setup(t)
	l := listen(t, o)
	c := code(t, l)
	guest := o
	guest.Loopback, guest.STUN = false, []string{"stun:127.0.0.1:9"}
	// The guest refuses the host's addresses, which are all on this computer,
	// if the machine has no other, so only check that it gets there at all.
	g, err := Dial(context.Background(), guest, c)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := l.Accept()
	t.Log(g.Way)
	talk(t, g, h)
}

func TestAddress(t *testing.T) {
	t.Parallel()
	p, _ := net.Listen("tcp", "127.0.0.1:0")
	_, port, _ := net.SplitHostPort(p.Addr().String())
	p.Close()
	l := listen(t, Options{Port: port})
	g, err := Dial(context.Background(), Options{}, "127.0.0.1:"+port)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := l.Accept()
	talk(t, g, h)
	if _, err := Listen(Options{Port: port}); err == nil {
		t.Error("two matches at the same port")
	}
	l.Close()
	if _, err := Dial(context.Background(), Options{}, "127.0.0.1:"+port); err == nil {
		t.Error("still listening after Close")
	}
}

func TestDialSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	o := setup(t)
	for where, want := range map[string]string{
		"":            "Type a join code",
		"ABC-DEF":     "no match with this code",
		"hello":       "neither",
		"a b.c":       "neither",
		"127.0.0.1:1": "Nobody answers",
	} {
		if _, err := Dial(context.Background(), o, where); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", where, err)
		}
	}
	if _, err := Dial(context.Background(), Options{}, "ABC-DEF"); err == nil || !strings.Contains(err.Error(), "switched off") {
		t.Error(err)
	}
	if _, err := Dial(context.Background(), Options{Point: "http://127.0.0.1:1"}, "ABC-DEF"); err == nil || !strings.Contains(err.Error(), "doesn't answer") {
		t.Error(err)
	}
}

// Somebody else at the host's end, the meeting point's relay included, can't
// pass for the host.
func TestOnlyTheRightHost(t *testing.T) {
	t.Parallel()
	mine, _, _ := identity()
	_, other, _ := identity()
	a, b := net.Pipe()
	go serve(context.Background(), a, mine, Relayed)
	if _, err := greet(context.Background(), b, other, Relayed); err == nil {
		t.Error("took a stranger for the host")
	}
}

// The connection with the meeting point may break: the code stays the same, and
// guests find the match again.
func TestMeetingPointComesBack(t *testing.T) {
	t.Parallel()
	o := setup(t)
	target := strings.TrimPrefix(o.Point, "http://")
	front, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer front.Close()
	made := make(chan net.Conn, 10)
	go func() {
		for {
			a, err := front.Accept()
			if err != nil {
				return
			}
			b, err := net.Dial("tcp", target)
			if err != nil {
				a.Close()
				continue
			}
			made <- a
			go func() { io.Copy(a, b); a.Close() }()
			go func() { io.Copy(b, a); b.Close() }()
		}
	}()
	host := o
	host.Point = "http://" + front.Addr().String()
	l := listen(t, host)
	c := code(t, l)
	(<-made).Close()
	for { // it notices
		if _, err := l.Code(); err != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if c2 := code(t, l); c2 != c {
		t.Error("another code:", c, c2)
	}
	g, err := Dial(context.Background(), o, c)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := l.Accept()
	talk(t, g, h)
}

// What a stranger offers is never trusted.
func TestHostileOffers(t *testing.T) {
	t.Parallel()
	o := setup(t)
	l := listen(t, o)
	c := code(t, l)
	many := offer{Frag: strings.Repeat("f", 300), Pass: "x"}
	for range 100 {
		many.Addrs = append(many.Addrs, "candidate:1 1 udp 99999999999 999.1.1.1 99999 typ host")
	}
	long, _ := json.Marshal(many)
	for _, bad := range []string{`{}`, `null`, `[]`, `7`, string(long), `{"frag":"abcd","pass":"abcdefghijklmnopqrstuvwx","addrs":["","candidate:","\u0000",` + `"candidate:1 1 udp 1 127.0.0.1 1 typ host"]}`} {
		p, err := meet.DialPoint(context.Background(), o.Point)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Send(meet.Note{T: "join", Code: c, Offer: json.RawMessage(bad)}); err != nil {
			t.Fatal(err)
		}
		if n, err := p.Receive(); err != nil || n.T != "answer" {
			t.Fatal(n, err)
		}
		p.Close()
	}
	g, err := Dial(context.Background(), o, c)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := l.Accept()
	talk(t, g, h)
}

// Strangers who say nothing at the open port don't keep guests out for long.
func TestSilentStrangers(t *testing.T) {
	t.Parallel()
	p, _ := net.Listen("tcp", "127.0.0.1:0")
	_, port, _ := net.SplitHostPort(p.Addr().String())
	p.Close()
	l := listen(t, Options{Port: port})
	for range maxNew {
		c, err := net.Dial("tcp", "127.0.0.1:"+port)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		g, err := Dial(context.Background(), Options{}, "127.0.0.1:"+port)
		if err == nil {
			h, _ := l.Accept()
			talk(t, g, h)
			return
		}
		if time.Now().After(end) {
			t.Fatal(err)
		}
	}
}

func TestMeet(t *testing.T) {
	for where, want := range map[string]Options{
		"":                                {Relays: DefaultRelays},
		"none":                            {},
		"https://meet.example.com":        {Point: "https://meet.example.com"},
		"wss://a.example,wss://b.example": {Relays: []string{"wss://a.example", "wss://b.example"}},
	} {
		o := Options{Point: "old", Relays: []string{"old"}}
		if o.Meet(where); o.Point != want.Point || !slices.Equal(o.Relays, want.Relays) {
			t.Errorf("%q: %+v", where, o)
		}
	}
}
