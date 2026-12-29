package connect

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr/nostrtest"
)

func relays(t *testing.T, rs ...*nostrtest.Relay) Options {
	o := Options{STUN: []string{stunServer(t)}, Loopback: true, Log: t.Logf}
	for _, r := range rs {
		s := httptest.NewServer(r)
		t.Cleanup(func() { r.Drop(); s.Close() })
		o.Relays = append(o.Relays, "ws"+strings.TrimPrefix(s.URL, "http"))
	}
	return o
}

func hello(t *testing.T, l *Listener, o Options, code string) {
	t.Helper()
	start := time.Now()
	g, err := Dial(context.Background(), o, code)
	if err != nil {
		t.Fatal(err)
	}
	h, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Log("took", time.Since(start))
	if g.Way != Direct || h.(*Conn).Way != Direct {
		t.Error("way", g.Way)
	}
	talk(t, g, h)
}

// Players meet by a code though most relays are bad in some way, and more than
// one can come.
func TestRelays(t *testing.T) {
	o := relays(t, &nostrtest.Relay{Deaf: true}, &nostrtest.Relay{Refuse: "pow: 30 bits"}, &nostrtest.Relay{Refuse: "error: full"},
		&nostrtest.Relay{Slow: 700 * time.Millisecond, Twice: true}, &nostrtest.Relay{Slow: 300 * time.Millisecond})
	o.Relays = append(o.Relays, "ws://127.0.0.1:1")
	l := listen(t, o)
	c := code(t, l)
	if len(c) != meet.LongLen {
		t.Fatalf("code %q", c)
	}
	for range 3 {
		hello(t, l, o, strings.ToLower(meet.Pretty(c)))
	}
}

// A code stays good when the relays hang up, and the lobby hears of it when
// they stay away.
func TestRelaysComeBack(t *testing.T) {
	r := &nostrtest.Relay{}
	o := relays(t, r)
	l := listen(t, o)
	c := code(t, l)
	r.Drop()
	hello(t, l, o, c) // the guest asks until the host is back
	if again := code(t, l); again != c {
		t.Errorf("code %s became %s", c, again)
	}
}

func TestRelaysSayWhatIsWrong(t *testing.T) {
	a, q := answerTime, quietTime
	answerTime, quietTime = 1500*time.Millisecond, 200*time.Millisecond
	defer func() { answerTime, quietTime = a, q }()
	o := relays(t, &nostrtest.Relay{})
	l := listen(t, o)
	code(t, l)
	away := o
	away.Relays = []string{"ws://127.0.0.1:1"}
	for _, c := range []struct {
		o          Options
		where, why string
	}{
		{o, "ABCD-EFGH", "Nobody answers"},
		{o, "ABC-DEF", "has 8 letters"},
		{away, "ABCD-EFGH", "relays don't answer"},
	} {
		if _, err := Dial(context.Background(), c.o, c.where); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v", c.where, err)
		}
	}
	lonely := listen(t, away)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if c, err := lonely.Code(); err != nil {
			if c != "" {
				t.Error("a code that nobody can use")
			}
			break
		}
		if time.Now().After(end) {
			t.Fatal("no word about the relays")
		}
	}
	ctx, stop := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer stop()
	if _, err := Dial(ctx, o, "ABCD-EFGH"); !errors.Is(err, context.DeadlineExceeded) {
		t.Error("doesn't stop when told to:", err)
	}
}

// What is at the relays shows nothing without the code, and what others leave
// there doesn't disturb a match.
func TestRelaysAreInPublic(t *testing.T) {
	o := relays(t, &nostrtest.Relay{})
	l := listen(t, o)
	c := code(t, l)
	s, err := secretOf(c)
	if err != nil {
		t.Fatal(err)
	}
	wrong, _ := secretOf("ABCDEFGH")
	id := newKey()
	note := slip{ID: id, Offer: json.RawMessage(`{"frag":"somefrag","addrs":["192.0.2.77"]}`)}
	sealed := s.seal(s.topic(""), note)
	if raw, _ := base64.StdEncoding.DecodeString(sealed); strings.Contains(string(raw), "192.0.2") || strings.Contains(string(raw), id) {
		t.Error("it can be read")
	}
	if _, ok := wrong.open(s.topic(""), sealed); ok {
		t.Error("another code opens it")
	}
	if _, ok := s.open(s.topic(id), sealed); ok {
		t.Error("it can be moved to another topic")
	}
	if n, ok := s.open(s.topic(""), sealed); !ok || n.ID != id {
		t.Error("the code doesn't open it")
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	b := nostr.Open(ctx, o.Relays, s.topic("nobody"), t.Logf)
	for i := range 60 {
		junk := []string{"", "x", "AAAA", strings.Repeat("A", 4000), wrong.seal(s.topic(""), note),
			s.seal(s.topic(""), slip{ID: "short"}), s.seal(s.topic(""), slip{ID: newKey(), Offer: json.RawMessage(`{"frag":1}`)}),
			s.seal(s.topic(""), slip{ID: newKey(), Offer: json.RawMessage(`null`)})}[i%8]
		b.Put(s.topic(""), junk, time.Second)
		time.Sleep(5 * time.Millisecond)
	}
	hello(t, l, o, c)
}

func BenchmarkSecret(b *testing.B) {
	for b.Loop() {
		secretOf("ABCDEFGH")
	}
}
